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
	tt := newGalleryTester(t, s.View, 1100, 860)
	tt.SetLocale("en")
	tt.Frame()

	if detail := s.machineViewSections(); detail.BuildCode != nil || detail.resolveCode() != compiledExample("MachineView-01") || !strings.Contains(detail.resolveCode(), "machineview.View(") {
		t.Fatalf("unexpected MachineView-01 compiled example: dynamic=%v", detail.BuildCode != nil)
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

func TestMachineViewDemoLiveSettings(t *testing.T) {
	var d machineViewDemo
	tt := newGalleryTester(t, func() {
		ui.Column().Children(func() {
			renderMachineViewShowcase(&d)
			d.settings()
		})
	}, 1100, 1500, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	mustClick(t, tt, machineViewCopy("en", "OptBlockStyle"))
	if !d.BlockStyle.Peek() {
		t.Fatal("the style control did not toggle BlockStyle")
	}
	mustClick(t, tt, machineViewCopy("en", "BtnExpandAll"))
	mustClick(t, tt, machineViewCopy("en", "BtnEdgeIncident"))
	if !tt.HasText(machineViewCopy("en", "BtnEdgeRecover")) || !tt.HasText("98.3%") {
		t.Fatalf("incident did not update the fleet: %v", tt.Texts())
	}
	mustClick(t, tt, machineViewCopy("en", "BtnEdgeRecover"))
	if tt.HasText("98.3%") || !d.state.Expanded("edge-gamma", false) {
		t.Fatal("recovery left stale uptime or discarded disclosure state")
	}
}

func TestMachineViewCompiledExampleStatic(t *testing.T) {
	s := New()
	defer s.Close()
	want := compiledExample("MachineView-01")
	s.MachineViews.Form.init("en")
	s.MachineViews.Form.BlockStyle.Set(true)
	s.MachineViews.Form.Flat.Set(true)
	s.MachineViews.Form.ReduceMotion.Set(true)
	for _, locale := range []string{"en", "zh-Hans"} {
		s.locale = locale
		detail := s.machineViewSections()
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("MachineView-01 (%s) expected static compiled example, dynamic=%v", locale, detail.BuildCode != nil)
		}
	}
}
