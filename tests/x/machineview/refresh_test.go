package machineview_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/x/machineview"
)

func TestDisclosureIdentity(t *testing.T) {
	ms := sampleMachines()
	ms[0].ID = ""
	ms[1].ID = "Node Alpha#0"
	var st machineview.State
	h := testkit.New(t, func() { machineview.View(&st, ms, machineview.Options{HideLegend: true}) }, testkit.WithSize(640, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.MustClick("Collapse Node Alpha")
	h.Frame()
	if !h.HasText("Worker Gateway") || h.HasText("Terminal Pool") || !st.Expanded(ms[1].ID, true) {
		t.Errorf("positional click affected literal ID: %v", h.Texts())
	}
	st.CollapseHealthy(ms, nil)
	h.Frame()
	if h.HasText("Worker Gateway") || !h.HasText("Terminal Pool") {
		t.Errorf("health applied to wrong row: %v", h.Texts())
	}
	st.SetExpanded(ms[1].ID, true)
	h.Frame()
	if !h.HasText("Worker Gateway") || !h.HasText("Terminal Pool") {
		t.Fatal("explicit override did not expand gateway")
	}
}

func TestFirstMachineDeterminesDuplicateHealth(t *testing.T) {
	ms := sampleMachines()
	ms[1].ID = ms[0].ID
	var st machineview.State
	st.CollapseHealthy(ms, nil)
	if !st.Expanded(ms[0].ID, false) {
		t.Fatal("later duplicate overrode first machine")
	}
}

func TestMachineDisplayFallback(t *testing.T) {
	ms := sampleMachines()
	ms[0].Name = ""
	ms[1].Name = ""
	ms = append(ms, machineview.Machine{})
	h := testkit.New(t, func() { machineview.View(nil, ms, machineview.Options{DefaultCollapsed: true}) }, testkit.WithSize(640, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	for _, name := range []string{"node-alpha", "node-beta", "#3"} {
		if !h.HasText(name) {
			t.Errorf("missing heading %q", name)
		}
		h.MustFind("Expand " + name)
	}
}

func TestFocusWhenInspectedBarRemoved(t *testing.T) {
	for _, kind := range []string{"rollup", "service", "machine"} {
		t.Run(kind, func(t *testing.T) {
			ms := sampleMachines()
			machines := ui.NewSignalFunc(ms, nil)
			var st machineview.State
			collapsed := kind == "rollup"
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					button.Button("Before", button.Options{})
					machineview.View(&st, machines, machineview.Options{DefaultCollapsed: collapsed, HideLegend: true})
				})
			}, testkit.WithSize(640, 600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			for range 5 {
				h.Key(0, ui.KeyTab)
				h.Frame()
				if h.HasText("Slow attach") {
					break
				}
			}
			if !h.HasText("Slow attach") {
				t.Fatalf("inspection missing: %v", h.Texts())
			}
			trigger := "Collapse Node Alpha"
			id := ms[0].ID
			switch kind {
			case "rollup":
				ms[0].Services[0].Segments[0].Label = "different"
				trigger = "Expand Node Alpha"
			case "service":
				ms[0].Services = ms[0].Services[:1]
			case "machine":
				trigger = "Collapse Node Beta"
				id = ms[1].ID
				machines.Set(ms[1:])
			}
			machines.Notify()
			h.Frame()
			h.Frame()
			if h.HasText("Slow attach") || !h.Focused(trigger) {
				t.Fatalf("expected focus on %s after removal: %v", trigger, h.Texts())
			}
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if st.Expanded(id, !collapsed) != collapsed {
				t.Fatal("Enter failed to toggle replacement focus")
			}
		})
	}
}

func TestDisclosureReleaseAfterInterruption(t *testing.T) {
	for _, kind := range []string{"tab", "outside", "unmount"} {
		t.Run(kind, func(t *testing.T) {
			var st machineview.State
			mounted := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Show(mounted, func() { machineview.View(&st, sampleMachines(), machineview.Options{HideLegend: true}) })
			}, testkit.WithSize(640, 600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			rect := h.MustFind("Collapse Node Alpha")
			p := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
			h.PressButton(p, 0, 1)
			switch kind {
			case "tab":
				h.Key(0, ui.KeyTab)
				h.Frame()
				if h.Focused("Collapse Node Alpha") {
					t.Fatal("Tab did not move focus")
				}
			case "outside":
				p.Y = 590
			case "unmount":
				mounted.Set(false)
				h.Frame()
			}
			h.ReleaseButton(p, 0)
			h.Frame()
			if !st.Expanded("node-alpha", true) {
				t.Fatal("interrupted press toggled disclosure")
			}
		})
	}
}

func TestPositionalOverrideRemainsSeparateWhenLiteralArrives(t *testing.T) {
	ms := sampleMachines()
	ms[0].ID = ""
	ms[1].ID = "Node Alpha#0"
	machines := ui.NewSignalFunc(ms[:1], nil)
	var st machineview.State
	st.SetExpanded(ms[1].ID, false)
	h := testkit.New(t, func() { machineview.View(&st, machines, machineview.Options{HideLegend: true}) }, testkit.WithSize(640, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.MustFind("Expand Node Alpha")
	machines.Set(ms)
	h.Frame()
	h.MustFind("Collapse Node Beta")
	h.MustFind("Expand Node Alpha")
	st.SetExpanded(ms[1].ID, true)
	h.Frame()
	h.MustFind("Expand Node Alpha")
}

func TestDisabledViewSettles(t *testing.T) {
	h := testkit.New(t, func() { machineview.View(nil, sampleMachines(), machineview.Options{}).Disabled(true) }, testkit.WithSize(640, 600))
	h.Frame()
	h.Frame()
	h.AssertIdle()
	testkit.AssertZeroIdleRepaints(t, h, 10)
}

func TestFocusedMachineRemovalPrefersSurvivingNeighbor(t *testing.T) {
	ms := append(sampleMachines(), machineview.Machine{ID: "third"}, machineview.Machine{ID: "last"})
	machines := ui.NewSignalFunc(ms, nil)
	h := testkit.New(t, func() {
		machineview.View(nil, machines, machineview.Options{DefaultCollapsed: true, HideLegend: true})
	}, testkit.WithSize(640, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.MustFocus("Expand third")
	machines.Set([]machineview.Machine{ms[0], ms[1], ms[3]})
	h.Frame()
	if !h.Focused("Expand last") {
		t.Fatal("focus did not move to following machine")
	}
	machines.Set(ms[:2])
	h.Frame()
	if !h.Focused("Expand Node Beta") {
		t.Fatal("focus did not move to preceding machine")
	}
}
