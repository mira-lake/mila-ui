package statusexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	statusexamples "github.com/mira-lake/mila-ui/examples/status"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStatusBar01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	segments := []status.BarSegment{
		{ID: "d1", Label: "09-01", Status: status.BarOperational},
		{ID: "d2", Label: "09-02", Status: status.BarOperational},
		{ID: "d3", Label: "09-03", Status: status.BarDegraded, Description: "Elevated latency"},
		{ID: "d4", Label: "09-04", Status: status.BarOperational},
	}
	var inspection status.BarInspection
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(520), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceInline)).Children(func() {
			statusexamples.StatusBar01(segments, &inspection)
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

func TestStatusIndicator01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Row().Style(style.Wrap(true), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl)).Children(func() {
			statusexamples.StatusIndicator01()
		})
	}, 560, 200)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleStatus, "Update task, Status unknown"); !ok {
		t.Fatalf("missing labeled Update task status indicator; nodes=%+v", tt.AccessAll())
	}
}
