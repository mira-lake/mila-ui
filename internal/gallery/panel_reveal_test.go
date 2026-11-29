package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPanelRevealGalleryFormIsolationAndModes(t *testing.T) {
	e, ok := LookupCatalogCode("PanelReveal-01")
	if !ok || e.Legacy || e.NavigationGroup != "基础控件" || e.NavigationModule != "面板滑出揭示" ||
		e.Topic != "panel-reveal" || e.sections == nil {
		t.Fatalf("incomplete registration: %+v", e)
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/PanelReveal-01")
	tt := ui.NewTester(s.View, 1280, 1000)

	if !tt.HasText(e.Code) || !tt.HasText(panelRevealCopy("zh-Hans", "Usage")) {
		t.Fatal("panel reveal form did not render")
	}
	if tt.HasText("panelReveal") {
		t.Fatalf("panel reveal rendered raw locale key: %q", tt.Texts())
	}

	form := &s.PanelReveals.Forms[0]
	preview := &s.PanelReveals.Previews[0]
	previewOpen := preview.Open

	// Type filter draft inside inspector, close via header button, reopen and confirm retention.
	if err := tt.Click(panelRevealCopy("zh-Hans", "FilterLabel")); err != nil {
		t.Fatalf("focus filter: %v", err)
	}
	tt.Type("split")
	if form.Filter != "split" {
		t.Fatalf("filter=%q, want split", form.Filter)
	}

	mustClick(t, tt, panelRevealCopy("zh-Hans", "TogglePanel"))
	if form.Open {
		t.Fatal("toggle did not close panel")
	}
	if preview.Open != previewOpen {
		t.Fatal("form toggle crossed preview state")
	}
	tt.Advance(220 * time.Millisecond)

	mustClick(t, tt, panelRevealCopy("zh-Hans", "TogglePanel"))
	if !form.Open {
		t.Fatal("toggle did not reopen panel")
	}
	tt.Advance(300 * time.Millisecond)
	if form.Filter != "split" {
		t.Fatalf("filter draft lost across close/reopen: %q", form.Filter)
	}

	// Switch to persistent overlay mode and confirm main workspace button stays clickable while open.
	mustClick(t, tt, panelRevealCopy("zh-Hans", "ModeOverlay"))
	if form.Mode != "overlay" {
		t.Fatalf("mode=%q, want overlay", form.Mode)
	}
	beforeCheckpoints := form.Checkpoints
	mustClick(t, tt, panelRevealCopy("zh-Hans", "CheckpointAction"))
	if form.Checkpoints != beforeCheckpoints+1 || !form.Open {
		t.Fatalf("overlay blocked main workspace or dismissed panel: checkpoints=%d open=%v", form.Checkpoints, form.Open)
	}

	// Switch edge and confirm usage snippet tracks mode and edge.
	mustClick(t, tt, panelRevealCopy("zh-Hans", "EdgeBottom"))
	src := panelRevealCode(form)
	if !strings.Contains(src, "motion.PanelRevealOverlay") || !strings.Contains(src, "motion.PanelEdgeBottom") {
		t.Fatalf("usage code did not track mode/edge: %s", src)
	}

	// Reduced motion snaps the panel instantaneously on frame 0 with no exit glide.
	mustClick(t, tt, panelRevealCopy("zh-Hans", "ReduceMotion"))
	if !form.Reduced {
		t.Fatal("ReduceMotion checkbox did not toggle")
	}
	tt.Advance(400 * time.Millisecond)
	mustClick(t, tt, panelRevealCopy("zh-Hans", "TogglePanel"))
	if form.Open || tt.HasText("ui/split/workbench.go") {
		t.Fatalf("ReduceMotion close did not hide inspector immediately: open=%v hasInspectorItem=%v",
			form.Open, tt.HasText("ui/split/workbench.go"))
	}
	// Move pointer off the icon button so tooltip delay timers are inactive, then verify direct toggle schedules zero frames.
	tt.Move(0, 0)
	tt.Advance(600 * time.Millisecond)
	form.Open = true
	tt.Frame()
	if !tt.HasText("ui/split/workbench.go") || tt.FramePending() {
		t.Fatalf("ReduceMotion open did not settle with zero pending frames: hasInspectorItem=%v pending=%v",
			tt.HasText("ui/split/workbench.go"), tt.FramePending())
	}
}
