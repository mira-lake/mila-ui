package tabs_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsSemanticSurfacesAndFocus(t *testing.T) {
	variants := []struct {
		name string
		kind tabs.Variant
	}{
		{"line", tabs.Line}, {"card", tabs.Card}, {"deck", tabs.Deck},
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
					selected := ui.NewSignal("first")
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
							tabs.Tabs(selected, []tabs.Item{
								{ID: "first", Label: "Overview"},
								{ID: "second", Label: "History"},
								{ID: "third", Label: "Archived", Disabled: true},
							}, tabs.Options{Variant: variant.kind})
						})
					}, testkit.WithSize(320, 150), testkit.WithMode(mode), testkit.WithHighContrast(highContrast))

					tab := func(label string) ui.AccessInfo {
						t.Helper()
						entry, ok := h.AccessByRole(ui.RoleTab, label)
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
					assertPixel := func(part string, px, py int, want color.RGBA) {
						t.Helper()
						if got := h.Image().RGBAAt(px, py); got != want {
							t.Errorf("%s pixel at (%d,%d) = %v, want %v", part, px, py, got, want)
						}
					}
					if variant.kind != tabs.Deck {
						assertPixel("selection mark", x, int(b.Y+b.H)-1, tabPixel(tok.Selection.Mark))
					} else {
						// The inset rail extends beyond the tabs.
						assertPixel("deck rail", 295, y+8, tabPixel(tok.Surface.Inset))
					}
					if variant.kind == tabs.Card {
						sb := second.Bounds
						assertPixel("inactive control border", int(sb.X+sb.W/2), int(sb.Y), tabPixel(tok.Border.Control))
					}
					if variant.kind != tabs.Line {
						if mode == theme.AppearanceBlack {
							assertPixel("OLED selection boundary", x, y, tabPixel(tok.Selection.Border))
						} else {
							assertPixel("raised selection face", x, y+7, tabPixel(tok.Surface.Raised))
						}
					}
					if mode == theme.AppearanceBlack {
						if variant.kind == tabs.Line {
							assertPixel("OLED line selection face", x, y+7, tabPixel(host))
						} else {
							assertPixel("OLED selection face", x, y+7, tabPixel(tok.Selection.Surface))
						}
						assertPixel("outside OLED strip", x, int(b.Y+b.H)+6, tabPixel(host))
					}
					h.Key(0, ui.KeyTab)
					if !h.Focused("Overview") {
						t.Fatal("native Tab did not focus the selected page")
					}
					img := h.Image()
					var focusedPixels int
					for py := y + 1; py < y+7; py++ {
						if img.RGBAAt(x, py) == tabPixel(tok.Focus.Ring) {
							focusedPixels++
						}
					}
					if focusedPixels != int(tok.Focus.Width) {
						t.Errorf("native focus ring painted %d pixels, want %v", focusedPixels, tok.Focus.Width)
					}
					if variant.kind != tabs.Deck {
						assertPixel("selection mark with keyboard focus", x, int(b.Y+b.H)-1, tabPixel(tok.Selection.Mark))
					}
					h.Key(0, ui.KeyRight)
					if selected.Peek() != "second" || !h.Focused("History") || !tab("History").Selected {
						t.Fatal("arrow navigation lost selection or keyboard focus")
					}
					sb := first.Bounds
					h.MoveTo(pt(sb.X+sb.W/2, sb.Y+sb.H/2))
					assertPixel("unselected hover face", int(sb.X+sb.W/2), int(sb.Y)+7, tabPixel(tok.Surface.Hover))
					h.Press(pt(sb.X+sb.W/2, sb.Y+sb.H/2), 0)
					assertPixel("unselected pressed face", int(sb.X+sb.W/2), int(sb.Y)+7, tabPixel(tok.Surface.Pressed))
					h.Release(pt(sb.X+sb.W/2, sb.Y+sb.H/2))
					if selected.Peek() != "first" {
						t.Fatal("pointer activation did not select the tab")
					}
				})
			}
		}
	}
}
