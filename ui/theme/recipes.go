package theme

import (
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

type floatingBlurMaterial struct {
	radius         float32
	tint, fallback s.Color
}

// ValueScaleSpec describes the appearance-driven parameters for mapping
// normalized activity values between a neutral resting base and an accent color.
type ValueScaleSpec struct {
	// Base is the neutral resting surface color for zero-activity entries.
	Base s.Color
	// EmptyFacet is the neutral surface color for known-zero or empty facets.
	EmptyFacet s.Color
	// ShadeTarget is the neutral color mixed into shaded side facets.
	ShadeTarget s.Color
	// ShadeStrength scales how strongly side facets darken toward ShadeTarget.
	ShadeStrength float32
	// FloorWeight is the minimum blend weight applied to positive values.
	FloorWeight float32
	// ZeroOutline reports whether zero-activity cells require a perimeter hairline
	// on flat resting surfaces.
	ZeroOutline bool
	// LegendZeroBorder is the optional perimeter color for the zero-level swatch
	// in continuous value legends; zero means no border.
	LegendZeroBorder s.Color
}

// ValueScale returns the semantic base, floor blend weight, facet shading, and
// zero-level outline roles for activity value scales in this appearance.
func (tok Tokens) ValueScale() ValueScaleSpec {
	traits := tok.appearanceTraits()
	if tok.Mode.normalized() == AppearanceLight {
		return ValueScaleSpec{
			Base:          tok.Surface.Subtle,
			EmptyFacet:    tok.Border.Base,
			ShadeTarget:   tok.Border.Strong,
			ShadeStrength: 0.22,
			FloorWeight:   0.24,
			ZeroOutline:   traits.StrokeElevation,
		}
	}
	floor := float32(0.18)
	if traits.FlatRestingSurfaces {
		floor = 0.26
	}
	return ValueScaleSpec{
		Base:             tok.Surface.Subtle,
		EmptyFacet:       tok.Border.Subtle,
		ShadeTarget:      tok.Surface.Subtle,
		ShadeStrength:    0.20,
		FloorWeight:      floor,
		ZeroOutline:      traits.StrokeElevation,
		LegendZeroBorder: tok.Border.Subtle,
	}
}

// FieldSurface returns the resting face of an editable input field: pure white
// in Light appearances, Surface.Inset in Dark, and Surface.Canvas on flat
// resting surfaces. A nil receiver returns the unset color.
func (tok *Tokens) FieldSurface() s.Color {
	switch {
	case tok == nil:
		return s.Color{}
	case tok.Traits.FlatRestingSurfaces:
		return tok.Surface.Canvas
	case tok.Mode.normalized() != AppearanceLight:
		return tok.Surface.Inset
	default:
		return rgbFFFFFF
	}
}

// FilledSurface returns the idle face of a filled input. Flat surfaces
// use Hover directly. A nil receiver returns the unset color.
func (tok *Tokens) FilledSurface() s.Color {
	switch {
	case tok == nil:
		return s.Color{}
	case tok.Traits.FlatRestingSurfaces:
		return tok.Surface.Hover
	case tok.Mode == AppearanceDark:
		return tok.Surface.Raised.Mix(tok.Text.Primary, .045)
	default:
		return tok.Surface.Base.Mix(tok.Text.Primary, .06)
	}
}

// ReadingLink returns concrete text and persistent underline colors for prose.
// An unset underline leaves decoration to hover. A nil receiver returns two
// unset colors.
func (tok *Tokens) ReadingLink() (ink, underline s.Color) {
	if tok == nil {
		return s.Color{}, s.Color{}
	}
	ink = tok.Action.Primary
	if tok.Mode == AppearanceDark || tok.customAccent {
		ink = tok.Action.InlineText
	}
	if tok.Mode == AppearanceBlack {
		underline = tok.Border.FrameFocus
		if tok.HighContrast {
			underline = tok.Border.Hairline
		}
	}
	return ink, underline
}

// HighlightOutline returns the ring ink and whether to stroke a highlighted
// choice. Draw only when draw is true, even for transparent or symbolic ink.
// A nil receiver returns the unset color and false.
func (tok *Tokens) HighlightOutline() (ink s.Color, draw bool) {
	if tok == nil {
		return s.Color{}, false
	}
	return tok.Focus.Ring, tok.Traits.StrongBorders
}

// DisabledValueColor represents a disabled data value only. Pass the
// resolved scale base and the value color after selection and filtering.
// This is not a general-purpose color mixing operation.
func DisabledValueColor(base, value s.Color) s.Color {
	return base.Mix(value, .4)
}

// RestingSurface returns the resting face for a container or idle row.
// Flat surfaces use Canvas even when the supplied fill is transparent.
func (tok Tokens) RestingSurface(fill s.Color) s.Color {
	return tok.restingSurface(fill)
}

func (tok *Tokens) restingSurface(fill s.Color) s.Color {
	if tok.appearanceTraits().FlatRestingSurfaces {
		return tok.Surface.Canvas
	}
	return fill
}

// RunningFrameStyle adds a quiet accent wash to a row's resting fill.
// Transparent rows let the host surface show through. On pure black it
// only changes the color of an existing border, leaving the background
// and border width untouched. Nil tokens set no attributes.
func (tok *Tokens) RunningFrameStyle(fill s.Color) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	if tok.appearanceTraits().StrokeElevation {
		return s.BorderColor(tok.Border.FrameHover.Mix(tok.Border.FrameFocus, .6))
	}
	seed := tok.AccentSeed()
	// At this opacity the normal action blue reads gray on warm surfaces.
	if seed == DefaultAccent(tok.Mode, tok.Preset, tok.HighContrast) {
		seed = s.RGB(0x12, 0x58, 0xff)
	}
	wash := seed.Alpha(.036)
	if fill.A != 0 {
		wash = Composite(wash, fill)
	}
	return s.Background(wash)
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
		fill := m.tint
		if fill.A == 0 {
			fill = m.fallback
		}
		if fill.A == 0 {
			fill = p.Theme().Background
		}
		p.FillRadii(box, radii, WithAlpha8(fill, 255))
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
	edge := tok.InsetBorder()
	if tok.appearanceTraits().StrokeElevation {
		if tok.HighContrast {
			edge = tok.Border.Hairline
		} else {
			edge = rgb222222
		}
	}
	return s.Of(
		s.Background(tok.Surface.Inset),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(edge),
		s.Radius(tok.Radius.Control),
	)
}

// ControlStyle returns a style.Attr for an interactive editable input or field
// container whose border serves as its primary visual boundary. It uses
// FieldSurface and Border.Control (WCAG 1.4.11 >= 3.0:1 against Canvas, Base,
// Inset, and FieldSurface across all appearances). ControlStyle does not track
// read-only state; callers styling read-only or non-editable containers should
// use InsetStyle or override the background with Surface.Inset.
func (tok Tokens) ControlStyle() s.Attr {
	return s.Of(
		s.Background(tok.FieldSurface()),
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

// DialogStyle returns the modal dialog surface style bundle (overlay fill,
// panel corners, appearance-aware border, modal shadow, and dark top rim).
// It reuses precompiled Recipes.Dialog when ValidFor(tok) holds and falls back
// to live token fields when callers mutate a cloned Tokens copy.
func (tok *Tokens) DialogStyle() s.Attr {
	if tok == nil {
		tok = fallbackTokensPtr
	}
	if tok.Recipes.ValidFor(tok) {
		return tok.Recipes.Dialog
	}
	return buildDialogRecipe(tok)
}

// FloatingCardStyle uses the compact card corners for a floating menu.
func (tok Tokens) FloatingCardStyle() s.Attr {
	return tok.floatingStyle(tok.Radius.Card)
}

func (tok *Tokens) oledFloatingFrameState() OLEDFrameState {
	if tok.HighContrast {
		return OLEDFrameHover
	}
	return OLEDFrameFocus
}

func (tok *Tokens) floatingStyle(radius float32) s.Attr {
	if tok.appearanceTraits().StrokeElevation {
		return tok.OLEDFrameStyle(radius, tok.oledFloatingFrameState())
	}
	return s.Of(
		s.Background(tok.FloatingFillFor(tok.Surface.Overlay)),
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
	return tok.opaqueFloating()
}

func (tok *Tokens) opaqueFloating() bool {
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
	if tok.opaqueFloating() || bg.A >= 255 {
		return nil
	}
	m := floatingBlurMaterial{radius: 12, tint: bg}
	if bg.A == 0 {
		m.fallback = tok.Surface.OverlayOpaque
		if m.fallback.A == 0 {
			m.fallback = tok.Surface.Overlay
		}
	}
	return m
}

// FloatingFillFor returns the effective floating background color for bg under
// the active appearance's material policy. Under OLED Pure Black it returns
// Surface.Overlay (#000000); under PanelSolid or ReduceTransparency it makes
// translucent bg opaque (or falls back to opaque Surface.Overlay when bg is
// empty/transparent); under PanelTranslucent with transparency allowed it
// returns bg unchanged.
func (tok Tokens) FloatingFillFor(bg s.Color) s.Color {
	if tok.appearanceTraits().OpaqueFloating {
		return WithAlpha8(tok.Surface.Overlay, 255)
	}
	if tok.opaqueFloating() {
		if bg.A == 0 {
			bg = tok.Surface.OverlayOpaque
			if bg.A == 0 {
				bg = tok.Surface.Overlay
			}
		}
		return WithAlpha8(bg, 255)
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

func (tok *Tokens) iconWellSurface(tint s.Color) (bg, border, opaque s.Color) {
	if tint.A == 0 {
		tint = tok.Text.Secondary
	}
	opaque = s.RGB(tint.R, tint.G, tint.B)
	black := rgb000000
	switch {
	case tok.appearanceTraits().FlatRestingSurfaces:
		fillMix, edgeMix := float32(.16), float32(.34)
		if tok.HighContrast {
			fillMix, edgeMix = .12, .55
		}
		bg = black.Mix(opaque, fillMix)
		border = black.Mix(opaque, edgeMix)
	case tok.Mode == AppearanceDark:
		fillAlpha, edgeAlpha := float32(.16), float32(.22)
		if tok.HighContrast {
			fillAlpha, edgeAlpha = .12, .48
		}
		bg = opaque.Alpha(fillAlpha)
		border = opaque.Alpha(edgeAlpha)
	default:
		fillAlpha, edgeAlpha := float32(.10), float32(.14)
		if tok.HighContrast {
			fillAlpha, edgeAlpha = .08, .38
		}
		bg = opaque.Alpha(fillAlpha)
		border = opaque.Alpha(edgeAlpha)
	}
	return bg, border, opaque
}

// IconWellStyle returns a style.Attr for a soft tinted icon plinth for a
// leading glyph of tint color. Pair it with IconWellGlyph(tint) so the glyph
// and plinth resolve from the same opaque hue and preserve WCAG icon contrast
// (>= 3:1 normal, >= 4.5:1 HighContrast) across Light, Dark, and OLED Pure Black.
func (tok Tokens) IconWellStyle(tint s.Color) s.Attr {
	bg, border, _ := tok.iconWellSurface(tint)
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
	target := ContrastNonText
	if tok.HighContrast {
		target = ContrastNormalText
	}
	return tok.iconWellInk(tint, target)
}

// IconWellText pairs a short text mark with IconWellStyle at normal text contrast.
func (tok Tokens) IconWellText(tint s.Color) s.Color {
	return tok.iconWellInk(tint, ContrastNormalText)
}

func (tok *Tokens) iconWellInk(tint s.Color, target float64) s.Color {
	bg, _, opaque := tok.iconWellSurface(tint)
	if bg.A == 255 {
		return adjustContrast(opaque, bg, target, true)
	}
	lightInk := tok.Mode == AppearanceDark
	ref := tok.Surface.inkContrastReference(lightInk)
	return adjustContrast(opaque, Composite(bg, ref), target, lightInk)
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
// unfocused. It applies a snapshot. Call it again whenever the theme or
// invalid state changes.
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
	ring, halo := tok.paintedFocusColors(invalid)
	paintFocusRing(p, r, radius, tok.Focus.Width, tok.Focus.Offset, ring, halo)
}

// PaintedFocusColors returns the ring and outer halo colors used when painting
// a focus or invalid indicator. Appearances with StrokeElevation omit the halo.
func (tok Tokens) PaintedFocusColors(invalid bool) (ring, halo s.Color) {
	return tok.paintedFocusColors(invalid)
}

func (tok *Tokens) paintedFocusColors(invalid bool) (ring, halo s.Color) {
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
	if r.W <= 0 || r.H <= 0 {
		return
	}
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
	if outer.W <= 0 || outer.H <= 0 {
		return
	}
	var ringRadius float32
	if radius > 0 {
		ringRadius = max(0, radius+expand)
	}
	if halo.A > 0 {
		const haloWidth = float32(2)
		haloRect := ui.Rect{
			X: outer.X - haloWidth,
			Y: outer.Y - haloWidth,
			W: outer.W + 2*haloWidth,
			H: outer.H + 2*haloWidth,
		}
		p.Border(haloRect, halo, haloWidth, OuterRadius(ringRadius, haloWidth))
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
		return tok.restingSurface(s.Transparent)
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
	width := min(float32(3), r.W)
	inset := min(float32(3), r.W-width)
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
// Non-positive or non-finite widths and zero-alpha colors return an empty attribute.
func InsideStrokeStyle(width float32, color s.Color) s.Attr {
	if !uimath.FinitePositive(width) || color.A == 0 {
		return s.Attr{}
	}
	return s.Shadow(s.BoxShadow{Spread: width, Color: color, Inset: true})
}

// MutedDiffColor dims both the ink and backing of an inactive change
// while retaining the source color's relative opacity.
func MutedDiffColor(color s.Color) s.Color {
	return color.Alpha(.55)
}

// InlineWash returns a readable inline span or word-highlight wash color for
// tone. In Light and Dark appearances it returns tone.Surface; in OLED Pure
// Black (where resting surfaces stay #000000) it returns an opaque elevated
// tint mixed from Surface.Canvas toward tone.Mark so borderless inline
// highlights remain visible while preserving WCAG AA text contrast.
func (tok *Tokens) InlineWash(tone Tone) s.Color {
	if tok == nil {
		tok = fallbackTokensPtr
	}
	if !tok.appearanceTraits().FlatRestingSurfaces {
		return tone.Surface
	}
	seed := tone.Mark
	if seed.A == 0 {
		seed = tone.Border
	}
	if seed.A == 0 {
		seed = tone.Fill
	}
	if seed.A == 0 {
		seed = tone.Text
	}
	if seed.A == 0 {
		return tok.Surface.Well
	}
	base := tok.Surface.Canvas
	rgb := s.RGB(seed.R, seed.G, seed.B)
	const maxWeight float32 = .28
	wash := base.Mix(rgb, maxWeight)
	if inlineWashContrastOK(wash, tok.Text.Primary, tone.Text) {
		return wash
	}
	if !inlineWashContrastOK(base, tok.Text.Primary, tone.Text) {
		return base
	}
	lo, hi := float32(0), maxWeight
	best := base
	for range 12 {
		mid := (lo + hi) * .5
		cand := base.Mix(rgb, mid)
		if inlineWashContrastOK(cand, tok.Text.Primary, tone.Text) {
			best = cand
			lo = mid
		} else {
			hi = mid
		}
	}
	return best
}

func inlineWashContrastOK(bg, primary, toneText s.Color) bool {
	if ContrastRatio(primary, bg) < ContrastNormalText {
		return false
	}
	if toneText.A != 0 && ContrastRatio(toneText, bg) < ContrastNormalText {
		return false
	}
	return true
}
