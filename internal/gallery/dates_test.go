package gallery

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDateGalleryEvents(t *testing.T) {
	s := New()
	s.Page = 27
	d := &s.Dates
	tt := ui.NewTester(s.View, 1280, 900)
	before := d.AppliedStart
	mustClick(t, tt, "起点日期")
	tt.Key(0, ui.KeyPageDown)
	tt.Key(0, ui.KeyEnter)
	if d.Start == before || d.AppliedStart != before {
		t.Fatal("draft not independent")
	}
	mustClick(t, tt, "应用范围")
	if d.Error == "" || d.AppliedStart != before || d.Start == before {
		t.Fatal("reverse range not retained")
	}
	shot(t, tt, "range-invalid")
	mustClick(t, tt, "取消编辑")
	if d.Start != before || d.Error != "" {
		t.Fatal("cancel did not restore")
	}
	mustClick(t, tt, "起点已提供")
	mustClick(t, tt, "应用范围")
	if d.Error == "" || d.AppliedStart != before {
		t.Fatal("missing adopted")
	}
	mustClick(t, tt, "取消编辑")
	mustClick(t, tt, "起点日期")
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	mustClick(t, tt, "应用范围")
	if d.AppliedStart != d.Start || d.AppliedStart == before {
		t.Fatal("valid not applied")
	}
	s.Page = 28
	tt.Frame()
	mustClick(t, tt, "重排合成目录")
	if d.PeriodID != "report-b" {
		t.Fatal("reorder selected by index")
	}
	mustClick(t, tt, "上一期")
	if d.PeriodID != "report-a" {
		t.Fatal("wrong previous identity")
	}
	mustClick(t, tt, "上一期")
	if d.PeriodID != "report-a" {
		t.Fatal("boundary acted")
	}
	mustClick(t, tt, "下一期")
	mustClick(t, tt, "下一期")
	if d.PeriodID != "report-c" || !tt.HasText("观察区间\n"+d.Periods[0].Detail) {
		t.Fatal("observation identity", d.PeriodID, tt.Texts())
	}
	mustClick(t, tt, "下一期")
	if d.PeriodID != "report-c" {
		t.Fatal("unknown next acted")
	}
	mustClick(t, tt, "选择报告周期")
	tt.Type("2023-12-01")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if d.PeriodID != "report-a" {
		t.Fatal("search selection", d.PeriodID)
	}
	mustClick(t, tt, "模拟目录未知")
	mustClick(t, tt, "下一期")
	if d.PeriodID != "report-a" || !tt.HasText("2023-12-01 00:00 ≤ t < 2024-01-01 00:00") {
		t.Fatal("unknown cleared identity or last provided bounds")
	}
	shot(t, tt, "period-root-unknown-retained")
}

func TestDateGalleryAppearance(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, w := range []int{1280, 390} {
			for page := 26; page <= 28; page++ {
				t.Run(fmt.Sprintf("%v-%d-%d", dark, w, page), func(t *testing.T) {
					s := New()
					s.Dark = dark
					s.Page = page
					h := 900
					if w == 390 {
						h = 844
					}
					tt := ui.NewTester(s.View, w, h)
					name := fmt.Sprintf("dates-%d-dark%v-%d", page, dark, w)
					shot(t, tt, name)
					if page == 26 {
						mustClick(t, tt, "选择筛选日期")
						shot(t, tt, name+"-browse")
						tt.Key(0, ui.KeyEscape)
					}
				})
			}
		}
	}
}
