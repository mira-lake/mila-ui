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
	picks, outer := 0, 0
	h := testkit.New(t, func() {
		ui.Column().OnShortcut(0, ui.KeyEscape, func() { outer++ }).Children(func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{OnSelect: func(heatmap.HeatmapDay) { picks++ }})
		})
	}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
		h.KeyPress(0, key)
		h.KeyRepeat(0, key)
		h.KeyRelease(0, key)
		h.Key(0, key)
	}
	if picks != 2 || outer != 1 {
		t.Fatalf("selections %d, parent escapes %d", picks, outer)
	}
}
