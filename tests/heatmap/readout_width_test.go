package heatmap_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/heatmap"
)

func TestActivityHeatmapReadoutShrinkWrapsContent(t *testing.T) {
	var state heatmap.ActivityHeatmapState
	if err := state.Replace("2025-01-01", "2025-01-03", []heatmap.HeatmapDay{
		{Date: "2025-01-01", Value: 2},
		{Date: "2025-01-02", Value: 7},
		{Date: "2025-01-03", Value: 4},
	}); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		heatmap.ActivityHeatmap(c, &state, heatmap.ActivityHeatmapOptions{
			Label:        "Activity",
			CellSize:     14,
			ReduceMotion: true,
		})
	}, 480, 260)
	tt.Frame()
	cell, ok := tt.AccessByRole(ui.RoleButton, "2025-01-02 · 7")
	if !ok {
		t.Fatal("missing heatmap cell")
	}
	tt.Move(cell.Bounds.X+cell.Bounds.W/2, cell.Bounds.Y+cell.Bounds.H/2)
	tt.Frame()
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "2025-01-02 · 7")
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
