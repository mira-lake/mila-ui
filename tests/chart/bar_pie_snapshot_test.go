package chart_test

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
)

func TestChartInitialEmptySnapshots(t *testing.T) {
	var bar chart.BarChartState
	if err := bar.Replace(chart.BarChartSnapshot{Targets: []chart.BarChartTarget{{CategoryID: "absent"}}}); err == nil {
		t.Fatal("accepted target without a category")
	}
	if err := bar.Replace(chart.BarChartSnapshot{}); err != nil || bar.SelectedID() != "" || bar.Inspect("absent") {
		t.Fatal("first empty bar snapshot did not clear inspection", err)
	}
	if err := bar.Replace(barData()); err != nil || !bar.Inspect("a") || !bar.SeriesVisible("s") {
		t.Fatal("valid bar snapshot after empty initialization", err)
	}
	var pie chart.PieChartState
	if err := pie.Replace(chart.PieChartSnapshot{Items: []chart.PieChartItem{{ID: "bad", Value: -1}}}); err == nil {
		t.Fatal("accepted negative pie item")
	}
	if err := pie.Replace(chart.PieChartSnapshot{}); err != nil || pie.InspectedID() != "" || pie.Inspect("bad") {
		t.Fatal("first empty pie snapshot did not clear inspection", err)
	}
	if err := pie.Replace(pieData()); err != nil || !pie.Inspect("a") || !pie.ItemVisible("b") {
		t.Fatal("valid pie snapshot after empty initialization", err)
	}
}

func TestBarChartTargetUpdatesByCategory(t *testing.T) {
	var state chart.BarChartState
	data := barData()
	data.Targets = []chart.BarChartTarget{{CategoryID: "a", Label: "Goal"}, {CategoryID: "b", Label: "Limit", Value: 6}}
	replace := func() {
		t.Helper()
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
	}
	replace()
	view := newPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{Label: "Usage", Mode: chart.BarStacked, ReduceMotion: true})
	}, 480, 360)
	check := func(id, want string, present bool) {
		t.Helper()
		if !state.Inspect(id) {
			t.Fatalf("unknown category %q", id)
		}
		view.Frame()
		plot, ok := view.AccessByRole(ui.RoleGroup, "Usage")
		if !ok || strings.Contains(plot.Value, want) != present {
			t.Fatalf("category %q reading = %q, want %q present = %t", id, plot.Value, want, present)
		}
	}
	check("a", "Goal: 0", true)
	data.Targets[0].Value = math.Copysign(0, -1)
	replace()
	check("a", "Goal: -0", true)
	data.Targets[0].Label = "Threshold"
	replace()
	check("a", "Threshold: -0", true)
	slices.Reverse(data.Targets)
	replace()
	check("b", "Limit: 6", true)
	check("a", "Threshold: -0", true)

	// The count and each individual target can match the last snapshot
	// even when a duplicate has displaced another category's target.
	bad := data
	bad.Targets = []chart.BarChartTarget{data.Targets[0], data.Targets[0]}
	if err := state.Replace(bad); err == nil {
		t.Fatal("accepted duplicate target")
	}
	bad = data
	bad.Categories = slices.Clone(data.Categories)
	bad.Categories[0].ID = "renamed"
	if err := state.Replace(bad); err == nil {
		t.Fatal("accepted unchanged target for a removed category")
	}
	if state.SelectedID() != "a" {
		t.Fatal("invalid update lost inspection")
	}
	check("a", "Threshold: -0", true)
	check("b", "Limit: 6", true)

	data.Targets[1].CategoryID = "c"
	replace()
	check("a", "Threshold", false)
	check("c", "Threshold: -0", true)
	data.Targets = data.Targets[:1]
	replace()
	check("c", "Threshold", false)
	data.Targets = append(data.Targets, chart.BarChartTarget{CategoryID: "a", Label: "Peak", Value: 50})
	replace()
	check("a", "Peak: 50", true)
	data.Targets = nil
	replace()
	check("a", "Peak", false)
	check("b", "Limit", false)
}

func TestBarChartSnapshotUpdatesReadingAndColor(t *testing.T) {
	var state chart.BarChartState
	data := barData()
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	state.Inspect("b")
	view := newPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{HideLegend: true, ReduceMotion: true})
	}, 480, 360)
	update := func() {
		t.Helper()
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
		view.Frame()
	}
	data.Series[0].Values[1] = math.Copysign(0, -1)
	update()
	if !hasReadoutPair(view, "Usage", "-0") {
		t.Fatal("lost sign of inspected bar", view.Texts())
	}
	data.Series[0].Label = "Rate"
	update()
	if !hasReadoutPair(view, "Rate", "-0") {
		t.Fatal("stale series label", view.Texts())
	}
	before := slices.Clone(view.Image().Pix)
	data.Series[0].Color = s.RGB(215, 44, 62)
	update()
	if bytes.Equal(before, view.Image().Pix) {
		t.Fatal("changed series color did not repaint")
	}
	data.Series[0].ID = "new"
	update()
	if !state.SeriesVisible("new") || state.SeriesVisible("s") {
		t.Fatal("series ID change was lost")
	}
	data = chart.BarChartSnapshot{}
	update()
	if state.SelectedID() != "" || state.SeriesVisible("new") || state.Inspect("a") {
		t.Fatal("empty snapshot retained previous IDs")
	}
}

func TestPieChartSnapshotUpdatesReadingAndColor(t *testing.T) {
	var state chart.PieChartState
	data := pieData()
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	state.Inspect("z")
	view := newPlotTester(t, func() {
		chart.PieChart(&state, chart.PieChartOptions{HideLegend: true, ReduceMotion: true})
	}, 360, 320)
	update := func() {
		t.Helper()
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
		view.Frame()
	}
	data.Items[2].Value = math.Copysign(0, -1)
	update()
	if !hasReadoutPair(view, "Zero", "-0") {
		t.Fatal("lost sign of inspected item", view.Texts())
	}
	data.Items[2].Label = "Idle"
	update()
	if !hasReadoutPair(view, "Idle", "-0") {
		t.Fatal("stale item label", view.Texts())
	}
	before := slices.Clone(view.Image().Pix)
	data.Items[0].Color = s.RGB(215, 44, 62)
	update()
	if bytes.Equal(before, view.Image().Pix) {
		t.Fatal("changed item color did not repaint the sector")
	}
	data.Items[2].ID = "new"
	update()
	if state.InspectedID() != "" || state.ItemVisible("z") || !state.ItemVisible("new") {
		t.Fatal("item ID change was lost")
	}
}

func TestPieChartPollAfterLegendHidesInspection(t *testing.T) {
	var state chart.PieChartState
	data := pieData()
	if err := state.Replace(data); err != nil || !state.Inspect("a") {
		t.Fatal("could not inspect the first item", err)
	}
	view := newPlotTester(t, func() {
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
		// The host may read its state after polling and before building the chart.
		if id := state.InspectedID(); id != "" && !state.ItemVisible(id) {
			t.Fatalf("Replace retained inspection of hidden item %q", id)
		}
		chart.PieChart(&state, chart.PieChartOptions{ReduceMotion: true})
	}, 400, 340)
	if err := view.Click("Alpha"); err != nil || state.ItemVisible("a") {
		t.Fatal("legend did not hide Alpha", err)
	}
	if err := state.Replace(data); err != nil || state.InspectedID() != "" || state.ItemVisible("a") {
		t.Fatal("poll restored a hidden item", err)
	}
}

func TestBarChartTargetOnlyRepaintAllocations(t *testing.T) {
	var state chart.BarChartState
	data := barData()
	update := func() {
		if data.Targets[0].Label == "Goal" {
			data.Targets[0].Label = "Limit"
		} else {
			data.Targets[0].Label = "Goal"
		}
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
	}
	update()
	view := newPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{HideLegend: true, Mode: chart.BarStacked, ReduceMotion: true})
	}, 320, 320)
	before := slices.Clone(view.Image().Pix)
	updateAllocs := testing.AllocsPerRun(20, update)
	frameAllocs := testing.AllocsPerRun(20, view.Frame)
	both := testing.AllocsPerRun(20, func() {
		update()
		view.Frame()
	})
	if both > updateAllocs+frameAllocs || !bytes.Equal(before, view.Image().Pix) {
		t.Fatalf("target label change altered the stack repaint: update=%g frame=%g combined=%g", updateAllocs, frameAllocs, both)
	}
}

func TestChartRepeatedSnapshotAllocations(t *testing.T) {
	check := func(t *testing.T, replace func() error, view *ui.Tester) {
		t.Helper()
		poll := func() {
			if err := replace(); err != nil {
				t.Fatal(err)
			}
		}
		if n := testing.AllocsPerRun(50, poll); n != 0 {
			t.Errorf("repeated Replace allocated %g times", n)
		}
		// A poll between paints must also keep the settled stack or sector paths.
		steady := testing.AllocsPerRun(20, view.Frame)
		polled := testing.AllocsPerRun(20, func() {
			poll()
			view.Frame()
		})
		if polled > steady {
			t.Errorf("frame allocations with polling = %g, without = %g", polled, steady)
		}
	}
	t.Run("stacked bars", func(t *testing.T) {
		var state chart.BarChartState
		data := barData()
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
		view := newPlotTester(t, func() {
			chart.BarChart(&state, chart.BarChartOptions{Mode: chart.BarStacked, HideLegend: true, ReduceMotion: true})
		}, 320, 320)
		check(t, func() error { return state.Replace(data) }, view)
	})
	t.Run("pie sectors", func(t *testing.T) {
		var state chart.PieChartState
		data := pieData()
		data.Items[2].Value = math.Float64frombits(0x7ff8000000000042)
		for i := range 16 {
			data.Items = append(data.Items, chart.PieChartItem{ID: fmt.Sprint(i), Value: float64(i + 1)})
		}
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
		state.SetItemVisible("z", false)
		state.Inspect("a")
		view := newPlotTester(t, func() {
			chart.PieChart(&state, chart.PieChartOptions{Donut: true, HideLegend: true, ReduceMotion: true})
		}, 320, 320)
		check(t, func() error { return state.Replace(data) }, view)
	})
}
