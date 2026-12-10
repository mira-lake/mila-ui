package theme

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
)

type floatingBlurMaterial struct {
	radius float32
	tint   ui.Color
}

// RestingSurface returns the resting face for a container or idle row.
// Flat surfaces use Canvas even when the supplied fill is transparent.
func (tok Tokens) RestingSurface(fill ui.Color) ui.Color {
	if tok.appearanceTraits().FlatRestingSurfaces {
		return tok.Surface.Canvas
	}
	return fill
}

// PanelBorder returns the perimeter color of a resting card or grouped panel.
func (tok Tokens) PanelBorder() ui.Color {
	if tok.appearanceTraits().StrokeElevation {
		return tok.OLEDFrameBorder(OLEDFrameRest)
	}
	return tok.InsetBorder()
}

// InsetBorder returns the quiet perimeter of a decorative well or row divider.
func (tok Tokens) InsetBorder() ui.Color {
	if tok.appearanceTraits().StrongBorders {
		return tok.Border.Base
	}
	return tok.Border.Subtle
}

// ControlInsetBorder returns the quiet perimeter of an inset control track,
// badge, or recessed cue that promotes to Border.Control under StrongBorders.
func (tok Tokens) ControlInsetBorder() ui.Color {
	if tok.appearanceTraits().StrongBorders {
		return tok.Border.Control
	}
	return tok.Border.Subtle
}

// SelectionOutline returns the extra perimeter for a selected row or badge.
func (tok Tokens) SelectionOutline() ui.Color {
	if tok.appearanceTraits().StrongBorders {
		return tok.Selection.Border
	}
	return ui.Transparent
}

// CheckFill returns the default checked fill and mark foreground colors for a
// selection indicator. Flat resting surfaces pair Text.Primary with
// Surface.Canvas; other appearances use Action.Primary with Action.OnPrimary.
func (tok Tokens) CheckFill() (fill, ink ui.Color) {
	if tok.appearanceTraits().FlatRestingSurfaces {
		return tok.Text.Primary, tok.Surface.Canvas
	}
	return tok.Action.Primary, tok.Action.OnPrimary
}

// PaintMaterial renders a frosted backdrop blur for translucent Light/Dark
// floating surfaces and falls back to an opaque tint when the user prefers
// ReduceTransparency.
func (m floatingBlurMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if p.Preferences().ReduceTransparency {
		opaque := m.tint
		opaque.A = 255
		p.FillRadii(box, radii, opaque)
		return
	}
	glass.Blur{Radius: m.radius}.PaintMaterial(p, box, radii)
	if m.tint.A > 0 {
		p.FillRadii(box, radii, m.tint)
	}
}

// ApplyPanel styles el as a resting card or grouped container using the active
// appearance's surface and border hierarchy. In OLED Pure Black it keeps a pure
// #000000 face with a quiet 1-DIP dark-gray perimeter border and zero shadow.
func (tok Tokens) ApplyPanel(el ui.Element) ui.Element {
	if tok.appearanceTraits().StrokeElevation {
		return tok.ApplyOLEDFrame(el, tok.Radius.Card, OLEDFrameRest)
	}
	return el.Background(tok.Surface.Base).Border(BorderWidthBase, tok.PanelBorder()).Radius(tok.Radius.Card)
}

// ApplyInset styles el as a recessed decorative well or code cavity using
// Surface.Inset and a quiet perimeter border. For interactive inputs whose
// border is the sole visible boundary, use ApplyControl instead.
func (tok Tokens) ApplyInset(el ui.Element) ui.Element {
	return el.Background(tok.Surface.Inset).Border(BorderWidthBase, tok.InsetBorder()).Radius(tok.Radius.Control)
}

// ApplyControl styles el as an interactive input, field, or control container
// whose border serves as its primary visual boundary. It uses Border.Control
// (WCAG 1.4.11 >= 3.0:1 against Canvas, Base, and Inset across all appearances).
func (tok Tokens) ApplyControl(el ui.Element) ui.Element {
	return el.Background(tok.Surface.Inset).Border(BorderWidthBase, tok.Border.Control).Radius(tok.Radius.Control)
}

// ApplyFloating styles el as a floating popover, menu or dialog surface.
//
// Elevation (Light dual-layer shadows, Dark 1-DIP top inner highlight +
// directional shadow, and OLED NoShadow) is delegated to ApplyFloatingElevation.
// In OLED Pure Black, resting floating panels always render opaque #000000 with
// a quiet 1-DIP dark-gray perimeter border. Other modes follow PanelMaterial.
func (tok Tokens) ApplyFloating(el ui.Element) ui.Element {
	if tok.appearanceTraits().StrokeElevation {
		return tok.ApplyOLEDFrame(el, tok.Radius.Panel, OLEDFrameRest)
	}
	return tok.ApplyFloatingMaterial(el).Border(BorderWidthBase, tok.Border.Floating).Radius(tok.Radius.Panel)
}

// ApplyFloatingMaterial applies the floating surface fill and shadow using
// the caller's border and corner geometry. Translucent Light and Dark fills
// use a ReduceTransparency-aware blur. OLED Black uses opaque #000000 and
// clears stale shadows.
func (tok Tokens) ApplyFloatingMaterial(el ui.Element) ui.Element {
	tok.ApplyFloatingFill(el, tok.Surface.Overlay)
	return tok.ApplyFloatingElevation(el)
}

// ApplyFloatingFill applies the caller's fill color with a ReduceTransparency-aware
// blur when translucent. OLED Black always uses opaque black. The caller owns
// elevation, borders, and corner geometry.
func (tok Tokens) ApplyFloatingFill(el ui.Element, bg ui.Color) ui.Element {
	if tok.appearanceTraits().OpaqueFloating {
		bg = rgb000000
	}
	if bg.A < 255 {
		return el.Material(floatingBlurMaterial{radius: 12, tint: bg})
	}
	// MyGo's Background replaces gradients but leaves an attached material
	// active. Set the fill kind through LinearGradient before the solid fill.
	return el.LinearGradient(ui.LinearGradient{}).Background(bg)
}

// ApplyFloatingElevation applies layered floating elevation to el without
// changing its fill, border, or corner radius. Moon Light layers a tight
// contact shadow with an ambient drop shadow; Moon Dark adds a subtle 1-DIP
// top inner highlight above a deep directional drop shadow; OLED Pure Black
// clears all shadows via NoShadow so perimeter strokes carry separation.
func (tok Tokens) ApplyFloatingElevation(el ui.Element) ui.Element {
	el.NoShadow()
	switch {
	case tok.appearanceTraits().SuppressShadows:
		return el
	case tok.Mode == AppearanceDark:
		return el.
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, .05)).
			Shadow(0, 12, 28, -4, ui.RGBA(0, 0, 0, .34))
	default:
		return el.
			Shadow(0, 2, 6, 0, ui.RGBA(0, 0, 0, .04)).
			Shadow(0, 12, 28, -4, ui.RGBA(0, 0, 0, .09))
	}
}

func (tok Tokens) iconWellSurface(tint ui.Color) (bg, border, opaque, overlayRef ui.Color) {
	if tint.A == 0 {
		tint = tok.Text.Secondary
	}
	opaque = ui.Color{R: tint.R, G: tint.G, B: tint.B, A: 255}
	black := rgb000000
	switch {
	case tok.appearanceTraits().FlatRestingSurfaces:
		overlayRef = black
		fillMix, edgeMix := float32(.16), float32(.34)
		if tok.HighContrast {
			fillMix, edgeMix = .12, .55
		}
		bg = black.Mix(opaque, fillMix)
		border = black.Mix(opaque, edgeMix)
	case tok.Mode == AppearanceDark:
		overlayRef = Composite(tok.Surface.Overlay, tok.Surface.Canvas)
		fillAlpha, edgeAlpha := float32(.16), float32(.22)
		if tok.HighContrast {
			fillAlpha, edgeAlpha = .12, .48
		}
		bg = opaque.Alpha(fillAlpha)
		border = opaque.Alpha(edgeAlpha)
	default:
		overlayRef = Composite(tok.Surface.Overlay, tok.Surface.Canvas)
		fillAlpha, edgeAlpha := float32(.10), float32(.14)
		if tok.HighContrast {
			fillAlpha, edgeAlpha = .08, .38
		}
		bg = opaque.Alpha(fillAlpha)
		border = opaque.Alpha(edgeAlpha)
	}
	return bg, border, opaque, overlayRef
}

// ApplyIconWell styles el as a soft tinted icon plinth for a leading glyph of
// tint color (such as preview-card emblems). Pair it with IconWellGlyph(tint)
// so the glyph and plinth resolve from the same opaque hue (falling back to
// Text.Secondary when tint has zero alpha) and preserve WCAG icon contrast
// (>= 3:1 normal, >= 4.5:1 HighContrast) across Moon Light, Moon Dark, and
// OLED Pure Black.
func (tok Tokens) ApplyIconWell(el ui.Element, tint ui.Color) ui.Element {
	bg, border, _, _ := tok.iconWellSurface(tint)
	return el.Background(bg).Border(BorderWidthBase, border)
}

// IconWellGlyph returns the contrast-verified foreground glyph color paired
// with ApplyIconWell for tint. Zero-alpha tints fall back to Text.Secondary;
// non-zero tints normalize to their opaque hue so translucent seeds cannot
// yield a visible well with a faint glyph.
func (tok Tokens) IconWellGlyph(tint ui.Color) ui.Color {
	bg, _, opaque, overlayRef := tok.iconWellSurface(tint)
	target := ContrastNonText
	if tok.HighContrast {
		target = ContrastNormalText
	}
	wellSurface := Composite(bg, overlayRef)
	return adjustContrast(opaque, wellSurface, target, tok.Mode != AppearanceLight)
}

// ApplyToneSurface applies a resting semantic face with the current small radius.
func (tok Tokens) ApplyToneSurface(el ui.Element, tone Tone, solid bool) ui.Element {
	return tok.ApplyToneInteractive(el, tone, solid, false, false)
}

// ApplyToneBorder applies the semantic perimeter and current small radius.
func (tok Tokens) ApplyToneBorder(el ui.Element, tone Tone) ui.Element {
	return el.Border(BorderWidthBase, tone.Border).Radius(tok.Radius.Small)
}

// ApplyToneInteractive styles a semantic control for its current interaction state.
func (tok Tokens) ApplyToneInteractive(el ui.Element, tone Tone, solid, hovered, pressed bool) ui.Element {
	if solid {
		fill := tone.Fill
		switch {
		case pressed:
			fill = tone.FillPressed
		case hovered:
			fill = tone.FillHover
		}
		return el.Background(fill).Border(BorderWidthBase, fill).Radius(tok.Radius.Small)
	}
	bg := tone.Surface
	switch {
	case pressed:
		bg = tone.SurfacePressed
	case hovered:
		bg = tone.SurfaceHover
	}
	return el.Background(bg).Border(BorderWidthBase, tone.Border).Radius(tok.Radius.Small)
}

// ConfigureFocusRing configures MyGo's native keyboard focus ring color and
// offset on el without altering borders or painting an active ring while
// unfocused. Prefer ConfigureFocusRing on natively focusable controls.
func (tok Tokens) ConfigureFocusRing(el ui.Element, invalid bool) ui.Element {
	ring := tok.Focus.Ring
	if invalid {
		ring = tok.Focus.InvalidRing
	}
	return el.FocusRing(true).FocusRingColor(ring).FocusRingOffset(tok.Focus.Offset)
}

// ApplyFocusRing paints an outer keyboard focus or invalid-field ring around el
// using tok.Focus.Width and tok.Focus.Offset via DrawOver, so it composes
// cleanly with ApplyInteractive, ApplyControl, and underlined inputs without
// overwriting borders or leading selection marks. It replaces any existing
// DrawOver painter on el.
func (tok Tokens) ApplyFocusRing(el ui.Element, invalid bool) ui.Element {
	return tok.ApplyFocusRingRadius(el, tok.Radius.Control, invalid)
}

// ApplyFocusRingRadius paints the outer focus or invalid ring around el via
// DrawOver, using radius as the corner radius of the element it surrounds.
func (tok Tokens) ApplyFocusRingRadius(el ui.Element, radius float32, invalid bool) ui.Element {
	ring, halo := tok.PaintedFocusColors(invalid)
	width, offset := tok.Focus.Width, tok.Focus.Offset
	el.FocusRingColor(ring).FocusRingOffset(offset)
	return el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		paintFocusRing(p, r, radius, width, offset, ring, halo)
	})
}

// PaintFocusRing paints the outer focus or invalid ring around r using its
// corner radius and the theme's focus width and offset. OLED Black omits the halo.
func (tok Tokens) PaintFocusRing(p *ui.Painter, r ui.Rect, radius float32, invalid bool) {
	ring, halo := tok.PaintedFocusColors(invalid)
	paintFocusRing(p, r, radius, tok.Focus.Width, tok.Focus.Offset, ring, halo)
}

// PaintedFocusColors returns the ring and outer halo colors used when painting
// a focus or invalid indicator. Appearances with StrokeElevation omit the halo.
func (tok Tokens) PaintedFocusColors(invalid bool) (ring, halo ui.Color) {
	ring, halo = tok.Focus.Ring, tok.Focus.Halo
	if invalid {
		ring, halo = tok.Focus.InvalidRing, tok.Focus.InvalidHalo
	}
	if tok.appearanceTraits().StrokeElevation {
		halo = ui.Color{}
	}
	return ring, halo
}

func paintFocusRing(p *ui.Painter, r ui.Rect, radius, width, offset float32, ring, halo ui.Color) {
	if width <= 0 {
		width = BorderWidthStrong
	}
	expand := offset + width
	outer := ui.Rect{
		X: r.X - expand,
		Y: r.Y - expand,
		W: r.W + 2*expand,
		H: r.H + 2*expand,
	}
	ringRadius := max(0, radius+expand)
	if halo.A > 0 {
		const haloWidth = float32(2)
		haloRect := ui.Rect{
			X: outer.X - haloWidth,
			Y: outer.Y - haloWidth,
			W: outer.W + 2*haloWidth,
			H: outer.H + 2*haloWidth,
		}
		p.Stroke(haloRect, halo, ringRadius+haloWidth, haloWidth)
	}
	p.Stroke(outer, ring, ringRadius, width)
}

// InteractiveSurface returns the fill for a selectable row. A press takes
// precedence over hover or keyboard highlight within each selection state.
// Idle, unselected rows show their host surface, or the canvas in OLED Black.
func (tok Tokens) InteractiveSurface(selected, highlighted, pressed bool) ui.Color {
	switch {
	case selected && pressed:
		return tok.Selection.SurfacePressed
	case selected && highlighted:
		return tok.Selection.SurfaceHover
	case selected:
		return tok.Selection.Surface
	case pressed:
		return tok.Surface.Pressed
	case highlighted:
		return tok.Surface.Hover
	default:
		return tok.RestingSurface(ui.Transparent)
	}
}

// ApplyInteractive styles a selectable row with the left-to-right placement
// of its selection mark. Use [Tokens.ApplyInteractiveIn] for a row that
// follows the window or a local direction override.
func (tok Tokens) ApplyInteractive(el ui.Element, selected, hovered, pressed bool) ui.Element {
	return tok.applyInteractive(el, selected, hovered, pressed, ui.LeftToRight)
}

// ApplyInteractiveIn styles a selectable row and paints Selection.Mark on
// its reading-start side, inside the border. It uses Draw so an outer focus
// ring can be applied independently. Pass the row's current build context.
func (tok Tokens) ApplyInteractiveIn(c *ui.Context, el ui.Element, selected, hovered, pressed bool) ui.Element {
	dir := ui.LeftToRight
	if selected && c != nil {
		// Enter the row to include a direction set directly on the element.
		el.Children(func() { dir = c.Direction() })
	}
	return tok.applyInteractive(el, selected, hovered, pressed, dir)
}

func (tok Tokens) applyInteractive(el ui.Element, selected, hovered, pressed bool, dir ui.Direction) ui.Element {
	el.Radius(tok.Radius.Control).Background(tok.InteractiveSurface(selected, hovered, pressed)).Border(BorderWidthBase, ui.Transparent)
	if selected {
		mark := tok.Selection.Mark
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			const inset, width = 3, 3.0
			x := r.X + inset
			if dir == ui.RightToLeft {
				x = r.X + r.W - inset - width
			}
			vPad := min(float32(4), r.H*0.22)
			p.Fill(ui.Rect{X: x, Y: r.Y + vPad, W: width, H: r.H - 2*vPad}, mark, width/2)
		})
	}
	return el
}

// ApplyDisabled styles an unavailable control container using the dedicated
// Disabled surface and border tokens across all three appearances.
func (tok Tokens) ApplyDisabled(el ui.Element) ui.Element {
	return el.Background(tok.Disabled.Surface).Border(BorderWidthBase, tok.Disabled.Border).Radius(tok.Radius.Control)
}
