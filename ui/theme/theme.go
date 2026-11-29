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
	p := Colors(t != nil && t.Dark)
	if ModeOf(t) == AppearanceBlack {
		p.Secondary = rgbC6C6C6
		p.Tertiary = rgbA8A8A8
		p.Muted = rgb808080
		p.Inset = t.Background
	}
	return p
}

// Theme returns an independent MyGo theme. Font remains the system family,
// letting MyGo resolve platform and CJK fallback fonts.
func Theme(dark bool) *ui.Theme {
	t := ui.LightTheme()
	if dark {
		t = ui.DarkTheme()
	}
	p := Colors(dark)
	if dark {
		t.Background = rgb1E1E1C
		t.Surface = rgb272725
		t.SurfaceHover = rgb32322F
		t.SurfacePressed = rgb3B3B37
		t.Border = rgb41413B
		t.Text = rgbE8E6E0
		t.Accent = rgb3875B8
		t.AccentHover = rgb326CAA
		t.AccentPressed = rgb2C639D
		t.Focus = rgb88B9F0
		t.Danger = rgbEE9DA2
		t.Success = rgb86B99C
		t.Warning = rgbE0B773
	} else {
		t.Background = rgbF7F6F2
		t.Surface = rgbEEEDE8
		t.SurfaceHover = rgbE5E3DC
		t.SurfacePressed = rgbDAD7CE
		t.Border = rgbD2CEC3
		t.Text = rgb292822
		t.Accent = rgb2867A8
		t.AccentHover = rgb20598F
		t.AccentPressed = rgb194B7B
		t.Focus = rgb2867A8
		t.Danger = rgbA6303C
		t.Success = rgb367653
		t.Warning = rgb946000
	}
	t.TextMuted = p.Tertiary
	t.AccentText = rgbFFFFFF
	t.InactiveAccent = t.Accent
	t.FocusRingWidth = 2
	t.FocusRingOffset = 2
	t.Selection = t.Focus.Alpha(.25)
	t.Spacing = 4
	t.Radius = RadiusControl
	t.FontSize = 14
	t.Scrollbar = t.Text.Alpha(.16)
	t.ScrollbarWidth = 4
	return t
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
// OverlayOpacity zero selects opaque; explicit values clamp to 0.5–1.
type AppearanceOptions struct {
	Mode             AppearanceMode
	HighContrast     bool
	OverlayOpacity   float32
	HighContrastDiff bool
}

// Appearance owns one coherent native UI, overlay face and native editor theme.
// Keep it per window, rebuild on actual adoption, set Theme on Context and pass
// this same value to overlay/menu/diff consumers. No global registry is used.
type Appearance struct {
	Options AppearanceOptions
	Theme   *ui.Theme
	Overlay ui.Color
	Editor  *editor.Theme
}

// NewAppearance constructs an initialized Appearance, resolving an empty Mode to AppearanceLight.
func NewAppearance(o AppearanceOptions) *Appearance {
	t := Theme(o.Mode == AppearanceDark || o.Mode == AppearanceBlack)
	if o.Mode == AppearanceBlack {
		t.Background = rgb000000
		t.Surface = t.Background
		t.SurfaceHover = rgb232323
		t.SurfacePressed = rgb303030
		t.Border = rgb6B6B6B
		t.Text = rgbEDEDED
		t.TextMuted = PaletteFor(t).Tertiary
		t.Focus = rgbDEDEDE
		t.Selection = t.Focus.Alpha(.32)
		t.Scrollbar = t.Text.Alpha(.16)
	}
	if o.HighContrast {
		if t.Dark {
			t.Text = rgbFFFFFF
			t.TextMuted = rgbCACACA
			t.Border = rgb888888
		} else {
			t.Text = rgb000000
			t.TextMuted = rgb444444
			t.Border = rgb666666
		}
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
	opts.OverlayOpacity = alpha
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
	switch ModeOf(t) {
	case AppearanceBlack:
		return t.Background
	case AppearanceDark:
		return rgb2A2A27
	default:
		return rgbFFFFFF
	}
}

// FloatingBorderColor returns the legacy theme-only perimeter color for
// floating panels (full Border in OLED Black, 65% alpha otherwise). Prefer
// Tokens.Border.Floating for V3 floating surfaces, which calibrates Light (.82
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
