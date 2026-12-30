package chart_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
)

func TestPlotRepeatAfterActivationClearsInspection(t *testing.T) {
	var st chart.LineChartState
	if err := st.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	var hits []string
	outer := 0
	h := newReducedPlotTester(t, func() {
		ui.Column().OnShortcut(0, ui.KeyEnter, func() { outer++ }).Children(func() {
			chart.LineChart(&st, chart.LineChartOptions{HideLegend: true, OnActivate: func(id string) {
				hits = append(hits, id)
				st.Inspect("")
			}})
		})
	}, 520, 380)
	h.Key(0, ui.KeyTab)
	for range 2 {
		h.Key(0, ui.KeyHome)
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
	}
	if outer != 0 || len(hits) != 2 || hits[0] != "a" || hits[1] != "a" {
		t.Fatalf("activations %v, parent submissions %d", hits, outer)
	}
	h.Key(0, ui.KeyEnter)
	if outer != 1 || len(hits) != 2 {
		t.Fatalf("Enter without a target: hits %v, parent submissions %d", hits, outer)
	}
}
