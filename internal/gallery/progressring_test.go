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
	wantCode := compiledExample("ProgressRing-01")
	if detail := s.progressRingSections(); detail.BuildCode != nil || detail.resolveCode() != wantCode {
		t.Fatalf("ProgressRing-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	if !tt.HasText("progressring.Ring(5, 3,") {
		t.Fatal("initial ProgressRing-01 usage snippet mismatch")
	}
	mustClick(t, tt, galleryText("zh-Hans", "progressRingAdvance"))
	if s.ProgressRing.completed.Peek() != 4 || !tt.HasText("4 / 5") {
		t.Fatal("advance button did not update ProgressRing-01 completed count")
	}
	if !tt.HasText("已完成 4/5 · 正在进行第 5 步") {
		t.Fatal("ring caption should distinguish the current step from completed steps")
	}
	mustClick(t, tt, galleryText("zh-Hans", "progressRingActive"))
	if !tt.HasText("已完成 4/5") || tt.HasText("已完成 4/5 · 正在进行第 5 步") {
		t.Fatal("ring caption still shows an inactive step")
	}
	mustClick(t, tt, galleryText("zh-Hans", "progressRingActive"))
	mustClick(t, tt, galleryText("zh-Hans", "progressRingAdvance"))
	if !tt.HasText("已完成 5/5") || tt.HasText("已完成 5/5 · 正在进行第 6 步") {
		t.Fatal("completed ring should have no current step")
	}
	mustClick(t, tt, galleryText("zh-Hans", "progressRingCycleTotal"))
	if s.ProgressRing.total.Peek() != 8 || s.ProgressRing.completed.Peek() != 5 || !tt.HasText("5 / 8") {
		t.Fatal("cycle total button did not switch to 8 segments")
	}
	mustClick(t, tt, galleryText("zh-Hans", "progressRingCycleTotal"))
	if s.ProgressRing.total.Peek() != 12 || s.ProgressRing.completed.Peek() != 7 || !tt.HasText("7 / 12") {
		t.Fatal("cycle total button did not switch to 12 continuous ring")
	}
	if got := s.progressRingSections().resolveCode(); got != wantCode {
		t.Fatal("ProgressRing-01 compiled snippet drifted across settings")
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
