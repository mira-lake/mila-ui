package chartcore_test

import (
	"math"
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
)

func TestScalarGuardsAndFormatting(t *testing.T) {
	if !chartcore.IsFinite(0) || !chartcore.IsFinite(-1e300) || chartcore.IsFinite(math.NaN()) || chartcore.IsFinite(math.Inf(1)) || chartcore.IsFinite(math.Inf(-1)) {
		t.Fatal("IsFinite mismatch")
	}
	if !chartcore.FinitePositive(1) || chartcore.FinitePositive(0) || chartcore.FinitePositive(-1) ||
		chartcore.FinitePositive(float32(math.NaN())) || chartcore.FinitePositive(float32(math.Inf(1))) {
		t.Fatal("FinitePositive mismatch")
	}
	if chartcore.Clamp01(-0.5) != 0 || chartcore.Clamp01(0.4) != 0.4 || chartcore.Clamp01(1.5) != 1 || chartcore.Clamp01(float32(math.NaN())) != 0 {
		t.Fatal("Clamp01 mismatch")
	}
	if !chartcore.SameValue(math.Float64frombits(0x7ff8000000000042), math.Float64frombits(0x7ff8000000000042)) {
		t.Fatal("SameValue should match identical NaN payloads")
	}
	if chartcore.SameValue(0, math.Copysign(0, -1)) {
		t.Fatal("SameValue should distinguish -0 from +0")
	}
	if !chartcore.ValidRange(chartcore.Range{}, false) || !chartcore.ValidRange(chartcore.Range{Min: -10, Max: 10}, true) {
		t.Fatal("ValidRange rejected valid ranges")
	}
	for _, bad := range []chartcore.Range{
		{Min: 10, Max: 10},
		{Min: 10, Max: 5},
		{Min: math.NaN(), Max: 1},
		{Min: 0, Max: math.Inf(1)},
		{Min: -math.MaxFloat64, Max: math.MaxFloat64},
		{Min: 0, Max: math.MaxFloat64 / 4},
	} {
		if chartcore.ValidRange(bad, true) {
			t.Fatalf("ValidRange accepted invalid range %+v", bad)
		}
	}
	if got := chartcore.TrimDecimalZero("12.300"); got != "12.3" {
		t.Fatalf("TrimDecimalZero = %q", got)
	}
	if got := chartcore.TrimDecimalZero("-0.00"); got != "0" {
		t.Fatalf("TrimDecimalZero(-0.00) = %q", got)
	}
	if got := chartcore.TrimDecimalZero("1.0e+05"); got != "1.0e+05" {
		t.Fatalf("TrimDecimalZero should preserve scientific notation, got %q", got)
	}
	if got := chartcore.FormatCompactShare(0.01, 1000); got != "<0.1%" {
		t.Fatalf("FormatCompactShare tiny = %q", got)
	}
	if got := chartcore.FormatCompactShare(25, 100); got != "25%" {
		t.Fatalf("FormatCompactShare 25%% = %q", got)
	}
	if got := chartcore.FormatCompactShare(1, 0); got != "—" {
		t.Fatalf("FormatCompactShare zero total = %q", got)
	}
	if chartcore.WithUnit("10", "") != "10" || chartcore.WithUnit("10", "ms") != "10 ms" {
		t.Fatal("WithUnit mismatch")
	}
	if chartcore.FormatSparklineUnit("42", "") != "42" || chartcore.FormatSparklineUnit("42", "%") != "42%" ||
		chartcore.FormatSparklineUnit("42", "/s") != "42/s" || chartcore.FormatSparklineUnit("42", "ms") != "42 ms" {
		t.Fatal("FormatSparklineUnit mismatch")
	}
	if chartcore.PaletteIndex(-1, 6) != 5 || chartcore.PaletteIndex(7, 6) != 1 || chartcore.PaletteIndex(3, 0) != 0 {
		t.Fatal("PaletteIndex mismatch")
	}
	r := chartcore.Rect{X: 10, Y: 20, W: 100, H: 50}
	if chartcore.PlotX(r, 0.5) != 60 || chartcore.PlotY(r, 0.2) != 60 {
		t.Fatal("PlotX/PlotY mismatch")
	}
	if chartcore.RectOverlapArea(chartcore.Rect{X: 0, Y: 0, W: 10, H: 10}, chartcore.Rect{X: 5, Y: 5, W: 10, H: 10}) != 25 {
		t.Fatal("RectOverlapArea overlap mismatch")
	}
	if chartcore.RectOverlapArea(chartcore.Rect{X: 0, Y: 0, W: 0, H: 10}, chartcore.Rect{X: 0, Y: 0, W: 10, H: 10}) != 0 {
		t.Fatal("RectOverlapArea zero width mismatch")
	}
	s := chartcore.ResizeSlice([]int{1, 2, 3, 4}, 2)
	if len(s) != 2 || cap(s) != 4 {
		t.Fatalf("ResizeSlice shrink = len %d cap %d", len(s), cap(s))
	}
	if len(chartcore.ResizeSlice(s, -3)) != 0 {
		t.Fatal("ResizeSlice negative failed")
	}
	if len(chartcore.ResizeSlice(s, 10)) != 10 {
		t.Fatal("ResizeSlice grow failed")
	}
	var ext chartcore.ValueExtent
	ext.Include(math.NaN())
	ext.Include(math.Inf(1))
	if ext.Known {
		t.Fatal("ValueExtent should ignore non-finite values")
	}
	ext.Include(5)
	ext.Include(-2)
	ext.Include(9)
	if !ext.Known || ext.Lo != -2 || ext.Hi != 9 {
		t.Fatalf("ValueExtent = %+v", ext)
	}
	if (chartcore.Span{Lo: 0.2, Hi: 0.8}).Mid() != 0.5 {
		t.Fatal("Span.Mid mismatch")
	}
	if (chartcore.Slice{Start: 1, End: 3}).Mid() != 2 {
		t.Fatal("Slice.Mid mismatch")
	}
}

func TestLinearScaleNiceTicksAndExtremes(t *testing.T) {
	sc := chartcore.NewLinear(0, 87).Nice(5)
	if sc.Lo != 0 || sc.Hi != 100 {
		t.Fatalf("Nice(5) = [%g, %g], want [0, 100]", sc.Lo, sc.Hi)
	}
	if sc.At(50) != 0.5 {
		t.Fatalf("At mismatch: at=%g", sc.At(50))
	}
	if sp := sc.Span(20, 80); sp.Lo != 0.2 || sp.Hi != 0.8 {
		t.Fatalf("Span = %+v", sp)
	}
	ticks := sc.Ticks(5)
	if len(ticks) < 5 || ticks[0].Label != "0" || ticks[len(ticks)-1].Label != "100" {
		t.Fatalf("unexpected ticks: %+v", ticks)
	}
	// Clamped & reversed & degenerate domains.
	clamped := chartcore.Linear{Lo: 100, Hi: 0, Clamp: true}
	if clamped.At(150) != 0 || clamped.At(-20) != 1 {
		t.Fatalf("clamped reverse At = %g, %g", clamped.At(150), clamped.At(-20))
	}
	revNice := chartcore.NewLinear(87, 0).Nice(5)
	if revNice.Lo != 100 || revNice.Hi != 0 {
		t.Fatalf("reverse Nice = [%g, %g]", revNice.Lo, revNice.Hi)
	}
	if revTicks := revNice.Ticks(5); len(revTicks) < 2 || revTicks[0].Value <= revTicks[len(revTicks)-1].Value {
		t.Fatalf("reverse ticks not descending: %+v", revTicks)
	}
	eq := chartcore.NewLinear(5, 5)
	if eq.At(5) != 0.5 || len(eq.Ticks(4)) != 1 || eq.Nice(4).Lo != 5 {
		t.Fatalf("equal domain failed: at=%g ticks=%+v", eq.At(5), eq.Ticks(4))
	}
	// Sub-unit fractional step & tiny step formatting.
	frac := chartcore.NewLinear(0, 0.3).Nice(4)
	if ft := frac.Ticks(4); len(ft) == 0 {
		t.Fatal("fractional ticks empty")
	}
	// Huge opposite-signed domain where hi-lo overflows float64.
	huge := chartcore.NewLinear(-1e308, 1e308)
	if got := huge.At(0); got != 0.5 {
		t.Fatalf("huge domain At(0) = %g, want 0.5", got)
	}
	if !math.IsNaN(float64(sc.At(math.NaN()))) {
		t.Fatal("NaN must propagate in Linear.At")
	}
	// Subnormal FinishLinearScale falls back to endpoint ticks.
	subScale, subTicks := chartcore.FinishLinearScale(0, 1e-322, chartcore.Range{}, false, nil)
	if len(subTicks) != 2 || subScale.Lo != 0 || subScale.Hi != 1e-322 {
		t.Fatalf("subnormal FinishLinearScale = %+v, %+v", subScale, subTicks)
	}
	// Huge domain switches formatter automatically.
	_, bigTicks := chartcore.FinishLinearScale(0, 2e13, chartcore.Range{}, false, nil)
	if len(bigTicks) < 2 {
		t.Fatalf("bigTicks too short: %+v", bigTicks)
	}
	// Explicit domain override.
	ovScale, ovTicks := chartcore.FinishLinearScale(0, 10, chartcore.Range{Min: 2, Max: 8}, true, nil)
	if ovScale.Lo != 2 || ovScale.Hi != 8 || len(ovTicks) == 0 {
		t.Fatalf("override FinishLinearScale = %+v %+v", ovScale, ovTicks)
	}
	normScale, normTicks := chartcore.NormalizedScale()
	if normScale.Lo != 0 || normScale.Hi != 1 || len(normTicks) < 2 || normTicks[len(normTicks)-1].Label != "100%" {
		t.Fatalf("NormalizedScale = %+v %+v", normScale, normTicks)
	}
	// Tiny decimal fallback in Linear.TicksInto.
	tiny := chartcore.NewLinear(0, 1e-20)
	if tt := tiny.Ticks(4); len(tt) == 0 {
		t.Fatal("tiny linear ticks empty")
	}
	if len(chartcore.NewLinear(0, 10).Ticks(0)) != 0 {
		t.Fatal("count<=0 should produce no ticks")
	}
}

func TestEnumOrdinals(t *testing.T) {
	if chartcore.BarGrouped != 0 || chartcore.BarStacked != 1 || chartcore.BarNormalized != 2 {
		t.Fatalf("unexpected BarMode ordinals: %d %d %d", chartcore.BarGrouped, chartcore.BarStacked, chartcore.BarNormalized)
	}
	if chartcore.AreaOverlay != 0 || chartcore.AreaStacked != 1 || chartcore.AreaNormalized != 2 {
		t.Fatalf("unexpected AreaMode ordinals: %d %d %d", chartcore.AreaOverlay, chartcore.AreaStacked, chartcore.AreaNormalized)
	}
	if chartcore.SparklineLine != 0 || chartcore.SparklineBar != 1 {
		t.Fatalf("unexpected SparklineKind ordinals: %d %d", chartcore.SparklineLine, chartcore.SparklineBar)
	}
	if chartcore.SparklineSmooth != 0 || chartcore.SparklineLinear != 1 || chartcore.SparklineStep != 2 {
		t.Fatalf("unexpected SparklineCurve ordinals: %d %d %d", chartcore.SparklineSmooth, chartcore.SparklineLinear, chartcore.SparklineStep)
	}
}

func TestBandStackAndNearest(t *testing.T) {
	b := chartcore.NewBand("A", "B", "C").Padding(0.2, 0.1)
	if b.Width() <= 0 {
		t.Fatal("Band.Width <= 0")
	}
	ticks := b.Ticks()
	if len(ticks) != 3 || ticks[0].Label != "A" || ticks[2].Label != "C" {
		t.Fatalf("Band.Ticks = %+v", ticks)
	}
	for i, tk := range ticks {
		idx, ok := b.Index(tk.At)
		if !ok || idx != i {
			t.Fatalf("Band.Index(%g) = (%d, %v), want (%d, true)", tk.At, idx, ok, i)
		}
	}
	if _, ok := b.Index(-0.5); ok {
		t.Fatal("Band.Index should reject out-of-range")
	}
	if _, ok := b.Index(float32(math.NaN())); ok {
		t.Fatal("Band.Index should reject NaN")
	}
	if _, ok := chartcore.NewBand().Index(0.5); ok {
		t.Fatal("empty band should return false")
	}

	raw := [][]float64{{10, -4, math.NaN()}, {20, -6, 5}}
	std := chartcore.Stack(raw, chartcore.StackingStandard)
	if std[0][0] != (chartcore.Segment{Lo: 0, Hi: 10}) || std[1][0] != (chartcore.Segment{Lo: 10, Hi: 30}) {
		t.Fatalf("StackingStandard pos = %+v", std)
	}
	if std[0][1] != (chartcore.Segment{Lo: -4, Hi: 0}) || std[1][1] != (chartcore.Segment{Lo: -10, Hi: -4}) {
		t.Fatalf("StackingStandard neg = %+v", std)
	}
	norm := chartcore.Stack([][]float64{{10}, {30}}, chartcore.StackingNormalized)
	if norm[0][0].Hi != 0.25 || norm[1][0].Lo != 0.25 || norm[1][0].Hi != 1 {
		t.Fatalf("StackingNormalized = %+v", norm)
	}
	ctr := chartcore.Stack([][]float64{{4}, {6}}, chartcore.StackingCenter)
	if ctr[0][0].Lo != -5 || ctr[1][0].Hi != 5 {
		t.Fatalf("StackingCenter = %+v", ctr)
	}

	if chartcore.Nearest(nil, 0.5) != -1 || chartcore.Nearest([]float32{0, 1}, float32(math.NaN())) != -1 {
		t.Fatal("Nearest edge cases failed")
	}
	xs := []float32{0.25, 0.5, 0.75}
	if chartcore.Nearest(xs, -1) != 0 || chartcore.Nearest(xs, 0.375) != 0 || chartcore.Nearest(xs, 0.38) != 1 || chartcore.Nearest(xs, 2) != 2 {
		t.Fatal("Nearest tie-breaking or clamping failed")
	}
}

func TestAxisFitAndTickSelection(t *testing.T) {
	pts := []chartcore.TrendPoint{
		{ID: "0", Label: "Jan", X: 0},
		{ID: "1", Label: "Feb", X: 1},
		{ID: "2", Label: "Mar", X: 2},
		{ID: "3", Label: "Apr", X: 3},
		{ID: "4", Label: "May", X: 4},
		{ID: "5", Label: "Jun", X: 5},
	}
	if !chartcore.IsRegularX(pts) {
		t.Fatal("uniform points should be regular")
	}
	if !chartcore.IsRegularX(pts[:2]) {
		t.Fatal("<3 points should be regular")
	}
	irreg := slices.Clone(pts)
	irreg[3].X = 3.5
	if chartcore.IsRegularX(irreg) {
		t.Fatal("irregular points reported regular")
	}
	if chartcore.IsRegularX([]chartcore.TrendPoint{{X: 1}, {X: 1}, {X: 2}}) {
		t.Fatal("zero dx cannot be regular")
	}
	xs := chartcore.LineXPositions(pts)
	if len(xs) != 6 || math.Abs(float64(xs[0]-0.025)) > 1e-6 || math.Abs(float64(xs[5]-0.975)) > 1e-6 {
		t.Fatalf("LineXPositions = %v", xs)
	}
	if single := chartcore.LineXPositions(pts[:1]); len(single) != 1 || single[0] != 0.5 {
		t.Fatalf("single LineXPositions = %v", single)
	}

	var fit chartcore.AxisFitState
	if w := fit.EstimatedWidth(0, 0, false); w != 600 {
		t.Fatalf("EstimatedWidth fallback = %g", w)
	}
	if w := fit.EstimatedWidth(400, 0, true); w != 292 {
		t.Fatalf("EstimatedWidth horiz = %g", w)
	}
	measureCalls := 0
	measure := func(s string) float32 {
		measureCalls++
		return float32(len(s) * 10)
	}
	key := chartcore.AxisMeasureKey{Owner: "a", LabelRev: 1, Font: chartcore.FontKey{Size: 11}}
	catTicks := chartcore.NewBand("Jan", "Feb", "Mar", "Apr", "May", "Jun").Ticks()
	if !fit.NeedsCategoriesMeasure(key, len(catTicks)) {
		t.Fatal("initial FitCategories should require measure")
	}
	fitted, widths := fit.FitCategories(key, catTicks, 120, measure)
	gen1 := fit.FittedGen
	if len(fitted) >= len(catTicks) || len(widths) != len(catTicks) || measureCalls != 6 || gen1 == 0 {
		t.Fatalf("FitCategories narrow = %d, calls=%d gen=%d", len(fitted), measureCalls, gen1)
	}
	if fit.NeedsCategoriesMeasure(key, len(catTicks)) {
		t.Fatal("warm FitCategories should not require measure")
	}
	// Cache hit on same width & key passes nil measure cleanly without bumping FittedGen.
	fitted2, _ := fit.FitCategories(key, catTicks, 120, nil)
	if !chartcore.SameTickSlice(fitted, fitted2) || measureCalls != 6 || fit.FittedGen != gen1 {
		t.Fatalf("FitCategories cache miss: calls=%d gen=%d/%d", measureCalls, fit.FittedGen, gen1)
	}
	// Single category shortcut.
	singleOut, _ := fit.FitCategories(key, catTicks[:1], 120, measure)
	if len(singleOut) != 1 {
		t.Fatal("single category fit failed")
	}
	// Numeric bottom fit.
	numTicks := chartcore.NewLinear(0, 100).Ticks(5)
	numKey := chartcore.AxisMeasureKey{Owner: "a", Horizontal: true}
	if !fit.NeedsNumericBottomMeasure(numKey, numTicks) {
		t.Fatal("initial FitNumericBottom should require measure")
	}
	nf, _ := fit.FitNumericBottom(numKey, numTicks, 60, measure)
	if len(nf) == 0 || fit.NeedsNumericBottomMeasure(numKey, numTicks) {
		t.Fatal("FitNumericBottom empty or failed to cache")
	}
	genNum := fit.FittedGen
	nf2, _ := fit.FitNumericBottom(numKey, numTicks, 60, nil)
	if !chartcore.SameTickSlice(nf, nf2) || fit.FittedGen != genNum {
		t.Fatal("FitNumericBottom cache mismatch")
	}
	if one, _ := fit.FitNumericBottom(numKey, numTicks[:1], 60, measure); len(one) != 1 {
		t.Fatal("single numeric bottom fit failed")
	}
	// Trend X fit (regular, irregular, narrow, single, empty).
	if !fit.NeedsTrendXMeasure(key, len(pts)) {
		t.Fatal("initial FitTrendX should require measure")
	}
	tx, tw, maxW := fit.FitTrendX(key, pts, xs, true, 160, measure)
	if len(tx) < 2 || len(tw) != len(pts) || maxW != 30 || fit.NeedsTrendXMeasure(key, len(pts)) {
		t.Fatalf("FitTrendX regular = len %d maxW %g", len(tx), maxW)
	}
	genTrend := fit.FittedGen
	txCached, _, _ := fit.FitTrendX(key, pts, xs, true, 160, nil)
	if !chartcore.SameTickSlice(tx, txCached) || fit.FittedGen != genTrend {
		t.Fatal("FitTrendX cache mismatch")
	}
	irregXs := chartcore.LineXPositions(irreg)
	if itx := chartcore.SelectTrendXTicks(irreg, irregXs, tw, maxW, false, 160); len(itx) < 2 {
		t.Fatalf("SelectTrendXTicks irregular = %+v", itx)
	}
	if tinyTx := chartcore.SelectTrendXTicks(pts, xs, tw, maxW, true, 10); len(tinyTx) != 1 {
		t.Fatalf("SelectTrendXTicks ultra-narrow = %+v", tinyTx)
	}
	if endOnly := chartcore.SelectTrendXTicks(pts, xs, tw, maxW, true, 55); len(endOnly) != 2 {
		t.Fatalf("SelectTrendXTicks endpoints = %+v", endOnly)
	}
	if oneTx, _, _ := fit.FitTrendX(key, pts[:1], xs[:1], true, 100, measure); len(oneTx) != 1 {
		t.Fatal("single FitTrendX failed")
	}
	if emptyTx, _, _ := fit.FitTrendX(key, nil, nil, true, 100, measure); emptyTx != nil {
		t.Fatal("empty FitTrendX should return nil")
	}
	// ObservePlotWidth.
	if fit.ObservePlotWidth(chartcore.Rect{W: 0}, 500, false, tx, func(w float32) []chartcore.Tick { return tx }) {
		t.Fatal("zero width should not invalidate")
	}
	if !fit.ObservePlotWidth(chartcore.Rect{W: 500}, 600, false, tx, func(w float32) []chartcore.Tick {
		return chartcore.SelectTrendXTicks(pts, xs, tw, maxW, true, w)
	}) {
		t.Fatal("widening plot should trigger tick rebuild")
	}
	if fit.ObservePlotWidth(chartcore.Rect{W: 500}, 600, false, tx, func(w float32) []chartcore.Tick { return nil }) {
		t.Fatal("unchanged observed plot width should not invalidate")
	}
	if w := fit.EstimatedWidth(600, 300, false); w != 500 {
		t.Fatalf("EstimatedWidth after observe = %g, want 500", w)
	}
}
