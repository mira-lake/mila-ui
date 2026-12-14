package tabs_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsLineOLEDSelectedUsesCanvasWithoutGrayFill(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	selected := ui.NewSignal("overview")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "overview", Label: "Overview"},
				{ID: "metrics", Label: "Metrics"},
				{ID: "logs", Label: "Logs"},
			}, tabs.Options{
				Label:   prop.Str("Workspace"),
				Variant: tabs.Line,
			})
		})
	}, testkit.WithSize(420, 140), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	h.Frame()
	img := h.Image()

	tab, ok := h.AccessByRole(ui.RoleTab, "Overview")
	if !ok {
		t.Fatal("missing Overview tab")
	}
	wantCanvas := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
	// Sample inside the selected tab's upper-left padding away from the label text and bottom indicator bar.
	if got := img.RGBAAt(int(tab.Bounds.X+4), int(tab.Bounds.Y+4)); got != wantCanvas {
		t.Fatalf("OLED TabsLine selected tab painted gray fill %v instead of pure canvas %v", got, wantCanvas)
	}
}
