package theme

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Palette adds roles not represented separately by ui.Theme.
type Palette struct {
	Brand, Secondary, Tertiary, Muted, Inset ui.Color
	DestructiveFill, OnDestructive           ui.Color
}

// Colors returns the warm neutral and clay roles for an appearance.
func Colors(dark bool) Palette {
	if dark {
		return Palette{rgbD97757, rgbC2BFB6, rgbA19E95, rgb77756E, rgb191918, rgb9C4149, rgbFFFFFF}
	}
	return Palette{rgbA64E35, rgb58564F, rgb706D65, rgb969188, rgbEEECE6, rgb9C4149, rgbFFFFFF}
}

// PaletteFor returns the supplemental roles for the adopted window theme.
func PaletteFor(t *ui.Theme) Palette {
	return specForTheme(t).palette(t)
}

// Theme returns an independent MyGo theme. Font remains the system family,
// letting MyGo resolve platform and CJK fallback fonts.
func Theme(dark bool) *ui.Theme {
	mode := AppearanceLight
	if dark {
		mode = AppearanceDark
	}
	t := resolveSpec(mode, PresetMoon).native
	return &t
}

// Shared sizes are in MyGo device independent pixels.
const (
	SpaceMicro   float32 = 4
	SpaceInline  float32 = 6
	SpaceControl float32 = 12
	SpaceSection float32 = 24
	SpacePage    float32 = 32
	RadiusPanel  float32 = 6
	FontCaption  float32 = 12
	FontBody     float32 = 14
	FontSection  float32 = 18
	FontTitle    float32 = 28
	IconSmall    float32 = 14
	IconDefault  float32 = 16
	IconLarge    float32 = 20
)

const (
	// CapacityTrackHeight is the regular capacity rail height in DIPs.
	CapacityTrackHeight float32 = 16
	// CapacityTrackCompactHeight is the compact capacity rail height in DIPs.
	CapacityTrackCompactHeight float32 = 6
	// CapacityTrackRadius is the maximum outer radius of capacity rails and fills.
	// Thin rails clamp it to half their height; category seams remain square.
	CapacityTrackRadius float32 = 4
)

// AppearanceMode is a resolved window appearance. The host resolves system
// preference from actual system observations before constructing an appearance.
type AppearanceMode string

const (
	AppearanceLight AppearanceMode = "light"
	AppearanceDark  AppearanceMode = "dark"
	AppearanceBlack AppearanceMode = "black"
)

func (mode AppearanceMode) normalized() AppearanceMode {
	if mode == AppearanceDark || mode == AppearanceBlack {
		return mode
	}
	return AppearanceLight
}

// ModeOf classifies a window's adopted theme. A dark theme with an opaque
// black background uses the black appearance roles.
func ModeOf(t *ui.Theme) AppearanceMode {
	if t == nil || !t.Dark {
		return AppearanceLight
	}
	if t.Background == rgb000000 {
		return AppearanceBlack
	}
	return AppearanceDark
}

// AppearanceOptions are visual roles, separate from saved preference receipts.
// A zero Mode selects AppearanceLight.
type AppearanceOptions struct {
	Mode AppearanceMode
	// LightPreset and DarkPreset select palettes independently by polarity.
	LightPreset, DarkPreset PresetID
	// Accent overrides the primary action using opaque RGB when alpha is nonzero.
	Accent ui.Color
	// Radius selects the control, card and panel corner ladder.
	Radius RadiusStyle
	// Tint sets the default semantic tint. An unset tint uses DefaultTagTintPercent.
	Tint Tint
	// PanelMaterial selects the overlay finish, subject to window preferences.
	PanelMaterial PanelMaterial
	// Typography sets the three font families and their sizing.
	Typography   TypographyOptions
	HighContrast bool
	// OverlayOpacity sets a floating alpha for solid panels in light and dark modes. Zero selects opaque.
	OverlayOpacity   float32
	HighContrastDiff bool
}

// Appearance owns one coherent native UI, overlay face and native editor theme.
// Adopt it at the start of a window build. Construct another appearance to
// change Options. Theme, Overlay and Editor may be updated between passes.
type Appearance struct {
	Options AppearanceOptions
	Theme   *ui.Theme
	Overlay ui.Color
	Editor  *editor.Theme
}

// NewAppearance constructs an initialized Appearance, resolving an empty Mode to AppearanceLight.
func NewAppearance(o AppearanceOptions) *Appearance {
	mode := o.Mode.normalized()
	spec := o.preset(mode)
	native := spec.native
	t := &native
	rad := RadiusTokensFor(o.Radius)
	t.Radius = rad.Control
	o.Radius = rad.Style
	o.Typography = o.Typography.normalized()
	typography := o.Typography.tokens()
	t.Font, t.FontSize = typography.UIFont, typography.Body
	if o.HighContrast {
		t.Text, t.TextMuted, t.Border = spec.hcText, spec.hcMuted, spec.hcBorder
		t.Scrollbar = t.TextMuted
		t.FocusRingWidth = 3
	}
	if o.Mode == AppearanceBlack {
		// Native tooltips and toasts otherwise invert the window text and canvas.
		t.Inverse, t.InverseText = t.Background, t.Text
	}
	alpha := o.OverlayOpacity
	if alpha == 0 || math.IsNaN(float64(alpha)) {
		alpha = 1
	}
	alpha = max(.5, min(1, alpha))
	o.OverlayOpacity = alpha
	switch {
	case o.Mode == AppearanceBlack:
		alpha = 1
	case o.PanelMaterial == PanelTranslucent:
		alpha = spec.translucentAlpha
	}
	if o.Accent.A != 0 {
		applyAccent(t, o.Accent, spec, o.HighContrast)
	}
	ed := editor.DefaultTheme(t)
	if o.HighContrastDiff {
		if t.Dark {
			ed.Added = rgb8EE6A1
			ed.Deleted = rgbFFAAAA
			ed.Modified = rgbA5CFFF
		} else {
			ed.Added = rgb125A2B
			ed.Deleted = rgb92232F
			ed.Modified = rgb064C8E
		}
	}
	opts := o
	opts.Mode = ModeOf(t)

	return &Appearance{Options: opts, Theme: t, Overlay: OverlaySurfaceColor(t).Alpha(alpha), Editor: ed}
}

// OverlayColor returns the first supplied appearance's overlay, or fallback
// when the slice is empty or its first appearance is nil.
func OverlayColor(fallback ui.Color, appearances []*Appearance) ui.Color {
	if len(appearances) > 0 && appearances[0] != nil {
		return appearances[0].Overlay
	}
	return fallback
}

// EmphasisColor preserves an explicit color. A fully transparent color uses
// the theme's focus color in dark mode and accent color in light mode.
func EmphasisColor(c *ui.Context, color ui.Color) ui.Color {
	if color.A != 0 {
		return color
	}
	if c.Theme().Dark {
		return c.Theme().Focus
	}
	return c.Theme().Accent
}

// OverlaySurfaceColor returns the adopted theme's opaque floating surface.
// Black panels use the canvas color and a visible perimeter.
func OverlaySurfaceColor(t *ui.Theme) ui.Color {
	if ModeOf(t) == AppearanceBlack {
		return t.Background
	}
	return specForTheme(t).overlay
}

// FloatingBorderColor returns the legacy theme-only perimeter color for
// floating panels (full Border in OLED Black, 65% alpha otherwise). Prefer
// Tokens.Border.Floating for semantic floating surfaces, which calibrates Light (.82
// alpha), Dark (white-mixed rim), and HighContrast borders.
func FloatingBorderColor(t *ui.Theme) ui.Color {
	if t == nil {
		t = fallbackLightTheme
	}
	if ModeOf(t) == AppearanceBlack {
		return t.Border
	}
	return t.Border.Alpha(.65)
}

// PopupHighlightColor returns a contrasting fill for callers that request a
// filled highlight. Standard black menus mark the active item with a line.
func PopupHighlightColor(t *ui.Theme) ui.Color {
	if t == nil {
		t = fallbackLightTheme
	}
	if ModeOf(t) == AppearanceBlack {
		return rgb5C5C5C
	}
	return t.SurfaceHover
}
