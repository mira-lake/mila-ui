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
		return Palette{ui.Hex("#d97757"), ui.Hex("#c2bfb6"), ui.Hex("#a19e95"), ui.Hex("#77756e"), ui.Hex("#191918"), ui.Hex("#9c4149"), ui.Hex("#ffffff")}
	}
	return Palette{ui.Hex("#a64e35"), ui.Hex("#58564f"), ui.Hex("#706d65"), ui.Hex("#969188"), ui.Hex("#eeece6"), ui.Hex("#9c4149"), ui.Hex("#ffffff")}
}

// PaletteFor returns the supplemental roles for the adopted window theme.
func PaletteFor(t *ui.Theme) Palette {
	p := Colors(t.Dark)
	if ModeOf(t) == AppearanceBlack {
		p.Secondary = ui.Hex("#c6c6c6")
		p.Tertiary = ui.Hex("#a8a8a8")
		p.Muted = ui.Hex("#808080")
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
		t.Background = ui.Hex("#1e1e1c")
		t.Surface = ui.Hex("#272725")
		t.SurfaceHover = ui.Hex("#32322f")
		t.SurfacePressed = ui.Hex("#3b3b37")
		t.Border = ui.Hex("#41413b")
		t.Text = ui.Hex("#e8e6e0")
		t.Accent = ui.Hex("#3875b8")
		t.AccentHover = ui.Hex("#326caa")
		t.AccentPressed = ui.Hex("#2c639d")
		t.Focus = ui.Hex("#88b9f0")
		t.Danger = ui.Hex("#ee9da2")
		t.Success = ui.Hex("#86b99c")
		t.Warning = ui.Hex("#e0b773")
	} else {
		t.Background = ui.Hex("#f7f6f2")
		t.Surface = ui.Hex("#eeede8")
		t.SurfaceHover = ui.Hex("#e5e3dc")
		t.SurfacePressed = ui.Hex("#dad7ce")
		t.Border = ui.Hex("#d2cec3")
		t.Text = ui.Hex("#292822")
		t.Accent = ui.Hex("#2867a8")
		t.AccentHover = ui.Hex("#20598f")
		t.AccentPressed = ui.Hex("#194b7b")
		t.Focus = ui.Hex("#2867a8")
		t.Danger = ui.Hex("#a6303c")
		t.Success = ui.Hex("#367653")
		t.Warning = ui.Hex("#946000")
	}
	t.TextMuted = p.Tertiary
	t.AccentText = ui.Hex("#ffffff")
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
	if !t.Dark {
		return AppearanceLight
	}
	if t.Background == ui.Hex("#000000") {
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
		t.Background = ui.Hex("#000000")
		t.Surface = t.Background
		t.SurfaceHover = ui.Hex("#232323")
		t.SurfacePressed = ui.Hex("#303030")
		t.Border = ui.Hex("#6b6b6b")
		t.Text = ui.Hex("#ededed")
		t.TextMuted = PaletteFor(t).Tertiary
		t.Focus = ui.Hex("#dedede")
		t.Selection = t.Focus.Alpha(.32)
		t.Scrollbar = t.Text.Alpha(.16)
	}
	if o.HighContrast {
		if t.Dark {
			t.Text = ui.Hex("#ffffff")
			t.TextMuted = ui.Hex("#cacaca")
			t.Border = ui.Hex("#888888")
		} else {
			t.Text = ui.Hex("#000000")
			t.TextMuted = ui.Hex("#444444")
			t.Border = ui.Hex("#666666")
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
			ed.Added = ui.Hex("#8ee6a1")
			ed.Deleted = ui.Hex("#ffaaaa")
			ed.Modified = ui.Hex("#a5cfff")
		} else {
			ed.Added = ui.Hex("#125a2b")
			ed.Deleted = ui.Hex("#92232f")
			ed.Modified = ui.Hex("#064c8e")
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
		return ui.Hex("#2a2a27")
	default:
		return ui.Hex("#ffffff")
	}
}

// FloatingBorderColor returns the legacy theme-only perimeter color for
// floating panels (full Border in OLED Black, 65% alpha otherwise). Prefer
// Tokens.Border.Floating for V3 floating surfaces, which calibrates Light (.82
// alpha), Dark (white-mixed rim), and HighContrast borders.
func FloatingBorderColor(t *ui.Theme) ui.Color {
	if ModeOf(t) == AppearanceBlack {
		return t.Border
	}
	return t.Border.Alpha(.65)
}

// PopupHighlightColor returns a contrasting fill for callers that request a
// filled highlight. Standard black menus mark the active item with a line.
func PopupHighlightColor(t *ui.Theme) ui.Color {
	if ModeOf(t) == AppearanceBlack {
		return ui.Hex("#5c5c5c")
	}
	return t.SurfaceHover
}
