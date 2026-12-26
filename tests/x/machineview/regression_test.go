package machineview_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/x/machineview"
)

func TestMachineViewCollapsedUnmountsUnderDisableAnimations(t *testing.T) {
	var st machineview.State
	st.SetExpanded("node-alpha", true)
	ver := ui.NewSignal(0)
	machines := []machineview.Machine{{
		ID:   "node-alpha",
		Name: "Node Alpha",
		Services: []machineview.Service{
			{ID: "s1", Name: "Coord", Uptime: "100%", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Operational}}},
			{ID: "s2", Name: "PTY", Uptime: "100%", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Operational}}},
		},
	}}

	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Column().Style(s.Width(640), s.Padding(8)).Children(func() {
			machineview.View(&st, func() []machineview.Machine {
				_ = ver.Get()
				return machines
			}, machineview.Options{})
		})
	}, testkit.WithSize(720, 480))
	h.Frame()
	h.Frame()

	ctx.DisableAnimations()
	st.SetExpanded("node-alpha", false)
	h.Advance(2 * time.Second)
	h.Frame()
	afterCollapse := h.Stats()

	machines[0].Services = append(machines[0].Services,
		machineview.Service{ID: "s3", Name: "Proxy", Uptime: "100%", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Operational}}},
	)
	ver.Set(1)
	h.Frame()
	afterCollapsedUpdate := h.Stats()

	st.SetExpanded("node-alpha", true)
	h.Frame()
	afterReopen := h.Stats()

	madeCollapsed := afterCollapsedUpdate.Made - afterCollapse.Made
	madeReopen := afterReopen.Made - afterCollapsedUpdate.Made
	if madeCollapsed != 0 {
		t.Fatalf("collapsed machine built %d nodes while collapsed under DisableAnimations (want 0)", madeCollapsed)
	}
	if madeReopen == 0 {
		t.Fatalf("reopening collapsed machine built 0 nodes; service subtree was never unmounted")
	}
}

func TestMachineViewSingleMachineUpdateIsolatesUnchangedMachines(t *testing.T) {
	makeFleet := func(n int) []machineview.Machine {
		out := make([]machineview.Machine, n)
		for i := range n {
			out[i] = machineview.Machine{
				ID:   fmt.Sprintf("node-%d", i),
				Name: fmt.Sprintf("Node %d", i),
				Services: []machineview.Service{
					{
						ID:     "svc-a",
						Name:   "API",
						Uptime: "100%",
						Segments: []statusbar.Segment{
							{ID: "t1", Label: "10:00", Status: statusbar.Operational},
							{ID: "t2", Label: "11:00", Status: statusbar.Operational},
						},
					},
					{
						ID:     "svc-b",
						Name:   "Worker",
						Uptime: "100%",
						Segments: []statusbar.Segment{
							{ID: "t1", Label: "10:00", Status: statusbar.Operational},
							{ID: "t2", Label: "11:00", Status: statusbar.Operational},
						},
					},
				},
			}
		}
		return out
	}

	measure := func(n int, mutate bool) int {
		var st machineview.State
		fleet := makeFleet(n)
		ver := ui.NewSignal(0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(640), s.Padding(8)).Children(func() {
				machineview.View(&st, func() []machineview.Machine {
					_ = ver.Get()
					return fleet
				}, machineview.Options{HideHeader: true, HideLegend: true})
			})
		}, testkit.WithSize(720, 900), testkit.WithReduceMotion(true))
		h.SettleFrames(2)
		before := h.Stats()
		if mutate {
			fleet[0].Services[0].Uptime = "99.9%"
		}
		ver.Set(1)
		h.Frame()
		after := h.Stats()
		return after.Bindings - before.Bindings
	}

	noChange := measure(6, false)
	oneOfOne := measure(1, true)
	oneOfSix := measure(6, true)
	t.Logf("bindings: noChange(6)=%d oneOfOne=%d oneOfSix=%d", noChange, oneOfOne, oneOfSix)
	if noChange > 4 {
		t.Fatalf("re-emitting identical 6-machine fleet woke %d bindings (want <= 4)", noChange)
	}
	if extra := oneOfSix - oneOfOne; extra > 12 {
		t.Fatalf("updating 1 of 6 machines woke %d extra bindings over 1-machine fleet (oneOfOne=%d, oneOfSix=%d)", extra, oneOfOne, oneOfSix)
	}
}
