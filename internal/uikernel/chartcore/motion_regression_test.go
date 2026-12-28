package chartcore

import (
	"fmt"
	"math"
	"math/big"
	"testing"
	"time"
)

func TestMonotoneFold(t *testing.T) {
	xs := []float32{.5, .25, .5}
	r := Rect{W: 1000, H: 120}
	var path recordingSink
	BuildLinePath(&path, r, xs, []float32{0, 1, 0}, CurveMonotone)
	if !path.allFinite() || path.cubics != 2 {
		t.Errorf("folded path %v", path.coords)
	}
	var clipped recordingSink
	ClipLinePath(&clipped, r, xs, []float32{100000, .5, 100000}, nil, CurveMonotone, 2)
	if !clipped.allFinite() || clipped.lines > 64 {
		t.Errorf("clipped fold produced %d lines", clipped.lines)
	}
	_, c := MonotoneControls(xs, []*big.Float{big.NewFloat(0), big.NewFloat(1), big.NewFloat(0)}, 0)
	if c.Cmp(big.NewFloat(1)) != 0 {
		t.Errorf("control at fold = %v", c)
	}
}

func BenchmarkClipMonotoneFold(b *testing.B) {
	var path recordingSink
	for b.Loop() {
		path.coords = path.coords[:0]
		ClipLinePath(&path, Rect{W: 1000, H: 120}, []float32{.5, .25, .5}, []float32{100000, .5, 100000}, nil, CurveMonotone, 2)
	}
	b.ReportMetric(float64(path.lines)/float64(b.N), "lines/op")
}

func TestMonotoneWideSteepNeighbor(t *testing.T) {
	huge := new(big.Float).SetMantExp(big.NewFloat(1), 1300)
	_, c := MonotoneControls([]float32{0, .5, 1}, []*big.Float{big.NewFloat(0), big.NewFloat(1), huge}, 0)
	if v, _ := c.Float64(); math.Abs(v-1.0/3) > 1e-12 {
		t.Fatalf("control = %v", v)
	}
}

func TestSparklineCursorTracksMovingTarget(t *testing.T) {
	m := NewSparklineMotionState()
	now := time.Unix(1, 0)
	m.To = []TrendPaintPoint{{}, {X: 1}}
	m.SyncCursor(now, time.Second, 0, false)
	m.Started = now
	m.From = m.To
	m.To = []TrendPaintPoint{{Y: 1}, {X: 1, Y: 1}}
	m.SyncCursor(now, time.Second, 0, false)
	if _, y := m.CursorPosition(0, .5, EaseOutCubic(m.CursorStarted, now, time.Second)); y != .5 {
		t.Errorf("same point y=%v", y)
	}
	m.SyncCursor(now.Add(900*time.Millisecond), time.Second, 1, false)
	x, y := m.CursorPosition(1, .99, .25)
	if x != .25 || y < .98 || y > 1 {
		t.Errorf("during glide got (%g,%g)", x, y)
	}
	end, _ := m.CursorPosition(1, 1, .5)
	if end < x {
		t.Errorf("cursor jumped back %g -> %g", x, end)
	}
}

func prepareSparkBars(t *testing.T, m *SparklineMotionState, now time.Time, pts []SparklinePoint, s *SparklineState, domain Range) {
	t.Helper()
	if _, err := s.Replace(pts, false); err != nil {
		t.Fatal(err)
	}
	xs, y, base, _ := m.Geom.Compute(s, SparklineBar, false, domain, true)
	m.Prepare(now, time.Second, s, xs, y, base, SparklineBar, CurveLinear, false)
}

func TestSparklineBarMovingZero(t *testing.T) {
	for _, sign := range []float64{1, -1} {
		m := NewSparklineMotionState()
		var s SparklineState
		now := time.Unix(1, 0)
		pts := []SparklinePoint{{ID: "zero"}, {ID: "small", Value: sign * 10}, {ID: "large", Value: sign * 150}}
		from, to := Range{Min: -100, Max: 200}, Range{Min: 100, Max: 200}
		if sign < 0 {
			from, to = Range{Min: -200, Max: 100}, Range{Min: -200, Max: -100}
		}
		prepareSparkBars(t, &m, now, pts, &s, from)
		prepareSparkBars(t, &m, now.Add(time.Second), pts, &s, to)
		r := Rect{W: 100, H: 48}
		layout := ProjectSparklineBars(nil, &m, r, r, -1, .5)
		if len(layout.Marks) < 2 || !layout.Marks[0].IsZeroHairline || layout.Marks[1].Negative != (sign < 0) {
			t.Errorf("sign %g: %+v", sign, layout.Marks)
		}
	}
}

func TestSparklineBarInterruptedReorder(t *testing.T) {
	m := NewSparklineMotionState()
	var s SparklineState
	now := time.Unix(1, 0)
	pts := []SparklinePoint{{ID: "a", Value: 10}, {ID: "b", Value: 20}, {ID: "c", Value: 30}}
	domain := Range{Max: 100}
	prepareSparkBars(t, &m, now, pts, &s, domain)
	pts[0], pts[2] = pts[2], pts[0]
	prepareSparkBars(t, &m, now.Add(time.Second), pts, &s, domain)
	prepareSparkBars(t, &m, now.Add(1100*time.Millisecond), []SparklinePoint{{ID: "x", Value: 50}, {ID: "y", Value: 60}}, &s, domain)
	if m.From[0].Y != .1 || m.From[1].Y != .3 {
		t.Fatalf("from %v", m.From)
	}
}

func slidingSparkline() (*SparklineMotionState, func()) {
	pts := make([]SparklinePoint, 301)
	for i := range pts {
		pts[i] = SparklinePoint{ID: fmt.Sprint(i), Value: float64(i)}
	}
	m := NewSparklineMotionState()
	var s SparklineState
	return &m, func() {
		i := int(s.revision % 2)
		s.points = pts[i : i+300]
		s.revision++
		xs, y, base, _ := m.Geom.Compute(&s, SparklineLine, false, Range{}, false)
		m.Prepare(time.Unix(1, 0), time.Second, &s, xs, y, base, SparklineLine, CurveMonotone, true)
	}
}

func TestReducedSparklineSkipsResampling(t *testing.T) {
	m, step := slidingSparkline()
	step()
	if m.oldMap != nil {
		t.Error("allocated previous point map on mount")
	}
	if n := testing.AllocsPerRun(10, step); n != 0 {
		t.Errorf("reduced motion allocations %g", n)
	}
	if !m.Started.IsZero() || m.Mode != SparklineMorphPoints || m.From[0] != m.To[0] {
		t.Error("unsettled motion state")
	}
}

func BenchmarkReducedSparkline(b *testing.B) {
	_, step := slidingSparkline()
	step()
	for b.Loop() {
		step()
	}
}
