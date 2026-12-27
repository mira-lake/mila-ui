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
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSparklineSnapshotUpdatesInspectedReading(t *testing.T) {
	var state chart.SparklineState
	data := chart.SparklineSnapshot{Points: []chart.SparklinePoint{{ID: "a", Label: "First"}}}
	replace := func() {
		t.Helper()
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
	}
	replace()
	view := newReducedPlotTester(t, func() {
		chart.Sparkline(&state, chart.SparklineOptions{
			Label: prop.Str("Trend"), Inline: true,
			FormatValue: func(v float64) string { return fmt.Sprintf("%+.1f", v) },
		})
	}, 160, 48)
	view.Key(0, ui.KeyTab)
	view.Key(0, ui.KeyHome)
	check := func(want string) {
		t.Helper()
		view.Frame()
		plot, ok := view.AccessByRole(ui.RoleGroup, "Trend")
		if !ok || plot.Value != want {
			t.Fatalf("inspected reading = %q, want %q", plot.Value, want)
		}
	}
	check("First: +0.0")
	data.Points[0].Value = math.Copysign(0, -1)
	replace()
	check("First: -0.0")
	data.Points[0].Label = "Latest"
	replace()
	check("Latest: -0.0")
	data.Points[0].ID = "b"
	replace()
	if state.InspectedID() != "" || !state.Inspect("b") || state.Inspect("a") {
		t.Fatal("changed ID did not replace the inspected point")
	}
}

func TestLineChartSnapshotUpdatesInspectionAndMarks(t *testing.T) {
	var state chart.LineChartState
	data := lineData()
	replace := func() {
		t.Helper()
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
	}
	replace()
	state.Inspect("a")
	view := newReducedPlotTester(t, func() {
		chart.LineChart(&state, chart.LineChartOptions{
			Label: prop.Str("Trend"), HideLegend: true,
			FormatValue: func(v float64) string { return fmt.Sprintf("%+.1f", v) },
		})
	}, 480, 260)
	check := func(want string) {
		t.Helper()
		view.Frame()
		plot, ok := view.AccessByRole(ui.RoleGroup, "Trend")
		if !ok || !strings.Contains(plot.Value, want) {
			t.Fatalf("inspected reading = %q, want %q", plot.Value, want)
		}
	}
	check("10:00, Output: +0.0")
	data.Series[0].Values[0] = math.Copysign(0, -1)
	replace()
	check("10:00, Output: -0.0")
	data.Points[0].Label = "Start"
	replace()
	check("Start, Output: -0.0")
	data.Series[0].Label = "Rate"
	replace()
	check("Start, Rate: -0.0")

	for _, edit := range []struct {
		name string
		edit func()
	}{
		{"color", func() { data.Series[0].Color = s.RGB(210, 30, 50) }},
		{"x", func() { data.Points[1].X = 12 }},
		{"gap", func() { data.Series[0].Values[2] = 30 }},
	} {
		before := slices.Clone(view.Image().Pix)
		edit.edit()
		replace()
		view.Frame()
		if bytes.Equal(before, view.Image().Pix) {
			t.Errorf("changing %s did not update the plot", edit.name)
		}
	}
}

func TestOverlaySnapshotRetainsRawObservations(t *testing.T) {
	var state chart.AreaChartState
	data := lineData()
	for _, bits := range []uint64{0x7ff8000000000001, 0x7ff8000000000002} {
		data.Series[0].Values[2] = math.Float64frombits(bits)
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
		if got := math.Float64bits(state.Geometry(chart.AreaOverlay).High[0][2]); got != bits {
			t.Fatalf("gap bits = %x, want %x", got, bits)
		}
	}
	data.Points = nil
	for _, empty := range [][]float64{nil, {}} {
		data.Series[0].Values = empty
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
		if high := state.Geometry(chart.AreaOverlay).High[0]; (high == nil) != (empty == nil) {
			t.Fatalf("empty overlay values = %#v, want %#v", high, empty)
		}
	}
}

func TestChartEnumOrdinals(t *testing.T) {
	if chart.BarGrouped != 0 || chart.BarStacked != 1 || chart.BarNormalized != 2 {
		t.Fatalf("unexpected BarChartMode ordinals: %d %d %d", chart.BarGrouped, chart.BarStacked, chart.BarNormalized)
	}
	if chart.AreaOverlay != 0 || chart.AreaStacked != 1 || chart.AreaNormalized != 2 {
		t.Fatalf("unexpected AreaChartMode ordinals: %d %d %d", chart.AreaOverlay, chart.AreaStacked, chart.AreaNormalized)
	}
	if chart.SparklineLine != 0 || chart.SparklineBar != 1 {
		t.Fatalf("unexpected SparklineKind ordinals: %d %d", chart.SparklineLine, chart.SparklineBar)
	}
	if chart.SparklineSmooth != 0 || chart.SparklineLinear != 1 || chart.SparklineStep != 2 {
		t.Fatalf("unexpected SparklineCurve ordinals: %d %d %d", chart.SparklineSmooth, chart.SparklineLinear, chart.SparklineStep)
	}
}
