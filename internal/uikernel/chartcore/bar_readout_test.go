package chartcore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
)

func sampleBarInputs() ([]chartcore.BarCategory, []chartcore.TrendSeries, []chartcore.BarTarget) {
	cats := []chartcore.BarCategory{
		{ID: "mon", Label: "Mon"},
		{ID: "tue", Label: "Tue"},
		{ID: "wed", Label: "Wed"},
		{ID: "thu", Label: "Thu"},
	}
	series := []chartcore.TrendSeries{
		{ID: "a", Label: "Alpha", Values: []float64{100, 0, 500, 10}},
		{ID: "b", Label: "Beta", Values: []float64{300, 0, 2, -20}},
		{ID: "c", Label: "Gamma", Values: []float64{100, 0, 0.2, math.NaN()}},
	}
	targets := []chartcore.BarTarget{
		{CategoryID: "mon", Label: "Goal", Value: 450},
		{CategoryID: "wed", Label: "Goal", Value: 600},
	}
	return cats, series, targets
}

func TestBarStateGeometryCornersAndMotion(t *testing.T) {
	var st chartcore.BarState
	cats, series, targets := sampleBarInputs()
	changed, err := st.Replace(cats, series, targets, false)
	if err != nil || !changed || st.Revision != 1 || st.CategoriesRev != 1 {
		t.Fatalf("BarState.Replace = (%v, %v)", changed, err)
	}
	if changed, err := st.Replace(cats, series, targets, false); err != nil || changed || st.Revision != 1 {
		t.Fatalf("repeat BarState.Replace should be no-op")
	}
	// Invalid targets rejected atomically.
	if _, err := st.Replace(cats, series, []chartcore.BarTarget{{CategoryID: "unknown", Value: 10}}, false); err == nil {
		t.Fatal("unknown target category should fail")
	}
	if _, err := st.Replace(cats, series, []chartcore.BarTarget{
		{CategoryID: "mon", Value: 10}, {CategoryID: "mon", Value: 20},
	}, false); err == nil {
		t.Fatal("duplicate target category should fail")
	}
	if _, err := st.Replace(cats, series, []chartcore.BarTarget{{CategoryID: "mon", Value: math.NaN()}}, false); err == nil {
		t.Fatal("NaN target should fail")
	}
	if tgt, ok := st.Target("mon"); !ok || tgt.Value != 450 {
		t.Fatalf("Target(mon) = (%+v, %v)", tgt, ok)
	}
	if _, ok := st.Target("tue"); ok {
		t.Fatal("missing target should return false")
	}
	if idx, ok := st.SeriesIndexOf("b"); !ok || idx != 1 {
		t.Fatalf("SeriesIndexOf(b) = (%d, %v)", idx, ok)
	}
	if _, ok := st.SeriesIndexOf("none"); ok {
		t.Fatal("unknown series index should return false")
	}

	g := st.BarGeometry(chartcore.BarStacked)
	if !g.Valid || len(st.StackEnds) != 4 || st.StackEnds[0].Positive != 3 || st.StackEnds[2].Positive != 3 {
		t.Fatalf("BarGeometry stackEnds = %+v", st.StackEnds)
	}
	// Cached hit.
	if st.BarGeometry(chartcore.BarStacked) != g {
		t.Fatal("BarGeometry should reuse cache")
	}
	// Scale variations.
	vScale, vTicks := st.BarScale(g, chartcore.BarStacked, false, chartcore.Range{}, false, nil)
	if vScale.Hi < 600 || len(vTicks) == 0 {
		t.Fatalf("BarScale stacked = %+v %+v", vScale, vTicks)
	}
	hScale, hTicks := st.BarScale(g, chartcore.BarStacked, true, chartcore.Range{}, false, nil)
	if hScale.Hi <= 600 || hTicks != nil {
		t.Fatalf("BarScale hideValueAxis = %+v %+v", hScale, hTicks)
	}
	nScale, _ := st.BarScale(g, chartcore.BarNormalized, false, chartcore.Range{}, false, nil)
	if nScale.Lo != 0 || nScale.Hi != 1 {
		t.Fatal("BarScale normalized must be 0..1")
	}

	if lbl := chartcore.TargetsLegendLabel(targets, "Target"); lbl != "Goal" {
		t.Fatalf("TargetsLegendLabel shared = %q", lbl)
	}
	if lbl := chartcore.TargetsLegendLabel([]chartcore.BarTarget{{Label: "A"}, {Label: "B"}}, "Target"); lbl != "Target" {
		t.Fatalf("TargetsLegendLabel mixed = %q", lbl)
	}
	if lbl := chartcore.TargetsLegendLabel(nil, "Target"); lbl != "" {
		t.Fatalf("TargetsLegendLabel empty = %q", lbl)
	}

	tops := st.ResetBarTops()
	if len(tops) != 4 || tops[0].XHi <= tops[0].XLo {
		t.Fatalf("ResetBarTops = %+v", tops)
	}
	band := chartcore.Span{Lo: 0.1, Hi: 0.4}
	gSpan := chartcore.GroupedCategorySpan(band, 1, 3)
	if gSpan.Lo <= band.Lo || gSpan.Hi >= band.Hi {
		t.Fatalf("GroupedCategorySpan = %+v", gSpan)
	}
	if chartcore.GroupedCategorySpan(band, 0, 1) != band {
		t.Fatal("single grouped series should return full band")
	}
	px, py := chartcore.ProjectBarMarkSpans(band, chartcore.Span{Lo: 0, Hi: 0.5}, true)
	if px.Hi != 0.5 || py.Lo != 0.6 || py.Hi != 0.9 {
		t.Fatalf("ProjectBarMarkSpans horiz = %+v %+v", px, py)
	}

	// Corners for segmented, grouped, stacked pos/neg vertical & horizontal.
	if c := chartcore.BarMarkCorners(chartcore.BarStacked, false, true, 5, 0, chartcore.BarStackEnds{}); !c.TopLeft || !c.BottomRight {
		t.Fatalf("segmented corners = %+v", c)
	}
	if c := chartcore.BarMarkCorners(chartcore.BarGrouped, false, false, 5, 0, chartcore.BarStackEnds{}); !c.TopLeft || !c.TopRight || c.BottomLeft {
		t.Fatalf("grouped pos vertical corners = %+v", c)
	}
	if c := chartcore.BarMarkCorners(chartcore.BarGrouped, true, false, 5, 0, chartcore.BarStackEnds{}); !c.TopRight || !c.BottomRight || c.TopLeft {
		t.Fatalf("grouped pos horiz corners = %+v", c)
	}
	if c := chartcore.BarMarkCorners(chartcore.BarGrouped, false, false, -5, 0, chartcore.BarStackEnds{}); !c.BottomLeft || !c.BottomRight || c.TopLeft {
		t.Fatalf("grouped neg vertical corners = %+v", c)
	}
	if c := chartcore.BarMarkCorners(chartcore.BarGrouped, true, false, -5, 0, chartcore.BarStackEnds{}); !c.TopLeft || !c.BottomLeft || c.TopRight {
		t.Fatalf("grouped neg horiz corners = %+v", c)
	}
	if c := chartcore.BarMarkCorners(chartcore.BarStacked, false, false, 0, 0, chartcore.BarStackEnds{}); c != (chartcore.BarCornerMask{}) {
		t.Fatalf("zero value corners should be empty: %+v", c)
	}

	catP, valP := chartcore.BarPointerCoords(50, 25, 100, 100, false)
	if catP != 0.5 || valP != 0.75 {
		t.Fatalf("BarPointerCoords vert = (%g, %g)", catP, valP)
	}
	catH, valH := chartcore.BarPointerCoords(50, 25, 100, 100, true)
	if catH != 0.25 || valH != 0.5 {
		t.Fatalf("BarPointerCoords horiz = (%g, %g)", catH, valH)
	}
	if !chartcore.HitTestBarMark(0.5, 0.5, chartcore.Span{Lo: 0.4, Hi: 0.6}, chartcore.Span{Lo: 0.2, Hi: 0.8}, false) {
		t.Fatal("HitTestBarMark should hit")
	}
	if chartcore.HitTestBarMark(0.5, 0.5, chartcore.Span{Lo: 0.4, Hi: 0.6}, chartcore.Span{Lo: 0.2, Hi: 0.8}, true) {
		t.Fatal("HitTestBarMark should ignore zero hairline")
	}
	hbV := chartcore.BarHighlightBand(chartcore.Rect{X: 0, Y: 0, W: 100, H: 100}, band, false)
	hbH := chartcore.BarHighlightBand(chartcore.Rect{X: 0, Y: 0, W: 100, H: 100}, band, true)
	if hbV.W <= 0 || hbH.H <= 0 {
		t.Fatalf("BarHighlightBand = %+v %+v", hbV, hbH)
	}

	// BarMarkMotionState lifecycle.
	var bm chartcore.BarMarkMotionState
	t0 := time.Unix(2000, 0)
	spring := 300 * time.Millisecond
	k1 := chartcore.BarMotionKey{Owner: &st, Revision: 1, DomHi: 100}
	k2 := chartcore.BarMotionKey{Owner: &st, Revision: 2, DomHi: 200}
	changedGeom, inv := bm.Prepare(t0, spring, k1, false, false, false)
	if !changedGeom || inv || bm.SettlingRemaining(t0) != 0 {
		t.Fatalf("first mount should not settle or stop: %+v", bm)
	}
	changedGeom, inv = bm.Prepare(t0, spring, k2, false, false, false)
	if !changedGeom || inv || bm.SettlingRemaining(t0.Add(100*time.Millisecond)) != 200*time.Millisecond {
		t.Fatalf("update should enter settling window: %+v", bm)
	}
	if bm.SettlingRemaining(t0.Add(time.Second)) != 0 {
		t.Fatal("settling should expire")
	}
	if d, ok := bm.TransitionDuration(280 * time.Millisecond); !ok || d != 280*time.Millisecond {
		t.Fatalf("active TransitionDuration = (%v, %v)", d, ok)
	}
	// Transition to paused -> Stop=true, needsInvalidate=true.
	_, inv = bm.Prepare(t0, spring, k2, true, false, false)
	if !inv {
		t.Fatal("entering pause should request invalidate")
	}
	if _, ok := bm.TransitionDuration(280 * time.Millisecond); ok {
		t.Fatal("Stop frame should skip transition")
	}
	// Steady paused -> -1 duration.
	_, inv = bm.Prepare(t0, spring, k2, true, false, false)
	if inv {
		t.Fatal("steady pause should not invalidate again")
	}
	if d, ok := bm.TransitionDuration(280 * time.Millisecond); !ok || d != -1 {
		t.Fatalf("paused TransitionDuration = (%v, %v)", d, ok)
	}
}

func TestBarSegmentedLayoutAndWaterFilling(t *testing.T) {
	var st chartcore.BarState
	cats, series, _ := sampleBarInputs()
	_, _ = st.Replace(cats, series, nil, false)
	g := st.BarGeometry(chartcore.BarStacked)
	scale, _ := st.BarScale(g, chartcore.BarStacked, true, chartcore.Range{}, false, nil)

	var layout chartcore.BarSegmentedLayout
	if !layout.Observe(200, false) {
		t.Fatal("first Observe should return true")
	}
	if layout.Observe(200.2, false) {
		t.Fatal("within 0.5 DIP should not invalidate")
	}
	if !layout.ConsumeSnap() || layout.ConsumeSnap() {
		t.Fatal("ConsumeSnap should return true once")
	}
	if layout.Current(true) != 0 || layout.Current(false) != 200 {
		t.Fatal("Current orientation mismatch")
	}
	spans := layout.Categories(&st, &st, g, chartcore.BarStacked, false, scale)
	if len(spans) != 4 {
		t.Fatalf("expected 4 categories, got %d", len(spans))
	}
	// Category 1 (Tue) is complete all-zero -> ZeroSlot=true, no series marks.
	if !spans[1].ZeroSlot || spans[1].ZeroSpan.Hi <= spans[1].ZeroSpan.Lo {
		t.Fatalf("all-zero category should emit zero slot: %+v", spans[1])
	}
	// Category 2 (Wed: 500, 2, 0.2) -> tiny blocks get min visible thickness with gaps!
	if !spans[2].Visible[0] || !spans[2].Visible[1] || !spans[2].Visible[2] {
		t.Fatalf("Wed should show all 3 nonzero segments: %+v", spans[2])
	}
	if (spans[2].Spans[2].Hi-spans[2].Spans[2].Lo)*200 < 2.9 {
		t.Fatalf("tiny block collapsed: %+v", spans[2].Spans[2])
	}
	if spans[2].Spans[1].Lo <= spans[2].Spans[0].Hi {
		t.Fatalf("missing gap between alpha and beta: %+v", spans[2].Spans)
	}
	// Category 3 (Thu) has NaN -> incomplete, no marks, no zero slot.
	if spans[3].ZeroSlot || spans[3].Visible[0] || spans[3].Visible[1] {
		t.Fatalf("incomplete category should emit nothing: %+v", spans[3])
	}
	// Cache hit.
	if spans2 := layout.Categories(&st, &st, g, chartcore.BarStacked, false, scale); &spans2[0] != &spans[0] {
		t.Fatal("Categories cache was not reused")
	}
	layout.ClearCache()

	// Negative + positive signed segmented bar + extreme [1e307, 1] + tight extent compression + pre-layout fallback.
	var signedSt chartcore.BarState
	_, _ = signedSt.Replace(
		[]chartcore.BarCategory{{ID: "c0", Label: "C0"}, {ID: "c1", Label: "C1"}},
		[]chartcore.TrendSeries{
			{ID: "p1", Values: []float64{1e307, -10}},
			{ID: "p2", Values: []float64{1, -50}},
		},
		nil, false,
	)
	sg := signedSt.BarGeometry(chartcore.BarStacked)
	sScale := chartcore.NewLinear(-100, 1.1e307)
	c0 := chartcore.ComputeSegmentedCategory(sg, signedSt.Trend.Series(), signedSt.Trend.SeriesHidden, 0, chartcore.BarStacked, sScale, 100)
	if !c0.Visible[0] || !c0.Visible[1] || (c0.Spans[1].Hi-c0.Spans[1].Lo)*100 < 2.9 {
		t.Fatalf("[1e307, 1] tiny segment lost floor: %+v", c0)
	}
	c1 := chartcore.ComputeSegmentedCategory(sg, signedSt.Trend.Series(), signedSt.Trend.SeriesHidden, 1, chartcore.BarStacked, chartcore.NewLinear(-100, 100), 100)
	if !c1.Visible[0] || !c1.Visible[1] || c1.Spans[1].Hi >= c1.Spans[0].Lo {
		t.Fatalf("negative segmented stack should grow downward with gap: %+v", c1)
	}
	// Pre-layout fallback (extentPx=0).
	cPre := chartcore.ComputeSegmentedCategory(sg, signedSt.Trend.Series(), signedSt.Trend.SeriesHidden, 1, chartcore.BarStacked, chartcore.NewLinear(-100, 100), 0)
	if !cPre.Visible[0] || !cPre.Visible[1] {
		t.Fatalf("pre-layout fallback failed: %+v", cPre)
	}
	// Compressed gap and compressed minSeg when extent is tiny.
	cTiny := chartcore.ComputeSegmentedCategory(sg, signedSt.Trend.Series(), signedSt.Trend.SeriesHidden, 1, chartcore.BarStacked, chartcore.NewLinear(-100, 100), 8)
	if !cTiny.Visible[0] || !cTiny.Visible[1] {
		t.Fatalf("tiny extent allocation failed: %+v", cTiny)
	}
	if zPre := chartcore.SegmentedZeroSlotSpan(chartcore.NewLinear(0, 100), 0); zPre.Hi <= zPre.Lo {
		t.Fatalf("zero slot pre-layout span invalid: %+v", zPre)
	}
	if lens := chartcore.DistributeSegmentedLengths(nil, []chartcore.SegmentedPart{{Weight: 100}, {Weight: 0}, {Weight: 1}}, 20, 3); len(lens) != 3 || lens[1] < 3 || lens[2] < 3 {
		t.Fatalf("DistributeSegmentedLengths = %v", lens)
	}
}

func TestSegmentedBarExtremeTwoSeriesVector(t *testing.T) {
	const extentPx float32 = 100
	scale := chartcore.NewLinear(0, 1.1e307)
	targetFrac := chartcore.Clamp01(scale.At(1e307))
	minFrac := chartcore.SegmentedMinBlockDIP / extentPx
	gapFrac := chartcore.SegmentedGapDIP / extentPx
	majorFrac := targetFrac - minFrac - gapFrac

	assertNear := func(name string, got, want float32) {
		t.Helper()
		if math.Abs(float64(got-want)) > 1e-4 {
			t.Fatalf("%s = %.6f, want %.6f", name, got, want)
		}
	}

	// Forward order: [1e307, 1] where cumulative float64 bounds collapse on series 1.
	var fwd chartcore.BarState
	if _, err := fwd.Replace(
		[]chartcore.BarCategory{{ID: "c0", Label: "C0"}},
		[]chartcore.TrendSeries{
			{ID: "huge", Values: []float64{1e307}},
			{ID: "tiny", Values: []float64{1}},
		},
		nil, false,
	); err != nil {
		t.Fatal(err)
	}
	resFwd := chartcore.ComputeSegmentedCategory(fwd.BarGeometry(chartcore.BarStacked), fwd.Trend.Series(), fwd.Trend.SeriesHidden, 0, chartcore.BarStacked, scale, extentPx)
	if !resFwd.Visible[0] || !resFwd.Visible[1] || resFwd.ZeroSlot {
		t.Fatalf("[1e307, 1] visibility mismatch: %+v", resFwd)
	}
	assertNear("fwd[0].Lo", resFwd.Spans[0].Lo, 0)
	assertNear("fwd[0].Hi", resFwd.Spans[0].Hi, majorFrac)
	assertNear("fwd gap", resFwd.Spans[1].Lo-resFwd.Spans[0].Hi, gapFrac)
	assertNear("fwd[1].Lo", resFwd.Spans[1].Lo, majorFrac+gapFrac)
	assertNear("fwd[1].Hi", resFwd.Spans[1].Hi, targetFrac)

	// Reversed order: [1, 1e307] must preserve identical segment thicknesses and gap.
	var rev chartcore.BarState
	if _, err := rev.Replace(
		[]chartcore.BarCategory{{ID: "c0", Label: "C0"}},
		[]chartcore.TrendSeries{
			{ID: "tiny", Values: []float64{1}},
			{ID: "huge", Values: []float64{1e307}},
		},
		nil, false,
	); err != nil {
		t.Fatal(err)
	}
	resRev := chartcore.ComputeSegmentedCategory(rev.BarGeometry(chartcore.BarStacked), rev.Trend.Series(), rev.Trend.SeriesHidden, 0, chartcore.BarStacked, scale, extentPx)
	if !resRev.Visible[0] || !resRev.Visible[1] || resRev.ZeroSlot {
		t.Fatalf("[1, 1e307] visibility mismatch: %+v", resRev)
	}
	assertNear("rev[0].Lo", resRev.Spans[0].Lo, 0)
	assertNear("rev[0].Hi", resRev.Spans[0].Hi, minFrac)
	assertNear("rev gap", resRev.Spans[1].Lo-resRev.Spans[0].Hi, gapFrac)
	assertNear("rev[1].Lo", resRev.Spans[1].Lo, minFrac+gapFrac)
	assertNear("rev[1].Hi", resRev.Spans[1].Hi, targetFrac)
}

func TestReadoutOrderingFormattingAndPlacement(t *testing.T) {
	var st chartcore.BarState
	cats, series, _ := sampleBarInputs()
	_, _ = st.Replace(cats, series, nil, false)
	g := st.BarGeometry(chartcore.BarStacked)

	var cache chartcore.BarReadoutOrderCache
	// Category 0: Alpha=100, Beta=300, Gamma=100 -> sorted descending with stable tie order: Beta(1), Alpha(0), Gamma(2).
	ord := cache.SeriesIndices(&st, &st, g, 0, true, false)
	if len(ord) != 3 || ord[0] != 1 || ord[1] != 0 || ord[2] != 2 {
		t.Fatalf("sorted readout indices = %v", ord)
	}
	// Category 3 (incomplete): Alpha=10, Beta=-20, Gamma=NaN -> Alpha(0), Beta(1), Gamma(2).
	ord3 := cache.SeriesIndices(&st, &st, g, 3, true, false)
	if len(ord3) != 3 || ord3[0] != 0 || ord3[1] != 1 || ord3[2] != 2 {
		t.Fatalf("sorted incomplete readout indices = %v", ord3)
	}
	// Category 1 (complete all-zero): sortByValue omits zero series!
	if ord1 := cache.SeriesIndices(&st, &st, g, 1, true, false); len(ord1) != 0 {
		t.Fatalf("complete zero sorted indices should be empty, got %v", ord1)
	}
	cache.Clear()

	if !chartcore.BarReadoutSharesEligible(&st.Trend, g, 0, chartcore.BarStacked, true) {
		t.Fatal("complete nonnegative category should be shares-eligible")
	}
	if chartcore.BarReadoutSharesEligible(&st.Trend, g, 3, chartcore.BarStacked, true) {
		t.Fatal("incomplete/negative category must not be shares-eligible")
	}
	loc := chartcore.TrendLocale{Missing: "Missing", ShareUnknown: "?", Total: "Total"}
	d, a := chartcore.FormatBarSeriesValue(100, chartcore.BarStacked, g, 0, true, "tok", chartcore.FormatValue, loc)
	if d != "100 · 20%" || a != "100 tok · 20%" {
		t.Fatalf("FormatBarSeriesValue stacked = (%q, %q)", d, a)
	}
	dn, an := chartcore.FormatBarSeriesValue(100, chartcore.BarNormalized, g, 0, false, "tok", chartcore.FormatValue, loc)
	if dn != "100 · 20.0%" || an != "100 tok · 20.0%" {
		t.Fatalf("FormatBarSeriesValue normalized = (%q, %q)", dn, an)
	}
	if dm, _ := chartcore.FormatBarSeriesValue(math.NaN(), chartcore.BarNormalized, g, 0, false, "", chartcore.FormatValue, loc); dm != "Missing" {
		t.Fatalf("FormatBarSeriesValue NaN = %q", dm)
	}

	// Readout sizing & accessible text.
	stMetrics := chartcore.ReadoutStyleMetrics{PadY: 10, PadX: 12, Gap: 6, RowGap: 8, DotSize: 7, TitleSize: 11.5, FontSize: 12, EmphPadX: 6, EmphPadY: 1}
	rows := []chartcore.ReadoutRowMetrics{
		{SeriesID: "a", Label: "Alpha", Value: "100", AccessibleValue: "100 ms", LabelWidth: 40, LabelHeight: 14, ValueWidth: 30, ValueHeight: 14, Emphasized: true},
		{Label: "Total", Value: "100", Total: true, LabelWidth: 36, LabelHeight: 14, ValueWidth: 30, ValueHeight: 14},
	}
	if txt := chartcore.ReadoutAccessibleText("Mon", rows); txt != "Mon, Alpha: 100 ms, Total: 100" {
		t.Fatalf("ReadoutAccessibleText = %q", txt)
	}
	pw := chartcore.ReadoutPreferredWidth(30, rows, stMetrics, true, 184)
	if pw < 184 {
		t.Fatalf("ReadoutPreferredWidth = %g", pw)
	}
	hWide := chartcore.ReadoutHeightForWidth(14, rows, 200, stMetrics, true)
	hWrap := chartcore.ReadoutHeightForWidth(14, rows, 60, stMetrics, true)
	if hWrap <= hWide {
		t.Fatalf("wrapping height (%g) should exceed non-wrapping height (%g)", hWrap, hWide)
	}

	// PlaceTrendReadout stays inside avail and avoids anchor/crosshair.
	avail := chartcore.Rect{X: 4, Y: 4, W: 300, H: 180}
	pos := chartcore.PlaceTrendReadout(avail, 120, 70, 220, []float32{40}, []chartcore.Point2D{{X: 220, Y: 40}, {X: 50, Y: 140}})
	if pos.X < avail.X || pos.Y < avail.Y || pos.X+pos.W > avail.X+avail.W || pos.Y+pos.H > avail.Y+avail.H {
		t.Fatalf("PlaceTrendReadout escaped avail: %+v", pos)
	}
	if pos.X+pos.W > 220 {
		t.Fatalf("PlaceTrendReadout should flip left of right-half anchor: %+v", pos)
	}

	// PlaceBarFloatingReadout vertical & horizontal & docking.
	fitV := chartcore.PlaceBarFloatingReadout(
		chartcore.Rect{W: 400, H: 220}, 400, chartcore.Span{Lo: 0.45, Hi: 0.55}, false, 140,
		func(float32) float32 { return 80 },
		[]chartcore.BarFootprint{{XLo: 0.05, XHi: 0.4, YHi: 0.9}, {XLo: 0.6, XHi: 0.95, YHi: 0.2}},
	)
	if !fitV.Fits || fitV.HAlign != chartcore.AlignStart {
		t.Fatalf("vertical bar readout should choose right side with shorter bars: %+v", fitV)
	}
	dockNarrow := chartcore.PlaceBarFloatingReadout(chartcore.Rect{W: 100, H: 200}, 100, chartcore.Span{Lo: 0.4, Hi: 0.6}, false, 140, func(float32) float32 { return 80 }, nil)
	if dockNarrow.Fits {
		t.Fatalf("narrow plot should dock bar readout: %+v", dockNarrow)
	}
	fitH := chartcore.PlaceBarFloatingReadout(chartcore.Rect{W: 400, H: 240}, 400, chartcore.Span{Lo: 0.1, Hi: 0.2}, true, 160, func(float32) float32 { return 70 }, nil)
	if !fitH.Fits || fitH.VAlign != chartcore.AlignEnd {
		t.Fatalf("horizontal bar readout should float below top band: %+v", fitH)
	}
	var rl chartcore.BarReadoutLayoutState
	rl.Active, rl.UsedW, rl.UsedH = true, 200, 100
	if rl.Observe(chartcore.Rect{W: 200.2, H: 100}) || !rl.Observe(chartcore.Rect{W: 220, H: 100}) {
		t.Fatal("BarReadoutLayoutState.Observe mismatch")
	}
}
