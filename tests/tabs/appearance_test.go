package tabs_test

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsSemanticSurfacesAndFocus(t *testing.T) {
	variants := []struct {
		name string
		kind tabs.Variant
	}{
		{"line", tabs.TabsLine}, {"card", tabs.TabsCard}, {"deck", tabs.TabsDeck},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			for _, variant := range variants {
				t.Run(fmt.Sprintf("%v/highContrast=%t/%s", mode, highContrast, variant.name), func(t *testing.T) {
					appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
					tok := appearance.Tokens()
					host := tok.Surface.Canvas
					if mode == theme.AppearanceBlack {
						host = theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens().Surface.Base
					}
					selected := "first"
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(appearance.Theme)
						ui.Column(c).Fill().Background(host).Padding(16).Children(func() {
							tabs.Tabs(c, &selected, []tabs.TabItem{
								{ID: "first", Label: "Overview"}, {ID: "second", Label: "History"},
								{ID: "third", Label: "Archived", Disabled: true},
							}, tabs.Options{Variant: variant.kind})
						})
					}, 320, 150)
					tab := func(label string) ui.AccessInfo {
						t.Helper()
						entry, ok := tt.AccessByRole(ui.RoleTab, label)
						if !ok {
							t.Fatalf("missing tab %q", label)
						}
						return entry
					}
					first, second := tab("Overview"), tab("History")
					b := first.Bounds
					if !first.Selected || second.Selected || !tab("Archived").Disabled {
						t.Fatal("initial tab semantics lost")
					}
					x, y := int(b.X+b.W/2), int(b.Y)
					assertPixel := func(part string, x, y int, want color.RGBA) {
						t.Helper()
						if got := tt.Image().RGBAAt(x, y); got != want {
							t.Errorf("%s pixel at (%d,%d) = %v, want %v", part, x, y, got, want)
						}
					}
					if variant.kind != tabs.TabsDeck {
						assertPixel("selection mark", x, int(b.Y+b.H)-1, tabPixel(tok.Selection.Mark))
					} else {
						// The inset rail extends beyond the tabs.
						assertPixel("deck rail", 295, y+8, tabPixel(tok.Surface.Inset))
					}
					if variant.kind == tabs.TabsCard {
						s := second.Bounds
						assertPixel("inactive control border", int(s.X+s.W/2), int(s.Y), tabPixel(tok.Border.Control))
					}
					if variant.kind != tabs.TabsLine {
						if mode == theme.AppearanceBlack {
							assertPixel("OLED selection boundary", x, y, tabPixel(tok.Selection.Border))
						} else {
							assertPixel("raised selection face", x, y+7, tabPixel(tok.Surface.Raised))
						}
					}
					if mode == theme.AppearanceBlack {
						if variant.kind == tabs.TabsLine {
							assertPixel("OLED line selection face", x, y+7, tabPixel(host))
						} else {
							assertPixel("OLED selection face", x, y+7, tabPixel(tok.Selection.Surface))
						}
						assertPixel("outside OLED strip", x, int(b.Y+b.H)+6, tabPixel(host))
					}
					tt.Key(0, ui.KeyTab)
					if !tt.Focused("Overview") {
						t.Fatal("native Tab did not focus the selected page")
					}
					img := tt.Image()
					var focusedPixels int
					for py := y + 1; py < y+7; py++ {
						if img.RGBAAt(x, py) == tabPixel(tok.Focus.Ring) {
							focusedPixels++
						}
					}
					if focusedPixels != int(tok.Focus.Width) {
						t.Errorf("native focus ring painted %d pixels, want %v", focusedPixels, tok.Focus.Width)
					}
					if variant.kind != tabs.TabsDeck {
						assertPixel("selection mark with keyboard focus", x, int(b.Y+b.H)-1, tabPixel(tok.Selection.Mark))
					}
					tt.Key(0, ui.KeyRight)
					if selected != "second" || !tt.Focused("History") || !tab("History").Selected {
						t.Fatal("arrow navigation lost selection or keyboard focus")
					}
					s := first.Bounds
					tt.Move(s.X+s.W/2, s.Y+s.H/2)
					assertPixel("unselected hover face", int(s.X+s.W/2), int(s.Y)+7, tabPixel(tok.Surface.Hover))
					tt.Press(s.X+s.W/2, s.Y+s.H/2)
					assertPixel("unselected pressed face", int(s.X+s.W/2), int(s.Y)+7, tabPixel(tok.Surface.Pressed))
					tt.Release(s.X+s.W/2, s.Y+s.H/2)
					if selected != "first" {
						t.Fatal("pointer activation did not select the tab")
					}
				})
			}
		}
	}
}

func tabPixel(c ui.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }
