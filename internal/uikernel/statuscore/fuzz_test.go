package statuscore

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func refFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func FuzzBarGeometryAndHeight(f *testing.F) {
	nan32, inf32, ninf32 := float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))
	f.Add(4, float32(2), float32(8), float32(3), float32(1), float32(0.25), float32(4), float32(15.5), float32(20), float32(3.75), float32(10), float32(100), float32(18), 2, uint8(0))
	f.Add(7, float32(1), float32(4), float32(2), float32(2), float32(0), float32(0), float32(3), float32(4), float32(1.5), float32(2), float32(200), float32(0), 3, uint8(1))
	f.Add(10, float32(math.SmallestNonzeroFloat32), float32(12), float32(2), float32(1), float32(0), float32(0), float32(100), float32(20), float32(50), float32(10), float32(1e38), float32(-5), 5, uint8(0b111))
	f.Add(5, float32(1e-38), float32(16), float32(4), float32(1), float32(10), float32(3e38), float32(100), float32(2e38), float32(20), float32(10), float32(1e38), nan32, 4, uint8(0b010))
	f.Add(0, nan32, inf32, ninf32, nan32, nan32, inf32, ninf32, nan32, nan32, inf32, nan32, inf32, -1, uint8(0b101))
	f.Add(100, float32(1), float32(16), float32(2), float32(1), float32(0), float32(0), float32(100), float32(20), float32(50), float32(10), float32(1e38), float32(90), 50, uint8(0b110))
	f.Add(math.MaxInt, float32(1), float32(12), float32(2), float32(1), float32(0), float32(0), float32(100), float32(20), float32(100), float32(10), float32(64.2), float32(8), 2, uint8(0))
	f.Add(10, float32(1), float32(10), float32(2), float32(0), float32(0), float32(0), float32(math.MaxFloat32), float32(20), float32(100), float32(10), float32(64.2), float32(12), 9, uint8(0))
	f.Add(2, float32(1), float32(10), float32(2), float32(2e38), float32(0), float32(0), float32(math.MaxFloat32), float32(20), float32(100), float32(10), float32(64.2), float32(12), 1, uint8(1))
	f.Add(math.MaxInt, float32(.25), float32(10), float32(0), float32(0), float32(.01), float32(0), float32(8), float32(20), float32(7.99), float32(10), float32(100), float32(20), 0, uint8(0))
	f.Add(math.MaxInt, float32(.25), float32(10), float32(0), float32(0), float32(.01), float32(0), float32(8), float32(20), float32(7.99), float32(10), float32(100), float32(20), 0, uint8(1))
	f.Add(math.MaxInt, float32(1e27), float32(10), float32(0), float32(0), float32(0), float32(0), float32(1e-26), float32(20), float32(1e-26), float32(10), float32(100), float32(20), 0, uint8(0))
	f.Add(math.MaxInt, float32(1e27), float32(10), float32(0), float32(0), float32(0), float32(0), float32(1e-26), float32(20), float32(1e-26), float32(10), float32(100), float32(20), 0, uint8(1))

	f.Fuzz(func(t *testing.T, rawCount int, scale, visH, rad, gapW, rx, ry, rw, rh, lx, ly, plotW, barH float32, rawActive int, flags uint8) {
		rtl := flags&1 != 0
		compact := flags&2 != 0
		block := flags&4 != 0

		// 1. BarHeight independent oracle and idempotence.
		gotH := BarHeight(barH, compact, block)
		var wantH float32
		if !refFinite32(barH) || barH <= 0 {
			switch {
			case block && compact:
				wantH = 10
			case block:
				wantH = 13
			case compact:
				wantH = 16
			default:
				wantH = 20
			}
		} else {
			wantH = max(float32(8), min(float32(64), barH))
		}
		if gotH != wantH || !refFinite32(gotH) || gotH < 8 || gotH > 64 {
			t.Fatalf("BarHeight(%v, compact=%v, block=%v) = %v, want %v", barH, compact, block, gotH, wantH)
		}
		if BarHeight(gotH, compact, block) != gotH {
			t.Fatalf("BarHeight not idempotent on %v", gotH)
		}

		// Map count to exercise negative, 0, small, medium, and huge counts without O(count) loops.
		count := rawCount
		if count > 256 && count != math.MaxInt {
			count = count%256 + 1
		}
		if count < -2 {
			count = -2
		}

		r := Rect{X: rx, Y: ry, W: rw, H: rh}
		layout := BarLayout{
			Count:        count,
			Scale:        scale,
			VisualHeight: visH,
			MicroRadius:  rad,
			GapWidth:     gapW,
			RTL:          rtl,
		}
		g := layout.Geometry(r)

		// 2. Empty geometry invariants.
		if g.Count() == 0 {
			if g.Rect(0) != (Rect{}) || g.CenterX(0) != 0 || g.At(lx, ly) != -1 {
				t.Fatalf("empty BarGeometry returned non-empty query results: %+v", g)
			}
		} else {
			if g.Count() != count {
				t.Fatalf("BarGeometry.Count() = %d, want %d", g.Count(), count)
			}
			if !refFinite32(g.Radius) || g.Radius < 0 {
				t.Fatalf("BarGeometry.Radius invalid: %v (layout=%+v rect=%+v)", g.Radius, layout, r)
			}
			if g.Rect(-1) != (Rect{}) || g.Rect(count) != (Rect{}) || g.CenterX(-1) != 0 || g.CenterX(count) != 0 {
				t.Fatalf("BarGeometry out-of-range query did not return zero")
			}

			// Sample representative indices: first, last, and active%count.
			sampleIdx := []int{0, count - 1}
			if count > 0 {
				a := rawActive % count
				if a < 0 {
					a += count
				}
				sampleIdx = append(sampleIdx, a)
			}
			rightEdge := g.x + g.width
			if !refFinite32(rightEdge) {
				rightEdge = math.MaxFloat32
				if float64(g.x)+float64(g.width) < 0 {
					rightEdge = -math.MaxFloat32
				}
			}
			var halfAboveULP float64
			if rightEdge == math.MaxFloat32 {
				halfAboveULP = 0.5 * (float64(math.MaxFloat32) - float64(math.Nextafter32(math.MaxFloat32, 0)))
			} else {
				halfAboveULP = 0.5 * (float64(math.Nextafter32(rightEdge, float32(math.Inf(1)))) - float64(rightEdge))
			}
			for _, idx := range sampleIdx {
				box := g.Rect(idx)
				if !refFinite32(box.X) || !refFinite32(box.Y) || !refFinite32(box.W) || !refFinite32(box.H) {
					t.Fatalf("Rect(%d) non-finite: %+v (layout=%+v rect=%+v geom=%+v)", idx, box, layout, r, g)
				}
				if box.W < 0 || box.H < 0 {
					t.Fatalf("Rect(%d) negative dimensions: %+v", idx, box)
				}
				if !refFinite32(box.X+box.W) || box.X+box.W > rightEdge {
					t.Fatalf("Rect(%d) X+W=%v exceeded rightEdge=%v: %+v", idx, box.X+box.W, rightEdge, box)
				}
				if float64(box.X)+float64(box.W) > float64(rightEdge)+halfAboveULP {
					t.Fatalf("Rect(%d)=%+v exceeded rightEdge=%v beyond 0.5 ULP", idx, box, rightEdge)
				}
				cx := g.CenterX(idx)
				if !refFinite32(cx) {
					t.Fatalf("CenterX(%d) non-finite: %v (geom=%+v)", idx, cx, g)
				}
				if ax := g.AnchorX(plotW, idx, count, rtl); ax != cx {
					t.Fatalf("AnchorX matched count mismatch: %v != CenterX %v", ax, cx)
				}
			}

			// Extreme-endpoint and distinguishable-center At checks.
			if g.step > 0 && refFinite32(g.step) {
				midY := rh / 2
				if refFinite32(midY) && midY >= 0 && midY <= rh {
					rightLocal := g.originX + g.width
					if refFinite32(rightLocal) && rightLocal > g.originX && rightLocal-g.originX >= 0 && rightLocal-g.originX <= g.width {
						wantRight := count - 1
						if rtl {
							wantRight = 0
						}
						if got := g.At(rightLocal, midY); got != wantRight {
							t.Fatalf("At(rightEdge=%v, %v) = %d, want %d (count=%d rtl=%v geom=%+v)",
								rightLocal, midY, got, wantRight, count, rtl, g)
						}
					}
					if count == 2 && float64(g.step) > 0 && float64(g.CenterX(0)) != float64(g.CenterX(1)) {
						for _, idx := range []int{0, 1} {
							cx := g.CenterX(idx)
							if cx-g.originX >= 0 && cx-g.originX <= g.width {
								if got := g.At(cx, midY); got != idx {
									t.Fatalf("count=2 At(CenterX(%d)=%v, %v) = %d, want %d (geom=%+v)",
										idx, cx, midY, got, idx, g)
								}
							}
						}
					}
				}
			}

			// Moderate-range geometric containment, monotonic ordering, and hit-test round-trip.
			if count <= 128 && math.Abs(float64(rx)) < 1e4 && math.Abs(float64(ry)) < 1e4 &&
				rw > 0 && rw < 1e4 && rh > 0 && rh < 1e4 &&
				refFinite32(scale) && scale >= 0.25 && scale <= 8 {
				const tol = 1e-2
				for i := range count {
					box := g.Rect(i)
					if box.X < rx-tol || box.X+box.W > rx+rw+tol || box.Y < ry-tol || box.Y+box.H > ry+rh+tol {
						t.Fatalf("Rect(%d)=%+v escaped plot %+v", i, box, r)
					}
					if i > 0 {
						prev := g.CenterX(i - 1)
						cur := g.CenterX(i)
						if !rtl && cur < prev-1e-4 {
							t.Fatalf("LTR CenterX decreased: %d:%v -> %d:%v", i-1, prev, i, cur)
						}
						if rtl && cur > prev+1e-4 {
							t.Fatalf("RTL CenterX increased: %d:%v -> %d:%v", i-1, prev, i, cur)
						}
					}
					if g.step > 1e-3 && float32(count) <= rw*scale {
						if hit := g.At(g.CenterX(i), rh/2); hit != i {
							t.Fatalf("At(CenterX(%d)=%v, %v) = %d, want %d (geom=%+v)", i, g.CenterX(i), rh/2, hit, i, g)
						}
					}
				}
			}

			// Arbitrary At coordinates never panic and stay in {-1} U [0, count).
			hit := g.At(lx, ly)
			if !refFinite32(lx) || !refFinite32(ly) {
				if hit != -1 {
					t.Fatalf("At(%v, %v) = %d, want -1", lx, ly, hit)
				}
			} else if hit < -1 || hit >= count {
				t.Fatalf("At(%v, %v) = %d out of [-1, %d)", lx, ly, hit, count)
			}
		}

		// 3. Empty BarGeometry AnchorX fallback finiteness on valid finite plotW and in-range active.
		if count > 0 && count <= 256 {
			a := rawActive % count
			if a < 0 {
				a += count
			}
			var empty BarGeometry
			ax := empty.AnchorX(plotW, a, count, rtl)
			if refFinite32(plotW) && !refFinite32(ax) {
				t.Fatalf("empty.AnchorX(plotW=%v, active=%d, count=%d, rtl=%v) = %v non-finite",
					plotW, a, count, rtl, ax)
			}
		}
	})
}

func FuzzPlaceBarTooltip(f *testing.F) {
	nan32, inf32, ninf32 := float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))
	big := float32(math.MaxFloat32 * 0.75)
	half := float32(math.MaxFloat32 * 0.5)

	f.Add(float32(24), float32(120), float32(500), float32(28), float32(600), float32(400), float32(100), float32(160), float32(40), float32(8), float32(4), []byte{24, 172, 200, 24})
	f.Add(float32(24), float32(20), float32(500), float32(28), float32(600), float32(300), float32(100), float32(160), float32(40), float32(8), float32(4), []byte{24, 72, 200, 24})
	f.Add(float32(24), float32(120), float32(500), float32(28), float32(600), float32(400), float32(440), float32(160), float32(40), float32(8), float32(4), []byte{24, 80, 160, 24, 200, 152, 100, 40})
	f.Add(nan32, float32(10), inf32, float32(20), float32(400), float32(300), nan32, nan32, nan32, nan32, nan32, []byte{255, 255, 255, 255})
	f.Add(big, big, half, half, big, big, half, float32(160), half, half, half, []byte{254, 254, 254, 254})
	f.Add(-big, -big, half, float32(20), float32(0), float32(0), -half, float32(160), float32(0), float32(8), half, []byte{})
	f.Add(ninf32, ninf32, float32(-5), float32(-5), float32(-10), float32(-10), inf32, float32(-1), float32(-1), float32(-2), float32(-2), []byte{10, 20, 30, 40})

	f.Fuzz(func(t *testing.T, px, py, pw, ph, winW, winH, anchorX, panelW, panelH, edge, gap float32, rawAvoid []byte) {
		plot := Rect{X: px, Y: py, W: pw, H: ph}
		nAvoid := min(len(rawAvoid)/4, 8)
		avoid := make([]Rect, nAvoid)
		decodeVal := func(b byte) float32 {
			switch b {
			case 253:
				return float32(math.NaN())
			case 254:
				return float32(math.MaxFloat32 * 0.75)
			case 255:
				return float32(math.Inf(1))
			default:
				return float32(int(b)*4 - 60)
			}
		}
		for i := range nAvoid {
			avoid[i] = Rect{
				X: decodeVal(rawAvoid[4*i]),
				Y: decodeVal(rawAvoid[4*i+1]),
				W: decodeVal(rawAvoid[4*i+2]),
				H: decodeVal(rawAvoid[4*i+3]),
			}
		}
		avoidSnap := slices.Clone(avoid)

		got := PlaceBarTooltip(plot, winW, winH, anchorX, panelW, panelH, edge, gap, avoid)

		// Avoid slice must not be mutated (compare raw float32 bits so NaN matches NaN).
		equalRectBits := func(a, b []Rect) bool {
			if len(a) != len(b) {
				return false
			}
			for i := range a {
				if math.Float32bits(a[i].X) != math.Float32bits(b[i].X) ||
					math.Float32bits(a[i].Y) != math.Float32bits(b[i].Y) ||
					math.Float32bits(a[i].W) != math.Float32bits(b[i].W) ||
					math.Float32bits(a[i].H) != math.Float32bits(b[i].H) {
					return false
				}
			}
			return true
		}
		if !equalRectBits(avoid, avoidSnap) {
			t.Fatal("PlaceBarTooltip mutated avoidRects slice")
		}

		// All outputs must always be finite and MaxWidth in (0, 260].
		if !refFinite32(got.Left) || !refFinite32(got.Top) || !refFinite32(got.MaxWidth) {
			t.Fatalf("PlaceBarTooltip non-finite output: %+v", got)
		}
		if got.MaxWidth <= 0 || got.MaxWidth > 260 {
			t.Fatalf("PlaceBarTooltip MaxWidth=%v out of (0,260]", got.MaxWidth)
		}
		if refFinite32(pw) && pw > 0 && got.MaxWidth > min(float32(260), pw)+1e-5 {
			t.Fatalf("PlaceBarTooltip MaxWidth=%v exceeded plot.W=%v", got.MaxWidth, pw)
		}

		// Poisoned invalid avoid rects (NaN / non-positive dims) must be ignored identically.
		withInvalid := append(slices.Clone(avoid),
			Rect{X: float32(math.NaN()), Y: 0, W: 50, H: 50},
			Rect{X: 0, Y: 0, W: 0, H: 50},
			Rect{X: 0, Y: 0, W: 50, H: -10},
		)
		if got2 := PlaceBarTooltip(plot, winW, winH, anchorX, panelW, panelH, edge, gap, withInvalid); got2 != got {
			t.Fatalf("invalid avoidRects changed placement: %+v -> %+v", got, got2)
		}

		// Viewport clamping invariant on moderate finite inputs.
		if refFinite32(winW) && winW > 0 && winW < 1e5 &&
			refFinite32(edge) && edge >= 0 && edge < 1e4 &&
			refFinite32(panelW) && panelW >= 0 && panelW < 1e5 {
			w := got.MaxWidth
			if panelW > 0 && panelW < w {
				w = panelW
			}
			const tol = 1e-2
			if 2*edge+w <= winW {
				if got.Left < edge-tol || got.Left+w > winW-edge+tol {
					t.Fatalf("Left=%v (w=%v) escaped horizontal viewport [%v, %v]", got.Left, w, edge, winW-edge)
				}
			} else if math.Abs(float64(got.Left-edge)) > tol {
				t.Fatalf("tight horizontal viewport Left=%v, want edge=%v", got.Left, edge)
			}
		}
		if refFinite32(winH) && winH > 0 && winH < 1e5 &&
			refFinite32(panelH) && panelH > 0 && panelH < 1e5 &&
			refFinite32(edge) && edge >= 0 && edge < 1e4 {
			const tol = 1e-2
			if 2*edge+panelH <= winH {
				if got.Top < edge-tol || got.Top+panelH > winH-edge+tol {
					t.Fatalf("Top=%v (panelH=%v) escaped vertical viewport [%v, %v]", got.Top, panelH, edge, winH-edge)
				}
			} else if math.Abs(float64(got.Top-edge)) > tol {
				t.Fatalf("tight vertical viewport Top=%v, want edge=%v", got.Top, edge)
			}
		}

		// Independent side-selection oracle on clean roomy layout with one unambiguous legend.
		if refFinite32(px) && refFinite32(py) && refFinite32(pw) && refFinite32(ph) &&
			px >= 0 && px <= 400 && py >= 120 && py <= 300 && pw >= 60 && pw <= 500 && ph >= 10 && ph <= 60 &&
			refFinite32(panelH) && panelH >= 10 && panelH <= 80 &&
			refFinite32(edge) && edge >= 0 && edge <= 20 &&
			refFinite32(gap) && gap >= 0 && gap <= 20 {
			roomyW, roomyH := float32(1200), float32(900)
			belowLegend := []Rect{{X: px, Y: py + ph + 12, W: pw, H: 24}}
			aboveLegend := []Rect{{X: px, Y: py - 36, W: pw, H: 24}}
			sideLegend := []Rect{{X: px + pw + 20, Y: py + ph + 12, W: 80, H: 24}}

			plBelow := PlaceBarTooltip(plot, roomyW, roomyH, anchorX, panelW, panelH, edge, gap, belowLegend)
			if !plBelow.AbovePlot {
				t.Fatalf("legend strictly below roomy plot did not flip AbovePlot: %+v", plBelow)
			}
			plAbove := PlaceBarTooltip(plot, roomyW, roomyH, anchorX, panelW, panelH, edge, gap, aboveLegend)
			if plAbove.AbovePlot {
				t.Fatalf("legend strictly above roomy plot flipped AbovePlot: %+v", plAbove)
			}
			plSide := PlaceBarTooltip(plot, roomyW, roomyH, anchorX, panelW, panelH, edge, gap, sideLegend)
			if plSide.AbovePlot {
				t.Fatalf("horizontally disjoint legend flipped AbovePlot: %+v", plSide)
			}
		}
	})
}

func FuzzInspectionStateMachine(f *testing.F) {
	f.Add([]byte{0, 1, 1, 1, 1, 2, 4, 0, 3, 3, 2, 4, 2, 3, 5, 6, 0, 0, 8, 3, 0})
	f.Add([]byte{3, 2, 1, 6, 0, 0, 3, 4, 1, 3, 2, 0, 3, 4, 2, 8, 4, 0, 8, 0, 0})
	f.Add([]byte{5, 0, 0, 5, 0, 1, 7, 0, 1, 5, 0, 1, 7, 0, 0, 4, 0, 2, 6, 0, 0})
	f.Add([]byte{})

	ids := []string{"", "normal", "degraded", "offline", "maintenance", "unknown"}

	f.Fuzz(func(t *testing.T, ops []byte) {
		var insp Inspection

		// Independent reference model.
		type slot struct {
			owner uint64
			id    string
		}
		var (
			refPinned      string
			refLegendHover slot
			refLegendFocus slot
			refBarHover    slot
			refBarFocus    slot
			refSuppress    bool
		)
		modelSet := func(s *slot, owner uint64, id string) bool {
			if id == "" {
				if s.owner != owner {
					return false
				}
				changed := s.id != ""
				*s = slot{}
				return changed
			}
			next := slot{owner, id}
			changed := next != *s
			*s = next
			return changed
		}
		modelActive := func() string {
			if refLegendHover.id != "" {
				return refLegendHover.id
			}
			if !refSuppress && refLegendFocus.id != "" {
				return refLegendFocus.id
			}
			return refPinned
		}
		modelHighlight := func() (string, bool) {
			if a := modelActive(); a != "" {
				return a, true
			}
			if refBarHover.id != "" {
				return refBarHover.id, false
			}
			return refBarFocus.id, false
		}
		modelDismissible := func() bool {
			return refPinned != "" || (refLegendFocus.id != "" && !refSuppress)
		}

		checkSync := func(step int, label string) {
			if insp.Pinned() != refPinned {
				t.Fatalf("step %d (%s): Pinned=%q want %q", step, label, insp.Pinned(), refPinned)
			}
			if insp.Active() != modelActive() {
				t.Fatalf("step %d (%s): Active=%q want %q", step, label, insp.Active(), modelActive())
			}
			if insp.Dismissible() != modelDismissible() {
				t.Fatalf("step %d (%s): Dismissible=%v want %v", step, label, insp.Dismissible(), modelDismissible())
			}
			gotH, gotF := insp.Highlight()
			wantH, wantF := modelHighlight()
			if gotH != wantH || gotF != wantF {
				t.Fatalf("step %d (%s): Highlight=(%q,%v) want (%q,%v)", step, label, gotH, gotF, wantH, wantF)
			}
		}

		checkSync(-1, "init")
		maxSteps := min(len(ops)/3, 80)
		for step := range maxSteps {
			op := ops[3*step] % 9
			owner := uint64(ops[3*step+1] % 5) // covers 0..4
			id := ids[int(ops[3*step+2])%len(ids)]
			switch op {
			case 0:
				got := insp.SetBarHover(owner, id)
				want := modelSet(&refBarHover, owner, id)
				if got != want {
					t.Fatalf("step %d SetBarHover(%d,%q)=%v want %v", step, owner, id, got, want)
				}
			case 1:
				got := insp.SetBarFocus(owner, id)
				want := modelSet(&refBarFocus, owner, id)
				if got != want {
					t.Fatalf("step %d SetBarFocus(%d,%q)=%v want %v", step, owner, id, got, want)
				}
			case 2:
				got := insp.SetLegendHover(owner, id)
				want := modelSet(&refLegendHover, owner, id)
				if got != want {
					t.Fatalf("step %d SetLegendHover(%d,%q)=%v want %v", step, owner, id, got, want)
				}
			case 3:
				got := insp.SetLegendFocus(owner, id)
				if id != "" && refLegendFocus.id != id || id == "" && refLegendFocus.owner == owner {
					refSuppress = false
				}
				want := modelSet(&refLegendFocus, owner, id)
				if got != want {
					t.Fatalf("step %d SetLegendFocus(%d,%q)=%v want %v", step, owner, id, got, want)
				}
			case 4:
				insp.SetPinned(id)
				refPinned = id
				if id != "" {
					refSuppress = false
				}
			case 5:
				insp.TogglePin(id)
				if id != "" {
					refSuppress = false
					if refPinned == id {
						refPinned = ""
					} else {
						refPinned = id
					}
				}
			case 6:
				got := insp.Dismiss()
				want := modelDismissible()
				refPinned = ""
				if refLegendFocus.id != "" {
					refSuppress = true
				}
				if got != want {
					t.Fatalf("step %d Dismiss=%v want %v", step, got, want)
				}
				// Second Dismiss must always be a no-op.
				if insp.Dismiss() {
					t.Fatalf("step %d second Dismiss returned true", step)
				}
			case 7:
				if ops[3*step+1]&1 == 0 {
					insp.Reconcile(nil)
					refPinned = ""
				} else {
					keep := id
					insp.Reconcile(func(cand string) bool { return cand == keep })
					if refPinned != keep {
						refPinned = ""
					}
				}
			case 8:
				got := insp.ReleaseOwner(owner)
				var want bool
				if owner != 0 {
					c1 := modelSet(&refBarHover, owner, "")
					c2 := modelSet(&refBarFocus, owner, "")
					c3 := modelSet(&refLegendHover, owner, "")
					if refLegendFocus.owner == owner {
						refSuppress = false
					}
					c4 := modelSet(&refLegendFocus, owner, "")
					want = c1 || c2 || c3 || c4
				}
				if got != want {
					t.Fatalf("step %d ReleaseOwner(%d)=%v want %v", step, owner, got, want)
				}
				// Second ReleaseOwner must always be idempotent.
				if insp.ReleaseOwner(owner) {
					t.Fatalf("step %d second ReleaseOwner(%d) returned true", step, owner)
				}
			}
			checkSync(step, "after-op")
		}
	})
}

func FuzzSavesAndSession(f *testing.F) {
	f.Add([]byte{1, 0, 1, 0, 1, 1, 2, 0, 5, 0, 0, 2, 2, 0, 3, 4, 0, 0}, "idle", true, uint8(1), "shell", "  zsh\t")
	f.Add([]byte{1, 0, 1, 2, 1, 3, 2, 2, 3, 2, 0, 4, 3, 0, 0, 1, 0, 1}, "interrupting", false, uint8(2), "agent", "ignored")
	f.Add([]byte{1, 0, 5, 2, 0, 5, 0, 0, 0, 1, 0, 1, 2, 0, 3}, "unknown-tone", true, uint8(99), "shell", "\u2003\t\n")
	f.Add([]byte{4, 0, 0, 0, 0, 0, 1, 0, 0, 2, 0, 3}, "\xff\xfe", false, uint8(0), "\xff", "\xff\xfe")

	f.Fuzz(func(t *testing.T, ops []byte, rawTone string, unread bool, rawSat uint8, kind, profile string) {
		if len(rawTone) > 64 {
			rawTone = rawTone[:64]
		}
		if len(kind) > 64 {
			kind = kind[:64]
		}
		if len(profile) > 256 {
			profile = profile[:256]
		}

		// Part A: Saves state machine against independent reference oracle.
		var saves Saves
		var (
			refClosed  bool
			refUnknown bool
			refPending Request
			refValue   string
			hasPending bool
			lastReqID  uint64
			history    []Request
		)
		refs := []PreferenceRef{
			{Target: "t1", Window: "w1", Scope: "s1", Source: "a"},
			{Target: "t2", Window: "w1", Scope: "s1", Source: "b"},
		}
		fields := []string{"mode", "theme"}
		states := []SaveState{unchanged, Unsaved, saving, Confirmed, SaveFailed, SaveUnknown, SaveState(99)}

		maxSteps := min(len(ops)/3, 64)
		version := uint64(1)
		for step := range maxSteps {
			op := ops[3*step] % 5
			arg1 := ops[3*step+1]
			arg2 := ops[3*step+2]
			callerState := states[int(arg2)%len(states)]
			ref := refs[int(arg1)&1]
			field := fields[int(arg1>>1)&1]

			switch op {
			case 0: // Edit
				gotSt, gotOK := saves.Edit(callerState)
				var wantSt SaveState
				var wantOK bool
				if refClosed {
					wantSt, wantOK = callerState, false
				} else if refUnknown || callerState == SaveUnknown {
					wantSt, wantOK = SaveUnknown, true
				} else {
					wantSt, wantOK = Unsaved, true
				}
				if gotSt != wantSt || gotOK != wantOK {
					t.Fatalf("step %d Edit(%v)=(%v,%v) want (%v,%v)", step, callerState, gotSt, gotOK, wantSt, wantOK)
				}
				if gotOK {
					version++
				}
			case 1: // Begin
				val := "v-" + string(rune('a'+(step%26)))
				gotReq, gotOK := saves.Begin(ref, field, "save", version, val, callerState)
				wantOK := !refClosed && !refUnknown && callerState != SaveUnknown
				if gotOK != wantOK {
					t.Fatalf("step %d Begin ok=%v want %v", step, gotOK, wantOK)
				}
				if gotOK {
					if gotReq.Request == 0 || gotReq.Request <= lastReqID {
						t.Fatalf("step %d non-monotonic Request ID %d <= %d", step, gotReq.Request, lastReqID)
					}
					wantReq := Request{
						Ref:       ref,
						Field:     field,
						Operation: "save",
						Version:   version,
						Request:   gotReq.Request,
					}
					if gotReq != wantReq {
						t.Fatalf("step %d Begin returned %+v, want %+v", step, gotReq, wantReq)
					}
					lastReqID = gotReq.Request
					refPending = wantReq
					refValue = val
					hasPending = true
					history = append(history, wantReq)
				} else if gotReq != (Request{}) {
					t.Fatalf("step %d rejected Begin returned non-zero %+v", step, gotReq)
				}
			case 2: // Receive (valid, stale, zero, or tampered)
				var req Request
				switch arg1 % 5 {
				case 0:
					req = refPending
				case 1:
					if len(history) > 0 {
						req = history[int(arg2)%len(history)]
					}
				case 2:
					req = refPending
					req.Version++
				case 3:
					req = refPending
					req.Operation = "tampered"
				case 4:
					req = Request{}
				}
				recvRef := ref
				recvField := field
				if arg1%5 == 0 && hasPending && arg2&1 == 0 {
					recvRef = refPending.Ref
					recvField = refPending.Field
				}
				gotRec, gotOK := saves.Receive(req, recvRef, recvField, version, callerState)

				validOutcome := callerState == Confirmed || callerState == SaveFailed || callerState == SaveUnknown
				wantOK := !refClosed && hasPending && req.Request != 0 && req == refPending &&
					req.Ref == recvRef && req.Field == recvField && validOutcome
				if gotOK != wantOK {
					t.Fatalf("step %d Receive ok=%v want %v (req=%+v pending=%+v state=%v)",
						step, gotOK, wantOK, req, refPending, callerState)
				}
				if gotOK {
					wantRec := Receipt{State: callerState, Current: req.Version == version}
					if callerState == Confirmed {
						wantRec.Value = refValue
					}
					if callerState == SaveUnknown {
						refUnknown = true
					} else {
						refUnknown = false
						refPending = Request{}
						refValue = ""
						hasPending = false
						if !wantRec.Current {
							wantRec.State = Unsaved
						}
					}
					if gotRec != wantRec {
						t.Fatalf("step %d Receive receipt=%+v want %+v", step, gotRec, wantRec)
					}
				} else if gotRec != (Receipt{}) {
					t.Fatalf("step %d rejected Receive returned non-zero receipt %+v", step, gotRec)
				}
			case 3: // Advance version (simulates subsequent draft edit)
				version++
			case 4: // Close (only on high byte bit to avoid closing immediately on every seed)
				if arg1&0x03 == 0 {
					saves.Close()
					refClosed = true
					refUnknown = false
					refPending = Request{}
					refValue = ""
					hasPending = false
				}
			}

			if saves.Closed() != refClosed {
				t.Fatalf("step %d Closed=%v want %v", step, saves.Closed(), refClosed)
			}
			if saves.Pending() != refPending {
				t.Fatalf("step %d Pending=%+v want %+v", step, saves.Pending(), refPending)
			}
		}

		// Part B: Session Tone and RuntimeText invariants + independent oracles.
		tone := Tone(rawTone)
		if tone.HasUnread(unread) != (unread || tone == Unread) {
			t.Fatalf("Tone(%q).HasUnread(%v) mismatch", tone, unread)
		}
		eff := tone.Effective(unread)
		knownTones := map[Tone]bool{
			Idle: true, Running: true, Waiting: true, Interrupting: true,
			Agents: true, Unread: true, Hibernated: true, Offline: true,
			Unknown: true, Error: true,
		}
		if !knownTones[eff] {
			t.Fatalf("Tone(%q).Effective(%v) = %q not a known Tone", tone, unread, eff)
		}
		wantEff := Unknown
		if tone == Idle && unread {
			wantEff = Unread
		} else if knownTones[tone] {
			wantEff = tone
		}
		if eff != wantEff {
			t.Fatalf("Tone(%q).Effective(%v) = %q, want %q", tone, unread, eff, wantEff)
		}
		if eff.Effective(false) != eff || eff.Effective(unread) != eff {
			t.Fatalf("Effective not idempotent on %q (unread=%v -> %q)", tone, unread, eff)
		}
		wantBlank := eff == Idle || eff == Unread || eff == Hibernated || eff == Offline
		if eff.MinimalBlank() != wantBlank {
			t.Fatalf("Tone(%q).MinimalBlank() = %v, want %v", eff, eff.MinimalBlank(), wantBlank)
		}

		sat := Saturation(rawSat)
		dot := eff.Dot(sat)
		wantPhase := eff
		if wantPhase == Interrupting {
			wantPhase = Running
		}
		wantChromatic := wantPhase == Running || wantPhase == Agents || wantPhase == Unread || wantPhase == Waiting || wantPhase == Error
		wantMarkMix, wantPauseMix := float32(1), float32(1)
		if sat == Soft {
			wantPauseMix = 0.65
			if wantChromatic {
				wantMarkMix = 0.50
				if wantPhase == Waiting || wantPhase == Error {
					wantMarkMix = 0.72
				}
			}
		}
		wantDot := Dot{
			Tone:       wantPhase,
			Chromatic:  wantChromatic,
			Monochrome: sat == Monochrome,
			MarkMix:    wantMarkMix,
			PauseMix:   wantPauseMix,
		}
		if dot != wantDot || !refFinite32(dot.MarkMix) || !refFinite32(dot.PauseMix) {
			t.Fatalf("Tone(%q).Dot(%d) = %+v, want %+v", eff, sat, dot, wantDot)
		}

		gotRT := RuntimeText(kind, profile)
		var wantRT string
		switch kind {
		case "agent":
			wantRT = "Agent"
		case "cli":
			wantRT = "CLI"
		case "exec":
			wantRT = "Exec"
		case "shell":
			if trimmed := strings.TrimSpace(profile); trimmed != "" {
				wantRT = trimmed
			} else {
				wantRT = "Shell"
			}
		}
		if gotRT != wantRT {
			t.Fatalf("RuntimeText(%q, %q) = %q, want %q", kind, profile, gotRT, wantRT)
		}
	})
}
