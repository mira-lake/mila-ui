package heatmap_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestActivityHeatmapChineseLocaleCaseInsensitive(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2025-01-01", "2025-01-31", []heatmap.HeatmapDay{{Date: "2025-01-15", Value: 5}}); err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Label: prop.Str("Activity")})
	}, testkit.WithSize(600, 260), testkit.WithReduceMotion(true))
	h.SetLocale("ZH-Hans")
	h.Frame()
	for _, want := range []string{"一", "三", "五"} {
		if !h.HasText(want) {
			t.Fatalf("uppercase Chinese locale missed single-character weekday label %q", want)
		}
	}
	for _, unwanted := range []string{"周一", "周三", "周五"} {
		if h.HasText(unwanted) {
			t.Fatalf("uppercase Chinese locale used multi-character weekday label %q instead of narrow Chinese skeleton", unwanted)
		}
	}
}

func TestActivityHeatmapWeekdaysAlignStartInRTL(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2025-01-01", "2025-03-31", []heatmap.HeatmapDay{{Date: "2025-02-01", Value: 3}}); err != nil {
		t.Fatal(err)
	}
	render := func(dir ui.Direction) (monX, gridX float32) {
		t.Helper()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Direction(dir).Children(func() {
				heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Label: prop.Str("Activity")})
			})
		}, testkit.WithSize(600, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		mon, ok := h.Find("Mon")
		if !ok {
			t.Fatalf("dir=%v: missing Monday weekday label", dir)
		}
		cell, ok := h.AccessNamed("2025-02-01 · 3")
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
