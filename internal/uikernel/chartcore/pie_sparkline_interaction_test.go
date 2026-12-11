package chartcore_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
)

func TestPieStateGeometryMotionAndHitTest(t *testing.T) {
	var st chartcore.PieState
	items := []chartcore.PieItem{
		{ID: "a", Label: "Alpha", Value: 25},
		{ID: "b", Label: "Beta", Value: 75},
		{ID: "z", Label: "Zero", Value: 0},
	}
	if changed, err := st.Replace(items, false); err != nil || !changed {
		t.Fatalf("PieState.Replace = (%v, %v)", changed, err)
	}
	if changed, err := st.Replace(items, false); err != nil || changed {
		t.Fatal("repeated PieState.Replace should be no-op")
	}
	// Reject negative, Inf, and exact rational sum overflow regardless of order.
	if _, err := st.Replace([]chartcore.PieItem{{ID: "x", Value: -1}}, false); err == nil {
		t.Fatal("negative pie value should fail")
	}
	if _, err := st.Replace([]chartcore.PieItem{
		{ID: "x", Value: chartcore.MaxDrawableValue},
		{ID: "y", Value: 1},
	}, false); err == nil {
		t.Fatal("exact rational sum exceeding MaxDrawableValue should fail")
	}

	gSolid := st.Composition(false)
	if !gSolid.Complete || gSolid.Total != 100 || len(gSolid.Slices) != 2 || chartcore.PieStatus(gSolid) != chartcore.PieStatusOK {
		t.Fatalf("solid composition = %+v", gSolid)
	}
	if gSolid.Slices[0].Pad != 0 {
		t.Fatalf("solid pie should have zero pad, got %g", gSolid.Slices[0].Pad)
	}
	gDonut := st.Composition(true)
	if gDonut.Slices[0].Pad <= 0 {
		t.Fatalf("donut pie should have positive pad, got %g", gDonut.Slices[0].Pad)
	}
	// Inspect, visibility, active item priority.
	if !st.Inspect("b") || st.InspectedID() != "b" {
		t.Fatal("PieState.Inspect failed")
	}
	if st.ActiveItemID("a", "b") != "a" || st.ActiveItemID("", "a") != "b" {
		t.Fatal("ActiveItemID priority mismatch")
	}
	st.SetItemVisible("b", false)
	if st.InspectedID() != "" || st.ActiveItemID("", "a") != "a" {
		t.Fatal("hiding inspected pie item should clear inspection")
	}
	st.SetItemVisible("b", true)
	st.SetInspectedID("b")
	st.SetItemVisible("b", false)
	st.SetInspectedID("b")
	st.SanitizeInspection()
	if st.InspectedID() != "" {
		t.Fatal("SanitizeInspection should clear hidden item")
	}
	if st.Inspect("b") || st.SetItemVisible("missing", true) {
		t.Fatal("hidden Inspect or unknown SetItemVisible should return false")
	}
	if _, _, ok := st.Item("missing"); ok {
		t.Fatal("missing Item should return false")
	}
	st.SetItemVisible("b", true)
	if item, idx, ok := st.Item("a"); !ok || idx != 0 || item.Label != "Alpha" {
		t.Fatalf("PieState.Item(a) = (%+v, %d, %v)", item, idx, ok)
	}
	if got := chartcore.FormatPieReading("Alpha", gSolid, 25, chartcore.FormatValue, "GB", "Missing"); !strings.Contains(got, "25 GB · 25.0%") {
		t.Fatalf("FormatPieReading = %q", got)
	}
	if val, share := chartcore.FormatPieItem(gSolid, math.NaN(), chartcore.FormatValue, "", "Missing"); val != "Missing" || share != "—" {
		t.Fatalf("FormatPieItem NaN = (%q, %q)", val, share)
	}

	// PieStatus unknown, zero, all hidden.
	var special chartcore.PieState
	_, _ = special.Replace([]chartcore.PieItem{{ID: "u", Value: math.NaN()}}, false)
	if chartcore.PieStatus(special.Composition(false)) != chartcore.PieStatusUnknown {
		t.Fatal("expected PieStatusUnknown")
	}
	_, _ = special.Replace([]chartcore.PieItem{{ID: "z", Value: 0}}, false)
	if chartcore.PieStatus(special.Composition(false)) != chartcore.PieStatusZero {
		t.Fatal("expected PieStatusZero")
	}
	special.SetItemVisible("z", false)
	if chartcore.PieStatus(special.Composition(false)) != chartcore.PieStatusAllHidden {
		t.Fatal("expected PieStatusAllHidden")
	}

	// Overflow-safe Pie() + Polar + BuildSectorPath.
	hugeSlices := chartcore.Pie([]float64{1e308, 1e308}, 0.02)
	if len(hugeSlices) != 2 || math.IsNaN(hugeSlices[0].End) || math.Abs(hugeSlices[1].End-2*math.Pi) > 1e-6 {
		t.Fatalf("overflow-safe Pie = %+v", hugeSlices)
	}
	var sink recordingSink
	chartcore.BuildSectorPath(&sink, 100, 100, 30, 80, gDonut.Slices[0])
	chartcore.BuildSectorPath(&sink, 100, 100, 0, 80, gSolid.Slices[1])
	if sink.closes != 2 || !sink.allFinite() {
		t.Fatalf("BuildSectorPath invalid: %+v", sink)
	}
	if r := chartcore.PieOuterRadius(chartcore.Rect{W: 200, H: 120}); r != 50 {
		t.Fatalf("PieOuterRadius = %g", r)
	}

	// PieMotionState enter -> same-topology transition -> reorder snap -> reduced.
	gCur := st.Composition(false)
	var pm chartcore.PieMotionState
	t0 := time.Unix(3000, 0)
	dur := 280 * time.Millisecond
	pm.Prepare(t0, dur, gCur, false)
	if !pm.Enter || pm.Progress(t0.Add(dur/2), dur) >= 1 {
		t.Fatal("PieMotionState initial enter failed")
	}
	_, _ = st.Replace([]chartcore.PieItem{
		{ID: "a", Label: "Alpha", Value: 60},
		{ID: "b", Label: "Beta", Value: 40},
		{ID: "z", Label: "Zero", Value: 0},
	}, false)
	gUpdated := st.Composition(false)
	pm.Prepare(t0.Add(dur), dur, gUpdated, false)
	if pm.Enter {
		t.Fatal("same-topology update should not be Enter")
	}
	midAngles := pm.Angles(0.5)
	if len(midAngles) != 2 || midAngles[0].End <= gCur.Slices[0].End || midAngles[0].End >= gUpdated.Slices[0].End {
		t.Fatalf("midAngles not interpolated: %+v", midAngles)
	}
	// Topology change snaps.
	st.SetItemVisible("b", false)
	pm.Prepare(t0.Add(dur*2), dur, st.Composition(false), false)
	if pm.Progress(t0.Add(dur*2), dur) != 1 {
		t.Fatal("visibility change should snap")
	}
	pm.StopMotion()
}

func TestSparklineStateGeomMotionBarsAndReadout(t *testing.T) {
	var st chartcore.SparklineState
	st.EnsureReady()
	// >64 points exercises hash-map duplicate validation.
	many := make([]chartcore.SparklinePoint, 70)
	for i := range many {
		many[i] = chartcore.SparklinePoint{ID: fmt.Sprintf("p%d", i), Label: fmt.Sprintf("T%d", i), Value: float64(i - 20)}
	}
	if changed, err := st.Replace(many); err != nil || !changed {
		t.Fatalf("large SparklineState.Replace = (%v, %v)", changed, err)
	}
	if changed, err := st.Replace(many); err != nil || changed {
		t.Fatal("repeat sparkline Replace should be no-op")
	}
	many[65].ID = "p0"
	if _, err := st.Replace(many); err == nil {
		t.Fatal("duplicate ID in >64 points should fail")
	}
	if _, err := st.Replace([]chartcore.SparklinePoint{{ID: "", Value: 1}}); err == nil {
		t.Fatal("empty ID should fail")
	}
	if _, err := st.Replace([]chartcore.SparklinePoint{{ID: "a", Value: 1}, {ID: "a", Value: 2}}); err == nil {
		t.Fatal("duplicate ID in <=64 points should fail")
	}
	if _, err := st.Replace([]chartcore.SparklinePoint{{ID: "a", Value: math.Inf(1)}}); err == nil {
		t.Fatal("Inf value should fail")
	}
	if !st.Inspect("p5") || st.SelectedID() != "p5" || st.SelectedIndex() != 5 {
		t.Fatal("SparklineState.Inspect failed")
	}
	if st.Inspect("missing") || !st.Inspect("") || st.SelectedID() != "" {
		t.Fatal("SparklineState.Inspect unknown/clear failed")
	}
	var nilSp *chartcore.SparklineState
	if nilSp.SelectedID() != "" || nilSp.SelectedIndex() != -1 || nilSp.Inspect("a") {
		t.Fatal("nil SparklineState guards failed")
	}

	// Default dimensions, curve conversion, plot rect, delta sign, readout strings.
	if w, h, rw := chartcore.SparklineDefaultDimensions(0, 0, -1, true, false); w != 88 || h != 24 || rw != 0 {
		t.Fatalf("inline default dims = (%g,%g,%g)", w, h, rw)
	}
	if _, h, _ := chartcore.SparklineDefaultDimensions(0, 0, 0, false, true); h != 48 {
		t.Fatalf("headered default height = %g", h)
	}
	if _, h, _ := chartcore.SparklineDefaultDimensions(0, 0, 0, false, false); h != 32 {
		t.Fatalf("bare default height = %g", h)
	}
	if chartcore.SparklineCurveToCore(chartcore.SparklineLinear) != chartcore.CurveLinear ||
		chartcore.SparklineCurveToCore(chartcore.SparklineStep) != chartcore.CurveStepAfter ||
		chartcore.SparklineCurveToCore(chartcore.SparklineSmooth) != chartcore.CurveMonotone {
		t.Fatal("SparklineCurveToCore mismatch")
	}
	if chartcore.SparklineDeltaSign("+4.2%") != 1 || chartcore.SparklineDeltaSign("↓1.5") != -1 ||
		chartcore.SparklineDeltaSign("+0.0%") != 0 || chartcore.SparklineDeltaSign("") != 0 || chartcore.SparklineDeltaSign("flat 2") != 0 {
		t.Fatal("SparklineDeltaSign mismatch")
	}
	cfg := chartcore.SparklineReadoutConfig{Label: "CPU", Change: "+5%", Unit: "%", ShowValue: true, MissingText: "Missing", EmptyText: "Empty"}
	p1, s1, num1, miss1, insp1 := chartcore.SparklineReadoutStrings(&st, cfg, chartcore.FormatValue)
	if p1 != "49%" || s1 != "+5%" || num1 != 49 || miss1 || insp1 {
		t.Fatalf("resting readout = (%q,%q,%g,%v,%v)", p1, s1, num1, miss1, insp1)
	}
	st.Inspect("p0")
	p2, s2, _, _, insp2 := chartcore.SparklineReadoutStrings(&st, cfg, chartcore.FormatValue)
	if !insp2 || p2 != "-20%" || s2 != "T0" {
		t.Fatalf("inspected readout = (%q,%q,%v)", p2, s2, insp2)
	}
	if sum := chartcore.SparklineSummaryReading(st.Points(), cfg, chartcore.FormatValue); sum != "49% (+5%)" {
		t.Fatalf("SparklineSummaryReading = %q", sum)
	}
	if pr := chartcore.SparklinePointReading(chartcore.SparklinePoint{Label: "T0", Value: math.NaN()}, chartcore.FormatValue, "%", "Missing"); pr != "T0: Missing" {
		t.Fatalf("SparklinePointReading = %q", pr)
	}
	if pr := chartcore.SparklinePointReading(chartcore.SparklinePoint{Value: 42}, chartcore.FormatValue, "%", "Missing"); pr != "42%" {
		t.Fatalf("SparklinePointReading unlabeled = %q", pr)
	}
	// Sparkline readout fallback branches: explicit Value, all-missing, empty, ShowValue dash.
	var emptySp, nanSp chartcore.SparklineState
	_, _ = nanSp.Replace([]chartcore.SparklinePoint{{ID: "n0", Value: math.NaN()}})
	nanSp.SetSelectedIndex(0)
	if p, _, _, miss, insp := chartcore.SparklineReadoutStrings(&nanSp, cfg, chartcore.FormatValue); !insp || !miss || p != "Missing" {
		t.Fatalf("inspected NaN readout = (%q, %v, %v)", p, miss, insp)
	}
	nanSp.SetSelectedIndex(-1)
	if p, _, _, miss, _ := chartcore.SparklineReadoutStrings(&nanSp, cfg, chartcore.FormatValue); !miss || p != "Missing" {
		t.Fatalf("all-NaN resting readout = (%q, %v)", p, miss)
	}
	if p, _, _, miss, _ := chartcore.SparklineReadoutStrings(&emptySp, cfg, chartcore.FormatValue); !miss || p != "—" {
		t.Fatalf("empty ShowValue readout = (%q, %v)", p, miss)
	}
	cfgOverride := cfg
	cfgOverride.Value = "99.9%"
	if p, s, _, _, _ := chartcore.SparklineReadoutStrings(&emptySp, cfgOverride, chartcore.FormatValue); p != "99.9%" || s != "+5%" {
		t.Fatalf("override readout = (%q, %q)", p, s)
	}
	if sum := chartcore.SparklineSummaryReading(nil, cfgOverride, chartcore.FormatValue); sum != "99.9% (+5%)" {
		t.Fatalf("override summary = %q", sum)
	}
	cfgOverride.Change = ""
	if sum := chartcore.SparklineSummaryReading(nil, cfgOverride, chartcore.FormatValue); sum != "99.9%" {
		t.Fatalf("override summary no change = %q", sum)
	}
	if sum := chartcore.SparklineSummaryReading(nil, cfg, chartcore.FormatValue); sum != "Empty" {
		t.Fatalf("empty summary = %q", sum)
	}
	if sum := chartcore.SparklineSummaryReading(nanSp.Points(), cfg, chartcore.FormatValue); sum != "Missing" {
		t.Fatalf("nan summary = %q", sum)
	}

	// Geom.Compute constant-zero, constant-positive, constant-negative, explicit range, all-NaN, single-point.
	var gCache chartcore.SparklineGeomCache
	for _, pts := range [][]chartcore.SparklinePoint{
		{{ID: "0", Value: 0}},
		{{ID: "0", Value: 10}, {ID: "1", Value: 10}},
		{{ID: "0", Value: -10}, {ID: "1", Value: -10}},
		{{ID: "0", Value: math.NaN()}},
	} {
		var sTmp chartcore.SparklineState
		_, _ = sTmp.Replace(pts)
		_, yTmp, _, _ := gCache.Compute(&sTmp, chartcore.SparklineLine, true, chartcore.Range{}, false)
		if yTmp.Lo >= yTmp.Hi {
			t.Fatalf("constant/nan Geom.Compute invalid scale %+v for %+v", yTmp, pts)
		}
		_, yTmp2, _, _ := gCache.Compute(&sTmp, chartcore.SparklineLine, false, chartcore.Range{}, false)
		if yTmp2.Lo >= yTmp2.Hi {
			t.Fatalf("no-zero Geom.Compute invalid scale %+v", yTmp2)
		}
		_, yRng, _, _ := gCache.Compute(&sTmp, chartcore.SparklineLine, false, chartcore.Range{Min: -5, Max: 5}, true)
		if yRng.Lo != -5 || yRng.Hi != 5 {
			t.Fatalf("range Geom.Compute mismatch %+v", yRng)
		}
	}

	// SparklineSamples wide copy/resize, NeedsClip, LastFiniteIndex, EvalCurve, StopMotion.
	var spSamples, spCopy chartcore.SparklineSamples
	spSamples.Resize(3)
	widePt := chartcore.ProjectTrendPoint(0.5, 100, nil, chartcore.NewLinear(0, 1e-310))
	spSamples.Set(0, chartcore.TrendPaintPoint{X: 0, Y: 0.2})
	spSamples.Set(1, widePt)
	spSamples.Set(2, chartcore.TrendPaintPoint{X: 1, Y: float32(math.NaN())})
	if !spSamples.NeedsClip(100, 2) || spSamples.NeedsClip(0, 2) {
		t.Fatal("NeedsClip mismatch")
	}
	if chartcore.LastFiniteIndex(spSamples.Ys) != 1 || chartcore.LastFiniteIndex([]float32{float32(math.NaN())}) != -1 {
		t.Fatal("LastFiniteIndex mismatch")
	}
	spCopy.CopyFrom(spSamples)
	spCopy.Resize(2)
	spCopy.CopyFrom(chartcore.SparklineSamples{Xs: []float32{0}, Ys: []float32{0.5}, Lows: []float32{0}})
	if spCopy.Wide != nil {
		t.Fatal("CopyFrom non-wide should clear Wide")
	}
	if chartcore.SparklineEvalCurve(nil, nil, nil, chartcore.CurveLinear, 0.5) != 0.5 {
		t.Fatal("empty EvalCurve should return 0.5")
	}
	if chartcore.SparklineEvalCurve([]float32{0, 1}, []float32{0.2, 0.8}, nil, chartcore.CurveLinear, float32(math.NaN())) != 0.5 {
		t.Fatal("NaN EvalCurve should return 0.5")
	}
	if chartcore.SparklineMonotoneSlopes(nil, []float32{0, 1}, []float32{0, 1})[0] != 0 {
		t.Fatal("n<3 monotone slopes should be zero")
	}
	if chartcore.SparklinePlotRect(chartcore.Rect{W: 100, H: 20}, chartcore.SparklineLine, true).W <= 0 ||
		chartcore.SparklinePlotRect(chartcore.Rect{W: 100, H: 48}, chartcore.SparklineLine, false).W <= 0 {
		t.Fatal("SparklinePlotRect mismatch")
	}

	// Motion: enter -> points morph -> resample grid -> crossfade -> bar projection -> cursor glide.
	m := chartcore.NewSparklineMotionState()
	var sSmall chartcore.SparklineState
	_, _ = sSmall.Replace([]chartcore.SparklinePoint{
		{ID: "a", Value: -10}, {ID: "b", Value: 0}, {ID: "c", Value: 25}, {ID: "d", Value: 15},
	})
	t0 := time.Unix(4000, 0)
	dur := 240 * time.Millisecond
	xs, ySc, base, div := m.Geom.Compute(&sSmall, chartcore.SparklineLine, true, chartcore.Range{}, false)
	if !div || len(xs) != 4 {
		t.Fatalf("Geom.Compute = div=%v xs=%v", div, xs)
	}
	// Cache hit.
	xs2, _, _, _ := m.Geom.Compute(&sSmall, chartcore.SparklineLine, true, chartcore.Range{}, false)
	if &xs2[0] != &xs[0] {
		t.Fatal("Geom.Compute did not hit cache")
	}
	m.Prepare(t0, dur, &sSmall, xs, ySc, base, chartcore.SparklineLine, chartcore.CurveMonotone, false)
	m.MarkPainted(t0.Add(60 * time.Millisecond))
	// Change point count -> SparklineMorphResample!
	_, _ = sSmall.Replace([]chartcore.SparklinePoint{
		{ID: "a", Value: 5}, {ID: "b", Value: 15}, {ID: "c", Value: 30}, {ID: "d", Value: 20}, {ID: "e", Value: 35},
	})
	xs, ySc, base, _ = m.Geom.Compute(&sSmall, chartcore.SparklineLine, false, chartcore.Range{}, false)
	m.Prepare(t0.Add(100*time.Millisecond), dur, &sSmall, xs, ySc, base, chartcore.SparklineLine, chartcore.CurveStepAfter, false)
	if m.Mode != chartcore.SparklineMorphResample || len(m.GridXs) < 49 {
		t.Fatalf("expected SparklineMorphResample, got mode=%d grid=%d", m.Mode, len(m.GridXs))
	}
	m.SampleResampled(0.5)
	if len(m.Samples.Ys) != len(m.GridXs) {
		t.Fatal("SampleResampled length mismatch")
	}
	// Introduce NaN -> SparklineMorphCrossfade!
	_, _ = sSmall.Replace([]chartcore.SparklinePoint{
		{ID: "a", Value: 5}, {ID: "b", Value: math.NaN()}, {ID: "c", Value: 30},
	})
	xs, ySc, base, _ = m.Geom.Compute(&sSmall, chartcore.SparklineLine, false, chartcore.Range{}, false)
	m.Prepare(t0.Add(150*time.Millisecond), dur, &sSmall, xs, ySc, base, chartcore.SparklineLine, chartcore.CurveLinear, false)
	if m.Mode != chartcore.SparklineMorphCrossfade {
		t.Fatalf("expected SparklineMorphCrossfade with NaN, got %d", m.Mode)
	}
	// Cursor sync & glide.
	m.SyncCursor(t0, 120*time.Millisecond, 0, false)
	m.SyncCursor(t0.Add(50*time.Millisecond), 120*time.Millisecond, 2, false)
	cx, cy := m.CursorPosition(2, 1, 0.5)
	if !chartcore.IsFinite(float64(cx)) || !chartcore.IsFinite(float64(cy)) {
		t.Fatalf("CursorPosition invalid: %g, %g", cx, cy)
	}
	m.SyncCursor(t0, 120*time.Millisecond, -1, false)
	if m.CursorIndex != -1 {
		t.Fatal("SyncCursor(-1) did not clear cursor")
	}

	// Mid-flight resample retarget + crossfade retarget + CursorPosition during morph + StopMotion.
	m.MarkPainted(t0.Add(180 * time.Millisecond))
	_, _ = sSmall.Replace([]chartcore.SparklinePoint{
		{ID: "a", Value: 10}, {ID: "b", Value: 20}, {ID: "c", Value: 25},
	})
	xs, ySc, base, _ = m.Geom.Compute(&sSmall, chartcore.SparklineLine, false, chartcore.Range{}, false)
	m.Prepare(t0.Add(200*time.Millisecond), dur, &sSmall, xs, ySc, base, chartcore.SparklineLine, chartcore.CurveMonotone, false)
	// Same mask morph!
	_, _ = sSmall.Replace([]chartcore.SparklinePoint{
		{ID: "a", Value: 12}, {ID: "b", Value: 18}, {ID: "c", Value: 28},
	})
	xs, ySc, base, _ = m.Geom.Compute(&sSmall, chartcore.SparklineLine, false, chartcore.Range{}, false)
	m.Prepare(t0.Add(220*time.Millisecond), dur, &sSmall, xs, ySc, base, chartcore.SparklineLine, chartcore.CurveMonotone, false)
	m.SyncCursor(t0.Add(220*time.Millisecond), 120*time.Millisecond, 1, false)
	_, _ = m.CursorPosition(1, 0.5, 0.5)
	m.StopMotion()

	// Bar sparkline projection: single bar, narrow slot, clipped explicit window, mid-transition bars.
	var sBar chartcore.SparklineState
	_, _ = sBar.Replace([]chartcore.SparklinePoint{
		{ID: "0", Value: -10}, {ID: "1", Value: 0}, {ID: "2", Value: 20}, {ID: "3", Value: math.NaN()},
	})
	mBar := chartcore.NewSparklineMotionState()
	bxs, bySc, bBase, _ := mBar.Geom.Compute(&sBar, chartcore.SparklineBar, true, chartcore.Range{}, false)
	mBar.Prepare(t0, dur, &sBar, bxs, bySc, bBase, chartcore.SparklineBar, chartcore.CurveLinear, true)
	r := chartcore.Rect{W: 120, H: 36}
	plot := chartcore.SparklinePlotRect(r, chartcore.SparklineBar, false)
	barLayout := chartcore.ProjectSparklineBars(nil, &mBar, r, plot, 2, 1)
	if !barLayout.HasHighlight || len(barLayout.Marks) != 3 || !barLayout.Marks[0].Negative || !barLayout.Marks[1].IsZeroHairline {
		t.Fatalf("ProjectSparklineBars = %+v", barLayout)
	}
	// Retarget bar sparkline with sliding window + single-bar + narrow slot + explicit window clip.
	_, _ = sBar.Replace([]chartcore.SparklinePoint{{ID: "2", Value: 0.001}, {ID: "4", Value: -0.001}})
	bxs, bySc, bBase, _ = mBar.Geom.Compute(&sBar, chartcore.SparklineBar, true, chartcore.Range{}, false)
	mBar.Prepare(t0.Add(50*time.Millisecond), dur, &sBar, bxs, bySc, bBase, chartcore.SparklineBar, chartcore.CurveLinear, false)
	_ = chartcore.ProjectSparklineBars(nil, &mBar, chartcore.Rect{W: 4, H: 20}, chartcore.Rect{W: 4, H: 20}, -1, 0.5)
	var sOne chartcore.SparklineState
	_, _ = sOne.Replace([]chartcore.SparklinePoint{{ID: "only", Value: 5}})
	mOne := chartcore.NewSparklineMotionState()
	oxs, oySc, oBase, _ := mOne.Geom.Compute(&sOne, chartcore.SparklineBar, true, chartcore.Range{Min: 10, Max: 20}, true)
	mOne.Prepare(t0, dur, &sOne, oxs, oySc, oBase, chartcore.SparklineBar, chartcore.CurveLinear, true)
	if clipped := chartcore.ProjectSparklineBars(nil, &mOne, r, plot, -1, 1); len(clipped.Marks) != 0 {
		t.Fatalf("bar below positive window should be skipped: %+v", clipped.Marks)
	}
	oxs, oySc, oBase, _ = mOne.Geom.Compute(&sOne, chartcore.SparklineBar, true, chartcore.Range{}, false)
	mOne.Prepare(t0, dur, &sOne, oxs, oySc, oBase, chartcore.SparklineBar, chartcore.CurveLinear, true)
	if oneBar := chartcore.ProjectSparklineBars(nil, &mOne, r, plot, -1, 1); len(oneBar.Marks) != 1 {
		t.Fatalf("single bar projection failed: %+v", oneBar.Marks)
	}
}

func TestInteractionStateMachinesExhaustive(t *testing.T) {
	// UpdatePosition & AllowPress cancellation when turning non-interactive.
	var ptr chartcore.PlotPointer
	if !ptr.UpdatePosition(10, 20, 100, 100) || ptr.UpdatePosition(10, 20, 100, 100) || !ptr.UpdatePosition(12, 20, 100, 100) {
		t.Fatal("UpdatePosition movement tracking failed")
	}
	if !ptr.AllowPress(true, true) || ptr.AllowPress(true, false) || ptr.AllowPress(false, true) || !ptr.AllowPress(false, true) {
		t.Fatal("AllowPress cancel/recovery sequence failed")
	}

	xs := []float32{0.1, 0.5, 0.9}
	ids := []string{"p0", "p1", "p2"}
	idAt := func(i int) string { return ids[i] }

	// Trend selection full keyboard + non-interactive + out-of-range clamp.
	var tPtr chartcore.PlotPointer
	for _, tc := range []struct {
		start int
		key   chartcore.KeyAction
		want  int
	}{
		{-1, chartcore.KeyPrev, 2},
		{2, chartcore.KeyHome, 0},
		{0, chartcore.KeyEnd, 2},
		{2, chartcore.KeyEscape, -1},
		{-1, chartcore.KeyEscape, -1},
		{99, chartcore.KeyNone, -1},
	} {
		r := chartcore.StepTrendSelection(&tPtr, tc.start, xs, idAt, chartcore.TrendSelectInput{Interactive: true, Key: tc.key})
		if r.Selected != tc.want {
			t.Fatalf("trend key %d from %d = %d, want %d", tc.key, tc.start, r.Selected, tc.want)
		}
	}
	tPtr.Inspect("p1")
	if r := chartcore.StepTrendSelection(&tPtr, 1, xs, idAt, chartcore.TrendSelectInput{Interactive: false}); r.Selected != -1 {
		t.Fatalf("non-interactive trend should clear pointer selection: %+v", r)
	}

	// Bar selection full keyboard + non-interactive + click without pointerIdx + leave.
	var bSt chartcore.BarSelectState
	for _, tc := range []struct {
		start int
		key   chartcore.KeyAction
		want  int
	}{
		{-1, chartcore.KeyNext, 0},
		{0, chartcore.KeyNext, 1},
		{-1, chartcore.KeyPrev, 2},
		{2, chartcore.KeyPrev, 1},
		{1, chartcore.KeyHome, 0},
		{0, chartcore.KeyEnd, 2},
		{2, chartcore.KeyEscape, -1},
	} {
		r := chartcore.StepBarSelection(&bSt, tc.start, xs, idAt, chartcore.BarSelectInput{Interactive: true, Key: tc.key})
		if r.Selected != tc.want {
			t.Fatalf("bar key %d from %d = %d, want %d", tc.key, tc.start, r.Selected, tc.want)
		}
	}
	if r := chartcore.StepBarSelection(&bSt, 1, xs, idAt, chartcore.BarSelectInput{Interactive: true, Clicked: true, Activatable: true}); r.Activated != "p1" {
		t.Fatalf("bar click fallback activation failed: %+v", r)
	}
	bSt.Inspect("p1")
	if r := chartcore.StepBarSelection(&bSt, 1, xs, idAt, chartcore.BarSelectInput{Interactive: false}); r.Selected != -1 {
		t.Fatalf("non-interactive bar should clear pointer selection: %+v", r)
	}
	bSt.Inspect("p1")
	if r := chartcore.StepBarSelection(&bSt, 1, xs, idAt, chartcore.BarSelectInput{Interactive: true, Over: false}); r.Selected != -1 {
		t.Fatalf("bar leave should clear pointer selection: %+v", r)
	}

	// Pie selection full keyboard + non-interactive + leave.
	var pPtr chartcore.PlotPointer
	for _, tc := range []struct {
		start string
		key   chartcore.KeyAction
		want  string
	}{
		{"", chartcore.KeyNext, "p0"},
		{"", chartcore.KeyPrev, "p2"},
		{"p2", chartcore.KeyHome, "p0"},
		{"p0", chartcore.KeyEnd, "p2"},
		{"p2", chartcore.KeyEscape, ""},
	} {
		r := chartcore.StepPieSelection(&pPtr, tc.start, ids, func(string) bool { return true }, nil, chartcore.PieSelectInput{Interactive: true, Key: tc.key})
		if r.Inspected != tc.want {
			t.Fatalf("pie key %d from %q = %q, want %q", tc.key, tc.start, r.Inspected, tc.want)
		}
	}
	pPtr.Inspect("p0")
	if r := chartcore.StepPieSelection(&pPtr, "p0", ids, nil, nil, chartcore.PieSelectInput{Interactive: false}); r.Inspected != "" {
		t.Fatalf("non-interactive pie should clear pointer selection")
	}
	pPtr.Inspect("p0")
	if r := chartcore.StepPieSelection(&pPtr, "p0", ids, nil, nil, chartcore.PieSelectInput{Interactive: true, Over: false}); r.Inspected != "" {
		t.Fatalf("pie leave should clear pointer selection")
	}

	// Sparkline selection full keyboard + hover + leave + press cancel + focus left + rebind + non-interactive.
	sSt := chartcore.NewSparklineSelectState()
	for _, tc := range []struct {
		start int
		key   chartcore.KeyAction
		want  int
	}{
		{-1, chartcore.KeyNext, 0},
		{0, chartcore.KeyNext, 1},
		{-1, chartcore.KeyPrev, 2},
		{2, chartcore.KeyPrev, 1},
		{-1, chartcore.KeyPageDown, 1},
		{2, chartcore.KeyPageDown, 1},
		{0, chartcore.KeyPageUp, 1},
		{1, chartcore.KeyHome, 0},
		{0, chartcore.KeyEnd, 2},
		{2, chartcore.KeyEscape, -1},
	} {
		r := chartcore.StepSparklineSelection(&sSt, tc.start, xs, idAt, chartcore.SparklineSelectInput{Interactive: true, Key: tc.key})
		if r.Selected != tc.want {
			t.Fatalf("sparkline key %d from %d = %d, want %d", tc.key, tc.start, r.Selected, tc.want)
		}
	}
	// Hover -> leave.
	r := chartcore.StepSparklineSelection(&sSt, -1, xs, idAt, chartcore.SparklineSelectInput{
		Interactive: true, Over: true, Moved: true, LocalX: 50, BoundsW: 100, BoundsH: 32,
	})
	if r.Selected != 1 {
		t.Fatalf("sparkline hover = %+v", r)
	}
	r = chartcore.StepSparklineSelection(&sSt, 1, xs, idAt, chartcore.SparklineSelectInput{Interactive: true, Over: false})
	if r.Selected != -1 {
		t.Fatalf("sparkline leave = %+v", r)
	}
	// Press cancel & focus left & rebind & non-interactive.
	sSt.Inspect("p1")
	r = chartcore.StepSparklineSelection(&sSt, 1, xs, idAt, chartcore.SparklineSelectInput{Interactive: true, PressCanceled: true})
	if r.Selected != -1 {
		t.Fatalf("sparkline press cancel = %+v", r)
	}
	r = chartcore.StepSparklineSelection(&sSt, 1, xs, idAt, chartcore.SparklineSelectInput{Interactive: true, FocusLeft: true})
	if r.Selected != -1 {
		t.Fatalf("sparkline focus left = %+v", r)
	}
	r = chartcore.StepSparklineSelection(&sSt, 1, xs, idAt, chartcore.SparklineSelectInput{Rebound: true, Interactive: false, Disabled: true})
	if r.Selected != -1 {
		t.Fatalf("sparkline non-interactive disabled = %+v", r)
	}
}

func TestInteractionStateMachines(t *testing.T) {
	// PlotPointer & PointerMoved.
	if !chartcore.PointerMoved(1, 0, 0, 0, 0) || chartcore.PointerMoved(1, 0, 1, 0, 0) {
		t.Fatal("PointerMoved tolerance=0 mismatch")
	}
	var ptr chartcore.PlotPointer
	if !ptr.Rebind("owner1") || ptr.Rebind("owner1") {
		t.Fatal("Rebind mismatch")
	}
	ptr.Inspect("p1")
	if !ptr.Retire("owner1", "p1") || ptr.Retire("owner1", "p1") {
		t.Fatal("Retire mismatch")
	}
	ptr.Inspect("p2")
	ptr.Commit("p2")
	if ptr.Retire("owner1", "p2") {
		t.Fatal("committed pointer should not clear on retire")
	}

	// Trend selection.
	xs := []float32{0.1, 0.5, 0.9}
	ids := []string{"p0", "p1", "p2"}
	idAt := func(i int) string { return ids[i] }
	var tPtr chartcore.PlotPointer
	res := chartcore.StepTrendSelection(&tPtr, -1, xs, idAt, chartcore.TrendSelectInput{
		Interactive: true, Key: chartcore.KeyNext,
	})
	if res.Selected != 0 || !res.Announce {
		t.Fatalf("KeyNext trend = %+v", res)
	}
	res = chartcore.StepTrendSelection(&tPtr, 0, xs, idAt, chartcore.TrendSelectInput{
		Interactive: true, Over: true, Moved: true, LocalX: 90, Width: 100, Clicked: true, PressedInside: true, SelectClick: true, Activatable: true,
	})
	if res.Selected != 2 || res.Activated != "p2" {
		t.Fatalf("pointer click trend = %+v", res)
	}
	res = chartcore.StepTrendSelection(&tPtr, 2, xs, idAt, chartcore.TrendSelectInput{
		Interactive: true, Over: false,
	})
	if res.Selected != -1 {
		t.Fatalf("leave trend should clear pointer selection: %+v", res)
	}

	// Bar selection including orientation-flip capture cancel.
	var bSt chartcore.BarSelectState
	bRes := chartcore.StepBarSelection(&bSt, -1, xs, idAt, chartcore.BarSelectInput{
		Interactive: true, Over: true, Moved: true, Held: true, Pressed: true, PressedInside: true, LocalX: 50, BoundsW: 100, BoundsH: 100, CategoriesRev: 1,
	})
	if bRes.Selected != 1 || !bRes.PointerOwned {
		t.Fatalf("bar press = %+v", bRes)
	}
	// Flip orientation while held -> cancels click release!
	bRes = chartcore.StepBarSelection(&bSt, 1, xs, idAt, chartcore.BarSelectInput{
		Interactive: true, Over: true, Clicked: true, Horizontal: true, LocalY: 90, BoundsW: 100, BoundsH: 100, CategoriesRev: 1, Activatable: true,
	})
	if bRes.Activated != "" {
		t.Fatalf("orientation flip while held should cancel click activation: %+v", bRes)
	}

	// Pie selection.
	var pPtr chartcore.PlotPointer
	pRes := chartcore.StepPieSelection(&pPtr, "", ids, func(s string) bool { return s != "p1" }, func() string { return "p2" }, chartcore.PieSelectInput{
		Interactive: true, Over: true, Moved: true, Clicked: true,
	})
	if pRes.Inspected != "p2" || pRes.Activated != "p2" {
		t.Fatalf("pie click = %+v", pRes)
	}
	pRes = chartcore.StepPieSelection(&pPtr, "p2", ids, func(string) bool { return true }, nil, chartcore.PieSelectInput{
		Interactive: true, Key: chartcore.KeyPrev, Enter: true,
	})
	if pRes.Inspected != "p1" || pRes.Activated != "p1" || !pRes.Announce {
		t.Fatalf("pie key+enter = %+v", pRes)
	}

	// Sparkline selection (hover, touch scrub + tap, keyboard PageUp/Escape).
	sSt := chartcore.NewSparklineSelectState()
	sRes := chartcore.StepSparklineSelection(&sSt, -1, xs, idAt, chartcore.SparklineSelectInput{
		Interactive: true, Over: true, Pressed: true, IsTouch: true, LocalX: 50, BoundsW: 100, BoundsH: 32, Activatable: true,
	})
	if sRes.Selected != 1 {
		t.Fatalf("touch scrub = %+v", sRes)
	}
	// Release touch with click -> emits tapTarget!
	sRes = chartcore.StepSparklineSelection(&sSt, 1, xs, idAt, chartcore.SparklineSelectInput{
		Interactive: true, Over: true, Pressed: false, Clicked: true, LocalX: 50, BoundsW: 100, BoundsH: 32, Activatable: true,
	})
	if sRes.Selected != -1 || sRes.Activated != "p1" {
		t.Fatalf("touch tap release = %+v", sRes)
	}
	sRes = chartcore.StepSparklineSelection(&sSt, -1, xs, idAt, chartcore.SparklineSelectInput{
		Interactive: true, Key: chartcore.KeyPageUp, KeyActivation: true, Activatable: true,
	})
	if sRes.Selected != 1 || sRes.Activated != "p1" || !sRes.Announce {
		t.Fatalf("sparkline PageUp + keyActivate = %+v", sRes)
	}
}

func TestHotPathsZeroAllocations(t *testing.T) {
	xs := []float32{0.05, 0.25, 0.5, 0.75, 0.95}
	ids := []string{"p0", "p1", "p2", "p3", "p4"}
	idAt := func(i int) string { return ids[i] }

	if n := testing.AllocsPerRun(100, func() { _ = chartcore.Nearest(xs, 0.62) }); n != 0 {
		t.Errorf("Nearest allocated %g times", n)
	}

	avail := chartcore.Rect{X: 4, Y: 4, W: 300, H: 180}
	anchors := []float32{40, 90}
	curves := []chartcore.Point2D{{X: 20, Y: 40}, {X: 150, Y: 80}, {X: 260, Y: 30}}
	if n := testing.AllocsPerRun(100, func() {
		_ = chartcore.PlaceTrendReadout(avail, 120, 60, 150, anchors, curves)
	}); n != 0 {
		t.Errorf("PlaceTrendReadout allocated %g times", n)
	}

	barTops := []chartcore.BarFootprint{{XLo: 0.1, XHi: 0.3, YHi: 0.8}, {XLo: 0.6, XHi: 0.9, YHi: 0.3}}
	heightFn := func(float32) float32 { return 70 }
	if n := testing.AllocsPerRun(100, func() {
		_ = chartcore.PlaceBarFloatingReadout(chartcore.Rect{W: 400, H: 220}, 400, chartcore.Span{Lo: 0.4, Hi: 0.5}, false, 140, heightFn, barTops)
	}); n != 0 {
		t.Errorf("PlaceBarFloatingReadout allocated %g times", n)
	}

	var barSt chartcore.BarState
	cats, series, _ := sampleBarInputs()
	_, _ = barSt.Replace(cats, series, nil, false)
	barG := barSt.BarGeometry(chartcore.BarStacked)
	var orderCache chartcore.BarReadoutOrderCache
	_ = orderCache.SeriesIndices(&barSt, &barSt, barG, 0, true, false)
	if n := testing.AllocsPerRun(100, func() {
		_ = orderCache.SeriesIndices(&barSt, &barSt, barG, 0, true, false)
	}); n != 0 {
		t.Errorf("BarReadoutOrderCache warm hit allocated %g times", n)
	}

	var ts chartcore.TrendState
	snap := sampleTrendSnapshot()
	_, _ = ts.Replace(snap, false)
	if n := testing.AllocsPerRun(100, func() {
		_ = ts.SameSeriesValues(len(snap.Series), func(i int) (string, string, []float64) {
			s := snap.Series[i]
			return s.ID, s.Label, s.Values
		})
		_ = ts.SamePoints(len(snap.Points), func(i int) (string, string, float64) {
			p := snap.Points[i]
			return p.ID, p.Label, p.X
		})
	}); n != 0 {
		t.Errorf("TrendState.SameSeriesValues/SamePoints allocated %g times", n)
	}
	txs, _ := ts.XPositions()
	ty, _ := ts.LineScale(chartcore.Range{}, false, nil, nil)
	var tm chartcore.TrendMotionState
	t0 := time.Unix(5000, 0)
	tm.Prepare(t0, 280*time.Millisecond, &ts, &ts, txs, ty, false, nil)
	tm.Series[0].Sample(0.5, 200, 2)
	tm.Series[0].UpdateIsolated()
	if n := testing.AllocsPerRun(100, func() {
		_ = tm.Series[0].Sample(0.5, 200, 2)
		tm.Series[0].UpdateIsolated()
	}); n != 0 {
		t.Errorf("TrendMotionSeries.Sample/UpdateIsolated allocated %g times", n)
	}

	ancBuf := make([]float32, 0, 8)
	crvBuf := make([]chartcore.Point2D, 0, 16)
	if n := testing.AllocsPerRun(100, func() {
		ancBuf, crvBuf = chartcore.CollectTrendReadoutPoints(ancBuf, crvBuf, &ts, nil, txs, ty, 0, 200, 100)
	}); n != 0 {
		t.Errorf("CollectTrendReadoutPoints allocated %g times", n)
	}

	crossBuf := make([]chartcore.Span, 0, 8)
	tops := []float32{20, 80}
	ws := []float32{50, 50}
	hs := []float32{18, 18}
	if n := testing.AllocsPerRun(100, func() {
		crossBuf = chartcore.CrosshairAvoidSegments(crossBuf, 370, chartcore.Rect{W: 400, H: 200}, tops, ws, hs, 4, 2)
	}); n != 0 {
		t.Errorf("CrosshairAvoidSegments allocated %g times", n)
	}

	var sBar chartcore.SparklineState
	_, _ = sBar.Replace([]chartcore.SparklinePoint{{ID: "0", Value: 10}, {ID: "1", Value: -5}, {ID: "2", Value: 0}})
	mBar := chartcore.NewSparklineMotionState()
	bxs, bySc, bBase, _ := mBar.Geom.Compute(&sBar, chartcore.SparklineBar, true, chartcore.Range{}, false)
	mBar.Prepare(t0, 240*time.Millisecond, &sBar, bxs, bySc, bBase, chartcore.SparklineBar, chartcore.CurveLinear, true)
	barBuf := make([]chartcore.SparklineBarMark, 0, 8)
	r := chartcore.Rect{W: 120, H: 36}
	plot := chartcore.SparklinePlotRect(r, chartcore.SparklineBar, false)
	if n := testing.AllocsPerRun(100, func() {
		barBuf = chartcore.ProjectSparklineBars(barBuf, &mBar, r, plot, 1, 1).Marks
	}); n != 0 {
		t.Errorf("ProjectSparklineBars allocated %g times", n)
	}

	var ptr chartcore.PlotPointer
	if n := testing.AllocsPerRun(100, func() {
		_ = chartcore.StepTrendSelection(&ptr, 1, xs, idAt, chartcore.TrendSelectInput{
			Interactive: true, Over: true, Moved: true, LocalX: 60, Width: 100,
		})
	}); n != 0 {
		t.Errorf("StepTrendSelection allocated %g times", n)
	}
}
