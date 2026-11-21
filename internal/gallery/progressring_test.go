package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProgressRingGallerySettingsAndMetadata(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProgressRing-01")
	*s.documentState().collapsed("progress-ring") = false
	tt := ui.NewTester(s.View, 1200, 900)
	if !tt.HasText("Total: 5, Completed: 3, InProgress: 1") {
		t.Fatal("initial ProgressRing-01 usage snippet mismatch")
	}
	mustClick(t, tt, galleryText("zh-Hans", "progressRingAdvance"))
	if s.ProgressRing.completed != 4 || !tt.HasText("Completed: 4") {
		t.Fatal("advance button did not update ProgressRing-01 completed count")
	}
	mustClick(t, tt, galleryText("zh-Hans", "progressRingCycleTotal"))
	if s.ProgressRing.total != 8 || !tt.HasText("Total: 8, Completed: 5") {
		t.Fatal("cycle total button did not switch to 8 segments")
	}
	mustClick(t, tt, galleryText("zh-Hans", "progressRingCycleTotal"))
	if s.ProgressRing.total != 12 || !tt.HasText("Total: 12, Completed: 7") {
		t.Fatal("cycle total button did not switch to 12 continuous ring")
	}
	entry, ok := LookupCatalogCode("ProgressRing-01")
	if !ok || !strings.Contains(catalogText("en", entry, "purpose"), " ") {
		t.Fatalf("missing localized catalog purpose for ProgressRing-01")
	}
}
