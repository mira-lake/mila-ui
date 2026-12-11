package chartcore_test

import (
	"math"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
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
		if !chartcore.IsFinite(float64(v)) {
			return false
		}
	}
	return true
}

func sampleTrendSnapshot() chartcore.TrendSnapshot {
	return chartcore.TrendSnapshot{
		Points: []chartcore.TrendPoint{
			{ID: "p0", Label: "Mon", X: 0},
			{ID: "p1", Label: "Tue", X: 1},
			{ID: "p2", Label: "Wed", X: 2},
		},
		Series: []chartcore.TrendSeries{
			{ID: "s0", Label: "Alpha", Values: []float64{10, 0, math.NaN()}},
			{ID: "s1", Label: "Beta", Values: []float64{30, 0, 5}},
		},
	}
}

func TestTrendStateValidationVisibilityAndAreaGeometry(t *testing.T) {
	var st chartcore.TrendState
	st.EnsureReady()
	if st.SelectedIndex() != -1 || st.SelectedID() != "" {
		t.Fatal("initial state should have no selection")
	}
	snap := sampleTrendSnapshot()
	changed, err := st.Replace(snap, false)
	if err != nil || !changed || st.Revision() != 1 || st.PointsRev() != 1 {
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
	// Force change refreshes revision while preserving PointsRev when points match.
	if changed, err := st.Replace(snap, true); err != nil || !changed || st.Revision() != 2 || st.PointsRev() != 1 {
		t.Fatalf("forceChange Replace failed: changed=%v rev=%d ptsRev=%d", changed, st.Revision(), st.PointsRev())
	}

	// Invalid snapshots leave state untouched.
	for _, bad := range []chartcore.TrendSnapshot{
		{Points: []chartcore.TrendPoint{{ID: "", X: 0}}},
		{Points: []chartcore.TrendPoint{{ID: "a", X: 0}, {ID: "a", X: 1}}},
		{Points: []chartcore.TrendPoint{{ID: "a", X: 1}, {ID: "b", X: 1}}},
		{Points: []chartcore.TrendPoint{{ID: "a", X: math.NaN()}}},
		{Points: []chartcore.TrendPoint{{ID: "a", X: -1e308}, {ID: "b", X: 1e308}}},
		{Points: snap.Points, Series: []chartcore.TrendSeries{{ID: "", Values: []float64{1, 2, 3}}}},
		{Points: snap.Points, Series: []chartcore.TrendSeries{{ID: "x", Values: []float64{1}}}},
		{Points: snap.Points, Series: []chartcore.TrendSeries{{ID: "x", Values: []float64{1, math.Inf(1), 3}}}},
		{Points: snap.Points, Series: []chartcore.TrendSeries{{ID: "x", Values: []float64{1, chartcore.MaxDrawableValue * 2, 3}}}},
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
	gNorm := st.AreaGeometry(chartcore.AreaNormalized)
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
	if (*chartcore.AreaGeometry)(nil).Clone() != nil {
		t.Fatal("nil Clone should return nil")
	}
	if gSame := st.AreaGeometry(chartcore.AreaNormalized); gSame != gNorm {
		t.Fatal("cached geometry was not reused")
	}
	gOverlay := st.AreaGeometry(chartcore.AreaOverlay)
	if !gOverlay.Valid || gOverlay.Hi != 30 {
		t.Fatalf("overlay geometry = %+v", gOverlay)
	}
	gStack := st.AreaGeometry(chartcore.AreaStacked)
	if !gStack.Valid || gStack.Hi != 40 {
		t.Fatalf("stacked geometry = %+v", gStack)
	}
	yScale, yTicks := gStack.Scale(chartcore.AreaStacked, chartcore.Range{}, false, []float64{50}, nil)
	if yScale.Hi < 50 || len(yTicks) == 0 {
		t.Fatalf("AreaGeometry.Scale = %+v %+v", yScale, yTicks)
	}
	normScale, _ := gNorm.Scale(chartcore.AreaNormalized, chartcore.Range{}, false, nil, nil)
	if normScale.Lo != 0 || normScale.Hi != 1 {
		t.Fatal("normalized Scale should be 0..1")
	}

	// Readings, footer status, line scale, series order.
	loc := chartcore.TrendLocale{Missing: "Missing", ShareUnknown: "?", Total: "Total"}
	if got := chartcore.FormatLineReading(&st, 2, chartcore.FormatValue, "ms", "Missing"); !strings.Contains(got, "Alpha: Missing") || !strings.Contains(got, "Beta: 5 ms") {
		t.Fatalf("FormatLineReading = %q", got)
	}
	if got := chartcore.FormatCompositionReading(&st, gNorm, 0, chartcore.FormatValue, "ms", loc); !strings.Contains(got, "25.0%") || !strings.Contains(got, "Total: 40 ms") {
		t.Fatalf("FormatCompositionReading = %q", got)
	}
	if got := chartcore.FormatCompositionReading(&st, gNorm, 1, chartcore.FormatValue, "", loc); !strings.Contains(got, "· —") {
		t.Fatalf("FormatCompositionReading zero total = %q", got)
	}
	if got := chartcore.FormatCompositionReading(&st, gNorm, 2, chartcore.FormatValue, "", loc); !strings.Contains(got, "· ?") {
		t.Fatalf("FormatCompositionReading incomplete = %q", got)
	}
	if got := chartcore.FormatSeriesValue(10, gNorm, 0, chartcore.FormatValue, loc); got != "10 · 25.0%" {
		t.Fatalf("FormatSeriesValue = %q", got)
	}
	if got := chartcore.FormatSeriesValue(math.NaN(), gNorm, 0, chartcore.FormatValue, loc); got != "Missing" {
		t.Fatalf("FormatSeriesValue NaN = %q", got)
	}
	if got := chartcore.FormatSeriesValue(0, gNorm, 1, chartcore.FormatValue, loc); got != "0 · —" {
		t.Fatalf("FormatSeriesValue zero = %q", got)
	}
	if got := chartcore.FormatSeriesValue(5, gNorm, 2, chartcore.FormatValue, loc); got != "5 · ?" {
		t.Fatalf("FormatSeriesValue incomplete = %q", got)
	}
	if chartcore.FormatLineReading(&st, -1, chartcore.FormatValue, "", "Missing") != "" {
		t.Fatal("out of range line reading should be empty")
	}
	if chartcore.FormatCompositionReading(&st, gNorm, -1, chartcore.FormatValue, "", loc) != "" {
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
	if msg, has := st.FooterStatus(true); msg != "areaNormalizedHelp" || !has {
		t.Fatalf("FooterStatus norm = (%q, %v)", msg, has)
	}
	if msg, has := st.FooterStatus(false); msg != "lineInspectHelp" || !has {
		t.Fatalf("FooterStatus line = (%q, %v)", msg, has)
	}
	st.SetSeriesVisible("s0", false)
	st.SetSeriesVisible("s1", false)
	if msg, has := st.FooterStatus(false); msg != "lineAllHidden" || has {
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
	if lScale, _ := st.LineScale(chartcore.Range{}, false, []float64{100}, nil); lScale.Hi < 100 {
		t.Fatalf("LineScale ignored threshold: %+v", lScale)
	}
	// Negative value invalidates AreaNormalized & stack overflow invalidates AreaStacked.
	var negSt chartcore.TrendState
	_, _ = negSt.Replace(chartcore.TrendSnapshot{
		Points: []chartcore.TrendPoint{{ID: "a", X: 0}},
		Series: []chartcore.TrendSeries{
			{ID: "s0", Values: []float64{-10}},
			{ID: "s1", Values: []float64{chartcore.MaxDrawableValue}},
			{ID: "s2", Values: []float64{chartcore.MaxDrawableValue}},
		},
	}, false)
	if negSt.AreaGeometry(chartcore.AreaNormalized).Valid {
		t.Fatal("negative value must invalidate normalized area")
	}
	if negSt.AreaGeometry(chartcore.AreaStacked).Valid {
		t.Fatal("overflowing stack sum must invalidate stacked area")
	}
	// All-missing series footer & equal-value line scale.
	var missingSt chartcore.TrendState
	_, _ = missingSt.Replace(chartcore.TrendSnapshot{
		Points: []chartcore.TrendPoint{{ID: "a", X: 0}},
		Series: []chartcore.TrendSeries{{ID: "s0", Values: []float64{math.NaN()}}},
	}, false)
	if msg, has := missingSt.FooterStatus(false); msg != "lineAllMissing" || has {
		t.Fatalf("all-missing footer = (%q, %v)", msg, has)
	}
	if ls, _ := missingSt.LineScale(chartcore.Range{}, false, nil, nil); ls.Lo != 0 || ls.Hi != 1 {
		t.Fatalf("unknown extent LineScale = %+v", ls)
	}
}

func TestThresholdsLayoutAndCrosshairAvoid(t *testing.T) {
	sc := chartcore.NewLinear(0, 100)
	vis := chartcore.FilterThresholds(nil, []float64{20, 80, 150, math.NaN(), 80}, []string{"Low", "High1", "Out", "Bad", "High2"}, sc, chartcore.FormatValue)
	if len(vis) != 3 || vis[0].Label != "High1 · 80" || vis[1].Label != "High2 · 80" || vis[2].Label != "Low · 20" {
		t.Fatalf("FilterThresholds = %+v", vis)
	}
	tops := make([]float32, 3)
	strip, below := chartcore.LayoutThresholds(tops, []float64{80, 79, 20}, []float32{60, 60, 50}, []float32{20, 20, 20}, sc, 400, 200, 3, 4, 184, 4)
	if below || strip != 68 || tops[1] < tops[0]+23 {
		t.Fatalf("LayoutThresholds = strip=%g below=%v tops=%v", strip, below, tops)
	}
	// Narrow plot pushes badges below.
	stripNarrow, belowNarrow := chartcore.LayoutThresholds(tops, []float64{80, 79, 20}, []float32{60, 60, 50}, []float32{20, 20, 20}, sc, 150, 200, 3, 4, 184, 4)
	if !belowNarrow || stripNarrow != 0 {
		t.Fatalf("narrow plot should push badges below: strip=%g below=%v", stripNarrow, belowNarrow)
	}
	// Crosshair segments split around intersecting badge.
	plot := chartcore.Rect{X: 0, Y: 10, W: 400, H: 200}
	segs := chartcore.CrosshairAvoidSegments(nil, 360, plot, []float32{40, 100}, []float32{60, 60}, []float32{20, 20}, 4, 2)
	if len(segs) != 3 || segs[0].Lo != 10 || segs[0].Hi != 48 || segs[2].Hi != 210 {
		t.Fatalf("CrosshairAvoidSegments = %+v", segs)
	}
	noTh := chartcore.CrosshairAvoidSegments(nil, 200, plot, nil, nil, nil, 4, 2)
	if len(noTh) != 1 || noTh[0].Lo != 10 || noTh[0].Hi != 210 {
		t.Fatalf("no-threshold crosshair = %+v", noTh)
	}
}

func TestTrendClipPathsAndMotion(t *testing.T) {
	// Subnormal scale span forces wide ordinates.
	subScale := chartcore.NewLinear(0, 1e-310)
	base0 := 0.0
	pt := chartcore.ProjectTrendPoint(0.5, 100, &base0, subScale)
	if pt.Outside == nil || pt.Outside.Y == nil || pt.Outside.Base == nil {
		t.Fatalf("expected wide ordinates for subnormal scale, got %+v", pt)
	}
	ptMid := chartcore.MixTrendPoint(chartcore.TrendPaintPoint{X: 0, Y: 0, Base: 0}, pt, 0.5)
	if ptMid.X != 0.25 || ptMid.Outside == nil {
		t.Fatalf("MixTrendPoint wide failed: %+v", ptMid)
	}
	if same := chartcore.MixWidePoint(pt, pt, 0.5, true); same != pt {
		t.Fatal("MixWidePoint identical endpoints should return a")
	}
	if cf := chartcore.CutFraction(big.NewFloat(0), big.NewFloat(10), 2.5); cf != 0.25 {
		t.Fatalf("CutFraction = %g", cf)
	}
	if cf := chartcore.CutFraction(big.NewFloat(5), big.NewFloat(5), 5); cf != 0 {
		t.Fatalf("CutFraction zero den = %g", cf)
	}

	r := chartcore.Rect{X: 0, Y: 0, W: 200, H: 100}
	xs := []float32{0.0, 0.25, 0.5, 0.75, 1.0}
	ys := []float32{0.2, 50.0, 0.5, float32(math.NaN()), -40.0}
	lows := []float32{0.0, 0.0, 0.0, float32(math.NaN()), 0.0}
	for _, curve := range []chartcore.Curve{
		chartcore.CurveLinear, chartcore.CurveMonotone,
		chartcore.CurveStepAfter, chartcore.CurveStepBefore, chartcore.CurveStep,
	} {
		var lineSink, fillSink, strokeSink recordingSink
		chartcore.ClipLinePath(&lineSink, r, xs, ys, nil, curve, 2)
		if lineSink.moves == 0 || !lineSink.allFinite() {
			t.Fatalf("ClipLinePath curve=%d invalid: %+v", curve, lineSink)
		}
		gt, gb := chartcore.ClipAreaPaths(&fillSink, &strokeSink, r, xs, ys, lows, nil, curve, 2)
		if fillSink.closes == 0 || !fillSink.allFinite() || !strokeSink.allFinite() || !chartcore.IsFinite(float64(gt)) || !chartcore.IsFinite(float64(gb)) {
			t.Fatalf("ClipAreaPaths curve=%d invalid: gt=%g gb=%g", curve, gt, gb)
		}
		var rawLine, rawArea recordingSink
		chartcore.BuildLinePath(&rawLine, r, xs, []float32{0.2, 0.8, 0.4, float32(math.NaN()), 0.6}, curve)
		chartcore.BuildAreaPath(&rawArea, r, xs, nil, []float32{0.2, 0.8, 0.4, float32(math.NaN()), 0.6}, curve)
		if rawLine.moves != 2 || rawArea.closes != 2 || !rawLine.allFinite() || !rawArea.allFinite() {
			t.Fatalf("BuildLine/AreaPath curve=%d invalid", curve)
		}
	}

	// Sign-preserving ±Inf clipping: +Inf clamps toward top window edge (y <= r.Y),
	// -Inf clamps toward bottom window edge (y >= r.Y+r.H), never collapsing to 0.
	var posInfSink, negInfSink recordingSink
	chartcore.ClipLinePath(&posInfSink, r, []float32{0, 1}, []float32{0.5, float32(math.Inf(1))}, nil, chartcore.CurveLinear, 1)
	chartcore.ClipLinePath(&negInfSink, r, []float32{0, 1}, []float32{0.5, float32(math.Inf(-1))}, nil, chartcore.CurveLinear, 1)
	if len(posInfSink.coords) < 4 || len(negInfSink.coords) < 4 || !posInfSink.allFinite() || !negInfSink.allFinite() {
		t.Fatalf("±Inf ClipLinePath missing or non-finite: pos=%v neg=%v", posInfSink.coords, negInfSink.coords)
	}
	posEndY := posInfSink.coords[len(posInfSink.coords)-1]
	negEndY := negInfSink.coords[len(negInfSink.coords)-1]
	if posEndY >= r.Y+r.H/2 || negEndY <= r.Y+r.H/2 {
		t.Fatalf("±Inf did not clamp to opposite edges: posEndY=%g negEndY=%g (mid=%g)", posEndY, negEndY, r.Y+r.H/2)
	}

	// TrendMotionState lifecycle & zero-alloc sampling.
	var ts chartcore.TrendState
	_, _ = ts.Replace(sampleTrendSnapshot(), false)
	xsPts, _ := ts.XPositions()
	ySc, _ := ts.LineScale(chartcore.Range{}, false, nil, nil)
	var motion chartcore.TrendMotionState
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
	g := ts.AreaGeometry(chartcore.AreaStacked)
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
	if chartcore.LineDimFactor(true) >= chartcore.LineDimFactor(false) {
		t.Fatal("LineDimFactor black should be smaller")
	}
	if mb := chartcore.LineMarkerBounds(r); mb.W != 216 || mb.H != 116 {
		t.Fatalf("LineMarkerBounds = %+v", mb)
	}
	if (chartcore.LineMarkerBounds(chartcore.Rect{})) != (chartcore.Rect{}) {
		t.Fatal("empty rect LineMarkerBounds should be empty")
	}
	anchors, curvePts := chartcore.CollectTrendReadoutPoints(nil, nil, &ts, g, xsPts, ySc, 0, 200, 100)
	if len(anchors) != 2 || len(curvePts) < 2 {
		t.Fatalf("CollectTrendReadoutPoints = anchors %d curve %d", len(anchors), len(curvePts))
	}
}
