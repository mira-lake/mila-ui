package inputframe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var inputFrameBase = s.Of(
	s.Direction(s.Horizontal),
	s.Width(s.Fill),
	s.MinWidth(0),
	s.Align(s.Center),
	s.Gap(0),
)

// NewFieldFrame constructs the shared horizontal field frame container with
// native disabled dimming turned off so semantic disabled tokens govern chrome.
func NewFieldFrame() ui.Element {
	frame := ui.Row().BaseStyle(inputFrameBase).DimDisabled(false)
	mount.BindViewportClip(frame)
	return frame
}

// FieldState bundles the reactive theme, appearance, and availability readers
// shared across a field's frame, affixes, and editor.
type FieldState struct {
	Size       theme.ControlSize
	Appearance Appearance
	Tokens     ui.Reader[*theme.Tokens]
	Disabled   ui.Reader[bool]
	ReadOnly   ui.Reader[bool]
	Invalid    ui.Reader[bool]
}

// FieldFrame holds the resolved chrome snapshot shared between frame layout
// styling and passive focus/border painting. Motion progress stays outside this
// snapshot so animations never recompute layout.
type FieldFrame struct {
	Tokens      *theme.Tokens
	Appearance  Appearance
	Notched     bool
	FocusWithin bool
	Disabled    bool
	Invalid     bool
	FilledQuiet bool
	Radius      float32
	Grouped     bool
	Left        bool
	Right       bool
	Trail       bool
	Background  s.Color
	Edge        s.Color
}

// Frame resolves the current FieldFrame snapshot for frame using state's
// reactive theme and availability readers. When custom is set, it overrides the
// enabled resting border unless disabled or invalid takes precedence.
func (state FieldState) Frame(frame ui.Element, notched bool, custom s.Color) FieldFrame {
	app := state.Appearance
	tok := state.Tokens.Get()
	disabled := !readers.IsNil(state.Disabled) && state.Disabled.Get()
	readOnly := !readers.IsNil(state.ReadOnly) && state.ReadOnly.Get()
	invalid := !readers.IsNil(state.Invalid) && state.Invalid.Get()
	f := FieldFrame{
		Tokens:      tok,
		Appearance:  app,
		Notched:     notched,
		FocusWithin: !disabled && frame.Valid() && frame.FocusWithin(),
		Disabled:    disabled,
		Invalid:     invalid,
		Radius:      tok.Radius.Control,
		Background:  s.Transparent,
		Edge:        tok.Border.Control,
	}
	if custom.IsSet() {
		f.Edge = ResolveTokensColor(tok, custom)
	}
	switch app {
	case Borderless:
		f.Radius, f.Edge = 0, s.Transparent
		return f
	case Underlined:
		f.Radius = 0
	case Filled:
		f.Background = filledInputSurface(tok)
		if !custom.IsSet() && !f.Invalid && !readOnly && !disabled {
			if f.FocusWithin || tok.HighContrast {
				f.Edge = tok.Border.Strong
			} else {
				f.Edge, f.FilledQuiet = s.Transparent, true
			}
		}
	default:
		if !notched {
			f.Background = tok.Surface.Inset
		}
	}

	if readOnly || disabled {
		f.Edge = tok.Disabled.Border
		if app != Underlined {
			f.Background = tok.Disabled.Surface
		}
	}
	if f.Invalid && !disabled {
		f.Edge = tok.Status.Danger.Mark
	}
	return f
}

// Layout returns the frame's height, background, border geometry, radius,
// stacking order, and disabled fallback style attributes.
func (f FieldFrame) Layout(height float32, raised bool, edge s.Attr) s.Attr {
	border := s.BorderWidth(0)
	radius := s.Radius(f.Radius)
	padding := s.Padding(0)
	switch {
	case f.Appearance == Borderless:
	case f.Appearance == Underlined:
		border = s.BorderWidth(0, 0, theme.BorderWidthBase, 0)
	case f.Notched:
		padding = s.Padding(theme.BorderWidthBase)
	case f.Grouped:
		var left, right float32
		if f.Left {
			left = f.Tokens.Radius.Control
		}
		if f.Right {
			right = f.Tokens.Radius.Control
		}
		radius = s.Radius(left, right, right, left)
		bw := theme.BorderWidthBase
		border = s.BorderWidth(bw)
		if f.Trail {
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
	if f.Appearance != Borderless {
		bg := f.Tokens.Disabled.Surface
		if f.Appearance == Underlined {
			bg = s.Transparent
		}
		disabled = s.Disabled(s.Background(bg), s.BorderColor(f.Tokens.Disabled.Border))
	}
	return s.Of(
		s.Height(height),
		s.Background(f.Background),
		border, padding, edge, radius,
		s.ZIndex(z),
		disabled,
	)
}

// HasNotch reports whether the frame paints a notched border instead of a
// CSS-style layout border.
func (f FieldFrame) HasNotch() bool {
	return f.Notched && f.Appearance != Underlined && f.Appearance != Borderless
}

// FrameMemo memoizes a FieldFrame resolver by value equality so downstream
// style and paint bindings only invalidate when resolved frame chrome changes.
func FrameMemo(resolve func() FieldFrame) *ui.Memo[*FieldFrame] {
	return ui.NewMemoFunc(func() *FieldFrame {
		f := resolve()
		return &f
	}, func(a, b *FieldFrame) bool { return *a == *b })
}

// BindFrame attaches reactive frame layout styling and a shared passive focus
// and bottom-rule canvas to frame.
func BindFrame(frame ui.Element, size theme.ControlSize, resolve func() FieldFrame) {
	height := size.Height()
	chrome := FrameMemo(resolve)
	frame.Style(s.Dynamic(func() s.Attr {
		f := chrome.Get()
		edge := f.Edge
		if f.FocusWithin && f.Appearance == Underlined {
			edge = f.Tokens.Focus.Ring
			if f.Invalid {
				edge = f.Tokens.Focus.InvalidRing
			}
		}
		return f.Layout(height, f.FocusWithin && f.Appearance != Borderless, s.BorderColor(edge))
	}))

	// Keep caller draw hooks intact. The bottom rule and focus ring share
	// one decorative child, in the same coordinates inside the border.
	canvas, ok := paintutil.PassiveCanvas(frame, paintutil.CanvasStyle)
	if !ok {
		return
	}
	read := paintutil.Bind(chrome.Get, canvas)
	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		read().Paint(p, r, frame, canvas)
	})
}

// OuterFocusRect translates frame's outer layout box into canvas paint
// coordinates before any ancestor pose is applied.
func OuterFocusRect(frame, canvas ui.Element, r ui.Rect) (ui.Rect, bool) {
	if !frame.Valid() || !canvas.Valid() {
		return ui.Rect{}, false
	}
	outer, inner := frame.LayoutBounds(), canvas.LayoutBounds()
	r.X += outer.X - inner.X
	r.Y += outer.Y - inner.Y
	r.W, r.H = outer.W, outer.H
	return r, r.W > 0 && r.H > 0
}

// Paint draws the resting bottom rule and focus chrome for a standard
// non-notched field frame.
func (f FieldFrame) Paint(p *ui.Painter, r ui.Rect, frame, canvas ui.Element) {
	disabled := p.Disabled() || f.Disabled
	if disabled || f.Appearance == Borderless || (!f.FocusWithin && !f.FilledQuiet) {
		return
	}
	tok := paintutil.PaintTokens(f.Tokens, p.Theme())
	if f.paintQuietBottomRule(p, r, tok, disabled) {
		return
	}
	if disabled || !f.FocusWithin {
		return
	}
	if f.Appearance == Underlined {
		paintUnderlinedFocusBar(p, r, tok, f.Invalid)
	} else if outer, ok := OuterFocusRect(frame, canvas, r); ok {
		tok.PaintFocusRing(p, outer, f.Radius, f.Invalid)
	}
}

// PaintNotched draws resting and focus chrome for a notched field frame,
// delegating custom notched border and focus strokes to the provided callbacks.
func (f FieldFrame) PaintNotched(
	p *ui.Painter,
	r ui.Rect,
	paintBorder func(p *ui.Painter, r ui.Rect, edge s.Color),
	paintFocus func(p *ui.Painter, r ui.Rect, tok *theme.Tokens, invalid bool),
) {
	disabled := p.Disabled() || f.Disabled
	tok := paintutil.PaintTokens(f.Tokens, p.Theme())
	if f.paintQuietBottomRule(p, r, tok, disabled) {
		return
	}
	if paintBorder != nil {
		edge := f.Edge
		if disabled {
			edge = tok.Disabled.Border
		}
		paintBorder(p, r, edge)
	}
	if disabled || !f.FocusWithin {
		return
	}
	if f.Appearance == Underlined {
		paintUnderlinedFocusBar(p, r, tok, f.Invalid)
	} else if paintFocus != nil {
		paintFocus(p, r, tok, f.Invalid)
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

func (f FieldFrame) paintQuietBottomRule(p *ui.Painter, r ui.Rect, tok *theme.Tokens, disabled bool) bool {
	if disabled || !f.FilledQuiet || !tok.Traits.StrokeElevation {
		return false
	}
	drawFilledBottomRule(p, r, tok.Border.Control, f.Radius)
	return true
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
