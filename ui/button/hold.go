package button

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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
	binding       *ui.Signal[bool]
	retract       hold.RetractTracker
	confirmStart  time.Time
	base          s.Color
	fill          s.Color
	edge          s.Color
	crossfadeBase bool
}

// HoldButtonOptions configures a deliberate, continuous press. Duration defaults
// to 0.6 seconds. ConfirmedLabel describes confirmation, not a business outcome.
// OnConfirm runs once at the threshold, after confirmed has been set to true,
// provided the button remains mounted and enabled. ConfirmedFunc optionally
// swaps the bound *ui.Signal[bool] reactively while mounted, canceling any
// in-flight hold and clearing active motion.
type HoldButtonOptions struct {
	Style              Style
	Icon               *ui.SVG
	IconFunc           func() *ui.SVG
	Duration           time.Duration
	DurationFunc       func() time.Duration
	ConfirmedLabel     string
	ConfirmedLabelFunc func() string
	ConfirmedFunc      func() *ui.Signal[bool]
	OnConfirm          func()
}

// HoldButton builds a native button which confirms only after one uninterrupted
// primary-pointer, Space or Enter hold. Early release, leaving the button,
// Escape, blur, hiding, or disabling cancels; a new press starts from zero.
// Changing the bound confirmed signal via ConfirmedFunc cancels an in-flight
// hold and requires a fresh press. Reset confirmed to false after undo/failure
// or to permit another confirmation. Use OnConfirm for the action, never the
// returned element's OnClick.
func HoldButton[S ui.StringValue](confirmed *ui.Signal[bool], label S, o HoldButtonOptions) ui.Element {
	c := ui.Current()
	readLabel, _, _ := readers.String(label)
	return mountHoldButton(c, confirmed, readLabel, o)
}

func mountHoldButton(c *ui.Context, confirmed *ui.Signal[bool], readLabel func() string, o HoldButtonOptions) ui.Element {
	sr := resolveStyleReaders(o.Style)
	pace := motion.PaceOf(motion.CadenceInteractive)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	readSig := func() *ui.Signal[bool] {
		if o.ConfirmedFunc != nil {
			return o.ConfirmedFunc()
		}
		return confirmed
	}
	peekSig := func() *ui.Signal[bool] { return ui.Untrack(readSig) }

	readDuration := func() time.Duration {
		d := o.Duration
		if o.DurationFunc != nil {
			d = o.DurationFunc()
		}
		if d <= 0 {
			d = overlay.HoldConfirmDuration
		}
		return d
	}

	readDone := func() bool {
		sig := readSig()
		return sig != nil && sig.Get()
	}
	peekDone := func() bool {
		sig := peekSig()
		return sig != nil && sig.Peek()
	}
	readExplicitDis := func() bool {
		return sr.disabled() || readSig() == nil
	}
	peekExplicitDis := func() bool {
		return ui.Untrack(sr.disabled) || peekSig() == nil
	}
	readEffectiveDis := func() bool {
		return readExplicitDis() || readDone()
	}
	peekEffectiveDis := func() bool {
		return peekExplicitDis() || peekDone()
	}

	b := motionButtonBase(ui.RoleButton, sr.busyStatic)
	b.Style(s.AlignSelf(s.Start))

	alive := true
	ui.OnCleanup(func() { alive = false })

	hoveredSig := ui.NewSignal(false).OwnedWrite()
	attachHoverProbe(b, hoveredSig.Set, nil)

	visualModeSig := ui.NewSignal(holdVisualIdle).OwnedWrite()
	retractCrossfadeSig := ui.NewSignal(false).OwnedWrite()

	m := &holdButtonMotion{binding: peekSig()}
	inView := b.InView(ui.InViewOptions{})
	seenInView := inView.Peek()

	holdStyle := o.Style
	holdStyle.Disabled = false
	holdStyle.DisabledFunc = readEffectiveDis

	schedDis := readers.Pair[bool]{
		Read:   func() bool { return readEffectiveDis() || sr.busy() },
		Sample: func() bool { return peekEffectiveDis() || ui.Untrack(sr.busy) },
	}
	sched := mount.NewScheduler(b, mount.SchedulerOptions{Disabled: schedDis})

	var canvas ui.Element
	repaintCanvas := func() {
		if canvas.Valid() {
			canvas.Repaint()
		}
	}

	var binding *hold.Binding
	probe := observeButton(b, true, peekEffectiveDis, func(dis bool) {
		if !dis || peekDone() {
			return
		}
		wasActive := !binding.Start().Peek().IsZero()
		rs, _, _ := m.retract.RetractTiming()
		wasVisual := wasActive || !rs.IsZero() || !m.confirmStart.IsZero() || visualModeSig.Peek() != holdVisualIdle
		binding.Cancel()
		sched.CancelAll()
		m.retract.Clear()
		m.confirmStart = time.Time{}
		retractCrossfadeSig.Set(false)
		if visualModeSig.Peek() != holdVisualIdle {
			visualModeSig.Set(holdVisualIdle)
		}
		if wasVisual {
			repaintCanvas()
		}
	})
	tokens := probe.Tokens()

	styleButtonInternal(b, holdStyle, styleInternalOpts{
		probe:            probe,
		applySize:        true,
		skipReleaseGuard: true,
		overrideFace: func(tok *theme.Tokens, variant Variant, selected, busy, reduced bool) (s.Attr, bool) {
			done := readDone()
			explicitDis := readExplicitDis()
			mode := visualModeSig.Get()
			if done && !explicitDis {
				bg := tok.Status.Success.Surface
				ink := tok.Status.Success.Text
				borderW := theme.BorderWidthBase
				borderCol := tok.Status.Success.Border
				if variant == Quiet {
					borderW = 0
					borderCol = s.Transparent
				} else if mode == holdVisualSettle && variant == Danger {
					borderCol = s.Transparent
				}
				return s.Of(
					s.Background(bg),
					s.TextColor(ink),
					s.BorderWidth(borderW),
					s.BorderColor(borderCol),
					s.Hover(s.Background(bg), s.BorderColor(borderCol)),
					s.Pressed(s.Background(bg), s.BorderColor(borderCol), s.Scale(1)),
					s.Disabled(
						s.Background(bg),
						s.TextColor(ink),
						s.BorderWidth(borderW),
						s.BorderColor(borderCol),
						s.Scale(1),
					),
				), true
			}

			if mode == holdVisualActive {
				eff := o.Style
				eff.Variant = variant
				eff.Selected = selected
				baseAttr := buildButtonFaceAttr(*tok, eff, variant, selected, busy, reduced, false, false)
				switch variant {
				case Danger:
					base := tok.Action.DangerSurface
					return s.Of(
						baseAttr,
						s.Background(base),
						s.BorderColor(s.Transparent),
						s.Hover(s.Background(base), s.BorderColor(s.Transparent)),
						s.Pressed(s.Background(base), s.BorderColor(s.Transparent)),
					), true
				case Primary:
					base := tok.Action.Primary
					return s.Of(
						baseAttr,
						s.Background(base),
						s.Hover(s.Background(base)),
						s.Pressed(s.Background(base)),
					), true
				}
			}

			if mode == holdVisualRetract {
				eff := o.Style
				eff.Variant = variant
				eff.Selected = selected
				baseAttr := buildButtonFaceAttr(*tok, eff, variant, selected, busy, reduced, false, false)
				var extraBg, extraEdge s.Attr
				if retractCrossfadeSig.Get() {
					extraBg = s.Of(
						s.Background(s.Transparent),
						s.Hover(s.Background(s.Transparent)),
						s.Pressed(s.Background(s.Transparent)),
					)
				}
				if variant == Danger {
					extraEdge = s.Of(
						s.BorderColor(s.Transparent),
						s.Hover(s.BorderColor(s.Transparent)),
						s.Pressed(s.BorderColor(s.Transparent)),
					)
				}
				if extraBg != (s.Attr{}) || extraEdge != (s.Attr{}) {
					return s.Of(baseAttr, extraBg, extraEdge), true
				}
			}
			return s.Attr{}, false
		},
	})

	var firedThisTurn bool
	binding = hold.Bind(b, hold.Options{
		Duration: readDuration,
		Disabled: schedDis,
		OnConfirm: func() {
			capturedSig := peekSig()
			if capturedSig == nil {
				return
			}
			now := c.Now()
			animate := !sr.reduced.Peek() && (!seenInView || inView.Peek()) && !winHidden.Peek() && winActive.Peek()
			firedThisTurn = true
			sched.Schedule(func() {
				firedThisTurn = false
				if !alive || peekSig() != capturedSig || capturedSig.Peek() {
					return
				}
				capturedSig.Set(true)
				m.retract.Clear()
				if animate && m.fill.A > 0 {
					m.confirmStart = now
					visualModeSig.Set(holdVisualSettle)
				} else {
					m.confirmStart = time.Time{}
					visualModeSig.Set(holdVisualIdle)
				}
				retractCrossfadeSig.Set(false)
				if o.OnConfirm != nil {
					o.OnConfirm()
				}
				// If the host synchronously reset confirmed=false inside OnConfirm,
				// skip confirm-settle motion so zero settle frames are scheduled.
				if !capturedSig.Peek() {
					m.confirmStart = time.Time{}
					visualModeSig.Set(holdVisualIdle)
				}
				repaintCanvas()
			})
		},
	})

	readShown := func() string {
		if readDone() {
			lbl := o.ConfirmedLabel
			if o.ConfirmedLabelFunc != nil {
				lbl = o.ConfirmedLabelFunc()
			}
			if lbl == "" {
				lbl = i18n.TextFor(i18n.ResolveLocaleIn(c), "holdConfirmed", nil)
			}
			return lbl
		}
		return readLabel()
	}

	readIcon := func() *ui.SVG {
		if readDone() {
			return icons.Check()
		}
		if o.IconFunc != nil {
			return o.IconFunc()
		}
		return o.Icon
	}

	b.Label(readShown).Description(func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "holdHint", map[string]any{
			"seconds": readDuration().Seconds(),
		})
	})
	if o.Style.IconOnly {
		b.Tooltip(readShown)
	}

	contentOpts := Options{
		Style:    holdStyle,
		IconFunc: readIcon,
	}
	renderContentInternal(b, readShown, true, ui.Untrack(readShown), contentOpts, nil)

	b.Children(func() {
		canvas = ui.Box().
			Style(paintutil.UnderlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})

	paintutil.RepaintOnWindowState(canvas)

	resolveHoldColors := func(tok *theme.Tokens, native *ui.Theme, style Style, hovered bool) (base, fill, edge, strokeBorder s.Color) {
		if native == nil {
			native = tok.Native
		}
		base, _, _ = resolveActionFace(*tok, style, false, hovered, false)
		fill = tok.Selection.SurfacePressed
		edge = s.Color{}
		strokeBorder = s.Transparent
		switch style.Variant {
		case Danger:
			base = tok.Action.DangerSurface
			strokeBorder = tok.Action.DangerBorder
			fill = tok.Action.DangerSurfaceHover
			if tok.Traits.FlatRestingSurfaces {
				fill = tok.Action.DangerSurfacePressed
			}
			edge = tok.Status.Danger.Mark
		case Primary:
			base = tok.Action.Primary
			fill = tok.Action.PrimaryPressed
		}
		return paintutil.Color(native, base), paintutil.Color(native, fill), paintutil.Color(native, edge), paintutil.Color(native, strokeBorder)
	}

	type holdWatchSnap struct {
		tok         *theme.Tokens
		sig         *ui.Signal[bool]
		done        bool
		start       time.Time
		reduced     bool
		explicitDis bool
		busy        bool
		probeDis    bool
		inView      bool
		winHidden   bool
		winActive   bool
		variant     Variant
		selected    bool
	}
	readers.WatchSnapshot(func() holdWatchSnap {
		tok := tokens.Get()
		sig := readSig()
		done := sig != nil && sig.Get()
		return holdWatchSnap{
			tok:         tok,
			sig:         sig,
			done:        done,
			start:       binding.Start().Get(),
			reduced:     sr.reduced.Get(),
			explicitDis: sr.disabled() || sig == nil,
			busy:        sr.busy(),
			probeDis:    probe.Get(),
			inView:      inView.Get(),
			winHidden:   winHidden.Get(),
			winActive:   winActive.Get(),
			variant:     sr.variant(),
			selected:    sr.selected(),
		}
	}, func(next, prev holdWatchSnap) {
		if !alive {
			return
		}
		if next.tok != prev.tok && prev.tok != nil {
			repaintCanvas()
		}
		if next.inView {
			seenInView = true
		}
		if m.binding != next.sig {
			binding.Cancel()
			sched.CancelAll()
			firedThisTurn = false
			*m = holdButtonMotion{binding: next.sig}
			retractCrossfadeSig.Set(false)
			visualModeSig.Set(holdVisualIdle)
			repaintCanvas()
			return
		}

		effStyle := o.Style
		effStyle.Variant = next.variant
		effStyle.Selected = next.selected
		visOK := (!seenInView || next.inView) && !next.winHidden

		if !next.done && !m.confirmStart.IsZero() {
			m.confirmStart = time.Time{}
		}

		if !next.start.IsZero() {
			tok := tokens.Peek()
			base, fill, edge, _ := resolveHoldColors(tok, tok.Native, effStyle, hoveredSig.Peek() && !next.explicitDis && !next.busy)
			m.retract.TrackActive(next.start, binding.Duration())
			m.confirmStart = time.Time{}
			m.base, m.fill, m.edge = base, fill, edge
			m.crossfadeBase = false
			retractCrossfadeSig.Set(false)
			visualModeSig.Set(holdVisualActive)
			repaintCanvas()
			return
		}

		if !m.confirmStart.IsZero() {
			if !next.done || next.reduced || !visOK || !next.winActive || c.Now().Sub(m.confirmStart) >= holdConfirmSettleDuration {
				m.confirmStart = time.Time{}
				retractCrossfadeSig.Set(false)
				visualModeSig.Set(holdVisualIdle)
				repaintCanvas()
			} else {
				visualModeSig.Set(holdVisualSettle)
				repaintCanvas()
			}
			return
		}

		allowRetract := !next.reduced && !next.explicitDis && !next.busy && !next.probeDis && visOK && next.winActive
		if m.retract.Sync(c.Now(), allowRetract, firedThisTurn || next.done, hold.DefaultRetractBase, hold.DefaultRetractExtra) {
			tok := tokens.Peek()
			targetBase, _, _ := resolveActionFace(*tok, effStyle, false, hoveredSig.Peek(), false)
			targetBase = paintutil.Color(tok.Native, targetBase)
			m.crossfadeBase = m.base != targetBase
			retractCrossfadeSig.Set(m.crossfadeBase)
			visualModeSig.Set(holdVisualRetract)
			repaintCanvas()
			return
		}
		retractCrossfadeSig.Set(false)
		if visualModeSig.Peek() != holdVisualIdle {
			visualModeSig.Set(holdVisualIdle)
			repaintCanvas()
		}
	})

	canvas.Draw(func(p *ui.Painter, bounds ui.Rect) {
		if !paintutil.VisibleOverlap(bounds, p.Visible()) {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		effStyle := o.Style
		effStyle.Variant = readers.UntrackValue(sr.variant)
		effStyle.Selected = ui.Untrack(sr.selected)
		radius := buttonRadius(*tok, effStyle)

		start := binding.Start().Peek()
		if !start.IsZero() {
			if p.Disabled() || peekEffectiveDis() || ui.Untrack(sr.busy) {
				return
			}
			dur := binding.Duration()
			if dur <= 0 {
				return
			}
			_, fill, edge, strokeBorder := resolveHoldColors(tok, p.Theme(), effStyle, hoveredSig.Peek())
			fraction := min(max(float32(p.Now().Sub(start))/float32(dur), 0), 1)
			hold.PaintFill(p, bounds, radius, fraction, fill, edge, s.Color{}, fraction < 1, !sr.reduced.Peek())
			if strokeBorder.A > 0 {
				p.Border(bounds, strokeBorder, theme.BorderWidthBase, radius)
			}
			if fraction < 1 && !winHidden.Peek() && winActive.Peek() {
				motion.RequestFrame(p, pace.Peek())
			}
			return
		}

		if !m.confirmStart.IsZero() {
			if !peekDone() || sr.reduced.Peek() || !paintutil.PaintActive(c, bounds, p.Visible()) {
				return
			}
			t := min(max(float32(p.Now().Sub(m.confirmStart))/float32(holdConfirmSettleDuration), 0), 1)
			danger := effStyle.Variant == Danger
			doneBorder := paintutil.Color(p.Theme(), tok.Status.Success.Border)
			dangerBorder := paintutil.Color(p.Theme(), tok.Action.DangerBorder)
			if t >= 1 {
				if danger {
					p.Border(bounds, doneBorder, theme.BorderWidthBase, radius)
				}
				m.confirmStart = time.Time{}
				c.Post(func() {
					if alive && m.confirmStart.IsZero() && visualModeSig.Peek() == holdVisualSettle {
						visualModeSig.Set(holdVisualIdle)
					}
				})
				return
			}
			rem := 1 - t
			wash := theme.ScaleAlpha(m.fill, rem*rem)
			if wash.A > 0 {
				p.Clip(bounds, radius, func() {
					p.Fill(bounds, wash, 0)
				})
			}
			if danger {
				p.Border(bounds, dangerBorder.Mix(doneBorder, t), theme.BorderWidthBase, radius)
			}
			motion.RequestFrame(p, pace.Peek())
			return
		}

		retractStart, retractDur, retractFrom := m.retract.RetractTiming()
		if retractStart.IsZero() || retractDur <= 0 {
			return
		}
		if !paintutil.PaintActive(c, bounds, p.Visible()) || p.Disabled() || sr.reduced.Peek() {
			return
		}
		t := min(max(float32(p.Now().Sub(retractStart))/float32(retractDur), 0), 1)
		targetBase, _, targetEdge := resolveActionFace(*tok, effStyle, false, hoveredSig.Peek(), false)
		targetBase = paintutil.Color(p.Theme(), targetBase)
		targetEdge = paintutil.Color(p.Theme(), targetEdge)
		strokeBorder := s.Transparent
		if effStyle.Variant == Danger {
			strokeBorder = paintutil.Color(p.Theme(), tok.Action.DangerBorder)
		}
		if t >= 1 {
			if m.crossfadeBase && targetBase.A > 0 {
				p.Clip(bounds, radius, func() {
					p.Fill(bounds, targetBase, 0)
				})
			}
			if targetEdge.A > 0 {
				p.Border(bounds, targetEdge, theme.BorderWidthBase, radius)
			}
			m.retract.Clear()
			m.crossfadeBase = false
			c.Post(func() {
				if alive && visualModeSig.Peek() == holdVisualRetract {
					retractCrossfadeSig.Set(false)
					visualModeSig.Set(holdVisualIdle)
				}
			})
			return
		}
		if m.crossfadeBase {
			bg := m.base.Mix(targetBase, t*t)
			if bg.A > 0 {
				p.Clip(bounds, radius, func() {
					p.Fill(bounds, bg, 0)
				})
			}
		}
		fraction, fillFade, edgeFade := hold.RetractSample(retractFrom, t)
		hold.PaintFill(
			p, bounds, radius, fraction,
			theme.ScaleAlpha(m.fill, fillFade),
			theme.ScaleAlpha(m.edge, edgeFade),
			s.Color{},
			true,
			true,
		)
		if strokeBorder.A > 0 {
			p.Border(bounds, strokeBorder, theme.BorderWidthBase, radius)
		}
		motion.RequestFrame(p, pace.Peek())
	})

	return b
}
