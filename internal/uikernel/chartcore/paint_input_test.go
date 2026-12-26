package chartcore

import (
	"math"
	"testing"
)

func TestSparklineHighlightTracksMovingBar(t *testing.T) {
	m := SparklineMotionState{From: []TrendPaintPoint{{X: .75, Y: 1}, {X: .25, Y: 1}}, To: []TrendPaintPoint{{X: .25, Y: 1}, {X: .75, Y: 1}}, Raw: []float64{1, 1}, Hi: 1}
	r := Rect{W: 100, H: 100}
	layout := ProjectSparklineBars(nil, &m, r, r, 0, .25)
	if !layout.HasHighlight || layout.HighlightRect.X+layout.HighlightRect.W/2 != 62.5 {
		t.Errorf("highlight left the moving column: %+v", layout.HighlightRect)
	}
}

func TestSparklineBlurAfterHoverAndKeys(t *testing.T) {
	st := NewSparklineSelectState()
	id := func(i int) string { return []string{"a", "b"}[i] }
	sel := -1
	for _, in := range []SparklineSelectInput{{Over: true, Moved: true, BoundsW: 100, BoundsH: 50}, {Over: true, Key: KeyEnd}, {FocusLeft: true, PressCanceled: true}} {
		in.Interactive = true
		sel = StepSparklineSelection(&st, sel, []float32{0, 1}, id, in).Selected
	}
	if sel != -1 {
		t.Fatal("lost focus but retained selection", sel)
	}
}

func TestTrendMotionSkipsPresentationChanges(t *testing.T) {
	var state TrendState
	data := TrendSnapshot{Points: []TrendPoint{{ID: "first"}, {ID: "next", X: 1}}, Series: []TrendSeries{{ID: "metric", Values: []float64{10, 20}}}}
	replace := func() uint64 {
		t.Helper()
		if _, err := state.Replace(data, true); err != nil {
			t.Fatal(err)
		}
		return state.GeometryRev()
	}
	revision := replace()
	data.Series[0].Label = "new label"
	if replace() != revision {
		t.Fatal("label change invalidated geometry")
	}
	data.Series[0].Values[1]++
	if replace() == revision {
		t.Fatal("changed mark retained geometry")
	}
}

func TestPaintedPositionOrder(t *testing.T) {
	if got := nearestPainted([]float32{.8, .2}, float32(math.NaN()), true); got != -1 {
		t.Error("invalid pointer hit", got)
	}
	if got := nearestPainted([]float32{.8, .2, .8}, .8, true); got != 2 {
		t.Fatal("expected last painted point", got)
	}
	if got := nearestPainted([]float32{.8, .2, .6}, .2, true); got != 1 {
		t.Fatal("missed reordered point", got)
	}
}
