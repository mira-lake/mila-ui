package clustercore

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestResolveLayoutAutoQuadrantsAndEdges(t *testing.T) {
	cases := []struct {
		name   string
		anchor Point
		want   Layout
	}{
		{"center defaults to fan up", Point{400, 300}, LayoutFanUp},
		{"bottom right picks corner top left", Point{760, 560}, LayoutCornerTopLeft},
		{"bottom left picks corner top right", Point{40, 560}, LayoutCornerTopRight},
		{"top right picks corner bottom left", Point{760, 40}, LayoutCornerBottomLeft},
		{"top left picks corner bottom right", Point{40, 40}, LayoutCornerBottomRight},
		{"top center flips fan down", Point{400, 40}, LayoutFanDown},
		{"right center fans left", Point{760, 300}, LayoutFanLeft},
		{"left center fans right", Point{40, 300}, LayoutFanRight},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := ResolveLayout(LayoutSpec{
				Requested:     LayoutAuto,
				Count:         3,
				TriggerRadius: 22,
				ItemRadius:    20,
				AnchorCenter:  tc.anchor,
				ViewportW:     800,
				ViewportH:     600,
				EdgeMargin:    12,
			})
			if res.Kind != tc.want {
				t.Fatalf("Kind = %v, want %v", res.Kind, tc.want)
			}
			if len(res.Centers) != 3 {
				t.Fatalf("len(Centers) = %d, want 3", len(res.Centers))
			}
		})
	}
}

func TestResolveLayoutCornerTopLeftRightAngleGeometry(t *testing.T) {
	anchor := Point{740, 540}
	res := ResolveLayout(LayoutSpec{
		Requested:     LayoutCornerTopLeft,
		Count:         3,
		TriggerRadius: 22,
		ItemRadius:    20,
		Orbit:         72,
		Gap:           10,
		AnchorCenter:  anchor,
		ViewportW:     800,
		ViewportH:     600,
		EdgeMargin:    12,
	})
	if res.Kind != LayoutCornerTopLeft {
		t.Fatalf("Kind = %v, want LayoutCornerTopLeft", res.Kind)
	}
	// Item 0 straight up (-90°), item 1 diagonal (-135°), item 2 straight left (-180°).
	if math.Abs(res.Offsets[0].X) > 1e-3 || res.Offsets[0].Y >= -60 {
		t.Errorf("item 0 offset = %+v, want straight up", res.Offsets[0])
	}
	if res.Offsets[1].X >= -40 || res.Offsets[1].Y >= -40 {
		t.Errorf("item 1 offset = %+v, want upper-left diagonal", res.Offsets[1])
	}
	if math.Abs(res.Offsets[2].Y) > 1e-3 || res.Offsets[2].X >= -60 {
		t.Errorf("item 2 offset = %+v, want straight left", res.Offsets[2])
	}
	// Verify pairwise non-overlap across all items and trigger.
	minSep := 2*20.0 + 10.0 - 0.1
	for i := 0; i < len(res.Centers); i++ {
		for j := i + 1; j < len(res.Centers); j++ {
			d := math.Hypot(res.Centers[i].X-res.Centers[j].X, res.Centers[i].Y-res.Centers[j].Y)
			if d < minSep {
				t.Errorf("items %d and %d overlap: dist=%.2f < %.2f", i, j, d, minSep)
			}
		}
	}
}

func TestResolveLayoutFanVisualOrderingAndNonOverlap(t *testing.T) {
	// FanUp left-to-right; FanDown left-to-right; FanLeft top-to-bottom; FanRight top-to-bottom.
	for _, kind := range []Layout{LayoutFanUp, LayoutFanDown, LayoutFanLeft, LayoutFanRight} {
		res := ResolveLayout(LayoutSpec{
			Requested:     kind,
			Count:         5,
			TriggerRadius: 22,
			ItemRadius:    20,
			Gap:           10,
			AnchorCenter:  Point{400, 300},
			ViewportW:     800,
			ViewportH:     600,
		})
		if res.Kind != kind {
			t.Fatalf("%v unexpectedly flipped to %v", kind, res.Kind)
		}
		switch kind {
		case LayoutFanUp, LayoutFanDown:
			if !(res.Offsets[0].X < res.Offsets[2].X && res.Offsets[2].X < res.Offsets[4].X) {
				t.Errorf("%v X order not left-to-right: %+v", kind, res.Offsets)
			}
		case LayoutFanLeft, LayoutFanRight:
			if !(res.Offsets[0].Y < res.Offsets[2].Y && res.Offsets[2].Y < res.Offsets[4].Y) {
				t.Errorf("%v Y order not top-to-bottom: %+v", kind, res.Offsets)
			}
		}
		for i := 0; i < len(res.Centers)-1; i++ {
			d := math.Hypot(res.Centers[i].X-res.Centers[i+1].X, res.Centers[i].Y-res.Centers[i+1].Y)
			if d < 2*20.0+10.0-0.1 {
				t.Errorf("%v adjacent items %d/%d too close: %.2f", kind, i, i+1, d)
			}
		}
	}
}

func TestResolveLayoutLineDownAndFlip(t *testing.T) {
	// Room below -> stays LineDown with equal vertical steps.
	down := ResolveLayout(LayoutSpec{
		Requested:     LayoutLineDown,
		Count:         3,
		TriggerRadius: 18,
		ItemRadius:    16,
		Gap:           10,
		AnchorCenter:  Point{700, 60},
		ViewportW:     800,
		ViewportH:     600,
		EdgeMargin:    12,
	})
	if down.Kind != LayoutLineDown {
		t.Fatalf("Kind = %v, want LayoutLineDown", down.Kind)
	}
	step0 := down.Offsets[0].Y
	step1 := down.Offsets[1].Y - down.Offsets[0].Y
	step2 := down.Offsets[2].Y - down.Offsets[1].Y
	if math.Abs(step0-44) > 1e-3 || math.Abs(step1-42) > 1e-3 || math.Abs(step2-42) > 1e-3 {
		t.Errorf("unexpected vertical steps: %.2f, %.2f, %.2f", step0, step1, step2)
	}

	// Near bottom -> flips cleanly to LineUp.
	flipped := ResolveLayout(LayoutSpec{
		Requested:     LayoutLineDown,
		Count:         3,
		TriggerRadius: 18,
		ItemRadius:    16,
		Gap:           10,
		AnchorCenter:  Point{700, 560},
		ViewportW:     800,
		ViewportH:     600,
		EdgeMargin:    12,
	})
	if flipped.Kind != LayoutLineUp {
		t.Fatalf("near bottom Kind = %v, want LayoutLineUp", flipped.Kind)
	}
	if flipped.Centers[2].Y < 12+16-1e-3 {
		t.Errorf("topmost item clipped: %.2f", flipped.Centers[2].Y)
	}
}

func TestComputeBridgeContinuityAndDegeneracy(t *testing.T) {
	a := Circle{CX: 0, CY: 0, R: 22}
	maxDist := 66.0

	// Concentric -> no bridge.
	if br := ComputeBridge(a, Circle{CX: 0, CY: 0, R: 20}, maxDist, DefaultBridgeSpread, DefaultHandleLenRate); br.Valid {
		t.Error("expected concentric circles to produce no bridge")
	}
	// Fully inside -> no bridge.
	if br := ComputeBridge(a, Circle{CX: 1, CY: 0, R: 20}, maxDist, DefaultBridgeSpread, DefaultHandleLenRate); br.Valid {
		t.Error("expected contained circle to produce no bridge")
	}
	// Beyond maxDist -> no bridge.
	if br := ComputeBridge(a, Circle{CX: maxDist + 1, CY: 0, R: 20}, maxDist, DefaultBridgeSpread, DefaultHandleLenRate); br.Valid {
		t.Error("expected separated circles beyond maxDist to produce no bridge")
	}
	// NaN / invalid -> safe no-op.
	if br := ComputeBridge(Circle{CX: math.NaN(), CY: 0, R: 20}, a, maxDist, DefaultBridgeSpread, DefaultHandleLenRate); br.Valid {
		t.Error("expected NaN input to produce no bridge")
	}

	// Overlapping and stretching distances produce symmetric bridges whose
	// tension decreases monotonically toward zero before snap-off.
	prevTension := 2.0
	for _, dist := range []float64{24, 36, 42, 48, 56, 62, 65} {
		b := Circle{CX: dist, CY: 0, R: 20}
		br := ComputeBridge(a, b, maxDist, DefaultBridgeSpread, DefaultHandleLenRate)
		if !br.Valid {
			t.Fatalf("dist=%.1f expected valid bridge", dist)
		}
		if br.Tension > prevTension+1e-9 {
			t.Errorf("dist=%.1f tension rose from %.4f to %.4f", dist, prevTension, br.Tension)
		}
		prevTension = br.Tension
		// Symmetry across X axis: P1A.Y == -P1B.Y and P2A.Y == -P2B.Y.
		if math.Abs(br.P1A.Y+br.P1B.Y) > 1e-6 || math.Abs(br.P2A.Y+br.P2B.Y) > 1e-6 {
			t.Errorf("dist=%.1f asymmetric bridge endpoints: %+v", dist, br)
		}
		// Endpoints lie strictly on their host circles.
		r1Err := math.Abs(math.Hypot(br.P1A.X-a.CX, br.P1A.Y-a.CY) - a.R)
		r2Err := math.Abs(math.Hypot(br.P2A.X-b.CX, br.P2A.Y-b.CY) - b.R)
		if r1Err > 1e-6 || r2Err > 1e-6 {
			t.Errorf("dist=%.1f endpoints off circle: r1Err=%g r2Err=%g", dist, r1Err, r2Err)
		}
	}
	if prevTension > 0.05 {
		t.Errorf("tension near snap-off should approach zero, got %.4f", prevTension)
	}
}

func TestBridgePairsLineChainVsFan(t *testing.T) {
	trigger := Circle{CX: 0, CY: 0, R: 20}
	lineItems := []Circle{
		{CX: 0, CY: 36, R: 18},
		{CX: 0, CY: 72, R: 18},
		{CX: 0, CY: 108, R: 18},
	}
	bridges := BridgePairsInto(nil, trigger, lineItems, Circle{}, nil, true, 56)
	if len(bridges) != 3 {
		t.Fatalf("line chain bridges = %d, want 3 (trigger->0->1->2)", len(bridges))
	}

	fanItems := []Circle{
		{CX: -32, CY: -28, R: 18},
		{CX: 0, CY: -42, R: 18},
		{CX: 32, CY: -28, R: 18},
	}
	fanBridges := BridgePairsInto(nil, trigger, fanItems, Circle{}, nil, false, 56)
	if len(fanBridges) < 3 {
		t.Fatalf("fan bridges = %d, want >= 3", len(fanBridges))
	}
}

func TestClusterMotionStaggerReversalAndExactSettle(t *testing.T) {
	var m ClusterMotion
	ids := []string{"a", "b", "c"}
	m.SyncIDs(false, ids, false)
	if m.Active() || m.Animating() {
		t.Fatal("initial closed state should be settled and inactive")
	}

	// Open with stagger: item 0 should lead item 2 early in flight.
	m.SyncIDs(true, ids, false)
	for range 4 {
		m.Step(1.0 / 60.0)
	}
	if !(m.Items[0].Value > m.Items[1].Value && m.Items[1].Value > m.Items[2].Value) {
		t.Errorf("expected staggered opening order, got [%.3f, %.3f, %.3f]",
			m.Items[0].Value, m.Items[1].Value, m.Items[2].Value)
	}

	// Mid-flight reversal preserves continuous motion without snapping.
	before := m.Items[0].Value
	m.SyncIDs(false, ids, false)
	if math.Abs(m.Items[0].Value-before) > 1e-9 {
		t.Errorf("mid-flight reversal jumped value from %.3f to %.3f", before, m.Items[0].Value)
	}

	// Stepping to convergence must settle strictly to 0 and become inactive.
	settled := false
	for range 180 {
		if !m.Step(1.0 / 60.0) {
			settled = true
			break
		}
	}
	if !settled || m.Animating() || m.Active() {
		t.Fatalf("expected motion to settle cleanly: settled=%v anim=%v active=%v", settled, m.Animating(), m.Active())
	}
	for i, tr := range m.Items {
		if tr.Value != 0 || tr.Velocity != 0 {
			t.Errorf("item %d did not settle to 0: val=%g vel=%g", i, tr.Value, tr.Velocity)
		}
	}

	// Instant snap settles immediately for ReduceMotion.
	m.SyncIDs(true, ids, true)
	if m.Animating() || m.Trigger.Value != 1 || m.Items[2].Value != 1 {
		t.Fatalf("instant snap failed: anim=%v trig=%g item2=%g", m.Animating(), m.Trigger.Value, m.Items[2].Value)
	}
}

func TestPointNearClusterBridgeCorridor(t *testing.T) {
	trigger := Circle{CX: 100, CY: 100, R: 22}
	items := []Circle{
		{CX: 100, CY: 32, R: 20},
		{CX: 32, CY: 100, R: 20},
	}
	// Midpoint of gap between trigger (100,100) and top item (100,32) is (100,66).
	if !PointNearCluster(100, 66, trigger, items, false, 8) {
		t.Error("expected bridge corridor midpoint to count as inside hover zone")
	}
	if PointNearCluster(240, 240, trigger, items, false, 8) {
		t.Error("expected distant point to be outside hover zone")
	}
}

func TestResolveLayoutTightViewportReflowPreventsStacking(t *testing.T) {
	anchor := Point{160, 120}
	res := ResolveLayout(LayoutSpec{
		Requested:     LayoutLineDown,
		Count:         6,
		TriggerRadius: 22,
		ItemRadius:    20,
		Gap:           10,
		AnchorCenter:  anchor,
		ViewportW:     320,
		ViewportH:     240,
		EdgeMargin:    12,
	})
	if len(res.Centers) != 6 {
		t.Fatalf("len(Centers) = %d, want 6", len(res.Centers))
	}
	// Every circle must stay within viewport margins and never stack onto
	// another item or onto the trigger.
	for i, c := range res.Centers {
		if c.X < 12+20-0.5 || c.X > 320-12-20+0.5 || c.Y < 12+20-0.5 || c.Y > 240-12-20+0.5 {
			t.Errorf("item %d out of bounds: %+v", i, c)
		}
		if d := math.Hypot(c.X-anchor.X, c.Y-anchor.Y); d < 22+20-0.5 {
			t.Errorf("item %d overlaps trigger: dist=%.2f", i, d)
		}
		for j := i + 1; j < len(res.Centers); j++ {
			d := math.Hypot(c.X-res.Centers[j].X, c.Y-res.Centers[j].Y)
			if d < 2*20-0.5 {
				t.Errorf("items %d and %d overlap at %+v / %+v (dist=%.2f)", i, j, c, res.Centers[j], d)
			}
		}
	}
}

func TestClusterMotionPreservesTracksByStableID(t *testing.T) {
	var m ClusterMotion
	m.SyncIDs(false, []string{"a", "b", "c"}, false)
	m.SyncIDs(true, []string{"a", "b", "c"}, false)
	for range 4 {
		m.Step(1.0 / 60.0)
	}
	aVal := m.Items[0].Value
	bVal := m.Items[1].Value
	cVal := m.Items[2].Value
	if !(aVal > bVal && bVal > cVal) {
		t.Fatalf("expected distinct mid-flight values, got a=%.3f b=%.3f c=%.3f", aVal, bVal, cVal)
	}

	// Swap a and c and prepend a new item x mid-flight.
	m.SyncIDs(true, []string{"x", "c", "b", "a"}, false)
	if math.Abs(m.Items[1].Value-cVal) > 1e-9 || math.Abs(m.Items[2].Value-bVal) > 1e-9 || math.Abs(m.Items[3].Value-aVal) > 1e-9 {
		t.Fatalf("reordering swapped spring tracks: got [%.3f %.3f %.3f %.3f], want c=%.3f b=%.3f a=%.3f",
			m.Items[0].Value, m.Items[1].Value, m.Items[2].Value, m.Items[3].Value, cVal, bVal, aVal)
	}
}

func TestBridgePairsIntoReusesBackingStorage(t *testing.T) {
	trigger := Circle{CX: 0, CY: 0, R: 20}
	items := []Circle{{CX: 0, CY: 36, R: 18}, {CX: 0, CY: 72, R: 18}}
	buf := make([]Bridge, 0, 8)
	out := BridgePairsInto(buf, trigger, items, Circle{}, nil, true, 56)
	if len(out) != 2 || cap(out) != 8 {
		t.Fatalf("BridgePairsInto len=%d cap=%d, want len=2 cap=8", len(out), cap(out))
	}
}

func BenchmarkResolveLayout4KBottomRightReflow(b *testing.B) {
	spec := LayoutSpec{
		Requested:     LayoutFanUp,
		Count:         5,
		TriggerRadius: 22,
		ItemRadius:    20,
		Gap:           10,
		AnchorCenter:  Point{X: 3800, Y: 2120},
		ViewportW:     3840,
		ViewportH:     2160,
		EdgeMargin:    12,
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = ResolveLayout(spec)
	}
}

// referenceReflowInsertionSort mirrors the original insertion-sort reflow order
// on the primary anchor-aligned grid so changes to candidate sorting remain
// coordinate-identical whenever the primary grid has enough safe cells.
func referenceReflowInsertionSort(kind Layout, n int, r0, r1, gap float64, anchor Point, vw, vh, margin float64) ([]Point, int) {
	step := 2*r1 + gap
	loX, hiX := axisRange(vw, r1, margin)
	loY, hiY := axisRange(vh, r1, margin)
	type slot struct {
		pt    Point
		score float64
	}
	cols := max(1, int(math.Floor((hiX-loX)/step))+1)
	rows := max(1, int(math.Floor((hiY-loY)/step))+1)
	gridW := float64(cols-1) * step
	gridH := float64(rows-1) * step
	originX := clamp(anchor.X-math.Round((anchor.X-loX)/step)*step, loX, math.Max(loX, hiX-gridW))
	originY := clamp(anchor.Y-math.Round((anchor.Y-loY)/step)*step, loY, math.Max(loY, hiY-gridH))
	prefX, prefY := layoutPreferredDir(kind)
	minTrig := r0 + r1 + gap*0.5
	trigClear := minTrig * (1 - 1e-9)

	var candidates []slot
	for row := range rows {
		y := originY + float64(row)*step
		if y > hiY+max(1e-6, step*1e-6) {
			continue
		}
		y = clamp(y, loY, hiY)
		for col := range cols {
			x := originX + float64(col)*step
			if x > hiX+max(1e-6, step*1e-6) {
				continue
			}
			x = clamp(x, loX, hiX)
			dx, dy := x-anchor.X, y-anchor.Y
			dist := math.Hypot(dx, dy)
			if dist < trigClear {
				continue
			}
			alignPenalty := 0.0
			if dist > 1e-3 {
				dot := (dx*prefX + dy*prefY) / dist
				alignPenalty = (1.0 - dot) * step * 0.85
			}
			candidates = append(candidates, slot{pt: Point{X: x, Y: y}, score: dist + alignPenalty})
		}
	}
	for i := 1; i < len(candidates); i++ {
		cur := candidates[i]
		j := i - 1
		for j >= 0 && candidates[j].score > cur.score {
			candidates[j+1] = candidates[j]
			j--
		}
		candidates[j+1] = cur
	}

	safeCount := len(candidates)
	out := make([]Point, 0, min(n, safeCount))
	for _, s := range candidates {
		if len(out) == n {
			break
		}
		out = append(out, s.pt)
	}
	orderReflowedPoints(kind, out)
	return out, safeCount
}

func TestReflowGridMatchesReferenceAcrossEdgeAndRandomCases(t *testing.T) {
	type reflowCase struct {
		name   string
		kind   Layout
		n      int
		r0, r1 float64
		gap    float64
		anchor Point
		vw, vh float64
		margin float64
	}
	cases := []reflowCase{
		{"top-left corner", LayoutFanUp, 6, 22, 20, 10, Point{10, 10}, 400, 300, 12},
		{"top-right corner", LayoutFanUp, 6, 22, 20, 10, Point{390, 10}, 400, 300, 12},
		{"bottom-left corner", LayoutFanDown, 6, 22, 20, 10, Point{10, 290}, 400, 300, 12},
		{"bottom-right 4k", LayoutFanUp, 5, 22, 20, 10, Point{3800, 2120}, 3840, 2160, 12},
		{"offscreen negative", LayoutLineRight, 8, 22, 20, 10, Point{-240, -180}, 600, 400, 12},
		{"offscreen positive", LayoutLineLeft, 8, 22, 20, 10, Point{1400, 900}, 600, 400, 12},
		{"single row", LayoutLineUp, 5, 20, 18, 8, Point{200, 32}, 500, 64, 12},
		{"single column", LayoutLineRight, 5, 20, 18, 8, Point{32, 200}, 64, 500, 12},
		{"insufficient cells", LayoutFanUp, 12, 22, 20, 10, Point{60, 60}, 120, 120, 12},
		{"tiny degenerate viewport", LayoutCornerTopLeft, 4, 22, 20, 10, Point{20, 20}, 40, 40, 12},
		{"symmetric tie-break", LayoutFanUp, 6, 22, 20, 10, Point{200, 150}, 400, 300, 12},
		{"subpixel reading order", LayoutFanUp, 9, .25, .2, .2, Point{2.2, 2.2}, 4.4, 4.4, .1},
	}

	rng := rand.New(rand.NewPCG(42, 99))
	kinds := []Layout{
		LayoutFanUp, LayoutFanDown, LayoutFanLeft, LayoutFanRight,
		LayoutCornerTopLeft, LayoutCornerTopRight, LayoutCornerBottomLeft, LayoutCornerBottomRight,
		LayoutLineUp, LayoutLineDown, LayoutLineLeft, LayoutLineRight,
	}
	for range 120 {
		vw := 40 + rng.Float64()*1200
		vh := 40 + rng.Float64()*900
		cases = append(cases, reflowCase{
			name:   "random",
			kind:   kinds[rng.IntN(len(kinds))],
			n:      1 + rng.IntN(12),
			r0:     14 + rng.Float64()*16,
			r1:     12 + rng.Float64()*14,
			gap:    4 + rng.Float64()*12,
			anchor: Point{X: -100 + rng.Float64()*(vw+200), Y: -100 + rng.Float64()*(vh+200)},
			vw:     vw,
			vh:     vh,
			margin: rng.Float64() * 20,
		})
	}

	for idx, tc := range cases {
		got, placed := reflowGridInViewport(tc.kind, tc.n, tc.r0, tc.r1, tc.gap, tc.anchor, tc.vw, tc.vh, tc.margin)
		if len(got) != tc.n {
			t.Fatalf("case %d (%s): len=%d, want %d", idx, tc.name, len(got), tc.n)
		}
		if placed < 0 || placed > tc.n {
			t.Fatalf("case %d (%s): invalid placed=%d for n=%d", idx, tc.name, placed, tc.n)
		}
		// Every placed point must stay inside legal bounds and clear the trigger
		// and all other placed points.
		loX, hiX := axisRange(tc.vw, tc.r1, tc.margin)
		loY, hiY := axisRange(tc.vh, tc.r1, tc.margin)
		minTrig := (tc.r0 + tc.r1 + tc.gap*0.5) * (1 - 1e-6)
		minItem := (2*tc.r1 + tc.gap) * (1 - 1e-6)
		for i := range placed {
			c := got[i]
			if c.X < loX-1e-6 || c.X > hiX+1e-6 || c.Y < loY-1e-6 || c.Y > hiY+1e-6 {
				t.Fatalf("case %d (%s) placed[%d]=%+v outside [%g..%g, %g..%g]", idx, tc.name, i, c, loX, hiX, loY, hiY)
			}
			if d := math.Hypot(c.X-tc.anchor.X, c.Y-tc.anchor.Y); d < minTrig {
				t.Fatalf("case %d (%s) placed[%d] crowds trigger: dist=%g < %g", idx, tc.name, i, d, minTrig)
			}
			for j := i + 1; j < placed; j++ {
				if d := math.Hypot(c.X-got[j].X, c.Y-got[j].Y); d < minItem {
					t.Fatalf("case %d (%s) placed[%d]/[%d] overlap: dist=%g < %g", idx, tc.name, i, j, d, minItem)
				}
			}
		}

		// Whenever the primary anchor-aligned grid already holds n safe cells,
		// coordinate order must remain identical to the insertion-sort reference.
		want, safeCount := referenceReflowInsertionSort(tc.kind, tc.n, tc.r0, tc.r1, tc.gap, tc.anchor, tc.vw, tc.vh, tc.margin)
		if safeCount >= tc.n {
			if placed != tc.n {
				t.Fatalf("case %d (%s): placed=%d, want %d", idx, tc.name, placed, tc.n)
			}
			for i := range got {
				if got[i] != want[i] {
					t.Fatalf("case %d (%s) idx=%d: got=%+v want=%+v", idx, tc.name, i, got[i], want[i])
				}
			}
		}
	}
}

func TestSpringTrackNonFiniteParamsFallBackAndSettle(t *testing.T) {
	badValues := []float64{math.NaN(), math.Inf(1), math.Inf(-1), 0, -10}
	badParams := []SpringParams{
		{Stiffness: math.NaN(), Damping: 20, Precision: 0.001},
		{Stiffness: math.Inf(1), Damping: 20, Precision: 0.001},
		{Stiffness: 300, Damping: math.NaN(), Precision: 0.001},
		{Stiffness: 300, Damping: math.Inf(1), Precision: 0.001},
		{Stiffness: 300, Damping: 20, Precision: math.NaN()},
		{Stiffness: 300, Damping: 20, Precision: math.Inf(1)},
		{Stiffness: math.NaN(), Damping: math.Inf(-1), Precision: math.NaN()},
	}
	for _, v := range badValues {
		badParams = append(badParams, SpringParams{Stiffness: v, Damping: v, Precision: v})
	}

	assertSettles := func(t *testing.T, label string, tr *SpringTrack) {
		t.Helper()
		settled := false
		for step := range 240 {
			moving := tr.Step(1.0 / 60.0)
			if !isFinite(tr.Value) || !isFinite(tr.Velocity) {
				t.Fatalf("%s step %d produced non-finite state: val=%v vel=%v", label, step, tr.Value, tr.Velocity)
			}
			if !moving {
				settled = true
				break
			}
		}
		if !settled || tr.Moving || tr.Value != tr.Target || tr.Velocity != 0 {
			t.Fatalf("%s did not settle cleanly: settled=%v moving=%v val=%v vel=%v target=%v",
				label, settled, tr.Moving, tr.Value, tr.Velocity, tr.Target)
		}
	}

	for i, p := range badParams {
		var viaSetTarget SpringTrack
		viaSetTarget.SetTarget(1, 0, p)
		assertSettles(t, "SetTarget", &viaSetTarget)

		var directMutate SpringTrack
		directMutate.SetTarget(1, 0, openItemSpring())
		directMutate.Params = p
		assertSettles(t, "directParams", &directMutate)
		_ = i
	}
}

func TestGridExtremeViewport(t *testing.T) {
	for _, height := range []float64{1e9, 2e-4} {
		got, placed := reflowGridInViewport(LayoutLineRight, 64, 1e-4, 1e-4, 0, Point{5e8, height / 2}, 1e9, height, 0)
		if placed != 64 {
			t.Fatalf("placed=%d, want 64", placed)
		}
		seen := map[Point]bool{}
		for _, p := range got {
			if !isFinite(p.X) || !isFinite(p.Y) || p.X < 0 || p.X > 1e9 || p.Y < 0 || p.Y > height || seen[p] {
				t.Fatalf("invalid or duplicate point %+v", p)
			}
			seen[p] = true
		}
		if len(seen) != 64 {
			t.Fatalf("got %d grid points", len(seen))
		}
	}
}

func TestClusterMotionAnimatesItemsAddedOnOpen(t *testing.T) {
	var m ClusterMotion
	m.SyncIDs(false, nil, false)
	m.SyncIDs(true, []string{"a", "b", "c"}, false)
	if !m.Animating() {
		t.Fatal("expected motion to animate when opening with newly added items")
	}
	for i, tr := range m.Items {
		if tr.Value != 0 {
			t.Fatalf("item %d snapped to %v on open frame, want 0", i, tr.Value)
		}
	}
	for range 4 {
		m.Step(1.0 / 60.0)
	}
	if !(m.Items[0].Value > m.Items[1].Value && m.Items[1].Value > m.Items[2].Value && m.Items[0].Value > 0 && m.Items[0].Value < 1) {
		t.Fatalf("expected staggered opening progress, got [%.3f, %.3f, %.3f]",
			m.Items[0].Value, m.Items[1].Value, m.Items[2].Value)
	}

	// Duplicate non-empty IDs must retain distinct tracks by occurrence rather than overwriting.
	var dup ClusterMotion
	dup.SyncIDs(false, []string{"dup", "dup"}, false)
	dup.SyncIDs(true, []string{"dup", "dup"}, false)
	for range 4 {
		dup.Step(1.0 / 60.0)
	}
	firstVal, secondVal := dup.Items[0].Value, dup.Items[1].Value
	if !(firstVal > secondVal) {
		t.Fatalf("expected staggered duplicate IDs, got [%.3f, %.3f]", firstVal, secondVal)
	}
	dup.SyncIDs(true, []string{"dup", "dup", "extra"}, false)
	if math.Abs(dup.Items[0].Value-firstVal) > 1e-9 || math.Abs(dup.Items[1].Value-secondVal) > 1e-9 {
		t.Fatalf("duplicate ID tracks collapsed: got [%.3f, %.3f], want [%.3f, %.3f]",
			dup.Items[0].Value, dup.Items[1].Value, firstVal, secondVal)
	}
}

func TestSnapIDsClearsShrunkTail(t *testing.T) {
	var m ClusterMotion
	m.SnapIDs(true, []string{"alpha", "beta", "gamma", "delta"})
	m.SnapIDs(false, []string{"alpha"})
	full := m.ItemIDs[:cap(m.ItemIDs)]
	for i := len(m.ItemIDs); i < len(full); i++ {
		if full[i] != "" {
			t.Fatalf("SnapIDs tail[%d] retained string %q", i, full[i])
		}
	}
}

func TestSnapIDsSupportsOverlappingSubslice(t *testing.T) {
	var m ClusterMotion
	m.SnapIDs(true, []string{"a", "b", "c"})
	m.SnapIDs(true, m.ItemIDs[1:])
	want := []string{"b", "c"}
	if !slices.Equal(m.ItemIDs, want) {
		t.Fatalf("ItemIDs = %q, want %q", m.ItemIDs, want)
	}
	full := m.ItemIDs[:cap(m.ItemIDs)]
	for i := len(m.ItemIDs); i < len(full); i++ {
		if full[i] != "" {
			t.Fatalf("tail[%d] retained %q", i, full[i])
		}
	}
}

func TestResolveLayoutTightSquareDistributesGridAroundTrigger(t *testing.T) {
	anchor := Point{X: 80, Y: 80}
	spec := LayoutSpec{
		Requested:     LayoutAuto,
		Count:         4,
		TriggerRadius: 22,
		ItemRadius:    20,
		Gap:           10,
		AnchorCenter:  anchor,
		ViewportW:     160,
		ViewportH:     160,
		EdgeMargin:    12,
	}
	res := ResolveLayout(spec)
	if len(res.Centers) != 4 {
		t.Fatalf("len(Centers) = %d, want 4", len(res.Centers))
	}
	minTrig := spec.TriggerRadius + spec.ItemRadius + spec.Gap*0.5 - 1e-6
	minItem := 2*spec.ItemRadius + spec.Gap - 1e-6
	for i, c := range res.Centers {
		if c.X < spec.EdgeMargin+spec.ItemRadius-1e-6 || c.X > spec.ViewportW-spec.EdgeMargin-spec.ItemRadius+1e-6 ||
			c.Y < spec.EdgeMargin+spec.ItemRadius-1e-6 || c.Y > spec.ViewportH-spec.EdgeMargin-spec.ItemRadius+1e-6 {
			t.Errorf("item %d out of margin bounds: %+v", i, c)
		}
		if d := math.Hypot(c.X-anchor.X, c.Y-anchor.Y); d < minTrig {
			t.Errorf("item %d crowds or overlaps trigger: center=%+v dist=%.2f < %.2f", i, c, d, minTrig)
		}
		for j := i + 1; j < len(res.Centers); j++ {
			if d := math.Hypot(c.X-res.Centers[j].X, c.Y-res.Centers[j].Y); d < minItem {
				t.Errorf("items %d and %d too close: dist=%.2f < %.2f", i, j, d, minItem)
			}
		}
	}
}

func TestResolveLayoutSingleAxisNarrowStaysInViewport(t *testing.T) {
	cases := []struct {
		name      string
		requested Layout
		anchor    Point
		vw, vh    float64
	}{
		{"narrow-width-line-right", LayoutLineRight, Point{X: 30, Y: 250}, 60, 500},
		{"narrow-width-line-left", LayoutLineLeft, Point{X: 30, Y: 250}, 60, 500},
		{"narrow-height-line-down", LayoutLineDown, Point{X: 250, Y: 30}, 500, 60},
		{"narrow-height-line-up", LayoutLineUp, Point{X: 250, Y: 30}, 500, 60},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec := LayoutSpec{
				Requested:     tc.requested,
				Count:         3,
				TriggerRadius: 22,
				ItemRadius:    20,
				Gap:           10,
				AnchorCenter:  tc.anchor,
				ViewportW:     tc.vw,
				ViewportH:     tc.vh,
				EdgeMargin:    12,
			}
			res := ResolveLayout(spec)
			if len(res.Centers) != 3 {
				t.Fatalf("len(Centers) = %d, want 3", len(res.Centers))
			}
			minTrig := spec.TriggerRadius + spec.ItemRadius + spec.Gap*0.5 - 1e-6
			minItem := 2*spec.ItemRadius + spec.Gap - 1e-6
			for i, c := range res.Centers {
				if c.X-spec.ItemRadius < -1e-6 || c.X+spec.ItemRadius > tc.vw+1e-6 ||
					c.Y-spec.ItemRadius < -1e-6 || c.Y+spec.ItemRadius > tc.vh+1e-6 {
					t.Errorf("item %d extends outside viewport [0..%.0f, 0..%.0f]: center=%+v", i, tc.vw, tc.vh, c)
				}
				if d := math.Hypot(c.X-tc.anchor.X, c.Y-tc.anchor.Y); d < minTrig {
					t.Errorf("item %d too close to trigger: dist=%.2f < %.2f", i, d, minTrig)
				}
				for j := i + 1; j < len(res.Centers); j++ {
					if d := math.Hypot(c.X-res.Centers[j].X, c.Y-res.Centers[j].Y); d < minItem {
						t.Errorf("items %d and %d too close: dist=%.2f < %.2f", i, j, d, minItem)
					}
				}
			}
		})
	}
}

func TestResolveLayoutClampedLinePreservesDeclaredGap(t *testing.T) {
	spec := LayoutSpec{
		Requested:     LayoutLineDown,
		Count:         2,
		TriggerRadius: 22,
		ItemRadius:    20,
		Gap:           10,
		AnchorCenter:  Point{X: 250, Y: 130},
		ViewportW:     500,
		ViewportH:     260,
		EdgeMargin:    12,
	}
	res := ResolveLayout(spec)
	minItem := 2*spec.ItemRadius + spec.Gap - 1e-6
	d := math.Hypot(res.Centers[1].X-res.Centers[0].X, res.Centers[1].Y-res.Centers[0].Y)
	if d < minItem {
		t.Fatalf("clamped items gap violated: centers=%+v dist=%.2f < %.2f", res.Centers, d, minItem)
	}
}

func TestComputeBridgeArcsStayInDistinctHalfPlanes(t *testing.T) {
	cubicPoint := func(p0, p1, p2, p3 Point, t float64) Point {
		u := 1 - t
		b0 := u * u * u
		b1 := 3 * u * u * t
		b2 := 3 * u * t * t
		b3 := t * t * t
		return Point{
			X: b0*p0.X + b1*p1.X + b2*p2.X + b3*p3.X,
			Y: b0*p0.Y + b1*p1.Y + b2*p2.Y + b3*p3.Y,
		}
	}

	type radiiCase struct {
		name   string
		r1, r2 float64
		maxD   float64
	}
	cases := []radiiCase{
		{"equal-thin-filament", 20, 20, 69.7607027406334 * 0.88 * 0.88},
		{"equal-default", 20, 20, 54.7008},
		{"trigger-to-item", 22, 20, 62.16},
		{"large-to-small", 32, 16, 71.04},
		{"small-to-large", 16, 32, 71.04},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := Circle{CX: 0, CY: 0, R: tc.r1}
			start := math.Abs(tc.r1-tc.r2) + 0.5
			for step := range 80 {
				frac := float64(step) / 80.0
				d := start + (tc.maxD-start)*frac
				b := Circle{CX: d, CY: 0, R: tc.r2}
				br := ComputeBridge(a, b, tc.maxD, DefaultBridgeSpread, DefaultHandleLenRate)
				if !br.Valid {
					continue
				}
				for s := 0; s <= 20; s++ {
					u := float64(s) / 20.0
					pa := cubicPoint(br.P1A, br.H1A, br.H2A, br.P2A, u)
					pb := cubicPoint(br.P1B, br.H1B, br.H2B, br.P2B, u)
					if pa.Y <= 0 {
						t.Fatalf("d=%.4f t=%.2f A-side crossed centerline: y=%.6f (P1A=%+v H1A=%+v H2A=%+v P2A=%+v)",
							d, u, pa.Y, br.P1A, br.H1A, br.H2A, br.P2A)
					}
					if pb.Y >= 0 {
						t.Fatalf("d=%.4f t=%.2f B-side crossed centerline: y=%.6f (P1B=%+v H1B=%+v H2B=%+v P2B=%+v)",
							d, u, pb.Y, br.P1B, br.H1B, br.H2B, br.P2B)
					}
				}
			}
		})
	}
}

func TestResolveLayoutLargeCountMaintainsAdjacentChord(t *testing.T) {
	cases := []struct {
		name  string
		kind  Layout
		count int
	}{
		{"corner-8000", LayoutCornerTopLeft, 8000},
		{"fan-15000", LayoutFanUp, 15000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec := LayoutSpec{
				Requested:     tc.kind,
				Count:         tc.count,
				TriggerRadius: 22,
				ItemRadius:    20,
				Gap:           10,
			}
			res := ResolveLayout(spec)
			if len(res.Centers) != tc.count {
				t.Fatalf("len(Centers) = %d, want %d", len(res.Centers), tc.count)
			}
			chord := math.Hypot(res.Centers[1].X-res.Centers[0].X, res.Centers[1].Y-res.Centers[0].Y)
			want := 2*spec.ItemRadius + spec.Gap
			if chord < want-1e-3 {
				t.Fatalf("adjacent chord = %.6f < %.2f (orbit=%.4f)", chord, want, res.Orbit)
			}
		})
	}
}

func TestSpringTrackExtremeFiniteParamsSettleFinitely(t *testing.T) {
	extreme := []SpringParams{
		{Stiffness: 340, Damping: 1e160, Precision: 0.0015},
		{Stiffness: 1e200, Damping: 23.5, Precision: 0.0015},
		{Stiffness: math.MaxFloat64, Damping: math.MaxFloat64, Precision: 0.0015},
	}
	for i, p := range extreme {
		var tr SpringTrack
		tr.SetTarget(1, 0, p)
		settled := false
		for step := range 240 {
			moving := tr.Step(1.0 / 60.0)
			if !isFinite(tr.Value) || !isFinite(tr.Velocity) {
				t.Fatalf("case %d step %d non-finite: val=%v vel=%v", i, step, tr.Value, tr.Velocity)
			}
			if !moving {
				settled = true
				break
			}
		}
		if !settled || tr.Moving || tr.Value != tr.Target || tr.Velocity != 0 {
			t.Fatalf("case %d did not settle: settled=%v moving=%v val=%v vel=%v", i, settled, tr.Moving, tr.Value, tr.Velocity)
		}
	}
}

func TestResolveLayoutExtremeFiniteRadiiStayFinite(t *testing.T) {
	res := ResolveLayout(LayoutSpec{
		Requested:     LayoutLineDown,
		Count:         2,
		TriggerRadius: math.MaxFloat64,
		ItemRadius:    math.MaxFloat64,
		Gap:           10,
	})
	if !isFinite(res.Orbit) {
		t.Fatalf("Orbit = %v, want finite", res.Orbit)
	}
	for i, c := range res.Centers {
		if !isFinite(c.X) || !isFinite(c.Y) {
			t.Fatalf("Centers[%d] = %+v, want finite", i, c)
		}
	}
	for i, o := range res.Offsets {
		if !isFinite(o.X) || !isFinite(o.Y) {
			t.Fatalf("Offsets[%d] = %+v, want finite", i, o)
		}
	}
}

func TestResolveLayoutCapacityOverflowAndCornerShift(t *testing.T) {
	t.Run("insufficient-single-column-reports-overflow", func(t *testing.T) {
		anchor := Point{X: 32, Y: 90}
		res := ResolveLayout(LayoutSpec{
			Requested:     LayoutLineRight,
			Count:         5,
			TriggerRadius: 22,
			ItemRadius:    20,
			Gap:           10,
			AnchorCenter:  anchor,
			ViewportW:     64,
			ViewportH:     180,
			EdgeMargin:    12,
		})
		if res.Placed != 2 || res.Placed >= len(res.Centers) {
			t.Fatalf("Placed=%d len=%d, want Placed=2 < 5 (centers=%+v)", res.Placed, len(res.Centers), res.Centers)
		}
		for i := range res.Placed {
			c := res.Centers[i]
			if d := math.Hypot(c.X-anchor.X, c.Y-anchor.Y); d < 47-1e-6 {
				t.Errorf("placed[%d]=%+v overlaps trigger: dist=%.2f", i, c, d)
			}
			for j := i + 1; j < res.Placed; j++ {
				if d := math.Hypot(c.X-res.Centers[j].X, c.Y-res.Centers[j].Y); d < 50-1e-6 {
					t.Errorf("placed[%d]/[%d] too close: dist=%.2f", i, j, d)
				}
			}
		}
		// Overflow entries must distribute along the tall axis rather than collapsing onto anchor.
		seenOverflow := map[Point]bool{}
		for i := res.Placed; i < len(res.Centers); i++ {
			seenOverflow[res.Centers[i]] = true
		}
		if len(seenOverflow) < len(res.Centers)-res.Placed {
			t.Errorf("overflow tail collapsed duplicate points: %+v", res.Centers[res.Placed:])
		}
	})

	t.Run("tight-square-corner-anchors-fit-all-four", func(t *testing.T) {
		for _, anchor := range []Point{{X: 32, Y: 32}, {X: 80, Y: 32}, {X: 128, Y: 80}, {X: 80, Y: 80}} {
			res := ResolveLayout(LayoutSpec{
				Requested:     LayoutAuto,
				Count:         4,
				TriggerRadius: 22,
				ItemRadius:    20,
				Gap:           10,
				AnchorCenter:  anchor,
				ViewportW:     160,
				ViewportH:     160,
				EdgeMargin:    12,
			})
			if res.Placed != 4 {
				t.Fatalf("anchor=%+v: Placed=%d, want 4 (centers=%+v)", anchor, res.Placed, res.Centers)
			}
			for i, c := range res.Centers {
				if d := math.Hypot(c.X-anchor.X, c.Y-anchor.Y); d < 47-1e-6 {
					t.Errorf("anchor=%+v item %d crowds trigger: dist=%.2f", anchor, i, d)
				}
				for j := i + 1; j < len(res.Centers); j++ {
					if d := math.Hypot(c.X-res.Centers[j].X, c.Y-res.Centers[j].Y); d < 50-1e-6 {
						t.Errorf("anchor=%+v items %d/%d overlap: dist=%.2f", anchor, i, j, d)
					}
				}
			}
		}
	})
}

func TestBridgePairsSettledDetachesSmoothlyBeforeRest(t *testing.T) {
	// Positive maxDist at or below sumR must not silently expand to default reach.
	if br := ComputeBridge(Circle{CX: 0, CY: 0, R: 20}, Circle{CX: 30, CY: 0, R: 20}, 40, DefaultBridgeSpread, DefaultHandleLenRate); br.Valid {
		t.Fatal("ComputeBridge with maxDist == sumR should return invalid bridge")
	}

	cases := []struct {
		name   string
		spec   LayoutSpec
		isLine bool
	}{
		{
			name: "fan-up-5",
			spec: LayoutSpec{
				Requested: LayoutFanUp, Count: 5,
				TriggerRadius: 22, ItemRadius: 20, Gap: 10,
				AnchorCenter: Point{X: 400, Y: 300}, ViewportW: 800, ViewportH: 600, EdgeMargin: 12,
			},
		},
		{
			name: "corner-top-left-4",
			spec: LayoutSpec{
				Requested: LayoutCornerTopLeft, Count: 4,
				TriggerRadius: 22, ItemRadius: 20, Gap: 10,
				AnchorCenter: Point{X: 700, Y: 500}, ViewportW: 800, ViewportH: 600, EdgeMargin: 12,
			},
		},
		{
			name: "clamped-line-2",
			spec: LayoutSpec{
				Requested: LayoutLineDown, Count: 2,
				TriggerRadius: 22, ItemRadius: 20, Gap: 10,
				AnchorCenter: Point{X: 250, Y: 130}, ViewportW: 500, ViewportH: 260, EdgeMargin: 12,
			},
			isLine: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := ResolveLayout(tc.spec)
			settledTrig := Circle{CX: tc.spec.AnchorCenter.X, CY: tc.spec.AnchorCenter.Y, R: tc.spec.TriggerRadius}
			settledItems := make([]Circle, res.Placed)
			for i := range res.Placed {
				settledItems[i] = Circle{CX: res.Centers[i].X, CY: res.Centers[i].Y, R: tc.spec.ItemRadius}
			}
			maxDist := (tc.spec.TriggerRadius + tc.spec.ItemRadius) * 1.48
			if tc.isLine {
				if lim := (2*tc.spec.ItemRadius + tc.spec.Gap) * 0.94; lim < maxDist {
					maxDist = lim
				}
			} else if lim := res.Orbit * 0.88; lim < maxDist {
				maxDist = lim
			}

			// At rest (progress = 1), zero bridges must remain.
			rest := BridgePairsInto(nil, settledTrig, settledItems, settledTrig, settledItems, tc.isLine, maxDist)
			if len(rest) != 0 {
				t.Fatalf("settled %s retained %d bridges: %+v", tc.name, len(rest), rest)
			}

			// During mid-flight expansion (progress = 0.6), bridges should be active,
			// then monotonically drop to 0 strictly before progress = 1.
			makeAt := func(prog float64) []Circle {
				out := make([]Circle, res.Placed)
				radScale := 0.72 + 0.28*min(1.0, prog*1.25)
				for i := range res.Placed {
					out[i] = Circle{
						CX: tc.spec.AnchorCenter.X + res.Offsets[i].X*prog,
						CY: tc.spec.AnchorCenter.Y + res.Offsets[i].Y*prog,
						R:  tc.spec.ItemRadius * radScale,
					}
				}
				return out
			}
			mid := BridgePairsInto(nil, settledTrig, makeAt(0.6), settledTrig, settledItems, tc.isLine, maxDist)
			if len(mid) == 0 {
				t.Fatalf("expected active bridges mid-flight for %s", tc.name)
			}
			nearRest := BridgePairsInto(nil, settledTrig, makeAt(0.98), settledTrig, settledItems, tc.isLine, maxDist)
			if len(nearRest) != 0 {
				t.Fatalf("expected bridges detached before landing (prog=0.98) for %s, got %d", tc.name, len(nearRest))
			}
		})
	}

	// Very tight positive clearance (gap = 0.4) still tapers smoothly and detaches at rest.
	trig := Circle{CX: 0, CY: 0, R: 22}
	tightTarget := []Circle{{CX: 42.4, CY: 0, R: 20}}
	if got := BridgePairsInto(nil, trig, tightTarget, trig, tightTarget, true, 62); len(got) != 0 {
		t.Fatalf("tight positive clearance retained %d bridges at rest", len(got))
	}
	inFlight := []Circle{{CX: 42.1, CY: 0, R: 20}}
	if got := BridgePairsInto(nil, trig, inFlight, trig, tightTarget, true, 62); len(got) != 1 || got[0].Tension <= 0 || got[0].Tension >= 1 {
		t.Fatalf("tight positive clearance did not taper smoothly mid-flight: %+v", got)
	}

	// Touching settled circles must produce no permanent bridge.
	touching := []Circle{{CX: 42, CY: 0, R: 20}}
	if got := BridgePairsInto(nil, trig, touching, trig, touching, true, 62); len(got) != 0 {
		t.Fatalf("touching settled pair produced %d bridges", len(got))
	}
}

func TestResolveLayoutTightSquareOffCenterStaggersAllFour(t *testing.T) {
	anchors := []Point{
		{X: 55, Y: 55},
		{X: 105, Y: 55},
		{X: 55, Y: 105},
		{X: 105, Y: 105},
		{X: 40, Y: 40},
	}
	for _, anchor := range anchors {
		t.Run(fmt.Sprintf("anchor=%.0f,%.0f", anchor.X, anchor.Y), func(t *testing.T) {
			spec := LayoutSpec{
				Requested:     LayoutLineRight,
				Count:         4,
				TriggerRadius: 22,
				ItemRadius:    20,
				Gap:           10,
				AnchorCenter:  anchor,
				ViewportW:     160,
				ViewportH:     160,
				EdgeMargin:    12,
			}
			res := ResolveLayout(spec)
			if res.Placed != 4 {
				t.Fatalf("Placed = %d, want 4 (centers=%+v)", res.Placed, res.Centers)
			}
			minTrig := spec.TriggerRadius + spec.ItemRadius + spec.Gap*0.5 - 1e-6
			minItem := 2*spec.ItemRadius + spec.Gap - 1e-6
			for i, c := range res.Centers {
				if c.X < 32-1e-6 || c.X > 128+1e-6 || c.Y < 32-1e-6 || c.Y > 128+1e-6 {
					t.Errorf("item %d out of margin bounds: %+v", i, c)
				}
				if d := math.Hypot(c.X-anchor.X, c.Y-anchor.Y); d < minTrig {
					t.Errorf("item %d crowds trigger: dist=%.2f < %.2f", i, d, minTrig)
				}
				for j := i + 1; j < len(res.Centers); j++ {
					if d := math.Hypot(c.X-res.Centers[j].X, c.Y-res.Centers[j].Y); d < minItem {
						t.Errorf("items %d/%d overlap: dist=%.2f < %.2f", i, j, d, minItem)
					}
				}
			}
		})
	}

	// Corner anchor (40,40) in 160x160 leaves room along the opposite walls for
	// five staggered items without violating trigger clearance or item gap.
	t.Run("anchor=40,40/count=5", func(t *testing.T) {
		anchor := Point{X: 40, Y: 40}
		res := ResolveLayout(LayoutSpec{
			Requested:     LayoutLineRight,
			Count:         5,
			TriggerRadius: 22,
			ItemRadius:    20,
			Gap:           10,
			AnchorCenter:  anchor,
			ViewportW:     160,
			ViewportH:     160,
			EdgeMargin:    12,
		})
		if res.Placed != 5 {
			t.Fatalf("Placed = %d, want 5 (centers=%+v)", res.Placed, res.Centers)
		}
		for i, c := range res.Centers {
			if c.X < 32-1e-6 || c.X > 128+1e-6 || c.Y < 32-1e-6 || c.Y > 128+1e-6 {
				t.Errorf("item %d out of bounds: %+v", i, c)
			}
			if d := math.Hypot(c.X-anchor.X, c.Y-anchor.Y); d < 47-1e-6 {
				t.Errorf("item %d crowds trigger: dist=%.2f", i, d)
			}
			for j := i + 1; j < len(res.Centers); j++ {
				if d := math.Hypot(c.X-res.Centers[j].X, c.Y-res.Centers[j].Y); d < 50-1e-6 {
					t.Errorf("items %d/%d overlap: dist=%.2f", i, j, d)
				}
			}
		}
	})
}

func TestResolveLayoutEdgeCornerArcTranslatesInsteadOfReflowing(t *testing.T) {
	cases := []struct {
		name      string
		anchor    Point
		wantKind  Layout
		arcOrigin Point
	}{
		{"top-left", Point{X: 30, Y: 30}, LayoutCornerBottomRight, Point{X: 32, Y: 32}},
		{"top-right", Point{X: 330, Y: 30}, LayoutCornerBottomLeft, Point{X: 328, Y: 32}},
		{"bottom-left", Point{X: 30, Y: 250}, LayoutCornerTopRight, Point{X: 32, Y: 248}},
		{"bottom-right", Point{X: 330, Y: 250}, LayoutCornerTopLeft, Point{X: 328, Y: 248}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec := LayoutSpec{
				Requested:     LayoutAuto,
				Count:         5,
				TriggerRadius: 22,
				ItemRadius:    20,
				Gap:           10,
				AnchorCenter:  tc.anchor,
				ViewportW:     360,
				ViewportH:     280,
				EdgeMargin:    12,
			}
			res := ResolveLayout(spec)
			if res.Kind != tc.wantKind {
				t.Fatalf("Kind = %v, want %v", res.Kind, tc.wantKind)
			}
			if res.Placed != 5 {
				t.Fatalf("Placed = %d, want 5", res.Placed)
			}
			for i, c := range res.Centers {
				if c.X < 32-1e-6 || c.X > 328+1e-6 || c.Y < 32-1e-6 || c.Y > 248+1e-6 {
					t.Fatalf("item %d out of margin bounds: %+v", i, c)
				}
				r := math.Hypot(c.X-tc.arcOrigin.X, c.Y-tc.arcOrigin.Y)
				if math.Abs(r-res.Orbit) > 1e-3 {
					t.Fatalf("item %d drifted off translated arc: radius=%.4f want=%.4f (centers=%+v)", i, r, res.Orbit, res.Centers)
				}
				if i > 0 {
					chord := math.Hypot(c.X-res.Centers[i-1].X, c.Y-res.Centers[i-1].Y)
					if math.Abs(chord-50) > 1e-3 {
						t.Fatalf("chord %d-%d = %.4f, want 50.0 (centers=%+v)", i-1, i, chord, res.Centers)
					}
				}
			}
		})
	}
}

func TestCentersOverlapBucketedMatchesBruteForce(t *testing.T) {
	const thresh = 50.0

	// 65 well-spaced points on a 10x7 grid (spacing 60 > 50): zero collisions.
	clean := make([]Point, 0, 65)
	for row := range 7 {
		for col := range 10 {
			if len(clean) == 65 {
				break
			}
			clean = append(clean, Point{X: float64(col) * 60, Y: float64(row) * 60})
		}
	}
	if centersOverlapBucketed(clean, thresh) {
		t.Fatal("expected clean 65-point grid to have no overlap")
	}
	if centersOverlap(Point{X: -200, Y: -200}, 22, clean, 20, 10) {
		t.Fatal("centersOverlap falsely flagged clean 65-point set")
	}

	// Cross-bucket non-adjacent collision: item 0 at (49, 0) in cell (0,0) and
	// item 64 at (51, 0) in cell (1,0), distance 2 < 50, while all adjacent pairs
	// (i-1, i) remain far apart.
	cross := slices.Clone(clean)
	cross[0] = Point{X: 49, Y: -100}
	cross[64] = Point{X: 51, Y: -100}
	if !centersOverlapBucketed(cross, thresh) {
		t.Fatal("bucketed check missed cross-bucket non-adjacent collision")
	}
	if !centersOverlap(Point{X: -300, Y: -300}, 22, cross, 20, 10) {
		t.Fatal("centersOverlap missed cross-bucket non-adjacent collision")
	}

	// Randomized cross-check against brute force across negative coordinates,
	// dense clusters (>4 points per cell), and sparse layouts.
	rng := rand.New(rand.NewPCG(7, 13))
	for trial := range 60 {
		n := 65 + rng.IntN(40)
		span := 600.0
		if trial%3 == 0 {
			span = 120.0 // dense collisions
		} else if trial%3 == 1 {
			span = 2500.0 // mostly sparse
		}
		pts := make([]Point, n)
		for i := range n {
			pts[i] = Point{
				X: -span*0.5 + rng.Float64()*span,
				Y: -span*0.5 + rng.Float64()*span,
			}
		}
		// Match brute check over all non-adjacent pairs plus adjacent pairs.
		wantBrute := false
		for i := range n {
			for j := i + 1; j < n; j++ {
				if math.Hypot(pts[i].X-pts[j].X, pts[i].Y-pts[j].Y) < thresh {
					wantBrute = true
					break
				}
			}
			if wantBrute {
				break
			}
		}
		got := centersOverlapBucketed(pts, thresh)
		if got != wantBrute {
			t.Fatalf("trial %d (n=%d, span=%.0f): bucketed=%v want=%v", trial, n, span, got, wantBrute)
		}
	}
}

func TestResolveLayoutNarrowStripAlternatesOppositeEdges(t *testing.T) {
	cases := []struct {
		name      string
		requested Layout
		anchor    Point
		vw, vh    float64
		count     int
		wantMin   int
	}{
		{"vertical-top-3", LayoutLineDown, Point{X: 52, Y: 32}, 104, 174, 3, 3},
		{"vertical-bottom-3", LayoutLineUp, Point{X: 52, Y: 142}, 104, 174, 3, 3},
		{"horizontal-left-3", LayoutLineRight, Point{X: 32, Y: 52}, 174, 104, 3, 3},
		{"horizontal-right-3", LayoutLineLeft, Point{X: 142, Y: 52}, 174, 104, 3, 3},
		{"vertical-center-6", LayoutLineDown, Point{X: 52, Y: 135}, 104, 270, 6, 6},
		{"vertical-long-15", LayoutLineDown, Point{X: 52, Y: 32}, 104, 600, 15, 15},
		{"horizontal-long-15", LayoutLineRight, Point{X: 32, Y: 52}, 600, 104, 15, 15},
		{"vertical-long-200", LayoutLineDown, Point{X: 46.5, Y: 100}, 113, 10000, 200, 200},
		{"horizontal-long-200", LayoutLineRight, Point{X: 100, Y: 46.5}, 10000, 113, 200, 200},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec := LayoutSpec{
				Requested:     tc.requested,
				Count:         tc.count,
				TriggerRadius: 22,
				ItemRadius:    20,
				Gap:           10,
				AnchorCenter:  tc.anchor,
				ViewportW:     tc.vw,
				ViewportH:     tc.vh,
				EdgeMargin:    12,
			}
			res := ResolveLayout(spec)
			if res.Placed < tc.wantMin {
				t.Fatalf("Placed = %d, want >= %d (centers=%+v)", res.Placed, tc.wantMin, res.Centers)
			}
			loX, hiX := axisRange(tc.vw, spec.ItemRadius, spec.EdgeMargin)
			loY, hiY := axisRange(tc.vh, spec.ItemRadius, spec.EdgeMargin)
			for i := range res.Placed {
				c := res.Centers[i]
				if c.X < loX-1e-6 || c.X > hiX+1e-6 || c.Y < loY-1e-6 || c.Y > hiY+1e-6 {
					t.Errorf("placed[%d]=%+v out of [%g..%g, %g..%g]", i, c, loX, hiX, loY, hiY)
				}
				if d := math.Hypot(c.X-tc.anchor.X, c.Y-tc.anchor.Y); d < 47-1e-6 {
					t.Errorf("placed[%d]=%+v crowds trigger: dist=%.2f", i, c, d)
				}
				for j := i + 1; j < res.Placed; j++ {
					if d := math.Hypot(c.X-res.Centers[j].X, c.Y-res.Centers[j].Y); d < 50-1e-6 {
						t.Errorf("placed[%d]/[%d] overlap: dist=%.2f", i, j, d)
					}
				}
			}
		})
	}
}

func TestClusterMotionCapsStaleDelayOnMidFlightShrink(t *testing.T) {
	ids := make([]string, 100)
	for i := range ids {
		ids[i] = fmt.Sprintf("item-%d", i)
	}

	t.Run("mid-close-shrink", func(t *testing.T) {
		var m ClusterMotion
		m.SyncIDs(true, ids, true)
		m.SyncIDs(false, ids, false)
		if m.Items[0].DelayLeft < 2.0 {
			t.Fatalf("expected large initial reverse stagger, got %.3fs", m.Items[0].DelayLeft)
		}
		// Immediately shrink visible prefix to 2 items while closing.
		m.SyncIDs(false, ids[:2], false)
		if m.Items[0].DelayLeft > CloseStaggerSeconds+1e-9 || m.Items[1].DelayLeft > 1e-9 {
			t.Fatalf("stale close delays not capped: [%.3f, %.3f]", m.Items[0].DelayLeft, m.Items[1].DelayLeft)
		}
		settled := false
		for range 54 { // 900ms at 60fps
			if !m.Step(1.0 / 60.0) {
				settled = true
				break
			}
		}
		if !settled || m.Animating() || m.Active() {
			t.Fatalf("shrunk closing motion did not settle within 900ms: settled=%v anim=%v active=%v",
				settled, m.Animating(), m.Active())
		}
	})

	t.Run("mid-open-promote-tail", func(t *testing.T) {
		var m ClusterMotion
		m.SyncIDs(false, ids, true)
		m.SyncIDs(true, ids, false)
		if m.Items[98].DelayLeft < 3.0 {
			t.Fatalf("expected large initial open stagger, got %.3fs", m.Items[98].DelayLeft)
		}
		// Promote tail items to the visible front while expanding.
		m.SyncIDs(true, ids[98:100], false)
		if m.Items[0].DelayLeft > 1e-9 || m.Items[1].DelayLeft > OpenStaggerSeconds+1e-9 {
			t.Fatalf("stale open delays not capped: [%.3f, %.3f]", m.Items[0].DelayLeft, m.Items[1].DelayLeft)
		}
	})
}

func BenchmarkResolveLayoutTightOverflow(b *testing.B) {
	cases := []struct {
		name string
		spec LayoutSpec
	}{
		{
			name: "160x160/offcenter-4",
			spec: LayoutSpec{
				Requested: LayoutLineRight, Count: 4,
				TriggerRadius: 22, ItemRadius: 20, Gap: 10,
				AnchorCenter: Point{X: 55, Y: 55}, ViewportW: 160, ViewportH: 160, EdgeMargin: 12,
			},
		},
		{
			name: "104x174/strip-3",
			spec: LayoutSpec{
				Requested: LayoutLineDown, Count: 3,
				TriggerRadius: 22, ItemRadius: 20, Gap: 10,
				AnchorCenter: Point{X: 52, Y: 32}, ViewportW: 104, ViewportH: 174, EdgeMargin: 12,
			},
		},
		{
			name: "64x180/overflow-100",
			spec: LayoutSpec{
				Requested: LayoutLineRight, Count: 100,
				TriggerRadius: 22, ItemRadius: 20, Gap: 10,
				AnchorCenter: Point{X: 32, Y: 90}, ViewportW: 64, ViewportH: 180, EdgeMargin: 12,
			},
		},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = ResolveLayout(tc.spec)
			}
		})
	}
}

func BenchmarkResolveLayoutDefaultViewport(b *testing.B) {
	spec := LayoutSpec{
		Requested:     LayoutFanUp,
		Count:         5,
		TriggerRadius: 22,
		ItemRadius:    20,
		Gap:           10,
		AnchorCenter:  Point{X: 400, Y: 300},
		ViewportW:     800,
		ViewportH:     600,
		EdgeMargin:    12,
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = ResolveLayout(spec)
	}
}

func BenchmarkResolveLayoutLargeScaling(b *testing.B) {
	for _, n := range []int{500, 2000, 5000} {
		b.Run(fmt.Sprintf("reflow4K/n=%d", n), func(b *testing.B) {
			spec := LayoutSpec{
				Requested:     LayoutLineDown,
				Count:         n,
				TriggerRadius: 22,
				ItemRadius:    20,
				Gap:           10,
				AnchorCenter:  Point{X: 1920, Y: 1080},
				ViewportW:     3840,
				ViewportH:     2160,
				EdgeMargin:    12,
			}
			b.ReportAllocs()
			for b.Loop() {
				_ = ResolveLayout(spec)
			}
		})
		b.Run(fmt.Sprintf("tallNoReflow/n=%d", n), func(b *testing.B) {
			spec := LayoutSpec{
				Requested:     LayoutLineDown,
				Count:         n,
				TriggerRadius: 22,
				ItemRadius:    20,
				Gap:           10,
				AnchorCenter:  Point{X: 1920, Y: 1080},
				ViewportW:     3840,
				ViewportH:     float64(50*n + 2000),
				EdgeMargin:    12,
			}
			b.ReportAllocs()
			for b.Loop() {
				_ = ResolveLayout(spec)
			}
		})
	}
}

func BenchmarkClusterMotionSyncIDsInstant(b *testing.B) {
	for _, n := range []int{5, 500} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			idsA := make([]string, n)
			idsB := make([]string, n)
			for i := range n {
				id := fmt.Sprintf("item-%d", i)
				idsA[i] = id
				idsB[i] = id
			}
			idsB[0] = "item-alt"
			var m ClusterMotion
			m.SyncIDs(true, idsA, true)
			flip := false
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				flip = !flip
				if flip {
					m.SyncIDs(true, idsB, true)
				} else {
					m.SyncIDs(true, idsA, true)
				}
			}
		})
	}
}

func TestLongStripStaysNearTrigger(t *testing.T) {
	for _, tc := range []struct {
		layout        Layout
		anchor        Point
		width, height float64
	}{
		{LayoutLineUp, Point{46.5, 9900}, 113, 10000},
		{LayoutLineLeft, Point{9900, 46.5}, 10000, 113},
		{LayoutLineDown, Point{46.5, 5000}, 113, 10000},
		{LayoutLineRight, Point{5000, 46.5}, 10000, 113},
	} {
		t.Run(tc.layout.String(), func(t *testing.T) {
			got := ResolveLayout(LayoutSpec{
				Requested: tc.layout, Count: 200, TriggerRadius: 22, ItemRadius: 20, Gap: 10,
				AnchorCenter: tc.anchor, ViewportW: tc.width, ViewportH: tc.height, EdgeMargin: 12,
			})
			if got.Placed != 200 {
				t.Fatalf("placed %d items, want 200", got.Placed)
			}
			dx, dy := layoutPreferredDir(tc.layout)
			nearest, forward := math.Inf(1), 0
			for _, pt := range got.Centers {
				x, y := pt.X-tc.anchor.X, pt.Y-tc.anchor.Y
				nearest = min(nearest, math.Hypot(x, y))
				if x*dx+y*dy > 0 {
					forward++
				}
			}
			// Allow two item pitches for the nearest action and a few
			// actions on the far side of the trigger for clearance.
			if nearest > 2*50 || forward <= got.Placed/2 {
				t.Errorf("nearest %.2f, %d of %d items in expansion direction", nearest, forward, got.Placed)
			}
		})
	}
}
