package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSpinnerGallerySettingsAndLocalizedMetadata(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Spinner-01")
	*s.documentState().collapsed("spinner-sizes") = false
	tt := ui.NewTester(s.View, 1200, 900)
	mustClick(t, tt, "隐藏轨道")
	mustClick(t, tt, "减少动态")
	if !s.Spinner.hideTrack || !s.Spinner.reduced || !tt.HasText("HideTrack: true, ReduceMotion: true") {
		t.Fatal("spinner settings or current usage did not update")
	}
	for _, code := range []string{"TodoList-01", "Spinner-01"} {
		entry, ok := LookupCatalogCode(code)
		if !ok || !strings.Contains(catalogText("en", entry, "purpose"), " ") || strings.Contains(catalogText("en", entry, "purpose"), "任务") || strings.Contains(catalogText("en", entry, "purpose"), "弧线") {
			t.Fatalf("missing localized catalogue purpose for %s", code)
		}
	}
}
