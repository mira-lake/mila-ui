package chartcore

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

func sampleBarInputs() ([]BarCategory, []TrendSeries, []BarTarget) {
	cats := []BarCategory{
		{ID: "mon", Label: "Mon"},
		{ID: "tue", Label: "Tue"},
		{ID: "wed", Label: "Wed"},
		{ID: "thu", Label: "Thu"},
	}
	series := []TrendSeries{
		{ID: "a", Label: "Alpha", Values: []float64{100, 0, 500, 10}},
		{ID: "b", Label: "Beta", Values: []float64{300, 0, 2, -20}},
		{ID: "c", Label: "Gamma", Values: []float64{100, 0, 0.2, math.NaN()}},
	}
	targets := []BarTarget{
		{CategoryID: "mon", Label: "Goal", Value: 450},
		{CategoryID: "wed", Label: "Goal", Value: 600},
	}
	return cats, series, targets
}

func TestTrendReadoutProtectsNearbyGapsAndCurves(t *testing.T) {
	var s TrendState
	data := TrendSnapshot{
		Points: []TrendPoint{{ID: "a"}, {ID: "b", X: 1}, {ID: "c", X: 2}, {ID: "d", X: 3}, {ID: "e", X: 4}},
		Series: []TrendSeries{{ID: "s", Values: []float64{5, 5, 5, math.NaN(), 5}}},
	}
	if _, err := s.Replace(data, false); err != nil {
		t.Fatal(err)
	}
	plot := Rect{W: 800, H: 200}
	xs := []float32{.1, .25, .4, .55, .9}
	anchors, points := CollectTrendReadoutPoints(nil, nil, &s, nil, xs, NewLinear(0, 10), 2, plot.W, plot.H)
	panel := PlaceTrendReadout(plot, 184, 112, xs[2]*plot.W, anchors, points)
	if x := xs[3] * plot.W; panel.X <= x && x <= panel.X+panel.W {
		t.Fatalf("readout %+v covered the break at %g", panel, x)
	}
	// Each corner contains a sample. Keep the two approaching curves
	// around the crosshair visible when some overlap is inevitable.
	points = []Point2D{{X: 60, Y: 100}, {X: 340, Y: 98}, {X: 460, Y: 102}, {X: 740, Y: 100}}
	panel = PlaceTrendReadout(plot, 184, 112, 400, anchors, points)
	if panel.X < 460 && panel.X+panel.W > 340 {
		t.Fatalf("readout %+v obscured the neighboring curves", panel)
	}
}

func TestTrendReadoutGapNeedsVisibleNeighbor(t *testing.T) {
	var s TrendState
	data := sampleTrendSnapshot()
	data.Series = data.Series[:1]
	for _, v := range []float64{100, 0, 10} {
		data.Series[0].Values = []float64{100, math.NaN(), v}
		if _, err := s.Replace(data, false); err != nil {
			t.Fatal(err)
		}
		xs, _ := s.XPositions()
		_, points := CollectTrendReadoutPoints(nil, nil, &s, nil, xs, NewLinear(0, 10), 1, 800, 200)
		hasGap := len(points) > 0 && math.IsNaN(float64(points[0].Y))
		if hasGap != (v <= 10) {
			t.Fatalf("gap next to %g produced %v", v, points)
		}
	}
}

func TestBarReadoutGridRequiresFullCellsAndClearBand(t *testing.T) {
	st := ReadoutStyleMetrics{PadX: 7, PadY: 6, Gap: 3, RowGap: 5, DotSize: 6, FontSize: 12, EmphPadX: 3, EmphPadY: 1}
	rows := []ReadoutRowMetrics{
		{LabelWidth: 40, ValueWidth: 45},
		{LabelWidth: 60, ValueWidth: 60, ValueHeight: 18, Emphasized: true},
		{LabelWidth: 45, LabelHeight: 14, ValueWidth: 40},
		{LabelWidth: 54, ValueWidth: 52},
		{Total: true, LabelWidth: 40, ValueWidth: 60, ValueHeight: 16},
	}
	plot := Rect{W: 400, H: 240}
	place := func(plot Rect, band Span) BarFloatingPlacement {
		width := ReadoutPreferredWidth(80, rows, st, true, 124)
		return PlaceBarReadoutGrid(plot, band, width, 16, 16, rows, st, true)
	}
	middle := Span{Lo: .45, Hi: .55}
	// The three pairs require 18, 14 and 16 DIPs, plus title, padding and gaps.
	at := place(plot, middle)
	if !at.Fits || !at.TwoColumns || at.Width != 320 {
		t.Fatalf("expected two complete columns, got %+v", at)
	}
	if place(Rect{W: 330, H: 240}, middle).Fits || place(Rect{W: 400, H: 230}, middle).Fits {
		t.Fatal("grid would clip cells or obscure the selected band")
	}
	top, bottom := place(plot, Span{Hi: .1}), place(plot, Span{Lo: .9, Hi: 1})
	if !top.Fits || !top.TwoColumns || !bottom.Fits || !bottom.TwoColumns {
		t.Fatalf("outer categories lost the grid: top %+v, bottom %+v", top, bottom)
	}
	if top.VAlign != AlignEnd || bottom.VAlign != AlignStart {
		t.Fatalf("wrong side of the selected band: top %+v, bottom %+v", top, bottom)
	}
	if n := testing.AllocsPerRun(100, func() { place(plot, middle) }); n != 0 {
		t.Errorf("grid placement allocated %g times", n)
	}
}

func TestBarReadoutGridSharesTitleAndMinimumWidth(t *testing.T) {
	st := ReadoutStyleMetrics{PadX: 7, PadY: 6, Gap: 3, RowGap: 5, DotSize: 6, FontSize: 12, EmphPadX: 3, EmphPadY: 1}
	rows := []ReadoutRowMetrics{
		{LabelWidth: 24, ValueWidth: 22, Emphasized: true},
		{LabelWidth: 23, ValueWidth: 21},
		{LabelWidth: 21, ValueWidth: 18},
		{Total: true, LabelWidth: 30, ValueWidth: 29},
		{Label: "Target", ValueWidth: 24},
	}
	for _, tc := range []struct {
		name                                      string
		plot, title, targetLabel, preferred, grid float32
	}{
		{"long title", 400, 200, 64, 218, 256},
		{"title wider than grid", 400, 300, 64, 318, 318},
		{"short rows", 210, 60, 23, 124, 176},
		{"title too wide", 210, 185, 23, 203, 0},
		{"cells too wide", 210, 60, 64, 128, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows[4].LabelWidth = tc.targetLabel
			width := ReadoutPreferredWidth(tc.title, rows, st, true, 124)
			if width != tc.preferred {
				t.Fatalf("preferred width = %g, want %g", width, tc.preferred)
			}
			at := PlaceBarReadoutGrid(Rect{W: tc.plot, H: 240}, Span{Lo: .45, Hi: .55}, width, 16, 16, rows, st, true)
			if at.Fits != (tc.grid > 0) || at.TwoColumns != at.Fits || at.Width != tc.grid {
				t.Fatalf("placement %+v, want grid width %g", at, tc.grid)
			}
		})
	}
}

func TestBarReadoutIgnoresEmptyBandAtHeightLimit(t *testing.T) {
	plot := Rect{W: 800, H: 99}
	height := func(float32) float32 { return plot.H * .96 }
	place := func(tops ...BarFootprint) BarFloatingPlacement {
		return PlaceBarFloatingReadout(plot, plot.W, Span{Lo: .2, Hi: .3}, false, 184, height, tops)
	}
	if got, want := place(BarFootprint{XLo: .35, XHi: .45}), place(); !got.Fits || got != want {
		t.Fatalf("empty band moved the readout from %+v to %+v", want, got)
	}
}

func TestBarReadoutClearsTallNeighborOnOnlyAvailableSide(t *testing.T) {
	p := PlaceBarFloatingReadout(Rect{W: 800, H: 200}, 800, Span{Lo: .15, Hi: .25}, false,
		184, func(float32) float32 { return 100 }, []BarFootprint{{XLo: .3, XHi: .4, YHi: .8}})
	left := p.X
	if p.HAlign == AlignEnd {
		left -= p.Width / 800
	}
	if !p.Fits || left < .4 {
		t.Fatalf("readout covered the next bar despite room beyond it: %+v", p)
	}
}

func TestBarStateGeometryCornersAndMotion(t *testing.T) {
	var st BarState
	cats, series, targets := sampleBarInputs()
	changed, err := st.Replace(cats, series, targets, false)
	if err != nil || !changed || st.Revision != 1 || st.CategoriesRev != 1 {
		t.Fatalf("BarState.Replace = (%v, %v)", changed, err)
	}
	if changed, err := st.Replace(cats, series, targets, false); err != nil || changed || st.Revision != 1 {
		t.Fatalf("repeat BarState.Replace should be no-op")
	}
	// Invalid targets rejected atomically.
	if _, err := st.Replace(cats, series, []BarTarget{{CategoryID: "unknown", Value: 10}}, false); err == nil {
		t.Fatal("unknown target category should fail")
	}
	if _, err := st.Replace(cats, series, []BarTarget{
		{CategoryID: "mon", Value: 10}, {CategoryID: "mon", Value: 20},
	}, false); err == nil {
		t.Fatal("duplicate target category should fail")
	}
	if _, err := st.Replace(cats, series, []BarTarget{{CategoryID: "mon", Value: math.NaN()}}, false); err == nil {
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

	g := st.BarGeometry(BarStacked)
	if !g.Valid || len(st.StackEnds) != 4 || st.StackEnds[0].Positive != 3 || st.StackEnds[2].Positive != 3 {
		t.Fatalf("BarGeometry stackEnds = %+v", st.StackEnds)
	}
	// Cached hit.
	if st.BarGeometry(BarStacked) != g {
		t.Fatal("BarGeometry should reuse cache")
	}
	// Scale variations.
	vScale, vTicks := st.BarScale(g, BarStacked, false, Range{}, false, nil)
	if vScale.Hi < 600 || len(vTicks) == 0 {
		t.Fatalf("BarScale stacked = %+v %+v", vScale, vTicks)
	}
	hScale, hTicks := st.BarScale(g, BarStacked, true, Range{}, false, nil)
	if hScale.Hi <= 600 || hTicks != nil {
		t.Fatalf("BarScale hideValueAxis = %+v %+v", hScale, hTicks)
	}
	nScale, _ := st.BarScale(g, BarNormalized, false, Range{}, false, nil)
	if nScale.Lo != 0 || nScale.Hi != 1 {
		t.Fatal("BarScale normalized must be 0..1")
	}

	if lbl := TargetsLegendLabel(targets, "Target"); lbl != "Goal" {
		t.Fatalf("TargetsLegendLabel shared = %q", lbl)
	}
	if lbl := TargetsLegendLabel([]BarTarget{{Label: "A"}, {Label: "B"}}, "Target"); lbl != "Target" {
		t.Fatalf("TargetsLegendLabel mixed = %q", lbl)
	}
	if lbl := TargetsLegendLabel(nil, "Target"); lbl != "" {
		t.Fatalf("TargetsLegendLabel empty = %q", lbl)
	}

	tops := st.ResetBarTops()
	if len(tops) != 4 || tops[0].XHi <= tops[0].XLo {
		t.Fatalf("ResetBarTops = %+v", tops)
	}
	band := Span{Lo: 0.1, Hi: 0.4}
	gSpan := GroupedCategorySpan(band, 1, 3)
	if gSpan.Lo <= band.Lo || gSpan.Hi >= band.Hi {
		t.Fatalf("GroupedCategorySpan = %+v", gSpan)
	}
	if GroupedCategorySpan(band, 0, 1) != band {
		t.Fatal("single grouped series should return full band")
	}
	px, py := ProjectBarMarkSpans(band, Span{Lo: 0, Hi: 0.5}, true)
	if px.Hi != 0.5 || py.Lo != 0.6 || py.Hi != 0.9 {
		t.Fatalf("ProjectBarMarkSpans horiz = %+v %+v", px, py)
	}

	// Corners for segmented, grouped, stacked pos/neg vertical & horizontal.
	if c := BarMarkCorners(BarStacked, false, true, 5, 0, BarStackEnds{}); !c.TopLeft || !c.BottomRight {
		t.Fatalf("segmented corners = %+v", c)
	}
	if c := BarMarkCorners(BarGrouped, false, false, 5, 0, BarStackEnds{}); !c.TopLeft || !c.TopRight || c.BottomLeft {
		t.Fatalf("grouped pos vertical corners = %+v", c)
	}
	if c := BarMarkCorners(BarGrouped, true, false, 5, 0, BarStackEnds{}); !c.TopRight || !c.BottomRight || c.TopLeft {
		t.Fatalf("grouped pos horiz corners = %+v", c)
	}
	if c := BarMarkCorners(BarGrouped, false, false, -5, 0, BarStackEnds{}); !c.BottomLeft || !c.BottomRight || c.TopLeft {
		t.Fatalf("grouped neg vertical corners = %+v", c)
	}
	if c := BarMarkCorners(BarGrouped, true, false, -5, 0, BarStackEnds{}); !c.TopLeft || !c.BottomLeft || c.TopRight {
		t.Fatalf("grouped neg horiz corners = %+v", c)
	}
	if c := BarMarkCorners(BarStacked, false, false, 0, 0, BarStackEnds{}); c != (BarCornerMask{}) {
		t.Fatalf("zero value corners should be empty: %+v", c)
	}

	plot := Rect{X: 10, Y: 20, W: 100, H: 100}
	thin := Span{Lo: .25, Hi: .251}
	full := Span{Lo: 0, Hi: 1}
	for _, horizontal := range []bool{false, true} {
		x, y := ProjectBarMarkSpans(thin, full, horizontal)
		box := BarMarkBox(plot, x, y, horizontal, 2)
		want := Rect{X: 35, Y: 20, W: .5, H: 100}
		if horizontal {
			want = Rect{X: 10, Y: 45, W: 100, H: .5}
		}
		if box != want {
			t.Fatalf("horizontal=%v: got %+v, want %+v", horizontal, box, want)
		}
	}
	if box := BarMarkBox(plot, full, Span{Lo: .5, Hi: .5}, false, 1); box.H != 0 {
		t.Fatalf("zero mark has a hit area: %+v", box)
	}
	hbV := BarHighlightBand(Rect{X: 0, Y: 0, W: 100, H: 100}, band, false)
	hbH := BarHighlightBand(Rect{X: 0, Y: 0, W: 100, H: 100}, band, true)
	if hbV.W <= 0 || hbH.H <= 0 {
		t.Fatalf("BarHighlightBand = %+v %+v", hbV, hbH)
	}

	// BarMarkMotionState lifecycle.
	var bm BarMarkMotionState
	t0 := time.Unix(2000, 0)
	spring := 300 * time.Millisecond
	k1 := BarMotionKey{Owner: &st, Revision: 1, DomHi: 100}
	k2 := BarMotionKey{Owner: &st, Revision: 2, DomHi: 200}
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
	// Transition to paused -> Stop=true, needsInvalidate=true.
	_, inv = bm.Prepare(t0, spring, k2, true, false, false)
	if !inv || !bm.Stop {
		t.Fatalf("entering pause should request invalidate and stop: inv=%v stop=%v", inv, bm.Stop)
	}
	// Steady paused -> no further invalidate.
	_, inv = bm.Prepare(t0, spring, k2, true, false, false)
	if inv || !bm.Paused {
		t.Fatalf("steady pause unexpected state: inv=%v paused=%v", inv, bm.Paused)
	}
}

func TestBarSegmentedLayoutAndWaterFilling(t *testing.T) {
	var st BarState
	cats, series, _ := sampleBarInputs()
	_, _ = st.Replace(cats, series, nil, false)
	g := st.BarGeometry(BarStacked)
	scale, _ := st.BarScale(g, BarStacked, true, Range{}, false, nil)

	var layout BarSegmentedLayout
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
	spans := layout.Categories(&st, &st, g, BarStacked, false, scale)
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
	if spans2 := layout.Categories(&st, &st, g, BarStacked, false, scale); &spans2[0] != &spans[0] {
		t.Fatal("Categories cache was not reused")
	}

	// Negative + positive signed segmented bar + extreme [1e307, 1] + tight extent compression + pre-layout fallback.
	var signedSt BarState
	_, _ = signedSt.Replace(
		[]BarCategory{{ID: "c0", Label: "C0"}, {ID: "c1", Label: "C1"}},
		[]TrendSeries{
			{ID: "p1", Values: []float64{1e307, -10}},
			{ID: "p2", Values: []float64{1, -50}},
		},
		nil, false,
	)
	sg := signedSt.BarGeometry(BarStacked)
	sScale := NewLinear(-100, 1.1e307)
	c0 := ComputeSegmentedCategory(sg, signedSt.Trend.Series(), signedSt.Trend.SeriesHidden, 0, BarStacked, sScale, 100)
	if !c0.Visible[0] || !c0.Visible[1] || (c0.Spans[1].Hi-c0.Spans[1].Lo)*100 < 2.9 {
		t.Fatalf("[1e307, 1] tiny segment lost floor: %+v", c0)
	}
	c1 := ComputeSegmentedCategory(sg, signedSt.Trend.Series(), signedSt.Trend.SeriesHidden, 1, BarStacked, NewLinear(-100, 100), 100)
	if !c1.Visible[0] || !c1.Visible[1] || c1.Spans[1].Hi >= c1.Spans[0].Lo {
		t.Fatalf("negative segmented stack should grow downward with gap: %+v", c1)
	}
	// Pre-layout fallback (extentPx=0).
	cPre := ComputeSegmentedCategory(sg, signedSt.Trend.Series(), signedSt.Trend.SeriesHidden, 1, BarStacked, NewLinear(-100, 100), 0)
	if !cPre.Visible[0] || !cPre.Visible[1] {
		t.Fatalf("pre-layout fallback failed: %+v", cPre)
	}
	// Compressed gap and compressed minSeg when extent is tiny.
	cTiny := ComputeSegmentedCategory(sg, signedSt.Trend.Series(), signedSt.Trend.SeriesHidden, 1, BarStacked, NewLinear(-100, 100), 8)
	if !cTiny.Visible[0] || !cTiny.Visible[1] {
		t.Fatalf("tiny extent allocation failed: %+v", cTiny)
	}
	if zPre := SegmentedZeroSlotSpan(NewLinear(0, 100), 0); zPre.Hi <= zPre.Lo {
		t.Fatalf("zero slot pre-layout span invalid: %+v", zPre)
	}
	if lens := DistributeSegmentedLengths(nil, []SegmentedPart{{Weight: 100}, {Weight: 0}, {Weight: 1}}, 20, 3); len(lens) != 3 || lens[1] < 3 || lens[2] < 3 {
		t.Fatalf("DistributeSegmentedLengths = %v", lens)
	}
}

func TestSegmentedBarExtremeTwoSeriesVector(t *testing.T) {
	const extentPx float32 = 100
	scale := NewLinear(0, 1.1e307)
	targetFrac := kernelbase.Clamp01(scale.At(1e307))
	minFrac := SegmentedMinBlockDIP / extentPx
	gapFrac := SegmentedGapDIP / extentPx
	majorFrac := targetFrac - minFrac - gapFrac

	assertNear := func(name string, got, want float32) {
		t.Helper()
		if math.Abs(float64(got-want)) > 1e-4 {
			t.Fatalf("%s = %.6f, want %.6f", name, got, want)
		}
	}

	// Forward order: [1e307, 1] where cumulative float64 bounds collapse on series 1.
	var fwd BarState
	if _, err := fwd.Replace(
		[]BarCategory{{ID: "c0", Label: "C0"}},
		[]TrendSeries{
			{ID: "huge", Values: []float64{1e307}},
			{ID: "tiny", Values: []float64{1}},
		},
		nil, false,
	); err != nil {
		t.Fatal(err)
	}
	resFwd := ComputeSegmentedCategory(fwd.BarGeometry(BarStacked), fwd.Trend.Series(), fwd.Trend.SeriesHidden, 0, BarStacked, scale, extentPx)
	if !resFwd.Visible[0] || !resFwd.Visible[1] || resFwd.ZeroSlot {
		t.Fatalf("[1e307, 1] visibility mismatch: %+v", resFwd)
	}
	assertNear("fwd[0].Lo", resFwd.Spans[0].Lo, 0)
	assertNear("fwd[0].Hi", resFwd.Spans[0].Hi, majorFrac)
	assertNear("fwd gap", resFwd.Spans[1].Lo-resFwd.Spans[0].Hi, gapFrac)
	assertNear("fwd[1].Lo", resFwd.Spans[1].Lo, majorFrac+gapFrac)
	assertNear("fwd[1].Hi", resFwd.Spans[1].Hi, targetFrac)

	// Reversed order: [1, 1e307] must preserve identical segment thicknesses and gap.
	var rev BarState
	if _, err := rev.Replace(
		[]BarCategory{{ID: "c0", Label: "C0"}},
		[]TrendSeries{
			{ID: "tiny", Values: []float64{1}},
			{ID: "huge", Values: []float64{1e307}},
		},
		nil, false,
	); err != nil {
		t.Fatal(err)
	}
	resRev := ComputeSegmentedCategory(rev.BarGeometry(BarStacked), rev.Trend.Series(), rev.Trend.SeriesHidden, 0, BarStacked, scale, extentPx)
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
	var st BarState
	cats, series, _ := sampleBarInputs()
	_, _ = st.Replace(cats, series, nil, false)
	g := st.BarGeometry(BarStacked)

	var cache BarReadoutOrderCache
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

	if !BarReadoutSharesEligible(&st.Trend, g, 0, BarStacked, true) {
		t.Fatal("complete nonnegative category should be shares-eligible")
	}
	if BarReadoutSharesEligible(&st.Trend, g, 3, BarStacked, true) {
		t.Fatal("incomplete/negative category must not be shares-eligible")
	}
	loc := TrendLocale{Missing: "Missing", ShareUnknown: "?", Total: "Total"}
	d, a := FormatBarSeriesValue(100, BarStacked, g, 0, true, "tok", FormatValue, loc)
	if d != "100 · 20%" || a != "100 tok · 20%" {
		t.Fatalf("FormatBarSeriesValue stacked = (%q, %q)", d, a)
	}
	dn, an := FormatBarSeriesValue(100, BarNormalized, g, 0, false, "tok", FormatValue, loc)
	if dn != "100 · 20.0%" || an != "100 tok · 20.0%" {
		t.Fatalf("FormatBarSeriesValue normalized = (%q, %q)", dn, an)
	}
	if dm, _ := FormatBarSeriesValue(math.NaN(), BarNormalized, g, 0, false, "", FormatValue, loc); dm != "Missing" {
		t.Fatalf("FormatBarSeriesValue NaN = %q", dm)
	}

	// Readout sizing & accessible text.
	stMetrics := ReadoutStyleMetrics{PadY: 10, PadX: 12, Gap: 6, RowGap: 8, DotSize: 7, TitleSize: 11.5, FontSize: 12, EmphPadX: 6, EmphPadY: 1}
	rows := []ReadoutRowMetrics{
		{SeriesID: "a", Label: "Alpha", Value: "100", AccessibleValue: "100 ms", LabelWidth: 40, LabelHeight: 14, ValueWidth: 30, ValueHeight: 14, Emphasized: true},
		{Label: "Total", Value: "100", Total: true, LabelWidth: 36, LabelHeight: 14, ValueWidth: 30, ValueHeight: 14},
	}
	if txt := ReadoutAccessibleText("Mon", rows); txt != "Mon, Alpha: 100 ms, Total: 100" {
		t.Fatalf("ReadoutAccessibleText = %q", txt)
	}
	pw := ReadoutPreferredWidth(30, rows, stMetrics, true, 184)
	if pw < 184 {
		t.Fatalf("ReadoutPreferredWidth = %g", pw)
	}
	hWide := ReadoutHeightForWidth(14, rows, 200, stMetrics, true)
	hWrap := ReadoutHeightForWidth(14, rows, 60, stMetrics, true)
	if hWrap <= hWide {
		t.Fatalf("wrapping height (%g) should exceed non-wrapping height (%g)", hWrap, hWide)
	}

	// PlaceTrendReadout stays inside avail and avoids anchor/crosshair.
	avail := Rect{X: 4, Y: 4, W: 300, H: 180}
	pos := PlaceTrendReadout(avail, 120, 70, 220, []float32{40}, []Point2D{{X: 220, Y: 40}, {X: 50, Y: 140}})
	if pos.X < avail.X || pos.Y < avail.Y || pos.X+pos.W > avail.X+avail.W || pos.Y+pos.H > avail.Y+avail.H {
		t.Fatalf("PlaceTrendReadout escaped avail: %+v", pos)
	}
	if pos.X+pos.W > 220 {
		t.Fatalf("PlaceTrendReadout should flip left of right-half anchor: %+v", pos)
	}

	// PlaceBarFloatingReadout vertical & horizontal & docking.
	fitV := PlaceBarFloatingReadout(
		Rect{W: 400, H: 220}, 400, Span{Lo: 0.45, Hi: 0.55}, false, 140,
		func(float32) float32 { return 80 },
		[]BarFootprint{{XLo: 0.05, XHi: 0.4, YHi: 0.9}, {XLo: 0.6, XHi: 0.95, YHi: 0.2}},
	)
	if !fitV.Fits || fitV.HAlign != AlignStart {
		t.Fatalf("vertical bar readout should choose right side with shorter bars: %+v", fitV)
	}
	dockNarrow := PlaceBarFloatingReadout(Rect{W: 100, H: 200}, 100, Span{Lo: 0.4, Hi: 0.6}, false, 140, func(float32) float32 { return 80 }, nil)
	if dockNarrow.Fits {
		t.Fatalf("narrow plot should dock bar readout: %+v", dockNarrow)
	}
	fitH := PlaceBarFloatingReadout(Rect{W: 400, H: 240}, 400, Span{Lo: 0.1, Hi: 0.2}, true, 160, func(float32) float32 { return 70 }, nil)
	if !fitH.Fits || fitH.VAlign != AlignEnd {
		t.Fatalf("horizontal bar readout should float below top band: %+v", fitH)
	}
}
