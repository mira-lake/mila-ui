package statuscore

import (
	"math"
	"testing"
)

func TestBarGeometryPaintingAndHitTesting(t *testing.T) {
	r := Rect{X: .25, Y: 4, W: 15.5, H: 20}
	for _, rtl := range []bool{false, true} {
		layout := BarLayout{Count: 4, Scale: 2, VisualHeight: 8, MicroRadius: 3, GapWidth: 1, RTL: rtl}
		g := layout.Geometry(r)
		if g.Count() != 4 || g.Radius != 1.5 {
			t.Fatalf("geometry = %+v", g)
		}
		for i := 0; i < g.Count(); i++ {
			slot := i
			if rtl {
				slot = 3 - i
			}
			want := Rect{X: .5 + float32(slot)*4, Y: 10, W: 3, H: 8}
			if box := g.Rect(i); box != want {
				t.Fatalf("rect %d, rtl=%t: %+v, want %+v", i, rtl, box, want)
			}
			cx := want.X - r.X + want.W/2
			if g.CenterX(i) != cx || g.AnchorX(r.W, i, 4, rtl) != cx || g.At(cx, 10) != i {
				t.Errorf("center/hit mismatch at %d", i)
			}
		}
		for _, tc := range []struct {
			x    float32
			slot int
		}{{.25, 0}, {3.74, 0}, {3.75, 1}, {15.25, 3}} {
			want := tc.slot
			if rtl {
				want = 3 - want
			}
			if got := g.At(tc.x, 20); got != want {
				t.Errorf("hit %.2f = %d, want %d", tc.x, got, want)
			}
		}
		if g.At(0, 0) != -1 || g.At(16, 0) != -1 || g.At(1, -1) != -1 || g.At(1, 21) != -1 || g.Rect(4) != (Rect{}) || g.CenterX(-1) != 0 {
			t.Fatal("out of bounds geometry")
		}
		r2 := r
		r2.Y += 10
		if layout.Geometry(r2).Rect(0).Y != 20 {
			t.Fatal("vertical origin did not shift paint rect")
		}
	}
}

func TestBarGeometryDensityAndFallbacks(t *testing.T) {
	for _, scale := range []float32{-1, 0, float32(math.NaN()), float32(math.Inf(1))} {
		g := BarLayout{Count: 1, Scale: scale, VisualHeight: 50, GapWidth: 1}.Geometry(Rect{W: 3, H: 8})
		if g.Rect(0) != (Rect{W: 3, H: 8}) {
			t.Errorf("scale %v, rect %+v", scale, g.Rect(0))
		}
	}
	for _, tc := range []struct {
		n                   int
		width, gap, wantGap float32
	}{
		{1, 4, 2, 0}, {3, 12, 2, 2}, {3, 8, 2, 1}, {4, 6, 2, 0}, {4, 12, .1, 1}, {7, 3, 2, 0},
	} {
		g := BarLayout{Count: tc.n, Scale: 1, VisualHeight: 4, MicroRadius: 2, GapWidth: tc.gap}.Geometry(Rect{W: tc.width, H: 4})
		if g.gap != tc.wantGap {
			t.Errorf("count %d, width %v: gap %v, want %v", tc.n, tc.width, g.gap, tc.wantGap)
		}
		for i := 0; i < tc.n; i++ {
			box := g.Rect(i)
			if box.X < 0 || box.W < 1 || box.X+box.W > tc.width || g.At(g.CenterX(i), 2) != i {
				t.Errorf("count %d index %d: box %+v", tc.n, i, box)
			}
		}
		if tc.width < float32(tc.n) && g.Radius != 0 {
			t.Error("dense strip has rounded bars")
		}
	}
	for _, r := range []Rect{{H: 2}, {W: 2}, {X: .2, W: .3, H: 1}} {
		g := BarLayout{Count: 1, Scale: 1}.Geometry(r)
		if g.Count() != 0 || g.At(0, 0) != -1 {
			t.Fatalf("empty geometry %+v", g)
		}
	}
	var empty BarGeometry
	if empty.AnchorX(100, 0, 5, false) != 10 || empty.AnchorX(100, 0, 5, true) != 90 {
		t.Error("fallback anchor order")
	}
}

func TestBarHeight(t *testing.T) {
	for _, tc := range []struct {
		height         float32
		compact, block bool
		want           float32
	}{
		{0, false, false, 20}, {-1, true, false, 16}, {float32(math.NaN()), true, true, 10},
		{float32(math.Inf(1)), false, true, 13}, {2, false, false, 8}, {90, true, true, 64}, {18, false, true, 18},
	} {
		if got := BarHeight(tc.height, tc.compact, tc.block); got != tc.want {
			t.Errorf("height %+v = %v", tc, got)
		}
	}
}

func TestPlaceBarTooltipAvoidsLegendsAndClampsEdges(t *testing.T) {
	plot := Rect{X: 24, Y: 120, W: 500, H: 28}
	bothCrowded := []Rect{{X: 24, Y: 80, W: 160, H: 24}, {X: 400, Y: 152, W: 100, H: 40}}
	for _, tc := range []struct {
		name      string
		plot      Rect
		winW, h   float32
		anchorX   float32
		avoid     []Rect
		wantAbove bool
		wantTop   float32
	}{
		{"no-legend", plot, 600, 400, 100, nil, false, 152},
		{"legend-below", plot, 600, 400, 100, []Rect{{X: 24, Y: 172, W: 500, H: 24}}, true, 76},
		{"top-edge-legend-below", Rect{X: 24, Y: 20, W: 500, H: 28}, 600, 300, 100, []Rect{{X: 24, Y: 72, W: 500, H: 24}}, false, 52},
		{"legend-above", plot, 600, 400, 100, []Rect{{X: 24, Y: 80, W: 500, H: 24}}, false, 152},
		{"side-legend", plot, 700, 400, 100, []Rect{{X: 540, Y: 152, W: 120, H: 24}}, false, 152},
		{"both-crowded-clear-below", plot, 600, 400, 80, bothCrowded, false, 152},
		{"both-crowded-clear-above", plot, 600, 400, 440, bothCrowded, true, 76},
	} {
		got := PlaceBarTooltip(tc.plot, tc.winW, tc.h, tc.anchorX, 160, 40, 8, 4, tc.avoid)
		if got.AbovePlot != tc.wantAbove || got.Top != tc.wantTop {
			t.Errorf("%s: got %+v, want above=%t top=%.0f", tc.name, got, tc.wantAbove, tc.wantTop)
		}
	}
	got := PlaceBarTooltip(Rect{X: 24, Y: 36, W: 300, H: 28}, 400, 100, 150, 160, 40, 8, 4, []Rect{{X: 24, Y: 70, W: 300, H: 20}})
	if got.Top < 8 || got.Top+40 > 92 {
		t.Fatalf("tight viewport escaped edges: %+v", got)
	}
}

func TestBarGeometryAtAndTooltipRejectNonFiniteInputs(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))

	// At must return -1 for NaN/Inf coordinates in both LTR and RTL.
	gLTR := BarLayout{Count: 5, Scale: 1, VisualHeight: 16}.Geometry(Rect{X: 0, Y: 0, W: 100, H: 20})
	gRTL := BarLayout{Count: 5, Scale: 1, VisualHeight: 16, RTL: true}.Geometry(Rect{X: 0, Y: 0, W: 100, H: 20})
	for _, bad := range []float32{nan, inf, -inf} {
		if got := gLTR.At(bad, 10); got != -1 {
			t.Fatalf("gLTR.At(%v, 10) = %d, want -1", bad, got)
		}
		if got := gLTR.At(10, bad); got != -1 {
			t.Fatalf("gLTR.At(10, %v) = %d, want -1", bad, got)
		}
		if got := gRTL.At(bad, bad); got != -1 {
			t.Fatalf("gRTL.At(%v, %v) = %d, want -1", bad, bad, got)
		}
	}

	// Geometry must reject non-finite rects and sanitize non-finite layout dimensions.
	if g := (BarLayout{Count: 4, Scale: 1, VisualHeight: 16}).Geometry(Rect{X: nan, Y: 0, W: 100, H: 20}); g.Count() != 0 {
		t.Fatalf("Geometry(X=NaN) Count = %d, want 0", g.Count())
	}
	if g := (BarLayout{Count: 4, Scale: 1, VisualHeight: 16}).Geometry(Rect{X: 0, Y: 0, W: inf, H: 20}); g.Count() != 0 {
		t.Fatalf("Geometry(W=+Inf) Count = %d, want 0", g.Count())
	}
	gSan := BarLayout{Count: 4, Scale: 1, VisualHeight: nan, MicroRadius: nan, GapWidth: nan}.Geometry(Rect{X: 0, Y: 0, W: 100, H: 20})
	r0 := gSan.Rect(0)
	if math.IsNaN(float64(r0.Y)) || math.IsNaN(float64(r0.H)) || math.IsNaN(float64(gSan.Radius)) {
		t.Fatalf("Geometry leaked NaN from layout fields: rect=%+v radius=%v", r0, gSan.Radius)
	}

	// PlaceBarTooltip must return finite coordinates even on non-finite inputs.
	tp := PlaceBarTooltip(Rect{X: nan, Y: 10, W: inf, H: 20}, 400, 300, nan, nan, nan, nan, nan, []Rect{{X: nan, Y: 10, W: 20, H: 20}})
	if math.IsNaN(float64(tp.Left)) || math.IsNaN(float64(tp.Top)) || math.IsNaN(float64(tp.MaxWidth)) ||
		math.IsInf(float64(tp.Left), 0) || math.IsInf(float64(tp.Top), 0) || math.IsInf(float64(tp.MaxWidth), 0) {
		t.Fatalf("PlaceBarTooltip leaked non-finite values: %+v", tp)
	}
}

func TestPlaceBarTooltipSaturatesExtremeFiniteCoordinates(t *testing.T) {
	big := float32(math.MaxFloat32 * 0.75)
	half := float32(math.MaxFloat32 * 0.5)
	cases := []struct {
		name      string
		plot      Rect
		winW      float32
		winH      float32
		anchorX   float32
		panelW    float32
		panelH    float32
		edge      float32
		gap       float32
		avoidRect []Rect
	}{
		{
			name:    "positive-overflow-unbounded",
			plot:    Rect{X: big, Y: big, W: half, H: half},
			anchorX: half,
			panelW:  160,
			panelH:  40,
			edge:    8,
			gap:     half,
			avoidRect: []Rect{
				{X: big, Y: big, W: half, H: half},
			},
		},
		{
			name:    "positive-overflow-panelH-zero",
			plot:    Rect{X: big, Y: big, W: half, H: half},
			anchorX: half,
			panelW:  160,
			panelH:  0,
			edge:    8,
			gap:     half,
		},
		{
			name:    "negative-overflow-above",
			plot:    Rect{X: -big, Y: -big, W: half, H: 20},
			anchorX: -half,
			panelW:  160,
			panelH:  half,
			edge:    8,
			gap:     half,
			avoidRect: []Rect{
				{X: -big, Y: -big + 30, W: half, H: half},
			},
		},
		{
			name:    "large-viewport-and-avoid-overlap",
			plot:    Rect{X: big, Y: big, W: half, H: half},
			winW:    big,
			winH:    big,
			anchorX: half,
			panelW:  160,
			panelH:  half,
			edge:    half,
			gap:     half,
			avoidRect: []Rect{
				{X: big, Y: -big, W: half, H: half},
				{X: big, Y: big, W: half, H: half},
			},
		},
	}

	isFinite := func(v float32) bool {
		f := float64(v)
		return !math.IsNaN(f) && !math.IsInf(f, 0)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := PlaceBarTooltip(tc.plot, tc.winW, tc.winH, tc.anchorX, tc.panelW, tc.panelH, tc.edge, tc.gap, tc.avoidRect)
			if !isFinite(got.Left) || !isFinite(got.Top) || !isFinite(got.MaxWidth) {
				t.Fatalf("PlaceBarTooltip(%s) returned non-finite placement: %+v", tc.name, got)
			}
		})
	}
}

func TestBarGeometryAndAnchorXGuardExtremeFiniteOverflow(t *testing.T) {
	isFinite := func(v float32) bool {
		f := float64(v)
		return !math.IsNaN(f) && !math.IsInf(f, 0)
	}

	// Empty BarGeometry.AnchorX must not overflow intermediate plotW * (slot + 0.5).
	var empty BarGeometry
	for _, tc := range []struct {
		plotW         float32
		active, count int
		rtl           bool
	}{
		{1e38, 50, 100, false},
		{1e38, 5, 10, true},
		{math.MaxFloat32, 4, 5, false},
		{float32(math.NaN()), 0, 5, false},
		{float32(math.Inf(1)), 0, 5, false},
	} {
		got := empty.AnchorX(tc.plotW, tc.active, tc.count, tc.rtl)
		if !isFinite(got) {
			t.Errorf("empty.AnchorX(%v, %d, %d, %v) = %v, want finite", tc.plotW, tc.active, tc.count, tc.rtl, got)
		}
	}

	// Extreme finite Y + H must not produce +Inf barY in BarLayout.Geometry.
	g := BarLayout{Count: 4, Scale: 1, VisualHeight: 0}.Geometry(Rect{X: 0, Y: 3e38, W: 100, H: 2e38})
	if g.Count() > 0 {
		box := g.Rect(0)
		if !isFinite(box.X) || !isFinite(box.Y) || !isFinite(box.W) || !isFinite(box.H) {
			t.Errorf("extreme Y+H Geometry.Rect(0) = %+v, want finite", box)
		}
	}

	// Trailing-slot Rect must clip right edge even when x+w overflows float32.
	for _, rtl := range []bool{false, true} {
		gMax := BarLayout{Count: 10, Scale: 1, VisualHeight: 10, RTL: rtl}.Geometry(Rect{W: math.MaxFloat32, H: 20})
		last := 9
		if rtl {
			last = 0
		}
		box := gMax.Rect(last)
		if !isFinite(box.X+box.W) || float64(box.X)+float64(box.W) > float64(math.MaxFloat32) {
			t.Errorf("rtl=%v last Rect(%d)=%+v overflowed right edge (x+w=%v)", rtl, last, box, box.X+box.W)
		}
	}

	// At must not wrap or collapse on huge gap or MaxInt count.
	for _, rtl := range []bool{false, true} {
		gGap := BarLayout{Count: 2, Scale: 1, VisualHeight: 10, GapWidth: 2e38, RTL: rtl}.Geometry(Rect{W: math.MaxFloat32, H: 20})
		for _, idx := range []int{0, 1} {
			if got := gGap.At(gGap.CenterX(idx), 10); got != idx {
				t.Errorf("huge gap rtl=%v At(CenterX(%d)=%v) = %d, want %d", rtl, idx, gGap.CenterX(idx), got, idx)
			}
		}
		gHuge := BarLayout{Count: math.MaxInt, Scale: 1, VisualHeight: 10, RTL: rtl}.Geometry(Rect{W: 100, H: 20})
		wantRight := math.MaxInt - 1
		if rtl {
			wantRight = 0
		}
		if got := gHuge.At(100, 10); got != wantRight {
			t.Errorf("MaxInt count rtl=%v At(100, 10) = %d, want %d", rtl, got, wantRight)
		}
		gOffset := BarLayout{Count: math.MaxInt, Scale: .25, VisualHeight: 10, RTL: rtl}.Geometry(Rect{X: .01, W: 8, H: 20})
		if got := gOffset.At(7.99, 10); got != wantRight {
			t.Errorf("MaxInt fractional origin rtl=%v At(7.99, 10) = %d, want %d", rtl, got, wantRight)
		}
		gSubnormal := BarLayout{Count: math.MaxInt, Scale: 1e27, VisualHeight: 10, RTL: rtl}.Geometry(Rect{W: 1e-26, H: 20})
		if got := gSubnormal.At(1e-26, 10); got != wantRight {
			t.Errorf("MaxInt subnormal step rtl=%v At(1e-26, 10) = %d, want %d", rtl, got, wantRight)
		}
	}

	// Normal fractional width AnchorX keeps exact float32 rounding while huge widths stay finite.
	if got := empty.AnchorX(64.2, 2, 3, false); got != 53.5 {
		t.Errorf("empty.AnchorX(64.2, 2, 3, false) = %.9g, want 53.5", got)
	}
	if got := empty.AnchorX(1e38, 50, 100, false); !isFinite(got) || math.Abs(float64(got)-5.05e37) > 1e33 {
		t.Errorf("empty.AnchorX(1e38, 50, 100, false) = %v, want ~5.05e37", got)
	}
}
