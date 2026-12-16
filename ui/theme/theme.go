package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// palette adds roles not represented separately by ui.Theme.
type palette struct {
	Brand, Secondary, Tertiary, Muted, Inset s.Color
	DestructiveFill, OnDestructive           s.Color
}

// colors returns the warm neutral and clay roles for an appearance.
func colors(dark bool) palette {
	if dark {
		return palette{rgbD97757, rgbC2BFB6, rgbA19E95, rgb77756E, rgb191918, rgb9C4149, rgbFFFFFF}
	}
	return palette{rgbA64E35, rgb58564F, rgb706D65, rgb969188, rgbEEECE6, rgb9C4149, rgbFFFFFF}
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
	radiusPanel  float32 = 6

	fontBody float32 = 14

	IconMicro   float32 = 12
	IconSmall   float32 = 14
	IconDefault float32 = 16
	IconLarge   float32 = 20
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
	// AppearanceLight selects the light paper appearance mode.
	AppearanceLight AppearanceMode = "light"
	// AppearanceDark selects the dark charcoal appearance mode.
	AppearanceDark AppearanceMode = "dark"
	// AppearanceBlack selects the pure-black OLED appearance mode.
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
	if t.Background.R == 0 && t.Background.G == 0 && t.Background.B == 0 && t.Background.A == 255 {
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
	Accent s.Color
	// Radius selects the control, card and panel corner ladder.
	Radius RadiusStyle
	// Tint sets the default semantic tint. An unset tint uses DefaultTintPercent.
	Tint Tint
	// PanelMaterial selects the overlay finish, subject to window preferences.
	// High-contrast dark translucent panels use a more opaque tint fitted
	// against the brightest backdrop. ReduceTransparency makes the tint opaque.
	PanelMaterial PanelMaterial
	// Typography sets the three font families and their sizing.
	Typography       TypographyOptions
	HighContrast     bool
	HighContrastDiff bool
	// ReduceMotion requests reduced motion for scopes adopting this appearance.
	ReduceMotion bool
}

// Appearance owns one coherent native UI, overlay face and native editor theme.
// Adopt it at the start of a window view via AdoptAppearance. Construct another
// appearance to change Options.
type Appearance struct {
	Options AppearanceOptions
	Theme   *ui.Theme
	Overlay s.Color
	Editor  *editor.Theme
	// ReduceMotion requests reduced motion for scopes adopting this appearance.
	// It is seeded from Options.ReduceMotion by NewAppearance and is authoritative
	// when resolving tokens from this Appearance.
	ReduceMotion bool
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
		t.BorderStrong = spec.roles[1].border.Control
		t.Scrollbar = t.TextMuted
		t.FocusRingWidth = 3
		spec.highContrastAction.apply(t)
	}
	alpha := float32(1)
	if mode != AppearanceBlack && o.PanelMaterial == PanelTranslucent {
		alpha = spec.translucentAlpha
		if mode == AppearanceDark && o.HighContrast {
			// Limit bright backdrop bleed while keeping the panel translucent.
			alpha = .96
		}
	}
	overlay := overlaySurfaceColor(t).Alpha(alpha)
	if o.Accent.A != 0 {
		surface := buildSurfaceTokens(t, spec, spec.palette(t), mode, overlay)
		applyAccent(t, o.Accent, surface, o.HighContrast)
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

	return &Appearance{Options: opts, Theme: t, Overlay: overlay, Editor: ed, ReduceMotion: opts.ReduceMotion}
}

// overlaySurfaceColor returns the adopted theme's opaque floating surface.
// Black panels use the canvas color and a visible perimeter.
func overlaySurfaceColor(t *ui.Theme) s.Color {
	if ModeOf(t) == AppearanceBlack {
		return t.Background
	}
	return specForTheme(t).overlay
}
