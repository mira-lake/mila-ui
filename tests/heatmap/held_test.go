package heatmap_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
)

func TestHeatmapHeldKeys(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, "2025-01-05", "2025-01-18", nil)
	picks, presses, repeats := 0, 0, 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() {
			if ui.Current().ShortcutRepeated() {
				repeats++
			} else {
				presses++
			}
		})
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{OnSelect: func(heatmap.HeatmapDay) { picks++ }})
	}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.Key(0, ui.KeyEnter)
	const day = "2025-01-05 · 0"
	if _, ok := h.AccessByRole(ui.RoleTooltip, day); !ok || picks != 2 {
		t.Fatalf("readout %v, selections %d", ok, picks)
	}
	h.KeyPress(0, ui.KeyEscape)
	if _, ok := h.AccessByRole(ui.RoleTooltip, day); ok {
		t.Fatal("Escape left the readout open")
	}
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if presses != 0 || repeats != 0 {
		t.Fatal("dismissal reached the host")
	}
	h.KeyPress(0, ui.KeyEscape)
	for range 3 {
		h.KeyRepeat(0, ui.KeyEscape)
	}
	h.KeyRelease(0, ui.KeyEscape)
	if presses != 1 || repeats != 3 {
		t.Fatalf("idle Escape: %d presses, %d repeats", presses, repeats)
	}
}
