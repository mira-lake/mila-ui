package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMachineViewGalleryRegistrationAndInteraction(t *testing.T) {
	entry, ok := LookupCatalogCode("MachineView-01")
	if !ok {
		t.Fatal("missing MachineView-01 catalog registration")
	}
	if entry.Index != machineViewPage || entry.ID != machineViewID || entry.EnglishName != "Machine Status View" {
		t.Fatalf("unexpected MachineView-01 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 观测与装配" || entry.NavigationModule != "机器视图" {
		t.Fatalf("unexpected MachineView-01 navigation: %s / %s", entry.NavigationGroup, entry.NavigationModule)
	}
	if browserModuleIcon(entry.NavigationModule) == nil {
		t.Fatal("missing module icon for MachineView-01")
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MachineView-01")
	*s.documentState().collapsed(machineViewID) = false
	tt := ui.NewTester(s.View, 1100, 860)
	tt.SetLocale("en")
	tt.Frame()

	if !strings.Contains(machineViewUsageCode(&s.MachineViews.Form), "machineview.View(") {
		t.Fatal("missing machineview.View call in usage code")
	}
	if !s.MachineViews.Form.state.Expanded("node-alpha", true) {
		t.Fatal("expected Node Alpha expanded by default")
	}
	if s.MachineViews.Form.state.Expanded("edge-gamma", true) {
		t.Fatal("expected healthy Edge Gamma collapsed by default")
	}

	mustClick(t, tt, machineViewCopy("en", "BtnExpandAll"))
	if !s.MachineViews.Form.state.Expanded("edge-gamma", false) {
		t.Fatal("expected Expand all to expand Edge Gamma")
	}
}

func TestMachineViewUsageCodeCacheAndInvalidation(t *testing.T) {
	var d machineViewDemo
	d.init("en")

	first := machineViewUsageCode(&d)
	if allocs := testing.AllocsPerRun(50, func() { _ = machineViewUsageCode(&d) }); allocs != 0 {
		t.Fatalf("machineViewUsageCode allocated when unchanged: %g", allocs)
	}

	d.BlockStyle = true
	d.Flat = true
	d.ReduceMotion = true
	second := machineViewUsageCode(&d)
	if second == first || !strings.Contains(second, "status.BarStyleBlock") || !strings.Contains(second, "Flat:       true") || !strings.Contains(second, "ReduceMotion: true") {
		t.Fatalf("machineViewUsageCode did not invalidate on toggles:\n%s", second)
	}
}
