package scrollprogress

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Ring renders a minimal hollow circular scroll progress indicator. Key it
// when sibling order can change so local spring state stays stable.
//
// A subtle monochrome track circle remains quietly visible while the active
// progress arc sweeps clockwise from twelve o'clock in the theme's primary ink
// (tok.Text.Primary). At rest no percentage text or center glyph is drawn;
// when OnClick is non-nil and the pointer hovers the ring, a subtle upward
// arrow fades in inside the ring to hint the scroll-to-top action.
//
// When RingOptions.OnClick is nil, Ring is a passive, non-focusable, pointer
// pass-through indicator (ui.RoleProgress). When non-nil, Ring becomes a native
// focusable circular button (ui.RoleButton) suitable for host-owned actions
// such as scrolling back to the top.
func Ring(o RingOptions) ui.Element {
	c := ui.Current()
	diameter := finiteClamped(o.Size, DefaultRingSize, minRingSize, maxRingSize)
	stroke := finiteClamped(o.StrokeWidth, DefaultRingStroke, minRingStroke, diameter*0.25)
	interactive := o.OnClick != nil

	readLabel := func() string { return resolveLabel(c, prop.ReadText(o.Label)) }

	tokens := theme.TokensOf()
	reduced := motion.Reduced(false)
	pace := motion.PaceOf(motion.CadenceInteractive)
	winActive := c.WindowActive()
	winHidden := c.WindowHidden()

	type ringModel struct {
		target     float32
		scrollable bool
		reduced    bool
	}

	modelMemo := ui.NewMemoFunc(func() *ringModel {
		frac, scrollable := resolveSource(o.Scroll, o.Progress)
		return &ringModel{
			target:     frac,
			scrollable: scrollable,
			reduced:    reduced.Get(),
		}
	}, func(a, b *ringModel) bool { return *a == *b })

	st := &springState{}
	arrow := &scalarSpring{}
	var root, canvas ui.Element
	var pressed, seenInView bool

	if interactive {
		root = ui.ButtonBase().Style(
			s.Width(diameter),
			s.Height(diameter),
			s.Radius(diameter/2),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Disabled(s.Cursor(s.CursorDefault)),
			s.Dynamic(func() s.Attr {
				if reduced.Get() {
					return s.Pressed()
				}
				return s.Pressed(s.Scale(0.96))
			}),
		).
			Label(readLabel).
			Value(func() string { return formatPercent(modelMemo.Get().target) })
	} else {
		root = ui.Box().Style(
			s.Width(diameter),
			s.Height(diameter),
			s.NoShrink(true),
		).
			PassThrough(true).
			IgnoreInput(true).
			Role(ui.RoleProgress).
			Label(readLabel).
			Range(0, 1, func() float64 { return float64(modelMemo.Get().target) }).
			Value(func() string { return formatPercent(modelMemo.Get().target) })
	}

	disabled := paintutil.EffectiveDisabled(root)
	syncDisProbe := paintutil.DisabledProbe(root)
	inView := root.InView(ui.InViewOptions{})
	alive := true
	ui.OnCleanup(func() { alive = false })

	var effectiveTokens ui.Reader[*theme.Tokens] = tokens
	var override ui.Reader[*ui.Theme]

	if interactive {
		root.OnPress(func(down bool) {
			pressed = down
			if canvas.Valid() {
				canvas.Repaint()
			}
		})
		root.OnClick(func() {
			if !alive || disabled.Peek() || paintutil.DisabledNow(root, syncDisProbe) {
				return
			}
			o.OnClick()
		})
	}

	root.Children(func() {
		canvas = ui.Box().Key("canvas").Style(paintutil.CanvasStyle).AccessHidden(true).DimDisabled(false)
		if !interactive {
			canvas.PassThrough(true).IgnoreInput(true)
		}
		paintutil.RepaintOnWindowState(canvas)

		drawCanvas := func(p *ui.Painter, r ui.Rect, _ *theme.Tokens) {
			side := min(r.W, r.H)
			radius := (side - stroke) / 2
			if radius <= 0 || math.IsNaN(float64(side)) || math.IsInf(float64(side), 0) {
				return
			}
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			circle := ui.Rect{X: cx - side/2, Y: cy - side/2, W: side, H: side}

			m := modelMemo.Peek()
			disabledNow := p.Disabled()
			paintActive := paintutil.PaintActive(c, r, p.Visible())
			reducedNow := m.reduced || p.ReduceMotion()
			snapDraw := reducedNow || o.NoSpring || c.Instant()
			snapHover := reducedNow || c.Instant()
			curPace := pace.Peek()

			shown := st.samplePaint(p, c, r, m.target, m.scrollable, snapDraw, disabledNow, curPace)

			hoveredNow := interactive && !disabledNow && p.Hovered()
			pressedNow := interactive && !disabledNow && pressed
			arrowAlpha := float32(0)
			if interactive {
				arrowGoal := float64(0)
				if !disabledNow && (hoveredNow || pressedNow) {
					arrowGoal = 1
				}
				var arrowMoving bool
				arrowAlpha, arrowMoving = arrow.sample(p.Now(), arrowGoal, hoverOmega, snapHover || disabledNow || !paintActive)
				if arrowMoving {
					motion.RequestFrame(p, curPace)
				}
			}

			var overrideRaw *ui.Theme
			if override != nil {
				overrideRaw = override.Peek()
			}
			tok, _ := paintutil.LiveTokens(p, effectiveTokens.Peek(), overrideRaw, winActive.Peek())
			t := p.Theme()
			highContrast := tok.HighContrast || p.Preferences().HighContrast

			arcInk := tok.Text.Primary
			if hasVisibleColor(o.Color) {
				arcInk = o.Color
			}
			trackInk := tok.Border.Subtle
			if highContrast {
				trackInk = tok.Border.Base
			}
			if hasVisibleColor(o.TrackColor) {
				trackInk = o.TrackColor
			} else if interactive && !disabledNow && (hoveredNow || pressedNow) {
				trackInk = tok.Border.Control
			}

			var hoverFill s.Color
			if interactive && !disabledNow {
				if pressedNow {
					hoverFill = tok.Action.GhostPressed
				} else if hoveredNow {
					hoverFill = tok.Action.GhostHover
				}
			}

			if disabledNow {
				trackInk = tok.Disabled.Border
				arcInk = tok.Disabled.Text
			} else if hasVisibleColor(hoverFill) {
				p.Fill(circle, paintutil.Color(t, hoverFill), side/2)
			}

			trackInk = paintutil.Color(t, trackInk)
			arcInk = paintutil.Color(t, arcInk)

			p.Border(circle, trackInk, stroke, side/2)
			if shown >= 1 {
				p.Border(circle, arcInk, stroke, side/2)
			} else if shown > 0 {
				const startAngle = -math.Pi / 2
				endAngle := startAngle + 2*math.Pi*float64(shown)
				paintutil.StrokeArc(p, cx, cy, radius, stroke, startAngle, endAngle, arcInk)
			}

			if arrowAlpha > 0.01 && !disabledNow {
				inner := side - 2*stroke
				if iconSize := min(inner*0.62, side*0.50); iconSize >= 7 {
					arrowRect := ui.Rect{X: cx - iconSize/2, Y: cy - iconSize/2, W: iconSize, H: iconSize}
					p.Icon(icons.ArrowUp(), arrowRect, theme.ScaleAlpha(arcInk, arrowAlpha*0.9))
				}
			}
		}

		if observed := paintutil.ObserveThemeOn(canvas, drawCanvas); observed != nil {
			if sc, ok := observed.(paintutil.ScopedTokens); ok {
				override = sc.Override
				effectiveTokens = sc.WithPreferences(c)
			} else {
				effectiveTokens = observed
			}
		}
	})

	if interactive {
		paintutil.BindFocusRing(root, effectiveTokens, nil)
	}

	type ringWatchKey struct {
		model     *ringModel
		disabled  bool
		tokStamp  uint64
		prefsHC   bool
		winActive bool
		winHidden bool
		inView    bool
		pace      motion.FramePace
	}

	watchInit := false
	dirtyWhileOffscreen := false
	readers.WatchAny(func() any {
		return ringWatchKey{
			model:     modelMemo.Get(),
			disabled:  disabled.Get(),
			tokStamp:  paintutil.TokenStamp(effectiveTokens.Get()),
			prefsHC:   c.Preferences().HighContrast,
			winActive: winActive.Get(),
			winHidden: winHidden.Get(),
			inView:    inView.Get(),
			pace:      pace.Get(),
		}
	}, func(rawNext, rawPrev any) {
		if !alive {
			return
		}
		next := rawNext.(ringWatchKey)
		if next.inView {
			seenInView = true
		}
		offscreen := seenInView && !next.inView
		snap := next.model.reduced || o.NoSpring || c.Instant() || next.winHidden || !next.winActive || next.disabled || !next.model.scrollable || offscreen
		st.requestSnap(snap)
		if !watchInit {
			watchInit = true
			return
		}
		prev := rawPrev.(ringWatchKey)

		changedVisual := next.model != prev.model ||
			next.disabled != prev.disabled ||
			next.tokStamp != prev.tokStamp ||
			next.prefsHC != prev.prefsHC ||
			next.winActive != prev.winActive ||
			next.pace != prev.pace ||
			(!next.winHidden && prev.winHidden)
		visible := !next.winHidden && (!seenInView || next.inView)
		if !visible {
			if changedVisual {
				dirtyWhileOffscreen = true
			}
			return
		}
		if (changedVisual || dirtyWhileOffscreen) && canvas.Valid() {
			dirtyWhileOffscreen = false
			canvas.Repaint()
		}
	})

	return root
}
