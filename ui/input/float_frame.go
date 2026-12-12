package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The frame's style and both paint layers use the same resolved edge.
// Progress stays outside this snapshot so it cannot drive layout.
type floatFrame struct {
	tok         *theme.Tokens
	app         Appearance
	notched     bool
	focusWithin bool
	disabled    bool
	invalid     bool
	filledQuiet bool
	radius      float32
	bg          s.Color
	edge        s.Color
}

func (state floatState) frame(frame ui.Element, app Appearance, notched bool, custom s.Color) floatFrame {
	tok := state.tokens.Get()
	disabled := state.disabled.Get()
	readOnly := state.readOnly.Get()
	f := floatFrame{
		tok:         tok,
		app:         app,
		notched:     notched,
		focusWithin: !disabled && frame.FocusWithin(),
		disabled:    disabled,
		invalid:     state.invalid.Get(),
		radius:      tok.Radius.Control,
		bg:          s.Transparent,
		edge:        tok.Border.Control,
	}
	if custom.IsSet() {
		f.edge = resolveTokensColor(tok, custom)
	}
	switch app {
	case Borderless:
		f.radius, f.edge = 0, s.Transparent
		return f
	case Underlined:
		f.radius = 0
	case Filled:
		f.bg = filledInputSurface(*tok)
		f.edge, f.filledQuiet = resolveFilledBorder(*tok, f.edge, f.invalid, f.focusWithin, custom.IsSet(), readOnly)
	default:
		if !notched {
			f.bg = tok.Surface.Inset
		}
	}

	if readOnly || disabled {
		f.filledQuiet = false
		f.edge = tok.Disabled.Border
		if app != Underlined {
			f.bg = tok.Disabled.Surface
		}
	}
	if f.invalid && !disabled {
		f.edge = tok.Status.Danger.Mark
	}
	return f
}

func floatStyleFrame(frame ui.Element, chrome *ui.Memo[floatFrame], metrics *ui.Memo[floatMetrics], floating *ui.Memo[bool], motion floatMotion) {
	aboveZero := ui.NewMemo(func() bool { return motion.lift.Get() > 0 })
	frame.Style(s.Dynamic(func() s.Attr {
		f := chrome.Get()
		z := 0
		if f.focusWithin || (f.notched && (floating.Get() || aboveZero.Get())) {
			z = 1
		}
		return f.layout(metrics.Get().frameH, z)
	}))
	// Only the underlined edge blends with the focus ring.
	frame.Style(s.Dynamic(func() s.Attr {
		f := chrome.Get()
		if f.app == Borderless || (f.notched && f.app != Underlined) {
			return s.BorderColor(s.Transparent)
		}
		edge := f.edge
		if f.app == Underlined && !f.disabled && !f.invalid {
			if progress := motion.focus.Get(); progress > 0 {
				edge = blendFloatColor(f.tok, edge, f.tok.Focus.Ring, progress)
			}
		}
		return s.Of(
			s.BorderColor(edge),
			s.Disabled(s.BorderColor(f.tok.Disabled.Border)),
		)
	}))
}

func (f floatFrame) layout(height float32, z int) s.Attr {
	border, padding := s.BorderWidth(0), s.Padding(0)
	switch {
	case f.app == Borderless:
	case f.app == Underlined:
		border = s.BorderWidth(0, 0, theme.BorderWidthBase, 0)
	case f.notched:
		padding = s.Padding(theme.BorderWidthBase)
	default:
		border = s.BorderWidth(theme.BorderWidthBase)
	}

	var disabled s.Attr
	if f.app != Borderless {
		bg := f.tok.Disabled.Surface
		if f.app == Underlined {
			bg = s.Transparent
		}
		disabled = s.Disabled(s.Background(bg), s.BorderColor(f.tok.Disabled.Border))
	}
	return s.Of(
		s.Height(height),
		s.Background(f.bg),
		border, padding,
		s.Radius(f.radius),
		s.ZIndex(z),
		disabled,
	)
}

func (f floatFrame) hasNotch() bool {
	return f.notched && f.app != Underlined && f.app != Borderless
}

type floatPaintSnap struct {
	floatFrame
	raisedInset float32
	notchText   string
	rtl         bool
	floatProg   float32
}

func (snap floatPaintSnap) notch(label ui.Element) floatNotchSpec {
	if snap.notchText == "" {
		label = ui.Element{}
	}
	return floatNotchSpec{
		labelEl: label,
		core: inputcore.FloatNotchSpec{
			RaisedStart: snap.raisedInset,
			RaisedEnd:   snap.raisedInset,
			Radius:      snap.radius,
			Open:        inputcore.FloatNotchOpen(snap.floatProg),
			RTL:         snap.rtl,
		},
	}
}

func floatBindPaint(frame ui.Element, chrome *ui.Memo[floatFrame], metrics *ui.Memo[floatMetrics], lift *ui.Animated, rtl ui.Reader[bool], readLabel func() string, label *ui.Element) {
	borderCanvas, _ := paintutil.PassiveCanvas(frame, paintutil.CanvasStyle)
	focusCanvas, _ := paintutil.PassiveCanvas(frame, paintutil.CanvasStyle)
	readPaint := paintutil.Bind(func() floatPaintSnap {
		snap := floatPaintSnap{
			floatFrame:  chrome.Get(),
			raisedInset: metrics.Get().raisedInset,
			rtl:         rtl.Get(),
			floatProg:   lift.Get(),
		}
		// Invalidate both strokes on a rename. Size publishes after the
		// frame, but Draw can already read the new layout in this one.
		if snap.hasNotch() && snap.floatProg > 0 {
			snap.notchText = readLabel()
		}
		return snap
	}, borderCanvas, focusCanvas)

	// The canvases share this field's path, but read the current label
	// at draw time so both strokes follow its committed layout width.
	var path ui.Path
	if borderCanvas.Valid() {
		borderCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
			snap := readPaint()
			tok := paintutil.PaintTokens(snap.tok, p.Theme())
			if !p.Disabled() && !snap.disabled && snap.filledQuiet && tok.Traits.StrokeElevation {
				drawFilledBottomRule(p, r, tok.Border.Control, snap.radius)
				return
			}
			if snap.hasNotch() {
				edge := snap.edge
				if p.Disabled() || snap.disabled {
					edge = tok.Disabled.Border
				}
				paintFloatNotchedBorder(p, r, edge, snap.notch(*label), &path)
			}
		})
	}
	if focusCanvas.Valid() {
		focusCanvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
			snap := readPaint()
			if p.Disabled() || snap.disabled || !snap.focusWithin || snap.app == Borderless {
				return
			}
			tok := paintutil.PaintTokens(snap.tok, p.Theme())
			if snap.app == Underlined {
				paintUnderlinedFocusBar(p, r, tok, snap.invalid)
				return
			}
			if snap.notched {
				paintFloatNotchedFocusRing(p, r, resolveFloatFocusStyle(tok, snap.invalid), snap.notch(*label), &path)
				return
			}
			if outer, ok := outerFocusRect(frame, focusCanvas, r); ok {
				tok.PaintFocusRing(p, outer, snap.radius, snap.invalid)
			}
		})
	}
}

func blendFloatColor(tok *theme.Tokens, from, to s.Color, t float32) s.Color {
	rf := resolveTokensColor(tok, from)
	rt := resolveTokensColor(tok, to)
	if t <= 0 || rf == rt {
		return rf
	}
	if t >= 1 {
		return rt
	}
	return rf.Mix(rt, t)
}
