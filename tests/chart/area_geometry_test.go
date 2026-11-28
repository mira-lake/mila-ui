package chart_test

import (
	"bytes"
	"fmt"
	"math"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
)

func areaTestData() chart.AreaChartSnapshot {
	return chart.AreaChartSnapshot{Points: []chart.AreaChartPoint{{ID: "a", X: 0}, {ID: "b", X: 1}, {ID: "c", X: 2}}, Series: []chart.AreaChartSeries{{ID: "a", Label: "A", Values: []float64{10, 0, math.NaN()}}, {ID: "b", Label: "B", Values: []float64{30, 0, 5}}}}
}

func TestAreaOverlayKeepsSamplesAndUpdatesVisibleCoverage(t *testing.T) {
	data := areaTestData()
	data.Series[0].Values = []float64{-10, math.Copysign(0, -1), math.Float64frombits(0x7ff8000000000042)}
	var s chart.AreaChartState
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	check := func(totals []float64, coverage []bool) {
		t.Helper()
		g := s.Geometry(chart.AreaOverlay)
		if !g.Valid || !reflect.DeepEqual(g.Total, totals) || !reflect.DeepEqual(g.Complete, coverage) {
			t.Fatalf("overlay total or coverage differs: %+v", g)
		}
		for k, series := range data.Series {
			for i, want := range series.Values {
				if g.Low[k][i] != 0 || math.Float64bits(g.High[k][i]) != math.Float64bits(want) {
					t.Errorf("series %d point %d: bounds = (%g, %g), want (0, %g)", k, i, g.Low[k][i], g.High[k][i], want)
				}
			}
		}
	}
	check([]float64{20, 0, 5}, []bool{true, true, false})
	s.SetSeriesVisible("a", false)
	check([]float64{30, 0, 5}, []bool{true, true, true})
	s.SetSeriesVisible("a", true)
	data.Series[0].Values[2] = -7
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	check([]float64{20, 0, -2}, []bool{true, true, true})
}

func TestAreaChartCompositionAndMissingDenominator(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(areaTestData()); err != nil {
		t.Fatal(err)
	}
	g := s.Geometry(chart.AreaNormalized)
	if !g.Valid || g.High[0][0] != .25 || g.Low[1][0] != .25 || g.High[1][0] != 1 {
		t.Fatal("incorrect composition", g.High, g.Low)
	}
	if g.Total[1] != 0 || g.High[1][1] != 0 || !g.Complete[1] {
		t.Fatal("zero became missing or 100 percent")
	}
	if g.Complete[2] || !math.IsNaN(g.High[1][2]) {
		t.Fatal("missing component became zero")
	}
	s.Inspect("a")
	if !s.HasCachedGeometry() || s.Geometry(chart.AreaNormalized).High[0][0] != .25 {
		t.Fatal("inspection lost the geometry or changed its composition")
	}
	s.SetSeriesVisible("a", false)
	hidden := s.Geometry(chart.AreaNormalized)
	if hidden.High[1][0] != 1 || !hidden.Complete[2] || hidden.High[1][2] != 1 || hidden.Total[2] != 5 {
		t.Fatal("hidden component remained in denominator or coverage")
	}
	s.SetSeriesVisible("a", true)
	if s.Geometry(chart.AreaNormalized).Complete[2] {
		t.Fatal("restoring missing series invented coverage")
	}
}

func TestAreaChartIncompleteStackKeepsCompletePoints(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode chart.AreaChartMode
		top  float64
	}{
		{"signed", chart.AreaStacked, 6},
		{"normalized", chart.AreaNormalized, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state chart.AreaChartState
			const large = math.MaxFloat64 / 8
			data := chart.AreaChartSnapshot{
				Points: []chart.AreaChartPoint{{ID: "gap", X: 0}, {ID: "complete", X: 1}},
				Series: []chart.AreaChartSeries{
					{ID: "a", Values: []float64{large, 1}},
					{ID: "b", Values: []float64{large, 2}},
					{ID: "c", Values: []float64{math.NaN(), 3}},
				},
			}
			if err := state.Replace(data); err != nil {
				t.Fatal(err)
			}
			g := state.Geometry(tc.mode)
			if !g.Valid || g.Complete[0] || !g.Complete[1] || g.Total[1] != 6 || g.High[2][1] != tc.top {
				t.Fatalf("missing point changed the neighboring complete stack: %+v", g)
			}
			for i := range g.Low {
				if !math.IsNaN(g.Low[i][0]) || !math.IsNaN(g.High[i][0]) {
					t.Fatalf("series %d drew a segment at the missing point", i)
				}
			}
		})
	}
}

func TestAreaGeometrySnapshotsCannotMutateChart(t *testing.T) {
	for _, mode := range []chart.AreaChartMode{chart.AreaOverlay, chart.AreaStacked, chart.AreaNormalized} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			data := chart.AreaChartSnapshot{
				Points: []chart.AreaChartPoint{{ID: "p", X: 0}, {ID: "q", X: 1}},
				Series: []chart.AreaChartSeries{{ID: "a", Values: []float64{1, 2}}, {ID: "b", Values: []float64{3, 4}}},
			}
			var state, control chart.AreaChartState
			for _, s := range []*chart.AreaChartState{&state, &control} {
				if err := s.Replace(data); err != nil {
					t.Fatal(err)
				}
			}
			tt := ui.NewTester(func(c *ui.Context) {
				chart.AreaChart(c, &state, chart.AreaChartOptions{
					LineChartOptions: chart.LineChartOptions{Label: "Usage", ReduceMotion: true}, Mode: mode,
				})
			}, 640, 450)
			before := tt.Image()
			g := state.Geometry(mode)
			g.Valid = false
			for i := range g.Total {
				g.Total[i], g.Complete[i] = 999, false
			}
			for k := range g.Low {
				for i := range g.Low[k] {
					g.Low[k][i], g.High[k][i] = 999, 999
				}
				g.Low[k], g.High[k] = nil, nil
			}
			if !reflect.DeepEqual(state.Geometry(mode), control.Geometry(mode)) {
				t.Fatal("snapshot mutation changed cached geometry")
			}
			tt.Frame()
			if !bytes.Equal(before.Pix, tt.Image().Pix) {
				t.Fatal("snapshot mutation changed the rendered chart")
			}
			for _, next := range []chart.AreaChartMode{chart.AreaOverlay, chart.AreaStacked, chart.AreaNormalized} {
				if !reflect.DeepEqual(state.Geometry(next), control.Geometry(next)) {
					t.Fatalf("snapshot mutation changed source data used by mode %d", next)
				}
			}
			if !reflect.DeepEqual(data.Series[0].Values, []float64{1, 2}) || !reflect.DeepEqual(data.Series[1].Values, []float64{3, 4}) {
				t.Fatal("snapshot mutation changed caller input")
			}
		})
	}
}
func TestAreaChartPositiveAndNegativeStacks(t *testing.T) {
	var s chart.AreaChartState
	data := chart.AreaChartSnapshot{Points: []chart.AreaChartPoint{{ID: "a", X: 0}, {ID: "b", X: 1}}, Series: []chart.AreaChartSeries{{ID: "a", Values: []float64{4, -4}}, {ID: "b", Values: []float64{6, -6}}}}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	g := s.Geometry(chart.AreaStacked)
	if g.High[1][0] != 10 || g.Low[1][0] != 4 || g.High[1][1] != -10 || g.Low[1][1] != -4 || g.Total[1] != -10 {
		t.Fatal("signed stack boundary or total incorrect", g)
	}
	if s.Geometry(chart.AreaNormalized).Valid {
		t.Fatal("negative composition was silently normalized")
	}
	s.SetSeriesVisible("a", false)
	s.SetSeriesVisible("b", false)
	if !s.Geometry(chart.AreaNormalized).Valid {
		t.Fatal("hidden invalid values block an empty composition")
	}
	replacement := areaTestData()
	if err := s.Replace(replacement); err != nil {
		t.Fatal(err)
	}
	if s.HasCachedGeometry() {
		t.Fatal("replacement retained obsolete area geometry")
	}
}
