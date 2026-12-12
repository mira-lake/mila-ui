package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPanelRevealGalleryFormIsolationAndModes(t *testing.T) {
	e, ok := LookupCatalogCode("PanelReveal-01")
	if !ok || e.Legacy || e.NavigationGroup != "视觉与动效" || e.NavigationModule != "面板滑出揭示" ||
		e.Topic != "panel-reveal" || e.sections == nil {
		t.Fatalf("incomplete registration: %+v", e)
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/PanelReveal-01")
	tt := newGalleryTester(t, s.View, 1280, 1000)

	if !tt.HasText(e.Code) || !tt.HasText(panelRevealCopy("zh-Hans", "Usage")) {
		t.Fatal("panel reveal form did not render")
	}
	if tt.HasText("panelReveal") {
		t.Fatalf("panel reveal rendered raw locale key: %q", tt.Texts())
	}

	form := &s.PanelReveals.Forms[0]
	preview := &s.PanelReveals.Previews[0]
	previewOpen := preview.Open.Peek()

	// Type filter draft inside inspector, close via header button, reopen and confirm retention.
	if err := tt.Click(panelRevealCopy("zh-Hans", "FilterLabel")); err != nil {
		t.Fatalf("focus filter: %v", err)
	}
	tt.Type("split")
	if form.Filter.Peek() != "split" {
		t.Fatalf("filter=%q, want split", form.Filter.Peek())
	}

	mustClick(t, tt, panelRevealCopy("zh-Hans", "TogglePanel"))
	if form.Open.Peek() {
		t.Fatal("toggle did not close panel")
	}
	if preview.Open.Peek() != previewOpen {
		t.Fatal("form toggle crossed preview state")
	}
	tt.Advance(220 * time.Millisecond)

	mustClick(t, tt, panelRevealCopy("zh-Hans", "TogglePanel"))
	if !form.Open.Peek() {
		t.Fatal("toggle did not reopen panel")
	}
	tt.Advance(300 * time.Millisecond)
	if form.Filter.Peek() != "split" {
		t.Fatalf("filter draft lost across close/reopen: %q", form.Filter.Peek())
	}

	// Switch to persistent overlay mode and confirm main workspace button stays clickable while open.
	mustClick(t, tt, panelRevealCopy("zh-Hans", "ModeOverlay"))
	if form.Mode.Peek() != "overlay" {
		t.Fatalf("mode=%q, want overlay", form.Mode.Peek())
	}
	beforeCheckpoints := form.Checkpoints.Peek()
	mustClick(t, tt, panelRevealCopy("zh-Hans", "CheckpointAction"))
	if form.Checkpoints.Peek() != beforeCheckpoints+1 || !form.Open.Peek() {
		t.Fatalf("overlay blocked main workspace or dismissed panel: checkpoints=%d open=%v", form.Checkpoints.Peek(), form.Open.Peek())
	}

	// Switch edge and confirm usage snippet tracks mode and edge.
	mustClick(t, tt, panelRevealCopy("zh-Hans", "EdgeBottom"))
	src := panelRevealCode(form)
	if !strings.Contains(src, "motion.PanelRevealOverlay") || !strings.Contains(src, "motion.PanelEdgeBottom") {
		t.Fatalf("usage code did not track mode/edge: %s", src)
	}

	// Reduced motion snaps the panel instantaneously on frame 0 with no exit glide.
	mustClick(t, tt, panelRevealCopy("zh-Hans", "ReduceMotion"))
	if !form.Reduced.Peek() {
		t.Fatal("ReduceMotion checkbox did not toggle")
	}
	tt.Advance(400 * time.Millisecond)
	mustClick(t, tt, panelRevealCopy("zh-Hans", "TogglePanel"))
	if form.Open.Peek() || tt.HasText("ui/split/workbench.go") {
		t.Fatalf("ReduceMotion close did not hide inspector immediately: open=%v hasInspectorItem=%v",
			form.Open.Peek(), tt.HasText("ui/split/workbench.go"))
	}
	// Move pointer off the icon button so tooltip delay timers are inactive, then verify direct toggle schedules zero frames.
	tt.MoveTo(ui.Point{})
	tt.Advance(600 * time.Millisecond)
	form.Open.Set(true)
	tt.Frame()
	if !tt.HasText("ui/split/workbench.go") || (tt.FrameRequested() || tt.Timers() != 0) {
		t.Fatalf("ReduceMotion open did not settle with zero pending frames: hasInspectorItem=%v pending=%v",
			tt.HasText("ui/split/workbench.go"), (tt.FrameRequested() || tt.Timers() != 0))
	}
}

func panelCodeDemo(mode, edge string, reduced bool) *panelRevealDemo {
	d := newPanelRevealDemo(3)
	d.Mode.Set(mode)
	d.Edge.Set(edge)
	d.Reduced.Set(reduced)
	return &d
}

func TestPanelRevealCodeDirectionByAxis(t *testing.T) {
	for _, edge := range []string{"right", "left"} {
		d := panelCodeDemo("push", edge, false)
		src := panelRevealCode(d)
		if !strings.Contains(src, "ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(0), style.Align(style.Stretch)).Direction(ui.LeftToRight).Children(") {
			t.Fatalf("horizontal push edge=%q missing Direction(ui.LeftToRight):\n%s", edge, src)
		}
	}
	for _, edge := range []string{"top", "bottom"} {
		d := panelCodeDemo("push", edge, false)
		src := panelRevealCode(d)
		if !strings.Contains(src, "ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(0), style.Align(style.Stretch)).Children(") || strings.Contains(src, "Direction(ui.LeftToRight)") {
			t.Fatalf("vertical push edge=%q should not set Direction(ui.LeftToRight):\n%s", edge, src)
		}
	}
}

func TestPanelRevealCopiedUsage(t *testing.T) {
	rightPush := panelCodeDemo("push", "right", false)
	topPush := panelCodeDemo("push", "top", true)
	overlay := panelCodeDemo("overlay", "bottom", false)

	source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)
func TestCopiedPanelRevealUsage(t *testing.T) {
	mainWorkspace := func() { ui.Text("Main") }
	inspectorPanel := func() { ui.Text("Inspector") }
	t.Run("push-right", func(t *testing.T) {
		model := struct{ Open *ui.Signal[bool] }{Open: ui.NewSignal(true)}
		tt := ui.NewTester(func() {
` + panelRevealCode(rightPush) + `
		}, 640, 360)
		defer tt.Close()
		tt.Frame()
	})
	t.Run("push-top", func(t *testing.T) {
		model := struct{ Open *ui.Signal[bool] }{Open: ui.NewSignal(true)}
		tt := ui.NewTester(func() {
` + panelRevealCode(topPush) + `
		}, 640, 360)
		defer tt.Close()
		tt.Frame()
	})
	t.Run("overlay-bottom", func(t *testing.T) {
		model := struct{ Open *ui.Signal[bool] }{Open: ui.NewSignal(true)}
		tt := ui.NewTester(func() {
` + panelRevealCode(overlay) + `
		}, 640, 360)
		defer tt.Close()
		tt.Frame()
	})
}
`
	testCopiedUsage(t, source, "TestCopiedPanelRevealUsage")
}

func TestMotionPanelFilterKeepsFocusAndDraft(t *testing.T) {
	d := newPanelRevealDemo(3)
	d.Reduced.Set(true)
	tt := newGalleryTester(t, func() { renderPanelReveal(&d) }, 830, 600)
	tt.SetLocale("en")
	mustClick(t, tt, panelRevealCopy("en", "FilterLabel"))
	tt.Type("split")
	tt.Type("/w")
	if d.Filter.Peek() != "split/w" || !tt.HasText("ui/split/workbench.go") || tt.HasText("ui/split/shell.go") {
		t.Fatalf("filter lost focus or returned stale results: %v", tt.Texts())
	}
	d.Open.Set(false)
	tt.Frame()
	if tt.HasText("ui/split/workbench.go") {
		t.Error("closed panel is still visible")
	}
	d.Open.Set(true)
	tt.Frame()
	if !tt.HasText("ui/split/workbench.go") || tt.HasText("ui/split/shell.go") {
		t.Fatal("reopening reset the draft")
	}
}
