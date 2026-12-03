package toggle_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchColoredTracksPreferWhiteThumbAndOLEDDefaultIsPureWhite(t *testing.T) {
	coloredTracks := []ui.Color{
		ui.RGB(0x39, 0x87, 0xbe),
		ui.RGB(0x95, 0x62, 0xb9),
		ui.RGB(0x3e, 0x92, 0x66),
		ui.RGB(0xc5, 0x80, 0x21),
		ui.RGB(0xbe, 0x47, 0x74),
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			white := color.RGBA{R: tok.Status.Neutral.OnFill.R, G: tok.Status.Neutral.OnFill.G, B: tok.Status.Neutral.OnFill.B, A: 255}

			for _, trackColor := range coloredTracks {
				on := true
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Column(c).Fill().Padding(16).Children(func() {
						toggle.Switch(c, &on, toggle.SwitchOptions{
							Label:        "Accent",
							OnColor:      trackColor,
							ReduceMotion: true,
						})
					})
				}, 220, 80)
				tt.Frame()
				sw, ok := tt.AccessByRole(ui.RoleSwitch, "Accent")
				if !ok {
					t.Fatal("missing switch")
				}
				img := tt.Image()
				// Sample thumb center on the right half of the 44x24 track.
				px := img.RGBAAt(int(sw.Bounds.X+32), int(sw.Bounds.Y+sw.Bounds.H/2))
				if px != white {
					t.Fatalf("colored switch track=%v rendered thumb=%v, want white %v", trackColor, px, white)
				}
			}

			// Very bright track must still invert thumb to dark ink for visibility.
			brightOn := true
			ttBright := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(16).Children(func() {
					toggle.Switch(c, &brightOn, toggle.SwitchOptions{
						Label:        "Bright",
						OnColor:      ui.RGB(0xf2, 0xf2, 0xf2),
						ReduceMotion: true,
					})
				})
			}, 220, 80)
			ttBright.Frame()
			swBright, _ := ttBright.AccessByRole(ui.RoleSwitch, "Bright")
			pxBright := ttBright.Image().RGBAAt(int(swBright.Bounds.X+32), int(swBright.Bounds.Y+swBright.Bounds.H/2))
			if pxBright == white {
				t.Fatalf("bright track kept white thumb %v", pxBright)
			}
		})
	}

	// Default OLED switch without OnColor uses pure-white ON track + pure-black thumb, and #000000 OFF track + muted thumb.
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	on, off := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			toggle.Switch(c, &on, toggle.SwitchOptions{Label: "Enabled", ReduceMotion: true})
			toggle.Switch(c, &off, toggle.SwitchOptions{Label: "Disabled", ReduceMotion: true})
		})
	}, 240, 140)
	tt.Frame()
	img := tt.Image()

	swOn, _ := tt.AccessByRole(ui.RoleSwitch, "Enabled")
	swOff, _ := tt.AccessByRole(ui.RoleSwitch, "Disabled")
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
