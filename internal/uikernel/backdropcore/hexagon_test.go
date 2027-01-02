package backdropcore

import (
	"math"
	"testing"
	"time"
)

func TestNormalizeSpecDefaultsAndClamps(t *testing.T) {
	got := NormalizeSpec(HexSpec{})
	if got.CellSize != DefaultCellSize || got.CellGap != DefaultCellGap || got.FadeDuration != DefaultFadeDuration || got.NoEdgeFade {
		t.Fatalf("zero spec = %+v", got)
	}
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	got = NormalizeSpec(HexSpec{CellSize: nan, CellGap: inf, FadeDuration: -time.Second})
	if got.CellSize != DefaultCellSize || got.CellGap != DefaultCellGap || got.FadeDuration != DefaultFadeDuration {
		t.Fatalf("non-finite/negative spec = %+v", got)
	}
	low := NormalizeSpec(HexSpec{CellSize: 4, CellGap: 0.2, FadeDuration: 10 * time.Millisecond})
	if low.CellSize != MinCellSize || low.CellGap != MinCellGap || low.FadeDuration != MinFadeDuration {
		t.Fatalf("clamped low = %+v", low)
	}
	high := NormalizeSpec(HexSpec{CellSize: 999, CellGap: 99, FadeDuration: 30 * time.Second, NoEdgeFade: true})
	if high.CellSize != MaxCellSize || high.CellGap != MaxCellGap || high.FadeDuration != MaxFadeDuration || !high.NoEdgeFade {
		t.Fatalf("clamped high = %+v", high)
	}
}

func TestUniformGapAcrossSixNeighbors(t *testing.T) {
	def := ComputeMetrics(HexSpec{})
	if math.Abs(float64(def.SeamWidth)-1.2) > 1e-4 {
		t.Fatalf("default SeamWidth = %.4f, want 1.2000", def.SeamWidth)
	}
	if math.Abs(float64(def.RimWidth)-float64(DefaultCellSize)*0.022) > 1e-4 {
		t.Fatalf("default RimWidth = %.4f, want %.4f", def.RimWidth, float64(DefaultCellSize)*0.022)
	}
	if low := ComputeMetrics(HexSpec{CellSize: MinCellSize, CellGap: MinCellGap}); low.SeamWidth != 1 || low.RimWidth != 1.2 {
		t.Fatalf("min SeamWidth/RimWidth = (%.4f, %.4f), want (1.0, 1.2)", low.SeamWidth, low.RimWidth)
	}
	if high := ComputeMetrics(HexSpec{CellSize: MaxCellSize, CellGap: MaxCellGap}); high.SeamWidth != 6 || high.RimWidth != 2 {
		t.Fatalf("max SeamWidth/RimWidth = (%.4f, %.4f), want (6.0, 2.0)", high.SeamWidth, high.RimWidth)
	}

	spec := NormalizeSpec(HexSpec{CellSize: 72, CellGap: 6})
	m := ComputeMetrics(spec)
	origin := CellID{Col: 3, Row: 2}
	ox, oy := CellCenter(origin, m)
	// Six immediate neighbors of an even row in odd-r offset coordinates.
	neighbors := []CellID{
		{Col: 4, Row: 2},
		{Col: 2, Row: 2},
		{Col: 3, Row: 1},
		{Col: 2, Row: 1},
		{Col: 3, Row: 3},
		{Col: 2, Row: 3},
	}
	for _, nb := range neighbors {
		nx, ny := CellCenter(nb, m)
		dist := math.Hypot(float64(nx-ox), float64(ny-oy))
		seam := dist - float64(2*m.HalfWidth)
		if math.Abs(seam-float64(m.SeamWidth)) > 1e-3 {
			t.Fatalf("neighbor %+v center dist=%.4f seam=%.4f, want %.4f", nb, dist, seam, m.SeamWidth)
		}
	}
}

func TestHitTestRoundTripAndGapRejection(t *testing.T) {
	m := ComputeMetrics(HexSpec{CellSize: 72, CellGap: 8})
	for row := -3; row <= 5; row++ {
		for col := -3; col <= 5; col++ {
			id := CellID{Col: col, Row: row}
			cx, cy := CellCenter(id, m)
			got, ok := HitTest(cx, cy, m)
			if !ok || got != id {
				t.Fatalf("HitTest(%v, %v) = (%+v, %v), want (%+v, true)", cx, cy, got, ok, id)
			}
			// Point near top vertex inside the cell must still hit.
			got, ok = HitTest(cx, cy-m.Radius*0.92, m)
			if !ok || got != id {
				t.Fatalf("HitTest near vertex of %+v = (%+v, %v)", id, got, ok)
			}
		}
	}
	// Exact midpoint between two adjacent cells lies in the gap and must miss.
	c0x, c0y := CellCenter(CellID{Col: 1, Row: 2}, m)
	c1x, c1y := CellCenter(CellID{Col: 2, Row: 2}, m)
	if _, ok := HitTest((c0x+c1x)*0.5, (c0y+c1y)*0.5, m); ok {
		t.Fatal("midpoint inside horizontal gap should not hit a cell")
	}
	// Diagonal gap midpoint must also miss.
	d1x, d1y := CellCenter(CellID{Col: 1, Row: 3}, m)
	if _, ok := HitTest((c0x+d1x)*0.5, (c0y+d1y)*0.5, m); ok {
		t.Fatal("midpoint inside diagonal gap should not hit a cell")
	}
	if _, ok := HitTest(float32(math.NaN()), 10, m); ok {
		t.Fatal("NaN pointer must miss")
	}
}

func TestEdgeWeightSoftFalloffAndNoEdgeFade(t *testing.T) {
	m := ComputeMetrics(HexSpec{})
	if w := EdgeWeight(400, 200, 800, 400, m, false); w != 1 {
		t.Fatalf("center weight = %v, want 1", w)
	}
	if w := EdgeWeight(-1, 200, 800, 400, m, false); w != 0 {
		t.Fatalf("outside weight = %v, want 0", w)
	}
	near := EdgeWeight(20, 200, 800, 400, m, false)
	mid := EdgeWeight(48, 200, 800, 400, m, false)
	if !(0 < near && near < mid && mid < 1) {
		t.Fatalf("expected strictly increasing falloff 0 < %v < %v < 1", near, mid)
	}
	if w := EdgeWeight(-10, -10, 800, 400, m, true); w != 1 {
		t.Fatalf("NoEdgeFade weight = %v, want 1", w)
	}
}

func TestTrailIdleZeroFrameAndDepartureDecay(t *testing.T) {
	t0 := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	fade := time.Second
	var tr Trail

	if tr.Prune(t0, fade) {
		t.Fatal("empty trail must not request animation frames")
	}

	cellA := CellID{Col: 1, Row: 1}
	cellB := CellID{Col: 2, Row: 1}

	// Hovering cellA and staying still needs zero animation frames.
	tr.SetHover(cellA, true, t0)
	if tr.Prune(t0, fade) {
		t.Fatal("single steady hovered cell must not request animation frames")
	}
	if tr.Prune(t0.Add(5*time.Second), fade) {
		t.Fatal("still hovered cell after 5s must stay idle")
	}

	// Moving to cellB starts cellA's full fade from the departure timestamp.
	leaveA := t0.Add(5 * time.Second)
	tr.SetHover(cellB, true, leaveA)
	if !tr.Prune(leaveA.Add(200*time.Millisecond), fade) {
		t.Fatal("fading cellA must request animation frames")
	}
	if len(tr.Entries()) != 2 {
		t.Fatalf("active entries = %d, want 2", len(tr.Entries()))
	}

	// After cellA finishes fading while pointer rests on cellB, frames stop again.
	if tr.Prune(leaveA.Add(fade), fade) {
		t.Fatal("after fading cells expire, resting hover must stop requesting frames")
	}
	if len(tr.Entries()) != 1 || tr.Entries()[0].ID != cellB {
		t.Fatalf("remaining entries = %+v, want only %+v", tr.Entries(), cellB)
	}

	// Leaving the container fades cellB over the full fade duration then stops.
	leaveB := leaveA.Add(2 * time.Second)
	tr.SetHover(CellID{}, false, leaveB)
	if !tr.Prune(leaveB.Add(500*time.Millisecond), fade) {
		t.Fatal("cellB midway through fade must request frames")
	}
	if tr.Prune(leaveB.Add(fade), fade) {
		t.Fatal("after all cells expire, trail must stop requesting frames")
	}
	if len(tr.Entries()) != 0 {
		t.Fatalf("entries after full decay = %d, want 0", len(tr.Entries()))
	}
}

func TestVisibleRangeInClippingAndOverflowGuard(t *testing.T) {
	m := ComputeMetrics(HexSpec{CellSize: 72, CellGap: 3})
	// Sub-clip inside a large scroll surface enumerates only intersecting rows/cols.
	rMin, rMax, cMin, cMax := VisibleRangeIn(4000, 10000, 200, 3000, 400, 300, m)
	if rMin <= 0 || rMax < rMin || cMin <= 0 || cMax < cMin {
		t.Fatalf("unexpected clipped range: rows=[%d,%d] cols=[%d,%d]", rMin, rMax, cMin, cMax)
	}
	if rMax-rMin > 10 || cMax-cMin > 10 {
		t.Fatalf("clipped range too wide: rows=[%d,%d] cols=[%d,%d]", rMin, rMax, cMin, cMax)
	}
	// Disjoint clip returns an empty range.
	rMin, rMax, _, _ = VisibleRangeIn(600, 400, 700, 0, 200, 200, m)
	if rMin <= rMax {
		t.Fatalf("disjoint clip should return empty range, got rows=[%d,%d]", rMin, rMax)
	}
	// Extreme finite container dimensions reject overflow cleanly.
	rMin, rMax, _, _ = VisibleRangeIn(math.MaxFloat32, math.MaxFloat32, 0, 0, math.MaxFloat32, math.MaxFloat32, m)
	if rMin <= rMax {
		t.Fatalf("overflowing dimensions should return empty range, got rows=[%d,%d]", rMin, rMax)
	}
}

func TestTrailCapacityEvictionAndClockGuard(t *testing.T) {
	t0 := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	var tr Trail
	for i := 0; i < maxTrailEntries+30; i++ {
		tr.SetHover(CellID{Col: i, Row: 0}, true, t0.Add(time.Duration(i)*time.Millisecond))
	}
	if len(tr.Entries()) != maxTrailEntries {
		t.Fatalf("entries = %d, want capped at %d", len(tr.Entries()), maxTrailEntries)
	}
	oldest := CellID{Col: 0, Row: 0}
	newest := CellID{Col: maxTrailEntries + 29, Row: 0}
	hasOldest, hasNewest := false, false
	for _, e := range tr.Entries() {
		if e.ID == oldest {
			hasOldest = true
		}
		if e.ID == newest {
			hasNewest = true
		}
	}
	if hasOldest {
		t.Fatal("oldest entry should have been evicted when trail exceeded capacity")
	}
	if !hasNewest {
		t.Fatal("newest hovered entry must be retained after eviction")
	}
	// Clock moving backward must clamp safely instead of panicking or stalling forever.
	if !tr.Prune(t0, time.Second) {
		t.Fatal("non-hovered entries should still animate after backward clock clamp")
	}
	tr.Clear()
	if tr.HasHovered() || len(tr.Entries()) != 0 {
		t.Fatal("Clear must reset hover and entries")
	}
}

func TestDecayIntensityCurve(t *testing.T) {
	t0 := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	if got := DecayIntensity(t0, t0, time.Second); got != 1 {
		t.Fatalf("at t=0 got %v, want 1", got)
	}
	mid := DecayIntensity(t0, t0.Add(500*time.Millisecond), time.Second)
	if math.Abs(float64(mid)-0.25) > 1e-4 {
		t.Fatalf("at t=0.5s got %v, want 0.25 (quadratic ease-out)", mid)
	}
	if got := DecayIntensity(t0, t0.Add(time.Second), time.Second); got != 0 {
		t.Fatalf("at t=1s got %v, want 0", got)
	}
	// Core settles faster than outer rim so trailing cells transition into hollow glowing rings.
	if core := CoreDecayIntensity(t0, t0.Add(300*time.Millisecond), time.Second); !(core > 0 && core < DecayIntensity(t0, t0.Add(300*time.Millisecond), time.Second)) {
		t.Fatalf("at t=300ms core=%v should decay faster than rim", core)
	}
	if core := CoreDecayIntensity(t0, t0.Add(500*time.Millisecond), time.Second); core != 0 {
		t.Fatalf("at t=500ms core=%v, want 0 while rim still glows", core)
	}
}

func TestCoreDecayIntensityHugeDurationNoOverflow(t *testing.T) {
	t0 := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	for _, dur := range []time.Duration{
		time.Duration(math.MaxInt64 / 5), // dur * 9 overflows int64 to negative
		time.Duration(math.MaxInt64 / 2), // dur * 9 overflows int64
		time.Duration(math.MaxInt64),     // dur * 9 overflows int64
	} {
		if got := CoreDecayIntensity(t0, t0.Add(time.Second), dur); got <= 0.99 {
			t.Fatalf("CoreDecayIntensity(dur=%d) = %v, want > 0.99", dur, got)
		}
		// At 40% of dur, core (45% of dur) must still be active and positive.
		if got := CoreDecayIntensity(t0, t0.Add(dur/5*2), dur); got <= 0 {
			t.Fatalf("CoreDecayIntensity at 40%% of huge dur=%d = %v, want > 0", dur, got)
		}
	}
}

func TestHexGeometryNonFiniteAndOverflowGuards(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))
	m := ComputeMetrics(HexSpec{})

	for _, tc := range []struct {
		name            string
		cx, cy, apothem float32
	}{
		{"nan_center", nan, 0, 20},
		{"inf_center", 0, posInf, 20},
		{"max_apothem_radius_overflow", 50, 50, math.MaxFloat32},
		{"vertex_addition_overflow", 3e38, 3e38, 1e38},
	} {
		verts := HexVerticesForApothem(tc.cx, tc.cy, tc.apothem)
		if verts != ([6][2]float32{}) {
			t.Errorf("HexVerticesForApothem(%s) = %v, want zero fallback", tc.name, verts)
		}
	}

	for _, tc := range []struct {
		name   string
		cx, cy float32
		m      HexMetrics
	}{
		{"nan_inf_center", nan, posInf, m},
		{"neg_inf_center", negInf, 0, m},
		{"overflow_center", 3e38, 3e38, HexMetrics{PitchRadius: 1e38, PitchHalfWidth: 1e38}},
		{"nan_metrics", 10, 10, HexMetrics{PitchRadius: nan, PitchHalfWidth: 10}},
		{"negative_metrics", 10, 10, HexMetrics{PitchRadius: -1, PitchHalfWidth: 10}},
	} {
		arc := SharedSeamArc(tc.cx, tc.cy, tc.m)
		if arc != ([4][2]float32{}) {
			t.Errorf("SharedSeamArc(%s) = %v, want zero fallback", tc.name, arc)
		}
	}

	if cx, cy := CellCenter(CellID{Col: 100, Row: 100}, HexMetrics{PitchX: 1e38, PitchY: 1e38}); cx != 0 || cy != 0 {
		t.Errorf("CellCenter overflow = (%v, %v), want (0, 0)", cx, cy)
	}
	if cx, cy := CellCenter(CellID{Col: 1, Row: 1}, HexMetrics{PitchX: nan, PitchY: posInf}); cx != 0 || cy != 0 {
		t.Errorf("CellCenter non-finite metrics = (%v, %v), want (0, 0)", cx, cy)
	}
}

func TestHitTestRejectsInvalidPitchAndOverflowCenter(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	base := ComputeMetrics(HexSpec{})

	// Genuine origin cell must still hit under valid metrics.
	if id, ok := HitTest(0, 0, base); !ok || id != (CellID{Col: 0, Row: 0}) {
		t.Fatalf("valid origin cell HitTest(0, 0) = (%+v, %v), want ({0 0}, true)", id, ok)
	}

	// Non-finite or non-positive lattice pitch must reject hits rather than collapsing centers to (0, 0).
	for _, tc := range []struct {
		name string
		m    HexMetrics
		x, y float32
	}{
		{"nan_pitch_x", func() HexMetrics { m := base; m.PitchX = nan; return m }(), 1, 1},
		{"inf_pitch_x", func() HexMetrics { m := base; m.PitchX = posInf; return m }(), 1, 1},
		{"zero_pitch_y", func() HexMetrics { m := base; m.PitchY = 0; return m }(), 1, 1},
		{"neg_pitch_y", func() HexMetrics { m := base; m.PitchY = -10; return m }(), 1, 1},
		{"finite_center_overflow", HexMetrics{PitchX: math.MaxFloat32, PitchY: 1, PitchRadius: 1, HalfWidth: 10}, 4, 0},
	} {
		if id, ok := HitTest(tc.x, tc.y, tc.m); ok {
			t.Errorf("HitTest(%s, %v, %v) = (%+v, true), want miss", tc.name, tc.x, tc.y, id)
		}
	}
}

func BenchmarkHexGeometryHotPath(b *testing.B) {
	m := ComputeMetrics(HexSpec{})
	id := CellID{Col: 17, Row: 11}
	b.Run("HexVerticesForApothem", func(b *testing.B) {
		var sink [6][2]float32
		for b.Loop() {
			sink = HexVerticesForApothem(240.5, 180.25, m.HalfWidth)
		}
		_ = sink
	})
	b.Run("CellCenterAndSharedSeamArc", func(b *testing.B) {
		var sink [4][2]float32
		for b.Loop() {
			cx, cy := CellCenter(id, m)
			sink = SharedSeamArc(cx, cy, m)
		}
		_ = sink
	})
}
