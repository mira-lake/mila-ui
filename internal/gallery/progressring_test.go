package gallery

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestProgressRingGallerySettingsAndMetadata(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProgressRing-01")
	*s.documentState().collapsed("go-code") = false
	tt := newGalleryTester(t, s.View, 1200, 900)
	if !tt.HasText("Total: 5, Completed: 3, InProgress: 1") {
		t.Fatal("initial ProgressRing-01 usage snippet mismatch")
	}
	mustClick(t, tt, galleryText("zh-Hans", "progressRingAdvance"))
	if s.ProgressRing.completed.Peek() != 4 || !tt.HasText("Completed: 4") {
		t.Fatal("advance button did not update ProgressRing-01 completed count")
	}
	mustClick(t, tt, galleryText("zh-Hans", "progressRingCycleTotal"))
	if s.ProgressRing.total.Peek() != 8 || !tt.HasText("Total: 8, Completed: 5") {
		t.Fatal("cycle total button did not switch to 8 segments")
	}
	mustClick(t, tt, galleryText("zh-Hans", "progressRingCycleTotal"))
	if s.ProgressRing.total.Peek() != 12 || !tt.HasText("Total: 12, Completed: 7") {
		t.Fatal("cycle total button did not switch to 12 continuous ring")
	}
	entry, ok := LookupCatalogCode("ProgressRing-01")
	if !ok || !strings.Contains(catalogText("en", entry, "purpose"), " ") {
		t.Fatalf("missing localized catalog purpose for ProgressRing-01")
	}
}

func TestProgressRingShowcaseLiveReadoutAndStop(t *testing.T) {
	var d progressRingDemo
	visible := ui.NewSignal(true)
	tt := newGalleryTester(t, func() { ui.Show(visible, func() { renderProgressRingShowcase(&d) }) }, 670, 280)
	tt.Advance(time.Second)
	stats := tt.Stats()
	before := bytes.Clone(tt.Image().Pix)
	tt.Advance(160 * time.Millisecond)
	if bytes.Equal(before, tt.Image().Pix) || tt.Stats().Made != stats.Made || tt.Stats().Arranged != stats.Arranged {
		t.Fatalf("ring animation should only paint, before=%+v after=%+v", stats, tt.Stats())
	}
	d.reduced.Set(true)
	d.completed.Set(5)
	tt.Frame()
	if !tt.HasText("5 / 8") || !tt.HasText("3 / 3") || tt.Timers() != 0 || tt.FrameRequested() {
		t.Errorf("reduced ring did not settle: %v, timers=%d", tt.Texts(), tt.Timers())
	}
	d.reduced.Set(false)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	visible.Set(false)
	tt.Frame()
	if tt.Timers() != 0 || tt.FrameRequested() {
		t.Errorf("hidden rings scheduled work: %d timers", tt.Timers())
	}
}
