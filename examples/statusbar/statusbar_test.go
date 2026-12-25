package statusbarexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	statusbarexamples "github.com/mira-lake/mila-ui/examples/statusbar"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStatusBar01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	segments := []statusbar.Segment{
		{ID: "d1", Label: "09-01", Status: statusbar.Operational},
		{ID: "d2", Label: "09-02", Status: statusbar.Operational},
		{ID: "d3", Label: "09-03", Status: statusbar.Degraded, Description: "Elevated latency"},
		{ID: "d4", Label: "09-04", Status: statusbar.Operational},
	}
	var inspection statusbar.Inspection
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(520), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceInline)).Children(func() {
			statusbarexamples.StatusBar01(segments, &inspection)
		})
	}, 580, 240)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	if !tt.HasText("75.0% uptime") {
		t.Fatalf("missing uptime text: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "API Gateway"); !ok {
		t.Fatal("missing API Gateway status bar group")
	}
}
