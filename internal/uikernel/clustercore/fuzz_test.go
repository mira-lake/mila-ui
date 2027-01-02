package clustercore

import (
	"math"
	"slices"
	"strconv"
	"testing"
)

func FuzzResolveLayoutAndReflow(f *testing.F) {
	nan := math.NaN()
	posInf := math.Inf(1)
	negInf := math.Inf(-1)
	f.Add(uint8(LayoutAuto), uint8(5), 22.0, 20.0, 0.0, 10.0, 400.0, 300.0, 800.0, 600.0, 12.0)
	f.Add(uint8(LayoutLineDown), uint8(12), 22.0, 20.0, 70.0, 10.0, 760.0, 560.0, 200.0, 140.0, 12.0)
	f.Add(uint8(LayoutCornerTopLeft), uint8(8), 22.0, 20.0, 50.0, 8.0, 100.0, 100.0, 120.0, 120.0, 10.0)
	f.Add(uint8(LayoutFanRight), uint8(20), 18.0, 16.0, 0.0, 6.0, 40.0, 200.0, 110.0, 500.0, 8.0)
	f.Add(uint8(LayoutLineUp), uint8(0), 22.0, 20.0, 0.0, 10.0, 0.0, 0.0, 0.0, 0.0, 0.0)
	f.Add(uint8(255), uint8(255), nan, posInf, negInf, -5.0, nan, posInf, negInf, -10.0, nan)
	f.Add(uint8(LayoutFanUp), uint8(6), 1e308, 1e308, 1e308, 1e308, 1e308, -1e308, 1e308, 1e308, 1e308)
	f.Add(uint8(LayoutLineLeft), uint8(15), 10.0, 10.0, 30.0, 5.0, 50.0, 50.0, 60.0, 300.0, 5.0)
	f.Add(uint8(LayoutAuto), uint8(1), 22.0, 20.0, 0.0, 10.0, -1.7e308, 0.0, 1e308, 1e308, 3e307)
	f.Add(uint8(LayoutLineRight), uint8(2), 1e-16, 1e-16, 0.0, 1e-16, 500.0, 500.0, 1000.0, 1000.0, 0.0)
	f.Add(uint8(LayoutLineRight), uint8(3), 22.0, 5e307, 0.0, 10.0, 0.0, 0.0, 0.0, 0.0, 0.0)
	f.Add(uint8(LayoutLineRight), uint8(2), 22.0, 20.0, 0.0, 10.0, -1e30, 500.0, 1000.0, 1000.0, 0.0)
	f.Add(uint8(LayoutLineRight), uint8(2), 1e30, 20.0, 0.0, 10.0, 0.0, 0.0, 0.0, 0.0, 0.0)
	f.Add(uint8(LayoutLineRight), uint8(2), 1e-6, 1e-6, 0.0, 1e-12, -1.0, 0.0, 3.9992e-6, 1.0, 0.0)
	f.Add(uint8(LayoutLineRight), uint8(2), 22.0, 20.0, 0.0, 10.0, 0.0, 0.0, 2.00000000000001e20, 2.00000000000001e20, 1e20)
	f.Add(uint8(LayoutLineRight), uint8(2), 0.0005, 0.0005, 0.0, 0.0005, 5e6, 0.0, 0.0, 0.0, 0.0)
	f.Add(uint8(LayoutLineRight), uint8(2), 22.0, 20.0, 0.0, 1e9, -1e30, 500.0, 1000.0, 1000.0, 0.0)
	f.Add(uint8(LayoutLineRight), uint8(2), 22.0, 20.002, 0.0, 1e-6, -1e14, 500.0, 1000.0, 41.0, 0.0)

	f.Fuzz(func(t *testing.T, rawReq, rawCount uint8, r0, r1, orbit, gap, ax, ay, vw, vh, margin float64) {
		count := int(rawCount % 48)
		if rawCount == 255 {
			count = -3
		}
		spec := LayoutSpec{
			Requested:     Layout(rawReq),
			Count:         count,
			TriggerRadius: r0,
			ItemRadius:    r1,
			Orbit:         orbit,
			Gap:           gap,
			AnchorCenter:  Point{X: ax, Y: ay},
			ViewportW:     vw,
			ViewportH:     vh,
			EdgeMargin:    margin,
		}
		res := ResolveLayout(spec)

		wantN := max(0, count)
		if !res.Kind.Valid() || res.Kind == LayoutAuto {
			t.Fatalf("invalid resolved kind %v for spec %+v", res.Kind, spec)
		}
		if !isFinite(res.Orbit) || res.Orbit <= 0 {
			t.Fatalf("non-finite or non-positive Orbit %v", res.Orbit)
		}
		if len(res.Offsets) != wantN || len(res.Centers) != wantN {
			t.Fatalf("len(Offsets)=%d len(Centers)=%d want %d", len(res.Offsets), len(res.Centers), wantN)
		}
		if res.Placed < 0 || res.Placed > wantN {
			t.Fatalf("Placed=%d out of [0, %d]", res.Placed, wantN)
		}

		for i := range wantN {
			if !isFinite(res.Offsets[i].X) || !isFinite(res.Offsets[i].Y) {
				t.Fatalf("non-finite Offsets[%d]=%+v", i, res.Offsets[i])
			}
			if !isFinite(res.Centers[i].X) || !isFinite(res.Centers[i].Y) {
				t.Fatalf("non-finite Centers[%d]=%+v", i, res.Centers[i])
			}
		}

		for _, v := range []float64{res.OverlayRect.X, res.OverlayRect.Y, res.OverlayRect.W, res.OverlayRect.H} {
			if !isFinite(v) {
				t.Fatalf("non-finite OverlayRect %+v on spec %+v", res.OverlayRect, spec)
			}
		}
		if res.OverlayRect.W < 0 || res.OverlayRect.H < 0 {
			t.Fatalf("negative OverlayRect size: %+v", res.OverlayRect)
		}

		effR0 := sanitizePositive(r0, defaultTriggerRadius)
		effR1 := sanitizePositive(r1, defaultItemRadius)
		effGap := sanitizePositive(gap, defaultMinGap)
		if !isFinite(effR0+effR1+effGap+14) || !isFinite(2*effR1+effGap) {
			effR0, effR1, effGap = defaultTriggerRadius, defaultItemRadius, defaultMinGap
		}
		effMargin := sanitizeNonNeg(margin, defaultEdgeMargin)
		if !isFinite(effMargin + effR1) {
			effMargin = defaultEdgeMargin
		}
		effAnchor := sanitizePoint(Point{X: ax, Y: ay})
		effVW := sanitizeNonNeg(vw, 0)
		effVH := sanitizeNonNeg(vh, 0)

		// Verify local geometric accuracy for all placed items bounded by item
		// radius (never inflated by large Gap, anchor, or overlay width).
		minSep := math.Min(effR0+effR1+effGap, 2*effR1+effGap)
		posTol := effR1 * 1e-7
		anchorTol := effR0 * 1e-7
		drawn := make([]Point, res.Placed)
		for i := range res.Placed {
			c := res.Centers[i]
			off := res.Offsets[i]
			sumX := effAnchor.X + off.X
			sumY := effAnchor.Y + off.Y
			if !isFinite(sumX) || math.Abs(sumX-c.X) > posTol ||
				!isFinite(sumY) || math.Abs(sumY-c.Y) > posTol {
				t.Fatalf("placed item %d offset/center mismatch: anchor=%+v off=%+v center=%+v sum=(%v,%v) tol=%g",
					i, effAnchor, off, c, sumX, sumY, posTol)
			}
			drawn[i] = Point{X: sumX, Y: sumY}
			// Actual OverlayRect edges must enclose both logical and drawn circles.
			right := res.OverlayRect.X + res.OverlayRect.W
			bottom := res.OverlayRect.Y + res.OverlayRect.H
			if !isFinite(right) || !isFinite(bottom) {
				t.Fatalf("OverlayRect far edge non-finite: %+v", res.OverlayRect)
			}
			for _, pt := range [2]Point{c, drawn[i]} {
				if pt.X-effR1 < res.OverlayRect.X-posTol || pt.X+effR1 > right+posTol ||
					pt.Y-effR1 < res.OverlayRect.Y-posTol || pt.Y+effR1 > bottom+posTol {
					t.Fatalf("OverlayRect %+v (right=%v bottom=%v) fails to enclose placed circle %d (%+v, r=%v)",
						res.OverlayRect, right, bottom, i, pt, effR1)
				}
			}
		}

		// Anchor enclosure whenever the anchor circle itself has representable bounds.
		aMinX, aMaxX := effAnchor.X-effR0-overlayExtraPad, effAnchor.X+effR0+overlayExtraPad
		aMinY, aMaxY := effAnchor.Y-effR0-overlayExtraPad, effAnchor.Y+effR0+overlayExtraPad
		if isFinite(aMinX) && isFinite(aMaxX) && isFinite(aMinY) && isFinite(aMaxY) &&
			isFinite(aMaxX-aMinX) && isFinite(aMaxY-aMinY) &&
			aMinX+(aMaxX-aMinX) >= effAnchor.X+effR0-anchorTol &&
			aMinY+(aMaxY-aMinY) >= effAnchor.Y+effR0-anchorTol {
			right := res.OverlayRect.X + res.OverlayRect.W
			bottom := res.OverlayRect.Y + res.OverlayRect.H
			if effAnchor.X-effR0 < res.OverlayRect.X-anchorTol || effAnchor.X+effR0 > right+anchorTol ||
				effAnchor.Y-effR0 < res.OverlayRect.Y-anchorTol || effAnchor.Y+effR0 > bottom+anchorTol {
				t.Fatalf("OverlayRect %+v fails to enclose anchor (%+v, r=%v)", res.OverlayRect, effAnchor, effR0)
			}
		}

		// Viewport containment and pairwise non-overlap for all placed items.
		if effVW > 0 && effVH > 0 && res.Placed > 0 {
			loX, hiX := axisRange(effVW, effR1, effMargin)
			loY, hiY := axisRange(effVH, effR1, effMargin)
			tolX := math.Max(1e-3, effVW*1e-9)
			tolY := math.Max(1e-3, effVH*1e-9)
			for i := range res.Placed {
				c := res.Centers[i]
				if c.X < loX-tolX || c.X > hiX+tolX || c.Y < loY-tolY || c.Y > hiY+tolY {
					t.Fatalf("placed center[%d]=%+v outside [%v,%v]x[%v,%v]", i, c, loX, hiX, loY, hiY)
				}
			}
		}

		// Pairwise non-overlap among all placed items (logical centers and drawn
		// anchor+offset must satisfy the same 1e-5 relative clearance criterion).
		if res.Placed > 0 {
			trigClear := (effR0 + effR1 + effGap*0.5) * (1 - 1e-5)
			itemClear := (2*effR1 + effGap) * (1 - 1e-5)
			for i := range res.Placed {
				c := res.Centers[i]
				if d := math.Hypot(c.X-effAnchor.X, c.Y-effAnchor.Y); d < trigClear {
					t.Fatalf("placed item %d collides with trigger: dist=%v < %v (spec=%+v)", i, d, trigClear, spec)
				}
				if d := math.Hypot(drawn[i].X-effAnchor.X, drawn[i].Y-effAnchor.Y); d < trigClear {
					t.Fatalf("drawn item %d collides with trigger: dist=%v < %v (spec=%+v)", i, d, trigClear, spec)
				}
				for j := i + 1; j < res.Placed; j++ {
					if d := math.Hypot(c.X-res.Centers[j].X, c.Y-res.Centers[j].Y); d < itemClear {
						t.Fatalf("placed items %d and %d overlap: dist=%v < %v (spec=%+v)", i, j, d, itemClear, spec)
					}
					if d := math.Hypot(drawn[i].X-drawn[j].X, drawn[i].Y-drawn[j].Y); d < itemClear {
						t.Fatalf("drawn items %d and %d overlap: dist=%v < %v (spec=%+v)", i, j, d, itemClear, spec)
					}
				}
			}
		}

		// On unbounded layouts whose actual coordinate ULP is well below the
		// separation tolerance (derived independently from spec, not res.Placed),
		// all wantN items must be placed.
		if (effVW == 0 || effVH == 0) && wantN > 0 {
			reach := res.Orbit
			if res.Kind.IsLine() {
				reach = lineReach(wantN, effR0, effR1, effGap)
			}
			maxCoord := math.Max(1, math.Max(math.Abs(effAnchor.X), math.Abs(effAnchor.Y))+reach+effR1+overlayExtraPad)
			if isFinite(maxCoord) && maxCoord < 1e12 {
				ulp := math.Nextafter(maxCoord, math.Inf(1)) - maxCoord
				if ulp < minSep*1e-10 && res.Placed != wantN {
					t.Fatalf("well-resolved unbounded layout dropped items: Placed=%d want %d (ulp=%g minSep=%g spec=%+v)",
						res.Placed, wantN, ulp, minSep, spec)
				}
			}
		}

		// PointNearCluster invariants on placed geometry when coordinates are moderate.
		if effR0 < 1e7 && effR1 < 1e7 && math.Abs(effAnchor.X) < 1e7 && math.Abs(effAnchor.Y) < 1e7 && res.Orbit < 1e7 {
			trig := Circle{CX: effAnchor.X, CY: effAnchor.Y, R: effR0}
			items := make([]Circle, res.Placed)
			for i := range res.Placed {
				items[i] = Circle{CX: res.Centers[i].X, CY: res.Centers[i].Y, R: effR1}
			}
			if !PointNearCluster(trig.CX, trig.CY, trig, items, res.Kind.IsLine(), 4) {
				t.Fatalf("trigger center not near cluster")
			}
			for i, it := range items {
				if math.Abs(it.CX) < 1e7 && math.Abs(it.CY) < 1e7 {
					if !PointNearCluster(it.CX, it.CY, trig, items, res.Kind.IsLine(), 4) {
						t.Fatalf("placed item %d center not near cluster", i)
					}
				}
			}
			if PointNearCluster(math.NaN(), 0, trig, items, res.Kind.IsLine(), 4) ||
				PointNearCluster(0, math.Inf(1), trig, items, res.Kind.IsLine(), 4) {
				t.Fatalf("non-finite query point matched PointNearCluster")
			}
		}
	})
}

func FuzzComputeBridgeAndPairs(f *testing.F) {
	nan := math.NaN()
	inf := math.Inf(1)
	f.Add(0.0, 0.0, 22.0, 48.0, 0.0, 20.0, 66.0, 0.52, 2.35, true, false, uint8(4))
	f.Add(10.0, -15.0, 18.0, 25.0, 12.0, 18.0, 58.0, 0.6, 2.0, false, true, uint8(6))
	f.Add(0.0, 0.0, 20.0, 0.0, 0.0, 20.0, 60.0, 0.5, 2.0, false, false, uint8(0))
	f.Add(nan, inf, 20.0, 30.0, -inf, 20.0, nan, -1.0, 0.0, true, true, uint8(3))
	f.Add(0.0, 0.0, 1e308, 1e308, 0.0, 1e308, 1e308, 0.5, 2.0, false, false, uint8(2))
	f.Add(0.0, 0.0, 0.51, 1.02, 0.0, 0.51, 2.0, 0.99, 100.0, true, true, uint8(5))
	f.Add(0.0, 1.76e308, 1e307, 1e307, 1.76e308, 1e307, 3e307, 0.5, 2.0, false, false, uint8(2))

	f.Fuzz(func(t *testing.T, ax, ay, ar, bx, by, br, maxDist, spread, handleRate float64, isLine, useSettled bool, rawN uint8) {
		a := Circle{CX: ax, CY: ay, R: ar}
		b := Circle{CX: bx, CY: by, R: br}
		bridge := ComputeBridge(a, b, maxDist, spread, handleRate)
		if bridge.Valid {
			pts := []Point{
				bridge.P1A, bridge.P1B, bridge.P2A, bridge.P2B,
				bridge.H1A, bridge.H2A, bridge.H2B, bridge.H1B,
			}
			for i, p := range pts {
				if !isFinite(p.X) || !isFinite(p.Y) {
					t.Fatalf("valid bridge has non-finite point[%d]=%+v (a=%+v b=%+v)", i, p, a, b)
				}
			}
			if !isFinite(bridge.Tension) || bridge.Tension <= 0 || bridge.Tension > 1 {
				t.Fatalf("invalid bridge Tension %v", bridge.Tension)
			}

			moderate := math.Abs(ax) < 1e6 && math.Abs(ay) < 1e6 && ar < 1e6 &&
				math.Abs(bx) < 1e6 && math.Abs(by) < 1e6 && br < 1e6
			if moderate {
				tol := math.Max(1e-4, math.Max(ar, br)*1e-6)
				for _, p := range []Point{bridge.P1A, bridge.P1B} {
					if err := math.Abs(math.Hypot(p.X-a.CX, p.Y-a.CY) - a.R); err > tol {
						t.Fatalf("circle a attachment point off radius: err=%v tol=%v", err, tol)
					}
				}
				for _, p := range []Point{bridge.P2A, bridge.P2B} {
					if err := math.Abs(math.Hypot(p.X-b.CX, p.Y-b.CY) - b.R); err > tol {
						t.Fatalf("circle b attachment point off radius: err=%v tol=%v", err, tol)
					}
				}
				// Symmetry under swapping a and b.
				rev := ComputeBridge(b, a, maxDist, spread, handleRate)
				if !rev.Valid {
					t.Fatalf("bridge valid for (a,b) but invalid for (b,a): a=%+v b=%+v maxDist=%v", a, b, maxDist)
				}
				if math.Abs(rev.Tension-bridge.Tension) > 1e-6 {
					t.Fatalf("swap tension mismatch: %v vs %v", bridge.Tension, rev.Tension)
				}
			}
		}

		// BridgePairsInto reuse and validity invariants.
		n := int(rawN % 12)
		items := make([]Circle, n)
		var settledItems []Circle
		var settledTrig Circle
		if useSettled {
			settledItems = make([]Circle, n)
			settledTrig = Circle{CX: 0, CY: 0, R: sanitizePositive(ar, 20)}
		}
		for i := range n {
			items[i] = Circle{
				CX: float64(i+1) * 32,
				CY: float64((i%3)-1) * 18,
				R:  sanitizePositive(br, 18),
			}
			if useSettled {
				settledItems[i] = Circle{
					CX: float64(i+1) * 58,
					CY: float64((i%3)-1) * 28,
					R:  sanitizePositive(br, 18),
				}
			}
		}
		fresh := BridgePairsInto(nil, a, items, settledTrig, settledItems, isLine, maxDist)
		prealloc := make([]Bridge, 4, 8)
		reused := BridgePairsInto(prealloc, a, items, settledTrig, settledItems, isLine, maxDist)
		if !slices.Equal(fresh, reused) {
			t.Fatalf("BridgePairsInto reuse mismatch: len %d vs %d", len(fresh), len(reused))
		}
		for i, brg := range fresh {
			if !brg.Valid || !isFinite(brg.Tension) || brg.Tension <= 0 || brg.Tension > 1 {
				t.Fatalf("BridgePairsInto emitted invalid bridge[%d]: %+v", i, brg)
			}
			for _, p := range []Point{brg.P1A, brg.P1B, brg.P2A, brg.P2B, brg.H1A, brg.H2A, brg.H2B, brg.H1B} {
				if !isFinite(p.X) || !isFinite(p.Y) {
					t.Fatalf("BridgePairsInto emitted non-finite point in bridge[%d]: %+v", i, p)
				}
			}
		}
	})
}

func FuzzSpringTrackAndClusterMotion(f *testing.F) {
	f.Add(340.0, 23.5, 0.0015, 1.0, 0.05, []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	f.Add(1000.0, 100.0, 0.001, -5.0, 0.0, []byte{1, 5, 1, 2, 0, 3, 2, 4, 5, 0})
	f.Add(math.NaN(), math.Inf(1), -1.0, math.Inf(-1), math.NaN(), []byte{0, 2, 4, 6, 1, 3, 5, 7})
	f.Add(1e6, 1e4, 1e-6, 1e12, 1.0, []byte{0, 0, 0, 4, 0, 8, 0, 12, 2, 2})

	f.Fuzz(func(t *testing.T, k, c, prec, target, delay float64, ops []byte) {
		var tr SpringTrack
		params := SpringParams{Stiffness: k, Damping: c, Precision: prec}
		tr.SetTarget(target, delay, params)

		checkTrack := func(step int) {
			t.Helper()
			if !isFinite(tr.Value) || !isFinite(tr.Velocity) || !isFinite(tr.Target) || !isFinite(tr.DelayLeft) {
				t.Fatalf("step %d: non-finite SpringTrack state %+v", step, tr)
			}
			if tr.DelayLeft < 0 {
				t.Fatalf("step %d: negative DelayLeft %v", step, tr.DelayLeft)
			}
			if !tr.Moving && (tr.Value != tr.Target || tr.Velocity != 0 || tr.DelayLeft != 0) {
				t.Fatalf("step %d: resting track not settled: %+v", step, tr)
			}
		}
		checkTrack(0)

		// Lyapunov energy dissipation check when stepping without delay on
		// moderate finite coordinates, plus invalid dt preservation check.
		san := sanitizeSpringParams(params)
		energy := func(x, v float64) float64 {
			return 0.5*san.Stiffness*x*x + 0.5*v*v
		}
		for i := 0; i+1 < len(ops) && i < 120; i += 2 {
			op, arg := ops[i], ops[i+1]
			switch op % 4 {
			case 0, 1:
				var dt float64
				invalidDT := false
				switch arg % 20 {
				case 0:
					dt = math.NaN()
					invalidDT = true
				case 1:
					dt = math.Inf(1)
					invalidDT = true
				case 2:
					dt = math.Inf(-1)
					invalidDT = true
				case 3:
					dt = -0.05
					invalidDT = true
				case 4:
					dt = 0
					invalidDT = true
				default:
					dt = float64((arg%15)+1) * 0.01
				}
				before := tr
				hadDelay := tr.DelayLeft > 0
				prevMoving := tr.Moving
				prevE := energy(tr.Value-tr.Target, tr.Velocity)
				moving := tr.Step(dt)
				checkTrack(i + 1)
				if invalidDT {
					if tr != before || moving != before.Moving {
						t.Fatalf("step %d: invalid dt=%v mutated SpringTrack: before=%+v after=%+v moving=%v", i, dt, before, tr, moving)
					}
					continue
				}
				if prevMoving && !hadDelay && isFinite(prevE) && prevE < 1e12 {
					curE := energy(tr.Value-tr.Target, tr.Velocity)
					if curE > prevE*(1+1e-6)+1e-9 {
						t.Fatalf("step %d: damped spring energy increased: %v -> %v (k=%v c=%v dt=%v)", i, prevE, curE, san.Stiffness, san.Damping, dt)
					}
				}
			case 2:
				nextT := float64(int(arg)-128) * 0.25
				tr.SetTarget(nextT, float64(arg%5)*0.02, params)
				checkTrack(i + 1)
			case 3:
				tr.Snap(float64(arg % 3))
				checkTrack(i + 1)
			}
		}

		// ClusterMotion state machine invariants across dynamic ID changes.
		var cm ClusterMotion
		idPool := []string{"", "a", "b", "c", "a", "d"}
		for i := 0; i+1 < len(ops) && i < 120; i += 2 {
			op := ops[i]
			arg := ops[i+1]
			n := int(arg % 8)
			ids := make([]string, n)
			for j := range n {
				ids[j] = idPool[(int(arg)+j*3)%len(idPool)]
			}
			idsCopy := slices.Clone(ids)
			switch op % 4 {
			case 0:
				cm.SyncIDs(arg&1 != 0, ids, arg&2 != 0)
			case 1:
				cm.SnapIDs(arg&1 != 0, ids)
				if cm.Animating() {
					t.Fatalf("SnapIDs left ClusterMotion animating")
				}
				if cm.Active() != (arg&1 != 0) {
					t.Fatalf("SnapIDs(%v) Active=%v", arg&1 != 0, cm.Active())
				}
			case 2:
				dt := float64(arg%12+1) * (1.0 / 60.0)
				cm.Step(dt)
			case 3:
				cm.SyncIDs(!cm.Open, ids, false)
			}
			// Mutating caller-supplied ids must not alias cm.ItemIDs.
			for j := range ids {
				ids[j] = "mutated-" + strconv.Itoa(j)
			}
			if op%4 != 2 && !slices.Equal(cm.ItemIDs, idsCopy) {
				t.Fatalf("ClusterMotion.ItemIDs aliased caller slice: got %v want %v", cm.ItemIDs, idsCopy)
			}
			if len(cm.ItemIDs) != len(cm.Items) {
				t.Fatalf("len(ItemIDs)=%d != len(Items)=%d", len(cm.ItemIDs), len(cm.Items))
			}
			wantAnim := cm.Trigger.Moving
			for idx, it := range cm.Items {
				if it.Moving {
					wantAnim = true
				}
				if !isFinite(it.Value) || !isFinite(it.Velocity) || !isFinite(it.Target) || !isFinite(it.DelayLeft) {
					t.Fatalf("non-finite item[%d] track: %+v", idx, it)
				}
				rev := ItemReveal(it.Value)
				if !isFinite(rev) || rev < 0 || rev > 1 {
					t.Fatalf("ItemReveal(%v) = %v out of [0,1]", it.Value, rev)
				}
			}
			if cm.Animating() != wantAnim {
				t.Fatalf("Animating()=%v want %v", cm.Animating(), wantAnim)
			}
			if (cm.Open || wantAnim) && !cm.Active() {
				t.Fatalf("open/animating cluster reported Active()=false")
			}
		}
		for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -10, 10} {
			rev := ItemReveal(bad)
			if !isFinite(rev) || rev < 0 || rev > 1 {
				t.Fatalf("ItemReveal(%v) = %v out of [0,1]", bad, rev)
			}
		}
	})
}

func TestResolveLayoutExtremeViewportDeltaStaysFinite(t *testing.T) {
	res := ResolveLayout(LayoutSpec{
		Requested:     LayoutAuto,
		Count:         25,
		TriggerRadius: 1e308,
		ItemRadius:    1e308,
		Orbit:         1e308,
		Gap:           1e308,
		AnchorCenter:  Point{X: 2.222222222222222e+306, Y: -9e+307},
		ViewportW:     1.125e+308,
		ViewportH:     1.4e+308,
		EdgeMargin:    2.8571428571428574e+306,
	})
	for i, off := range res.Offsets {
		if !isFinite(off.X) || !isFinite(off.Y) {
			t.Fatalf("Offsets[%d] = %+v, want finite", i, off)
		}
	}
	for i, c := range res.Centers {
		if !isFinite(c.X) || !isFinite(c.Y) {
			t.Fatalf("Centers[%d] = %+v, want finite", i, c)
		}
	}
	for _, v := range []float64{res.OverlayRect.X, res.OverlayRect.Y, res.OverlayRect.W, res.OverlayRect.H} {
		if !isFinite(v) {
			t.Fatalf("OverlayRect = %+v, want finite", res.OverlayRect)
		}
	}
}

func TestResolveLayoutUnrepresentableOffsetTruncatesPlaced(t *testing.T) {
	res := ResolveLayout(LayoutSpec{
		Count:        1,
		AnchorCenter: Point{X: -1.7e308, Y: 0},
		ViewportW:    1e308,
		ViewportH:    1e308,
		EdgeMargin:   3e307,
	})
	if res.Placed != 0 {
		t.Fatalf("Placed = %d, want 0 when offset and overlay span cannot be finitely represented", res.Placed)
	}
	for _, v := range []float64{res.OverlayRect.X, res.OverlayRect.Y, res.OverlayRect.W, res.OverlayRect.H} {
		if !isFinite(v) {
			t.Fatalf("OverlayRect = %+v, want finite", res.OverlayRect)
		}
	}
	// Anchor whose own padded bounds overflow degrades cleanly to finite anchor point with Placed == 0.
	ov := ResolveLayout(LayoutSpec{
		Count:         2,
		TriggerRadius: 1e307,
		ItemRadius:    1e307,
		Gap:           1e307,
		AnchorCenter:  Point{X: 1.79e308, Y: 0},
	})
	if ov.Placed != 0 {
		t.Fatalf("overflowing anchor Placed = %d, want 0", ov.Placed)
	}
	if ov.OverlayRect != (Rect{X: 1.79e308, Y: 0, W: 0, H: 0}) {
		t.Fatalf("overflowing anchor OverlayRect = %+v, want finite anchor point", ov.OverlayRect)
	}
}

func TestResolveLayoutTinySpacingAndUnboundedLineOverflowAvoidOverlap(t *testing.T) {
	// Tiny positive spacing below coordinate ULP must not bypass overlap check.
	tiny := ResolveLayout(LayoutSpec{
		Requested:     LayoutLineRight,
		Count:         2,
		TriggerRadius: 1e-16,
		ItemRadius:    1e-16,
		Gap:           1e-16,
		AnchorCenter:  Point{X: 500, Y: 500},
		ViewportW:     1000,
		ViewportH:     1000,
	})
	for i := range tiny.Placed {
		if d := math.Hypot(tiny.Centers[i].X-500, tiny.Centers[i].Y-500); d < 2.5e-16*(1-1e-6) {
			t.Fatalf("tiny spacing item %d collided with anchor: dist=%g", i, d)
		}
		for j := i + 1; j < tiny.Placed; j++ {
			if d := math.Hypot(tiny.Centers[i].X-tiny.Centers[j].X, tiny.Centers[i].Y-tiny.Centers[j].Y); d < 3e-16*(1-1e-6) {
				t.Fatalf("tiny spacing items %d and %d overlapped: dist=%g", i, j, d)
			}
		}
	}

	// Unbounded line whose total reach overflows float64 must not fold back onto earlier items.
	big := ResolveLayout(LayoutSpec{
		Requested:  LayoutLineRight,
		Count:      3,
		ItemRadius: 5e307,
	})
	if big.Placed >= 3 {
		t.Fatalf("unbounded overflowing line Placed = %d, want < 3", big.Placed)
	}
	for i := range big.Placed {
		for j := i + 1; j < big.Placed; j++ {
			if d := math.Hypot(big.Centers[i].X-big.Centers[j].X, big.Centers[i].Y-big.Centers[j].Y); d < (2*5e307+defaultMinGap)*(1-1e-6) {
				t.Fatalf("unbounded line placed items %d and %d overlapped: dist=%g", i, j, d)
			}
		}
	}
}

func TestComputeBridgeRejectsNonFiniteEndpoints(t *testing.T) {
	a := Circle{CX: 0.0, CY: 1.76e308, R: 1e307}
	b := Circle{CX: 1e307, CY: 1.76e308, R: 1e307}
	if br := ComputeBridge(a, b, 3e307, 0.5, 2.0); br.Valid {
		t.Fatalf("expected invalid bridge on non-finite attachment points, got %+v", br)
	}
}

func TestResolveLayoutHugeAnchorPrecisionLossTruncatesPlaced(t *testing.T) {
	for _, count := range []int{1, 2} {
		res := ResolveLayout(LayoutSpec{
			Requested:    LayoutLineRight,
			Count:        count,
			AnchorCenter: Point{X: -1e30, Y: 500},
			ViewportW:    1000,
			ViewportH:    1000,
		})
		if res.Placed != 0 {
			t.Fatalf("count=%d: Placed=%d, want 0 when anchor+offset loses viewport precision (centers=%+v offsets=%+v rect=%+v)",
				count, res.Placed, res.Centers, res.Offsets, res.OverlayRect)
		}
	}
}

func TestResolveLayoutPrecisionAndCompressionOverlapPaths(t *testing.T) {
	cases := []struct {
		name string
		spec LayoutSpec
	}{
		{
			name: "unbounded_giant_trigger_swallows_step",
			spec: LayoutSpec{
				Requested:     LayoutLineRight,
				Count:         2,
				TriggerRadius: 1e30,
				ItemRadius:    20,
				Gap:           10,
			},
		},
		{
			name: "rigid_shift_fixed_slack_compression",
			spec: LayoutSpec{
				Requested:     LayoutLineRight,
				Count:         2,
				TriggerRadius: 1e-6,
				ItemRadius:    1e-6,
				Gap:           1e-12,
				AnchorCenter:  Point{X: -1, Y: 0},
				ViewportW:     3.9992e-6,
				ViewportH:     1,
			},
		},
		{
			name: "grid_reflow_ulp_exceeds_step",
			spec: LayoutSpec{
				Requested:     LayoutLineRight,
				Count:         2,
				TriggerRadius: 22,
				ItemRadius:    20,
				Gap:           10,
				ViewportW:     2.00000000000001e20,
				ViewportH:     2.00000000000001e20,
				EdgeMargin:    1e20,
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := ResolveLayout(tc.spec)
			itemClear := (2*tc.spec.ItemRadius + tc.spec.Gap) * (1 - 1e-5)
			trigClear := (tc.spec.TriggerRadius + tc.spec.ItemRadius + tc.spec.Gap*0.5) * (1 - 1e-5)
			for i := range res.Placed {
				if d := math.Hypot(res.Centers[i].X-tc.spec.AnchorCenter.X, res.Centers[i].Y-tc.spec.AnchorCenter.Y); d < trigClear {
					t.Fatalf("item %d collided with trigger: dist=%g < %g", i, d, trigClear)
				}
				for j := i + 1; j < res.Placed; j++ {
					if d := math.Hypot(res.Centers[i].X-res.Centers[j].X, res.Centers[i].Y-res.Centers[j].Y); d < itemClear {
						t.Fatalf("items %d and %d overlapped: dist=%g < %g (placed=%d centers=%+v)", i, j, d, itemClear, res.Placed, res.Centers)
					}
				}
			}
		})
	}
}

func TestResolveLayoutLargeGapAndReflowDrawnClearance(t *testing.T) {
	// Large Gap must not inflate position tolerance and mask circle-scale offset loss.
	largeGap := ResolveLayout(LayoutSpec{
		Requested:     LayoutLineRight,
		Count:         2,
		TriggerRadius: 22,
		ItemRadius:    20,
		Gap:           1e9,
		AnchorCenter:  Point{X: -1e30, Y: 500},
		ViewportW:     1000,
		ViewportH:     1000,
	})
	if largeGap.Placed != 0 {
		t.Fatalf("large-gap -1e30 anchor Placed = %d, want 0 (centers=%+v offsets=%+v rect=%+v)",
			largeGap.Placed, largeGap.Centers, largeGap.Offsets, largeGap.OverlayRect)
	}

	// Reflowed items written back as anchor+offset must preserve drawn clearance within 1e-5.
	spec := LayoutSpec{
		Requested:     LayoutLineRight,
		Count:         2,
		TriggerRadius: 22,
		ItemRadius:    20.002,
		Gap:           1e-6,
		AnchorCenter:  Point{X: -1e14, Y: 500},
		ViewportW:     1000,
		ViewportH:     41,
	}
	res := ResolveLayout(spec)
	itemClear := (2*spec.ItemRadius + spec.Gap) * (1 - 1e-5)
	for i := range res.Placed {
		di := Point{X: spec.AnchorCenter.X + res.Offsets[i].X, Y: spec.AnchorCenter.Y + res.Offsets[i].Y}
		for j := i + 1; j < res.Placed; j++ {
			dj := Point{X: spec.AnchorCenter.X + res.Offsets[j].X, Y: spec.AnchorCenter.Y + res.Offsets[j].Y}
			if d := math.Hypot(di.X-dj.X, di.Y-dj.Y); d < itemClear {
				t.Fatalf("drawn items %d and %d compressed below diameter: dist=%g < %g (placed=%d)", i, j, d, itemClear, res.Placed)
			}
		}
	}
}
