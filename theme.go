// Package mila provides a small shared visual layer for MyGo interfaces.
// Controls retain MyGo's input, focus and accessibility behavior.
package mila

import "github.com/egoist/mygo/ui"

// Palette adds roles not represented separately by ui.Theme.
type Palette struct {
	Brand, Secondary, Tertiary, Muted, Inset ui.Color
}

// Colors returns the warm neutral and clay roles for an appearance.
func Colors(dark bool) Palette {
	if dark {
		return Palette{ui.Hex("#d97757"), ui.Hex("#c2bfb6"), ui.Hex("#a19e95"), ui.Hex("#77756e"), ui.Hex("#191918")}
	}
	return Palette{ui.Hex("#a64e35"), ui.Hex("#58564f"), ui.Hex("#706d65"), ui.Hex("#969188"), ui.Hex("#eeece6")}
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
		t.AccentHover = ui.Hex("#4384ca")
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
	t.Radius = 6
	t.FontSize = 14
	t.Scrollbar = t.Text.Alpha(.25)
	t.ScrollbarWidth = 5
	return t
}

// Shared sizes are in MyGo device independent pixels.
const (
	SpaceMicro   float32 = 4
	SpaceInline  float32 = 6
	SpaceControl float32 = 12
	SpaceSection float32 = 24
	SpacePage    float32 = 32
	RadiusPanel  float32 = 12
	FontCaption  float32 = 12
	FontBody     float32 = 14
	FontSection  float32 = 18
	FontTitle    float32 = 28
	IconSmall    float32 = 14
	IconDefault  float32 = 16
	IconLarge    float32 = 20
)
