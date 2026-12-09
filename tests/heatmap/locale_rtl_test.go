package heatmap_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/heatmap"
)

func TestActivityHeatmapChineseLocaleCaseInsensitive(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	if err := s.Replace("2025-01-01", "2025-01-31", []heatmap.HeatmapDay{{Date: "2025-01-15", Value: 5}}); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{Label: "Activity", ReduceMotion: true})
	}, 600, 260)
	tt.SetLocale("ZH-Hans")
	tt.Frame()
	for _, want := range []string{"一", "三", "五"} {
		if !tt.HasText(want) {
			t.Fatalf("uppercase Chinese locale missed single-character weekday label %q", want)
		}
	}
	for _, unwanted := range []string{"周一", "周三", "周五"} {
		if tt.HasText(unwanted) {
			t.Fatalf("uppercase Chinese locale used multi-character weekday label %q instead of narrow Chinese skeleton", unwanted)
		}
	}
}

func TestActivityHeatmapWeekdaysAlignStartInRTL(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	if err := s.Replace("2025-01-01", "2025-03-31", []heatmap.HeatmapDay{{Date: "2025-02-01", Value: 3}}); err != nil {
		t.Fatal(err)
	}
	render := func(dir ui.Direction) (monX, gridX float32) {
		t.Helper()
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Direction(dir).Padding(16).Children(func() {
				heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{Label: "Activity", ReduceMotion: true})
			})
		}, 600, 260)
		tt.SetLocale("en")
		tt.Frame()
		mon, ok := tt.Find("Mon")
		if !ok {
			t.Fatalf("dir=%v: missing Monday weekday label", dir)
		}
		cell, ok := tt.Access("2025-02-01 · 3")
		if !ok {
			t.Fatalf("dir=%v: missing heatmap day cell", dir)
		}
		return mon.X, cell.Bounds.X
	}
	ltrMonX, ltrCellX := render(ui.LeftToRight)
	rtlMonX, rtlCellX := render(ui.RightToLeft)
	if ltrMonX >= ltrCellX {
		t.Fatalf("LTR weekday label (%v) should sit before grid (%v)", ltrMonX, ltrCellX)
	}
	if rtlMonX <= rtlCellX {
		t.Fatalf("RTL weekday label (%v) should sit at the start edge (right of grid %v)", rtlMonX, rtlCellX)
	}
}
