package machineview_test

import (
	"runtime"
	"strings"
	"testing"
	"unsafe"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/x/machineview"
)

func TestRefreshSharesHistory(t *testing.T) {
	fleet := benchmarkCollapsedFleet(20, 5, 90)
	machines := ui.NewSignalFunc(fleet, nil)
	statuses := ui.NewSignalFunc([]statusbar.Status(nil), nil)
	h := testkit.New(t, func() {
		machineview.View(nil, machines, machineview.Options{DefaultCollapsed: true, HideLegend: true, Statuses: statuses.Get})
	}, testkit.WithSize(960, 1400), testkit.WithReduceMotion(true))
	for range 3 {
		h.Frame()
	}
	for _, kind := range []string{"equal", "uptime", "dictionary"} {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		for i := range 10 {
			switch kind {
			case "equal":
				machines.Notify()
			case "uptime":
				fleet[0].Services[0].Uptime = []string{"98%", "99%"}[i%2]
				machines.Notify()
			case "dictionary":
				statuses.Notify()
			}
			h.Frame()
		}
		runtime.ReadMemStats(&after)
		// Copying the full history costs over half a megabyte per refresh.
		if n := (after.TotalAlloc - before.TotalAlloc) / 10; n > 128<<10 {
			t.Errorf("%s refresh allocated %d bytes per frame", kind, n)
		}
	}
}

func TestStatusSourceNotifications(t *testing.T) {
	input := []statusbar.Status{{ID: statusbar.Operational, Label: "Good"}, {ID: statusbar.Degraded, Label: "Slow", Severity: 2}}
	src := ui.NewSignalFunc(input, nil)
	h := testkit.New(t, func() { machineview.View(nil, sampleMachines(), machineview.Options{Statuses: src.Get}) }, testkit.WithSize(640, 600), testkit.WithReduceMotion(true))
	for range 3 {
		h.Frame()
	}
	before := h.Stats().Bindings
	src.Notify()
	h.Frame()
	if n := h.Stats().Bindings - before; n > 2 {
		t.Errorf("equal dictionary ran %d bindings", n)
	}
	for _, change := range []func(){
		func() { input[0].Label = "changed" },
		func() { input[0].Tone = statusbar.ToneDanger },
		func() { input[0].Severity = 3 },
	} {
		before := h.Stats().Bindings
		change()
		src.Notify()
		h.Frame()
		if h.Stats().Bindings <= before+2 || !h.HasText("changed") {
			t.Fatalf("lost in-place dictionary change: %v", h.Texts())
		}
	}
}

func TestExpandedGroupReleasesHistory(t *testing.T) {
	ms := benchmarkCollapsedFleet(1, 3, 128)
	ms[0].Services[0].Segments[0].Description = strings.Repeat("retired", 4096)
	old := weak.Make(unsafe.StringData(ms[0].Services[0].Segments[0].Description))
	machines := ui.NewSignalFunc(ms, nil)
	var state machineview.State
	h := testkit.New(t, func() {
		machineview.View(&state, machines, machineview.Options{DefaultCollapsed: true, HideLegend: true})
	}, testkit.WithSize(640, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	state.SetExpanded(ms[0].ID, true)
	h.Frame()
	ms[0].Services = nil
	machines.Notify()
	h.Frame()
	h.Frame()
	runtime.GC()
	if old.Value() != nil {
		t.Error("expanded group retained retired service history")
	}
	state.SetExpanded(ms[0].ID, false)
	h.Frame()
	h.MustFind("Expand Node 00")
	if !h.HasText("No monitored services") {
		t.Fatalf("unexpected empty group: %v", h.Texts())
	}
}
