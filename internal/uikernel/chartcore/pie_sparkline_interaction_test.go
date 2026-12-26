package chartcore

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

func TestPieStateGeometryMotionAndHitTest(t *testing.T) {
	var st PieState
	items := []PieItem{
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
	if _, err := st.Replace([]PieItem{{ID: "x", Value: -1}}, false); err == nil {
		t.Fatal("negative pie value should fail")
	}
	if _, err := st.Replace([]PieItem{
		{ID: "x", Value: MaxDrawableValue},
		{ID: "y", Value: 1},
	}, false); err == nil {
		t.Fatal("exact rational sum exceeding MaxDrawableValue should fail")
	}

	gSolid := st.Composition(false)
	if !gSolid.Complete || gSolid.Total != 100 || len(gSolid.Slices) != 2 || PieStatus(gSolid) != PieStatusOK {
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
	if got := FormatPieReading("Alpha", gSolid, 25, FormatValue, "GB", "Missing"); !strings.Contains(got, "25 GB · 25.0%") {
		t.Fatalf("FormatPieReading = %q", got)
	}
	if val, share := FormatPieItem(gSolid, math.NaN(), FormatValue, "", "Missing"); val != "Missing" || share != "—" {
		t.Fatalf("FormatPieItem NaN = (%q, %q)", val, share)
	}

	// PieStatus unknown, zero, all hidden.
	var special PieState
	_, _ = special.Replace([]PieItem{{ID: "u", Value: math.NaN()}}, false)
	if PieStatus(special.Composition(false)) != PieStatusUnknown {
		t.Fatal("expected PieStatusUnknown")
	}
	_, _ = special.Replace([]PieItem{{ID: "z", Value: 0}}, false)
	if PieStatus(special.Composition(false)) != PieStatusZero {
		t.Fatal("expected PieStatusZero")
	}
	special.SetItemVisible("z", false)
	if PieStatus(special.Composition(false)) != PieStatusAllHidden {
		t.Fatal("expected PieStatusAllHidden")
	}

	// Overflow-safe Pie() + Polar + BuildSectorPath.
	hugeSlices := Pie([]float64{1e308, 1e308}, 0.02)
	if len(hugeSlices) != 2 || math.IsNaN(hugeSlices[0].End) || math.Abs(hugeSlices[1].End-2*math.Pi) > 1e-6 {
		t.Fatalf("overflow-safe Pie = %+v", hugeSlices)
	}
	var sink recordingSink
	BuildSectorPath(&sink, 100, 100, 30, 80, gDonut.Slices[0])
	BuildSectorPath(&sink, 100, 100, 0, 80, gSolid.Slices[1])
	if sink.closes != 2 || !sink.allFinite() {
		t.Fatalf("BuildSectorPath invalid: %+v", sink)
	}
	if r := PieOuterRadius(Rect{W: 200, H: 120}); r != 50 {
		t.Fatalf("PieOuterRadius = %g", r)
	}

	// PieMotionState enter -> same-topology transition -> reorder snap -> reduced.
	gCur := st.Composition(false)
	var pm PieMotionState
	t0 := time.Unix(3000, 0)
	dur := 280 * time.Millisecond
	pm.Prepare(t0, dur, gCur, false)
	if !pm.Enter || pm.Progress(t0.Add(dur/2), dur) >= 1 {
		t.Fatal("PieMotionState initial enter failed")
	}
	_, _ = st.Replace([]PieItem{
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
	var st SparklineState
	st.EnsureReady()
	// >64 points exercises hash-map duplicate validation.
	many := make([]SparklinePoint, 70)
	for i := range many {
		many[i] = SparklinePoint{ID: fmt.Sprintf("p%d", i), Label: fmt.Sprintf("T%d", i), Value: float64(i - 20)}
	}
	if changed, err := st.Replace(many, false); err != nil || !changed {
		t.Fatalf("large SparklineState.Replace = (%v, %v)", changed, err)
	}
	if changed, err := st.Replace(many, false); err != nil || changed {
		t.Fatal("repeat sparkline Replace should be no-op")
	}
	many[65].ID = "p0"
	if _, err := st.Replace(many, false); err == nil {
		t.Fatal("duplicate ID in >64 points should fail")
	}
	if _, err := st.Replace([]SparklinePoint{{ID: "", Value: 1}}, false); err == nil {
		t.Fatal("empty ID should fail")
	}
	if _, err := st.Replace([]SparklinePoint{{ID: "a", Value: 1}, {ID: "a", Value: 2}}, false); err == nil {
		t.Fatal("duplicate ID in <=64 points should fail")
	}
	if _, err := st.Replace([]SparklinePoint{{ID: "a", Value: math.Inf(1)}}, false); err == nil {
		t.Fatal("Inf value should fail")
	}
	if !st.Inspect("p5") || st.SelectedID() != "p5" || st.SelectedIndex() != 5 {
		t.Fatal("SparklineState.Inspect failed")
	}
	if st.Inspect("missing") || !st.Inspect("") || st.SelectedID() != "" {
		t.Fatal("SparklineState.Inspect unknown/clear failed")
	}
	var nilSp *SparklineState
	if nilSp.SelectedID() != "" || nilSp.SelectedIndex() != -1 || nilSp.Inspect("a") {
		t.Fatal("nil SparklineState guards failed")
	}

	// Default dimensions, curve conversion, plot rect, delta sign, readout strings.
	if w, h, rw := SparklineDefaultDimensions(0, 0, -1, true, false); w != 88 || h != 24 || rw != 0 {
		t.Fatalf("inline default dims = (%g,%g,%g)", w, h, rw)
	}
	if _, h, _ := SparklineDefaultDimensions(0, 0, 0, false, true); h != 48 {
		t.Fatalf("headered default height = %g", h)
	}
	if _, h, _ := SparklineDefaultDimensions(0, 0, 0, false, false); h != 32 {
		t.Fatalf("bare default height = %g", h)
	}
	if SparklineCurveToCore(SparklineLinear) != CurveLinear ||
		SparklineCurveToCore(SparklineStep) != CurveStepAfter ||
		SparklineCurveToCore(SparklineSmooth) != CurveMonotone {
		t.Fatal("SparklineCurveToCore mismatch")
	}
	if SparklineDeltaSign("+4.2%") != 1 || SparklineDeltaSign("↓1.5") != -1 ||
		SparklineDeltaSign("+0.0%") != 0 || SparklineDeltaSign("") != 0 || SparklineDeltaSign("flat 2") != 0 {
		t.Fatal("SparklineDeltaSign mismatch")
	}
	cfg := SparklineReadoutConfig{Label: "CPU", Change: "+5%", Unit: "%", ShowValue: true, MissingText: "Missing", EmptyText: "Empty"}
	p1, s1, num1, miss1, insp1 := SparklineReadoutStrings(&st, cfg, FormatValue)
	if p1 != "49%" || s1 != "+5%" || num1 != 49 || miss1 || insp1 {
		t.Fatalf("resting readout = (%q,%q,%g,%v,%v)", p1, s1, num1, miss1, insp1)
	}
	st.Inspect("p0")
	p2, s2, _, _, insp2 := SparklineReadoutStrings(&st, cfg, FormatValue)
	if !insp2 || p2 != "-20%" || s2 != "T0" {
		t.Fatalf("inspected readout = (%q,%q,%v)", p2, s2, insp2)
	}
	if sum := SparklineSummaryReading(st.Points(), cfg, FormatValue); sum != "49% (+5%)" {
		t.Fatalf("SparklineSummaryReading = %q", sum)
	}
	if pr := SparklinePointReading(SparklinePoint{Label: "T0", Value: math.NaN()}, FormatValue, "%", "Missing"); pr != "T0: Missing" {
		t.Fatalf("SparklinePointReading = %q", pr)
	}
	if pr := SparklinePointReading(SparklinePoint{Value: 42}, FormatValue, "%", "Missing"); pr != "42%" {
		t.Fatalf("SparklinePointReading unlabeled = %q", pr)
	}
	// Sparkline readout fallback branches: explicit Value, all-missing, empty, ShowValue dash.
	var emptySp, nanSp SparklineState
	_, _ = nanSp.Replace([]SparklinePoint{{ID: "n0", Value: math.NaN()}}, false)
	nanSp.SetSelectedIndex(0)
	if p, _, _, miss, insp := SparklineReadoutStrings(&nanSp, cfg, FormatValue); !insp || !miss || p != "Missing" {
		t.Fatalf("inspected NaN readout = (%q, %v, %v)", p, miss, insp)
	}
	nanSp.SetSelectedIndex(-1)
	if p, _, _, miss, _ := SparklineReadoutStrings(&nanSp, cfg, FormatValue); !miss || p != "Missing" {
		t.Fatalf("all-NaN resting readout = (%q, %v)", p, miss)
	}
	if p, _, _, miss, _ := SparklineReadoutStrings(&emptySp, cfg, FormatValue); !miss || p != "—" {
		t.Fatalf("empty ShowValue readout = (%q, %v)", p, miss)
	}
	cfgOverride := cfg
	cfgOverride.Value = "99.9%"
	if p, s, _, _, _ := SparklineReadoutStrings(&emptySp, cfgOverride, FormatValue); p != "99.9%" || s != "+5%" {
		t.Fatalf("override readout = (%q, %q)", p, s)
	}
	if sum := SparklineSummaryReading(nil, cfgOverride, FormatValue); sum != "99.9% (+5%)" {
		t.Fatalf("override summary = %q", sum)
	}
	cfgOverride.Change = ""
	if sum := SparklineSummaryReading(nil, cfgOverride, FormatValue); sum != "99.9%" {
		t.Fatalf("override summary no change = %q", sum)
	}
	if sum := SparklineSummaryReading(nil, cfg, FormatValue); sum != "Empty" {
		t.Fatalf("empty summary = %q", sum)
	}
	if sum := SparklineSummaryReading(nanSp.Points(), cfg, FormatValue); sum != "Missing" {
		t.Fatalf("nan summary = %q", sum)
	}

	// Geom.Compute constant-zero, constant-positive, constant-negative, explicit range, all-NaN, single-point.
	var gCache SparklineGeomCache
	for _, pts := range [][]SparklinePoint{
		{{ID: "0", Value: 0}},
		{{ID: "0", Value: 10}, {ID: "1", Value: 10}},
		{{ID: "0", Value: -10}, {ID: "1", Value: -10}},
		{{ID: "0", Value: math.NaN()}},
	} {
		var sTmp SparklineState
		_, _ = sTmp.Replace(pts, false)
		_, yTmp, _, _ := gCache.Compute(&sTmp, SparklineLine, true, Range{}, false)
		if yTmp.Lo >= yTmp.Hi {
			t.Fatalf("constant/nan Geom.Compute invalid scale %+v for %+v", yTmp, pts)
		}
		_, yTmp2, _, _ := gCache.Compute(&sTmp, SparklineLine, false, Range{}, false)
		if yTmp2.Lo >= yTmp2.Hi {
			t.Fatalf("no-zero Geom.Compute invalid scale %+v", yTmp2)
		}
		_, yRng, _, _ := gCache.Compute(&sTmp, SparklineLine, false, Range{Min: -5, Max: 5}, true)
		if yRng.Lo != -5 || yRng.Hi != 5 {
			t.Fatalf("range Geom.Compute mismatch %+v", yRng)
		}
	}

	// SparklineSamples wide copy/resize, NeedsClip, LastFiniteIndex, EvalCurve, StopMotion.
	var spSamples, spCopy SparklineSamples
	spSamples.Resize(3)
	widePt := ProjectTrendPoint(0.5, 100, nil, NewLinear(0, 1e-310))
	spSamples.Set(0, TrendPaintPoint{X: 0, Y: 0.2})
	spSamples.Set(1, widePt)
	spSamples.Set(2, TrendPaintPoint{X: 1, Y: float32(math.NaN())})
	if !spSamples.NeedsClip(100, 2) || spSamples.NeedsClip(0, 2) {
		t.Fatal("NeedsClip mismatch")
	}
	if LastFiniteIndex(spSamples.Ys) != 1 || LastFiniteIndex([]float32{float32(math.NaN())}) != -1 {
		t.Fatal("LastFiniteIndex mismatch")
	}
	spCopy.CopyFrom(spSamples)
	spCopy.Resize(2)
	spCopy.CopyFrom(SparklineSamples{Xs: []float32{0}, Ys: []float32{0.5}, Lows: []float32{0}})
	if spCopy.Wide != nil {
		t.Fatal("CopyFrom non-wide should clear Wide")
	}
	if SparklineEvalCurve(nil, nil, nil, CurveLinear, 0.5) != 0.5 {
		t.Fatal("empty EvalCurve should return 0.5")
	}
	if SparklineEvalCurve([]float32{0, 1}, []float32{0.2, 0.8}, nil, CurveLinear, float32(math.NaN())) != 0.5 {
		t.Fatal("NaN EvalCurve should return 0.5")
	}
	if SparklineMonotoneSlopes(nil, []float32{0, 1}, []float32{0, 1})[0] != 0 {
		t.Fatal("n<3 monotone slopes should be zero")
	}
	if SparklinePlotRect(Rect{W: 100, H: 20}, SparklineLine, true).W <= 0 ||
		SparklinePlotRect(Rect{W: 100, H: 48}, SparklineLine, false).W <= 0 {
		t.Fatal("SparklinePlotRect mismatch")
	}

	// Motion: enter -> points morph -> resample grid -> crossfade -> bar projection -> cursor glide.
	m := NewSparklineMotionState()
	var sSmall SparklineState
	_, _ = sSmall.Replace([]SparklinePoint{
		{ID: "a", Value: -10}, {ID: "b", Value: 0}, {ID: "c", Value: 25}, {ID: "d", Value: 15},
	}, false)
	t0 := time.Unix(4000, 0)
	dur := 240 * time.Millisecond
	xs, ySc, base, div := m.Geom.Compute(&sSmall, SparklineLine, true, Range{}, false)
	if !div || len(xs) != 4 {
		t.Fatalf("Geom.Compute = div=%v xs=%v", div, xs)
	}
	// Cache hit.
	xs2, _, _, _ := m.Geom.Compute(&sSmall, SparklineLine, true, Range{}, false)
	if &xs2[0] != &xs[0] {
		t.Fatal("Geom.Compute did not hit cache")
	}
	m.Prepare(t0, dur, &sSmall, xs, ySc, base, SparklineLine, CurveMonotone, false)
	m.MarkPainted(t0.Add(60 * time.Millisecond))
	// Change point count -> SparklineMorphResample!
	_, _ = sSmall.Replace([]SparklinePoint{
		{ID: "a", Value: 5}, {ID: "b", Value: 15}, {ID: "c", Value: 30}, {ID: "d", Value: 20}, {ID: "e", Value: 35},
	}, false)
	xs, ySc, base, _ = m.Geom.Compute(&sSmall, SparklineLine, false, Range{}, false)
	m.Prepare(t0.Add(100*time.Millisecond), dur, &sSmall, xs, ySc, base, SparklineLine, CurveStepAfter, false)
	if m.Mode != SparklineMorphResample || len(m.GridXs) < 49 {
		t.Fatalf("expected SparklineMorphResample, got mode=%d grid=%d", m.Mode, len(m.GridXs))
	}
	m.SampleResampled(0.5)
	if len(m.Samples.Ys) != len(m.GridXs) {
		t.Fatal("SampleResampled length mismatch")
	}
	// Introduce NaN -> SparklineMorphCrossfade!
	_, _ = sSmall.Replace([]SparklinePoint{
		{ID: "a", Value: 5}, {ID: "b", Value: math.NaN()}, {ID: "c", Value: 30},
	}, false)
	xs, ySc, base, _ = m.Geom.Compute(&sSmall, SparklineLine, false, Range{}, false)
	m.Prepare(t0.Add(150*time.Millisecond), dur, &sSmall, xs, ySc, base, SparklineLine, CurveLinear, false)
	if m.Mode != SparklineMorphCrossfade {
		t.Fatalf("expected SparklineMorphCrossfade with NaN, got %d", m.Mode)
	}
	// Cursor sync & glide.
	m.SyncCursor(t0, 120*time.Millisecond, 0, false)
	m.SyncCursor(t0.Add(50*time.Millisecond), 120*time.Millisecond, 2, false)
	cx, cy := m.CursorPosition(2, 1, 0.5)
	if !kernelbase.IsFinite64(float64(cx)) || !kernelbase.IsFinite64(float64(cy)) {
		t.Fatalf("CursorPosition invalid: %g, %g", cx, cy)
	}
	m.SyncCursor(t0, 120*time.Millisecond, -1, false)
	if m.CursorIndex != -1 {
		t.Fatal("SyncCursor(-1) did not clear cursor")
	}

	// Mid-flight resample retarget + crossfade retarget + CursorPosition during morph + StopMotion.
	m.MarkPainted(t0.Add(180 * time.Millisecond))
	_, _ = sSmall.Replace([]SparklinePoint{
		{ID: "a", Value: 10}, {ID: "b", Value: 20}, {ID: "c", Value: 25},
	}, false)
	xs, ySc, base, _ = m.Geom.Compute(&sSmall, SparklineLine, false, Range{}, false)
	m.Prepare(t0.Add(200*time.Millisecond), dur, &sSmall, xs, ySc, base, SparklineLine, CurveMonotone, false)
	// Same mask morph!
	_, _ = sSmall.Replace([]SparklinePoint{
		{ID: "a", Value: 12}, {ID: "b", Value: 18}, {ID: "c", Value: 28},
	}, false)
	xs, ySc, base, _ = m.Geom.Compute(&sSmall, SparklineLine, false, Range{}, false)
	m.Prepare(t0.Add(220*time.Millisecond), dur, &sSmall, xs, ySc, base, SparklineLine, CurveMonotone, false)
	m.SyncCursor(t0.Add(220*time.Millisecond), 120*time.Millisecond, 1, false)
	_, _ = m.CursorPosition(1, 0.5, 0.5)
	m.StopMotion()

	// Bar sparkline projection: single bar, narrow slot, clipped explicit window, mid-transition bars.
	var sBar SparklineState
	_, _ = sBar.Replace([]SparklinePoint{
		{ID: "0", Value: -10}, {ID: "1", Value: 0}, {ID: "2", Value: 20}, {ID: "3", Value: math.NaN()},
	}, false)
	mBar := NewSparklineMotionState()
	bxs, bySc, bBase, _ := mBar.Geom.Compute(&sBar, SparklineBar, true, Range{}, false)
	mBar.Prepare(t0, dur, &sBar, bxs, bySc, bBase, SparklineBar, CurveLinear, true)
	r := Rect{W: 120, H: 36}
	plot := SparklinePlotRect(r, SparklineBar, false)
	barLayout := ProjectSparklineBars(nil, &mBar, r, plot, 2, 1)
	if !barLayout.HasHighlight || len(barLayout.Marks) != 3 || !barLayout.Marks[0].Negative || !barLayout.Marks[1].IsZeroHairline {
		t.Fatalf("ProjectSparklineBars = %+v", barLayout)
	}
	// Retarget bar sparkline with sliding window + single-bar + narrow slot + explicit window clip.
	_, _ = sBar.Replace([]SparklinePoint{{ID: "2", Value: 0.001}, {ID: "4", Value: -0.001}}, false)
	bxs, bySc, bBase, _ = mBar.Geom.Compute(&sBar, SparklineBar, true, Range{}, false)
	mBar.Prepare(t0.Add(50*time.Millisecond), dur, &sBar, bxs, bySc, bBase, SparklineBar, CurveLinear, false)
	_ = ProjectSparklineBars(nil, &mBar, Rect{W: 4, H: 20}, Rect{W: 4, H: 20}, -1, 0.5)
	var sOne SparklineState
	_, _ = sOne.Replace([]SparklinePoint{{ID: "only", Value: 5}}, false)
	mOne := NewSparklineMotionState()
	oxs, oySc, oBase, _ := mOne.Geom.Compute(&sOne, SparklineBar, true, Range{Min: 10, Max: 20}, true)
	mOne.Prepare(t0, dur, &sOne, oxs, oySc, oBase, SparklineBar, CurveLinear, true)
	if clipped := ProjectSparklineBars(nil, &mOne, r, plot, -1, 1); len(clipped.Marks) != 0 {
		t.Fatalf("bar below positive window should be skipped: %+v", clipped.Marks)
	}
	oxs, oySc, oBase, _ = mOne.Geom.Compute(&sOne, SparklineBar, true, Range{}, false)
	mOne.Prepare(t0, dur, &sOne, oxs, oySc, oBase, SparklineBar, CurveLinear, true)
	if oneBar := ProjectSparklineBars(nil, &mOne, r, plot, -1, 1); len(oneBar.Marks) != 1 {
		t.Fatalf("single bar projection failed: %+v", oneBar.Marks)
	}
}

func TestInteractionStateMachinesExhaustive(t *testing.T) {
	// UpdatePosition & AllowPress cancellation when turning non-interactive.
	var ptr PlotPointer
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
	var tPtr PlotPointer
	for _, tc := range []struct {
		start int
		key   KeyAction
		want  int
	}{
		{-1, KeyPrev, 2},
		{2, KeyHome, 0},
		{0, KeyEnd, 2},
		{2, KeyEscape, -1},
		{-1, KeyEscape, -1},
		{99, KeyNone, -1},
	} {
		r := StepTrendSelection(&tPtr, tc.start, xs, idAt, TrendSelectInput{Interactive: true, Key: tc.key})
		if r.Selected != tc.want {
			t.Fatalf("trend key %d from %d = %d, want %d", tc.key, tc.start, r.Selected, tc.want)
		}
	}
	tPtr.Inspect("p1")
	if r := StepTrendSelection(&tPtr, 1, xs, idAt, TrendSelectInput{Interactive: false}); r.Selected != -1 {
		t.Fatalf("non-interactive trend should clear pointer selection: %+v", r)
	}

	// Bar selection full keyboard + non-interactive + click without pointerIdx + leave.
	var bSt BarSelectState
	for _, tc := range []struct {
		start int
		key   KeyAction
		want  int
	}{
		{-1, KeyNext, 0},
		{0, KeyNext, 1},
		{-1, KeyPrev, 2},
		{2, KeyPrev, 1},
		{1, KeyHome, 0},
		{0, KeyEnd, 2},
		{2, KeyEscape, -1},
	} {
		r := StepBarSelection(&bSt, tc.start, xs, idAt, BarSelectInput{Interactive: true, Key: tc.key})
		if r.Selected != tc.want {
			t.Fatalf("bar key %d from %d = %d, want %d", tc.key, tc.start, r.Selected, tc.want)
		}
	}
	if r := StepBarSelection(&bSt, 1, xs, idAt, BarSelectInput{Interactive: true, Clicked: true, Activatable: true}); r.Activated != "p1" {
		t.Fatalf("bar click fallback activation failed: %+v", r)
	}
	bSt.Inspect("p1")
	if r := StepBarSelection(&bSt, 1, xs, idAt, BarSelectInput{Interactive: false}); r.Selected != -1 {
		t.Fatalf("non-interactive bar should clear pointer selection: %+v", r)
	}
	bSt.Inspect("p1")
	if r := StepBarSelection(&bSt, 1, xs, idAt, BarSelectInput{Interactive: true, Over: false}); r.Selected != -1 {
		t.Fatalf("bar leave should clear pointer selection: %+v", r)
	}

	// Pie selection full keyboard + non-interactive + leave.
	var pPtr PlotPointer
	for _, tc := range []struct {
		start string
		key   KeyAction
		want  string
	}{
		{"", KeyNext, "p0"},
		{"", KeyPrev, "p2"},
		{"p2", KeyHome, "p0"},
		{"p0", KeyEnd, "p2"},
		{"p2", KeyEscape, ""},
	} {
		r := StepPieSelection(&pPtr, tc.start, ids, func(string) bool { return true }, nil, PieSelectInput{Interactive: true, Key: tc.key})
		if r.Inspected != tc.want {
			t.Fatalf("pie key %d from %q = %q, want %q", tc.key, tc.start, r.Inspected, tc.want)
		}
	}
	pPtr.Inspect("p0")
	if r := StepPieSelection(&pPtr, "p0", ids, nil, nil, PieSelectInput{Interactive: false}); r.Inspected != "" {
		t.Fatalf("non-interactive pie should clear pointer selection")
	}
	pPtr.Inspect("p0")
	if r := StepPieSelection(&pPtr, "p0", ids, nil, nil, PieSelectInput{Interactive: true, Over: false}); r.Inspected != "" {
		t.Fatalf("pie leave should clear pointer selection")
	}

	// Sparkline selection full keyboard + hover + leave + press cancel + focus left + rebind + non-interactive.
	sSt := NewSparklineSelectState()
	for _, tc := range []struct {
		start int
		key   KeyAction
		want  int
	}{
		{-1, KeyNext, 0},
		{0, KeyNext, 1},
		{-1, KeyPrev, 2},
		{2, KeyPrev, 1},
		{-1, KeyPageDown, 1},
		{2, KeyPageDown, 1},
		{0, KeyPageUp, 1},
		{1, KeyHome, 0},
		{0, KeyEnd, 2},
		{2, KeyEscape, -1},
	} {
		r := StepSparklineSelection(&sSt, tc.start, xs, idAt, SparklineSelectInput{Interactive: true, Key: tc.key})
		if r.Selected != tc.want {
			t.Fatalf("sparkline key %d from %d = %d, want %d", tc.key, tc.start, r.Selected, tc.want)
		}
	}
	// Hover -> leave.
	r := StepSparklineSelection(&sSt, -1, xs, idAt, SparklineSelectInput{
		Interactive: true, Over: true, Moved: true, LocalX: 50, BoundsW: 100, BoundsH: 32,
	})
	if r.Selected != 1 {
		t.Fatalf("sparkline hover = %+v", r)
	}
	r = StepSparklineSelection(&sSt, 1, xs, idAt, SparklineSelectInput{Interactive: true, Over: false})
	if r.Selected != -1 {
		t.Fatalf("sparkline leave = %+v", r)
	}
	// Press cancel & focus left & rebind & non-interactive.
	sSt.Inspect("p1")
	r = StepSparklineSelection(&sSt, 1, xs, idAt, SparklineSelectInput{Interactive: true, PressCanceled: true})
	if r.Selected != -1 {
		t.Fatalf("sparkline press cancel = %+v", r)
	}
	r = StepSparklineSelection(&sSt, 1, xs, idAt, SparklineSelectInput{Interactive: true, FocusLeft: true})
	if r.Selected != -1 {
		t.Fatalf("sparkline focus left = %+v", r)
	}
	r = StepSparklineSelection(&sSt, 1, xs, idAt, SparklineSelectInput{Rebound: true, Interactive: false, Disabled: true})
	if r.Selected != -1 {
		t.Fatalf("sparkline non-interactive disabled = %+v", r)
	}
}

func TestInteractionStateMachines(t *testing.T) {
	// PlotPointer.
	var ptr PlotPointer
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
	var tPtr PlotPointer
	res := StepTrendSelection(&tPtr, -1, xs, idAt, TrendSelectInput{
		Interactive: true, Key: KeyNext,
	})
	if res.Selected != 0 || !res.Announce {
		t.Fatalf("KeyNext trend = %+v", res)
	}
	res = StepTrendSelection(&tPtr, 0, xs, idAt, TrendSelectInput{
		Interactive: true, Over: true, Moved: true, LocalX: 90, Width: 100, Clicked: true, PressedInside: true, SelectClick: true, Activatable: true,
	})
	if res.Selected != 2 || res.Activated != "p2" {
		t.Fatalf("pointer click trend = %+v", res)
	}
	res = StepTrendSelection(&tPtr, 2, xs, idAt, TrendSelectInput{
		Interactive: true, Over: false,
	})
	if res.Selected != -1 {
		t.Fatalf("leave trend should clear pointer selection: %+v", res)
	}

	// Bar selection including orientation-flip capture cancel.
	var bSt BarSelectState
	bRes := StepBarSelection(&bSt, -1, xs, idAt, BarSelectInput{
		Interactive: true, Over: true, Moved: true, Held: true, Pressed: true, PressedInside: true, LocalX: 50, BoundsW: 100, BoundsH: 100, CategoriesRev: 1,
	})
	if bRes.Selected != 1 || !bRes.PointerOwned {
		t.Fatalf("bar press = %+v", bRes)
	}
	// Flip orientation while held -> cancels click release!
	bRes = StepBarSelection(&bSt, 1, xs, idAt, BarSelectInput{
		Interactive: true, Over: true, Clicked: true, Horizontal: true, LocalY: 90, BoundsW: 100, BoundsH: 100, CategoriesRev: 1, Activatable: true,
	})
	if bRes.Activated != "" {
		t.Fatalf("orientation flip while held should cancel click activation: %+v", bRes)
	}

	// Pie selection.
	var pPtr PlotPointer
	pRes := StepPieSelection(&pPtr, "", ids, func(s string) bool { return s != "p1" }, func() string { return "p2" }, PieSelectInput{
		Interactive: true, Over: true, Moved: true, Clicked: true,
	})
	if pRes.Inspected != "p2" || pRes.Activated != "p2" {
		t.Fatalf("pie click = %+v", pRes)
	}
	pRes = StepPieSelection(&pPtr, "p2", ids, func(string) bool { return true }, nil, PieSelectInput{
		Interactive: true, Key: KeyPrev, Enter: true,
	})
	if pRes.Inspected != "p1" || pRes.Activated != "p1" || !pRes.Announce {
		t.Fatalf("pie key+enter = %+v", pRes)
	}

	// Sparkline selection (hover, touch scrub + tap, keyboard PageUp/Escape).
	sSt := NewSparklineSelectState()
	sRes := StepSparklineSelection(&sSt, -1, xs, idAt, SparklineSelectInput{
		Interactive: true, Over: true, Pressed: true, IsTouch: true, LocalX: 50, BoundsW: 100, BoundsH: 32, Activatable: true,
	})
	if sRes.Selected != 1 {
		t.Fatalf("touch scrub = %+v", sRes)
	}
	// Release touch with click -> emits tapTarget!
	sRes = StepSparklineSelection(&sSt, 1, xs, idAt, SparklineSelectInput{
		Interactive: true, Over: true, Pressed: false, Clicked: true, LocalX: 50, BoundsW: 100, BoundsH: 32, Activatable: true,
	})
	if sRes.Selected != -1 || sRes.Activated != "p1" {
		t.Fatalf("touch tap release = %+v", sRes)
	}
	sRes = StepSparklineSelection(&sSt, -1, xs, idAt, SparklineSelectInput{
		Interactive: true, Key: KeyPageUp, KeyActivation: true, Activatable: true,
	})
	if sRes.Selected != 1 || sRes.Activated != "p1" || !sRes.Announce {
		t.Fatalf("sparkline PageUp + keyActivate = %+v", sRes)
	}
}

func TestHotPathsZeroAllocations(t *testing.T) {
	xs := []float32{0.05, 0.25, 0.5, 0.75, 0.95}
	ids := []string{"p0", "p1", "p2", "p3", "p4"}
	idAt := func(i int) string { return ids[i] }

	if n := testing.AllocsPerRun(100, func() { _ = Nearest(xs, 0.62) }); n != 0 {
		t.Errorf("Nearest allocated %g times", n)
	}

	avail := Rect{X: 4, Y: 4, W: 300, H: 180}
	anchors := []float32{40, 90}
	curves := []Point2D{{X: 20, Y: 40}, {X: 150, Y: 80}, {X: 260, Y: 30}}
	if n := testing.AllocsPerRun(100, func() {
		_ = PlaceTrendReadout(avail, 120, 60, 150, anchors, curves)
	}); n != 0 {
		t.Errorf("PlaceTrendReadout allocated %g times", n)
	}

	barTops := []BarFootprint{{XLo: 0.1, XHi: 0.3, YHi: 0.8}, {XLo: 0.6, XHi: 0.9, YHi: 0.3}}
	heightFn := func(float32) float32 { return 70 }
	if n := testing.AllocsPerRun(100, func() {
		_ = PlaceBarFloatingReadout(Rect{W: 400, H: 220}, 400, Span{Lo: 0.4, Hi: 0.5}, false, 140, heightFn, barTops)
	}); n != 0 {
		t.Errorf("PlaceBarFloatingReadout allocated %g times", n)
	}

	var barSt BarState
	cats, series, _ := sampleBarInputs()
	_, _ = barSt.Replace(cats, series, nil, false)
	barG := barSt.BarGeometry(BarStacked)
	var orderCache BarReadoutOrderCache
	_ = orderCache.SeriesIndices(&barSt, &barSt, barG, 0, true, false)
	if n := testing.AllocsPerRun(100, func() {
		_ = orderCache.SeriesIndices(&barSt, &barSt, barG, 0, true, false)
	}); n != 0 {
		t.Errorf("BarReadoutOrderCache warm hit allocated %g times", n)
	}

	var ts TrendState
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
	ty, _ := ts.LineScale(Range{}, false, nil, nil)
	var tm TrendMotionState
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
	crvBuf := make([]Point2D, 0, 16)
	if n := testing.AllocsPerRun(100, func() {
		ancBuf, crvBuf = CollectTrendReadoutPoints(ancBuf, crvBuf, &ts, nil, txs, ty, 0, 200, 100)
	}); n != 0 {
		t.Errorf("CollectTrendReadoutPoints allocated %g times", n)
	}

	crossBuf := make([]Span, 0, 8)
	tops := []float32{20, 80}
	ws := []float32{50, 50}
	hs := []float32{18, 18}
	if n := testing.AllocsPerRun(100, func() {
		crossBuf = CrosshairAvoidSegments(crossBuf, 370, Rect{W: 400, H: 200}, tops, ws, hs, 4, 2)
	}); n != 0 {
		t.Errorf("CrosshairAvoidSegments allocated %g times", n)
	}

	var sBar SparklineState
	_, _ = sBar.Replace([]SparklinePoint{{ID: "0", Value: 10}, {ID: "1", Value: -5}, {ID: "2", Value: 0}}, false)
	mBar := NewSparklineMotionState()
	bxs, bySc, bBase, _ := mBar.Geom.Compute(&sBar, SparklineBar, true, Range{}, false)
	mBar.Prepare(t0, 240*time.Millisecond, &sBar, bxs, bySc, bBase, SparklineBar, CurveLinear, true)
	barBuf := make([]SparklineBarMark, 0, 8)
	r := Rect{W: 120, H: 36}
	plot := SparklinePlotRect(r, SparklineBar, false)
	if n := testing.AllocsPerRun(100, func() {
		barBuf = ProjectSparklineBars(barBuf, &mBar, r, plot, 1, 1).Marks
	}); n != 0 {
		t.Errorf("ProjectSparklineBars allocated %g times", n)
	}

	var ptr PlotPointer
	if n := testing.AllocsPerRun(100, func() {
		_ = StepTrendSelection(&ptr, 1, xs, idAt, TrendSelectInput{
			Interactive: true, Over: true, Moved: true, LocalX: 60, Width: 100,
		})
	}); n != 0 {
		t.Errorf("StepTrendSelection allocated %g times", n)
	}
}

func TestSparklineResampleGridBoundedOnLiveGrowth(t *testing.T) {
	var state SparklineState
	var geom SparklineGeomCache
	var motion SparklineMotionState

	state.EnsureReady()
	const duration = 240 * time.Millisecond
	baseTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	pts := make([]SparklinePoint, 0, 120)
	for i := range 2 {
		pts = append(pts, SparklinePoint{ID: fmt.Sprintf("p%d", i), Value: math.Sin(float64(i)) * 10})
	}
	if _, err := state.Replace(pts, false); err != nil {
		t.Fatal(err)
	}
	xs, y, base, _ := geom.Compute(&state, SparklineLine, false, Range{}, false)
	motion.Prepare(baseTime, duration, &state, xs, y, base, SparklineLine, CurveMonotone, false)
	motion.PaintedAt = baseTime

	for n := 3; n <= 120; n++ {
		now := baseTime.Add(time.Duration(n-2) * 50 * time.Millisecond)
		pts = append(pts, SparklinePoint{ID: fmt.Sprintf("p%d", n-1), Value: math.Sin(float64(n)) * 10})
		if _, err := state.Replace(pts, false); err != nil {
			t.Fatal(err)
		}
		xs, y, base, _ = geom.Compute(&state, SparklineLine, false, Range{}, false)
		motion.Prepare(now, duration, &state, xs, y, base, SparklineLine, CurveMonotone, false)
		dq := EaseOutCubic(motion.Started, now.Add(16*time.Millisecond), duration)
		motion.SampleResampled(dq)
		motion.PaintedAt = now.Add(16 * time.Millisecond)

		if n == 10 || n == 30 || n == 60 || n == 120 {
			t.Logf("n=%3d points -> Mode=%d len(GridXs)=%d cap(GridXs)=%d len(Samples.Xs)=%d",
				n, motion.Mode, len(motion.GridXs), cap(motion.GridXs), len(motion.Samples.Xs))
		}
	}

	const maxGrid = 49 + 120
	if len(motion.GridXs) > maxGrid {
		t.Fatalf("live growing sparkline accumulated %d resample vertices for 120 points (want <= %d)", len(motion.GridXs), maxGrid)
	}
}

func TestSparklineResampleBuffersShrinkOnDownsizeAndModeExit(t *testing.T) {
	makePts := func(n int, prefix string) []SparklinePoint {
		pts := make([]SparklinePoint, n)
		for i := range n {
			pts[i] = SparklinePoint{ID: fmt.Sprintf("%s-%d", prefix, i), Value: math.Sin(float64(i)) * 10}
		}
		return pts
	}
	const duration = 240 * time.Millisecond
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	growOversized := func() (SparklineState, SparklineGeomCache, SparklineMotionState, time.Time) {
		var st SparklineState
		var geom SparklineGeomCache
		var m SparklineMotionState
		st.EnsureReady()

		step := func(pts []SparklinePoint, now time.Time) {
			if _, err := st.Replace(pts, false); err != nil {
				t.Fatal(err)
			}
			xs, y, base, _ := geom.Compute(&st, SparklineLine, false, Range{}, false)
			m.Prepare(now, duration, &st, xs, y, base, SparklineLine, CurveMonotone, false)
			if m.Mode == SparklineMorphResample {
				m.SampleResampled(0.5)
			}
			m.PaintedAt = now.Add(16 * time.Millisecond)
		}
		// 600 -> 601 -> 602 within duration pushes Grid*, previous, and Samples caps above 512.
		step(makePts(600, "a"), t0)
		step(makePts(601, "a"), t0.Add(50*time.Millisecond))
		step(makePts(602, "a"), t0.Add(100*time.Millisecond))
		if cap(m.GridXs) <= maxRetainedSparklineGridCap ||
			cap(m.previous.Xs) <= maxRetainedSparklineGridCap ||
			cap(m.Samples.Xs) <= maxRetainedSparklineGridCap {
			t.Fatalf("setup failed to grow caps > %d: grid=%d prev=%d samples=%d",
				maxRetainedSparklineGridCap, cap(m.GridXs), cap(m.previous.Xs), cap(m.Samples.Xs))
		}
		return st, geom, m, t0.Add(150 * time.Millisecond)
	}

	// Case 1: Large -> small while staying in SparklineMorphResample must shrink Grid*, previous, and Samples.
	st1, geom1, m1, t1 := growOversized()
	if _, err := st1.Replace(makePts(8, "s"), false); err != nil {
		t.Fatal(err)
	}
	xs, y, base, _ := geom1.Compute(&st1, SparklineLine, false, Range{}, false)
	m1.Prepare(t1, duration, &st1, xs, y, base, SparklineLine, CurveMonotone, false)
	if m1.Mode != SparklineMorphResample {
		t.Fatalf("expected SparklineMorphResample on large->small line morph, got %d", m1.Mode)
	}
	m1.SampleResampled(0.5)
	if cap(m1.GridXs) > maxRetainedSparklineGridCap ||
		cap(m1.GridFromY) > maxRetainedSparklineGridCap ||
		cap(m1.GridToY) > maxRetainedSparklineGridCap ||
		cap(m1.previous.Xs) > maxRetainedSparklineGridCap ||
		cap(m1.Samples.Xs) > maxRetainedSparklineGridCap {
		t.Fatalf("large->small kept oversized caps (>%d): grid=%d fromY=%d toY=%d prev=%d samples=%d",
			maxRetainedSparklineGridCap, cap(m1.GridXs), cap(m1.GridFromY), cap(m1.GridToY), cap(m1.previous.Xs), cap(m1.Samples.Xs))
	}

	// Case 2: Exiting SparklineMorphResample (switching to small bar series) must release Grid*, previous, and Samples.
	st2, geom2, m2, t2 := growOversized()
	if _, err := st2.Replace(makePts(10, "b"), false); err != nil {
		t.Fatal(err)
	}
	xs, y, base, _ = geom2.Compute(&st2, SparklineBar, true, Range{}, false)
	m2.Prepare(t2, duration, &st2, xs, y, base, SparklineBar, CurveMonotone, false)
	if m2.Mode == SparklineMorphResample {
		t.Fatal("expected bar mode to exit SparklineMorphResample")
	}
	if cap(m2.GridXs) > maxRetainedSparklineGridCap ||
		cap(m2.GridFromY) > maxRetainedSparklineGridCap ||
		cap(m2.previous.Xs) > maxRetainedSparklineGridCap ||
		cap(m2.Samples.Xs) > maxRetainedSparklineGridCap {
		t.Fatalf("exiting resample kept oversized caps (>%d): grid=%d fromY=%d prev=%d samples=%d",
			maxRetainedSparklineGridCap, cap(m2.GridXs), cap(m2.GridFromY), cap(m2.previous.Xs), cap(m2.Samples.Xs))
	}
}

func TestStepPieSelectionDoesNotReannounceAtBoundary(t *testing.T) {
	ids := []string{"p0", "p1", "p2"}
	var ptr PlotPointer
	for _, tc := range []struct {
		start string
		key   KeyAction
	}{
		{"p0", KeyPrev},
		{"p0", KeyHome},
		{"p2", KeyNext},
		{"p2", KeyEnd},
	} {
		res := StepPieSelection(&ptr, tc.start, ids, func(string) bool { return true }, nil, PieSelectInput{
			Interactive: true,
			Key:         tc.key,
		})
		if res.Inspected != tc.start || res.Announce {
			t.Fatalf("boundary StepPieSelection(%q, %v) = %+v, want unchanged with Announce=false", tc.start, tc.key, res)
		}
	}
}

func TestPieDonutCenterLayoutFitsAllRingSizes(t *testing.T) {
	// Roomy donut (260x260) shows all three lines inside the inscribed circle.
	roomy := PieDonutCenterLayout(260, 260, 0.63, 11)
	if !roomy.Show || !roomy.ShowLabel || !roomy.ShowMeta || roomy.ValueSize < 20 {
		t.Fatalf("roomy donut dropped content unexpectedly: %+v", roomy)
	}
	innerRoomy := PieOuterRadius(Rect{W: 260, H: 260}) * 0.63
	if roomy.MaxWidth > 2*innerRoomy {
		t.Fatalf("roomy maxWidth=%v exceeded inner diameter %v", roomy.MaxWidth, 2*innerRoomy)
	}
	// Compact donut (100x120) scales down and trims metadata to stay inside the inner ring.
	compact := PieDonutCenterLayout(100, 120, 0.63, 11)
	innerCompact := PieOuterRadius(Rect{W: 100, H: 120}) * 0.63
	if !compact.Show || compact.ValueSize >= roomy.ValueSize {
		t.Fatalf("compact donut did not adapt value size: compact=%+v roomy=%+v", compact, roomy)
	}
	if compact.MaxWidth <= 0 || compact.MaxWidth > 2*innerCompact {
		t.Fatalf("compact donut maxWidth=%v exceeded inner diameter %v", compact.MaxWidth, 2*innerCompact)
	}
	// Tiny donut (60x60) hides center text cleanly rather than overflowing.
	tiny := PieDonutCenterLayout(60, 60, 0.63, 11)
	if tiny.Show || tiny.ShowLabel || tiny.ShowMeta {
		t.Fatalf("tiny donut should hide center text: %+v", tiny)
	}
}

func TestSparklineSamplesUpdateStats(t *testing.T) {
	nan := float32(math.NaN())
	s := SparklineSamples{
		Xs: []float32{0, 0.25, 0.5, 0.75, 1.0},
		Ys: []float32{0.5, nan, 0.4, 0.6, nan},
	}
	s.UpdateStats()
	if s.LastValid != 3 {
		t.Fatalf("LastValid=%d, want 3", s.LastValid)
	}
	if len(s.Isolated) != 1 || s.Isolated[0] != 0 {
		t.Fatalf("Isolated=%v, want [0]", s.Isolated)
	}
}
