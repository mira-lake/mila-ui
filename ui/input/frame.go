package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var inputFrameBase = s.Of(
	s.Direction(s.Horizontal),
	s.Width(s.Fill),
	s.MinWidth(0),
	s.Align(s.Center),
	s.Gap(0),
)

func newFieldFrame() ui.Element {
	return ui.Row().BaseStyle(inputFrameBase).DimDisabled(false)
}

type fieldState struct {
	size       func() theme.ControlSize
	appearance func() Appearance
	tokens     ui.Reader[*theme.Tokens]
	disabled   *ui.Memo[bool]
	readOnly   *ui.Memo[bool]
	invalid    *ui.Memo[bool]
}

// The frame's style and paint use the same resolved edge.
// Progress stays outside this snapshot so it cannot drive layout.
type fieldFrame struct {
	tok         *theme.Tokens
	app         Appearance
	notched     bool
	focusWithin bool
	disabled    bool
	invalid     bool
	filledQuiet bool
	radius      float32
	grouped     bool
	left, right bool
	trail       bool
	bg          s.Color
	edge        s.Color
}

func (state fieldState) frame(frame ui.Element, notched bool, custom s.Color) fieldFrame {
	app := state.appearance()
	tok := state.tokens.Get()
	disabled := state.disabled.Get()
	readOnly := state.readOnly.Get()
	f := fieldFrame{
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
		f.bg = filledInputSurface(tok)
		if !custom.IsSet() && !f.invalid && !readOnly && !disabled {
			if f.focusWithin || tok.HighContrast {
				f.edge = tok.Border.Strong
			} else {
				f.edge, f.filledQuiet = s.Transparent, true
			}
		}
	default:
		if !notched {
			f.bg = tok.Surface.Inset
		}
	}

	if readOnly || disabled {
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

func (f fieldFrame) layout(height float32, raised bool, edge s.Attr) s.Attr {
	border := s.BorderWidth(0)
	radius := s.Radius(f.radius)
	padding := s.Padding(0)
	switch {
	case f.app == Borderless:
	case f.app == Underlined:
		border = s.BorderWidth(0, 0, theme.BorderWidthBase, 0)
	case f.notched:
		padding = s.Padding(theme.BorderWidthBase)
	case f.grouped:
		var left, right float32
		if f.left {
			left = f.tok.Radius.Control
		}
		if f.right {
			right = f.tok.Radius.Control
		}
		radius = s.Radius(left, right, right, left)
		bw := theme.BorderWidthBase
		border = s.BorderWidth(bw)
		if f.trail {
			border = s.BorderWidth(s.Pad(bw, bw, bw, 0).Logical())
		}
	default:
		border = s.BorderWidth(theme.BorderWidthBase)
	}

	z := 0
	if raised {
		z = 1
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
		border, padding, edge, radius,
		s.ZIndex(z),
		disabled,
	)
}

func (f fieldFrame) hasNotch() bool {
	return f.notched && f.app != Underlined && f.app != Borderless
}

func frameMemo(resolve func() fieldFrame) *ui.Memo[*fieldFrame] {
	return ui.NewMemoFunc(func() *fieldFrame {
		f := resolve()
		return &f
	}, func(a, b *fieldFrame) bool { return *a == *b })
}

// Ordinary fields switch their underline immediately. Floating labels
// blend that edge separately so motion never recomputes layout.
func bindFrame(frame ui.Element, size func() theme.ControlSize, resolve func() fieldFrame) {
	chrome := frameMemo(resolve)
	frame.Style(s.Dynamic(func() s.Attr {
		f := chrome.Get()
		edge := f.edge
		if f.focusWithin && f.app == Underlined {
			edge = f.tok.Focus.Ring
			if f.invalid {
				edge = f.tok.Focus.InvalidRing
			}
		}
		return f.layout(size().Height(), f.focusWithin && f.app != Borderless, s.BorderColor(edge))
	}))

	// Keep caller draw hooks intact. The bottom rule and focus ring share
	// one decorative child, in the same coordinates inside the border.
	canvas, ok := paintutil.PassiveCanvas(frame, paintutil.CanvasStyle)
	if !ok {
		return
	}
	read := paintutil.Bind(chrome.Get, canvas)
	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		read().paint(p, r, frame, canvas, nil, nil)
	})
}

func (f fieldFrame) paint(p *ui.Painter, r ui.Rect, frame, canvas ui.Element, notch *floatNotchSpec, path *ui.Path) {
	disabled := p.Disabled() || f.disabled
	if notch == nil && (disabled || f.app == Borderless || (!f.focusWithin && !f.filledQuiet)) {
		return
	}
	tok := paintutil.PaintTokens(f.tok, p.Theme())
	if !disabled && f.filledQuiet && tok.Traits.StrokeElevation {
		drawFilledBottomRule(p, r, tok.Border.Control, f.radius)
		return
	}
	if notch != nil {
		edge := f.edge
		if disabled {
			edge = tok.Disabled.Border
		}
		paintFloatNotchedBorder(p, r, edge, *notch, path)
	}
	if disabled || !f.focusWithin {
		return
	}
	if f.app == Underlined {
		paintUnderlinedFocusBar(p, r, tok, f.invalid)
	} else if notch != nil {
		paintFloatNotchedFocusRing(p, r, resolveFloatFocusStyle(tok, f.invalid), *notch, path)
	} else if outer, ok := outerFocusRect(frame, canvas, r); ok {
		tok.PaintFocusRing(p, outer, f.radius, f.invalid)
	}
}

func filledInputSurface(tok *theme.Tokens) s.Color {
	switch {
	case tok.Traits.FlatRestingSurfaces:
		return tok.Surface.Canvas.Mix(tok.Text.Primary, .085)
	case tok.Mode == theme.AppearanceDark:
		return tok.Surface.Raised.Mix(tok.Text.Primary, .045)
	default:
		return tok.Surface.Base.Mix(tok.Text.Primary, .06)
	}
}

func drawFilledBottomRule(p *ui.Painter, r ui.Rect, color s.Color, radius float32) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	col := paintutil.Color(p.Theme(), color)
	if col.A == 0 {
		return
	}
	inset := min(radius*0.5, r.W*0.25)
	y := r.Y + r.H - theme.BorderWidthBase*0.5
	p.Line(r.X+inset, y, r.X+r.W-inset, y, theme.BorderWidthBase, col)
}

func paintUnderlinedFocusBar(p *ui.Painter, r ui.Rect, tok *theme.Tokens, invalid bool) {
	if r.W <= 0 || r.H <= 0 || tok == nil {
		return
	}
	ring := tok.Focus.Ring
	if invalid {
		ring = tok.Focus.InvalidRing
	}
	ring = paintutil.Color(p.Theme(), ring)
	width := tok.Focus.Width
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	bar := ui.Rect{X: r.X, Y: r.Y + r.H - width, W: r.W, H: width}
	p.Fill(bar, ring, 0)
}
