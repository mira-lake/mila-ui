package mila

import (
	"github.com/egoist/mygo/ui"
	"math"
	"testing"
)

func TestUsageChartKeyboardReadAndOpen(t *testing.T) {
	s := UsageChartState{Selected: -1}
	events := []string{}
	days := []UsageDay{{ID: "leap", Label: "02-29", Known: true, Covered: true, Exact: "900719925474099312345", Geometry: 100, Status: "有观测"}, {ID: "zero", Label: "03-01", Known: true, Covered: true, Exact: "0", Status: "真零"}, {ID: "missing", Label: "03-02", Status: "未知"}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		UsageBars(c, &s, days, func(d UsageDay) { events = append(events, d.ID) })
	}, 800, 400)
	r, ok := tt.Find("日期Token柱图")
	if !ok {
		t.Fatal("plot missing")
	}
	tt.ClickAt(r.X+20, r.Y+20)
	events = nil
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if len(events) != 1 || events[0] != "leap" {
		t.Fatal(events, s.Selected)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if events[1] != "missing" {
		t.Fatal(events)
	}
	tt.Key(0, ui.KeyEscape)
	if s.Selected != -1 {
		t.Fatal("inspection not cleared")
	}
	if usageGeometry(UsageDay{Known: true, Covered: true, Geometry: math.NaN()}) {
		t.Fatal("nan geometry")
	}
	if usageGeometry(UsageDay{Known: false, Covered: true, Geometry: 0}) {
		t.Fatal("unknown drawn zero")
	}
}
