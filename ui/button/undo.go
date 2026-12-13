package button

import (
	"sync/atomic"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	undoDrainBaseDuration  = 220 * time.Millisecond
	undoDrainExtraDuration = 100 * time.Millisecond
)

var undoTicketSequence atomic.Uint64

func allocateUndoTicket() uint64 {
	for {
		last := undoTicketSequence.Load()
		next := last + 1
		if next == 0 {
			panic("button: undo ticket sequence exhausted")
		}
		if undoTicketSequence.CompareAndSwap(last, next) {
			return next
		}
	}
}

// UndoButtonOptions configures a delayed action with a reversible waiting window.
// Duration defaults to 2.5 seconds; FeedbackDuration defaults to 600 milliseconds.
// OnCommit receives a process-unique attempt ticket after the deadline passes
// while the button remains mounted and enabled. Report the result with
// UndoButtonState.Complete on the UI thread.
type UndoButtonOptions struct {
	Style                Style
	Icon                 *ui.SVG
	IconFunc             func() *ui.SVG
	Duration             time.Duration
	DurationFunc         func() time.Duration
	FeedbackDuration     time.Duration
	FeedbackDurationFunc func() time.Duration
	UndoLabel            string
	UndoLabelFunc        func() string
	BusyLabel            string
	BusyLabelFunc        func() string
	SuccessLabel         string
	SuccessLabelFunc     func() string
	FailureLabel         string
	FailureLabelFunc     func() string
	StateFunc            func() *UndoButtonState
	OnCommit             func(ticket uint64)
}

// UndoButtonPhase describes a waiting window or a caller-reported action result.
type UndoButtonPhase int

const (
	// UndoIdle is ready to open a new waiting window.
	UndoIdle UndoButtonPhase = iota
	// UndoPending allows another activation or focused Escape to cancel.
	UndoPending
	// UndoCommitting waits for the host's receipt and blocks activation.
	UndoCommitting
	// UndoSucceeded displays a success receipt, never inferred from elapsed time.
	UndoSucceeded
	// UndoFailed displays a failed receipt; activation starts a fresh window.
	UndoFailed
)

// UndoButtonState retains one button's state with its original object and window.
// The zero value is ready. Do not copy an active state or share it between
// controls. Methods run on the UI thread. Native unmount resets feedback and
// invalidates outstanding tickets. Host work and authoritative object changes
// remain caller-owned.
type UndoButtonState struct {
	phase      UndoButtonPhase
	ticket     uint64
	start      time.Time
	duration   time.Duration
	feedbackAt time.Time
	settled    bool
	phaseSig   *ui.Signal[UndoButtonPhase]
	settledSig *ui.Signal[bool]
	revSig     *ui.Signal[uint64]
	mount      *undoButtonMount
}

func (st *UndoButtonState) ensureSignals() {
	if st.phaseSig == nil {
		st.phaseSig = ui.NewSignal(st.phase).OwnedWrite()
		st.settledSig = ui.NewSignal(st.settled).OwnedWrite()
		st.revSig = ui.NewSignal(uint64(0)).OwnedWrite()
	}
}

func (st *UndoButtonState) publish() {
	if st.phaseSig == nil {
		return
	}
	st.phaseSig.Set(st.phase)
	st.settledSig.Set(st.settled)
	st.revSig.Set(st.revSig.Peek() + 1)
}

// Phase returns the current phase reactively. A nil state is idle.
func (st *UndoButtonState) Phase() UndoButtonPhase {
	if st == nil {
		return UndoIdle
	}
	st.ensureSignals()
	return st.phaseSig.Get()
}

func (st *UndoButtonState) phasePeek() UndoButtonPhase {
	if st == nil {
		return UndoIdle
	}
	return st.phase
}

// Settled reports reactively that success feedback has finished. The host may
// now collapse the original row, remove its object, or Reset a reusable
// standalone action. It stays true until reset.
func (st *UndoButtonState) Settled() bool {
	if st == nil {
		return false
	}
	st.ensureSignals()
	return st.settledSig.Get()
}

func (st *UndoButtonState) settledPeek() bool {
	return st != nil && st.settled
}

// Complete accepts only the current committing ticket. A nil error shows
// success; an error shows retryable failure. Stale and duplicate receipts return
// false. This updates presentation only; the host owns the actual result and
// error details.
func (st *UndoButtonState) Complete(ticket uint64, err error) bool {
	if st == nil || st.phase != UndoCommitting || ticket == 0 || st.ticket != ticket {
		return false
	}
	st.phase = UndoSucceeded
	if err != nil {
		st.phase = UndoFailed
	}
	st.feedbackAt = time.Time{}
	st.publish()
	return true
}

// Reset immediately returns to idle and invalidates previous attempt tickets.
// It does not cancel host I/O or reverse an already submitted action.
func (st *UndoButtonState) Reset() {
	if st == nil {
		return
	}
	st.ticket = 0
	st.phase, st.start, st.duration, st.feedbackAt, st.settled = UndoIdle, time.Time{}, 0, time.Time{}, false
	st.publish()
}

// Close detaches the mounted button and invalidates its outstanding ticket.
// Call it on the UI thread when retiring the action. The state can be mounted
// again.
func (st *UndoButtonState) Close() {
	if st == nil {
		return
	}
	if st.mount != nil {
		m := st.mount
		st.mount = nil
		if m.state == st {
			m.state = nil
			m.stopTimers()
		}
	}
	st.Reset()
}

type undoButtonMount struct {
	state             *UndoButtonState
	announcedPhase    UndoButtonPhase
	drain             hold.RetractTracker
	drainColor        s.Color
	cancelDeadline    func()
	cancelFeedback    func()
	deadlineScheduled uint64
}

func (m *undoButtonMount) stopTimers() {
	if m.cancelDeadline != nil {
		m.cancelDeadline()
		m.cancelDeadline = nil
	}
	if m.cancelFeedback != nil {
		m.cancelFeedback()
		m.cancelFeedback = nil
	}
	m.deadlineScheduled = 0
}

func (m *undoButtonMount) detach() {
	m.stopTimers()
	if m.state != nil && m.state.mount == m {
		st := m.state
		m.state = nil
		st.mount = nil
		st.Reset()
	}
	m.state = nil
	m.drain.Clear()
}

// UndoButton renders a native action whose full face fills from bottom to top
// during its undo window. A click, Enter or Space starts the window; another
// activation cancels it. Focused Escape also cancels. Hiding, leaving the
// viewport, window hiding, disabling or changing Duration cancels a pending
// window. Hover and blur do not pause it. Nil state or OnCommit disables the
// control.
//
// It shares Style and reserves the largest label width across phases.
// Icon defaults to Timer; pending uses Undo2 and success uses Check. Reduced
// motion retains the essential timed fill without feathered crest or press
// movement. Use only OnCommit for the action, never the returned element's
// OnClick.
func UndoButton[S ui.StringValue](state *UndoButtonState, label S, o UndoButtonOptions) ui.Element {
	c := ui.Current()
	readLabel, _, _ := readers.String(label)
	return mountUndoButton(c, state, readLabel, o)
}

func mountUndoButton(c *ui.Context, state *UndoButtonState, readLabel func() string, o UndoButtonOptions) ui.Element {
	sr := resolveStyleReaders(o.Style)
	pace := motion.PaceOf(motion.CadenceInteractive)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	readState := func() *UndoButtonState {
		if o.StateFunc != nil {
			return o.StateFunc()
		}
		return state
	}
	peekState := func() *UndoButtonState { return ui.Untrack(readState) }

	readDuration := func() time.Duration {
		d := o.Duration
		if o.DurationFunc != nil {
			d = o.DurationFunc()
		}
		if d <= 0 {
			d = 2500 * time.Millisecond
		}
		return d
	}
	readFeedback := func() time.Duration {
		d := o.FeedbackDuration
		if o.FeedbackDurationFunc != nil {
			d = o.FeedbackDurationFunc()
		}
		if d <= 0 {
			d = 600 * time.Millisecond
		}
		return d
	}

	readPhase := func() UndoButtonPhase {
		st := readState()
		if st == nil {
			return UndoIdle
		}
		return st.Phase()
	}
	peekPhase := func() UndoButtonPhase {
		return peekState().phasePeek()
	}
	readRev := func() uint64 {
		st := readState()
		if st == nil {
			return 0
		}
		st.ensureSignals()
		return st.revSig.Get()
	}

	readExplicitDis := func() bool {
		return sr.disabled() || readState() == nil || o.OnCommit == nil
	}
	peekExplicitDis := func() bool {
		return ui.Untrack(sr.disabled) || peekState() == nil || o.OnCommit == nil
	}
	readBusy := func() bool {
		return sr.busy() || readPhase() == UndoCommitting
	}
	peekBusy := func() bool {
		return ui.Untrack(sr.busy) || peekPhase() == UndoCommitting
	}
	readEffectiveDis := func() bool {
		return readExplicitDis() || readPhase() == UndoSucceeded
	}
	peekEffectiveDis := func() bool {
		return peekExplicitDis() || peekPhase() == UndoSucceeded
	}

	staticBusy := sr.busyStatic
	b := motionButtonBase(ui.RoleButton, staticBusy)
	b.Style(s.AlignSelf(s.Start))

	alive := true
	m := &undoButtonMount{}
	if initSt := peekState(); initSt != nil {
		initSt.ensureSignals()
		if initSt.mount != nil && initSt.mount != m {
			initSt.Close()
		}
		m.state = initSt
		m.announcedPhase = initSt.phasePeek()
		initSt.mount = m
	}

	hoveredSig := ui.NewSignal(false).OwnedWrite()
	attachHoverProbe(b, hoveredSig.Set, nil)

	var pressedDown bool
	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pressedDown = true
			}
		case ui.PointerRelease, ui.PointerCancel:
			if ev.Kind == ui.PointerCancel || ev.Button == 0 {
				pressedDown = false
			}
		}
	})

	effStyle := o.Style
	effStyle.Disabled = false
	effStyle.DisabledFunc = readEffectiveDis
	effStyle.Busy = false
	effStyle.BusyFunc = readBusy
	if staticBusy {
		effStyle.Busy = true
		effStyle.BusyFunc = nil
	}

	probe := observeButton(b, false, peekEffectiveDis, nil)
	inherited := disabledAfterLayout(b)
	tokens := probe.Tokens()
	styleButtonInternal(b, effStyle, styleInternalOpts{
		probe:            probe,
		applySize:        true,
		skipReleaseGuard: true,
		overrideFace: func(tok *theme.Tokens, variant Variant, selected, busy, reduced bool) (s.Attr, bool) {
			phase := readPhase()
			if phase == UndoSucceeded && !readExplicitDis() {
				return s.Of(
					s.Background(s.Transparent),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(s.Transparent),
					s.TextColor(tok.Status.Success.Text),
					s.Hover(s.Background(s.Transparent), s.BorderColor(s.Transparent)),
					s.Pressed(s.Background(s.Transparent), s.BorderColor(s.Transparent), s.Scale(1)),
					s.Disabled(
						s.Background(s.Transparent),
						s.BorderColor(s.Transparent),
						s.TextColor(tok.Status.Success.Text),
						s.Scale(1),
					),
				), true
			}
			if phase == UndoPending && o.Style.IconOnly && variant != Primary {
				eStyle := o.Style
				eStyle.Variant = variant
				eStyle.Selected = selected
				baseAttr := buildButtonFaceAttr(*tok, eStyle, variant, selected, busy, reduced, false, false)
				if tok.Traits.FlatRestingSurfaces {
					return s.Of(
						baseAttr,
						s.Background(tok.Surface.Canvas),
						s.BorderColor(tok.Border.Subtle),
						s.Hover(s.Background(tok.Surface.Canvas), s.BorderColor(tok.Action.GhostBorderHover)),
					), true
				}
				return s.Of(
					baseAttr,
					s.Background(tok.Action.GhostPressed),
					s.Hover(s.Background(tok.Action.GhostPressed)),
				), true
			}
			return s.Attr{}, false
		},
	})

	schedDis := readers.Pair[bool]{
		Read:   func() bool { return readEffectiveDis() || sr.busy() },
		Sample: func() bool { return peekEffectiveDis() || ui.Untrack(sr.busy) },
	}
	sched := mount.NewScheduler(b, mount.SchedulerOptions{Disabled: schedDis})

	inView := b.InView(ui.InViewOptions{})
	seenInView := inView.Peek()

	var canvas ui.Element
	repaintCanvas := func() {
		if canvas.Valid() {
			canvas.Repaint()
		}
	}

	var pressEpoch uint64
	var allow func() bool
	if o.StateFunc != nil {
		allow = mount.GuardPress(b, probe, func() uint64 { return pressEpoch }, nil).AllowClick
	} else {
		guard := mount.GuardRelease(b, probe.IsDisabledSync)
		allow = func() bool { return !guard.ConsumeBlocked() && !probe.IsDisabledSync() }
	}

	ui.OnCleanup(func() {
		alive = false
		sched.Close()
		m.detach()
	})

	labelsMemo := readers.Memo(func() [5]string {
		loc := i18n.ResolveLocaleIn(c)
		lbl := readLabel()
		undoLbl := o.UndoLabel
		if o.UndoLabelFunc != nil {
			undoLbl = o.UndoLabelFunc()
		}
		busyLbl := o.BusyLabel
		if o.BusyLabelFunc != nil {
			busyLbl = o.BusyLabelFunc()
		}
		okLbl := o.SuccessLabel
		if o.SuccessLabelFunc != nil {
			okLbl = o.SuccessLabelFunc()
		}
		failLbl := o.FailureLabel
		if o.FailureLabelFunc != nil {
			failLbl = o.FailureLabelFunc()
		}
		out := [5]string{lbl, undoLbl, busyLbl, okLbl, failLbl}
		keys := [5]string{"", "undoAction", "undoBusy", "undoSuccess", "undoFailure"}
		for i := 1; i < len(out); i++ {
			if out[i] != "" {
				continue
			}
			var args map[string]any
			if i == 1 {
				args = map[string]any{"action": lbl}
			}
			out[i] = i18n.TextFor(loc, keys[i], args)
		}
		return out
	})

	readShown := func() string {
		p := readPhase()
		if p < 0 || int(p) >= 5 {
			p = UndoIdle
		}
		return labelsMemo.Get()[p]
	}

	readIcon := func() *ui.SVG {
		switch readPhase() {
		case UndoPending:
			return icons.Undo2()
		case UndoSucceeded:
			return icons.Check()
		case UndoFailed:
			return icons.TriangleAlert()
		default:
			if o.IconFunc != nil {
				if ic := o.IconFunc(); ic != nil {
					return ic
				}
			}
			if o.Icon != nil {
				return o.Icon
			}
			return icons.Timer()
		}
	}

	b.Label(readShown).Tooltip(readShown).Description(func() string {
		if readPhase() == UndoPending {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "undoHint", map[string]any{
				"seconds": readDuration().Seconds(),
			})
		}
		return ""
	})

	if !o.Style.IconOnly {
		b.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			padding, gap := sizeSpacing(o.Style.Size, tok)
			fontSize := buttonFontSize(*tok, o.Style)
			labels := labelsMemo.Get()
			var width float32
			for _, text := range labels {
				width = max(width, measureButtonLabelWidth(c, tok, text, fontSize))
			}
			return s.MinWidth(width + o.Style.Size.IconSize() + gap + 2*padding + 2)
		}))
	}

	renderContentInternal(b, readShown, true, ui.Untrack(readShown), Options{
		Style:    effStyle,
		IconFunc: readIcon,
		Progress: true,
	}, nil)

	b.Children(func() {
		canvas = ui.Box().
			Style(paintutil.UnderlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})

	cancelPending := func(st *UndoButtonState, clearDrain bool) {
		m.stopTimers()
		sched.CancelAll()
		if clearDrain {
			m.drain.Clear()
		}
		if st != nil && st.phasePeek() == UndoPending {
			st.Reset()
		}
		repaintCanvas()
	}

	b.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyEscape || ev.Mods != 0 {
			return false
		}
		st := peekState()
		if st.phasePeek() != UndoPending {
			return false
		}
		cancelPending(st, false)
		return true
	})

	b.OnClick(func() {
		st := peekState()
		if st == nil || peekBusy() || peekEffectiveDis() || !allow() {
			return
		}
		switch st.phasePeek() {
		case UndoIdle, UndoFailed:
			dur := readers.UntrackValue(readDuration)
			m.stopTimers()
			sched.CancelAll()
			st.Reset()
			st.ticket = allocateUndoTicket()
			st.phase = UndoPending
			st.start = c.Now()
			st.duration = dur
			st.publish()
		case UndoPending:
			cancelPending(st, false)
		}
	})

	scheduleDeadline := func(st *UndoButtonState) {
		if st == nil || st.phasePeek() != UndoPending || m.deadlineScheduled == st.ticket {
			return
		}
		m.stopTimers()
		ticket := st.ticket
		m.deadlineScheduled = ticket
		remaining := st.duration - c.Now().Sub(st.start)
		fire := func() {
			m.cancelDeadline = nil
			if !alive || peekState() != st || st.phasePeek() != UndoPending || st.ticket != ticket {
				return
			}
			visOK := (!seenInView || inView.Peek()) && !winHidden.Peek()
			if peekExplicitDis() || ui.Untrack(sr.busy) || probe.IsDisabledSync() || !visOK || st.duration != readers.UntrackValue(readDuration) {
				cancelPending(st, true)
				return
			}
			if sched.Disabled() {
				cancelPending(st, true)
				return
			}
			// Offer the ticket once via Scheduler; if disabled right before
			// dispatch, reset immediately so re-enabling cannot replay it.
			committed := false
			sched.Schedule(func() {
				if !alive || peekState() != st || st.phasePeek() != UndoPending || st.ticket != ticket {
					return
				}
				committed = true
				st.phase = UndoCommitting
				st.publish()
				if o.OnCommit != nil {
					o.OnCommit(ticket)
				}
			})
			c.Post(func() {
				if alive && !committed && peekState() == st && st.phasePeek() == UndoPending && st.ticket == ticket {
					cancelPending(st, true)
				}
			})
		}
		if remaining <= 0 {
			fire()
			return
		}
		m.cancelDeadline = c.After(remaining, fire)
	}

	scheduleFeedback := func(st *UndoButtonState, fbDur time.Duration) {
		if st == nil || st.phasePeek() != UndoSucceeded || st.settledPeek() {
			return
		}
		if m.cancelFeedback != nil {
			return
		}
		if st.feedbackAt.IsZero() {
			st.feedbackAt = c.Now().Add(fbDur)
		}
		remaining := st.feedbackAt.Sub(c.Now())
		finish := func() {
			m.cancelFeedback = nil
			if !alive || peekState() != st || st.phasePeek() != UndoSucceeded || st.settledPeek() {
				return
			}
			st.settled = true
			st.publish()
		}
		if remaining <= 0 {
			finish()
			return
		}
		m.cancelFeedback = c.After(remaining, finish)
	}

	type undoWatchSnap struct {
		tok       *theme.Tokens
		st        *UndoButtonState
		phase     UndoButtonPhase
		settled   bool
		rev       uint64
		duration  time.Duration
		feedback  time.Duration
		expDis    bool
		busy      bool
		probeDis  bool
		inView    bool
		winHidden bool
		winActive bool
		reduced   bool
		pace      motion.FramePace
		hovered   bool
		variant   Variant
	}

	readers.WatchSnapshot(func() undoWatchSnap {
		tok := tokens.Get()
		st := readState()
		return undoWatchSnap{
			tok:       tok,
			st:        st,
			phase:     readPhase(),
			settled:   st != nil && st.Settled(),
			rev:       readRev(),
			duration:  readDuration(),
			feedback:  readFeedback(),
			expDis:    readExplicitDis(),
			busy:      sr.busy(),
			probeDis:  inherited() && !readEffectiveDis(),
			inView:    inView.Get(),
			winHidden: winHidden.Get(),
			winActive: winActive.Get(),
			reduced:   sr.reduced.Get(),
			pace:      pace.Get(),
			hovered:   hoveredSig.Get(),
			variant:   sr.variant(),
		}
	}, func(next, prev undoWatchSnap) {
		if !alive {
			return
		}
		if next.tok != prev.tok && prev.tok != nil {
			repaintCanvas()
		}
		if next.inView {
			seenInView = true
		}
		if m.state != next.st {
			pressEpoch++
			m.detach()
			sched.CancelAll()
			if next.st != nil {
				next.st.ensureSignals()
				if next.st.mount != nil && next.st.mount != m {
					next.st.Close()
				}
				next.st.Reset()
				next.st.mount = m
				m.state = next.st
				m.announcedPhase = next.st.phasePeek()
			}
			repaintCanvas()
			return
		}

		st := next.st
		visOK := (!seenInView || next.inView) && !next.winHidden
		if st != nil {
			if next.phase == UndoPending {
				if next.busy || next.expDis || next.probeDis || !visOK || st.duration != next.duration {
					cancelPending(st, true)
					return
				}
				scheduleDeadline(st)
			} else {
				if m.cancelDeadline != nil {
					m.cancelDeadline()
					m.cancelDeadline = nil
				}
				m.deadlineScheduled = 0
			}

			if next.phase == UndoSucceeded && !next.settled && visOK {
				scheduleFeedback(st, next.feedback)
			} else if m.cancelFeedback != nil {
				m.cancelFeedback()
				m.cancelFeedback = nil
			}
		}

		if m.announcedPhase != next.phase {
			shown := ui.Untrack(readShown)
			if shown != "" {
				c.Announce(shown)
			}
			m.announcedPhase = next.phase
		}

		tok := tokens.Peek()
		vStyle := o.Style
		vStyle.Variant = next.variant
		switch next.phase {
		case UndoPending:
			if st != nil {
				m.drain.TrackActive(st.start, st.duration)
				m.drainColor = undoFillColor(*tok, vStyle, next.phase, pressedDown)
			}
		case UndoCommitting, UndoSucceeded:
			m.drain.Clear()
		case UndoIdle:
			allow := !next.reduced && !next.busy && !next.expDis && !next.probeDis && visOK && next.winActive
			m.drain.Sync(c.Now(), allow, false, undoDrainBaseDuration, undoDrainExtraDuration)
		default:
			m.drain.Clear()
		}
		repaintCanvas()
	})

	drawPacedButtonCanvas(canvas, pace, func(p *ui.Painter, bounds ui.Rect) bool {
		if !paintutil.VisibleOverlap(bounds, p.Visible()) {
			return false
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		vStyle := o.Style
		vStyle.Variant = readers.UntrackValue(sr.variant)
		radius := buttonRadius(*tok, vStyle)
		phase := peekPhase()
		st := peekState()

		switch phase {
		case UndoPending, UndoCommitting, UndoSucceeded:
			fraction := float32(1)
			if phase == UndoPending {
				if p.Disabled() || st == nil || st.duration <= 0 {
					return false
				}
				fraction = min(max(float32(p.Now().Sub(st.start))/float32(st.duration), 0), 1)
			}
			color := undoFillColor(*tok, vStyle, phase, pressedDown)
			drawUndoReservoir(p, bounds, radius, fraction, color, !sr.reduced.Peek())
			strokeBorder := s.Transparent
			if tok.Traits.StrokeElevation {
				strokeBorder = undoOLEDActiveBorder(*tok, vStyle, phase, hoveredSig.Peek() && !p.Disabled(), pressedDown && !p.Disabled())
			} else if phase == UndoSucceeded {
				strokeBorder = tok.Status.Success.Border
			}
			if strokeBorder.A > 0 {
				p.Border(bounds, strokeBorder, theme.BorderWidthBase, radius)
			}
			return phase == UndoPending && fraction < 1 && !winHidden.Peek() && winActive.Peek()

		case UndoIdle:
			drainStart, drainDur, drainFrom := m.drain.RetractTiming()
			if drainStart.IsZero() || drainDur <= 0 {
				return false
			}
			if !paintutil.PaintActive(c, bounds, p.Visible()) || p.Disabled() || sr.reduced.Peek() {
				return false
			}
			t := min(max(float32(p.Now().Sub(drainStart))/float32(drainDur), 0), 1)
			if t >= 1 {
				return false
			}
			fraction, fillFade, wellFade := hold.RetractSample(drainFrom, t)
			hovered := hoveredSig.Peek() && !p.Disabled()
			pressed := pressedDown && !p.Disabled()
			fadeWellBg := s.Transparent
			fadeWellBorder := s.Transparent
			if vStyle.IconOnly && vStyle.Variant != Primary && !hovered && !pressed {
				if tok.Traits.StrokeElevation {
					fadeWellBorder = tok.Border.Subtle
				} else {
					fadeWellBg = tok.Action.GhostPressed
				}
			}
			if fadeWellBg.A > 0 {
				if well := theme.ScaleAlpha(paintutil.Color(p.Theme(), fadeWellBg), wellFade); well.A > 0 {
					p.Clip(bounds, radius, func() {
						p.Fill(bounds, well, 0)
					})
				}
			}
			drawUndoReservoir(p, bounds, radius, fraction, theme.ScaleAlpha(paintutil.Color(p.Theme(), m.drainColor), fillFade), true)
			strokeBorder := s.Transparent
			if tok.Traits.StrokeElevation && (hovered || pressed || (vStyle.Variant != Quiet && !vStyle.IconOnly)) {
				strokeBorder = undoOLEDActiveBorder(*tok, vStyle, UndoIdle, hovered, pressed)
			}
			if strokeBorder.A > 0 {
				p.Border(bounds, strokeBorder, theme.BorderWidthBase, radius)
			} else if fadeWellBorder.A > 0 {
				if wb := theme.ScaleAlpha(paintutil.Color(p.Theme(), fadeWellBorder), wellFade); wb.A > 0 {
					p.Border(bounds, wb, theme.BorderWidthBase, radius)
				}
			}
			return true
		}
		return false
	})

	return b
}

func undoFillColor(tok theme.Tokens, style Style, phase UndoButtonPhase, pressed bool) s.Color {
	color := tok.Selection.SurfacePressed
	if tok.Traits.FlatRestingSurfaces {
		color = tok.Border.Hairline
	}
	switch {
	case phase == UndoSucceeded:
		color = tok.Status.Success.Surface
		if tok.Traits.FlatRestingSurfaces {
			color = tok.Status.Success.SurfaceHover
		}
	case style.Variant == Primary:
		color = tok.Action.PrimaryPressed
		if pressed {
			color = tok.Action.PrimaryHover
		}
	case style.Variant == Danger:
		color = tok.Action.DangerSurfacePressed
	}
	return color
}

func drawUndoReservoir(p *ui.Painter, bounds ui.Rect, radius, fraction float32, color s.Color, feathered bool) {
	color = paintutil.Color(p.Theme(), color)
	if fraction <= 0 || bounds.W <= 0 || bounds.H <= 0 || color.A == 0 {
		return
	}
	f := min(max(fraction, 0), 1)
	p.Clip(bounds, radius, func() {
		if f >= 1 {
			p.Fill(bounds, color, 0)
			return
		}
		if feathered {
			feather := min(max(bounds.H*0.24, 5), 9)
			totalH := bounds.H + feather
			dy := totalH * (1 - f)
			pStop := feather / totalH
			var stops [4]ui.GradientStop
			stops[0] = ui.GradientStop{At: 0, Color: paintutil.TransparentOf(color)}
			for i := 1; i <= 2; i++ {
				u := float32(i) / 3
				stops[i] = ui.GradientStop{At: u * pStop, Color: theme.ScaleAlpha(color, hold.Smoothstep(u))}
			}
			stops[3] = ui.GradientStop{At: pStop, Color: color}
			p.Transform(ui.Translation(0, dy), func() {
				p.FillGradient(
					ui.Rect{X: bounds.X, Y: bounds.Y - feather, W: bounds.W, H: totalH},
					ui.LinearGradient{Angle: 180, Stops: stops[:]},
					0,
				)
			})
			return
		}
		// A translated solid edge can quantize consecutive frames to the
		// same coverage. Antialias just the pixel crossed by the waterline.
		halfPixel := 0.5 / max(bounds.H*p.Scale(), 1)
		p.FillGradient(bounds, ui.LinearGradient{
			Angle: 180, From: paintutil.TransparentOf(color), To: color,
			Start: 1 - f - halfPixel, End: 1 - f + halfPixel,
		}, 0)
	})
}

func undoOLEDActiveBorder(tok theme.Tokens, style Style, phase UndoButtonPhase, hovered, pressed bool) s.Color {
	if phase == UndoSucceeded {
		return tok.Status.Success.Border
	}
	switch {
	case style.Variant == Primary:
		return s.Transparent
	case style.Variant == Danger:
		return tok.Action.DangerBorder
	case style.IconOnly || style.Variant == Quiet:
		if pressed {
			return tok.Action.GhostBorderPressed
		}
		if hovered {
			return tok.Action.GhostBorderHover
		}
		return tok.Border.Subtle
	default:
		if pressed {
			return tok.Action.SecondaryBorderPressed
		}
		if hovered {
			return tok.Action.SecondaryBorderHover
		}
		return tok.Action.SecondaryBorder
	}
}
