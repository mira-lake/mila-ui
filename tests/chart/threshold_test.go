package chart_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestTrendLongThresholdSettlesBelowPlot(t *testing.T) {
	label := strings.Repeat("Threshold with a wide label ", 13) + "limit"
	builds := 0
	thresholds := []chart.LineChartThreshold{{Label: "Limit", Value: 37}}
	change := ui.NewSignal("")
	o := chart.LineChartOptions{
		Height:     130,
		Thresholds: func() []chart.LineChartThreshold { change.Get(); return thresholds },
		FormatValue: func(value float64) string {
			if value == 37 {
				builds++
			}
			return fmt.Sprintf("%g", value)
		},
	}
	tt, _ := thresholdPlot(t, false, &o)
	thresholds[0].Label = label
	builds = 0
	change.Set(label)
	tt.Frame()
	if builds > 2 {
		t.Fatalf("changing to a wrapping threshold at fixed width took %d builds", builds)
	}
	for _, width := range []int{640, 400, 640} {
		tt.Resize(float32(width), float32(450))
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
		badge, found := tt.Find(label + " · 37")
		if !ok || !found || badge.Y < plot.Bounds.Y+plot.Bounds.H || badge.W <= 0 || badge.W > float32(width) {
			t.Fatalf("width %d: want wrapped key below plot %+v, got %+v", width, plot.Bounds, badge)
		}
		if pending(tt) {
			t.Fatalf("width %d: threshold layout keeps requesting frames", width)
		}
	}
}

func thresholdPlot(t *testing.T, area bool, options *chart.LineChartOptions) (*ui.Tester, *chart.LineChartState) {
	t.Helper()
	var state chart.LineChartState
	data := lineData()
	data.Series[0].Values[2] = 37
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	options.Label = prop.Str("Trend")
	options.HideLegend = true
	options.Range = staticRange(&chart.LineChartRange{Min: 0, Max: 100})
	tt := newReducedPlotTester(t, func() {
		if area {
			chart.AreaChart(&state, chart.AreaChartOptions{LineChartOptions: *options})
		} else {
			chart.LineChart(&state, *options)
		}
	}, 640, 450)
	return tt, &state
}

func TestTrendThresholdPositions(t *testing.T) {
	for _, area := range []bool{false, true} {
		t.Run(fmt.Sprintf("area=%t", area), func(t *testing.T) {
			o := chart.LineChartOptions{Thresholds: staticThresholds(
				chart.LineChartThreshold{Label: "Lower", Value: 50, Color: s.RGB(255, 0, 0)},
				chart.LineChartThreshold{Label: "Floor", Value: 0},
				chart.LineChartThreshold{Label: "Upper", Value: 51, Color: s.RGB(0, 255, 0)},
				chart.LineChartThreshold{Label: "Equal", Value: 50, Color: s.RGB(255, 0, 0)},
				chart.LineChartThreshold{Label: "Next", Value: math.Nextafter(50, 51), Color: s.RGB(255, 0, 0)},
				chart.LineChartThreshold{Label: "Ceiling", Value: 100},
				chart.LineChartThreshold{Label: "Outside", Value: math.Nextafter(100, 101)},
			)}
			tt, _ := thresholdPlot(t, area, &o)
			plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
			if !ok {
				t.Fatal("missing plot")
			}
			r := plot.Bounds
			next := r.Y
			for _, label := range []string{"Ceiling · 100", "Upper · 51", "Next · 50.00000000000001", "Lower · 50", "Equal · 50", "Floor · 0"} {
				b, ok := tt.Find(label)
				if !ok || b.W <= 0 || b.H <= 0 || b.Y < next || b.Y+b.H > r.Y+r.H+.01 || b.X < r.X || b.X+b.W > r.X+r.W+.01 {
					t.Errorf("%q at %+v, want a visible row below %g inside plot %+v", label, b, next, r)
				}
				next = b.Y + b.H
			}
			if tt.HasText("Outside ·") {
				t.Error("out-of-domain threshold has a badge")
			}

			// The two rules are about two pixels apart here. Sample away from
			// the data and badges: displaced labels must never displace the ink.
			img := tt.Image()
			for _, value := range []int{50, 51} {
				wantY := float64(r.Y) + float64(r.H)*(1-float64(value)/100)
				var sum float64
				var hits int
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					for x := int(r.X + r.W*.5); x < int(r.X+r.W*.7); x++ {
						p := img.RGBAAt(x, y)
						dominance := int(p.R) - max(int(p.G), int(p.B))
						if value == 51 {
							dominance = int(p.G) - max(int(p.R), int(p.B))
						}
						if dominance > 75 {
							sum += float64(y) + .5
							hits++
						}
					}
				}
				if hits == 0 || math.Abs(sum/float64(hits)-wantY) > .75 {
					t.Errorf("threshold %d painted at y=%.2f (%d pixels), want %.2f", value, sum/float64(hits), hits, wantY)
				}
			}
		})
	}
}

func TestTrendThresholdRemainsReadableDuringLastPointHover(t *testing.T) {
	for _, area := range []bool{false, true} {
		t.Run(fmt.Sprintf("area=%t", area), func(t *testing.T) {
			thresholds := []chart.LineChartThreshold{{Label: "Limit", Value: 85}}
			change := ui.NewSignal("")
			o := chart.LineChartOptions{Thresholds: func() []chart.LineChartThreshold { change.Get(); return thresholds }}
			tt, state := thresholdPlot(t, area, &o)
			longLabel := strings.Repeat("Forecast threshold ", 8)
			for _, viewport := range []struct {
				width int
				dir   ui.Direction
				label string
				below bool
			}{
				{640, ui.LeftToRight, "Limit", false},
				{640, ui.LeftToRight, longLabel, true},
				{640, ui.LeftToRight, "Limit", false},
				{224, ui.LeftToRight, "Limit", true},
				{224, ui.RightToLeft, longLabel, true},
				{640, ui.RightToLeft, "Limit", false},
			} {
				width := viewport.width
				tt.Resize(float32(width), float32(450))
				tt.SetDirection(viewport.dir)
				thresholds[0].Label = viewport.label
				change.Set(viewport.label)
				tt.Frame()
				plot, _ := tt.AccessByRole(ui.RoleGroup, "Trend")
				r := plot.Bounds
				tt.MoveTo(ui.Point{X: r.X + r.W*.975, Y: r.Y + r.H*.55})
				badge, ok := tt.Find(viewport.label + " · 85")
				panel, open := tt.AccessByRole(ui.RoleScroll, "")
				if !ok || badge.W <= 0 || badge.H <= 0 || !open || state.InspectedID() != "c" || !hasReadoutPair(tt, "Output", "37") {
					t.Fatalf("width %d: last point %q, badge %+v, panel %+v", width, state.InspectedID(), badge, panel)
				}
				p := panel.Bounds
				if badge.X < p.X+p.W && p.X < badge.X+badge.W && badge.Y < p.Y+p.H && p.Y < badge.Y+badge.H {
					t.Errorf("width %d: last-point readout %+v covers threshold %+v", width, p, badge)
				}
				if below := badge.Y >= r.Y+r.H; below != viewport.below || pending(tt) {
					t.Errorf("width %d: badge %+v, want below plot=%t, frame pending=%t", width, badge, viewport.below, pending(tt))
				}
			}
		})
	}
}

func TestTrendThresholdKeyWrapsWhenPlotIsTooShort(t *testing.T) {
	var thresholds []chart.LineChartThreshold
	for i := range 6 {
		thresholds = append(thresholds, chart.LineChartThreshold{Label: fmt.Sprintf("Threshold %d", i), Value: 50})
	}
	o := chart.LineChartOptions{Height: 88, Thresholds: staticThresholds(thresholds...)}
	tt, _ := thresholdPlot(t, false, &o)
	const width = 420
	tt.Resize(float32(width), float32(450))
	tt.Frame()
	check := func() {
		t.Helper()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
		if !ok {
			t.Fatal("missing plot")
		}
		prev := ui.Rect{}
		for i := range thresholds {
			label := fmt.Sprintf("Threshold %d · 50", i)
			b, ok := tt.Find(label)
			if !ok || b.X < 0 || b.W <= 0 || b.H <= 0 || b.X+b.W > width || b.Y < plot.Bounds.Y+plot.Bounds.H {
				t.Fatalf("%q at %+v, want a readable key below %+v", label, b, plot.Bounds)
			}
			if b.Y < prev.Y+prev.H && b.X < prev.X+prev.W {
				t.Fatalf("%q at %+v overlaps preceding badge %+v", label, b, prev)
			}
			prev = b
		}
		if pending(tt) {
			t.Fatal("a settled threshold key still requests frames")
		}
	}
	check()
	tt.Frame()
	check()
}
