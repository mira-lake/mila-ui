package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestStatusBarGalleryRegistrationAndInteraction(t *testing.T) {
	entry, ok := LookupCatalogCode("StatusBar-01")
	if !ok {
		t.Fatal("missing StatusBar-01 catalog registration")
	}
	if entry.Index != statusBarPage || entry.ID != statusBarID || entry.EnglishName != "Service Status Bar" {
		t.Fatalf("unexpected StatusBar-01 identity: %+v", entry)
	}
	if entry.NavigationGroup != "专业组件" || entry.NavigationModule != "服务状态条" {
		t.Fatalf("unexpected StatusBar-01 navigation: %s / %s", entry.NavigationGroup, entry.NavigationModule)
	}
	if browserModuleIcon(entry.NavigationModule) == nil {
		t.Fatal("missing module icon for StatusBar-01")
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/StatusBar-01")
	*s.documentState().collapsed(statusBarID) = false
	tt := ui.NewTester(s.View, 1100, 820)
	tt.SetLocale("en")
	tt.Frame()

	if !strings.Contains(statusBarUsageCode(&s.StatusBars.Form), "status.Bar(") {
		t.Fatal("missing status.Bar call in usage code")
	}

	// Simulate live incident button updates segments in place.
	mustClick(t, tt, statusBarCopy("en", "BtnIncident"))
	if s.StatusBars.Form.incidentStep != 1 {
		t.Fatalf("expected incidentStep=1, got %d", s.StatusBars.Form.incidentStep)
	}
}
