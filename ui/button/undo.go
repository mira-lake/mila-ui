package button

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	undoDrainBaseDuration  = 220 * time.Millisecond
	undoDrainExtraDuration = 100 * time.Millisecond
)

// UndoButtonOptions configures a delayed action with a reversible waiting window.
// Duration defaults to 2.5 seconds; FeedbackDuration defaults to 600 milliseconds.
// OnCommit receives a process-unique attempt ticket after the deadline passes
// while the button remains mounted and enabled. Report the result with
// UndoButtonState.Complete on the UI thread.
type UndoButtonOptions struct {
	Style            Style
	Icon             func() *ui.SVG
	Duration         time.Duration
	FeedbackDuration time.Duration
	UndoLabel        prop.Text
	BusyLabel        prop.Text
	SuccessLabel     prop.Text
	FailureLabel     prop.Text
	OnCommit         func(ticket uint64)
}

// UndoButton renders a native action whose full face fills from bottom to top
// during its undo window. A click, Enter or Space starts the window; another
// activation cancels it. Focused Escape also cancels. Hiding, leaving the
// viewport, window hiding, or disabling cancels a pending window. Hover and
// blur do not pause it. Nil state or OnCommit renders disabled safely.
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

func sameUndoLabels(a, b *[5]string) bool {
	return a != nil && b != nil && *a == *b
}

func mountUndoButton(c *ui.Context, state *UndoButtonState, readLabel func() string, o UndoButtonOptions) ui.Element {
	dur := o.Duration
	if dur <= 0 {
		dur = 2500 * time.Millisecond
	}
	fbDur := o.FeedbackDuration
	if fbDur <= 0 {
		fbDur = 600 * time.Millisecond
	}

	labelsMemo := readers.MemoFunc(func() *[5]string {
		loc := i18n.ResolveLocaleIn(c)
		lbl := readLabel()
		out := [5]string{
			lbl,
			prop.ReadText(o.UndoLabel),
			prop.ReadText(o.BusyLabel),
			prop.ReadText(o.SuccessLabel),
			prop.ReadText(o.FailureLabel),
		}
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
		return &out
	}, sameUndoLabels)

	face := undoFaceStyle(o.Style)
	if state == nil || o.OnCommit == nil {
		b := buttonface.DisabledBase(ui.RoleButton)
		b.Style(s.AlignSelf(s.Start))
		tokens := paintutil.ObserveTheme(b)
		buttonface.StyleButton(b, face, buttonface.StyleOpts{
			Tokens:          tokens,
			ApplySize:       true,
			SkipBusyControl: true,
			OverrideFace:    buttonface.DisabledFaceOverride(o.Style.IconOnly),
		})
		readIcon := func() *ui.SVG {
			if o.Icon != nil {
				if ic := o.Icon(); ic != nil {
					return ic
				}
			}
			return icons.Timer()
		}
		b.Label(readLabel).Tooltip(readLabel)
		if !o.Style.IconOnly {
			bindUndoMinWidth(c, b, tokens, face, labelsMemo)
		}
		buttonface.RenderContent(b, buttonface.LiveLabel(readLabel), buttonface.ContentOptions{
			Style: face,
			Icon:  readIcon,
		}, nil, nil)
		return b
	}

	pace := motion.PaceOf(motion.CadenceInteractive)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	alive := mount.Alive()

	b := ui.ButtonBase()
	b.Style(s.AlignSelf(s.Start))

	tokens := paintutil.ObserveTheme(b)
	effDis := buttonface.ObserveDisabled(b)
	reduced := motion.Reduced()

	m := &undoButtonMount{}
	state.ensureSignals()
	if state.mount != nil && state.mount != m {
		state.Close()
	}
	m.state = state
	m.announcedPhase = state.phasePeek()
	state.mount = m

	hoveredSig := ui.NewSignal(false).OwnedWrite()
	paintutil.HoverLayer(b, 0, hoveredSig.Set, nil)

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

	readBusy := func() bool {
		return prop.ReadBool(o.Style.Busy) || state.Phase() == UndoCommitting
	}
	peekBusy := func() bool {
		return readers.PeekBool(o.Style.Busy) || state.phasePeek() == UndoCommitting
	}
	readLocked := func() bool {
		return readBusy() || state.Phase() == UndoSucceeded
	}
	peekLocked := func() bool {
		return peekBusy() || state.phasePeek() == UndoSucceeded
	}

	effFace := face
	effFace.Busy = readBusy

	buttonface.StyleButton(b, effFace, buttonface.StyleOpts{
		Tokens:    tokens,
		Reduced:   reduced,
		Locked:    readLocked,
		TabStop:   prop.True,
		ApplySize: true,
		OverrideFace: func(tok *theme.Tokens, variant buttonface.Variant, selected, busy, red bool) (s.Attr, bool) {
			return undoOverrideFace(tok, face, variant, selected, busy, red, state.Phase())
		},
	})

	schedDis := readers.Pair[bool]{
		Read: func() bool { return effDis.Get() || prop.ReadBool(o.Style.Busy) || state.Phase() == UndoSucceeded },
		Sample: func() bool {
			return effDis.Peek() || readers.PeekBool(o.Style.Busy) || state.phasePeek() == UndoSucceeded
		},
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

	ui.OnCleanup(func() {
		sched.Close()
		m.detach()
	})

	readShown := func() string {
		p := state.Phase()
		if p < 0 || int(p) >= 5 {
			p = UndoIdle
		}
		return labelsMemo.Get()[p]
	}

	readIcon := func() *ui.SVG {
		switch state.Phase() {
		case UndoPending:
			return icons.Undo2()
		case UndoSucceeded:
			return icons.Check()
		case UndoFailed:
			return icons.TriangleAlert()
		default:
			if o.Icon != nil {
				if ic := o.Icon(); ic != nil {
					return ic
				}
			}
			return icons.Timer()
		}
	}

	b.Label(readShown).Tooltip(readShown).Description(func() string {
		if state.Phase() == UndoPending {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "undoHint", map[string]any{
				"seconds": dur.Seconds(),
			})
		}
		return ""
	})

	if !o.Style.IconOnly {
		bindUndoMinWidth(c, b, tokens, face, labelsMemo)
	}

	buttonface.RenderContent(b, buttonface.LiveLabel(readShown), buttonface.ContentOptions{
		Style:    effFace,
		Icon:     readIcon,
		Progress: true,
	}, nil, nil)

	b.Children(func() {
		canvas = ui.Box().
			Style(paintutil.UnderlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})

	cancelPending := func(clearDrain bool) {
		m.stopTimers()
		sched.CancelAll()
		if clearDrain {
			m.drain.Clear()
		}
		if state.phasePeek() == UndoPending {
			state.Reset()
		}
		repaintCanvas()
	}

	b.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyEscape || ev.Mods != 0 {
			return false
		}
		if state.phasePeek() != UndoPending {
			return false
		}
		cancelPending(false)
		return true
	})

	b.OnClick(func() {
		if !*alive || effDis.Peek() || peekLocked() {
			return
		}
		switch state.phasePeek() {
		case UndoIdle, UndoFailed:
			m.stopTimers()
			sched.CancelAll()
			state.Reset()
			state.ticket = allocateUndoTicket()
			state.phase = UndoPending
			state.start = c.Now()
			state.duration = dur
			state.publish()
		case UndoPending:
			cancelPending(false)
		}
	})

	scheduleDeadline := func() {
		if state.phasePeek() != UndoPending || m.deadlineScheduled == state.ticket {
			return
		}
		m.stopTimers()
		ticket := state.ticket
		m.deadlineScheduled = ticket
		remaining := state.duration - c.Now().Sub(state.start)
		fire := func() {
			m.cancelDeadline = nil
			if !*alive || m.state != state || state.phasePeek() != UndoPending || state.ticket != ticket {
				return
			}
			visOK := (!seenInView || inView.Peek()) && !winHidden.Peek()
			if effDis.Peek() || readers.PeekBool(o.Style.Busy) || !visOK {
				cancelPending(true)
				return
			}
			if sched.Disabled() {
				cancelPending(true)
				return
			}
			// Offer the ticket once via Scheduler; if disabled right before
			// dispatch, reset immediately so re-enabling cannot replay it.
			committed := false
			sched.Schedule(func() {
				if !*alive || m.state != state || state.phasePeek() != UndoPending || state.ticket != ticket {
					return
				}
				committed = true
				state.phase = UndoCommitting
				state.publish()
				o.OnCommit(ticket)
			})
			c.Post(func() {
				if *alive && !committed && m.state == state && state.phasePeek() == UndoPending && state.ticket == ticket {
					cancelPending(true)
				}
			})
		}
		if remaining <= 0 {
			fire()
			return
		}
		m.cancelDeadline = c.After(remaining, fire)
	}

	scheduleFeedback := func() {
		if state.phasePeek() != UndoSucceeded || state.settledPeek() || m.cancelFeedback != nil {
			return
		}
		if state.feedbackAt.IsZero() {
			state.feedbackAt = c.Now().Add(fbDur)
		}
		remaining := state.feedbackAt.Sub(c.Now())
		finish := func() {
			m.cancelFeedback = nil
			if !*alive || m.state != state || state.phasePeek() != UndoSucceeded || state.settledPeek() {
				return
			}
			state.settled = true
			state.publish()
		}
		if remaining <= 0 {
			finish()
			return
		}
		m.cancelFeedback = c.After(remaining, finish)
	}

	type undoWatchState struct {
		tokStamp  uint64
		phase     UndoButtonPhase
		settled   bool
		rev       uint64
		busy      bool
		effDis    bool
		inView    bool
		winHidden bool
		winActive bool
		reduced   bool
		pace      motion.FramePace
		hovered   bool
	}
	var (
		cur, prev undoWatchState
		inited    bool
		rev       uint64
	)
	readers.WatchUint64(func() uint64 {
		state.ensureSignals()
		next := undoWatchState{
			tokStamp:  paintutil.TokenStamp(tokens.Get()),
			phase:     state.Phase(),
			settled:   state.Settled(),
			rev:       state.revSig.Get(),
			busy:      prop.ReadBool(o.Style.Busy),
			effDis:    effDis.Get(),
			inView:    inView.Get(),
			winHidden: winHidden.Get(),
			winActive: winActive.Get(),
			reduced:   reduced.Get(),
			pace:      pace.Get(),
			hovered:   hoveredSig.Get(),
		}
		if !inited || next != cur {
			inited = true
			cur = next
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if !*alive {
			return
		}
		next := cur
		defer func() { prev = next }()

		if next.tokStamp != prev.tokStamp && prev.tokStamp != 0 {
			repaintCanvas()
		}
		if next.inView {
			seenInView = true
		}
		if m.state != state {
			if state.mount != nil && state.mount != m {
				m.stopTimers()
				sched.CancelAll()
				m.drain.Clear()
				repaintCanvas()
				return
			}
			m.detach()
			sched.CancelAll()
			state.ensureSignals()
			state.Reset()
			state.mount = m
			m.state = state
			m.announcedPhase = state.phasePeek()
			repaintCanvas()
			return
		}

		visOK := (!seenInView || next.inView) && !next.winHidden
		if next.phase == UndoPending {
			if next.busy || next.effDis || !visOK {
				cancelPending(true)
				return
			}
			scheduleDeadline()
		} else {
			if m.cancelDeadline != nil {
				m.cancelDeadline()
				m.cancelDeadline = nil
			}
			m.deadlineScheduled = 0
		}

		if next.phase == UndoSucceeded && !next.settled && visOK {
			scheduleFeedback()
		} else if m.cancelFeedback != nil {
			m.cancelFeedback()
			m.cancelFeedback = nil
		}

		if m.announcedPhase != next.phase {
			shown := ui.Untrack(readShown)
			if shown != "" {
				c.Announce(shown)
			}
			m.announcedPhase = next.phase
		}

		tok := tokens.Peek()
		switch next.phase {
		case UndoPending:
			m.drain.TrackActive(state.start, state.duration)
			m.drainColor = undoFillColor(tok, face, next.phase, pressedDown)
		case UndoCommitting, UndoSucceeded:
			m.drain.Clear()
		case UndoIdle:
			allow := !next.reduced && !next.busy && !next.effDis && visOK && next.winActive
			m.drain.Sync(c.Now(), allow, false, undoDrainBaseDuration, undoDrainExtraDuration)
		default:
			m.drain.Clear()
		}
		repaintCanvas()
	})

	buttonface.DrawPacedCanvas(canvas, pace, func(p *ui.Painter, bounds ui.Rect) bool {
		return drawUndoCanvas(p, bounds, undoPaintCtx{
			c:           c,
			m:           m,
			state:       state,
			style:       face,
			tokens:      tokens,
			reduced:     reduced,
			winHidden:   winHidden,
			winActive:   winActive,
			hoveredSig:  hoveredSig,
			pressedDown: &pressedDown,
		})
	})

	return b
}

func bindUndoMinWidth(c *ui.Context, b ui.Element, tokens ui.Reader[*theme.Tokens], style buttonface.Style, labelsMemo ui.Reader[*[5]string]) {
	b.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		padding, gap := buttonface.SizeSpacing(style.Size, tok)
		fontSize := buttonface.FontSize(tok, style)
		labels := labelsMemo.Get()
		var width float32
		for _, text := range *labels {
			width = max(width, buttonface.MeasureLabelWidth(c, tok, text, fontSize))
		}
		return s.MinWidth(width + style.Size.IconSize() + gap + 2*padding + 2)
	}))
}
