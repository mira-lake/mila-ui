package chartcore

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"
)

func TestScalarGuardsAndFormatting(t *testing.T) {
	if !SameValue(math.Float64frombits(0x7ff8000000000042), math.Float64frombits(0x7ff8000000000042)) {
		t.Fatal("SameValue should match identical NaN payloads")
	}
	if SameValue(0, math.Copysign(0, -1)) {
		t.Fatal("SameValue should distinguish -0 from +0")
	}
	if !ValidRange(Range{}, false) || !ValidRange(Range{Min: -10, Max: 10}, true) {
		t.Fatal("ValidRange rejected valid ranges")
	}
	for _, bad := range []Range{
		{Min: 10, Max: 10},
		{Min: 10, Max: 5},
		{Min: math.NaN(), Max: 1},
		{Min: 0, Max: math.Inf(1)},
		{Min: -math.MaxFloat64, Max: math.MaxFloat64},
		{Min: 0, Max: math.MaxFloat64 / 4},
	} {
		if ValidRange(bad, true) {
			t.Fatalf("ValidRange accepted invalid range %+v", bad)
		}
	}
	if got := TrimDecimalZero("12.300"); got != "12.3" {
		t.Fatalf("TrimDecimalZero = %q", got)
	}
	if got := TrimDecimalZero("-0.00"); got != "0" {
		t.Fatalf("TrimDecimalZero(-0.00) = %q", got)
	}
	if got := TrimDecimalZero("1.0e+05"); got != "1.0e+05" {
		t.Fatalf("TrimDecimalZero should preserve scientific notation, got %q", got)
	}
	if got := FormatCompactShare(0.01, 1000); got != "<0.1%" {
		t.Fatalf("FormatCompactShare tiny = %q", got)
	}
	if got := FormatCompactShare(25, 100); got != "25%" {
		t.Fatalf("FormatCompactShare 25%% = %q", got)
	}
	if got := FormatCompactShare(1, 0); got != "—" {
		t.Fatalf("FormatCompactShare zero total = %q", got)
	}
	if WithUnit("10", "") != "10" || WithUnit("10", "ms") != "10 ms" {
		t.Fatal("WithUnit mismatch")
	}
	if FormatSparklineUnit("42", "") != "42" || FormatSparklineUnit("42", "%") != "42%" ||
		FormatSparklineUnit("42", "/s") != "42/s" || FormatSparklineUnit("42", "ms") != "42 ms" {
		t.Fatal("FormatSparklineUnit mismatch")
	}
	if PaletteIndex(-1, 6) != 5 || PaletteIndex(7, 6) != 1 || PaletteIndex(3, 0) != 0 {
		t.Fatal("PaletteIndex mismatch")
	}
	r := Rect{X: 10, Y: 20, W: 100, H: 50}
	if PlotX(r, 0.5) != 60 || PlotY(r, 0.2) != 60 {
		t.Fatal("PlotX/PlotY mismatch")
	}
	if RectOverlapArea(Rect{X: 0, Y: 0, W: 10, H: 10}, Rect{X: 5, Y: 5, W: 10, H: 10}) != 25 {
		t.Fatal("RectOverlapArea overlap mismatch")
	}
	if RectOverlapArea(Rect{X: 0, Y: 0, W: 0, H: 10}, Rect{X: 0, Y: 0, W: 10, H: 10}) != 0 {
		t.Fatal("RectOverlapArea zero width mismatch")
	}
	s := ResizeSlice([]int{1, 2, 3, 4}, 2)
	if len(s) != 2 || cap(s) != 4 {
		t.Fatalf("ResizeSlice shrink = len %d cap %d", len(s), cap(s))
	}
	if len(ResizeSlice(s, -3)) != 0 {
		t.Fatal("ResizeSlice negative failed")
	}
	if len(ResizeSlice(s, 10)) != 10 {
		t.Fatal("ResizeSlice grow failed")
	}
	var ext ValueExtent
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
	if (Span{Lo: 0.2, Hi: 0.8}).Mid() != 0.5 {
		t.Fatal("Span.Mid mismatch")
	}
}

func TestLinearScaleNiceTicksAndExtremes(t *testing.T) {
	sc := NewLinear(0, 87).Nice(5)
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
	clamped := Linear{Lo: 100, Hi: 0, Clamp: true}
	if clamped.At(150) != 0 || clamped.At(-20) != 1 {
		t.Fatalf("clamped reverse At = %g, %g", clamped.At(150), clamped.At(-20))
	}
	revNice := NewLinear(87, 0).Nice(5)
	if revNice.Lo != 100 || revNice.Hi != 0 {
		t.Fatalf("reverse Nice = [%g, %g]", revNice.Lo, revNice.Hi)
	}
	if revTicks := revNice.Ticks(5); len(revTicks) < 2 || revTicks[0].Value <= revTicks[len(revTicks)-1].Value {
		t.Fatalf("reverse ticks not descending: %+v", revTicks)
	}
	eq := NewLinear(5, 5)
	if eq.At(5) != 0.5 || len(eq.Ticks(4)) != 1 || eq.Nice(4).Lo != 5 {
		t.Fatalf("equal domain failed: at=%g ticks=%+v", eq.At(5), eq.Ticks(4))
	}
	// Sub-unit fractional step & tiny step formatting.
	frac := NewLinear(0, 0.3).Nice(4)
	if ft := frac.Ticks(4); len(ft) == 0 {
		t.Fatal("fractional ticks empty")
	}
	// Huge opposite-signed domain where hi-lo overflows float64.
	huge := NewLinear(-1e308, 1e308)
	if got := huge.At(0); got != 0.5 {
		t.Fatalf("huge domain At(0) = %g, want 0.5", got)
	}
	if !math.IsNaN(float64(sc.At(math.NaN()))) {
		t.Fatal("NaN must propagate in Linear.At")
	}
	// Subnormal FinishLinearScale falls back to endpoint ticks.
	subScale, subTicks := FinishLinearScale(0, 1e-322, Range{}, false, nil)
	if len(subTicks) != 2 || subScale.Lo != 0 || subScale.Hi != 1e-322 {
		t.Fatalf("subnormal FinishLinearScale = %+v, %+v", subScale, subTicks)
	}
	// Huge domain switches formatter automatically.
	_, bigTicks := FinishLinearScale(0, 2e13, Range{}, false, nil)
	if len(bigTicks) < 2 {
		t.Fatalf("bigTicks too short: %+v", bigTicks)
	}
	// Explicit domain override.
	ovScale, ovTicks := FinishLinearScale(0, 10, Range{Min: 2, Max: 8}, true, nil)
	if ovScale.Lo != 2 || ovScale.Hi != 8 || len(ovTicks) == 0 {
		t.Fatalf("override FinishLinearScale = %+v %+v", ovScale, ovTicks)
	}
	normScale, normTicks := NormalizedScale()
	if normScale.Lo != 0 || normScale.Hi != 1 || len(normTicks) < 2 || normTicks[len(normTicks)-1].Label != "100%" {
		t.Fatalf("NormalizedScale = %+v %+v", normScale, normTicks)
	}
	// Tiny decimal fallback in Linear.TicksInto.
	tiny := NewLinear(0, 1e-20)
	if tt := tiny.Ticks(4); len(tt) == 0 {
		t.Fatal("tiny linear ticks empty")
	}
	if len(NewLinear(0, 10).Ticks(0)) != 0 {
		t.Fatal("count<=0 should produce no ticks")
	}
}

func TestEnumOrdinals(t *testing.T) {
	if BarGrouped != 0 || BarStacked != 1 || BarNormalized != 2 {
		t.Fatalf("unexpected BarMode ordinals: %d %d %d", BarGrouped, BarStacked, BarNormalized)
	}
	if AreaOverlay != 0 || AreaStacked != 1 || AreaNormalized != 2 {
		t.Fatalf("unexpected AreaMode ordinals: %d %d %d", AreaOverlay, AreaStacked, AreaNormalized)
	}
	if SparklineLine != 0 || SparklineBar != 1 {
		t.Fatalf("unexpected SparklineKind ordinals: %d %d", SparklineLine, SparklineBar)
	}
	if SparklineSmooth != 0 || SparklineLinear != 1 || SparklineStep != 2 {
		t.Fatalf("unexpected SparklineCurve ordinals: %d %d %d", SparklineSmooth, SparklineLinear, SparklineStep)
	}
}

func TestBandStackAndNearest(t *testing.T) {
	b := NewBand("A", "B", "C").Padding(0.2, 0.1)
	if b.Width() <= 0 {
		t.Fatal("Band.Width <= 0")
	}
	ticks := b.Ticks()
	if len(ticks) != 3 || ticks[0].Label != "A" || ticks[2].Label != "C" {
		t.Fatalf("Band.Ticks = %+v", ticks)
	}
	for i, tk := range ticks {
		if tk.At != b.At(i) {
			t.Fatalf("Band.Ticks()[%d].At = %g, want %g", i, tk.At, b.At(i))
		}
	}
	if len(NewBand().Ticks()) != 0 {
		t.Fatal("empty band should have no ticks")
	}

	raw := [][]float64{{10, -4, math.NaN()}, {20, -6, 5}}
	std := Stack(raw, StackingStandard)
	if std[0][0] != (Segment{Lo: 0, Hi: 10}) || std[1][0] != (Segment{Lo: 10, Hi: 30}) {
		t.Fatalf("StackingStandard pos = %+v", std)
	}
	if std[0][1] != (Segment{Lo: -4, Hi: 0}) || std[1][1] != (Segment{Lo: -10, Hi: -4}) {
		t.Fatalf("StackingStandard neg = %+v", std)
	}
	norm := Stack([][]float64{{10}, {30}}, StackingNormalized)
	if norm[0][0].Hi != 0.25 || norm[1][0].Lo != 0.25 || norm[1][0].Hi != 1 {
		t.Fatalf("StackingNormalized = %+v", norm)
	}
	ctr := Stack([][]float64{{4}, {6}}, StackingCenter)
	if ctr[0][0].Lo != -5 || ctr[1][0].Hi != 5 {
		t.Fatalf("StackingCenter = %+v", ctr)
	}

	if Nearest(nil, 0.5) != -1 || Nearest([]float32{0, 1}, float32(math.NaN())) != -1 {
		t.Fatal("Nearest edge cases failed")
	}
	xs := []float32{0.25, 0.5, 0.75}
	if Nearest(xs, -1) != 0 || Nearest(xs, 0.375) != 0 || Nearest(xs, 0.38) != 1 || Nearest(xs, 2) != 2 {
		t.Fatal("Nearest tie-breaking or clamping failed")
	}
}

func TestAxisFitAndTickSelection(t *testing.T) {
	pts := []TrendPoint{
		{ID: "0", Label: "Jan", X: 0},
		{ID: "1", Label: "Feb", X: 1},
		{ID: "2", Label: "Mar", X: 2},
		{ID: "3", Label: "Apr", X: 3},
		{ID: "4", Label: "May", X: 4},
		{ID: "5", Label: "Jun", X: 5},
	}
	if !IsRegularX(pts) {
		t.Fatal("uniform points should be regular")
	}
	if !IsRegularX(pts[:2]) {
		t.Fatal("<3 points should be regular")
	}
	irreg := slices.Clone(pts)
	irreg[3].X = 3.5
	if IsRegularX(irreg) {
		t.Fatal("irregular points reported regular")
	}
	if IsRegularX([]TrendPoint{{X: 1}, {X: 1}, {X: 2}}) {
		t.Fatal("zero dx cannot be regular")
	}
	xs := LineXPositions(pts)
	if len(xs) != 6 || math.Abs(float64(xs[0]-0.025)) > 1e-6 || math.Abs(float64(xs[5]-0.975)) > 1e-6 {
		t.Fatalf("LineXPositions = %v", xs)
	}
	if single := LineXPositions(pts[:1]); len(single) != 1 || single[0] != 0.5 {
		t.Fatalf("single LineXPositions = %v", single)
	}

	var fit AxisFitState
	measureCalls := 0
	measure := func(s string) float32 {
		measureCalls++
		return float32(len(s) * 10)
	}
	key := AxisMeasureKey{Owner: "a", LabelRev: 1, Font: FontKey{Size: 11}}
	catTicks := NewBand("Jan", "Feb", "Mar", "Apr", "May", "Jun").Ticks()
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
	if !SameTickSlice(fitted, fitted2) || measureCalls != 6 || fit.FittedGen != gen1 {
		t.Fatalf("FitCategories cache miss: calls=%d gen=%d/%d", measureCalls, fit.FittedGen, gen1)
	}
	// Single category shortcut.
	singleOut, _ := fit.FitCategories(key, catTicks[:1], 120, measure)
	if len(singleOut) != 1 {
		t.Fatal("single category fit failed")
	}
	// Numeric bottom fit.
	numTicks := NewLinear(0, 100).Ticks(5)
	numKey := AxisMeasureKey{Owner: "a", Horizontal: true}
	if !fit.NeedsNumericBottomMeasure(numKey, numTicks) {
		t.Fatal("initial FitNumericBottom should require measure")
	}
	nf, _ := fit.FitNumericBottom(numKey, numTicks, 60, measure)
	if len(nf) == 0 || fit.NeedsNumericBottomMeasure(numKey, numTicks) {
		t.Fatal("FitNumericBottom empty or failed to cache")
	}
	genNum := fit.FittedGen
	nf2, _ := fit.FitNumericBottom(numKey, numTicks, 60, nil)
	if !SameTickSlice(nf, nf2) || fit.FittedGen != genNum {
		t.Fatal("FitNumericBottom cache mismatch")
	}
	if one, _ := fit.FitNumericBottom(numKey, numTicks[:1], 60, measure); len(one) != 1 {
		t.Fatal("single numeric bottom fit failed")
	}
	// Trend X fit (regular, irregular, narrow, single, empty).
	if !fit.NeedsTrendXFit(key, len(pts), true, 160) {
		t.Fatal("initial FitTrendX should require fit")
	}
	tx, tw, maxW := fit.FitTrendX(key, pts, xs, true, 160, measure)
	if len(tx) < 2 || len(tw) != len(pts) || maxW != 30 || fit.NeedsTrendXFit(key, len(pts), true, 160) {
		t.Fatalf("FitTrendX regular = len %d maxW %g", len(tx), maxW)
	}
	genTrend := fit.FittedGen
	txCached, _, _ := fit.FitTrendX(key, pts, xs, true, 160, nil)
	if !SameTickSlice(tx, txCached) || fit.FittedGen != genTrend {
		t.Fatal("FitTrendX cache mismatch")
	}
	irregXs := LineXPositions(irreg)
	if itx := SelectTrendXTicks(irreg, irregXs, tw, maxW, false, 160); len(itx) < 2 {
		t.Fatalf("SelectTrendXTicks irregular = %+v", itx)
	}
	if tinyTx := SelectTrendXTicks(pts, xs, tw, maxW, true, 10); len(tinyTx) != 1 {
		t.Fatalf("SelectTrendXTicks ultra-narrow = %+v", tinyTx)
	}
	if endOnly := SelectTrendXTicks(pts, xs, tw, maxW, true, 55); len(endOnly) != 2 {
		t.Fatalf("SelectTrendXTicks endpoints = %+v", endOnly)
	}
	if oneTx, _, _ := fit.FitTrendX(key, pts[:1], xs[:1], true, 100, measure); len(oneTx) != 1 {
		t.Fatal("single FitTrendX failed")
	}
	if emptyTx, _, _ := fit.FitTrendX(key, nil, nil, true, 100, measure); emptyTx != nil {
		t.Fatal("empty FitTrendX should return nil")
	}
}

func TestLinearScaleNiceAndTicksNextafterInvariants(t *testing.T) {
	anchors := []float64{
		0,
		1e-300,
		1e-12,
		0.3,
		1.0,
		10.0,
		1e6,
		1e12,
		1e149,
		1e300,
		-1.0,
		-1e149,
	}
	steps := []int{1, 2, 3, 5, 10}
	for _, base := range anchors {
		for _, k := range steps {
			hi := base
			for range k {
				hi = math.Nextafter(hi, math.Inf(1))
			}
			if !math.IsInf(hi, 0) && hi > base {
				checkNiceAndTicks := func(lo, hi float64) {
					t.Helper()
					for _, count := range []int{2, 4, 5, 8} {
						orig := NewLinear(lo, hi)
						nice := orig.Nice(count)
						if math.IsNaN(nice.Lo) || math.IsNaN(nice.Hi) || math.IsInf(nice.Lo, 0) || math.IsInf(nice.Hi, 0) {
							t.Fatalf("Nice(%g, %g, %d) non-finite: %+v", lo, hi, count, nice)
						}
						if nice.Lo > lo || nice.Hi < hi {
							t.Fatalf("Nice(%g, %g, %d) excluded data: got [%g, %g]", lo, hi, count, nice.Lo, nice.Hi)
						}
						if atLo := nice.At(lo); math.IsNaN(float64(atLo)) || atLo < 0 || atLo > 1 {
							t.Fatalf("Nice(%g, %g, %d) At(lo)=%g out of [0,1]", lo, hi, count, atLo)
						}
						if atHi := nice.At(hi); math.IsNaN(float64(atHi)) || atHi < 0 || atHi > 1 {
							t.Fatalf("Nice(%g, %g, %d) At(hi)=%g out of [0,1]", lo, hi, count, atHi)
						}
						ticks := nice.Ticks(count)
						for i, tk := range ticks {
							if math.IsNaN(tk.Value) || math.IsInf(tk.Value, 0) || math.IsNaN(float64(tk.At)) || math.IsInf(float64(tk.At), 0) {
								t.Fatalf("Ticks(%g, %g, %d)[%d] non-finite: %+v", lo, hi, count, i, tk)
							}
							if tk.Value < nice.Lo || tk.Value > nice.Hi || tk.At < 0 || tk.At > 1 {
								t.Fatalf("Ticks(%g, %g, %d)[%d] out of range [%g,%g]: %+v", lo, hi, count, i, nice.Lo, nice.Hi, tk)
							}
							if i > 0 {
								if tk.Value <= ticks[i-1].Value {
									t.Fatalf("Ticks(%g, %g, %d) not strictly increasing: %+v", lo, hi, count, ticks)
								}
								if tk.At <= ticks[i-1].At {
									t.Fatalf("Ticks(%g, %g, %d) duplicate or non-monotonic At: %+v", lo, hi, count, ticks)
								}
							}
						}
					}
					scale, fTicks := FinishLinearScale(lo, hi, Range{}, false, nil)
					if scale.Lo > lo || scale.Hi < hi {
						t.Fatalf("FinishLinearScale(%g, %g) excluded data: [%g, %g]", lo, hi, scale.Lo, scale.Hi)
					}
					if len(fTicks) < 2 {
						t.Fatalf("FinishLinearScale(%g, %g) too few ticks: %+v", lo, hi, fTicks)
					}
					for i := 1; i < len(fTicks); i++ {
						if fTicks[i].Value <= fTicks[i-1].Value || fTicks[i].At <= fTicks[i-1].At {
							t.Fatalf("FinishLinearScale(%g, %g) duplicate/non-monotonic ticks: %+v", lo, hi, fTicks)
						}
					}
				}
				checkNiceAndTicks(base, hi)
				// Verify LineScale directly for the extreme adjacent pair.
				if math.Abs(base) <= MaxDrawableValue && math.Abs(hi) <= MaxDrawableValue {
					var st TrendState
					_, err := st.Replace(TrendSnapshot{
						Points: []TrendPoint{{ID: "a", X: 0}, {ID: "b", X: 1}},
						Series: []TrendSeries{{ID: "s", Values: []float64{base, hi}}},
					}, false)
					if err != nil {
						t.Fatalf("Replace(%g, %g) failed: %v", base, hi, err)
					}
					ls, lTicks := st.LineScale(Range{}, false, nil, nil)
					if ls.Lo > base || ls.Hi < hi {
						t.Fatalf("LineScale(%g, %g) excluded data: [%g, %g]", base, hi, ls.Lo, ls.Hi)
					}
					if at0, at1 := ls.At(base), ls.At(hi); at0 < 0 || at0 > 1 || at1 < 0 || at1 > 1 {
						t.Fatalf("LineScale(%g, %g) normalized points out of [0,1]: %g, %g", base, hi, at0, at1)
					}
					for i := 1; i < len(lTicks); i++ {
						if lTicks[i].Value <= lTicks[i-1].Value || lTicks[i].At <= lTicks[i-1].At {
							t.Fatalf("LineScale(%g, %g) duplicate/non-monotonic ticks: %+v", base, hi, lTicks)
						}
					}
				}
			}
		}
	}
}

func TestFitTrendXSlidingWindowMeasuresBoundedCandidates(t *testing.T) {
	const n = 4096
	makeWindow := func(offset int) []TrendPoint {
		pts := make([]TrendPoint, n)
		for i := range n {
			pts[i] = TrendPoint{
				ID:    fmt.Sprintf("p%d", offset+i),
				Label: fmt.Sprintf("%02d:%02d", (offset+i)/60, (offset+i)%60),
				X:     float64(offset + i),
			}
		}
		return pts
	}
	var fit AxisFitState
	calls := 0
	measure := func(s string) float32 {
		calls++
		return float32(len(s) * 7)
	}
	pts0 := makeWindow(0)
	xs0 := LineXPositions(pts0)
	key0 := AxisMeasureKey{Owner: "stream", LabelRev: 1, Font: FontKey{Size: 11}}
	t0, _, _ := fit.FitTrendX(key0, pts0, xs0, true, 640, measure)
	if len(t0) < 2 || len(t0) > 12 {
		t.Fatalf("unexpected tick count %d", len(t0))
	}
	if calls > 64 {
		t.Fatalf("initial FitTrendX on %d regular points measured %d labels (want bounded candidates <= 64)", n, calls)
	}
	calls = 0
	pts1 := makeWindow(1)
	xs1 := LineXPositions(pts1)
	key1 := AxisMeasureKey{Owner: "stream", LabelRev: 2, Font: FontKey{Size: 11}}
	t1, _, _ := fit.FitTrendX(key1, pts1, xs1, true, 640, measure)
	if len(t1) < 2 || len(t1) > 12 {
		t.Fatalf("unexpected sliding tick count %d", len(t1))
	}
	if calls > 64 {
		t.Fatalf("sliding FitTrendX on %d regular points measured %d labels (want <= 64)", n, calls)
	}
}

func TestHitTestBarMarkNegativeSpan(t *testing.T) {
	// Negative bar preserves baseline-to-value direction (Lo > Hi).
	if !HitTestBarMark(0.5, 0.35, Span{Lo: 0.4, Hi: 0.6}, Span{Lo: 0.5, Hi: 0.2}, false) {
		t.Fatal("HitTestBarMark rejected point inside negative bar span (Lo > Hi)")
	}
	if HitTestBarMark(0.5, 0.7, Span{Lo: 0.4, Hi: 0.6}, Span{Lo: 0.5, Hi: 0.2}, false) {
		t.Fatal("HitTestBarMark accepted point outside negative bar span")
	}
}

func TestStepBarSelectionFirstClickAfterReorder(t *testing.T) {
	var st BarSelectState
	pos := []float32{0.25, 0.75}
	idsRev1 := []string{"a", "b"}
	idsRev2 := []string{"b", "a"}
	// Hover category A at rev 1 (not held).
	res := StepBarSelection(&st, -1, pos, func(i int) string { return idsRev1[i] }, BarSelectInput{
		CategoriesRev: 1, Interactive: true, Over: true, Moved: true, LocalX: 25, BoundsW: 100, BoundsH: 100, Activatable: true,
	})
	if res.Selected != 0 {
		t.Fatalf("initial hover selected=%d, want 0", res.Selected)
	}
	// Host swaps A and B -> rev 2; user starts a fresh click at the same spot.
	res = StepBarSelection(&st, 1, pos, func(i int) string { return idsRev2[i] }, BarSelectInput{
		CategoriesRev: 2, Interactive: true, Over: true, Held: true, Pressed: true, PressedInside: true, LocalX: 25, BoundsW: 100, BoundsH: 100, Activatable: true,
	})
	res = StepBarSelection(&st, res.Selected, pos, func(i int) string { return idsRev2[i] }, BarSelectInput{
		CategoriesRev: 2, Interactive: true, Over: true, Held: false, Clicked: true, LocalX: 25, BoundsW: 100, BoundsH: 100, Activatable: true,
	})
	if res.Activated != "b" {
		t.Fatalf("first click after reorder activated=%q, want %q", res.Activated, "b")
	}
}

func TestProjectSparklineBarsBoundaryRangeClipping(t *testing.T) {
	for _, tc := range []struct {
		name string
		rng  Range
		val  float64
		want int
	}{
		{"negative-value-on-nonnegative-range", Range{Min: 0, Max: 10}, -5, 0},
		{"positive-value-on-nonpositive-range", Range{Min: -10, Max: 0}, 5, 0},
		{"true-zero-on-nonnegative-range", Range{Min: 0, Max: 10}, 0, 1},
		{"true-zero-on-nonpositive-range", Range{Min: -10, Max: 0}, 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s SparklineState
			_, err := s.Replace([]SparklinePoint{{ID: "p0", Value: tc.val}}, false)
			if err != nil {
				t.Fatal(err)
			}
			m := NewSparklineMotionState()
			xs, y, base, _ := m.Geom.Compute(&s, SparklineBar, true, tc.rng, true)
			m.Prepare(time.Unix(100, 0), 240*time.Millisecond, &s, xs, y, base, SparklineBar, CurveLinear, true)
			r := Rect{W: 200, H: 40}
			plot := SparklinePlotRect(r, SparklineBar, false)
			layout := ProjectSparklineBars(nil, &m, r, plot, -1, 1)
			if len(layout.Marks) != tc.want {
				t.Fatalf("%s: got %d marks (%+v), want %d", tc.name, len(layout.Marks), layout.Marks, tc.want)
			}
		})
	}
}

func TestSelectVerticalCategoryTicksNonOverlapAndCaching(t *testing.T) {
	const n = 40
	ticks := make([]Tick, n)
	for i := range n {
		ticks[i] = Tick{At: (float32(i) + 0.5) / float32(n), Label: fmt.Sprintf("Row %02d", i)}
	}
	var fit AxisFitState
	measures := 0
	lineH := func() float32 {
		measures++
		return 14
	}
	key := AxisMeasureKey{Owner: "bars", LabelRev: 1, Font: FontKey{Size: 11}}
	fitted, gen1 := fit.FitVerticalCategories(key, ticks, 200, lineH)
	if len(fitted) == 0 || len(fitted) >= n {
		t.Fatalf("expected thinned vertical ticks, got %d of %d", len(fitted), n)
	}
	for i := 1; i < len(fitted); i++ {
		if (fitted[i].At-fitted[i-1].At)*200 < 14+4 {
			t.Fatalf("vertical category ticks overlapped: prev=%+v cur=%+v", fitted[i-1], fitted[i])
		}
	}
	// Repeating the same call must reuse cached result without re-measuring or bumping gen.
	fitted2, gen2 := fit.FitVerticalCategories(key, ticks, 200, lineH)
	if gen2 != gen1 || len(fitted2) != len(fitted) || measures != 1 {
		t.Fatalf("expected vertical cache hit: gen=%d->%d measures=%d", gen1, gen2, measures)
	}
}
