package undobutton

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	undoDrainBaseDuration  = 220 * time.Millisecond
	undoDrainExtraDuration = 100 * time.Millisecond
)

// Options configures a delayed action with a reversible waiting window.
// Duration defaults to 2.5 seconds; FeedbackDuration defaults to 600 milliseconds.
// OnCommit receives a process-unique attempt ticket once the waiting window
// expires, even if the button unmounted, scrolled away, lost focus, or became
// hidden or disabled after activation. Report the result with State.Complete on
// the UI thread.
type Options struct {
	// Style configures the button's visual variant, size, icon-only mode, and pill radius.
	Style button.Style
	// Icon returns an optional decorative leading SVG glyph for the idle state (defaults to Timer).
	Icon func() *ui.SVG
	// Duration sets the reversible waiting window before OnCommit fires (defaults to 2.5s).
	// Changing Duration does not alter an already running countdown.
	Duration time.Duration
	// FeedbackDuration sets the delay from success to Settled (default 600ms).
	// Success stays locked until removal or Reset. Failure waits for retry or Reset.
	FeedbackDuration time.Duration
	// UndoLabel overrides the localized label shown during the Pending undo window.
	UndoLabel prop.Text
	// BusyLabel overrides the localized label shown while Committing waits for State.Complete.
	BusyLabel prop.Text
	// SuccessLabel overrides the localized label shown after a successful receipt.
	SuccessLabel prop.Text
	// FailureLabel overrides the localized label shown after a failed receipt.
	FailureLabel prop.Text
	// OnCommit fires once with a unique attempt ticket when the pending window expires.
	// The callback captured at activation is used even if the button unmounts before the deadline.
	OnCommit func(ticket uint64)
}

// Button renders a native action whose full face fills from bottom to top
// during its undo window. A click, touch, Enter, or Space starts the window;
// only another activation of the button or State.Reset cancels it. Escape does
// not cancel and propagates normally. Scrolling out of view, collapsing a
// parent, unmounting, virtual recycling, hiding or deactivating the window,
// losing focus, disabling, changing Busy/Duration, or switching theme or locale
// do not cancel an active countdown. While disabled or Busy, user activation
// cannot cancel the countdown and the undo hint is hidden until the control is
// enabled again before the deadline; State.Reset still cancels immediately.
// Nil state or OnCommit renders disabled safely.
//
// It shares button.Style and reserves the largest label width across phases.
// Icon defaults to Timer; pending uses Undo2 and success uses Check. Reduced
// motion retains the essential timed fill without feathered crest or press
// movement. Use only OnCommit for the action, never the returned element's
// OnClick.
func Button[S ui.StringValue](state *State, label S, o Options) ui.Element {
	c := ui.Current()
	readLabel, _, _ := readers.String(label)
	return mountUndoButton(c, state, readLabel, o)
}

func sameUndoLabels(a, b *undoLabels) bool {
	return a != nil && b != nil && *a == *b
}

func mountUndoButton(c *ui.Context, state *State, readLabel func() string, o Options) ui.Element {
	dur := o.Duration
	if dur <= 0 {
		dur = 2500 * time.Millisecond
	}
	fbDur := o.FeedbackDuration
	if fbDur <= 0 {
		fbDur = 600 * time.Millisecond
	}

	labelsMemo := readers.MemoFunc(func() *undoLabels {
		loc := i18n.ResolveLocaleIn(c)
		lbl := readLabel()
		out := undoLabels{
			Idle:       lbl,
			Pending:    prop.ReadText(o.UndoLabel),
			Committing: prop.ReadText(o.BusyLabel),
			Succeeded:  prop.ReadText(o.SuccessLabel),
			Failed:     prop.ReadText(o.FailureLabel),
		}
		keys := undoLabels{Pending: "undoAction", Committing: "undoBusy", Succeeded: "undoSuccess", Failed: "undoFailure"}
		for i := int(Pending); i < len(out); i++ {
			if out[i] != "" {
				continue
			}
			var args map[string]any
			if Phase(i) == Pending {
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
	alive := mount.Alive()

	b := ui.ButtonBase()
	b.Style(s.AlignSelf(s.Start))

	tokens := paintutil.ObserveTheme(b)
	effDis := buttonface.ObserveDisabled(b)
	reduced := motion.Reduced()

	m := &undoButtonMount{}
	state.ensureSignals()
	m.attach(state)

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
		return prop.ReadBool(o.Style.Busy) || state.Phase() == Committing
	}
	peekBusy := func() bool {
		return readers.PeekBool(o.Style.Busy) || state.phasePeek() == Committing
	}
	readLocked := func() bool {
		return readBusy() || state.Phase() == Succeeded
	}
	peekLocked := func() bool {
		return peekBusy() || state.phasePeek() == Succeeded
	}

	effFace := face
	effFace.Busy = readBusy

	buttonface.StyleButton(b, effFace, buttonface.StyleOpts{
		Tokens:  tokens,
		Reduced: reduced,
		Locked:  readLocked,
		RetainFocus: func() bool {
			return state.Phase() == Committing || state.Phase() == Succeeded
		},
		TabStop:   prop.True,
		ApplySize: true,
		OverrideFace: func(tok *theme.Tokens, variant buttonface.Variant, selected, busy, red bool) (s.Attr, bool) {
			return undoOverrideFace(tok, face, variant, selected, busy, red, state.Phase())
		},
	})

	gate := overlay.TrackAvailability(b, effDis, nil)
	var canvas ui.Element
	repaintCanvas := func() {
		if canvas.Valid() {
			canvas.Repaint()
		}
	}

	ui.OnCleanup(func() {
		m.detach()
	})

	readShown := func() string {
		p := state.Phase()
		if p < 0 || p >= phaseCount {
			p = Idle
		}
		return labelsMemo.Get()[p]
	}

	readIcon := func() *ui.SVG {
		switch state.Phase() {
		case Pending:
			return icons.Undo2()
		case Succeeded:
			return icons.Check()
		case Failed:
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
		if state.Phase() == Pending && !effDis.Get() && !readBusy() {
			d := state.duration
			if d <= 0 {
				d = dur
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "undoHint", map[string]any{
				"seconds": d.Seconds(),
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

	b.OnKey(func(ev ui.KeyEvent) bool {
		return mount.RepeatActivation(ev)
	})

	blocked := mount.GuardTargetRelease(b, func() func() bool {
		if !*alive || m.state != state || !gate.Peek().CanAct() || peekLocked() {
			return func() bool { return false }
		}
		startRev := state.revSig.Peek()
		return func() bool {
			return *alive && m.state == state && gate.Peek().CanAct() && !peekLocked() && state.revSig.Peek() == startRev
		}
	})

	b.OnClick(func() {
		if blocked() || !*alive || m.state != state || !gate.Peek().CanAct() || peekLocked() {
			return
		}
		switch state.phasePeek() {
		case Idle, Failed:
			state.startCountdown(c, dur, fbDur, o.OnCommit)
		case Pending:
			state.Reset()
		}
	})

	type undoWatchState struct {
		tokStamp     uint64
		phase        Phase
		settled      bool
		rev          uint64
		busy         bool
		effDis       bool
		availability overlay.Availability
		reduced      bool
		pace         motion.FramePace
		hovered      bool
	}
	readers.WatchAny(func() any {
		state.ensureSignals()
		return undoWatchState{
			tokStamp:     paintutil.TokenStamp(tokens.Get()),
			phase:        state.Phase(),
			settled:      state.Settled(),
			rev:          state.revSig.Get(),
			busy:         prop.ReadBool(o.Style.Busy),
			effDis:       effDis.Get(),
			availability: gate.Get(),
			reduced:      reduced.Get(), pace: pace.Get(),
			hovered: hoveredSig.Get(),
		}
	}, func(nextRaw, prevRaw any) {
		if !*alive {
			return
		}
		next := nextRaw.(undoWatchState)
		prev, _ := prevRaw.(undoWatchState)

		if next.tokStamp != prev.tokStamp && prev.tokStamp != 0 {
			repaintCanvas()
		}
		if !b.Valid() || m.state != state {
			m.drain.Clear()
			repaintCanvas()
			return
		}

		if m.announcedPhase != next.phase {
			if next.availability.InView && !next.availability.Hidden {
				shown := ui.Untrack(readShown)
				if shown != "" {
					c.Announce(shown)
				}
			}
			m.announcedPhase = next.phase
		}

		tok := tokens.Peek()
		switch next.phase {
		case Pending:
			m.drain.TrackActive(state.start, state.duration)
			m.drainColor = undoFillColor(tok, face, next.phase, pressedDown)
		case Committing, Succeeded:
			m.drain.Clear()
		case Idle:
			allow := !next.reduced && !next.busy && !next.effDis && next.availability.CanAct()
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
			gate:        gate,
			hoveredSig:  hoveredSig,
			pressedDown: &pressedDown,
		})
	})

	return b
}

func bindUndoMinWidth(c *ui.Context, b ui.Element, tokens ui.Reader[*theme.Tokens], style buttonface.Style, labelsMemo ui.Reader[*undoLabels]) {
	b.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		padding, gap := buttonface.SizeSpacing(style.Size, tok)
		fontSize := buttonface.FontSize(tok, style)
		labels := labelsMemo.Get()
		var width float32
		for _, text := range *labels {
			width = max(width, buttonface.MeasureLabelWidth(c, tok, text, fontSize))
		}
		return s.Of(s.Width(width+style.Size.IconSize()+gap+2*padding+2), s.MinWidth(0), s.MaxWidth(s.Fill))
	}))
}
