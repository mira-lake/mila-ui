package heatmap_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestActivityHeatmapNilStateSafeNoOp(t *testing.T) {
	var st *heatmap.ActivityHeatmapState
	if err := st.Replace("2026-01-01", "2026-01-07", nil); err != nil {
		t.Fatalf("nil Replace returned error: %v", err)
	}
	if sum := st.Summary(); sum != (heatmap.HeatmapSummary{}) {
		t.Fatalf("nil Summary = %+v, want zero", sum)
	}
	st.Select("2026-01-01")
	st.SetCellSize(16)
	st.Clear()

	var el ui.Element
	h := testkit.New(t, func() {
		el = heatmap.ActivityHeatmap(nil, heatmap.ActivityHeatmapOptions{Label: prop.Str("Activity")})
	}, testkit.WithSize(320, 200))
	h.Frame()
	if el.Valid() {
		t.Fatal("nil ActivityHeatmap state should return zero Element")
	}
}

func TestActivityHeatmapDynamicStateSwapFromNilSafe(t *testing.T) {
	stateSig := ui.NewSignal[*heatmap.ActivityHeatmapState](nil)
	h := testkit.New(t, func() {
		ui.DynamicOn(stateSig.Get, func(st *heatmap.ActivityHeatmapState) {
			if st == nil {
				ui.Text("No activity data")
				return
			}
			heatmap.ActivityHeatmap(st, heatmap.ActivityHeatmapOptions{
				Label: prop.Str("Activity"),
			})
		})
	}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	if !h.HasText("No activity data") {
		t.Fatalf("expected empty state for nil reactive state, texts=%v", h.Texts())
	}

	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2025-01-01", "2025-01-07", []heatmap.HeatmapDay{{Date: "2025-01-03", Value: 5}}); err != nil {
		t.Fatal(err)
	}
	stateSig.Set(&st)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "2025-01-03 · 5"); !ok {
		t.Fatal("reactive state transition from nil did not mount cells")
	}
}
