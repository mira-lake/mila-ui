package checklist_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTodoPopoverSemanticSurface(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/highContrast=%t", mode, highContrast), func(t *testing.T) {
				host := s.RGB(93, 87, 80)
				state := checklist.TodoState{Open: ui.NewSignal(true)}
				h := testkit.New(t, func() {
					ui.Column().Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Background(host),
						s.Padding(16),
						s.Justify(s.End),
					).Children(func() {
						checklist.TodoPopover(&state, []checklist.TodoItem(nil), checklist.TodoOptions{})
					})
				}, testkit.WithSize(440, 440), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast}), testkit.WithHighContrast(highContrast), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				tok := h.Tokens().Peek()
				panel := h.MustAccessByRole(ui.RolePopup, "Todos")
				r := panel.Bounds
				x, y := int(r.X+r.W/2), int(r.Y)
				img := h.Image()
				assertPixel := func(layer string, y int, ink s.Color) {
					t.Helper()
					if got, want := img.RGBAAt(x, y), (color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: ink.A}); got != want {
						t.Errorf("%s = %v, want %v", layer, got, want)
					}
				}
				assertPixel("popover interior", y+6, tok.Surface.Overlay)
				if highContrast {
					edge := tok.Border.Floating
					if mode == theme.AppearanceBlack {
						edge = tok.OLEDFrameBorder(theme.OLEDFrameRest)
					}
					assertPixel("high-contrast popover border", y, edge)
				}
				if mode == theme.AppearanceBlack {
					assertPixel("outside OLED popover", y-2, host)
				}
			})
		}
	}
}
