package chartcore

import "testing"

func TestPlacePlotNoticeNoObstaclesCentersOrBottoms(t *testing.T) {
	center := PlacePlotNotice(300, 200, 120, 20, 8, nil, false)
	if !center.Clear || center.X != 90 || center.Y != 90 || center.W != 120 || center.H != 20 {
		t.Fatalf("center placement = %+v", center)
	}
	bottom := PlacePlotNotice(300, 200, 120, 20, 8, nil, true)
	if !bottom.Clear || bottom.X != 90 || bottom.Y != 172 {
		t.Fatalf("bottom placement = %+v", bottom)
	}
}

func TestPlacePlotNoticeRejectsOversizedBox(t *testing.T) {
	tooTall := PlacePlotNotice(200, 80, 120, 70, 8, nil, false)
	if tooTall.Clear || tooTall.W != 0 || tooTall.H != 0 {
		t.Fatalf("expected oversized box to fail placement, got %+v", tooTall)
	}
	tooWide := PlacePlotNotice(200, 80, 190, 20, 8, nil, false)
	if tooWide.Clear {
		t.Fatalf("expected overly wide box to fail placement, got %+v", tooWide)
	}
}

func TestPlacePlotNoticeAvoidsCenterRule(t *testing.T) {
	rule := Rect{X: 0, Y: 94, W: 300, H: 12}
	got := PlacePlotNotice(300, 200, 160, 20, 8, []Rect{rule}, false)
	if !got.Clear {
		t.Fatalf("expected obstacle-free placement, got %+v", got)
	}
	box := Rect{X: got.X, Y: got.Y, W: got.W, H: got.H}
	if RectOverlapArea(box, rule) != 0 {
		t.Fatalf("notice %+v overlaps center rule %+v", box, rule)
	}
	if got.Y < 8 || got.Y+got.H > 192 {
		t.Fatalf("notice %+v violates plot padding", box)
	}
}

func TestPlacePlotNoticeAvoidsHorizontalTargets(t *testing.T) {
	// Horizontal bar chart with vertical target ticks around x=210.
	target := Rect{X: 204, Y: 10, W: 12, H: 180}
	got := PlacePlotNotice(300, 200, 140, 20, 8, []Rect{target}, false)
	if !got.Clear {
		t.Fatalf("expected clear placement left of vertical target, got %+v", got)
	}
	box := Rect{X: got.X, Y: got.Y, W: got.W, H: got.H}
	if RectOverlapArea(box, target) != 0 {
		t.Fatalf("notice %+v overlaps target %+v", box, target)
	}
}

func TestPlacePlotNoticeReportsUnclearWhenDense(t *testing.T) {
	var obs []Rect
	for y := float32(0); y < 100; y += 16 {
		obs = append(obs, Rect{X: 0, Y: y, W: 200, H: 12})
	}
	got := PlacePlotNotice(200, 100, 150, 24, 8, obs, false)
	if got.Clear {
		t.Fatalf("expected Clear=false in packed plot, got %+v", got)
	}
}

func TestBarFloatingReadoutRectBottomUpAnchor(t *testing.T) {
	r := BarFloatingReadoutRect(200, 100, BarFloatingPlacement{
		Fits: true, X: 0.5, Y: 0.96, Width: 80, HAlign: AlignStart, VAlign: AlignStart,
	}, 40)
	if r.X != 100 || r.Y < 3.9 || r.Y > 4.1 || r.W != 80 || r.H != 40 {
		t.Fatalf("unexpected readout rect: %+v", r)
	}
}

func TestAppendTrendMarkObstaclesBoundsCountAndCoversPoints(t *testing.T) {
	var st TrendState
	if _, err := st.Replace(TrendSnapshot{
		Points: []TrendPoint{{ID: "a", X: 0}, {ID: "b", X: 1}, {ID: "c", X: 2}},
		Series: []TrendSeries{{ID: "s", Values: []float64{20, 50, 80}}},
	}, false); err != nil {
		t.Fatal(err)
	}
	scale := Linear{Lo: 0, Hi: 100}
	obs := AppendTrendMarkObstacles(nil, &st, nil, scale, CurveLinear, 200, 100, 6)
	if len(obs) == 0 || len(obs) > maxTrendObstacleBuckets {
		t.Fatalf("unexpected obstacle count: %d", len(obs))
	}
	// Middle point (x=100, y=50) must be covered by an obstacle rect.
	mid := Rect{X: 99, Y: 49, W: 2, H: 2}
	covered := false
	for _, ob := range obs {
		if RectOverlapArea(ob, mid) > 0 {
			covered = true
			break
		}
	}
	if !covered {
		t.Fatalf("middle point %+v not covered by obstacles %+v", mid, obs)
	}
}

func TestAppendTrendMarkObstaclesCoversNonlinearStepSegment(t *testing.T) {
	var st TrendState
	if _, err := st.Replace(TrendSnapshot{
		Points: []TrendPoint{{ID: "a", X: 0}, {ID: "b", X: 1}},
		Series: []TrendSeries{{ID: "s", Values: []float64{10, 95}}},
	}, false); err != nil {
		t.Fatal(err)
	}
	scale := Linear{Lo: 0, Hi: 100}
	// Horizontal CurveStepAfter segment stays at y=90% of plotH until x=0.975*plotW.
	probe := Rect{X: 599, Y: 179, W: 2, H: 2}
	for _, curve := range []Curve{CurveStepAfter, CurveStepBefore, CurveStep, CurveMonotone} {
		obs := AppendTrendMarkObstacles(nil, &st, nil, scale, curve, 900, 200, 6)
		covered := false
		for _, ob := range obs {
			if RectOverlapArea(ob, probe) > 0 {
				covered = true
				break
			}
		}
		if !covered {
			t.Errorf("curve %v: horizontal segment probe %+v not covered by %+v", curve, probe, obs)
		}
	}
}
