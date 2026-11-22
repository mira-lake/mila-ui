package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestExecutionEffectsTransitionWorkbenchUsesDefaultArcAndSettles(t *testing.T) {
	var d executionEffectsDemo
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(8).Children(func() {
			d.render(c, nil, true)
		})
	}, 780, 1200)

	// Resting page must schedule no frames on initial mount.
	if tt.FramePending() {
		t.Fatal("ToolCall-05 scheduled frames at rest on initial mount")
	}
	tt.SetLocale("en")
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ToolCall-05 scheduled frames at rest after locale switch")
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

	// Toggle ActivityMarkerOnly and replay again to confirm clean settle.
	mustClick(t, tt, "Marker only (ActivityMarkerOnly)")
	if !d.markerOnly {
		t.Fatal("marker-only checkbox did not toggle")
	}
	mustClick(t, tt, "Replay all")
	tt.Advance(3600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("ToolCall-05 Transition workbench did not settle after marker-only replay")
	}
}
