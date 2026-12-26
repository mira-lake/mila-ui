package machineview_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/x/machineview"
)

func benchmarkCollapsedFleet(machines, services, segments int) []machineview.Machine {
	out := make([]machineview.Machine, machines)
	statuses := [5]statusbar.StatusID{
		statusbar.Operational,
		statusbar.Operational,
		statusbar.Degraded,
		statusbar.Maintenance,
		statusbar.Outage,
	}
	for m := range machines {
		svcs := make([]machineview.Service, services)
		for idx := range services {
			segs := make([]statusbar.Segment, segments)
			for k := range segments {
				st := statuses[(m+idx+k)%len(statuses)]
				desc := ""
				if st != statusbar.Operational {
					desc = fmt.Sprintf("Event %d on svc %d", k, idx)
				}
				segs[k] = statusbar.Segment{
					ID:          fmt.Sprintf("slot-%03d", k),
					Label:       fmt.Sprintf("%02d:%02d", k/6, (k%6)*10),
					Status:      st,
					Description: desc,
				}
			}
			svcs[idx] = machineview.Service{
				ID:       fmt.Sprintf("svc-%d", idx),
				Name:     fmt.Sprintf("Service %d", idx),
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
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			machineview.View(&state, machines, machineview.Options{
				Title:            prop.Str("Fleet"),
				DefaultCollapsed: true,
				HideLegend:       true,
			})
		})
	}, testkit.WithSize(960, 1400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	b.ReportAllocs()
	for b.Loop() {
		h.Frame()
	}
}

func BenchmarkCollapsedFleetRefresh(b *testing.B) {
	for _, kind := range []string{"Equal", "Uptime", "Statuses"} {
		b.Run(kind, func(b *testing.B) {
			fleet := benchmarkCollapsedFleet(20, 5, 90)
			machines := ui.NewSignalFunc(fleet, nil)
			revision := ui.NewSignal(0)
			h := testkit.New(b, func() {
				machineview.View(nil, machines, machineview.Options{DefaultCollapsed: true, HideLegend: true, Statuses: func() []statusbar.Status { revision.Get(); return nil }})
			}, testkit.WithSize(960, 1400), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			for range 3 {
				h.Frame()
			}
			b.ReportAllocs()
			for b.Loop() {
				switch kind {
				case "Uptime":
					svc := &fleet[0].Services[0]
					if svc.Uptime == "99.5%" {
						svc.Uptime = "99.6%"
					} else {
						svc.Uptime = "99.5%"
					}
					machines.Notify()
				case "Equal":
					machines.Notify()
				case "Statuses":
					revision.Set(revision.Peek() + 1)
				}
				h.Frame()
			}
		})
	}
}
