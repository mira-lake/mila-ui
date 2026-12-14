package toggle_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchColoredTracksPreferWhiteThumbAndOLEDDefaultIsPureWhite(t *testing.T) {
	coloredTracks := []s.Color{
		s.RGB(0x39, 0x87, 0xbe),
		s.RGB(0x95, 0x62, 0xb9),
		s.RGB(0x3e, 0x92, 0x66),
		s.RGB(0xc5, 0x80, 0x21),
		s.RGB(0xbe, 0x47, 0x74),
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			white := color.RGBA{R: tok.Status.Neutral.OnFill.R, G: tok.Status.Neutral.OnFill.G, B: tok.Status.Neutral.OnFill.B, A: 255}

			for _, trackColor := range coloredTracks {
				on := ui.NewSignal(true)
				col := trackColor
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
						toggle.Switch(on, toggle.SwitchOptions{
							Label:   prop.Str("Accent"),
							OnColor: func() s.Color { return col },
						})
					})
				}, testkit.WithSize(220, 80), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				sw := h.MustAccessByRole(ui.RoleSwitch, "Accent")
				img := h.Image()
				// Sample thumb center on the right half of the 44x24 track.
				px := img.RGBAAt(int(sw.Bounds.X+32), int(sw.Bounds.Y+sw.Bounds.H/2))
				if px != white {
					t.Fatalf("colored switch track=%v rendered thumb=%v, want white %v", trackColor, px, white)
				}
			}

			// Very bright track must still invert thumb to dark ink for visibility.
			brightOn := ui.NewSignal(true)
			hBright := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					toggle.Switch(brightOn, toggle.SwitchOptions{
						Label:   prop.Str("Bright"),
						OnColor: func() s.Color { return s.RGB(0xf2, 0xf2, 0xf2) },
					})
				})
			}, testkit.WithSize(220, 80), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			swBright := hBright.MustAccessByRole(ui.RoleSwitch, "Bright")
			pxBright := hBright.Image().RGBAAt(int(swBright.Bounds.X+32), int(swBright.Bounds.Y+swBright.Bounds.H/2))
			if pxBright == white {
				t.Fatalf("bright track kept white thumb %v", pxBright)
			}
		})
	}

	// Default OLED switch without OnColor uses pure-white ON track + pure-black thumb, and #000000 OFF track + muted thumb.
	on := ui.NewSignal(true)
	off := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Enabled")})
			toggle.Switch(off, toggle.SwitchOptions{Label: prop.Str("Disabled")})
		})
	}, testkit.WithSize(240, 140), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	tok := h.Tokens().Peek()
	img := h.Image()

	swOn := h.MustAccessByRole(ui.RoleSwitch, "Enabled")
	swOff := h.MustAccessByRole(ui.RoleSwitch, "Disabled")
	wantOnTrack := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
	wantOnThumb := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
	wantOffThumb := color.RGBA{R: tok.Text.Muted.R, G: tok.Text.Muted.G, B: tok.Text.Muted.B, A: 255}

	if got := img.RGBAAt(int(swOn.Bounds.X+10), int(swOn.Bounds.Y+swOn.Bounds.H/2)); got != wantOnTrack {
		t.Fatalf("OLED default ON track = %v, want %v", got, wantOnTrack)
	}
	if got := img.RGBAAt(int(swOn.Bounds.X+32), int(swOn.Bounds.Y+swOn.Bounds.H/2)); got != wantOnThumb {
		t.Fatalf("OLED default ON thumb = %v, want %v", got, wantOnThumb)
	}
	if got := img.RGBAAt(int(swOff.Bounds.X+12), int(swOff.Bounds.Y+swOff.Bounds.H/2)); got != wantOffThumb {
		t.Fatalf("OLED default OFF thumb = %v, want %v", got, wantOffThumb)
	}
}
