package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestExecutionEffectsIndicatorComparisonAndTransitionWorkbench(t *testing.T) {
	var d executionEffectsDemo
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(8).Children(func() {
			d.render(c, nil, true)
		})
	}, 780, 1400)

	// Resting page must schedule no frames on initial mount.
	if tt.FramePending() {
		t.Fatal("ToolCall-05 scheduled frames at rest on initial mount")
	}
	tt.SetLocale("en")
	tt.Advance(1200 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("ToolCall-05 scheduled frames at rest after locale switch")
	}

	// Start Indicator comparison and verify it animates, then stop and verify full settle.
	mustClick(t, tt, "Run comparison")
	if !d.compareRunning {
		t.Fatal("Run comparison did not activate Indicator comparison rows")
	}
	tt.Advance(150 * time.Millisecond)
	if !tt.FramePending() {
		t.Fatal("running Indicator comparison did not schedule frames")
	}
	mustClick(t, tt, "Stop comparison")
	if d.compareRunning {
		t.Fatal("Stop comparison did not stop Indicator comparison rows")
	}
	tt.Advance(900 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("stopped Indicator comparison did not settle")
	}

	// Replay Transition transitions and verify an expanded streaming card remains open through completion.
	mustClick(t, tt, "Replay all")
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText(galleryText("en", "callEffectRunTests")) {
		t.Fatalf("Transition replay did not enter running summary: %v", tt.Texts())
	}
	if tt.HasText("callHeadEditName") {
		t.Fatal("untranslated locale key leaked into Transition workbench")
	}
	// Expand the first streaming row while running.
	d.transitionOpen[0] = true
	tt.Frame()
	if !tt.HasText("$ go test ./ui/card ./ui/spinner") {
		t.Fatal("expanded streaming Transition row did not show output")
	}
	// Let all staggered rows finish (longest is 2.5s + 680ms handoff).
	tt.Advance(3600 * time.Millisecond)
	if !d.transitionOpen[0] {
		t.Fatal("Transition completion closed an expanded card")
	}
	if !tt.HasText(galleryText("en", "callEffectTestsPassed")) {
		t.Fatalf("Transition success row did not reach settled summary: %v", tt.Texts())
	}
	if tt.FramePending() {
		t.Fatal("ToolCall-05 Transition workbench did not settle after replay")
	}

	// Switch starting indicator to Arc and replay again.
	mustClick(t, tt, "Arc")
	if d.indicator != "arc" {
		t.Fatalf("expected indicator=arc, got %q", d.indicator)
	}
	mustClick(t, tt, "Replay all")
	tt.Advance(3600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("ToolCall-05 Transition workbench did not settle after Arc replay")
	}
}
