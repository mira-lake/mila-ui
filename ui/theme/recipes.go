package theme

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
)

type floatingBlurMaterial struct {
	radius float32
	tint   ui.Color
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
// appearance's surface and border hierarchy. In OLED Black it keeps a pure
// #000000 face with a dark-gray mid-edge hairline and white corner brackets.
// The brackets use DrawOver. Apply a focus ring to a separate element to keep both painters.
func (tok Tokens) ApplyPanel(el ui.Element) ui.Element {
	if tok.Mode == AppearanceBlack {
		spec := tok.OLEDCornerSpec(false, CornerBracketRest)
		return ApplyCornerBrackets(el, tok.Radius.Card, spec)
	}
	border := tok.Border.Subtle
	if tok.HighContrast {
		border = tok.Border.Base
	}
	return el.Background(tok.Surface.Base).Border(BorderWidthBase, border).Radius(tok.Radius.Card)
}

// ApplyPanel is the theme-resolved shorthand for TokensFor(t).ApplyPanel(el).
func ApplyPanel(el ui.Element, t *ui.Theme) ui.Element {
	return TokensFor(t).ApplyPanel(el)
}

// ApplyInset styles el as a recessed decorative well or code cavity using
// Surface.Inset and a quiet perimeter border. For interactive inputs whose
// border is the sole visible boundary, use ApplyControl instead.
func (tok Tokens) ApplyInset(el ui.Element) ui.Element {
	border := tok.Border.Subtle
	if tok.Mode == AppearanceBlack || tok.HighContrast {
		border = tok.Border.Base
	}
	return el.Background(tok.Surface.Inset).Border(BorderWidthBase, border).Radius(tok.Radius.Control)
}

// ApplyInset is the theme-resolved shorthand for TokensFor(t).ApplyInset(el).
func ApplyInset(el ui.Element, t *ui.Theme) ui.Element {
	return TokensFor(t).ApplyInset(el)
}

// ApplyControl styles el as an interactive input, field, or control container
// whose border serves as its primary visual boundary. It uses Border.Control
// (WCAG 1.4.11 >= 3.0:1 against Canvas, Base, and Inset across all appearances).
func (tok Tokens) ApplyControl(el ui.Element) ui.Element {
	return el.Background(tok.Surface.Inset).Border(BorderWidthBase, tok.Border.Control).Radius(tok.Radius.Control)
}

// ApplyControl is the theme-resolved shorthand for TokensFor(t).ApplyControl(el).
func ApplyControl(el ui.Element, t *ui.Theme) ui.Element {
	return TokensFor(t).ApplyControl(el)
}

// ApplyFloating styles el as a floating popover, menu or dialog surface.
//
// Elevation (Light dual-layer shadows, Dark 1-DIP top inner highlight +
// directional shadow, and OLED NoShadow) is delegated to ApplyFloatingElevation.
// In OLED Pure Black, resting floating panels always render opaque #000000 with
// dark-gray perimeter hairline and white corner brackets, even if OverlayOpacity
// is configured below 1.0.
//
// In Moon Light and Moon Dark, optional Appearance overlay opacity uses a
// ReduceTransparency-aware frosted material when translucent and an opaque
// Surface.Overlay background otherwise. Only the first appearance is consulted.
// A missing or nil first appearance uses the token overlay. Otherwise its overlay
// is used even if its mode differs from the tokens, so pass the window’s appearance.
func (tok Tokens) ApplyFloating(el ui.Element, appearances ...*Appearance) ui.Element {
	styled := tok.ApplyFloatingMaterial(el, appearances...)
	if tok.Mode == AppearanceBlack {
		spec := tok.OLEDCornerSpec(true, CornerBracketRest)
		return ApplyCornerBrackets(styled, tok.Radius.Panel, spec)
	}
	return styled.Border(BorderWidthBase, tok.Border.Floating).Radius(tok.Radius.Panel)
}

// ApplyFloatingMaterial applies the floating surface fill and shadow using
// the caller's border and corner geometry. Translucent Light and Dark fills
// use a ReduceTransparency-aware blur. OLED Black uses opaque #000000 and
// clears stale shadows.
func (tok Tokens) ApplyFloatingMaterial(el ui.Element, appearances ...*Appearance) ui.Element {
	tok.ApplyFloatingFill(el, OverlayColor(tok.Surface.Overlay, appearances))
	return tok.ApplyFloatingElevation(el)
}

// ApplyFloatingFill applies the caller's fill color with a ReduceTransparency-aware
// blur when translucent. OLED Black always uses opaque black. The caller owns
// elevation, borders, and corner geometry.
func (tok Tokens) ApplyFloatingFill(el ui.Element, bg ui.Color) ui.Element {
	if tok.Mode == AppearanceBlack {
		bg = rgb000000
	}
	if tok.ReduceTransparency {
		bg.A = 255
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
	switch tok.Mode {
	case AppearanceBlack:
		return el
	case AppearanceDark:
		return el.
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, .05)).
			Shadow(0, 12, 28, -4, ui.RGBA(0, 0, 0, .34))
	default:
		return el.
			Shadow(0, 2, 6, 0, ui.RGBA(0, 0, 0, .04)).
			Shadow(0, 12, 28, -4, ui.RGBA(0, 0, 0, .09))
	}
}

// ApplyFloatingElevation is the theme-resolved shorthand for
// TokensFor(t).ApplyFloatingElevation.
func ApplyFloatingElevation(el ui.Element, t *ui.Theme) ui.Element {
	return TokensFor(t).ApplyFloatingElevation(el)
}

func (tok Tokens) iconWellSurface(tint ui.Color) (bg, border, opaque, overlayRef ui.Color) {
	if tint.A == 0 {
		tint = tok.Text.Secondary
	}
	opaque = ui.Color{R: tint.R, G: tint.G, B: tint.B, A: 255}
	black := rgb000000
	switch tok.Mode {
	case AppearanceBlack:
		overlayRef = black
		fillMix, edgeMix := float32(.16), float32(.34)
		if tok.HighContrast {
			fillMix, edgeMix = .12, .55
		}
		bg = black.Mix(opaque, fillMix)
		border = black.Mix(opaque, edgeMix)
	case AppearanceDark:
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

// ApplyIconWell is the theme-resolved shorthand for TokensFor(t).ApplyIconWell.
func ApplyIconWell(el ui.Element, t *ui.Theme, tint ui.Color) ui.Element {
	return TokensFor(t).ApplyIconWell(el, tint)
}

// IconWellGlyph is the theme-resolved shorthand for TokensFor(t).IconWellGlyph.
func IconWellGlyph(t *ui.Theme, tint ui.Color) ui.Color {
	return TokensFor(t).IconWellGlyph(tint)
}

// ApplyFloating styles el as a floating surface for t. Only the first
// appearance is considered. A non-nil Theme matching t supplies the tokens
// and overlay. A nil Theme supplies only the overlay. A missing, nil or
// mismatched appearance uses the window's defaults from [TokensFor].
func ApplyFloating(el ui.Element, t *ui.Theme, appearances ...*Appearance) ui.Element {
	tok, accepted := resolveFloating(t, appearances)
	return tok.ApplyFloating(el, accepted...)
}

// ApplyFloatingMaterial applies the floating fill and shadow for t, preserving
// the caller's border and corner geometry. It accepts the first appearance
// under the same theme-matching rules as [ApplyFloating].
func ApplyFloatingMaterial(el ui.Element, t *ui.Theme, appearances ...*Appearance) ui.Element {
	tok, accepted := resolveFloating(t, appearances)
	return tok.ApplyFloatingMaterial(el, accepted...)
}

func resolveFloating(t *ui.Theme, appearances []*Appearance) (Tokens, []*Appearance) {
	if len(appearances) > 0 && appearances[0] != nil {
		switch app := appearances[0]; app.Theme {
		case nil:
			return TokensFor(t), appearances[:1]
		case t:
			return TokensForAppearance(app), appearances[:1]
		}
	}
	return TokensFor(t), nil
}

// ApplyToneSurface styles el with a coordinated resting semantic Tone face and
// border. When solid is true it uses the high-emphasis Fill; otherwise it uses
// the quiet Surface + Border pairing.
func ApplyToneSurface(el ui.Element, tone Tone, solid bool) ui.Element {
	return ApplyToneInteractive(el, tone, solid, false, false)
}

// ApplyToneInteractive styles el with a coordinated semantic Tone across resting,
// hovered, and pressed states for both quiet (Surface/SurfaceHover/SurfacePressed)
// and solid (Fill/FillHover/FillPressed) emphasis levels.
func ApplyToneInteractive(el ui.Element, tone Tone, solid, hovered, pressed bool) ui.Element {
	return (Tokens{Radius: RadiusTokensFor(RadiusCompact)}).ApplyToneInteractive(el, tone, solid, hovered, pressed)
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

// ConfigureFocusRing is the theme-resolved shorthand for TokensFor(t).ConfigureFocusRing.
func ConfigureFocusRing(el ui.Element, t *ui.Theme, invalid bool) ui.Element {
	return TokensFor(t).ConfigureFocusRing(el, invalid)
}

// ApplyFocusRing paints an outer keyboard focus or invalid-field ring around el
// using tok.Focus.Width and tok.Focus.Offset via DrawOver, so it composes
// cleanly with ApplyInteractive, ApplyControl, and underlined inputs without
// overwriting borders or leading selection marks. It replaces an existing
// DrawOver painter, including OLED corner brackets installed by ApplyPanel.
func (tok Tokens) ApplyFocusRing(el ui.Element, invalid bool) ui.Element {
	return tok.ApplyFocusRingRadius(el, tok.Radius.Control, invalid)
}

// ApplyFocusRingRadius paints the outer focus or invalid ring around el via
// DrawOver, using radius as the corner radius of the element it surrounds.
func (tok Tokens) ApplyFocusRingRadius(el ui.Element, radius float32, invalid bool) ui.Element {
	ring, halo := tok.paintedFocusColors(invalid)
	width, offset := tok.Focus.Width, tok.Focus.Offset
	el.FocusRingColor(ring).FocusRingOffset(offset)
	return el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		paintFocusRing(p, r, radius, width, offset, ring, halo)
	})
}

// PaintFocusRing paints the outer focus or invalid ring around r using its
// corner radius and the theme's focus width and offset. OLED Black omits the halo.
func (tok Tokens) PaintFocusRing(p *ui.Painter, r ui.Rect, radius float32, invalid bool) {
	ring, halo := tok.paintedFocusColors(invalid)
	paintFocusRing(p, r, radius, tok.Focus.Width, tok.Focus.Offset, ring, halo)
}

func (tok Tokens) paintedFocusColors(invalid bool) (ui.Color, ui.Color) {
	ring, halo := tok.Focus.Ring, tok.Focus.Halo
	if invalid {
		ring, halo = tok.Focus.InvalidRing, tok.Focus.InvalidHalo
	}
	if tok.Mode == AppearanceBlack {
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

// ApplyFocusRing is the theme-resolved shorthand for TokensFor(t).ApplyFocusRing.
func ApplyFocusRing(el ui.Element, t *ui.Theme, invalid bool) ui.Element {
	return TokensFor(t).ApplyFocusRing(el, invalid)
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
	case tok.Mode == AppearanceBlack:
		return tok.Surface.Canvas
	default:
		return ui.Transparent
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
	if selected {
		// Enter the row to include a direction set directly on the element.
		el.Children(func() { dir = c.Direction() })
	}
	return tok.applyInteractive(el, selected, hovered, pressed, dir)
}

func (tok Tokens) applyInteractive(el ui.Element, selected, hovered, pressed bool, dir ui.Direction) ui.Element {
	boundary := ui.Transparent
	if selected {
		boundary = tok.Selection.Border
	}
	el.Radius(tok.Radius.Control).Background(tok.InteractiveSurface(selected, hovered, pressed)).Border(BorderWidthBase, boundary)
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

// ApplyInteractive is the theme-resolved shorthand for [Tokens.ApplyInteractive].
// Its selection mark is on the left. Use [Tokens.ApplyInteractiveIn] in
// bidirectional layouts.
func ApplyInteractive(el ui.Element, t *ui.Theme, selected, hovered, pressed bool) ui.Element {
	return TokensFor(t).ApplyInteractive(el, selected, hovered, pressed)
}

// ApplyDisabled styles an unavailable control container using the dedicated
// Disabled surface and border tokens across all three appearances.
func (tok Tokens) ApplyDisabled(el ui.Element) ui.Element {
	return el.Background(tok.Disabled.Surface).Border(BorderWidthBase, tok.Disabled.Border).Radius(tok.Radius.Control)
}

// ApplyDisabled is the theme-resolved shorthand for TokensFor(t).ApplyDisabled.
func ApplyDisabled(el ui.Element, t *ui.Theme) ui.Element {
	return TokensFor(t).ApplyDisabled(el)
}
