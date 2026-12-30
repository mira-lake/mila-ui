package chart_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
)

func TestTrendReadoutKeepsPlotCoordinates(t *testing.T) {
	tt, st := thresholdPlot(t, false, &chart.LineChartOptions{
		Thresholds: staticThresholds(chart.LineChartThreshold{Label: "Limit", Value: 85}),
	})
	var offsets [2]float32
	for pass, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft, ui.LeftToRight} {
		tt.SetDirection(dir)
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
		if !ok {
			t.Fatal("missing plot")
		}
		r := plot.Bounds
		for i, x := range []float32{.02, .98} {
			tt.MoveTo(ui.Point{X: r.X + x*r.W, Y: r.Y + r.H/2})
			panel, open := tt.AccessByRole(ui.RoleScroll, "")
			badge, found := tt.Find("Limit · 85")
			b := panel.Bounds
			anchor := r.X + []float32{.025, .975}[i]*r.W
			gap := max(b.X-anchor, anchor-b.X-b.W)
			if gap < 12 || (i == 0 && gap > r.W*.028+1) || math.Abs(float64(b.Y-r.Y-4)) > 1 {
				t.Fatalf("%v at %v: readout %v detached from %v in %v", dir, x, b, anchor, r)
			}
			if !open || !found || b.W <= 0 || b.X < r.X || b.X+b.W > badge.X || badge.X < r.X+r.W/2 {
				t.Fatalf("%v at %v: readout %v or threshold %v misplaced in %v", dir, x, b, badge, r)
			}
			want := [2]string{"a", "c"}[i]
			if st.InspectedID() != want {
				t.Fatalf("%v at %v: selected %q, want %q", dir, x, st.InspectedID(), want)
			}
			if pass == 0 {
				offsets[i] = b.X - r.X
			} else if math.Abs(float64(b.X-r.X-offsets[i])) > 1 {
				t.Fatalf("%v at %v: readout offset %v, want %v", dir, x, b.X-r.X, offsets[i])
			}
		}
	}
}
