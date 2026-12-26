package machineviewexamples_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	machineviewexamples "github.com/mira-lake/mila-ui/examples/machineview"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/machineview"
)

func sampleSegments(n int, st statusbar.StatusID) []statusbar.Segment {
	segs := make([]statusbar.Segment, n)
	for i := range segs {
		segs[i] = statusbar.Segment{
			ID:     fmt.Sprintf("day-%02d", i),
			Label:  fmt.Sprintf("Day %d", i+1),
			Status: st,
		}
	}
	return segs
}

func TestMachineView01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	var state machineview.State
	machines := []machineview.Machine{
		{
			ID:     "node-alpha",
			Name:   "Node Alpha",
			Role:   "Primary",
			Detail: "99.4%",
			Services: []machineview.Service{
				{ID: "coord", Name: "Coordinator", Role: "Orchestrator", Uptime: "100%", Segments: sampleSegments(30, statusbar.Operational)},
				{ID: "pool", Name: "Terminal Pool", Role: "Container", Uptime: "98.8%", Segments: sampleSegments(30, statusbar.Degraded)},
			},
		},
	}

	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
			machineviewexamples.MachineView01(&state, func() []machineview.Machine { return machines })
		})
	}, 960, 640)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	for _, want := range []string{"Compute Fleet", "Node Alpha", "Coordinator"} {
		if !tt.HasText(want) {
			t.Fatalf("missing expected text %q in %v", want, tt.Texts())
		}
	}
}
