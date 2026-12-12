package theme

import (
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Recipes holds precompiled style bundles built once per immutable Tokens
// snapshot. Returning a recipe from theme.Style lets MyGo intern one style ID
// across matching elements and handle hover, press, focus-visible, checked,
// invalid, and disabled states with zero reactive bindings.
type Recipes struct {
	Panel          s.Attr
	Inset          s.Attr
	Control        s.Attr
	Floating       s.Attr
	Disabled       s.Attr
	ButtonNeutral  s.Attr
	ButtonPrimary  s.Attr
	ButtonQuiet    s.Attr
	ButtonDanger   s.Attr
	ButtonSelected s.Attr
	MenuItem       s.Attr
	InputSurface   s.Attr
	TreeRow        s.Attr
}

func buildRecipes(tok *Tokens) Recipes {
	disabledState := s.Disabled(
		s.Background(tok.Disabled.Surface),
		s.BorderColor(tok.Disabled.Border),
		s.TextColor(tok.Disabled.Text),
	)
	quietDisabledState := s.Disabled(
		s.Background(tok.RestingSurface(s.Transparent)),
		s.BorderColor(s.Transparent),
		s.TextColor(tok.Disabled.Text),
	)
	return Recipes{
		Panel:    tok.PanelStyle(),
		Inset:    tok.InsetStyle(),
		Control:  tok.ControlStyle(),
		Floating: tok.FloatingStyle(),
		Disabled: tok.DisabledStyle(),
		ButtonNeutral: s.Of(
			s.Background(tok.Action.Secondary),
			s.BorderWidth(BorderWidthBase),
			s.BorderColor(tok.Action.SecondaryBorder),
			s.TextColor(tok.Action.OnSecondary),
			s.Radius(tok.Radius.Control),
			s.Hover(s.Background(tok.Action.SecondaryHover), s.BorderColor(tok.Action.SecondaryBorderHover)),
			s.Pressed(s.Background(tok.Action.SecondaryPressed), s.BorderColor(tok.Action.SecondaryBorderPressed)),
			disabledState,
		),
		ButtonPrimary: s.Of(
			s.Background(tok.Action.Primary),
			s.BorderWidth(BorderWidthBase),
			s.BorderColor(tok.Action.PrimaryBorder),
			s.TextColor(tok.Action.OnPrimary),
			s.Radius(tok.Radius.Control),
			s.Hover(s.Background(tok.Action.PrimaryHover), s.BorderColor(tok.Action.PrimaryBorderHover)),
			s.Pressed(s.Background(tok.Action.PrimaryPressed), s.BorderColor(tok.Action.PrimaryBorderPressed)),
			disabledState,
		),
		ButtonQuiet: s.Of(
			s.Background(tok.RestingSurface(s.Transparent)),
			s.BorderWidth(BorderWidthBase),
			s.BorderColor(s.Transparent),
			s.TextColor(tok.Action.OnGhost),
			s.Radius(tok.Radius.Control),
			s.Hover(s.Background(tok.Action.GhostHover), s.BorderColor(tok.Action.GhostBorderHover)),
			s.Pressed(s.Background(tok.Action.GhostPressed), s.BorderColor(tok.Action.GhostBorderPressed)),
			disabledState,
		),
		ButtonDanger: s.Of(
			s.Background(tok.Action.DangerSurface),
			s.BorderWidth(BorderWidthBase),
			s.BorderColor(tok.Action.DangerBorder),
			s.TextColor(tok.Action.DangerText),
			s.Radius(tok.Radius.Control),
			s.Hover(s.Background(tok.Action.DangerSurfaceHover)),
			s.Pressed(s.Background(tok.Action.DangerSurfacePressed)),
			disabledState,
		),
		ButtonSelected: s.Of(
			s.Background(tok.Selection.Surface),
			s.BorderWidth(BorderWidthBase),
			s.BorderColor(tok.Selection.Border),
			s.TextColor(tok.Selection.Text),
			s.Radius(tok.Radius.Control),
			s.Hover(s.Background(tok.Selection.SurfaceHover)),
			s.Pressed(s.Background(tok.Selection.SurfacePressed)),
			disabledState,
		),
		MenuItem: s.Of(
			s.Background(tok.RestingSurface(s.Transparent)),
			s.BorderWidth(BorderWidthBase),
			s.BorderColor(s.Transparent),
			s.TextColor(tok.Text.Primary),
			s.Radius(tok.Radius.Control),
			s.Hover(s.Background(tok.Surface.Hover), s.BorderColor(tok.Action.GhostBorderHover)),
			s.Pressed(s.Background(tok.Surface.Pressed), s.BorderColor(tok.Action.GhostBorderPressed)),
			s.FocusVisible(s.Background(tok.Surface.Hover), s.BorderColor(tok.Focus.Ring)),
			quietDisabledState,
		),
		InputSurface: s.Of(
			s.Background(tok.Surface.Inset),
			s.BorderWidth(BorderWidthBase),
			s.BorderColor(tok.Border.Control),
			s.TextColor(tok.Text.Primary),
			s.PlaceholderColor(tok.Text.Muted),
			s.CaretColor(tok.Text.Primary),
			s.SelectionColor(tok.Selection.TextSurface),
			s.Radius(tok.Radius.Control),
			s.Hover(s.BorderColor(tok.Border.Strong)),
			s.FocusWithin(s.BorderColor(tok.Focus.Ring)),
			s.Invalid(s.BorderColor(tok.Focus.InvalidRing)),
			disabledState,
		),
		TreeRow: s.Of(
			s.Background(tok.RestingSurface(s.Transparent)),
			s.BorderWidth(BorderWidthBase),
			s.BorderColor(s.Transparent),
			s.TextColor(tok.Text.Primary),
			s.Radius(tok.Radius.Control),
			s.Hover(s.Background(tok.Surface.Hover), s.BorderColor(tok.Action.GhostBorderHover)),
			s.Pressed(s.Background(tok.Surface.Pressed), s.BorderColor(tok.Action.GhostBorderPressed)),
			s.Checked(
				s.Background(tok.Selection.Surface),
				s.BorderColor(tok.SelectionOutline()),
				s.TextColor(tok.Selection.Text),
			),
			s.FocusVisible(s.BorderColor(tok.Focus.Ring)),
			quietDisabledState,
		),
	}
}

type floatingBlurMaterial struct {
	radius float32
	tint   s.Color
}

// RestingSurface returns the resting face for a container or idle row.
// Flat surfaces use Canvas even when the supplied fill is transparent.
func (tok Tokens) RestingSurface(fill s.Color) s.Color {
	if tok.appearanceTraits().FlatRestingSurfaces {
		return tok.Surface.Canvas
	}
	return fill
}

// PanelBorder returns the perimeter color of a resting card or grouped panel.
func (tok Tokens) PanelBorder() s.Color {
	if tok.appearanceTraits().StrokeElevation {
		return tok.OLEDFrameBorder(OLEDFrameRest)
	}
	return tok.InsetBorder()
}

// InsetBorder returns the quiet perimeter of a decorative well or row divider.
func (tok Tokens) InsetBorder() s.Color {
	if tok.appearanceTraits().StrongBorders {
		return tok.Border.Base
	}
	return tok.Border.Subtle
}

// ControlInsetBorder returns the quiet perimeter of an inset control track,
// badge, or recessed cue that promotes to Border.Control under StrongBorders.
func (tok Tokens) ControlInsetBorder() s.Color {
	if tok.appearanceTraits().StrongBorders {
		return tok.Border.Control
	}
	return tok.Border.Subtle
}

// SelectionOutline returns the extra perimeter for a selected row or badge.
func (tok Tokens) SelectionOutline() s.Color {
	if tok.appearanceTraits().StrongBorders {
		return tok.Selection.Border
	}
	return s.Transparent
}

// CheckFill returns the default checked fill and mark foreground colors for a
// selection indicator. Flat resting surfaces pair Text.Primary with
// Surface.Canvas; other appearances use Action.Primary with Action.OnPrimary.
func (tok Tokens) CheckFill() (fill, ink s.Color) {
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
		p.FillRadii(box, radii, WithAlpha8(m.tint, 255))
		return
	}
	glass.Blur{Radius: m.radius}.PaintMaterial(p, box, radii)
	if m.tint.A > 0 {
		p.FillRadii(box, radii, m.tint)
	}
}

// PanelStyle returns a style.Attr for a resting card or grouped container using
// the active appearance's surface and border hierarchy. In OLED Pure Black it
// keeps a pure #000000 face with a quiet 1-DIP dark-gray perimeter border and
// zero shadow.
func (tok Tokens) PanelStyle() s.Attr {
	if tok.appearanceTraits().StrokeElevation {
		return tok.OLEDFrameStyle(tok.Radius.Card, OLEDFrameRest)
	}
	return s.Of(
		s.Background(tok.Surface.Base),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(tok.PanelBorder()),
		s.Radius(tok.Radius.Card),
		s.Shadow(s.BoxShadow{}),
	)
}

// InsetStyle returns a style.Attr for a recessed decorative well or code cavity
// using Surface.Inset and a quiet perimeter border. For interactive inputs
// whose border is the sole visible boundary, use ControlStyle instead.
func (tok Tokens) InsetStyle() s.Attr {
	return s.Of(
		s.Background(tok.Surface.Inset),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(tok.InsetBorder()),
		s.Radius(tok.Radius.Control),
	)
}

// ControlStyle returns a style.Attr for an interactive input, field, or control
// container whose border serves as its primary visual boundary. It uses
// Border.Control (WCAG 1.4.11 >= 3.0:1 against Canvas, Base, and Inset across
// all appearances).
func (tok Tokens) ControlStyle() s.Attr {
	return s.Of(
		s.Background(tok.Surface.Inset),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(tok.Border.Control),
		s.Radius(tok.Radius.Control),
	)
}

// FloatingStyle returns a style.Attr for a floating popover, menu, or dialog
// surface. Pair it with Element.MaterialFunc returning tok.FloatingMaterial()
// so translucent Light/Dark overlays enable backdrop blur while PanelSolid,
// OLED Pure Black, and ReduceTransparency render solid backgrounds cleanly.
func (tok Tokens) FloatingStyle() s.Attr {
	return tok.floatingStyle(tok.Radius.Panel)
}

// FloatingCardStyle uses the compact card corners for a floating menu.
func (tok Tokens) FloatingCardStyle() s.Attr {
	return tok.floatingStyle(tok.Radius.Card)
}

func (tok Tokens) floatingStyle(radius float32) s.Attr {
	if tok.appearanceTraits().StrokeElevation {
		return tok.OLEDFrameStyle(radius, OLEDFrameRest)
	}
	return s.Of(
		s.Background(tok.Surface.Overlay),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(tok.Border.Floating),
		s.Radius(radius),
		tok.FloatingElevationStyle(),
	)
}

// OpaqueFloating reports whether floating surfaces must render opaque without
// backdrop blur — true for OLED Pure Black (Traits.OpaqueFloating), PanelSolid,
// or when ReduceTransparency is enabled.
func (tok Tokens) OpaqueFloating() bool {
	return tok.appearanceTraits().OpaqueFloating || tok.PanelMaterial != PanelTranslucent || tok.ReduceTransparency
}

// FloatingMaterial returns the ReduceTransparency-aware backdrop blur material
// for tok.Surface.Overlay when translucent, or nil for opaque floating surfaces
// (PanelSolid, OLED Pure Black, or ReduceTransparency).
func (tok Tokens) FloatingMaterial() ui.Material {
	return tok.FloatingMaterialFor(tok.Surface.Overlay)
}

// FloatingMaterialFor returns a ReduceTransparency-aware backdrop blur material
// for translucent bg, or nil when OpaqueFloating reports true (OLED Pure Black,
// PanelSolid, or ReduceTransparency) or bg is already opaque. Pair with
// s.Background(tok.FloatingFillFor(bg)) so custom translucent backgrounds
// become opaque whenever backdrop blur is disabled.
func (tok Tokens) FloatingMaterialFor(bg s.Color) ui.Material {
	if tok.OpaqueFloating() || bg.A >= 255 {
		return nil
	}
	return floatingBlurMaterial{radius: 12, tint: bg}
}

// FloatingFillFor returns the effective floating background color for bg under
// the active appearance's material policy. Under OLED Pure Black it returns
// Surface.Overlay (#000000); under PanelSolid or ReduceTransparency it makes
// translucent bg opaque (or falls back to opaque Surface.Overlay when bg is
// empty/transparent); under PanelTranslucent with transparency allowed it
// returns bg unchanged.
func (tok Tokens) FloatingFillFor(bg s.Color) s.Color {
	if tok.appearanceTraits().OpaqueFloating {
		return tok.Surface.Overlay
	}
	if tok.OpaqueFloating() {
		if !bg.IsSet() || bg == s.Transparent {
			return tok.Surface.Overlay
		}
		if bg.A < 255 {
			return WithAlpha8(bg, 255)
		}
	}
	return bg
}

// FloatingElevationStyle returns layered floating elevation shadows without
// altering fill, border, or corner radius. Light layers a tight contact shadow
// with an ambient drop shadow; Dark adds a subtle 1-DIP top inner highlight
// above a deep directional drop shadow; OLED Pure Black clears all shadows.
func (tok Tokens) FloatingElevationStyle() s.Attr {
	switch {
	case tok.appearanceTraits().SuppressShadows:
		return s.Shadow(s.BoxShadow{})
	case tok.Mode == AppearanceDark:
		return s.Shadow(
			s.BoxShadow{X: 0, Y: 1, Blur: 0, Spread: 0, Color: s.RGBA(255, 255, 255, .05), Inset: true},
			s.BoxShadow{X: 0, Y: 12, Blur: 28, Spread: -4, Color: s.RGBA(0, 0, 0, .34)},
		)
	default:
		return s.Shadow(
			s.BoxShadow{X: 0, Y: 2, Blur: 6, Spread: 0, Color: s.RGBA(0, 0, 0, .04)},
			s.BoxShadow{X: 0, Y: 12, Blur: 28, Spread: -4, Color: s.RGBA(0, 0, 0, .09)},
		)
	}
}

func (tok Tokens) iconWellSurface(tint s.Color) (bg, border, opaque, overlayRef s.Color) {
	if tint.A == 0 {
		tint = tok.Text.Secondary
	}
	opaque = s.RGB(tint.R, tint.G, tint.B)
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

// IconWellStyle returns a style.Attr for a soft tinted icon plinth for a
// leading glyph of tint color. Pair it with IconWellGlyph(tint) so the glyph
// and plinth resolve from the same opaque hue and preserve WCAG icon contrast
// (>= 3:1 normal, >= 4.5:1 HighContrast) across Light, Dark, and OLED Pure Black.
func (tok Tokens) IconWellStyle(tint s.Color) s.Attr {
	bg, border, _, _ := tok.iconWellSurface(tint)
	return s.Of(
		s.Background(bg),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(border),
	)
}

// IconWellGlyph returns the contrast-verified foreground glyph color paired
// with IconWellStyle for tint. Zero-alpha tints fall back to Text.Secondary;
// non-zero tints normalize to their opaque hue so translucent seeds cannot
// yield a visible well with a faint glyph.
func (tok Tokens) IconWellGlyph(tint s.Color) s.Color {
	bg, _, opaque, overlayRef := tok.iconWellSurface(tint)
	target := ContrastNonText
	if tok.HighContrast {
		target = ContrastNormalText
	}
	wellSurface := Composite(bg, overlayRef)
	return adjustContrast(opaque, wellSurface, target, tok.Mode != AppearanceLight)
}

// ToneSurfaceStyle returns a resting semantic surface style with the current
// small corner radius.
func (tok Tokens) ToneSurfaceStyle(tone Tone, solid bool) s.Attr {
	return tok.ToneInteractiveStateStyle(tone, solid, false, false)
}

// ToneBorderStyle returns a semantic perimeter border with the current small
// corner radius.
func (tok Tokens) ToneBorderStyle(tone Tone) s.Attr {
	return s.Of(
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(tone.Border),
		s.Radius(tok.Radius.Small),
	)
}

// ToneInteractiveStyle returns a semantic control style with native s.Hover and
// s.Pressed state layers using concrete colors (zero reactive hover bindings).
func (tok Tokens) ToneInteractiveStyle(tone Tone, solid bool) s.Attr {
	if solid {
		return s.Of(
			s.Background(tone.Fill),
			s.BorderWidth(BorderWidthBase),
			s.BorderColor(tone.Fill),
			s.TextColor(tone.OnFill),
			s.Radius(tok.Radius.Small),
			s.Hover(s.Background(tone.FillHover), s.BorderColor(tone.FillHover)),
			s.Pressed(s.Background(tone.FillPressed), s.BorderColor(tone.FillPressed)),
		)
	}
	return s.Of(
		s.Background(tone.Surface),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(tone.Border),
		s.TextColor(tone.Text),
		s.Radius(tok.Radius.Small),
		s.Hover(s.Background(tone.SurfaceHover)),
		s.Pressed(s.Background(tone.SurfacePressed)),
	)
}

// ToneInteractiveStateStyle returns a semantic control style for explicitly
// supplied interaction flags.
func (tok Tokens) ToneInteractiveStateStyle(tone Tone, solid, hovered, pressed bool) s.Attr {
	if solid {
		fill := tone.Fill
		switch {
		case pressed:
			fill = tone.FillPressed
		case hovered:
			fill = tone.FillHover
		}
		return s.Of(
			s.Background(fill),
			s.BorderWidth(BorderWidthBase),
			s.BorderColor(fill),
			s.TextColor(tone.OnFill),
			s.Radius(tok.Radius.Small),
		)
	}
	bg := tone.Surface
	switch {
	case pressed:
		bg = tone.SurfacePressed
	case hovered:
		bg = tone.SurfaceHover
	}
	return s.Of(
		s.Background(bg),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(tone.Border),
		s.TextColor(tone.Text),
		s.Radius(tok.Radius.Small),
	)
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

// PaintFocusRing paints the outer focus or invalid ring around r using its
// corner radius and the theme's focus width and offset. OLED Black omits the halo.
func (tok Tokens) PaintFocusRing(p *ui.Painter, r ui.Rect, radius float32, invalid bool) {
	ring, halo := tok.PaintedFocusColors(invalid)
	paintFocusRing(p, r, radius, tok.Focus.Width, tok.Focus.Offset, ring, halo)
}

// PaintedFocusColors returns the ring and outer halo colors used when painting
// a focus or invalid indicator. Appearances with StrokeElevation omit the halo.
func (tok Tokens) PaintedFocusColors(invalid bool) (ring, halo s.Color) {
	ring, halo = tok.Focus.Ring, tok.Focus.Halo
	if invalid {
		ring, halo = tok.Focus.InvalidRing, tok.Focus.InvalidHalo
	}
	if tok.appearanceTraits().StrokeElevation {
		halo = s.Color{}
	}
	return ring, halo
}

func paintFocusRing(p *ui.Painter, r ui.Rect, radius, width, offset float32, ring, halo s.Color) {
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
		p.Border(haloRect, halo, haloWidth, ringRadius+haloWidth)
	}
	p.Border(outer, ring, width, ringRadius)
}

// InteractiveSurface returns the fill for a selectable row. A press takes
// precedence over hover or keyboard highlight within each selection state.
// Idle, unselected rows show their host surface, or the canvas in OLED Black.
func (tok Tokens) InteractiveSurface(selected, highlighted, pressed bool) s.Color {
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
		return tok.RestingSurface(s.Transparent)
	}
}

// InteractiveStyle returns the surface, transparent 1-DIP border, and control
// radius for a selectable row. Pair with PaintSelectionMark inside Draw when
// selected to paint the leading selection indicator.
func (tok Tokens) InteractiveStyle(selected, hovered, pressed bool) s.Attr {
	return s.Of(
		s.Radius(tok.Radius.Control),
		s.Background(tok.InteractiveSurface(selected, hovered, pressed)),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(s.Transparent),
	)
}

// PaintSelectionMark paints tok.Selection.Mark on the reading-start side of r,
// inset inside the element's border.
func (tok Tokens) PaintSelectionMark(p *ui.Painter, r ui.Rect, dir ui.Direction) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	const inset, width = float32(3), float32(3)
	x := r.X + inset
	if dir == ui.RightToLeft {
		x = r.X + r.W - inset - width
	}
	vPad := min(float32(4), r.H*0.22)
	p.Fill(ui.Rect{X: x, Y: r.Y + vPad, W: width, H: r.H - 2*vPad}, tok.Selection.Mark, width/2)
}

// DisabledStyle returns a style.Attr for an unavailable control container using
// the dedicated Disabled surface, border, and text tokens across all appearances.
func (tok Tokens) DisabledStyle() s.Attr {
	return s.Of(
		s.Background(tok.Disabled.Surface),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(tok.Disabled.Border),
		s.TextColor(tok.Disabled.Text),
		s.Radius(tok.Radius.Control),
	)
}

// InsideStrokeStyle returns an inset box-shadow attribute drawing a stroke
// strictly inside an element's border box without altering layout geometry.
// Non-positive widths or zero-alpha colors return an empty attribute.
func InsideStrokeStyle(width float32, color s.Color) s.Attr {
	if width <= 0 || color.A == 0 {
		return s.Attr{}
	}
	return s.Shadow(s.BoxShadow{Spread: width, Color: color, Inset: true})
}

// MutedDiffColor dims both the ink and backing of an inactive change
// while retaining the source color's relative opacity.
func MutedDiffColor(color s.Color) s.Color {
	return color.Alpha(.55)
}
