package chart_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestBarChartHorizontalReadoutKeepsFollowingContentStill(t *testing.T) {
	var state chart.BarChartState
	data := chart.BarChartSnapshot{}
	for _, id := range []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"} {
		data.Categories = append(data.Categories, chart.BarChartCategory{ID: id, Label: id})
	}
	for i, name := range []string{"First group", "Second", "Third group", "Fourth", "Other"} {
		v := float64(5 - i)
		data.Series = append(data.Series, chart.BarChartSeries{ID: name, Label: name, Values: []float64{v, v, v, v, v, v, v}})
	}
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	width := ui.NewSignal(float32(600))
	tt := newReducedPlotTester(t, func() {
		ui.Column().Style(style.Width(width)).Children(func() {
			chart.BarChart(&state, chart.BarChartOptions{
				Label: prop.Str("Usage"), Height: 248, Mode: chart.BarStacked, Horizontal: true, Segmented: true,
				HideLabel: true, HideLegend: true, HideHelp: true, HideValueAxis: true, ShowShares: true,
			})
			ui.Text("Following content")
		})
	}, 680, 640)
	tt.SetLocale("en")
	anchor, ok := tt.Find("Following content")
	if !ok || anchor.Y <= 0 {
		t.Fatal("missing content below plot")
	}
	check := func(id string, docked bool) {
		t.Helper()
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Usage")
		mark, found := tt.AccessNamed(id + ", First group: 5")
		below, _ := tt.Find("Following content")
		if !ok || !found || state.InspectedID() != id || !strings.Contains(plot.Value, "Total: 15") || !hasReadoutPair(tt, "Total", "15") {
			t.Fatalf("incomplete reading for %q: %q, %v", id, plot.Value, tt.Texts())
		}
		if docked && below.Y <= anchor.Y || !docked && below.Y != anchor.Y {
			t.Errorf("%s displaced following content from %g to %g (docked=%t)", id, anchor.Y, below.Y, docked)
		}
		first, _ := tt.Find("First group")
		second, _ := tt.Find("Second")
		if !docked && (first.Y != second.Y || first.X+first.W >= second.X) {
			t.Errorf("%s: expected two columns, got %v and %v", id, first, second)
		}
		for _, label := range []string{"First group", "Second", "Third group", "Fourth", "Other", "Total", "5 · 33.3%", "4 · 26.7%", "3 · 20%", "2 · 13.3%", "1 · 6.7%", "15"} {
			row, ok := tt.Find(label)
			bar := mark.Bounds
			if !ok || row.X < 0 || row.X+row.W > width.Peek() || row.W <= 0 || row.Y+row.H > below.Y ||
				(row.Y >= plot.Bounds.Y+plot.Bounds.H) != docked || row.Y < bar.Y+bar.H && row.Y+row.H > bar.Y {
				t.Fatalf("%s: row %s at %v, plot %v, selected mark %v (docked=%t)", id, label, row, plot.Bounds, bar, docked)
			}
		}
	}
	for _, id := range []string{"Tue", "Thu", "Fri"} {
		mark, _ := tt.AccessNamed(id + ", First group: 5")
		tt.MoveTo(mark.Bounds.Center())
		check(id, false)
	}
	tt.MoveTo(ui.Point{X: 650, Y: 350})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	for range 3 {
		tt.Key(0, ui.KeyDown)
	}
	check("Thu", false)
	tt.Key(0, ui.KeyEscape)
	if state.InspectedID() != "" || tt.HasText("Total") {
		t.Fatal("Escape left the readout visible")
	}
	state.Inspect("Thu")
	width.Set(190)
	tt.Frame()
	check("Thu", true)
	width.Set(600)
	tt.Frame()
	check("Thu", false)
}

func TestBarChartHorizontalReadoutSharesSpaceAcrossCategories(t *testing.T) {
	var state chart.BarChartState
	data := chart.BarChartSnapshot{}
	for _, day := range []string{"Monday production and delivery totals", "Tue", "Wed", "Thursday production and delivery totals", "Fri", "Sat", "Sun"} {
		data.Categories = append(data.Categories, chart.BarChartCategory{ID: day, Label: day})
		data.Targets = append(data.Targets, chart.BarChartTarget{CategoryID: day, Label: "Goal", Value: 12})
	}
	data.Targets[6].Label = "Combined production and delivery target"
	for i, name := range []string{"North", "South", "East", "West"} {
		v := float64(4 - i)
		data.Series = append(data.Series, chart.BarChartSeries{ID: name, Label: name, Values: []float64{v, v, v, v, v, v, v}})
	}
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	width := ui.NewSignal(float32(410))
	tt := newReducedPlotTester(t, func() {
		ui.Column().Style(style.Width(width)).Children(func() {
			chart.BarChart(&state, chart.BarChartOptions{
				Label: prop.Str("Sales"), Height: 248, Mode: chart.BarStacked, Horizontal: true, Segmented: true,
				HideLabel: true, HideLegend: true, HideHelp: true, HideValueAxis: true,
			})
			ui.Text("Following content")
		})
	}, 520, 520)
	tt.SetLocale("en")
	anchor, _ := tt.Find("Following content")
	check := func(i int, docked bool) ui.Rect {
		t.Helper()
		id := data.Categories[i].ID
		goal := data.Targets[i].Label
		state.Inspect(id)
		tt.Frame()
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Sales")
		north, first := tt.Find("North")
		south, second := tt.Find("South")
		below, found := tt.Find("Following content")
		if !ok || !first || !second || !found || plot.Value != id+", North: 4, South: 3, East: 2, West: 1, Total: 10, "+goal+": 12" ||
			!hasReadoutPair(tt, "Total", "10") || !hasReadoutPair(tt, goal, "12") {
			t.Fatalf("incomplete reading for %q: %q, %v", id, plot.Value, tt.Texts())
		}
		if docked {
			if below.Y <= anchor.Y || north.Y < plot.Bounds.Y+plot.Bounds.H {
				t.Errorf("%q should dock below %v, got %v", id, plot.Bounds, north)
			}
		} else if below.Y != anchor.Y || north.Y != south.Y || north.X+north.W >= south.X {
			t.Errorf("%q in %v: expected two columns with no displacement, got %v, %v, below %g -> %g", id, plot.Bounds, north, south, anchor.Y, below.Y)
		}
		for _, node := range tt.AccessAll() {
			b := node.Bounds
			if node.Name == id && b.Y+b.H <= north.Y && (docked && b.Y >= plot.Bounds.Y+plot.Bounds.H || !docked && b.X >= plot.Bounds.X) {
				return b
			}
		}
		t.Fatalf("missing readout title for %q above %v", id, north)
		return ui.Rect{}
	}
	check(2, false)
	check(3, false)
	check(4, false)
	width.Set(300)
	check(2, false)
	title := check(0, true)
	check(4, false)
	width.Set(190)
	if narrow := check(0, true); narrow.H <= title.H {
		t.Fatalf("docked title should wrap at reduced width: %v -> %v", title, narrow)
	}
	check(6, true)
	goal, _ := tt.Find(data.Targets[6].Label)
	value, _ := tt.Find("12")
	below, _ := tt.Find("Following content")
	if goal.H <= title.H || value.Empty() || !goal.Intersect(value).Empty() ||
		goal.X < 0 || value.X+value.W > width.Peek() || max(goal.Y+goal.H, value.Y+value.H) > below.Y {
		t.Fatalf("incomplete docked target: label %v, value %v, below %v", goal, value, below)
	}
}

func TestHiddenBarNoticeStaysClearOfPointerGuides(t *testing.T) {
	var state chart.BarChartState
	data := barData()
	data.Targets = nil
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	state.SetSeriesVisible("s", false)
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{Label: prop.Str("Usage"), Horizontal: true, HideHelp: true, HideLabel: true, HideLegend: true, HideValueAxis: true})
	}, 600, 360)
	notice, ok := tt.Find("所有序列已隐藏，可点图例恢复。")
	if !ok {
		t.Fatal(tt.Texts())
	}
	before := tt.Image()
	tt.MoveTo(notice.Center())
	if state.InspectedID() != "b" {
		t.Fatalf("expected middle category, got %q", state.InspectedID())
	}
	after := tt.Image()
	for y := int(notice.Y); y < int(notice.Y+notice.H); y++ {
		for x := int(notice.X); x < int(notice.X+notice.W); x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				t.Fatal("guide crosses the hidden-series notice")
			}
		}
	}
}
