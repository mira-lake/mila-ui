package hovercard_test

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type previewHost struct {
	appearance *theme.Appearance
	window     *ui.Theme
	scoped     bool
}

func (h *previewHost) tester() *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		build := func() {
			ui.Column(c).Fill().Padding(20).Background(ui.RGB(90, 116, 142)).Children(func() {
				trigger := ui.Button(c.Key("reference"), "Reference")
				hovercard.HoverCard(c, trigger, hovercard.Options{
					Label: "Preview", Width: 200, OpenDelay: -1,
				}, func() { ui.Text(c, "Preview text") })
			})
		}
		if h.scoped {
			theme.WithAppearance(c, h.appearance, build).Fill()
			return
		}
		theme.Adopt(c, h.appearance)
		c.SetTheme(h.window)
		build()
	}, 360, 200)
}

func previewPixels(t *testing.T, tt *ui.Tester) (face, border color.RGBA) {
	t.Helper()
	panel, ok := tt.AccessByRole(ui.RoleTooltip, "Preview")
	if !ok {
		t.Fatal("preview is closed")
	}
	b := panel.Bounds
	y := int(b.Y + b.H/2)
	img := tt.Image()
	return img.RGBAAt(int(b.X+b.W)-6, y), img.RGBAAt(int(b.X), y)
}

func TestPreviewIgnoresForeignAppearance(t *testing.T) {
	for _, tc := range []struct{ window, foreign theme.AppearanceMode }{
		{theme.AppearanceDark, theme.AppearanceLight},
		{theme.AppearanceLight, theme.AppearanceDark},
		{theme.AppearanceBlack, theme.AppearanceLight},
		{theme.AppearanceDark, theme.AppearanceDark},
	} {
		t.Run(string(tc.window)+"/"+string(tc.foreign), func(t *testing.T) {
			window := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.window}).Theme
			foreign := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.foreign, HighContrast: true})
			if tc.window == tc.foreign {
				// Equal native theme values with distinct pointers still belong to different windows.
				*foreign.Theme = *window
				foreign.Overlay = ui.RGB(138, 77, 102)
			}
			reference := (&previewHost{window: window}).tester()
			actual := (&previewHost{window: window, appearance: foreign}).tester()
			moveToHoverTrigger(t, reference, "Reference")
			moveToHoverTrigger(t, actual, "Reference")
			compareFrames := func(phase string, duration time.Duration) {
				t.Helper()
				const frame = time.Second / 60
				for elapsed := time.Duration(0); elapsed <= duration; elapsed += frame {
					if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
						t.Fatalf("%s at %v: pixels differ from nil appearance", phase, elapsed)
					}
					actual.Advance(frame)
					reference.Advance(frame)
				}
			}
			compareFrames("opening", 300*time.Millisecond)
			face, _ := previewPixels(t, reference)
			want := theme.TokensFor(window).Surface.Overlay
			if face != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
				t.Fatalf("reference face = %v, want opaque %v", face, want)
			}
			reference.Move(350, 190)
			actual.Move(350, 190)
			compareFrames("closing", 350*time.Millisecond)
			if _, open := actual.AccessByRole(ui.RoleTooltip, "Preview"); open {
				t.Fatal("preview stayed open after pointer left")
			}
		})
	}
}

func TestPreviewOverlayTint(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, source := range []string{"adopted", "scoped overlay"} {
			t.Run(string(mode)+"/"+source, func(t *testing.T) {
				window := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelTranslucent, HighContrast: true})
				tint := ui.Color{R: 63, G: 94, B: 128, A: window.Overlay.A}
				// Explicit high contrast remains active with a host-customized focus ring.
				window.Theme.FocusRingWidth = 2
				window.Overlay = tint
				host := previewHost{window: window.Theme, appearance: window, scoped: source == "scoped overlay"}
				tt := host.tester()
				moveToHoverTrigger(t, tt, "Reference")
				tt.Advance(time.Second)
				want := color.RGBA{R: tint.R, G: tint.G, B: tint.B, A: 255}
				if mode == theme.AppearanceBlack {
					want = color.RGBA{A: 255}
				}
				face, border := previewPixels(t, tt)
				if face != want {
					t.Errorf("face = %v, want %v", face, want)
				}
				edge := window.Tokens().Border.Floating
				if mode == theme.AppearanceBlack {
					edge = window.Tokens().OLEDCornerSpec(true, theme.CornerBracketRest).MidBorder
				}
				if border != (color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: 255}) {
					t.Errorf("scoped border = %v, want %v", border, edge)
				}
			})
		}
	}
}

func TestOpenPreviewFollowsWindowTheme(t *testing.T) {
	old := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true})
	host := previewHost{window: old.Theme, appearance: old}
	control := previewHost{window: old.Theme}
	actual, reference := host.tester(), control.tester()
	for _, tt := range []*ui.Tester{actual, reference} {
		moveToHoverTrigger(t, tt, "Reference")
		tt.Advance(time.Second)
		previewPixels(t, tt)
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack} {
		host.window = theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Theme
		control.window = host.window
		actual.Frame()
		reference.Frame()
		face, _ := previewPixels(t, actual)
		want := theme.TokensFor(host.window).Surface.Overlay
		if face != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
			t.Fatalf("first %s frame: face = %v, want %v", mode, face, want)
		}
		if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
			t.Fatalf("first %s frame differs from the new window theme alone", mode)
		}
	}
}
