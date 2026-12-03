package tabs_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsLineOLEDSelectedUsesCanvasWithoutGrayFill(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	selected := "overview"
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(20).Children(func() {
			tabs.Tabs(c, &selected, []tabs.TabItem{
				{ID: "overview", Label: "Overview"},
				{ID: "metrics", Label: "Metrics"},
				{ID: "logs", Label: "Logs"},
			}, tabs.Options{
				Label:        "Workspace",
				Variant:      tabs.TabsLine,
				ReduceMotion: true,
			})
		})
	}, 420, 140)
	tt.Frame()
	img := tt.Image()

	tab, ok := tt.AccessByRole(ui.RoleTab, "Overview")
	if !ok {
		t.Fatal("missing Overview tab")
	}
	wantCanvas := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
	// Sample inside the selected tab's upper-left padding away from the label text and bottom indicator bar.
	if got := img.RGBAAt(int(tab.Bounds.X+4), int(tab.Bounds.Y+4)); got != wantCanvas {
		t.Fatalf("OLED TabsLine selected tab painted gray fill %v instead of pure canvas %v", got, wantCanvas)
	}
}
