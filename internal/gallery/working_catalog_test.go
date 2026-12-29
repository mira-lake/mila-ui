package gallery

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestWorkingTeachingOrderAndLocators(t *testing.T) {
	prepareCatalogNavigation()
	all := catalogSearch.byModule[browserModuleKey("AI 对话与执行", "工作状态")]
	if len(all) != 11 || all[0].Code != "Working-01" || all[0].key != workingStateID {
		t.Fatalf("working module did not start with Working-01: len=%d first=%v", len(all), all)
	}
	entries := all[1:]
	want := []string{"working-lifecycle", "working-codex", "working-kimi", "working-claude", "working-gemini", "working-raster", "working-orb", "working-particles", "working-particle-ring", "working-round-metrics"}
	if len(entries) != len(want) {
		t.Fatalf("working count=%d", len(entries))
	}
	for i, id := range want {
		e := entries[i]
		if e.key != id || e.Code != fmt.Sprintf("Working-%02d", i+2) {
			t.Fatalf("position %d: %s / %s", i, e.Code, e.key)
		}
		resolved, ok := LookupCatalogCode(e.Code)
		if !ok || resolved.key != id {
			t.Fatalf("%s resolves to %s", e.Code, resolved.key)
		}
		if _, ok := LookupCatalogCode(id); ok {
			t.Fatalf("retired entry slug %q unexpectedly resolved", id)
		}
	}
	for _, item := range []struct{ code, id string }{{"ParticleOrb-01", "particle-orb"}, {"ParticleRing-01", "particle-ring"}} {
		e, ok := LookupCatalogCode(item.code)
		if !ok || e.key != item.id || e.NavigationModule != "活动指示器" {
			t.Fatal("independent figure kept the working family")
		}
	}
}

func TestWorkingAppearanceStateControlsAreConsistent(t *testing.T) {
	for _, slot := range workingAppearanceSlots {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + codeForKeyForTest(workingIDs[slot]))
		tt := newGalleryTester(t, s.View, 1280, 1000)
		d := &s.WorkingBars.Forms[slot]
		for mode, label := range workingModeLabels[:4] {
			mustClick(t, tt, workCopy("zh-Hans", label))
			o := d.options(slot, "zh-Hans")
			if d.Mode != mode || o.Execution == working.ExecutionUnspecified {
				t.Fatal("state control did not drive public execution")
			}
			detail := s.workingBarSections(slot)
			if detail.BuildCode != nil || detail.resolveCode() != compiledExample(workingFormCodes[slot]) || strings.Contains(detail.resolveCode(), "MetricsOptions:") {
				t.Fatal("appearance example retained a data composition or drifted from compiled example")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "详情"); ok {
				t.Fatal("appearance example exposed unrelated details")
			}
		}
		tt.Close()
		s.Close()
	}
}

func TestWorkingCompositionControlsKeepIndependentFacts(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-02")
	tt := newGalleryTester(t, s.View, 1440, 1200)
	d := &s.WorkingBars.Forms[5]
	mustClick(t, tt, workCopy("zh-Hans", "Completed"))
	original := d.options(5, "zh-Hans").Snapshot
	mustClick(t, tt, workCopy("zh-Hans", "Disconnected"))
	if d.Mode != 3 || !d.Disconnected || d.options(5, "zh-Hans").Snapshot.Ref != original.Ref {
		t.Fatal("disconnect rewrote execution or round")
	}
	mustClick(t, tt, workCopy("zh-Hans", "Connected"))
	if d.Mode != 3 || d.Disconnected || !d.options(5, "zh-Hans").Snapshot.Terminal {
		t.Fatal("reconnect erased the confirmed ending")
	}
	mustClick(t, tt, workCopy("zh-Hans", "BeginRound"))
	next := d.options(5, "zh-Hans")
	if next.Snapshot.Ref == original.Ref || next.Snapshot.Terminal || d.Mode != 0 {
		t.Fatal("new round retained previous data ownership")
	}
	for _, slot := range workingAppearanceSlots {
		// Exercise the real selector and copyable source for every material.
		button, ok := tt.AccessByRole(ui.RolePopUpButton, workCopy("zh-Hans", "AppearanceSettings"))
		if !ok {
			t.Fatal("missing activity selector")
		}
		tt.ClickAt(button.Bounds.Center())
		option, ok := tt.AccessByRole(ui.RoleListItem, workCopy("zh-Hans", fmt.Sprintf("Title%d", slot)))
		if !ok {
			t.Fatalf("missing activity option %q", workingIDs[slot])
		}
		tt.ClickAt(option.Bounds.Center())
		if d.Activity != workingIDs[slot] || d.options(5, "zh-Hans").Snapshot.Ref != next.Snapshot.Ref || d.options(5, "zh-Hans").Activity != working.ActivityVariant(d.activityIndex(slot)) {
			t.Fatal("appearance changed original data or mismatched live activity")
		}
	}
	mustClick(t, tt, workCopy("zh-Hans", "Empty"))
	if _, ok := tt.AccessByRole(ui.RoleButton, "详情"); ok {
		t.Fatal("empty conversation retained mounted bar")
	}
	mustClick(t, tt, workCopy("zh-Hans", "BeginRound"))
	if d.Empty {
		t.Fatal("new round stayed unmounted")
	}
	if tt.HasText(workCopy("zh-Hans", "UnknownMetrics")) {
		t.Fatal("advanced options were not initially folded")
	}
	mustClick(t, tt, workCopy("zh-Hans", "DataSettings"))
	tt.Advance(250 * time.Millisecond)
	mustClick(t, tt, workCopy("zh-Hans", "UnknownMetrics"))
	if !d.Unknown {
		t.Fatal("data controls did not affect original example")
	}
}

func TestWorkingOrderedNativeSamples(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			codes := []string{"Working-02", "Working-03", "Working-09", "ParticleOrb-01"}
			s.RestoreBrowserLocation("#components/" + codes[0])
			tt := newGalleryTester(t, s.View, float32(width), 1200)
			for i, code := range codes {
				if i > 0 {
					s.RestoreBrowserLocation("#components/" + code)
					tt.Frame()
				}
				tt.Advance(400 * time.Millisecond)
				saveWorkingEvidence(t, tt, fmt.Sprintf("ordered-%s-%d-dark-%v", code, width, dark))
			}
			s.RestoreBrowserLocation("#components/module/working-state")
			tt.Frame()
			got := []string{}
			for _, e := range catalogSearch.byModule[browserModuleKey("AI 对话与执行", "工作状态")] {
				got = append(got, e.Code)
			}
			if len(got) != 11 || got[0] != "Working-01" || !slices.IsSorted(got) {
				t.Fatalf("module order drifted: %v", got)
			}
			saveWorkingEvidence(t, tt, fmt.Sprintf("ordered-module-%d-dark-%v", width, dark))
			tt.Close()
			s.Close()
		}
	}
}
