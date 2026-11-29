package chart_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	chartui "github.com/mira-lake/mila-ui/ui/chart"
	"math"
	"strings"
	"testing"
	"time"
)

func TestAreaChartNativeSharesAndLegend(t *testing.T) {
	var s chartui.AreaChartState
	data := chartui.AreaChartSnapshot{Points: []chartui.AreaChartPoint{{ID: "day", Label: "Today", X: 0}, {ID: "zero", Label: "Zero day", X: 1}, {ID: "gap", Label: "Missing day", X: 2}}, Series: []chartui.AreaChartSeries{{ID: "a", Label: "A", Values: []float64{10, 0, math.NaN()}}, {ID: "b", Label: "B", Values: []float64{30, 0, 5}}}}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		chartui.AreaChart(c, &s, chartui.AreaChartOptions{LineChartOptions: chartui.LineChartOptions{Label: "Composition", ReduceMotion: true}, Mode: chartui.AreaNormalized})
	}, 640, 450)
	for range 3 {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyHome)
	if s.SelectedID() != "day" || !hasReadoutPair(tt, "A", "10 · 25.0%") || !hasReadoutPair(tt, "B", "30 · 75.0%") || !hasReadoutPair(tt, "合计", "40") {
		t.Fatal("raw values and shares disagree", tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	if !hasReadoutPair(tt, "A", "0 · —") || !hasReadoutPair(tt, "合计", "0") {
		t.Fatal("all-zero day became 100 percent", tt.Texts())
	}
	tt.Key(0, ui.KeyEnd)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Composition")
	if !ok || !strings.Contains(plot.Value, "占比未知") || !hasReadoutPair(tt, "合计", "缺测") {
		t.Fatal("incomplete total presented as known", plot, tt.Texts())
	}
	if err := tt.Click("A"); err != nil {
		t.Fatal(err)
	}
	s.Inspect("gap")
	tt.Frame()
	if !hasReadoutPair(tt, "B", "5 · 100.0%") || !hasReadoutPair(tt, "合计", "5") {
		t.Fatal("legend did not recompute visible composition", tt.Texts())
	}
	s.SetSeriesVisible("b", false)
	tt.Frame()
	if !tt.HasText("所有序列已隐藏") {
		t.Fatal("all-hidden state not explained")
	}
}
func TestAreaChartInvalidCompositionCanRecover(t *testing.T) {
	var s chartui.AreaChartState
	if err := s.Replace(chartui.AreaChartSnapshot{Points: []chartui.AreaChartPoint{{ID: "day", X: 0}}, Series: []chartui.AreaChartSeries{{ID: "bad", Label: "Negative", Values: []float64{-2}}, {ID: "good", Label: "Positive", Values: []float64{4}}}}); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) { chartui.AreaChart(c, &s, chartui.AreaChartOptions{Mode: chartui.AreaNormalized}) }, 640, 450)
	if !tt.HasText("百分比组成须为非负值") {
		t.Fatal("negative composition not rejected")
	}
	if err := tt.Click("Negative"); err != nil {
		t.Fatal(err)
	}
	s.Inspect("day")
	tt.Frame()
	if !hasReadoutPair(tt, "Positive", "4 · 100.0%") || tt.HasText("百分比组成须为非负值") {
		t.Fatal("legend could not recover from invalid visible component", tt.Texts())
	}
}
func TestAreaChartMotionSettlesAndPreservesActivation(t *testing.T) {
	var s chartui.AreaChartState
	data := chartui.AreaChartSnapshot{Points: []chartui.AreaChartPoint{{ID: "a", X: 0}, {ID: "b", X: 1}}, Series: []chartui.AreaChartSeries{{ID: "s", Label: "A", Values: []float64{10, 20}}}}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	reduced := false
	builds := 0
	activated := ""
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		chartui.AreaChart(c, &s, chartui.AreaChartOptions{LineChartOptions: chartui.LineChartOptions{Curve: chart.CurveMonotone, ReduceMotion: reduced, OnActivate: func(id string) { activated = id }}, Gradient: true})
	}, 640, 450)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if tt.FramePending() || builds != before {
		t.Fatal("settled area keeps rebuilding")
	}
	data.Series[0].Values[0] = 30
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	reduced = true
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("reduced motion did not settle")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if activated != "b" {
		t.Fatal("activation did not retain original point ID", activated)
	}
}

func TestAreaChartIntegerTicksTrimDecimalZeroAndStackedReadoutOrder(t *testing.T) {
	// 1. Default Y-axis ticks omit trailing .0 while keeping real decimals,
	// whereas caller-supplied FormatValue output is preserved verbatim.
	t.Run("default-ticks-trim-zero", func(t *testing.T) {
		var s chartui.AreaChartState
		data := chartui.AreaChartSnapshot{
			Points: []chartui.AreaChartPoint{{ID: "0", Label: "T0", X: 0}, {ID: "1", Label: "T1", X: 1}},
			Series: []chartui.AreaChartSeries{{ID: "s", Label: "Luna", Values: []float64{0, 2}}},
		}
		if err := s.Replace(data); err != nil {
			t.Fatal(err)
		}
		tt := ui.NewTester(func(c *ui.Context) {
			chartui.AreaChart(c, &s, chartui.AreaChartOptions{
				LineChartOptions: chartui.LineChartOptions{
					Label:        "Default ticks",
					HideLegend:   true,
					ReduceMotion: true,
					Range:        &chartui.LineChartRange{Min: 0, Max: 2},
				},
			})
		}, 640, 360)
		for _, bad := range []string{"0.0", "1.0", "2.0"} {
			if tt.HasText(bad) {
				t.Fatalf("default integer Y-axis tick retained redundant .0 (%q): %v", bad, tt.Texts())
			}
		}
		if !tt.HasText("0.5") || !tt.HasText("1.5") || !tt.HasText("2") {
			t.Fatalf("expected 0.5, 1.5 and 2 on default axis: %v", tt.Texts())
		}
	})

	t.Run("explicit-format-value-preserved", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			minY   float64
			maxY   float64
			format func(float64) string
			wants  []string
		}{
			{"fixed-2dp", 0, 100, func(v float64) string { return fmt.Sprintf("%.2f", v) }, []string{"0.00", "20.00", "100.00"}},
			{"fixed-2dp-half", 50, 52, func(v float64) string { return fmt.Sprintf("%.2f", v) }, []string{"50.00", "50.50", "52.00"}},
			{"currency", 0, 100, func(v float64) string { return fmt.Sprintf("$%.2f", v) }, []string{"$0.00", "$60.00", "$100.00"}},
			{"percent", 0, 100, func(v float64) string { return fmt.Sprintf("%.1f%%", v) }, []string{"0.0%", "60.0%", "100.0%"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var s chartui.AreaChartState
				if err := s.Replace(chartui.AreaChartSnapshot{
					Points: []chartui.AreaChartPoint{{ID: "0", Label: "T0", X: 0}, {ID: "1", Label: "T1", X: 1}},
					Series: []chartui.AreaChartSeries{{ID: "s", Label: "Luna", Values: []float64{tc.minY, tc.maxY}}},
				}); err != nil {
					t.Fatal(err)
				}
				tt := ui.NewTester(func(c *ui.Context) {
					chartui.AreaChart(c, &s, chartui.AreaChartOptions{
						LineChartOptions: chartui.LineChartOptions{
							Label:        "Custom format",
							HideLegend:   true,
							ReduceMotion: true,
							Range:        &chartui.LineChartRange{Min: tc.minY, Max: tc.maxY},
							FormatValue:  tc.format,
						},
					})
				}, 640, 360)
				for _, want := range tc.wants {
					if !tt.HasText(want) {
						t.Fatalf("explicit FormatValue label %q was altered or missing: %v", want, tt.Texts())
					}
				}
			})
		}
	})

	// 2. Stacked and normalized readouts list series top-to-bottom matching visual stacking order.
	for _, tc := range []struct {
		name string
		mode chartui.AreaChartMode
	}{
		{"stacked", chartui.AreaStacked},
		{"normalized", chartui.AreaNormalized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s chartui.AreaChartState
			data := chartui.AreaChartSnapshot{
				Points: []chartui.AreaChartPoint{{ID: "0", Label: "11/01", X: 0}, {ID: "1", Label: "11/02", X: 1}},
				Series: []chartui.AreaChartSeries{
					{ID: "luna", Label: "Luna", Values: []float64{30, 40}},
					{ID: "astra", Label: "Astra", Values: []float64{40, 50}},
					{ID: "terra", Label: "Terra", Values: []float64{50, 60}},
				},
			}
			if err := s.Replace(data); err != nil {
				t.Fatal(err)
			}
			s.Inspect("0")
			tt := ui.NewTester(func(c *ui.Context) {
				chartui.AreaChart(c, &s, chartui.AreaChartOptions{
					LineChartOptions: chartui.LineChartOptions{
						Label:        "Stacked",
						HideLegend:   true,
						ReduceMotion: true,
					},
					Mode: tc.mode,
				})
			}, 640, 360)
			terra, okT := tt.Find("Terra")
			astra, okA := tt.Find("Astra")
			luna, okL := tt.Find("Luna")
			if !okT || !okA || !okL {
				t.Fatalf("missing stacked readout labels: %v", tt.Texts())
			}
			if !(terra.Y < astra.Y && astra.Y < luna.Y) {
				t.Fatalf("stacked readout not top-to-bottom (Terra < Astra < Luna): terra=%+v astra=%+v luna=%+v", terra, astra, luna)
			}
		})
	}

	// 3. Signed stacks: positive series reverse top-down, negative series follow
	// downward from zero; hidden series stay omitted; horizontal stacked bars keep original order.
	t.Run("signed-and-hidden-stacks", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			series []chartui.AreaChartSeries
			hide   string
			order  []string
		}{
			{
				name: "all-negative",
				series: []chartui.AreaChartSeries{
					{ID: "a", Label: "Alpha", Values: []float64{-2, -4}},
					{ID: "b", Label: "Beta", Values: []float64{-3, -5}},
				},
				order: []string{"Alpha", "Beta"},
			},
			{
				name: "mixed-positive-negative-with-hidden",
				series: []chartui.AreaChartSeries{
					{ID: "a", Label: "NegFirst", Values: []float64{-2, -2}},
					{ID: "b", Label: "PosLow", Values: []float64{10, 10}},
					{ID: "h", Label: "HiddenSeries", Values: []float64{15, 15}},
					{ID: "c", Label: "NegSecond", Values: []float64{-3, -3}},
					{ID: "d", Label: "PosTop", Values: []float64{20, 20}},
				},
				hide:  "h",
				order: []string{"PosTop", "PosLow", "NegFirst", "NegSecond"},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var s chartui.AreaChartState
				if err := s.Replace(chartui.AreaChartSnapshot{
					Points: []chartui.AreaChartPoint{{ID: "0", Label: "T0", X: 0}, {ID: "1", Label: "T1", X: 1}},
					Series: tc.series,
				}); err != nil {
					t.Fatal(err)
				}
				if tc.hide != "" {
					s.SetSeriesVisible(tc.hide, false)
				}
				s.Inspect("0")
				tt := ui.NewTester(func(c *ui.Context) {
					chartui.AreaChart(c, &s, chartui.AreaChartOptions{
						LineChartOptions: chartui.LineChartOptions{Label: "Signed", HideLegend: true, ReduceMotion: true},
						Mode:             chartui.AreaStacked,
					})
				}, 640, 360)
				if tc.hide != "" && tt.HasText("HiddenSeries") {
					t.Fatalf("hidden series leaked into readout: %v", tt.Texts())
				}
				var prevY float32 = -1
				for _, label := range tc.order {
					r, ok := tt.Find(label)
					if !ok {
						t.Fatalf("missing readout row %q: %v", label, tt.Texts())
					}
					if prevY >= 0 && r.Y <= prevY {
						t.Fatalf("row %q (Y=%.1f) not below previous row (Y=%.1f)", label, r.Y, prevY)
					}
					prevY = r.Y
				}
			})
		}
	})

	t.Run("horizontal-stacked-bar-preserves-order", func(t *testing.T) {
		var s chartui.BarChartState
		if err := s.Replace(chartui.BarChartSnapshot{
			Categories: []chartui.BarChartCategory{{ID: "c0", Label: "C0"}, {ID: "c1", Label: "C1"}},
			Series: []chartui.BarChartSeries{
				{ID: "luna", Label: "Luna", Values: []float64{10, 20}},
				{ID: "astra", Label: "Astra", Values: []float64{20, 30}},
				{ID: "terra", Label: "Terra", Values: []float64{30, 40}},
			},
		}); err != nil {
			t.Fatal(err)
		}
		s.Inspect("c0")
		tt := ui.NewTester(func(c *ui.Context) {
			chartui.BarChart(c, &s, chartui.BarChartOptions{
				Label: "Horiz", Mode: chartui.BarStacked, Horizontal: true, HideLegend: true, ReduceMotion: true,
			})
		}, 640, 360)
		luna, okL := tt.Find("Luna")
		astra, okA := tt.Find("Astra")
		terra, okT := tt.Find("Terra")
		if !okL || !okA || !okT {
			t.Fatalf("missing horizontal bar readout labels: %v", tt.Texts())
		}
		if !(luna.Y < astra.Y && astra.Y < terra.Y) {
			t.Fatalf("horizontal bar readout reordered unexpectedly: luna=%+v astra=%+v terra=%+v", luna, astra, terra)
		}
	})
}

func BenchmarkAreaChart36(b *testing.B) {
	var s chartui.AreaChartState
	data := chartui.AreaChartSnapshot{Series: []chartui.AreaChartSeries{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"}}}
	for i := range 36 {
		data.Points = append(data.Points, chartui.AreaChartPoint{ID: fmt.Sprint(i), Label: fmt.Sprint(i), X: float64(i)})
		for k := range data.Series {
			data.Series[k].Values = append(data.Series[k].Values, 30+10*math.Sin(float64(i)*.3+float64(k)))
		}
	}
	if err := s.Replace(data); err != nil {
		b.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		chartui.AreaChart(c, &s, chartui.AreaChartOptions{LineChartOptions: chartui.LineChartOptions{ReduceMotion: true, Curve: chart.CurveMonotone}, Mode: chartui.AreaStacked})
	}, 800, 400)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}
