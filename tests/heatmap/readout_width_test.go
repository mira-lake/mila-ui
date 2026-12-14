package heatmap_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestActivityHeatmapReadoutShrinkWrapsContent(t *testing.T) {
	var state heatmap.ActivityHeatmapState
	state.SetCellSize(14)
	if err := state.Replace("2025-01-01", "2025-01-03", []heatmap.HeatmapDay{
		{Date: "2025-01-01", Value: 2},
		{Date: "2025-01-02", Value: 7},
		{Date: "2025-01-03", Value: 4},
	}); err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&state, heatmap.ActivityHeatmapOptions{
			Label: prop.Str("Activity"),
		})
	}, testkit.WithSize(480, 260), testkit.WithReduceMotion(true))
	h.Frame()
	cell, ok := h.AccessByRole(ui.RoleButton, "2025-01-02 · 7")
	if !ok {
		t.Fatal("missing heatmap cell")
	}
	h.MoveTo(ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2})
	h.Frame()
	tip, ok := h.AccessByRole(ui.RoleTooltip, "2025-01-02 · 7")
	if !ok {
		t.Fatal("hovering heatmap cell did not show readout tooltip")
	}
	if tip.Bounds.W >= 180 {
		t.Fatalf("heatmap readout tooltip kept overly wide fixed width %.1f for short label", tip.Bounds.W)
	}
	if tip.Bounds.W < 60 {
		t.Fatalf("heatmap readout tooltip collapsed too narrowly: %.1f", tip.Bounds.W)
	}
}
