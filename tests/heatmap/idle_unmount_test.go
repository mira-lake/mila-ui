package heatmap_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
)

func TestHeatmapZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2025-01-01", "2025-03-31", []heatmap.HeatmapDay{
		{Date: "2025-01-10", Value: 3},
		{Date: "2025-02-14", Value: 8},
		{Date: "2025-03-01", Value: 5},
	}); err != nil {
		t.Fatal(err)
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(520), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
					ShowLegend: true,
				}).Key("heatmap-idle")
			})
		})
	}, testkit.WithSize(600, 320))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Select a day cell, settle, and re-verify zero idle repaints.
	st.Select("2025-02-14")
	h.Frame()
	testkit.Settle(t, h, 120)
	if st.Selected != "2025-02-14" {
		t.Fatalf("selected day = %q, want 2025-02-14", st.Selected)
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Update data snapshot, settle, verify zero idle repaints, then unmount cleanly.
	if err := st.Replace("2025-01-01", "2025-03-31", []heatmap.HeatmapDay{
		{Date: "2025-01-10", Value: 6},
		{Date: "2025-02-14", Value: 11},
		{Date: "2025-03-01", Value: 9},
	}); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
}
