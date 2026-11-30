package machineview_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/machineview"
	"github.com/mira-lake/mila-ui/ui/status"
)

func benchmarkCollapsedFleet(machines, services, segments int) []machineview.Machine {
	out := make([]machineview.Machine, machines)
	statuses := [5]status.BarStatusID{
		status.BarOperational,
		status.BarOperational,
		status.BarDegraded,
		status.BarMaintenance,
		status.BarOutage,
	}
	for m := range machines {
		svcs := make([]machineview.Service, services)
		for s := range services {
			segs := make([]status.BarSegment, segments)
			for k := range segments {
				st := statuses[(m+s+k)%len(statuses)]
				desc := ""
				if st != status.BarOperational {
					desc = fmt.Sprintf("Event %d on svc %d", k, s)
				}
				segs[k] = status.BarSegment{
					ID:          fmt.Sprintf("slot-%03d", k),
					Label:       fmt.Sprintf("%02d:%02d", k/6, (k%6)*10),
					Status:      st,
					Description: desc,
				}
			}
			svcs[s] = machineview.Service{
				ID:       fmt.Sprintf("svc-%d", s),
				Name:     fmt.Sprintf("Service %d", s),
				Role:     "Worker",
				Uptime:   "99.5%",
				Segments: segs,
			}
		}
		out[m] = machineview.Machine{
			ID:       fmt.Sprintf("node-%02d", m),
			Name:     fmt.Sprintf("Node %02d", m),
			Role:     "Compute",
			Detail:   "region-a",
			Services: svcs,
		}
	}
	return out
}

func BenchmarkCollapsedFleetFrame(b *testing.B) {
	machines := benchmarkCollapsedFleet(20, 5, 90)
	var state machineview.State
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Children(func() {
			machineview.View(c, &state, machineview.Options{
				Title:            "Fleet",
				Machines:         machines,
				DefaultCollapsed: true,
				HideLegend:       true,
				ReduceMotion:     true,
			})
		})
	}, 960, 1400)
	tt.SetLocale("en")
	tt.Frame()

	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}
