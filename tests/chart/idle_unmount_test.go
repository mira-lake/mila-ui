package chart_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestChartZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)

	var lineState chart.LineChartState
	if err := lineState.Replace(chart.LineChartSnapshot{
		Points: []chart.LineChartPoint{
			{ID: "p1", Label: "10:00", X: 0},
			{ID: "p2", Label: "10:05", X: 5},
			{ID: "p3", Label: "10:10", X: 10},
		},
		Series: []chart.LineChartSeries{
			{ID: "s1", Label: "Requests", Values: []float64{12, 28, 19}},
		},
	}); err != nil {
		t.Fatal(err)
	}

	var areaState chart.AreaChartState
	if err := areaState.Replace(chart.AreaChartSnapshot{
		Points: []chart.AreaChartPoint{
			{ID: "a1", Label: "Mon", X: 0},
			{ID: "a2", Label: "Tue", X: 1},
			{ID: "a3", Label: "Wed", X: 2},
		},
		Series: []chart.AreaChartSeries{
			{ID: "u1", Label: "Usage", Values: []float64{10, 32, 24}},
		},
	}); err != nil {
		t.Fatal(err)
	}

	var barState chart.BarChartState
	if err := barState.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "c1", Label: "Alpha"},
			{ID: "c2", Label: "Beta"},
		},
		Series: []chart.BarChartSeries{
			{ID: "b1", Label: "Count", Values: []float64{14, 26}},
		},
	}); err != nil {
		t.Fatal(err)
	}

	var pieState chart.PieChartState
	if err := pieState.Replace(chart.PieChartSnapshot{
		Items: []chart.PieChartItem{
			{ID: "k1", Label: "Core", Value: 60},
			{ID: "k2", Label: "Edge", Value: 40},
		},
	}); err != nil {
		t.Fatal(err)
	}

	var sparkState chart.SparklineState
	if err := sparkState.Replace(chart.SparklineSnapshot{
		Points: []chart.SparklinePoint{
			{ID: "sp1", Label: "T1", Value: 5},
			{ID: "sp2", Label: "T2", Value: 9},
			{ID: "sp3", Label: "T3", Value: 7},
		},
	}); err != nil {
		t.Fatal(err)
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(680), s.Padding(12), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					chart.LineChart(&lineState, chart.LineChartOptions{
						Label: prop.Str("Latency trend"),
					}).Style(s.Height(140)).Key("line-idle")

					chart.AreaChart(&areaState, chart.AreaChartOptions{
						Label: prop.Str("Area load"),
					}).Style(s.Height(140)).Key("area-idle")

					chart.BarChart(&barState, chart.BarChartOptions{
						Label: prop.Str("Category totals"),
					}).Style(s.Height(140)).Key("bar-idle")

					chart.PieChart(&pieState, chart.PieChartOptions{
						Label: prop.Str("Distribution"),
					}).Style(s.Height(140)).Key("pie-idle")

					chart.Sparkline(&sparkState, chart.SparklineOptions{
						Label: prop.Str("Pulse"),
					}).Style(s.Width(160), s.Height(36)).Key("spark-idle")
				})
			})
		})
	}, testkit.WithSize(720, 720))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Trigger inspection and data updates across charts, settle, and re-verify zero idle repaints.
	lineState.Inspect("p2")
	barState.Inspect("c2")
	pieState.Inspect("k1")
	sparkState.Inspect("sp2")
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
}
