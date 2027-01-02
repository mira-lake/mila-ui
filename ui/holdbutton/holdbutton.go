package holdbutton

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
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

const holdConfirmSettleDuration = 220 * time.Millisecond

type holdVisualMode uint8

const (
	holdVisualIdle holdVisualMode = iota
	holdVisualActive
	holdVisualRetract
	holdVisualSettle
)

type holdButtonMotion struct {
	retract       hold.RetractTracker
	fillCache     hold.FillCache
	confirmStart  time.Time
	base          s.Color
	fill          s.Color
	edge          s.Color
	crossfadeBase bool
}

// Options configures a deliberate, continuous press. Duration defaults
// to 0.6 seconds. ConfirmedLabel describes confirmation, not a business outcome.
// OnConfirm runs once at the threshold, after confirmed has been set to true,
// provided the button remains mounted and enabled.
type Options struct {
	// Style configures the button's visual variant, size, pill radius, and busy face.
	Style button.Style
	// Icon returns an optional decorative leading SVG glyph.
	Icon func() *ui.SVG
	// Duration sets the continuous hold threshold (defaults to 0.6s when non-positive).
	Duration time.Duration
	// ConfirmedLabel overrides the visible label after confirmation is reached.
	ConfirmedLabel prop.Text
	// OnConfirm runs once at threshold completion after confirmed becomes true.
	OnConfirm func()
}

// Button builds a native button which confirms only after one uninterrupted
// primary-pointer, Space or Enter hold. Early release, leaving the button,
// Escape, blur, hiding, or disabling cancels; a new press starts from zero.
// Reset confirmed to false after undo/failure or to permit another confirmation.
// Use OnConfirm for the action, never the returned element's OnClick.
func Button[S ui.StringValue](confirmed *ui.Signal[bool], label S, o Options) ui.Element {
	c := ui.Current()
	readLabel, _, _ := readers.String(label)
	return mountHoldButton(c, confirmed, readLabel, o)
}

func mountHoldButton(c *ui.Context, confirmed *ui.Signal[bool], readLabel func() string, o Options) ui.Element {
	dur := o.Duration
	if dur <= 0 {
		dur = overlay.HoldConfirmDuration
	}
	readDuration := func() time.Duration { return dur }

	face := holdFaceStyle(o.Style)
	if confirmed == nil {
		b := buttonface.DisabledBase(ui.RoleButton)
		b.Style(s.AlignSelf(s.Start))
		buttonface.StyleButton(b, face, buttonface.StyleOpts{
			ApplySize:       true,
			SkipBusyControl: true,
			OverrideFace:    buttonface.DisabledFaceOverride(o.Style.IconOnly),
		})
		b.Label(readLabel)
		if o.Style.IconOnly {
			b.Tooltip(readLabel)
		}
		buttonface.RenderContent(b, buttonface.LiveLabel(readLabel), buttonface.ContentOptions{
			Style: face,
			Icon:  o.Icon,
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

	hoveredSig := ui.NewSignal(false).OwnedWrite()
	paintutil.HoverLayer(b, 0, hoveredSig.Set, nil)

	visualModeSig := ui.NewSignal(holdVisualIdle).OwnedWrite()
	retractCrossfadeSig := ui.NewSignal(false).OwnedWrite()

	m := &holdButtonMotion{}
	gate := overlay.TrackAvailability(b, effDis, nil)
	readBusy := func() bool { return prop.ReadBool(o.Style.Busy) }
	peekBusy := func() bool { return readers.PeekBool(o.Style.Busy) }
	readLocked := func() bool { return confirmed.Get() || readBusy() }

	schedDis := readers.Pair[bool]{
		Read:   func() bool { return effDis.Get() || confirmed.Get() || readBusy() },
		Sample: func() bool { return effDis.Peek() || confirmed.Peek() || peekBusy() },
	}
	sched := mount.NewScheduler(b, mount.SchedulerOptions{Disabled: schedDis})

	buttonface.StyleButton(b, face, buttonface.StyleOpts{
		Tokens:      tokens,
		Reduced:     reduced,
		Locked:      readLocked,
		RetainFocus: confirmed.Get,
		TabStop:     prop.True,
		ApplySize:   true,
		OverrideFace: func(tok *theme.Tokens, variant buttonface.Variant, selected, busy, red bool) (s.Attr, bool) {
			return holdOverrideFace(tok, face, variant, selected, busy, red, confirmed.Get(), visualModeSig.Get(), retractCrossfadeSig.Get())
		},
	})

	var canvas ui.Element
	b.Children(func() {
		canvas = ui.Box().
			Style(paintutil.UnderlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	repaintCanvas := func() {
		if canvas.Valid() {
			canvas.Repaint()
		}
	}

	resetVisual := func() {
		m.retract.Clear()
		m.confirmStart = time.Time{}
		m.crossfadeBase = false
		retractCrossfadeSig.Set(false)
		if visualModeSig.Peek() != holdVisualIdle {
			visualModeSig.Set(holdVisualIdle)
			// Disabled paint already cleared the canvas before the layout
			// probe reported the change. Avoid requesting an extra frame.
			if !effDis.Peek() {
				repaintCanvas()
			}
		}
	}

	var firedThisTurn bool
	binding := hold.Bind(b, hold.Options{
		PressGuard: canvas,
		Duration:   readDuration,
		Disabled:   schedDis,
		CanAct:     func() bool { return gate.Peek().CanAct() && !sched.Disabled() },
		TrackHold: func() func() bool {
			env := overlay.TrackAvailability(b, effDis, nil)
			return func() bool {
				// Inactivity pauses paint but preserves an unfinished hold.
				a := env.Get()
				a.Inactive = false
				return a.CanAct()
			}
		},
		OnConfirm: func() {
			now := c.Now()
			animate := !reduced.Peek() && gate.Peek().CanAct()
			wasFocused := ui.Untrack(b.Focused)
			firedThisTurn = true
			sched.Schedule(func() {
				firedThisTurn = false
				if !*alive || !b.Valid() || (wasFocused && !ui.Untrack(b.Focused)) || !gate.Peek().CanAct() || confirmed.Peek() {
					return
				}
				confirmed.Set(true)
				m.retract.Clear()
				if animate && m.fill.A > 0 {
					m.confirmStart = now
					visualModeSig.Set(holdVisualSettle)
				} else {
					resetVisual()
				}
				retractCrossfadeSig.Set(false)
				if o.OnConfirm != nil {
					o.OnConfirm()
				}
				// If the host synchronously reset confirmed=false inside OnConfirm,
				// skip confirm-settle motion so zero settle frames are scheduled.
				if !confirmed.Peek() {
					resetVisual()
				}
				repaintCanvas()
			})
			c.Post(func() {
				firedThisTurn = false
			})
		},
	})

	readShown := func() string {
		if confirmed.Get() {
			if lbl := prop.ReadText(o.ConfirmedLabel); lbl != "" {
				return lbl
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "holdConfirmed", nil)
		}
		return readLabel()
	}

	readIcon := func() *ui.SVG {
		if confirmed.Get() {
			return icons.Check()
		}
		if o.Icon != nil {
			return o.Icon()
		}
		return nil
	}

	b.Label(readShown).Description(func() string {
		if readLocked() {
			return ""
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "holdHint", map[string]any{
			"seconds": dur.Seconds(),
		})
	})
	if o.Style.IconOnly {
		b.Tooltip(readShown)
	}

	buttonface.RenderContent(b, buttonface.LiveLabel(readShown), buttonface.ContentOptions{
		Style: face,
		Icon:  readIcon,
	}, nil, nil)

	paintutil.RepaintOnWindowState(canvas)

	type holdWatchState struct {
		tokStamp               uint64
		done                   bool
		start                  time.Time
		reduced                bool
		busy                   bool
		effDis                 bool
		inView, hidden, active bool
		selected               bool
	}
	shown := b.InView(ui.InViewOptions{})
	hidden, active := c.WindowHidden(), c.WindowActive()
	var next, previous holdWatchState
	readers.Watch(func() bool {
		next = holdWatchState{
			tokStamp: paintutil.TokenStamp(tokens.Get()),
			done:     confirmed.Get(),
			start:    binding.Start().Get(),
			reduced:  reduced.Get(),
			busy:     readBusy(),
			effDis:   effDis.Get(),

			// These dependencies only wake the visual state. Subscribing a
			// second paint probe here would post a frame after disabled paint.
			inView: shown.Get(), hidden: hidden.Get(), active: active.Get(),
			selected: prop.ReadBool(o.Style.Selected),
		}
		return next == previous
	}, func() {
		if !*alive {
			return
		}
		themeChanged := next.tokStamp != previous.tokStamp && previous.tokStamp != 0
		previous = next
		if themeChanged {
			repaintCanvas()
		}

		if next.effDis && !next.done {
			firedThisTurn = false
			binding.Cancel()
			sched.CancelAll()
			resetVisual()
			return
		}

		if next.busy && !next.done {
			firedThisTurn = false
		}

		visOK := gate.Peek().CanAct()

		if !next.done && !m.confirmStart.IsZero() {
			m.confirmStart = time.Time{}
		}

		if !next.start.IsZero() || (themeChanged && visualModeSig.Peek() != holdVisualIdle) {
			tok := tokens.Peek()
			m.base = holdBase(tok, face, next.selected, hoveredSig.Peek() && !next.effDis && !next.busy)
			m.fill, m.edge, _ = progressColors(tok, tok.Native, face.Variant)
		}
		if !next.start.IsZero() {
			firedThisTurn = false
			m.retract.TrackActive(next.start, binding.Duration())
			m.confirmStart = time.Time{}
			m.crossfadeBase = false
			retractCrossfadeSig.Set(false)
			visualModeSig.Set(holdVisualActive)
			repaintCanvas()
			return
		}

		if !m.confirmStart.IsZero() {
			if !next.done || next.reduced || next.effDis || !visOK || c.Now().Sub(m.confirmStart) >= holdConfirmSettleDuration {
				resetVisual()
			} else {
				visualModeSig.Set(holdVisualSettle)
				repaintCanvas()
			}
			return
		}

		allowRetract := !next.reduced && !next.effDis && !next.busy && visOK
		if m.retract.Sync(c.Now(), allowRetract, firedThisTurn || next.done, hold.DefaultRetractBase, hold.DefaultRetractExtra) {
			tok := tokens.Peek()
			target := buttonface.ResolveActionFace(tok, face.Variant, face.IconOnly, next.selected, false, hoveredSig.Peek(), false)
			targetBase := paintutil.Color(tok.Native, target.Background)
			m.crossfadeBase = m.base != targetBase
			retractCrossfadeSig.Set(m.crossfadeBase)
			visualModeSig.Set(holdVisualRetract)
			repaintCanvas()
			return
		}
		resetVisual()
	})

	canvas.Draw(func(p *ui.Painter, bounds ui.Rect) {
		drawHoldCanvas(p, bounds, holdPaintCtx{
			c:             c,
			alive:         alive,
			m:             m,
			style:         face,
			tokens:        tokens,
			reduced:       reduced,
			pace:          pace,
			gate:          gate,
			confirmed:     confirmed,
			hoveredSig:    hoveredSig,
			visualModeSig: visualModeSig,
			resetVisual:   resetVisual,
			binding:       binding,
			peekBusy:      peekBusy,
		})
	})

	return b
}
