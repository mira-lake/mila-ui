package clustercore

import (
	"math"
	"math/rand/v2"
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
	bridges := BridgePairsInto(nil, trigger, lineItems, true, 56)
	if len(bridges) != 3 {
		t.Fatalf("line chain bridges = %d, want 3 (trigger->0->1->2)", len(bridges))
	}

	fanItems := []Circle{
		{CX: -32, CY: -28, R: 18},
		{CX: 0, CY: -42, R: 18},
		{CX: 32, CY: -28, R: 18},
	}
	fanBridges := BridgePairsInto(nil, trigger, fanItems, false, 56)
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
	out := BridgePairsInto(buf, trigger, items, true, 56)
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
// so changes to candidate sorting remain coordinate-identical across all cases.
func referenceReflowInsertionSort(kind Layout, n int, r0, r1, gap float64, anchor Point, vw, vh, margin float64) []Point {
	step := 2*r1 + gap
	loX, hiX := margin+r1, vw-margin-r1
	loY, hiY := margin+r1, vh-margin-r1
	if hiX < loX {
		mid := vw * 0.5
		loX, hiX = mid, mid
	}
	if hiY < loY {
		mid := vh * 0.5
		loY, hiY = mid, mid
	}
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

	var candidates, fallback []slot
	for row := range rows {
		y := originY + float64(row)*step
		if y > hiY+0.5 {
			continue
		}
		y = clamp(y, loY, hiY)
		for col := range cols {
			x := originX + float64(col)*step
			if x > hiX+0.5 {
				continue
			}
			x = clamp(x, loX, hiX)
			dx, dy := x-anchor.X, y-anchor.Y
			dist := math.Hypot(dx, dy)
			alignPenalty := 0.0
			if dist > 1e-3 {
				dot := (dx*prefX + dy*prefY) / dist
				alignPenalty = (1.0 - dot) * step * 0.85
			}
			sc := dist + alignPenalty
			if dist >= minTrig-0.5 {
				candidates = append(candidates, slot{pt: Point{X: x, Y: y}, score: sc})
			} else {
				fallback = append(fallback, slot{pt: Point{X: x, Y: y}, score: sc + 1e4})
			}
		}
	}
	sortSlots := func(s []slot) {
		for i := 1; i < len(s); i++ {
			cur := s[i]
			j := i - 1
			for j >= 0 && s[j].score > cur.score {
				s[j+1] = s[j]
				j--
			}
			s[j+1] = cur
		}
	}
	sortSlots(candidates)
	sortSlots(fallback)

	out := make([]Point, 0, n)
	for _, s := range candidates {
		if len(out) == n {
			break
		}
		out = append(out, s.pt)
	}
	for _, s := range fallback {
		if len(out) == n {
			break
		}
		out = append(out, s.pt)
	}
	for len(out) < n {
		idx := len(out)
		t := 0.5
		if n > 1 {
			t = float64(idx) / float64(n-1)
		}
		out = append(out, Point{
			X: loX + (hiX-loX)*t,
			Y: clamp(anchor.Y+prefY*(r0+r1), loY, hiY),
		})
	}
	orderReflowedPoints(kind, out)
	return out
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
	for i := range 120 {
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
		_ = i
	}

	for idx, tc := range cases {
		got := reflowGridInViewport(tc.kind, tc.n, tc.r0, tc.r1, tc.gap, tc.anchor, tc.vw, tc.vh, tc.margin)
		want := referenceReflowInsertionSort(tc.kind, tc.n, tc.r0, tc.r1, tc.gap, tc.anchor, tc.vw, tc.vh, tc.margin)
		if len(got) != len(want) {
			t.Fatalf("case %d (%s): len=%d, want %d", idx, tc.name, len(got), len(want))
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("case %d (%s) idx=%d: got=%+v want=%+v", idx, tc.name, i, got[i], want[i])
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
		directMutate.SetTarget(1, 0, OpenItemSpring)
		directMutate.Params = p
		assertSettles(t, "directParams", &directMutate)
		_ = i
	}
}

func TestGridExtremeViewport(t *testing.T) {
	for _, height := range []float64{1e9, 2e-4} {
		got := reflowGridInViewport(LayoutLineRight, 64, 1e-4, 1e-4, 0, Point{5e8, height / 2}, 1e9, height, 0)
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
