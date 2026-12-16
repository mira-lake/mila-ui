package chartcore

import (
	"math"
	"math/big"
	"strings"
	"testing"
	"time"
)

func TestScaleAndAxisExtremesAndZeroViewport(t *testing.T) {
	// Linear scale NaN, Inf, zero-span, reversed, subnormal, extreme spans, and adversarial counts.
	if !math.IsNaN(float64(NewLinear(math.NaN(), 10).At(5))) {
		t.Fatal("NaN domain should produce NaN At")
	}
	if got := NewLinear(5, 5).At(100); got != 0.5 {
		t.Fatalf("zero-span Linear.At = %v, want 0.5", got)
	}
	if got := NewLinear(-1e308, 1e308).At(0); math.Abs(float64(got-0.5)) > 1e-6 {
		t.Fatalf("wide opposite-signed Linear.At(0) = %v, want 0.5", got)
	}
	rev := NewLinear(100, 0).Nice(4)
	if rev.Lo < rev.Hi {
		t.Fatalf("reversed Nice flipped direction: %+v", rev)
	}
	if ticks := rev.Ticks(4); len(ticks) < 2 || ticks[0].Value < ticks[len(ticks)-1].Value {
		t.Fatalf("reversed Ticks = %+v", ticks)
	}
	if ticks := NewLinear(0, 100).Ticks(0); len(ticks) != 0 {
		t.Fatalf("zero count Ticks = %d, want 0", len(ticks))
	}
	if ticks := NewLinear(0, 100).Ticks(100000); len(ticks) != 0 {
		t.Fatalf("adversarial count Ticks = %d, want 0", len(ticks))
	}
	if ticks := NewLinear(5, 5).Ticks(4); len(ticks) != 1 || ticks[0].Value != 5 {
		t.Fatalf("equal domain Ticks = %+v", ticks)
	}
	// Tiny domain (< 1e-15 step) triggers FormatValue fallback in TicksInto.
	tinyTicks := NewLinear(0, 1e-18).Ticks(4)
	if len(tinyTicks) == 0 {
		t.Fatal("tiny domain Ticks returned empty")
	}
	// Subnormal span < MinTickSpan hits endpoint fallback in FinishLinearScale.
	_, epTicks := FinishLinearScale(0, MinTickSpan/2, Range{}, false, nil)
	if len(epTicks) != 2 {
		t.Fatalf("subnormal FinishLinearScale ticks = %d, want 2", len(epTicks))
	}
	// Custom formatter + explicit domain.
	sc, customTicks := FinishLinearScale(0, 10, Range{Min: -5, Max: 5}, true, func(v float64) string { return "x" })
	if sc.Lo != -5 || sc.Hi != 5 || len(customTicks) == 0 || customTicks[0].Label != "x" {
		t.Fatalf("explicit domain FinishLinearScale = (%+v, %+v)", sc, customTicks)
	}

	// Band and Nearest edge cases.
	emptyBand := NewBand()
	if _, ok := emptyBand.index(0.5); ok {
		t.Fatal("empty Band.Index should return false")
	}
	band := NewBand("A", "B")
	if _, ok := band.index(float32(math.NaN())); ok {
		t.Fatal("NaN Band.Index should return false")
	}
	if _, ok := band.index(-0.5); ok {
		t.Fatal("negative Band.Index should return false")
	}
	if got := Nearest(nil, 0.5); got != -1 {
		t.Fatalf("Nearest empty = %d, want -1", got)
	}
	if got := Nearest([]float32{0.1, 0.9}, float32(math.NaN())); got != -1 {
		t.Fatalf("Nearest NaN = %d, want -1", got)
	}
	if got := Nearest([]float32{0.2, 0.6}, 0.4); got != 0 {
		t.Fatalf("Nearest tie = %d, want 0 (lower index)", got)
	}

	// AxisFitState, SelectCategoryTicks, LineXPositionsInto, SelectTrendXTicks, SameTickSlice, PaletteIndex.
	var fit AxisFitState
	if w := fit.estimatedWidth(0, 0, false); w != 600 {
		t.Fatalf("EstimatedWidth zero = %v, want 600", w)
	}
	if w := fit.estimatedWidth(120, 0, true); w != 60 {
		t.Fatalf("EstimatedWidth horizontal narrow = %v, want 60", w)
	}
	if fit.observePlotWidth(Rect{W: 0, H: 100}, 400, false, nil, nil) {
		t.Fatal("ObservePlotWidth zero width should return false")
	}

	// SelectCategoryTicks with NaN width falls back to 1 tick; zero plotW returns original slice.
	catTicks := []Tick{{At: 0.2, Label: "A"}, {At: 0.5, Label: "B"}, {At: 0.8, Label: "C"}}
	if got := SelectCategoryTicks(catTicks, []float32{20, 20, 20}, 0); len(got) != 3 {
		t.Fatalf("SelectCategoryTicks zero plotW = %d, want 3", len(got))
	}
	if got := SelectCategoryTicks(catTicks, []float32{float32(math.NaN()), 20, 20}, 300); len(got) != 1 {
		t.Fatalf("SelectCategoryTicks NaN width = %d, want 1", len(got))
	}

	// LineXPositionsInto empty and zero-span points.
	if got := LineXPositionsInto(nil, nil); len(got) != 0 {
		t.Fatalf("LineXPositionsInto empty = %d", len(got))
	}
	sameX := []TrendPoint{{ID: "a", X: 5}, {ID: "b", X: 5}}
	if xs := LineXPositions(sameX); len(xs) != 2 || xs[0] != 0.5 || xs[1] != 0.5 {
		t.Fatalf("LineXPositions equal X = %+v", xs)
	}

	// SelectTrendXTicks empty, 1-point, zero/NaN plotW, tight regular 1-tick/2-tick fallback, and irregular.
	if got := SelectTrendXTicks(nil, nil, nil, 0, true, 300); got != nil {
		t.Fatalf("SelectTrendXTicks empty = %+v", got)
	}
	onePt := []TrendPoint{{ID: "p0", Label: "P0", X: 0}}
	if got := SelectTrendXTicks(onePt, nil, nil, 0, true, 300); len(got) != 1 || got[0].At != 0.5 {
		t.Fatalf("SelectTrendXTicks single nil xs = %+v", got)
	}
	threePts := []TrendPoint{
		{ID: "p0", Label: "VeryLongLabelZero", X: 0},
		{ID: "p1", Label: "VeryLongLabelOne", X: 1},
		{ID: "p2", Label: "VeryLongLabelTwo", X: 2},
	}
	// Equal xs (spanPx == 0) returns 1 tick.
	if got := SelectTrendXTicks(threePts, []float32{0.5, 0.5, 0.5}, []float32{40, 40, 40}, 40, true, 200); len(got) != 1 {
		t.Fatalf("SelectTrendXTicks zero span = %+v", got)
	}
	// Very tight regular plotW forces 1-tick fallback when spanPx < endNeed.
	if got := SelectTrendXTicks(threePts, []float32{0.025, 0.5, 0.975}, []float32{80, 80, 80}, 80, true, 50); len(got) != 1 {
		t.Fatalf("SelectTrendXTicks tight regular = %+v", got)
	}
	// Slightly wider regular plotW selects 2 endpoint ticks.
	if got := SelectTrendXTicks(threePts, []float32{0.025, 0.5, 0.975}, []float32{40, 40, 40}, 40, true, 60); len(got) != 2 {
		t.Fatalf("SelectTrendXTicks 2-endpoint regular = %+v", got)
	}
	// Non-positive plotW defaults to 600.
	if got := SelectTrendXTicks(threePts, []float32{0.025, 0.5, 0.975}, []float32{20, 20, 20}, 20, false, -10); len(got) != 3 {
		t.Fatalf("SelectTrendXTicks neg plotW = %+v", got)
	}

	if SameTickSlice(catTicks, catTicks[:2]) {
		t.Fatal("SameTickSlice mismatched lengths returned true")
	}
	if SameTickSlice(catTicks[:1], []Tick{{At: 0.2, Label: "X"}}) {
		t.Fatal("SameTickSlice mismatched label returned true")
	}
	if PaletteIndex(-1, 5) != 4 || PaletteIndex(3, 0) != 0 {
		t.Fatal("PaletteIndex negative/zero len mismatch")
	}
}

func TestBarAndSegmentedBarBoundaries(t *testing.T) {
	var st BarState
	// Replace rejects invalid targets (unknown ID, duplicate ID, non-finite value).
	cats := []BarCategory{{ID: "c0", Label: "Q1"}, {ID: "c1", Label: "Q2"}}
	series := []TrendSeries{
		{ID: "s0", Label: "Pos", Values: []float64{10, 0}},
		{ID: "s1", Label: "Neg", Values: []float64{-5, 0}},
	}
	if _, err := st.Replace(cats, series, []BarTarget{{CategoryID: "missing", Value: 5}}, false); err == nil {
		t.Fatal("unknown target category should fail")
	}
	if _, err := st.Replace(cats, series, []BarTarget{{CategoryID: "c0", Value: math.NaN()}}, false); err == nil {
		t.Fatal("NaN target value should fail")
	}
	if _, err := st.Replace(cats, series, []BarTarget{{CategoryID: "c0", Value: 1}, {CategoryID: "c0", Value: 2}}, false); err == nil {
		t.Fatal("duplicate target category should fail")
	}

	changed, err := st.Replace(cats, series, []BarTarget{{CategoryID: "c0", Label: "Goal", Value: 12}}, false)
	if err != nil || !changed {
		t.Fatalf("Replace valid = (%t, %v)", changed, err)
	}
	// Identical replace is no-op without forceChange.
	if changed, err := st.Replace(cats, series, []BarTarget{{CategoryID: "c0", Label: "Goal", Value: 12}}, false); err != nil || changed {
		t.Fatalf("identical Replace = (%t, %v), want (false, nil)", changed, err)
	}
	// Clearing targets to nil updates revision.
	if changed, err := st.Replace(cats, series, nil, false); err != nil || !changed {
		t.Fatalf("clear targets Replace = (%t, %v)", changed, err)
	}
	if _, ok := st.Target("c0"); ok {
		t.Fatal("cleared target should not exist")
	}
	if idx, ok := st.SeriesIndexOf("missing"); ok || idx != -1 {
		t.Fatalf("missing SeriesIndexOf = (%d, %t)", idx, ok)
	}

	// BarScale with hideValueAxis=true and all-zero domain.
	var zeroState BarState
	_, _ = zeroState.Replace(cats[:1], []TrendSeries{{ID: "z", Values: []float64{0}}}, nil, false)
	zg := zeroState.BarGeometry(BarStacked)
	zScale, zTicks := zeroState.BarScale(zg, BarStacked, true, Range{}, false, nil)
	if zTicks != nil || zScale.Hi <= zScale.Lo {
		t.Fatalf("all-zero hideValueAxis BarScale = (%+v, %+v)", zScale, zTicks)
	}
	// Signed hideValueAxis BarScale pads both lo < 0 and hi > 0.
	g := st.BarGeometry(BarStacked)
	sScale, _ := st.BarScale(g, BarStacked, true, Range{}, false, nil)
	if sScale.Lo >= -5 || sScale.Hi <= 10 {
		t.Fatalf("signed hideValueAxis BarScale = %+v", sScale)
	}
	// BarMarkCorners: zero, NaN, segmented, horizontal/vertical pos & neg.
	if c := BarMarkCorners(BarStacked, false, false, 0, 0, BarStackEnds{Positive: 1}); c != (BarCornerMask{}) {
		t.Fatalf("zero value corners = %+v", c)
	}
	if c := BarMarkCorners(BarStacked, true, false, -5, 1, BarStackEnds{Negative: 2}); !c.TopLeft || !c.BottomLeft {
		t.Fatalf("horizontal negative outer cap = %+v", c)
	}
	if c := BarMarkCorners(BarStacked, false, false, -5, 1, BarStackEnds{Negative: 2}); !c.BottomLeft || !c.BottomRight {
		t.Fatalf("vertical negative outer cap = %+v", c)
	}
	if c := BarMarkCorners(BarStacked, false, true, 5, 0, BarStackEnds{}); !c.TopLeft || !c.BottomRight {
		t.Fatalf("segmented corners = %+v", c)
	}
	// ProjectBarMarkSpans horizontal & vertical, BarPointerCoords invalid bounds.
	hx, hy := ProjectBarMarkSpans(Span{Lo: 0.2, Hi: 0.4}, Span{Lo: 0.1, Hi: 0.8}, true)
	if hx.Lo != 0.1 || math.Abs(float64(hy.Lo-0.6)) > 1e-5 {
		t.Fatalf("ProjectBarMarkSpans horizontal = (%+v, %+v)", hx, hy)
	}
	if px, py := BarPointerCoords(10, 10, 0, 100, false); px != -1 || py != -1 {
		t.Fatalf("BarPointerCoords zero width = (%v, %v)", px, py)
	}

	// BarReadoutOrderCache: empty Clear, sortByValue with NaNs and zeros, cache hit, and Clear.
	var cache BarReadoutOrderCache
	cache.Clear() // no-op on zero cache
	var nanState BarState
	_, _ = nanState.Replace(
		[]BarCategory{{ID: "c0", Label: "C0"}},
		[]TrendSeries{
			{ID: "a", Values: []float64{math.NaN()}},
			{ID: "b", Values: []float64{0}},
			{ID: "c", Values: []float64{5}},
			{ID: "d", Values: []float64{20}},
		},
		nil,
		false,
	)
	ng := nanState.BarGeometry(BarStacked)
	order := cache.SeriesIndices("owner", &nanState, ng, 0, true, false)
	if len(order) != 4 || order[0] != 3 || order[1] != 2 || order[3] != 0 {
		t.Fatalf("sortByValue with NaN order = %v, want [3 2 1 0]", order)
	}
	// Cache hit returns identical slice.
	if hit := cache.SeriesIndices("owner", &nanState, ng, 0, true, false); len(hit) != len(order) {
		t.Fatalf("cache hit mismatch: %v", hit)
	}
	cache.Clear()

	// barReadoutLayoutState.Observe boundaries.
	var lay barReadoutLayoutState
	if lay.observe(Rect{W: 100, H: 100}) {
		t.Fatal("inactive barReadoutLayoutState should return false")
	}
	lay = barReadoutLayoutState{Active: true, UsedW: 200, UsedH: 100}
	if lay.observe(Rect{W: 0, H: 100}) || lay.observe(Rect{W: 200.3, H: 100.2}) {
		t.Fatal("zero or sub-0.5 delta should return false")
	}
	if !lay.observe(Rect{W: 205, H: 100}) {
		t.Fatal("meaningful width change should return true")
	}

	// BarReadoutSharesEligible & FormatBarSeriesValue edge cases.
	if BarReadoutSharesEligible(&st.Trend, g, 0, BarStacked, true) {
		t.Fatal("negative series should disqualify percentage shares")
	}
	loc := TrendLocale{Missing: "N/A", ShareUnknown: "?", Total: "Total"}
	if disp, _ := FormatBarSeriesValue(math.NaN(), BarStacked, g, 0, true, "ms", FormatValue, loc); disp != "N/A" {
		t.Fatalf("NaN FormatBarSeriesValue = %q", disp)
	}
	if disp, _ := FormatBarSeriesValue(0, BarNormalized, zg, 0, false, "", FormatValue, loc); !strings.Contains(disp, "—") {
		t.Fatalf("zero-total normalized FormatBarSeriesValue = %q", disp)
	}
	if disp, _ := FormatBarSeriesValue(5, BarNormalized, nil, 0, false, "", FormatValue, loc); !strings.Contains(disp, "?") {
		t.Fatalf("nil-geom normalized FormatBarSeriesValue = %q", disp)
	}

	// BarSegmentedLayout: Observe non-finite, sub-0.5, orientation flip, ClearCache, pre-layout, tiny extent, all-zero.
	var seg BarSegmentedLayout
	seg.clearCache() // no-op
	if seg.Observe(float32(math.NaN()), false) || seg.Observe(0, false) {
		t.Fatal("Observe non-positive/NaN should return false")
	}
	if !seg.Observe(120, false) || seg.Observe(120.2, false) || !seg.Observe(120, true) {
		t.Fatal("BarSegmentedLayout.Observe transitions mismatch")
	}
	// Tight extent where m*minSeg > targetPx compresses gap to 0 and shrinks minSeg.
	_ = seg.Observe(5, false)
	spans := seg.Categories("o", &st, g, BarStacked, false, NewLinear(-10, 20))
	if len(spans) != 2 || !spans[1].ZeroSlot {
		t.Fatalf("segmented categories with zero slot = %+v", spans)
	}
	// Pre-layout fallback (extent == 0 because orientation doesn't match observed horiz=false).
	preSpans := seg.Categories("o", &st, g, BarStacked, true, NewLinear(-10, 20))
	if len(preSpans) != 2 || !preSpans[0].Visible[0] || !preSpans[0].Visible[1] || !preSpans[1].ZeroSlot {
		t.Fatalf("pre-layout segmented spans = %+v", preSpans)
	}
	seg.clearCache()
}

func TestPieCompositionSectorAndMotionBoundaries(t *testing.T) {
	// Exact rational sum limit check independent of ordering.
	half := MaxDrawableValue / 2
	if PieSumExceedsLimit([]PieItem{{ID: "a", Value: half}, {ID: "b", Value: half}}) {
		t.Fatal("exact MaxDrawableValue sum should not exceed limit")
	}
	if !PieSumExceedsLimit([]PieItem{{ID: "a", Value: MaxDrawableValue}, {ID: "b", Value: 1}}) {
		t.Fatal("MaxDrawableValue + 1 should exceed limit")
	}

	var st PieState
	if _, err := st.Replace([]PieItem{{ID: "a", Value: -1}}, false); err == nil {
		t.Fatal("negative pie value should fail")
	}
	if _, err := st.Replace([]PieItem{{ID: "a", Value: math.Inf(1)}}, false); err == nil {
		t.Fatal("Inf pie value should fail")
	}
	if _, err := st.Replace([]PieItem{{ID: "a", Value: MaxDrawableValue}, {ID: "b", Value: 1e295}}, false); err == nil {
		t.Fatal("sum exceeding MaxDrawableValue should fail")
	}

	// Replace with valid items, inspect, then hide inspected item -> sanitized.
	if _, err := st.Replace([]PieItem{
		{ID: "a", Label: "A", Value: 1e306},
		{ID: "b", Label: "B", Value: 1e305},
		{ID: "c", Label: "C", Value: 0},
	}, false); err != nil {
		t.Fatalf("valid Replace failed: %v", err)
	}
	st.Inspect("b")
	if got := st.ActiveItemID("a", "c"); got != "a" {
		t.Fatalf("ActiveItemID legend priority = %q, want a", got)
	}
	if got := st.ActiveItemID("missing", "c"); got != "b" {
		t.Fatalf("ActiveItemID inspected priority = %q, want b", got)
	}
	st.SetInspectedID("")
	if got := st.ActiveItemID("", "c"); got != "c" {
		t.Fatalf("ActiveItemID selected priority = %q, want c", got)
	}
	if got := st.ActiveItemID("", "missing"); got != "" {
		t.Fatalf("ActiveItemID none = %q, want empty", got)
	}
	// Replace removing inspected ID clears inspection.
	st.Inspect("b")
	if _, err := st.Replace([]PieItem{{ID: "a", Label: "A", Value: 10}, {ID: "c", Label: "C", Value: 1}}, false); err != nil {
		t.Fatal(err)
	}
	if st.InspectedID() != "" {
		t.Fatalf("removed inspected ID should be cleared, got %q", st.InspectedID())
	}

	// Pie overflow rescaling and BuildSectorPath degenerate/excess-pad clamping.
	slices := Pie([]float64{1e308, 1e308}, math.NaN())
	if len(slices) != 2 || math.Abs(slices[1].End-2*math.Pi) > 1e-6 {
		t.Fatalf("overflow Pie slices = %+v", slices)
	}
	var sink recordingSink
	BuildSectorPath(nil, 0, 0, 10, 20, slices[0]) // nil sink no-op
	BuildSectorPath(&sink, 0, 0, float32(math.NaN()), 40, Slice{Start: 0, End: 0.01, Pad: 1.0})
	if !sink.allFinite() {
		t.Fatal("BuildSectorPath emitted non-finite coords")
	}

	// PieMotionState: nil geometry, Enter, mid-flight retarget, visibility change snap, reduced motion.
	var pm PieMotionState
	if got := pm.Angles(0.5); got != nil {
		t.Fatalf("nil geometry Angles = %+v, want nil", got)
	}
	t0 := time.Unix(5000, 0)
	g1 := st.Composition(true)
	pm.Prepare(t0, 300*time.Millisecond, g1, false)
	if !pm.Enter || len(pm.Angles(0.5)) != len(g1.Slices) {
		t.Fatal("initial PieMotionState Prepare failed")
	}
	_, _ = st.Replace([]PieItem{{ID: "a", Label: "A", Value: 3}, {ID: "c", Label: "C", Value: 7}}, false)
	g2 := st.Composition(true)
	pm.Prepare(t0.Add(100*time.Millisecond), 300*time.Millisecond, g2, false)
	mid := pm.Angles(0.5)
	if len(mid) != 2 || pm.Enter {
		t.Fatalf("same-topology pie morph = %+v (enter=%t)", mid, pm.Enter)
	}
	// Visibility change snaps immediately.
	st.SetItemVisible("c", false)
	g3 := st.Composition(true)
	pm.Prepare(t0.Add(150*time.Millisecond), 300*time.Millisecond, g3, true)
	if pm.Progress(t0.Add(150*time.Millisecond), 300*time.Millisecond) != 1 {
		t.Fatal("reduced/visibility snap should report progress=1")
	}
}

func TestReadoutPlacementAndInteractionBoundaries(t *testing.T) {
	// PlaceTrendReadout zero/invalid bounds and crowded anchors.
	zeroAvail := Rect{X: 10, Y: 20, W: 0, H: 0}
	if r := PlaceTrendReadout(zeroAvail, 100, 60, 10, nil, nil); r.W != 0 || r.H != 0 {
		t.Fatalf("zero avail PlaceTrendReadout = %+v", r)
	}
	avail := Rect{X: 0, Y: 0, W: 240, H: 140}
	pos := PlaceTrendReadout(avail, 120, 60, 180, []float32{20, 70, 120}, []Point2D{{X: 40, Y: 20}, {X: 40, Y: 120}})
	if pos.X < 0 || pos.Y < 0 || pos.X+pos.W > 240 || pos.Y+pos.H > 140 {
		t.Fatalf("PlaceTrendReadout escaped avail: %+v", pos)
	}

	// PlaceBarFloatingReadout: winW fallback when plot==Rect{}, horizontal above/below/plotH==0/too-tall,
	// vertical left/right barTops overlap scoring & too-narrow/too-tall dock fallback.
	constHeight := func(float32) float32 { return 50 }
	pEmpty := PlaceBarFloatingReadout(Rect{}, 400, Span{Lo: 0.1, Hi: 0.2}, true, 160, constHeight, nil)
	if !pEmpty.Fits || pEmpty.VAlign != AlignEnd {
		t.Fatalf("horizontal plot==Rect{} band<0.5 = %+v", pEmpty)
	}
	pHorizBelow := PlaceBarFloatingReadout(Rect{W: 300, H: 200}, 300, Span{Lo: 0.1, Hi: 0.2}, true, 160, constHeight, nil)
	if !pHorizBelow.Fits || pHorizBelow.VAlign != AlignEnd {
		t.Fatalf("horizontal more space below = %+v", pHorizBelow)
	}
	pHorizTooTall := PlaceBarFloatingReadout(Rect{W: 300, H: 80}, 300, Span{Lo: 0.4, Hi: 0.6}, true, 160, constHeight, nil)
	if pHorizTooTall.Fits {
		t.Fatalf("horizontal insufficient vertical space should dock: %+v", pHorizTooTall)
	}
	pHorizNarrow := PlaceBarFloatingReadout(Rect{W: 100, H: 200}, 100, Span{Lo: 0.1, Hi: 0.2}, true, 160, constHeight, nil)
	if pHorizNarrow.Fits {
		t.Fatalf("horizontal too narrow should dock: %+v", pHorizNarrow)
	}
	// Vertical barTops overlap prefers less-occluded left side when right side has tall bars.
	tallRight := []BarFootprint{{XLo: 0.55, XHi: 0.95, YHi: 0.95}}
	pVertLeft := PlaceBarFloatingReadout(Rect{W: 400, H: 200}, 400, Span{Lo: 0.45, Hi: 0.55}, false, 140, constHeight, tallRight)
	if !pVertLeft.Fits || pVertLeft.HAlign != AlignEnd {
		t.Fatalf("vertical tall right bars should prefer left side: %+v", pVertLeft)
	}
	tallLeft := []BarFootprint{{XLo: 0.05, XHi: 0.45, YHi: 0.95}}
	pVertRight := PlaceBarFloatingReadout(Rect{W: 400, H: 200}, 400, Span{Lo: 0.45, Hi: 0.55}, false, 140, constHeight, tallLeft)
	if !pVertRight.Fits || pVertRight.HAlign != AlignStart {
		t.Fatalf("vertical tall left bars should prefer right side: %+v", pVertRight)
	}
	pVertTooTall := PlaceBarFloatingReadout(Rect{W: 400, H: 40}, 400, Span{Lo: 0.45, Hi: 0.55}, false, 140, constHeight, nil)
	if pVertTooTall.Fits {
		t.Fatalf("vertical panelH > plotH should dock: %+v", pVertTooTall)
	}

	// StepBarSelection: empty positions, CategoriesRev cancel mid-press, horizontal pointer mapping.
	var barSel BarSelectState
	resEmpty := StepBarSelection(&barSel, 0, nil, nil, BarSelectInput{
		Interactive: true, Key: KeyNext,
	})
	if resEmpty.Selected != -1 {
		t.Fatalf("empty bar KeyNext = %+v, want -1", resEmpty)
	}
	posList := []float32{0.2, 0.8}
	idAt := func(i int) string { return []string{"a", "b"}[i] }
	// Regression: stale selected >= len(positions) after categories shrink must reset to -1
	// rather than remaining out of bounds on KeyNone/KeyPageUp or stepping to selected-1 >= len on KeyPrev.
	if resStaleNone := StepBarSelection(&barSel, 4, posList, idAt, BarSelectInput{
		Interactive: true, Key: KeyPageUp,
	}); resStaleNone.Selected != -1 {
		t.Fatalf("stale bar KeyPageUp = %+v, want -1", resStaleNone)
	}
	if resStalePrev := StepBarSelection(&barSel, 10, posList, idAt, BarSelectInput{
		Interactive: true, Key: KeyPrev,
	}); resStalePrev.Selected != len(posList)-1 {
		t.Fatalf("stale bar KeyPrev = %+v, want %d", resStalePrev, len(posList)-1)
	}
	if resStaleEmpty := StepBarSelection(&barSel, 2, nil, nil, BarSelectInput{
		Interactive: true, Key: KeyNone,
	}); resStaleEmpty.Selected != -1 {
		t.Fatalf("stale empty bar KeyNone = %+v, want -1", resStaleEmpty)
	}
	// Press on rev=1, then rev changes to 2 before release -> click must not activate.
	_ = StepBarSelection(&barSel, -1, posList, idAt, BarSelectInput{
		CategoriesRev: 1, Interactive: true, Over: true, Held: true, Pressed: true, PressedInside: true,
		LocalX: 20, BoundsW: 100, BoundsH: 100, Activatable: true,
	})
	resCancel := StepBarSelection(&barSel, 0, posList, idAt, BarSelectInput{
		CategoriesRev: 2, Interactive: true, Over: true, Clicked: true,
		LocalX: 80, BoundsW: 100, BoundsH: 100, Activatable: true,
	})
	if resCancel.Activated != "" {
		t.Fatalf("CategoriesRev change mid-press should cancel activation, got %q", resCancel.Activated)
	}

	// StepPieSelection: Enter key activation, non-interactive clear, hidden hitSector filtered.
	var piePtr PlotPointer
	visible := []string{"x", "y"}
	rPie := StepPieSelection(&piePtr, "x", visible, func(id string) bool { return id == "x" }, func() string { return "y" }, PieSelectInput{
		Interactive: true, Over: true, Moved: true, Clicked: true,
	})
	if rPie.Inspected != "" || rPie.Activated != "" {
		t.Fatalf("hidden hitSector should resolve empty: %+v", rPie)
	}
	rEnter := StepPieSelection(&piePtr, "x", visible, func(string) bool { return true }, nil, PieSelectInput{
		Interactive: true, Enter: true,
	})
	if rEnter.Activated != "x" {
		t.Fatalf("pie Enter activation = %+v", rEnter)
	}

	// StepSparklineSelection: empty xs, out-of-range selected, PageUp/PageDown from -1, touch cancel.
	sparkSel := NewSparklineSelectState()
	xs := []float32{0, 0.25, 0.5, 0.75, 1.0}
	sid := func(i int) string { return string(rune('a' + i)) }
	rPage := StepSparklineSelection(&sparkSel, 99, xs, sid, SparklineSelectInput{
		Interactive: true, Key: KeyPageDown, BoundsW: 100, BoundsH: 30,
	})
	if rPage.Selected < 0 || rPage.Selected >= len(xs) || !rPage.Announce {
		t.Fatalf("sparkline PageDown from out-of-range = %+v", rPage)
	}
	rTouch := StepSparklineSelection(&sparkSel, rPage.Selected, xs, sid, SparklineSelectInput{
		Interactive: true, Over: true, Pressed: true, IsTouch: true, LocalX: 10, BoundsW: 100, BoundsH: 30,
	})
	rCanceled := StepSparklineSelection(&sparkSel, rTouch.Selected, xs, sid, SparklineSelectInput{
		Interactive: true, Over: true, PressCanceled: true, BoundsW: 100, BoundsH: 30,
	})
	if rCanceled.Selected != -1 {
		t.Fatalf("sparkline touch cancel should clear selection: %+v", rCanceled)
	}
}

func TestSparklineAndTrendClipMotionBoundaries(t *testing.T) {
	// Sparkline >64 points duplicate-ID map path.
	pts66 := make([]SparklinePoint, 66)
	for i := range pts66 {
		pts66[i] = SparklinePoint{ID: "p" + string(rune('0'+i/10)) + string(rune('0'+i%10)), Value: float64(i)}
	}
	pts66[65].ID = pts66[0].ID
	var sp SparklineState
	if _, err := sp.Replace(pts66); err == nil {
		t.Fatal(">64 points duplicate ID should fail")
	}
	var nilSp *SparklineState
	nilSp.SetSelectedIndex(0) // nil receiver no-op

	// SparklineEvalCurve: empty, NaN, single, duplicate X, StepAfter, Monotone, Linear.
	if got := SparklineEvalCurve(nil, nil, nil, CurveLinear, 0.5); got != 0.5 {
		t.Fatalf("SparklineEvalCurve empty = %v, want 0.5", got)
	}
	if got := SparklineEvalCurve([]float32{0.5, 0.5}, []float32{0.2, 0.8}, nil, CurveLinear, 0.5); got != 0.2 {
		t.Fatalf("SparklineEvalCurve x<=xs[0] = %v, want 0.2", got)
	}
	if got := SparklineEvalCurve([]float32{0, 0.5, 0.5, 1}, []float32{0, 0.2, 0.8, 1}, nil, CurveLinear, 0.5); got != 0.2 {
		t.Fatalf("SparklineEvalCurve duplicate x = %v", got)
	}

	// SparklineMotionState: mid-flight retarget across Resample, Crossfade (<0.5 and >=0.5), and Points + CursorPosition.
	t0 := time.Unix(6000, 0)
	m := NewSparklineMotionState()
	_, _ = sp.Replace([]SparklinePoint{{ID: "a", Value: 1}, {ID: "b", Value: 2}, {ID: "c", Value: 3}})
	xs1, y1, b1, _ := m.Geom.Compute(&sp, SparklineLine, false, Range{}, false)
	m.Prepare(t0, 200*time.Millisecond, &sp, xs1, y1, b1, SparklineLine, CurveMonotone, false)
	// Switch to different point IDs -> SparklineMorphResample.
	_, _ = sp.Replace([]SparklinePoint{{ID: "x", Value: 5}, {ID: "y", Value: 2}, {ID: "z", Value: 8}, {ID: "w", Value: 1}})
	xs2, y2, b2, _ := m.Geom.Compute(&sp, SparklineLine, false, Range{}, false)
	m.Prepare(t0.Add(50*time.Millisecond), 200*time.Millisecond, &sp, xs2, y2, b2, SparklineLine, CurveStepAfter, false)
	if m.Mode != SparklineMorphResample {
		t.Fatalf("mode = %v, want Resample", m.Mode)
	}
	// Retarget mid-flight during Resample to a series with NaN -> SparklineMorphCrossfade!
	_, _ = sp.Replace([]SparklinePoint{{ID: "u", Value: math.NaN()}, {ID: "v", Value: 4}})
	xs3, y3, b3, _ := m.Geom.Compute(&sp, SparklineLine, false, Range{}, false)
	m.Prepare(t0.Add(100*time.Millisecond), 200*time.Millisecond, &sp, xs3, y3, b3, SparklineLine, CurveLinear, false)
	if m.Mode != SparklineMorphCrossfade {
		t.Fatalf("NaN series mode = %v, want Crossfade", m.Mode)
	}
	// Retarget mid-flight during Crossfade at dq < 0.5 and then at dq >= 0.5.
	_, _ = sp.Replace([]SparklinePoint{{ID: "u", Value: 1}, {ID: "v", Value: 2}})
	xs4, y4, b4, _ := m.Geom.Compute(&sp, SparklineLine, false, Range{}, false)
	m.Prepare(t0.Add(110*time.Millisecond), 200*time.Millisecond, &sp, xs4, y4, b4, SparklineLine, CurveLinear, false)
	m.SyncCursor(t0.Add(110*time.Millisecond), 120*time.Millisecond, 1, false)
	cx, cy := m.CursorPosition(1, 0.5, 0.5)
	if !IsFinite(float64(cx)) || !IsFinite(float64(cy)) {
		t.Fatalf("CursorPosition non-finite: (%v, %v)", cx, cy)
	}
	// NeedsClip non-positive plotH/scale returns false.
	if m.Target.NeedsClip(0, 1) || m.Target.NeedsClip(100, 0) {
		t.Fatal("NeedsClip non-positive plotH/scale should return false")
	}

	// ProjectSparklineBars: single point, narrow slotW <= 2.5, explicit positive window culling negative bar, tiny nonzero bar.
	var barSp SparklineState
	_, _ = barSp.Replace([]SparklinePoint{{ID: "p0", Value: 5}})
	bm := NewSparklineMotionState()
	bxs, by, bb, _ := bm.Geom.Compute(&barSp, SparklineBar, true, Range{}, false)
	bm.Prepare(t0, 200*time.Millisecond, &barSp, bxs, by, bb, SparklineBar, CurveLinear, true)
	singleLayout := ProjectSparklineBars(nil, &bm, Rect{W: 100, H: 30}, Rect{W: 96, H: 26}, 0, 1)
	if len(singleLayout.Marks) != 1 || !singleLayout.HasHighlight {
		t.Fatalf("single sparkline bar layout = %+v", singleLayout)
	}
	// Narrow slotW <= 2.5 and explicit window (Lo > 0) culling below-window bar, plus tiny nonzero positive/negative bars.
	_, _ = barSp.Replace([]SparklinePoint{
		{ID: "p0", Value: -10},
		{ID: "p1", Value: 0},
		{ID: "p2", Value: 1e-9},
		{ID: "p3", Value: -1e-9},
		{ID: "p4", Value: 100},
	})
	bxs2, by2, bb2, _ := bm.Geom.Compute(&barSp, SparklineBar, true, Range{Min: -100, Max: 100}, true)
	bm.Prepare(t0.Add(10*time.Millisecond), 200*time.Millisecond, &barSp, bxs2, by2, bb2, SparklineBar, CurveLinear, true)
	narrowLayout := ProjectSparklineBars(nil, &bm, Rect{W: 10, H: 30}, Rect{W: 10, H: 26}, -1, 1)
	if len(narrowLayout.Marks) != 5 {
		t.Fatalf("narrow sparkline bars = %d, want 5", len(narrowLayout.Marks))
	}

	// TrendState / AreaGeometry / Clip / Motion boundaries.
	var ts TrendState
	// All-NaN LineScale falls back to [0, 1].
	_, _ = ts.Replace(TrendSnapshot{
		Points: []TrendPoint{{ID: "p0", Label: "P0", X: 0}, {ID: "p1", Label: "P1", X: 1}},
		Series: []TrendSeries{{ID: "s0", Label: "S0", Values: []float64{math.NaN(), math.NaN()}}},
	}, false)
	if ls, ticks := ts.LineScale(Range{}, false, nil, nil); ls.Lo != 0 || ls.Hi != 1 || len(ticks) == 0 {
		t.Fatalf("all-NaN LineScale = (%+v, %+v)", ls, ticks)
	}
	ts.SetSelectedIndex(-5)
	if ts.SelectedIndex() != -1 {
		t.Fatal("negative SetSelectedIndex should clamp to -1")
	}
	// FormatCompositionReading / FormatLineReading out-of-range index returns empty string.
	loc := TrendLocale{Missing: "N/A", ShareUnknown: "?", Total: "Total"}
	if got := FormatCompositionReading(&ts, nil, -1, FormatValue, "", loc); got != "" {
		t.Fatalf("out-of-range FormatCompositionReading = %q", got)
	}
	if got := FormatLineReading(&ts, 99, FormatValue, "", "N/A"); got != "" {
		t.Fatalf("out-of-range FormatLineReading = %q", got)
	}
	if got := ts.AppendOrderedSeriesIndices(nil, -1, true); len(got) != 0 {
		t.Fatalf("out-of-range AppendOrderedSeriesIndices = %v", got)
	}
	// CrosshairAvoidSegments zero-height and empty badges.
	if got := CrosshairAvoidSegments(nil, 10, Rect{W: 100, H: 0}, nil, nil, nil, 4, 2); len(got) != 0 {
		t.Fatalf("zero height CrosshairAvoidSegments = %+v", got)
	}
	if got := CrosshairAvoidSegments(nil, 10, Rect{Y: 5, W: 100, H: 50}, nil, nil, nil, 4, 2); len(got) != 1 || got[0].Lo != 5 || got[0].Hi != 55 {
		t.Fatalf("empty badges CrosshairAvoidSegments = %+v", got)
	}
	// CutFraction & BuildLinePath & BuildAreaPath & ClipLinePath nil sinks and wide ordinates.
	if got := CutFraction(nil, big.NewFloat(1), 0.5); got != 0 {
		t.Fatalf("CutFraction nil = %v, want 0", got)
	}
	if got := CutFraction(big.NewFloat(1), big.NewFloat(1), 0.5); got != 0 {
		t.Fatalf("CutFraction equal endpoints = %v, want 0", got)
	}
	ClipLinePath(nil, Rect{W: 100, H: 50}, []float32{0, 1}, []float32{0, 1}, nil, CurveLinear, 1)
	BuildLinePath(nil, Rect{W: 100, H: 50}, []float32{0, 1}, []float32{0, 1}, CurveLinear)
	BuildAreaPath(nil, Rect{W: 100, H: 50}, []float32{0, 1}, nil, []float32{0.5, 0.8}, CurveMonotone)

	// BuildAreaPath with lo == nil and monotone 3-point curve.
	var areaSink recordingSink
	BuildAreaPath(&areaSink, Rect{W: 100, H: 50}, []float32{0, 0.5, 1}, nil, []float32{0.2, 0.6, 0.4}, CurveMonotone)
	if !areaSink.allFinite() || len(areaSink.coords) == 0 {
		t.Fatal("BuildAreaPath nil lo failed")
	}

	// TrendMotionState: isolated points and CollectTrendReadoutPoints with zero plot.
	var tm TrendMotionState
	_, _ = ts.Replace(TrendSnapshot{
		Points: []TrendPoint{{ID: "p0", X: 0}, {ID: "p1", X: 1}, {ID: "p2", X: 2}},
		Series: []TrendSeries{{ID: "s0", Values: []float64{math.NaN(), 5, math.NaN()}}},
	}, false)
	txs, _ := ts.XPositions()
	ty, _ := ts.LineScale(Range{}, false, nil, nil)
	tm.Prepare(t0, 200*time.Millisecond, "ownerA", &ts, txs, ty, false, nil)
	tm.Series[0].Sample(1, 100, 1)
	tm.Series[0].UpdateIsolated()
	if len(tm.Series[0].Isolated) != 1 || tm.Series[0].Isolated[0] != 1 {
		t.Fatalf("Isolated = %v, want [1]", tm.Series[0].Isolated)
	}
	if a, c := CollectTrendReadoutPoints(nil, nil, &ts, nil, txs, ty, 1, 0, 100); len(a) != 0 || len(c) != 0 {
		t.Fatalf("zero plotW CollectTrendReadoutPoints = (%v, %v)", a, c)
	}
	// Owner switch resets motion state cleanly.
	tm.Prepare(t0.Add(50*time.Millisecond), 200*time.Millisecond, "ownerB", &ts, txs, ty, true, ts.AreaGeometry(AreaOverlay))
	if tm.Owner != "ownerB" || tm.Progress(t0.Add(50*time.Millisecond), 200*time.Millisecond) != 1 {
		t.Fatal("TrendMotionState owner switch/reduced failed")
	}
}
