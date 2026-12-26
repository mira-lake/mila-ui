package chartcore

import (
	"fmt"
	"math"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

type recordingSink struct {
	moves  int
	lines  int
	cubics int
	closes int
	coords []float32
}

func (s *recordingSink) MoveTo(x, y float32) {
	s.moves++
	s.coords = append(s.coords, x, y)
}

func (s *recordingSink) LineTo(x, y float32) {
	s.lines++
	s.coords = append(s.coords, x, y)
}

func (s *recordingSink) CubeTo(cx1, cy1, cx2, cy2, x, y float32) {
	s.cubics++
	s.coords = append(s.coords, cx1, cy1, cx2, cy2, x, y)
}

func (s *recordingSink) Close() { s.closes++ }

func (s *recordingSink) allFinite() bool {
	for _, v := range s.coords {
		if !kernelbase.IsFinite64(float64(v)) {
			return false
		}
	}
	return true
}

func sampleTrendSnapshot() TrendSnapshot {
	return TrendSnapshot{
		Points: []TrendPoint{
			{ID: "p0", Label: "Mon", X: 0},
			{ID: "p1", Label: "Tue", X: 1},
			{ID: "p2", Label: "Wed", X: 2},
		},
		Series: []TrendSeries{
			{ID: "s0", Label: "Alpha", Values: []float64{10, 0, math.NaN()}},
			{ID: "s1", Label: "Beta", Values: []float64{30, 0, 5}},
		},
	}
}

func TestTrendStateValidationVisibilityAndAreaGeometry(t *testing.T) {
	var st TrendState
	st.EnsureReady()
	if st.SelectedIndex() != -1 || st.SelectedID() != "" {
		t.Fatal("initial state should have no selection")
	}
	snap := sampleTrendSnapshot()
	changed, err := st.Replace(snap, false)
	if err != nil || !changed || st.Revision() != 1 || st.LabelsRev() != 1 || st.XGeomRev() != 1 {
		t.Fatalf("initial Replace = (%v, %v) rev=%d", changed, err, st.Revision())
	}
	// Repeating identical snapshot preserves revision.
	if changed, err := st.Replace(snap, false); err != nil || changed || st.Revision() != 1 {
		t.Fatalf("repeat Replace should be no-op: (%v, %v)", changed, err)
	}
	if !st.SameSeriesValues(len(snap.Series), func(i int) (string, string, []float64) {
		s := snap.Series[i]
		return s.ID, s.Label, s.Values
	}) {
		t.Fatal("SameSeriesValues rejected identical series")
	}
	if st.SameSeriesValues(len(snap.Series)-1, func(i int) (string, string, []float64) {
		s := snap.Series[i]
		return s.ID, s.Label, s.Values
	}) {
		t.Fatal("SameSeriesValues accepted length mismatch")
	}
	if !st.SamePoints(len(snap.Points), func(i int) (string, string, float64) {
		p := snap.Points[i]
		return p.ID, p.Label, p.X
	}) {
		t.Fatal("SamePoints rejected identical points")
	}
	if st.SamePoints(len(snap.Points), func(i int) (string, string, float64) {
		p := snap.Points[i]
		return p.ID, p.Label, p.X + 1
	}) {
		t.Fatal("SamePoints accepted mismatched X")
	}
	// Force change refreshes revision while preserving LabelsRev/XGeomRev when points match.
	if changed, err := st.Replace(snap, true); err != nil || !changed || st.Revision() != 2 || st.LabelsRev() != 1 || st.XGeomRev() != 1 {
		t.Fatalf("forceChange Replace failed: changed=%v rev=%d labelsRev=%d xGeomRev=%d", changed, st.Revision(), st.LabelsRev(), st.XGeomRev())
	}

	// Invalid snapshots leave state untouched.
	for _, bad := range []TrendSnapshot{
		{Points: []TrendPoint{{ID: "", X: 0}}},
		{Points: []TrendPoint{{ID: "a", X: 0}, {ID: "a", X: 1}}},
		{Points: []TrendPoint{{ID: "a", X: 1}, {ID: "b", X: 1}}},
		{Points: []TrendPoint{{ID: "a", X: math.NaN()}}},
		{Points: []TrendPoint{{ID: "a", X: -1e308}, {ID: "b", X: 1e308}}},
		{Points: snap.Points, Series: []TrendSeries{{ID: "", Values: []float64{1, 2, 3}}}},
		{Points: snap.Points, Series: []TrendSeries{{ID: "x", Values: []float64{1}}}},
		{Points: snap.Points, Series: []TrendSeries{{ID: "x", Values: []float64{1, math.Inf(1), 3}}}},
		{Points: snap.Points, Series: []TrendSeries{{ID: "x", Values: []float64{1, MaxDrawableValue * 2, 3}}}},
	} {
		if _, err := st.Replace(bad, false); err == nil {
			t.Fatalf("expected error for invalid snapshot %+v", bad)
		}
	}
	if st.Revision() != 2 {
		t.Fatal("failed Replace mutated revision")
	}

	// Inspection & visibility.
	if !st.Inspect("p1") || st.SelectedIndex() != 1 || st.SelectedID() != "p1" {
		t.Fatal("Inspect p1 failed")
	}
	if st.Inspect("missing") || st.SelectedID() != "p1" {
		t.Fatal("unknown Inspect should keep previous selection")
	}
	if !st.Inspect("") || st.SelectedIndex() != -1 {
		t.Fatal("empty Inspect should clear")
	}
	st.SetSelectedIndex(99)
	if st.SelectedIndex() != -1 {
		t.Fatal("out-of-range SetSelectedIndex should clear")
	}
	if st.SetSeriesVisible("missing", false) {
		t.Fatal("unknown series visibility returned true")
	}
	if st.VisibleCount() != 2 || st.ColorSlot("s0") != 0 || st.ColorSlot("s1") != 1 {
		t.Fatal("color slots or visible count mismatch")
	}

	// AreaGeometry in all 3 modes + caching + Clone detachment.
	if st.HasCachedGeometry() {
		t.Fatal("should not have cached geometry initially")
	}
	gNorm := st.AreaGeometry(AreaNormalized)
	if !st.HasCachedGeometry() || !gNorm.Valid || gNorm.High[0][0] != 0.25 || gNorm.Low[1][0] != 0.25 || gNorm.High[1][0] != 1 {
		t.Fatalf("normalized geometry = %+v", gNorm)
	}
	if gNorm.Complete[2] || !math.IsNaN(gNorm.High[1][2]) {
		t.Fatal("NaN must break stack at point 2")
	}
	cp := gNorm.Clone()
	cp.High[0][0] = 999
	if gNorm.High[0][0] != 0.25 {
		t.Fatal("Clone was not detached")
	}
	if (*AreaGeometry)(nil).Clone() != nil {
		t.Fatal("nil Clone should return nil")
	}
	if gSame := st.AreaGeometry(AreaNormalized); gSame != gNorm {
		t.Fatal("cached geometry was not reused")
	}
	gOverlay := st.AreaGeometry(AreaOverlay)
	if !gOverlay.Valid || gOverlay.Hi != 30 {
		t.Fatalf("overlay geometry = %+v", gOverlay)
	}
	gStack := st.AreaGeometry(AreaStacked)
	if !gStack.Valid || gStack.Hi != 40 {
		t.Fatalf("stacked geometry = %+v", gStack)
	}
	yScale, yTicks := gStack.Scale(AreaStacked, Range{}, false, []float64{50}, nil)
	if yScale.Hi < 50 || len(yTicks) == 0 {
		t.Fatalf("AreaGeometry.Scale = %+v %+v", yScale, yTicks)
	}
	normScale, _ := gNorm.Scale(AreaNormalized, Range{}, false, nil, nil)
	if normScale.Lo != 0 || normScale.Hi != 1 {
		t.Fatal("normalized Scale should be 0..1")
	}

	// Readings, footer status, line scale, series order.
	loc := TrendLocale{Missing: "Missing", ShareUnknown: "?", Total: "Total"}
	if got := FormatLineReading(&st, 2, FormatValue, "ms", "Missing"); !strings.Contains(got, "Alpha: Missing") || !strings.Contains(got, "Beta: 5 ms") {
		t.Fatalf("FormatLineReading = %q", got)
	}
	if got := FormatCompositionReading(&st, gNorm, 0, FormatValue, "ms", loc); !strings.Contains(got, "25.0%") || !strings.Contains(got, "Total: 40 ms") {
		t.Fatalf("FormatCompositionReading = %q", got)
	}
	if got := FormatCompositionReading(&st, gNorm, 1, FormatValue, "", loc); !strings.Contains(got, "· —") {
		t.Fatalf("FormatCompositionReading zero total = %q", got)
	}
	if got := FormatCompositionReading(&st, gNorm, 2, FormatValue, "", loc); !strings.Contains(got, "· ?") {
		t.Fatalf("FormatCompositionReading incomplete = %q", got)
	}
	if got := FormatSeriesValue(10, gNorm, 0, FormatValue, loc); got != "10 · 25.0%" {
		t.Fatalf("FormatSeriesValue = %q", got)
	}
	if got := FormatSeriesValue(math.NaN(), gNorm, 0, FormatValue, loc); got != "Missing" {
		t.Fatalf("FormatSeriesValue NaN = %q", got)
	}
	if got := FormatSeriesValue(0, gNorm, 1, FormatValue, loc); got != "0 · —" {
		t.Fatalf("FormatSeriesValue zero = %q", got)
	}
	if got := FormatSeriesValue(5, gNorm, 2, FormatValue, loc); got != "5 · ?" {
		t.Fatalf("FormatSeriesValue incomplete = %q", got)
	}
	if FormatLineReading(&st, -1, FormatValue, "", "Missing") != "" {
		t.Fatal("out of range line reading should be empty")
	}
	if FormatCompositionReading(&st, gNorm, -1, FormatValue, "", loc) != "" {
		t.Fatal("out of range composition reading should be empty")
	}

	revOrder := st.AppendOrderedSeriesIndices(nil, 0, true)
	if len(revOrder) != 2 || revOrder[0] != 1 || revOrder[1] != 0 {
		t.Fatalf("reverse stack order = %v", revOrder)
	}
	fwdOrder := st.AppendOrderedSeriesIndices(nil, 0, false)
	if len(fwdOrder) != 2 || fwdOrder[0] != 0 || fwdOrder[1] != 1 {
		t.Fatalf("forward order = %v", fwdOrder)
	}
	if msg, has := st.FooterStatus(gNorm); msg != "areaNormalizedHelp" || !has {
		t.Fatalf("FooterStatus norm = (%q, %v)", msg, has)
	}
	if msg, has := st.FooterStatus(nil); msg != "lineInspectHelp" || !has {
		t.Fatalf("FooterStatus line = (%q, %v)", msg, has)
	}
	st.SetSeriesVisible("s0", false)
	st.SetSeriesVisible("s1", false)
	if msg, has := st.FooterStatus(nil); msg != "lineAllHidden" || has {
		t.Fatalf("FooterStatus hidden = (%q, %v)", msg, has)
	}
	if vis, known := st.HasVisibleAndKnown(); vis || known {
		t.Fatal("all hidden should report false, false")
	}
	st.SetSeriesVisible("s0", true)
	st.SetSeriesVisible("s1", true)
	if vis, known := st.HasVisibleAndKnown(); !vis || !known {
		t.Fatal("visible & known expected")
	}
	if lScale, _ := st.LineScale(Range{}, false, []float64{100}, nil); lScale.Hi < 100 {
		t.Fatalf("LineScale ignored threshold: %+v", lScale)
	}
	// Negative value invalidates AreaNormalized & stack overflow invalidates AreaStacked.
	var negSt TrendState
	_, _ = negSt.Replace(TrendSnapshot{
		Points: []TrendPoint{{ID: "a", X: 0}},
		Series: []TrendSeries{
			{ID: "s0", Values: []float64{-10}},
			{ID: "s1", Values: []float64{MaxDrawableValue}},
			{ID: "s2", Values: []float64{MaxDrawableValue}},
		},
	}, false)
	if negSt.AreaGeometry(AreaNormalized).Valid {
		t.Fatal("negative value must invalidate normalized area")
	}
	if negSt.AreaGeometry(AreaStacked).Valid {
		t.Fatal("overflowing stack sum must invalidate stacked area")
	}
	// All-missing series footer & equal-value line scale.
	var missingSt TrendState
	_, _ = missingSt.Replace(TrendSnapshot{
		Points: []TrendPoint{{ID: "a", X: 0}},
		Series: []TrendSeries{{ID: "s0", Values: []float64{math.NaN()}}},
	}, false)
	if msg, has := missingSt.FooterStatus(nil); msg != "lineAllMissing" || has {
		t.Fatalf("all-missing footer = (%q, %v)", msg, has)
	}
	if ls, _ := missingSt.LineScale(Range{}, false, nil, nil); ls.Lo != 0 || ls.Hi != 1 {
		t.Fatalf("unknown extent LineScale = %+v", ls)
	}
}

func TestThresholdsLayoutAndCrosshairAvoid(t *testing.T) {
	sc := NewLinear(0, 100)
	vis := FilterThresholds(nil, []float64{20, 80, 150, math.NaN(), 80}, []string{"Low", "High1", "Out", "Bad", "High2"}, sc, FormatValue)
	if len(vis) != 3 || vis[0].Label != "High1 · 80" || vis[1].Label != "High2 · 80" || vis[2].Label != "Low · 20" {
		t.Fatalf("FilterThresholds = %+v", vis)
	}
	tops := make([]float32, 3)
	strip, below := LayoutThresholds(tops, []float64{80, 79, 20}, []float32{60, 60, 50}, []float32{20, 20, 20}, sc, 400, 200, 3, 4, 184, 4)
	if below || strip != 68 || tops[1] < tops[0]+23 {
		t.Fatalf("LayoutThresholds = strip=%g below=%v tops=%v", strip, below, tops)
	}
	// Narrow plot pushes badges below.
	stripNarrow, belowNarrow := LayoutThresholds(tops, []float64{80, 79, 20}, []float32{60, 60, 50}, []float32{20, 20, 20}, sc, 150, 200, 3, 4, 184, 4)
	if !belowNarrow || stripNarrow != 0 {
		t.Fatalf("narrow plot should push badges below: strip=%g below=%v", stripNarrow, belowNarrow)
	}
	// Crosshair segments split around intersecting badge.
	plot := Rect{X: 0, Y: 10, W: 400, H: 200}
	segs := CrosshairAvoidSegments(nil, 360, plot, []float32{40, 100}, []float32{60, 60}, []float32{20, 20}, 4, 2)
	if len(segs) != 3 || segs[0].Lo != 10 || segs[0].Hi != 48 || segs[2].Hi != 210 {
		t.Fatalf("CrosshairAvoidSegments = %+v", segs)
	}
	noTh := CrosshairAvoidSegments(nil, 200, plot, nil, nil, nil, 4, 2)
	if len(noTh) != 1 || noTh[0].Lo != 10 || noTh[0].Hi != 210 {
		t.Fatalf("no-threshold crosshair = %+v", noTh)
	}
}

func TestTrendClipPathsAndMotion(t *testing.T) {
	// Subnormal scale span forces wide ordinates.
	subScale := NewLinear(0, 1e-310)
	base0 := 0.0
	pt := ProjectTrendPoint(0.5, 100, &base0, subScale)
	if pt.Outside == nil || pt.Outside.Y == nil || pt.Outside.Base == nil {
		t.Fatalf("expected wide ordinates for subnormal scale, got %+v", pt)
	}
	ptMid := MixTrendPoint(TrendPaintPoint{X: 0, Y: 0, Base: 0}, pt, 0.5)
	if ptMid.X != 0.25 || ptMid.Outside == nil {
		t.Fatalf("MixTrendPoint wide failed: %+v", ptMid)
	}
	if same := MixWidePoint(pt, pt, 0.5, true); same != pt {
		t.Fatal("MixWidePoint identical endpoints should return a")
	}
	if cf := CutFraction(big.NewFloat(0), big.NewFloat(10), 2.5); cf != 0.25 {
		t.Fatalf("CutFraction = %g", cf)
	}
	if cf := CutFraction(big.NewFloat(5), big.NewFloat(5), 5); cf != 0 {
		t.Fatalf("CutFraction zero den = %g", cf)
	}

	r := Rect{X: 0, Y: 0, W: 200, H: 100}
	xs := []float32{0.0, 0.25, 0.5, 0.75, 1.0}
	ys := []float32{0.2, 50.0, 0.5, float32(math.NaN()), -40.0}
	lows := []float32{0.0, 0.0, 0.0, float32(math.NaN()), 0.0}
	for _, curve := range []Curve{
		CurveLinear, CurveMonotone,
		CurveStepAfter, CurveStepBefore, CurveStep,
	} {
		var lineSink, fillSink, strokeSink recordingSink
		ClipLinePath(&lineSink, r, xs, ys, nil, curve, 2)
		if lineSink.moves == 0 || !lineSink.allFinite() {
			t.Fatalf("ClipLinePath curve=%d invalid: %+v", curve, lineSink)
		}
		gt, gb := ClipAreaPaths(&fillSink, &strokeSink, r, xs, ys, lows, nil, curve, 2)
		if fillSink.closes == 0 || !fillSink.allFinite() || !strokeSink.allFinite() || !kernelbase.IsFinite64(float64(gt)) || !kernelbase.IsFinite64(float64(gb)) {
			t.Fatalf("ClipAreaPaths curve=%d invalid: gt=%g gb=%g", curve, gt, gb)
		}
		var rawLine, rawArea recordingSink
		BuildLinePath(&rawLine, r, xs, []float32{0.2, 0.8, 0.4, float32(math.NaN()), 0.6}, curve)
		BuildAreaAndLinePaths(&rawArea, nil, r, xs, nil, []float32{0.2, 0.8, 0.4, float32(math.NaN()), 0.6}, curve)
		if rawLine.moves != 2 || rawArea.closes != 2 || !rawLine.allFinite() || !rawArea.allFinite() {
			t.Fatalf("BuildLine/AreaPath curve=%d invalid", curve)
		}
	}

	// Sign-preserving ±Inf clipping: +Inf clamps toward top window edge (y <= r.Y),
	// -Inf clamps toward bottom window edge (y >= r.Y+r.H), never collapsing to 0.
	var posInfSink, negInfSink recordingSink
	ClipLinePath(&posInfSink, r, []float32{0, 1}, []float32{0.5, float32(math.Inf(1))}, nil, CurveLinear, 1)
	ClipLinePath(&negInfSink, r, []float32{0, 1}, []float32{0.5, float32(math.Inf(-1))}, nil, CurveLinear, 1)
	if len(posInfSink.coords) < 4 || len(negInfSink.coords) < 4 || !posInfSink.allFinite() || !negInfSink.allFinite() {
		t.Fatalf("±Inf ClipLinePath missing or non-finite: pos=%v neg=%v", posInfSink.coords, negInfSink.coords)
	}
	posEndY := posInfSink.coords[len(posInfSink.coords)-1]
	negEndY := negInfSink.coords[len(negInfSink.coords)-1]
	if posEndY >= r.Y+r.H/2 || negEndY <= r.Y+r.H/2 {
		t.Fatalf("±Inf did not clamp to opposite edges: posEndY=%g negEndY=%g (mid=%g)", posEndY, negEndY, r.Y+r.H/2)
	}

	// TrendMotionState lifecycle & zero-alloc sampling.
	var ts TrendState
	_, _ = ts.Replace(sampleTrendSnapshot(), false)
	xsPts, _ := ts.XPositions()
	ySc, _ := ts.LineScale(Range{}, false, nil, nil)
	var motion TrendMotionState
	t0 := time.Unix(1000, 0)
	dur := 280 * time.Millisecond
	motion.Prepare(t0, dur, &ts, &ts, xsPts, ySc, false, nil)
	if !motion.Enter || len(motion.Series) != 2 {
		t.Fatalf("initial TrendMotionState = %+v", motion)
	}
	if p := motion.Progress(t0.Add(dur/2), dur); p <= 0 || p >= 1 {
		t.Fatalf("mid progress = %g", p)
	}
	if motion.Progress(t0.Add(dur*2), dur) != 1 {
		t.Fatal("settled progress should be 1")
	}
	// Retarget mid-flight with area geometry.
	g := ts.AreaGeometry(AreaStacked)
	motion.Prepare(t0.Add(100*time.Millisecond), dur, &ts, &ts, xsPts, ySc, false, g)
	if len(motion.Series[0].Lows) != 3 {
		t.Fatal("area retarget should allocate lows")
	}
	_ = motion.Series[0].Sample(1, 200, 2)
	motion.Series[0].UpdateIsolated()
	if !motion.Series[0].MarkerVisible(0) || motion.Series[0].MarkerVisible(99) {
		t.Fatal("MarkerVisible mismatch")
	}
	if motion.Series[0].IsolatedAt(99) {
		t.Fatal("IsolatedAt out of bounds should be false")
	}
	motion.StopMotion()
	if motion.Progress(t0, dur) != 1 {
		t.Fatal("StopMotion should settle progress")
	}
	if LineDimFactor(true) >= LineDimFactor(false) {
		t.Fatal("LineDimFactor black should be smaller")
	}
	if mb := LineMarkerBounds(r); mb.W != 216 || mb.H != 116 {
		t.Fatalf("LineMarkerBounds = %+v", mb)
	}
	if (LineMarkerBounds(Rect{})) != (Rect{}) {
		t.Fatal("empty rect LineMarkerBounds should be empty")
	}
	anchors, curvePts := CollectTrendReadoutPoints(nil, nil, &ts, g, xsPts, ySc, 0, 200, 100)
	if len(anchors) != 2 || len(curvePts) < 2 {
		t.Fatalf("CollectTrendReadoutPoints = anchors %d curve %d", len(anchors), len(curvePts))
	}
}

type noopPathSink struct{ count int }

func (s *noopPathSink) MoveTo(x, y float32)                     { s.count++ }
func (s *noopPathSink) LineTo(x, y float32)                     { s.count++ }
func (s *noopPathSink) CubeTo(cx1, cy1, cx2, cy2, x, y float32) { s.count++ }
func (s *noopPathSink) Close()                                  { s.count++ }

func BenchmarkBuildCurvePaths4096(b *testing.B) {
	const n = 4096
	xs := make([]float32, n)
	ys := make([]float32, n)
	lows := make([]float32, n)
	for i := range n {
		xs[i] = float32(i) / float32(n-1)
		ys[i] = 0.5 + 0.3*float32(math.Sin(float64(i)*0.05))
		lows[i] = 0.2 + 0.1*float32(math.Cos(float64(i)*0.05))
	}
	r := Rect{W: 640, H: 240}
	curves := []struct {
		name string
		c    Curve
	}{
		{"Linear", CurveLinear},
		{"Monotone", CurveMonotone},
		{"Step", CurveStep},
	}
	for _, tc := range curves {
		b.Run("Line/"+tc.name, func(b *testing.B) {
			var sink noopPathSink
			b.ReportAllocs()
			for b.Loop() {
				BuildLinePath(&sink, r, xs, ys, tc.c)
			}
		})
		b.Run("Area/"+tc.name, func(b *testing.B) {
			var sink noopPathSink
			b.ReportAllocs()
			for b.Loop() {
				BuildAreaAndLinePaths(&sink, nil, r, xs, lows, ys, tc.c)
			}
		})
	}
}

func BenchmarkClipOutlierPaths4096(b *testing.B) {
	const n = 4096
	xs := make([]float32, n)
	ys := make([]float32, n)
	lows := make([]float32, n)
	for i := range n {
		xs[i] = float32(i) / float32(n-1)
		ys[i] = 0.5 + 0.3*float32(math.Sin(float64(i)*0.05))
		lows[i] = 0
	}
	ys[n/2] = 50000 // Single outlier outside safe render radius.
	r := Rect{W: 640, H: 240}
	for _, tc := range []struct {
		name string
		c    Curve
	}{
		{"Linear", CurveLinear},
		{"Monotone", CurveMonotone},
	} {
		b.Run("Line/"+tc.name, func(b *testing.B) {
			var sink noopPathSink
			b.ReportAllocs()
			for b.Loop() {
				ClipLinePath(&sink, r, xs, ys, nil, tc.c, 2)
			}
		})
		b.Run("Area/"+tc.name, func(b *testing.B) {
			var fillSink, strokeSink noopPathSink
			b.ReportAllocs()
			for b.Loop() {
				ClipAreaPaths(&fillSink, &strokeSink, r, xs, ys, lows, nil, tc.c, 2)
			}
		})
	}
}

func BenchmarkTrendReadoutPlacement(b *testing.B) {
	for _, n := range []int{36, 4096, 65536} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			var st TrendState
			pts := make([]TrendPoint, n)
			series := make([]TrendSeries, 3)
			for k := range series {
				series[k] = TrendSeries{ID: fmt.Sprintf("s%d", k), Label: fmt.Sprintf("S%d", k), Values: make([]float64, n)}
			}
			for i := range n {
				pts[i] = TrendPoint{ID: fmt.Sprintf("p%d", i), Label: fmt.Sprintf("T%d", i), X: float64(i)}
				for k := range series {
					series[k].Values[i] = 50 + 30*math.Sin(float64(i)*0.02+float64(k))
				}
			}
			_, err := st.Replace(TrendSnapshot{Points: pts, Series: series}, false)
			if err != nil {
				b.Fatal(err)
			}
			xs, _ := st.XPositions()
			y := NewLinear(0, 100)
			avail := Rect{X: 4, Y: 4, W: 632, H: 232}
			var index TrendReadoutIndex
			b.ReportAllocs()
			idx := 0
			for b.Loop() {
				sel := idx % n
				idx++
				_ = index.Place(&st, &st, nil, xs, y, sel, 640, 240, avail, 184, 96, xs[sel]*640, nil)
			}
		})
	}
}

func TestTrendReadoutIndexPlacementSanity(t *testing.T) {
	for _, n := range []int{16, 200, 1200} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var st TrendState
			pts := make([]TrendPoint, n)
			vals := make([]float64, n)
			for i := range n {
				pts[i] = TrendPoint{ID: fmt.Sprintf("p%d", i), Label: fmt.Sprintf("T%d", i), X: float64(i)}
				if i == n/3 {
					vals[i] = math.NaN()
				} else {
					vals[i] = 50 + 25*math.Sin(float64(i)*0.08)
				}
			}
			if _, err := st.Replace(TrendSnapshot{
				Points: pts,
				Series: []TrendSeries{{ID: "s0", Label: "Metric", Values: vals}},
			}, false); err != nil {
				t.Fatal(err)
			}
			xs, _ := st.XPositions()
			y := NewLinear(0, 100)
			avail := Rect{X: 4, Y: 4, W: 632, H: 232}
			var index TrendReadoutIndex
			for _, sel := range []int{0, n / 4, n / 3, n / 2, n - 1} {
				got := index.Place(&st, &st, nil, xs, y, sel, 640, 240, avail, 160, 84, xs[sel]*640, nil)
				if got.X < avail.X-0.5 || got.X+got.W > avail.X+avail.W+0.5 || got.Y < avail.Y-0.5 || got.Y+got.H > avail.Y+avail.H+0.5 {
					t.Fatalf("n=%d sel=%d placement %+v outside avail %+v", n, sel, got, avail)
				}
			}
		})
	}
}

type recordPathSink struct {
	ops []string
}

func (s *recordPathSink) MoveTo(x, y float32) {
	s.ops = append(s.ops, fmt.Sprintf("M%.3f,%.3f", x, y))
}
func (s *recordPathSink) LineTo(x, y float32) {
	s.ops = append(s.ops, fmt.Sprintf("L%.3f,%.3f", x, y))
}
func (s *recordPathSink) CubeTo(cx1, cy1, cx2, cy2, x, y float32) {
	s.ops = append(s.ops, fmt.Sprintf("C%.3f,%.3f,%.3f,%.3f,%.3f,%.3f", cx1, cy1, cx2, cy2, x, y))
}
func (s *recordPathSink) Close() {
	s.ops = append(s.ops, "Z")
}

func TestBuildAreaAndLinePathsMatchesSeparateCalls(t *testing.T) {
	nan := float32(math.NaN())
	xs := []float32{0.05, 0.2, 0.35, 0.5, 0.65, 0.8, 0.95}
	hi := []float32{0.6, 0.8, 0.7, nan, 0.5, 0.9, 0.4}
	lo := []float32{0.2, 0.3, 0.25, nan, 0.1, 0.2, 0.15}
	r := Rect{X: 10, Y: 20, W: 400, H: 200}
	for _, curve := range []Curve{CurveLinear, CurveMonotone, CurveStep, CurveStepBefore, CurveStepAfter} {
		var combinedFill, combinedStroke, sepFill, sepStroke recordPathSink
		BuildAreaAndLinePaths(&combinedFill, &combinedStroke, r, xs, lo, hi, curve)
		BuildAreaAndLinePaths(&sepFill, nil, r, xs, lo, hi, curve)
		BuildLinePath(&sepStroke, r, xs, hi, curve)
		if len(combinedFill.ops) == 0 || len(combinedStroke.ops) == 0 {
			t.Fatalf("curve %d produced empty path", curve)
		}
		if fmt.Sprint(combinedFill.ops) != fmt.Sprint(sepFill.ops) {
			t.Fatalf("curve %d fill mismatch:\ncombined=%v\nseparate=%v", curve, combinedFill.ops, sepFill.ops)
		}
		if fmt.Sprint(combinedStroke.ops) != fmt.Sprint(sepStroke.ops) {
			t.Fatalf("curve %d stroke mismatch:\ncombined=%v\nseparate=%v", curve, combinedStroke.ops, sepStroke.ops)
		}
	}
}

func TestBuildAreaAndLinePathsGoldenGeometry(t *testing.T) {
	// Rect (0,0,100,100): px = 100*x, py = 100*(1-y).
	r := Rect{W: 100, H: 100}
	xs := []float32{0, 0.5, 1}
	hi := []float32{0.2, 0.8, 0.4}
	lo := []float32{0.1, 0.3, 0.2}

	cases := []struct {
		name       string
		curve      Curve
		wantStroke []string
		wantFill   []string
	}{
		{
			name:       "Linear",
			curve:      CurveLinear,
			wantStroke: []string{"M0.000,80.000", "L50.000,20.000", "L100.000,60.000"},
			wantFill:   []string{"M0.000,80.000", "L50.000,20.000", "L100.000,60.000", "L100.000,80.000", "L50.000,70.000", "L0.000,90.000", "Z"},
		},
		{
			name:  "StepAfter",
			curve: CurveStepAfter,
			wantStroke: []string{
				"M0.000,80.000", "L50.000,80.000", "L50.000,20.000", "L100.000,20.000", "L100.000,60.000",
			},
			wantFill: []string{
				"M0.000,80.000", "L50.000,80.000", "L50.000,20.000", "L100.000,20.000", "L100.000,60.000",
				"L100.000,80.000", "L100.000,70.000", "L50.000,70.000", "L50.000,90.000", "L0.000,90.000", "Z",
			},
		},
		{
			name:  "StepBefore",
			curve: CurveStepBefore,
			wantStroke: []string{
				"M0.000,80.000", "L0.000,20.000", "L50.000,20.000", "L50.000,60.000", "L100.000,60.000",
			},
			wantFill: []string{
				"M0.000,80.000", "L0.000,20.000", "L50.000,20.000", "L50.000,60.000", "L100.000,60.000",
				"L100.000,80.000", "L50.000,80.000", "L50.000,70.000", "L0.000,70.000", "L0.000,90.000", "Z",
			},
		},
		{
			name:  "Step",
			curve: CurveStep,
			wantStroke: []string{
				"M0.000,80.000", "L25.000,80.000", "L25.000,20.000", "L50.000,20.000",
				"L75.000,20.000", "L75.000,60.000", "L100.000,60.000",
			},
			wantFill: []string{
				"M0.000,80.000", "L25.000,80.000", "L25.000,20.000", "L50.000,20.000",
				"L75.000,20.000", "L75.000,60.000", "L100.000,60.000",
				"L100.000,80.000", "L75.000,80.000", "L75.000,70.000", "L50.000,70.000",
				"L25.000,70.000", "L25.000,90.000", "L0.000,90.000", "Z",
			},
		},
		{
			// For hi=(0,80)->(50,20)->(100,60): turning point at x=50 => m1=0, m0=-1.8, m2=1.2.
			// For lo=(0,90)->(50,70)->(100,80): turning point at x=50 => m1=0, m0=-0.6, m2=0.3.
			name:  "Monotone",
			curve: CurveMonotone,
			wantStroke: []string{
				"M0.000,80.000",
				"C16.667,50.000,33.333,20.000,50.000,20.000",
				"C66.667,20.000,83.333,40.000,100.000,60.000",
			},
			wantFill: []string{
				"M0.000,80.000",
				"C16.667,50.000,33.333,20.000,50.000,20.000",
				"C66.667,20.000,83.333,40.000,100.000,60.000",
				"L100.000,80.000",
				"C83.333,75.000,66.667,70.000,50.000,70.000",
				"C33.333,70.000,16.667,80.000,0.000,90.000",
				"Z",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var fillSink, strokeSink recordPathSink
			BuildAreaAndLinePaths(&fillSink, &strokeSink, r, xs, lo, hi, tc.curve)
			if fmt.Sprint(strokeSink.ops) != fmt.Sprint(tc.wantStroke) {
				t.Fatalf("stroke ops = %v, want %v", strokeSink.ops, tc.wantStroke)
			}
			if fmt.Sprint(fillSink.ops) != fmt.Sprint(tc.wantFill) {
				t.Fatalf("fill ops = %v, want %v", fillSink.ops, tc.wantFill)
			}
		})
	}
}

func TestTrendMotionSelectedXDecoupledFromMissingFirstSeries(t *testing.T) {
	var st TrendState
	makeSnap := func(midX float64) TrendSnapshot {
		return TrendSnapshot{
			Points: []TrendPoint{
				{ID: "a", Label: "A", X: 0},
				{ID: "b", Label: "B", X: midX},
				{ID: "c", Label: "C", X: 10},
			},
			Series: []TrendSeries{
				{ID: "s0", Label: "Sparse", Values: []float64{25, math.NaN(), 25}},
				{ID: "s1", Label: "Solid", Values: []float64{50, 50, 50}},
			},
		}
	}
	if _, err := st.Replace(makeSnap(1), false); err != nil {
		t.Fatal(err)
	}
	y := NewLinear(0, 100)
	t0 := time.Unix(100, 0)
	dur := 280 * time.Millisecond
	var m TrendMotionState
	xs0, _ := st.XPositions()
	m.Prepare(t0, dur, &st, &st, xs0, y, false, nil)

	// Move point "b" from X=1 to X=9 while Series 0 is NaN at "b".
	if _, err := st.Replace(makeSnap(9), false); err != nil {
		t.Fatal(err)
	}
	xs1, _ := st.XPositions()
	m.Prepare(t0.Add(time.Second), dur, &st, &st, xs1, y, false, nil)

	if !m.AnimatesSelected(1) || !m.animatesX(1) {
		t.Fatal("AnimatesSelected/animatesX(1) = false when first visible series is NaN at selected point")
	}
	m.Series[1].Sample(0.5, 200, 1)
	selX, ok := m.SelectedX(1, 0.5)
	if !ok {
		t.Fatal("SelectedX(1, 0.5) returned ok=false")
	}
	if math.Abs(float64(selX-m.Series[1].Xs[1])) > 1e-4 {
		t.Fatalf("SelectedX=%.5f diverged from valid series sampled X=%.5f", selX, m.Series[1].Xs[1])
	}
}

func TestTrendMotionSettledReorderDoesNotTriggerSpuriousXAnimation(t *testing.T) {
	var st TrendState
	y := NewLinear(0, 100)
	t0 := time.Unix(100, 0)
	dur := 280 * time.Millisecond
	var m TrendMotionState

	// Initial order [a, b].
	if _, err := st.Replace(TrendSnapshot{
		Points: []TrendPoint{{ID: "a", Label: "A", X: 0}, {ID: "b", Label: "B", X: 1}},
		Series: []TrendSeries{{ID: "s0", Label: "M", Values: []float64{40, 60}}},
	}, false); err != nil {
		t.Fatal(err)
	}
	xs0, _ := st.XPositions()
	m.Prepare(t0, dur, &st, &st, xs0, y, false, nil)

	// Reorder to [b, a] and let the animation complete fully.
	if _, err := st.Replace(TrendSnapshot{
		Points: []TrendPoint{{ID: "b", Label: "B", X: 0}, {ID: "a", Label: "A", X: 1}},
		Series: []TrendSeries{{ID: "s0", Label: "M", Values: []float64{60, 40}}},
	}, false); err != nil {
		t.Fatal(err)
	}
	xs1, _ := st.XPositions()
	m.Prepare(t0.Add(time.Second), dur, &st, &st, xs1, y, false, nil)

	// After the reorder animation has fully settled (q == 1), change only point "a"'s Y value.
	if _, err := st.Replace(TrendSnapshot{
		Points: []TrendPoint{{ID: "b", Label: "B", X: 0}, {ID: "a", Label: "A", X: 1}},
		Series: []TrendSeries{{ID: "s0", Label: "M", Values: []float64{60, 80}}},
	}, false); err != nil {
		t.Fatal(err)
	}
	xs2, _ := st.XPositions()
	m.Prepare(t0.Add(2*time.Second), dur, &st, &st, xs2, y, false, nil)

	if m.FromX[0] != m.ToX[0] {
		t.Fatalf("settled point 0 drifted on float32 rounding: FromX=%.10f ToX=%.10f", m.FromX[0], m.ToX[0])
	}
	if m.AnimatesSelected(0) {
		t.Fatalf("settled point 0 spuriously reported AnimatesSelected=true (FromX=%.10f ToX=%.10f)", m.FromX[0], m.ToX[0])
	}
}

func TestTrendReadoutIndexMostlyHiddenParity(t *testing.T) {
	const n = 256
	pts := make([]TrendPoint, n)
	vals := make([]float64, n)
	for i := range n {
		pts[i] = TrendPoint{ID: fmt.Sprintf("p%d", i), Label: fmt.Sprintf("T%d", i), X: float64(i)}
		vals[i] = 50 + 30*math.Sin(float64(i)*0.05)
	}
	// State A: 1 visible series. State B: 64 series with 63 hidden and only the last matching State A.
	var stOne, stMany TrendState
	if _, err := stOne.Replace(TrendSnapshot{
		Points: pts,
		Series: []TrendSeries{{ID: "vis", Label: "Vis", Values: vals}},
	}, false); err != nil {
		t.Fatal(err)
	}
	manySeries := make([]TrendSeries, 64)
	for k := range 63 {
		v := make([]float64, n)
		for i := range n {
			v[i] = float64((k*17 + i) % 100)
		}
		manySeries[k] = TrendSeries{ID: fmt.Sprintf("h%d", k), Label: fmt.Sprintf("H%d", k), Values: v}
	}
	manySeries[63] = TrendSeries{ID: "vis", Label: "Vis", Values: vals}
	if _, err := stMany.Replace(TrendSnapshot{Points: pts, Series: manySeries}, false); err != nil {
		t.Fatal(err)
	}
	for k := range 63 {
		stMany.SetSeriesVisible(fmt.Sprintf("h%d", k), false)
	}
	xs, _ := stOne.XPositions()
	y := NewLinear(0, 100)
	avail := Rect{X: 4, Y: 4, W: 632, H: 232}
	var idxOne, idxMany TrendReadoutIndex
	for _, sel := range []int{0, 64, 128, 255} {
		a := idxOne.Place(&stOne, &stOne, nil, xs, y, sel, 640, 240, avail, 160, 84, xs[sel]*640, nil)
		b := idxMany.Place(&stMany, &stMany, nil, xs, y, sel, 640, 240, avail, 160, 84, xs[sel]*640, nil)
		if a != b {
			t.Fatalf("sel=%d placement mismatch: 1-series=%+v vs 64-series(63 hidden)=%+v", sel, a, b)
		}
	}
}

func TestClipAreaPathsWideOutlierPositionBoundedAllocs(t *testing.T) {
	const n = 4096
	y := NewLinear(0, 1)
	r := Rect{W: 640, H: 240}
	buildSeries := func(outlierIdx int) ([]float32, []float32, []float32, []*WideOrdinates) {
		xs := make([]float32, n)
		ys := make([]float32, n)
		lows := make([]float32, n)
		wide := make([]*WideOrdinates, n)
		base := 0.0
		for i := range n {
			xs[i] = float32(i) / float32(n-1)
			val := 0.7
			if i == outlierIdx {
				val = 1e40
			}
			pt := ProjectTrendPoint(xs[i], val, &base, y)
			ys[i], lows[i], wide[i] = pt.Y, pt.Base, pt.Outside
		}
		return xs, ys, lows, wide
	}

	xsFirst, ysFirst, lowsFirst, wideFirst := buildSeries(0)
	xsLast, ysLast, lowsLast, wideLast := buildSeries(n - 1)
	var fillSink, strokeSink noopPathSink
	// Verify gradient bounds match regardless of outlier position.
	gTopFirst, gBotFirst := ClipAreaPaths(&fillSink, &strokeSink, r, xsFirst, ysFirst, lowsFirst, wideFirst, CurveLinear, 2)
	gTopLast, gBotLast := ClipAreaPaths(&fillSink, &strokeSink, r, xsLast, ysLast, lowsLast, wideLast, CurveLinear, 2)
	if gTopFirst != gTopLast || gBotFirst != gBotLast {
		t.Fatalf("gradient mismatch: first=(%v,%v) last=(%v,%v)", gTopFirst, gBotFirst, gTopLast, gBotLast)
	}
	allocsFirst := testing.AllocsPerRun(5, func() {
		ClipAreaPaths(&fillSink, &strokeSink, r, xsFirst, ysFirst, lowsFirst, wideFirst, CurveLinear, 2)
	})
	if allocsFirst > 128 {
		t.Fatalf("single wide outlier at index 0 allocated %.0f objects (want <= 128)", allocsFirst)
	}
}

func BenchmarkTrendReadoutRebuildMostlyHidden(b *testing.B) {
	run := func(b *testing.B, nPts, nSeries, hiddenCount int) {
		var st TrendState
		pts := make([]TrendPoint, nPts)
		series := make([]TrendSeries, nSeries)
		for k := range nSeries {
			vals := make([]float64, nPts)
			for i := range nPts {
				vals[i] = 50 + 30*math.Sin(float64(i)*0.02+float64(k))
			}
			series[k] = TrendSeries{ID: fmt.Sprintf("s%d", k), Label: fmt.Sprintf("S%d", k), Values: vals}
		}
		for i := range nPts {
			pts[i] = TrendPoint{ID: fmt.Sprintf("p%d", i), Label: fmt.Sprintf("T%d", i), X: float64(i)}
		}
		if _, err := st.Replace(TrendSnapshot{Points: pts, Series: series}, false); err != nil {
			b.Fatal(err)
		}
		for k := range hiddenCount {
			st.SetSeriesVisible(fmt.Sprintf("s%d", k), false)
		}
		xs, _ := st.XPositions()
		y := NewLinear(0, 100)
		avail := Rect{X: 4, Y: 4, W: 632, H: 232}
		var index TrendReadoutIndex
		b.ReportAllocs()
		step := 0
		for b.Loop() {
			step++
			// Vary plotW slightly to force cold rebuild without reallocating snapshot data.
			w := float32(640 + step%2)
			_ = index.Place(&st, &st, nil, xs, y, nPts/2, w, 240, avail, 184, 96, xs[nPts/2]*w, nil)
		}
	}
	b.Run("8x1_rebuild", func(b *testing.B) { run(b, 8, 1, 0) })
	b.Run("36x3_rebuild", func(b *testing.B) { run(b, 36, 3, 0) })
	b.Run("32768x1_visible", func(b *testing.B) { run(b, 32768, 1, 0) })
	b.Run("32768x64_hidden63", func(b *testing.B) { run(b, 32768, 64, 63) })
}

func BenchmarkClipAreaWideOutlier4096(b *testing.B) {
	const n = 4096
	y := NewLinear(0, 1)
	r := Rect{W: 640, H: 240}
	for _, tc := range []struct {
		name string
		idx  int
	}{
		{"First", 0},
		{"Middle", n / 2},
		{"Last", n - 1},
	} {
		b.Run(tc.name, func(b *testing.B) {
			xs := make([]float32, n)
			ys := make([]float32, n)
			lows := make([]float32, n)
			wide := make([]*WideOrdinates, n)
			base := 0.0
			for i := range n {
				xs[i] = float32(i) / float32(n-1)
				val := 0.7
				if i == tc.idx {
					val = 1e40
				}
				pt := ProjectTrendPoint(xs[i], val, &base, y)
				ys[i], lows[i], wide[i] = pt.Y, pt.Base, pt.Outside
			}
			var fillSink, strokeSink noopPathSink
			b.ReportAllocs()
			for b.Loop() {
				ClipAreaPaths(&fillSink, &strokeSink, r, xs, ys, lows, wide, CurveLinear, 2)
			}
		})
	}
}
