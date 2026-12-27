package inputframe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
	return ui.Row().BaseStyle(inputFrameBase).DimDisabled(false)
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
	RTL         bool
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
		Radius:      EffectiveControlRadius(tok, state.Size, app, false),
		Background:  s.Transparent,
		Edge:        tok.Border.Control,
	}
	if custom.IsSet() {
		f.Edge = ResolveTokensColor(tok, custom)
	}
	switch app {
	case Borderless:
		f.Edge = s.Transparent
		return f
	case Underlined:
		// Only the bottom rule is painted.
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
			left = f.Radius
		}
		if f.Right {
			right = f.Radius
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
// border canvas to frame.
func BindFrame(frame ui.Element, size theme.ControlSize, resolve func() FieldFrame) {
	height := size.Height()
	chrome := FrameMemo(resolve)
	frame.Style(s.Dynamic(func() s.Attr {
		f := chrome.Get()
		edge := f.Edge
		if f.FocusWithin && f.Appearance != Borderless {
			edge = FocusBorderColor(f.Tokens, f.Invalid)
		}
		return f.Layout(height, f.FocusWithin && f.Appearance != Borderless, s.BorderColor(edge))
	}))

	// Keep caller draw hooks intact. The passive overlay paints the single-ring
	// focus border flush on frame's outer edge without altering layout geometry.
	canvas, ok := paintutil.PassiveCanvas(frame, paintutil.OverlayStyle)
	if !ok {
		return
	}
	read := paintutil.Bind(chrome.Get, canvas)
	var path ui.Path
	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		read().paintWithPath(p, &path, r, frame, canvas)
	})
}

// FocusBorderWidth returns the single-ring focus border stroke width for a
// framed input control (at least theme.BorderWidthStrong, 2 DIP; 3 DIP in High Contrast).
func FocusBorderWidth(tok *theme.Tokens) float32 {
	if tok != nil && tok.Focus.Width > theme.BorderWidthStrong {
		return tok.Focus.Width
	}
	return theme.BorderWidthStrong
}

// FocusBorderColor returns the resolved focus border color for a framed input
// in valid or invalid state.
func FocusBorderColor(tok *theme.Tokens, invalid bool) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if invalid {
		return tok.Focus.InvalidRing
	}
	return tok.Focus.Ring
}

// PaintFocusBorder paints a single-ring focus border flush on r's outer edge
// without an outer gap ring across Light, Dark, and OLED Pure Black.
func PaintFocusBorder(p *ui.Painter, r ui.Rect, tok *theme.Tokens, radius float32, invalid bool) {
	PaintFocusBorderRadii(p, r, tok, [4]float32{radius, radius, radius, radius}, invalid)
}

// PaintFocusBorderRadii paints a single-ring focus border flush on r's outer
// edge supporting per-corner radii (for grouped input segments).
func PaintFocusBorderRadii(p *ui.Painter, r ui.Rect, tok *theme.Tokens, radii [4]float32, invalid bool) {
	paintFocusBorderRadii(p, nil, r, tok, radii, invalid)
}

func paintFocusBorderRadii(p *ui.Painter, path *ui.Path, r ui.Rect, tok *theme.Tokens, radii [4]float32, invalid bool) {
	if r.W <= 0 || r.H <= 0 || tok == nil {
		return
	}
	col := paintutil.Color(p.Theme(), FocusBorderColor(tok, invalid))
	if col.A == 0 {
		return
	}
	width := FocusBorderWidth(tok)
	if radii[0] == radii[1] && radii[1] == radii[2] && radii[2] == radii[3] {
		p.Border(r, col, width, radii[0])
		return
	}
	strokeRoundedRectRadii(p, path, r, radii, width, col)
}

func strokeRoundedRectRadii(p *ui.Painter, path *ui.Path, bounds ui.Rect, radii [4]float32, stroke float32, color s.Color) {
	if path == nil {
		var local ui.Path
		path = &local
	}
	if !buildRoundedRectRadiiPath(path, bounds, radii, stroke) {
		return
	}
	p.StrokePath(path, stroke, color)
}

func buildRoundedRectRadiiPath(path *ui.Path, bounds ui.Rect, radii [4]float32, stroke float32) bool {
	inset := stroke * 0.5
	x, y := bounds.X+inset, bounds.Y+inset
	w, h := bounds.W-stroke, bounds.H-stroke
	if !(w > 0 && h > 0) {
		return false
	}
	var rad [4]float32
	for i, raw := range radii {
		rad[i] = max(raw-inset, 0)
	}
	scale := float32(1)
	if sum := rad[0] + rad[1]; sum > w && sum > 0 {
		scale = min(scale, w/sum)
	}
	if sum := rad[3] + rad[2]; sum > w && sum > 0 {
		scale = min(scale, w/sum)
	}
	if sum := rad[0] + rad[3]; sum > h && sum > 0 {
		scale = min(scale, h/sum)
	}
	if sum := rad[1] + rad[2]; sum > h && sum > 0 {
		scale = min(scale, h/sum)
	}
	if scale < 1 {
		for i := range rad {
			rad[i] *= scale
		}
	}
	tl, tr, br, bl := rad[0], rad[1], rad[2], rad[3]
	const k = float32(0.55228475)
	path.Reset()
	path.MoveTo(x+tl, y)
	path.LineTo(x+w-tr, y)
	if tr > 0 {
		path.CubeTo(x+w-tr+tr*k, y, x+w, y+tr-tr*k, x+w, y+tr)
	}
	path.LineTo(x+w, y+h-br)
	if br > 0 {
		path.CubeTo(x+w, y+h-br+br*k, x+w-br+br*k, y+h, x+w-br, y+h)
	}
	path.LineTo(x+bl, y+h)
	if bl > 0 {
		path.CubeTo(x+bl-bl*k, y+h, x, y+h-bl+bl*k, x, y+h-bl)
	}
	path.LineTo(x, y+tl)
	if tl > 0 {
		path.CubeTo(x, y+tl-tl*k, x+tl-tl*k, y, x+tl, y)
	}
	path.Close()
	return true
}

func (f FieldFrame) cornerRadii() [4]float32 {
	if !f.Grouped {
		return [4]float32{f.Radius, f.Radius, f.Radius, f.Radius}
	}
	var left, right float32
	if f.Left {
		left = f.Radius
	}
	if f.Right {
		right = f.Radius
	}
	return [4]float32{left, right, right, left}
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

// Paint draws the single-ring focus border (or underlined focus bar) for a
// standard non-notched field frame.
func (f FieldFrame) Paint(p *ui.Painter, r ui.Rect, frame, canvas ui.Element) {
	f.paintWithPath(p, nil, r, frame, canvas)
}

func (f FieldFrame) paintWithPath(p *ui.Painter, path *ui.Path, r ui.Rect, frame, canvas ui.Element) {
	disabled := p.Disabled() || f.Disabled
	if disabled || f.Appearance == Borderless || !f.FocusWithin {
		return
	}
	tok := paintutil.PaintTokens(f.Tokens, p.Theme())
	if f.Appearance == Underlined {
		paintUnderlinedFocusBar(p, r, tok, f.Invalid)
	} else if outer, ok := OuterFocusRect(frame, canvas, r); ok {
		if f.Grouped && f.Trail {
			// Cover the shared 1-DIP seam on the logical-start edge
			// (physical left in LTR, physical right in RTL).
			if !f.RTL {
				outer.X -= theme.BorderWidthBase
			}
			outer.W += theme.BorderWidthBase
		}
		paintFocusBorderRadii(p, path, outer, tok, f.cornerRadii(), f.Invalid)
	}
}

// PaintNotched draws resting and single-ring focus chrome for a notched field
// frame, delegating custom notched border and focus strokes to the callbacks.
func (f FieldFrame) PaintNotched(
	p *ui.Painter,
	r ui.Rect,
	paintBorder func(p *ui.Painter, r ui.Rect, edge s.Color),
	paintFocus func(p *ui.Painter, r ui.Rect, tok *theme.Tokens, invalid bool),
) {
	disabled := p.Disabled() || f.Disabled
	tok := paintutil.PaintTokens(f.Tokens, p.Theme())
	if !disabled && f.FocusWithin && f.Appearance != Underlined && paintFocus != nil {
		paintFocus(p, r, tok, f.Invalid)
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
	}
}

func filledInputSurface(tok *theme.Tokens) s.Color {
	switch {
	case tok.Traits.FlatRestingSurfaces:
		return tok.Surface.Hover
	case tok.Mode == theme.AppearanceDark:
		return tok.Surface.Raised.Mix(tok.Text.Primary, .045)
	default:
		return tok.Surface.Base.Mix(tok.Text.Primary, .06)
	}
}

func paintUnderlinedFocusBar(p *ui.Painter, r ui.Rect, tok *theme.Tokens, invalid bool) {
	if r.W <= 0 || r.H <= 0 || tok == nil {
		return
	}
	ring := FocusBorderColor(tok, invalid)
	ring = paintutil.Color(p.Theme(), ring)
	width := FocusBorderWidth(tok)
	bar := ui.Rect{X: r.X, Y: r.Y + r.H - width, W: r.W, H: width}
	p.Fill(bar, ring, 0)
}
