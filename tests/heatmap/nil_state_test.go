package heatmap_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/heatmap"
)

func TestActivityHeatmapNilStateSafeNoOp(t *testing.T) {
	var s *heatmap.ActivityHeatmapState
	if err := s.Replace("2026-01-01", "2026-01-07", nil); err != nil {
		t.Fatalf("nil Replace returned error: %v", err)
	}
	if sum := s.Summary(); sum != (heatmap.HeatmapSummary{}) {
		t.Fatalf("nil Summary = %+v, want zero", sum)
	}

	var el ui.Element
	tt := ui.NewTester(func(c *ui.Context) {
		el = heatmap.ActivityHeatmap(c, nil, heatmap.ActivityHeatmapOptions{Label: "Activity"})
	}, 320, 200)
	tt.Frame()
	if el.Valid() {
		t.Fatal("nil ActivityHeatmap state should return zero Element")
	}
}
