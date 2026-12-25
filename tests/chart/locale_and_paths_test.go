package chart_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestLineChartLocaleSwitchPreservesWindowTree(t *testing.T) {
	var st chart.LineChartState
	if err := st.Replace(chart.LineChartSnapshot{
		Points: []chart.LineChartPoint{
			{ID: "a", Label: "10:00", X: 0},
			{ID: "c", Label: "10:15", X: 15},
		},
		Series: []chart.LineChartSeries{
			{ID: "s", Label: "Output", Values: []float64{10, math.NaN()}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	st.Inspect("c")

	rootMounts := 0
	tt := testkit.New(t, func() {
		rootMounts++
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() {
			chart.LineChart(&st, chart.LineChartOptions{
				Label: prop.Str("Load"),
			})
		})
	}, testkit.WithSize(480, 320), testkit.WithMode(theme.AppearanceLight))

	tt.SetLocale("en")
	tt.Frame()
	enVal := tt.MustAccessByRole(ui.RoleGroup, "Load").Value

	tt.SetLocale("zh-Hans")
	tt.Frame()
	zhVal := tt.MustAccessByRole(ui.RoleGroup, "Load").Value

	if rootMounts != 1 {
		t.Fatalf("locale switch rebuilt the entire window tree: rootMounts=%d, want 1", rootMounts)
	}
	if enVal == zhVal || enVal == "" || zhVal == "" {
		t.Fatalf("line reading did not localize across locale switch: en=%q zh=%q", enVal, zhVal)
	}
}

func TestClippedAreaAndSparklineAreaReuseFillPaths(t *testing.T) {
	t.Run("clipped-area-chart", func(t *testing.T) {
		measure := func(minY, maxY float64) float64 {
			var s chart.AreaChartState
			d := areaPathData(64)
			if err := s.Replace(d); err != nil {
				t.Fatal(err)
			}
			tt := testkit.New(t, func() {
				chart.AreaChart(&s, chart.AreaChartOptions{
					LineChartOptions: chart.LineChartOptions{
						HideLegend: true,
						Curve:      native.CurveLinear,
						Range:      func() *chart.LineChartRange { return &chart.LineChartRange{Min: minY, Max: maxY} },
					},
					Mode: chart.AreaOverlay,
				})
			}, testkit.WithSize(600, 300), testkit.WithMode(theme.AppearanceLight))
			tt.Frame()
			// Start one morph animation and measure mid-motion Draw frames without Replace allocations.
			alt := areaPathData(64)
			for k := range alt.Series {
				for i := range alt.Series[k].Values {
					alt.Series[k].Values[i] += 5
				}
			}
			if err := s.Replace(alt); err != nil {
				t.Fatal(err)
			}
			tt.Advance(16 * time.Millisecond)
			return testing.AllocsPerRun(10, func() {
				tt.Advance(8 * time.Millisecond)
			})
		}
		unclipped := measure(0, 120)
		clipped := measure(25, 35)
		t.Logf("area chart mid-motion allocs/frame: unclipped=%g clipped=%g", unclipped, clipped)
		if clipped > unclipped+2 {
			t.Fatalf("clipped area chart allocates fresh fill paths per frame: unclipped=%g clipped=%g", unclipped, clipped)
		}
	})

	t.Run("sparkline-area", func(t *testing.T) {
		measure := func(area bool) float64 {
			var s chart.SparklineState
			makeSnap := func(offset float64) chart.SparklineSnapshot {
				pts := make([]chart.SparklinePoint, 24)
				for i := range pts {
					pts[i] = chart.SparklinePoint{
						ID:    string(rune('a' + i)),
						Value: 20 + offset + 10*math.Sin(float64(i)*0.5),
					}
				}
				return chart.SparklineSnapshot{Points: pts}
			}
			if err := s.Replace(makeSnap(0)); err != nil {
				t.Fatal(err)
			}
			tt := testkit.New(t, func() {
				chart.Sparkline(&s, chart.SparklineOptions{
					Width:  200,
					Height: 60,
					Area:   area,
					Curve:  chart.SparklineLinear,
				})
			}, testkit.WithSize(260, 100), testkit.WithMode(theme.AppearanceLight))
			tt.Frame()
			if err := s.Replace(makeSnap(15)); err != nil {
				t.Fatal(err)
			}
			tt.Advance(16 * time.Millisecond)
			return testing.AllocsPerRun(10, func() {
				tt.Advance(8 * time.Millisecond)
			})
		}
		lineOnly := measure(false)
		withArea := measure(true)
		t.Logf("sparkline mid-motion allocs/frame: lineOnly=%g withArea=%g", lineOnly, withArea)
		if withArea > lineOnly+6 {
			t.Fatalf("sparkline area allocates fresh fill paths per frame: lineOnly=%g withArea=%g", lineOnly, withArea)
		}
	})
}

func TestSparklineNilStateReplaceSafe(t *testing.T) {
	var st *chart.SparklineState
	if err := st.Replace(chart.SparklineSnapshot{
		Points: []chart.SparklinePoint{{ID: "a", Value: 1}},
	}); err != nil {
		t.Fatalf("nil SparklineState.Replace returned unexpected error: %v", err)
	}
}
