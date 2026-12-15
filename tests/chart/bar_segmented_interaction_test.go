package chart_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestBarChartPressCaptureCanceledOnCategoryOrOrientationChange(t *testing.T) {
	var state chart.BarChartState
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "mon", Label: "Mon"},
			{ID: "tue", Label: "Tue"},
		},
		Series: []chart.BarChartSeries{
			{ID: "s", Label: "S", Values: []float64{40, 60}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	var activated []string
	horiz := ui.NewSignal(false)
	tt := newReducedPlotTester(t, func() {
		ui.DynamicOn(horiz.Get, func(h bool) {
			chart.BarChart(&state, chart.BarChartOptions{
				Label:      prop.Str("PressCancel"),
				Height:     200,
				Mode:       chart.BarStacked,
				Horizontal: h,
				Segmented:  true,
				OnActivate: func(id string) { activated = append(activated, id) },
			})
		})
	}, 480, 300)
	tt.Frame()

	monMark, ok := tt.AccessNamed("Mon, S: 40")
	if !ok {
		t.Fatal("missing Mon mark")
	}
	px, py := monMark.Bounds.X+monMark.Bounds.W/2, monMark.Bounds.Y+monMark.Bounds.H/2

	// Press down on Mon, then swap categories before release: release must NOT activate the new category at px.
	tt.Press(ui.Point{X: px, Y: py}, 0)
	tt.Frame()
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "w1", Label: "W1"},
			{ID: "w2", Label: "W2"},
			{ID: "w3", Label: "W3"},
			{ID: "w4", Label: "W4"},
		},
		Series: []chart.BarChartSeries{
			{ID: "s", Label: "S", Values: []float64{30, 50, 40, 20}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Release(ui.Point{X: px, Y: py})
	tt.Frame()
	if len(activated) != 0 {
		t.Fatalf("release after category set change unexpectedly activated %v", activated)
	}

	// Same-layout value refresh while held must still allow click activation.
	w1Mark, ok := tt.AccessNamed("W1, S: 30")
	if !ok {
		t.Fatal("missing W1 mark")
	}
	px, py = w1Mark.Bounds.X+w1Mark.Bounds.W/2, w1Mark.Bounds.Y+w1Mark.Bounds.H/2
	tt.Press(ui.Point{X: px, Y: py}, 0)
	tt.Frame()
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "w1", Label: "W1"},
			{ID: "w2", Label: "W2"},
			{ID: "w3", Label: "W3"},
			{ID: "w4", Label: "W4"},
		},
		Series: []chart.BarChartSeries{
			{ID: "s", Label: "S", Values: []float64{35, 50, 40, 20}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Release(ui.Point{X: px, Y: py})
	tt.Frame()
	if len(activated) != 1 || activated[0] != "w1" {
		t.Fatalf("same-layout value refresh broke click activation: got %v, want [w1]", activated)
	}

	// Orientation flip while held must also cancel activation.
	tt.Press(ui.Point{X: px, Y: py}, 0)
	tt.Frame()
	horiz.Set(true)
	tt.Frame()
	tt.Release(ui.Point{X: px, Y: py})
	tt.Frame()
	if len(activated) != 1 {
		t.Fatalf("release after orientation flip unexpectedly activated %v", activated)
	}
}
