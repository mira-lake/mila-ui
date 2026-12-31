package gallery

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSpinnerGallerySettingsAndLocalizedMetadata(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Spinner-01")
	*s.documentState().collapsed("go-code") = false
	tt := newGalleryTester(t, s.View, 1200, 900)
	wantCode := compiledExample("Spinner-01")
	if detail := s.spinnerSections(); detail.BuildCode != nil || detail.resolveCode() != wantCode {
		t.Fatalf("Spinner-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	mustClick(t, tt, "隐藏轨道")
	mustClick(t, tt, "减少动效")
	if !s.Spinner.hideTrack.Peek() || !s.Spinner.reduced.Peek() {
		t.Fatal("spinner live settings did not update")
	}
	if detail := s.spinnerSections(); detail.BuildCode != nil || detail.resolveCode() != wantCode {
		t.Fatal("Spinner-01 compiled snippet drifted across settings")
	}
	for _, code := range []string{"StatusEntry-01", "Spinner-01"} {
		entry, ok := LookupCatalogCode(code)
		if !ok || !strings.Contains(catalogText("en", entry, "purpose"), " ") || strings.Contains(catalogText("en", entry, "purpose"), "任务") || strings.Contains(catalogText("en", entry, "purpose"), "弧线") {
			t.Fatalf("missing localized catalogue purpose for %s", code)
		}
	}
}

func TestMotionSpinnerSizesReducedHideAndResume(t *testing.T) {
	var d spinnerDemo
	visible := ui.NewSignal(true)
	tt := newGalleryTester(t, func() { ui.Show(visible, func() { renderSpinnerSizes(&d) }) }, 500, 130)
	moving := func() {
		t.Helper()
		start := bytes.Clone(tt.Image().Pix)
		stats := tt.Stats()
		tt.Advance(160 * time.Millisecond)
		if bytes.Equal(start, tt.Image().Pix) || stats.Made != tt.Stats().Made || stats.Arranged != tt.Stats().Arranged {
			t.Fatalf("expected paint-only spinner animation, before=%+v after=%+v", stats, tt.Stats())
		}
	}
	moving()
	d.reduced.Set(true)
	tt.Frame()
	// Reduced motion advances one discrete step per spinner.
	if tt.Timers() != 5 || tt.FrameRequested() {
		t.Errorf("reduced spinners should have five step timers, got %d", tt.Timers())
	}
	start := bytes.Clone(tt.Image().Pix)
	d.hideTrack.Set(true)
	tt.Frame()
	if bytes.Equal(start, tt.Image().Pix) {
		t.Fatal("hidden track did not repaint")
	}
	visible.Set(false)
	tt.Frame()
	if tt.Timers() != 0 || tt.FrameRequested() {
		t.Errorf("hidden reduced spinners still scheduled work: %d timers", tt.Timers())
	}
	d.reduced.Set(false)
	visible.Set(true)
	tt.Frame()
	moving()
	visible.Set(false)
	tt.Frame()
	if tt.Timers() != 0 || tt.FrameRequested() {
		t.Errorf("hidden spinners still scheduled work: %d timers", tt.Timers())
	}
	visible.Set(true)
	tt.Frame()
	moving()
}
