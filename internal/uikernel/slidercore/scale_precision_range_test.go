package slidercore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
)

func TestScaleValidationAndBasics(t *testing.T) {
	if !slidercore.IsFinite32(1.5) || slidercore.IsFinite32(float32(math.NaN())) || slidercore.IsFinite32(float32(math.Inf(1))) {
		t.Fatal("IsFinite32 mismatch")
	}
	if !slidercore.IsFinite64(1.5) || slidercore.IsFinite64(math.NaN()) || slidercore.IsFinite64(math.Inf(-1)) {
		t.Fatal("IsFinite64 mismatch")
	}
	if !slidercore.SameFloat(math.NaN(), math.NaN()) || !slidercore.SameFloat(0, math.Copysign(0, -1)) || slidercore.SameFloat(1, 2) {
		t.Fatal("SameFloat mismatch")
	}

	cases := []struct {
		name           string
		min, max, step float64
		want           slidercore.ScaleError
	}{
		{"valid continuous", 0, 100, 0, slidercore.ScaleOK},
		{"valid stepped", 0, 1, 0.25, slidercore.ScaleOK},
		{"nan min", math.NaN(), 10, 0, slidercore.ScaleInvalidBounds},
		{"inf max", 0, math.Inf(1), 0, slidercore.ScaleInvalidBounds},
		{"equal bounds", 5, 5, 0, slidercore.ScaleInvalidBounds},
		{"inverted bounds", 10, 0, 0, slidercore.ScaleInvalidBounds},
		{"overflow span", -1e308, 1e308, 0, slidercore.ScaleInvalidBounds},
		{"nan step", 0, 10, math.NaN(), slidercore.ScaleInvalidStep},
		{"neg step", 0, 10, -1, slidercore.ScaleInvalidStep},
		{"inf step", 0, 10, math.Inf(1), slidercore.ScaleInvalidStep},
		{"indivisible step", 0, 10, 3, slidercore.ScaleIndivisibleStep},
		{"step larger than span", 0, 10, 20, slidercore.ScaleIndivisibleStep},
		{"step overflow intervals", 0, 1e308, 1e-308, slidercore.ScaleIndivisibleStep},
	}
	for _, tc := range cases {
		if got := slidercore.ValidateScale(tc.min, tc.max, tc.step); got != tc.want {
			t.Errorf("%s: ValidateScale(%v,%v,%v) = %v, want %v", tc.name, tc.min, tc.max, tc.step, got, tc.want)
		}
	}

	if !slidercore.ValidateMark(0, 0, 10) || !slidercore.ValidateMark(10, 0, 10) {
		t.Fatal("boundary marks should be valid")
	}
	if slidercore.ValidateMark(math.NaN(), 0, 10) || slidercore.ValidateMark(-1, 0, 10) || slidercore.ValidateMark(11, 0, 10) {
		t.Fatal("invalid marks should fail")
	}
}

func TestScaleFractionSnapAndSteps(t *testing.T) {
	if got := slidercore.Fraction(25, 0, 100); got != 0.25 {
		t.Fatalf("Fraction = %v, want 0.25", got)
	}
	if got := slidercore.Fraction(-5, 0, 100); got != 0 {
		t.Fatalf("Fraction below min = %v, want 0", got)
	}
	if got := slidercore.Fraction(150, 0, 100); got != 1 {
		t.Fatalf("Fraction above max = %v, want 1", got)
	}
	if got := slidercore.Fraction(math.NaN(), 0, 100); got != 0 {
		t.Fatalf("Fraction NaN = %v, want 0", got)
	}
	if got := slidercore.Fraction(0, -1e308, 1e308); math.Abs(float64(got-0.5)) > 1e-6 {
		t.Fatalf("Fraction huge span = %v, want 0.5", got)
	}
	if got := slidercore.VisualFraction(25, 0, 100, true); got != 0.75 {
		t.Fatalf("VisualFraction RTL = %v, want 0.75", got)
	}
	if got := slidercore.VisualFraction(25, 0, 100, false); got != 0.25 {
		t.Fatalf("VisualFraction LTR = %v, want 0.25", got)
	}

	if got := slidercore.ThumbCenterX(10, 120, 10, 0.5); got != 70 {
		t.Fatalf("ThumbCenterX = %v, want 70", got)
	}
	if got := slidercore.ThumbCenterX(10, 16, 10, 0.25); got != 18 {
		t.Fatalf("ThumbCenterX narrow = %v, want 18", got)
	}
	if got := slidercore.ThumbCenterX(10, float32(math.NaN()), 10, 0.5); got != 10 {
		t.Fatalf("ThumbCenterX NaN w = %v, want 10", got)
	}
	if got := slidercore.ThumbCenterX(float32(math.NaN()), 100, 10, 0.5); got != 0 {
		t.Fatalf("ThumbCenterX NaN x = %v, want 0", got)
	}

	if got := slidercore.TickCount(0, 100, 0); got != 0 {
		t.Fatalf("TickCount continuous = %d, want 0", got)
	}
	if got := slidercore.TickCount(0, 100, 10); got != 11 {
		t.Fatalf("TickCount 10s = %d, want 11", got)
	}
	if got := slidercore.TickCount(0, 100, 1); got != 0 {
		t.Fatalf("TickCount dense = %d, want 0", got)
	}
	if got := slidercore.TickCount(-1e308, 1e308, 1); got != 0 {
		t.Fatalf("TickCount overflow = %d, want 0", got)
	}

	if got := slidercore.SnapValue(0.30000000000000004, 0, 1, 0.1); got != 0.3 {
		t.Fatalf("SnapValue 0.3 = %v", got)
	}
	if got := slidercore.SnapValue(9.9, 0, 10, 3); got != 9 {
		t.Fatalf("SnapValue overshoot trim = %v, want 9", got)
	}
	if got := slidercore.SnapValue(math.NaN(), 10, 0, 2); got != 0 {
		t.Fatalf("SnapValue inverted NaN = %v, want 0", got)
	}
	if got := slidercore.SnapValue(5, math.NaN(), 10, 1); got != 0 {
		t.Fatalf("SnapValue NaN bound = %v, want 0", got)
	}
	if got := slidercore.SnapValue(1e-16, 0, 1, 1e-16); got != 1e-16 {
		t.Fatalf("SnapValue d>=15 = %v", got)
	}
	if got := slidercore.SnapValue(0.5, -1e308, 1e308, 1e-308); !slidercore.IsFinite64(got) {
		t.Fatalf("SnapValue huge span non-finite: %v", got)
	}

	ks, ps := slidercore.StepSizes(0, 100, 0)
	if ks != 1 || ps != 10 {
		t.Fatalf("StepSizes continuous = (%v, %v), want (1, 10)", ks, ps)
	}
	ks, ps = slidercore.StepSizes(0, 100, 7)
	if ks != 7 || ps != 7 {
		t.Fatalf("StepSizes stepped = (%v, %v), want (7, 7)", ks, ps)
	}
	ks, ps = slidercore.StepSizes(-1e308, 1e308, 0)
	if !slidercore.IsFinite64(ks) || !slidercore.IsFinite64(ps) || ks <= 0 || ps <= 0 {
		t.Fatalf("StepSizes huge = (%v, %v)", ks, ps)
	}
	if ks, ps = slidercore.StepSizes(math.NaN(), 10, 1); ks != 0 || ps != 0 {
		t.Fatalf("StepSizes NaN = (%v, %v)", ks, ps)
	}
}

func TestMarksParseNumberFocusAndCyclePhase(t *testing.T) {
	p0 := slidercore.ComputeMarkPlacement(0, 0, 100, 48)
	if p0.StartPercent != 0 || p0.MarginStart != 0 || p0.Align != slidercore.AlignStart {
		t.Fatalf("start mark = %+v", p0)
	}
	pMid := slidercore.ComputeMarkPlacement(50, 0, 100, 48)
	if pMid.StartPercent != 50 || pMid.MarginStart != -24 || pMid.Align != slidercore.AlignCenter {
		t.Fatalf("mid mark = %+v", pMid)
	}
	p1 := slidercore.ComputeMarkPlacement(100, 0, 100, 48)
	if p1.StartPercent != 100 || p1.MarginStart != -48 || p1.Align != slidercore.AlignEnd {
		t.Fatalf("end mark = %+v", p1)
	}

	if got := slidercore.FormatNumber(12.5); got != "12.5" {
		t.Fatalf("FormatNumber = %q", got)
	}
	if v, ok := slidercore.ParseNumber(" 25 ", 0, 100, 5); !ok || v != 25 {
		t.Fatalf("ParseNumber valid = (%v, %v)", v, ok)
	}
	if v, ok := slidercore.ParseNumber("-0", -10, 10, 0); !ok || v != 0 || math.Signbit(v) {
		t.Fatalf("ParseNumber -0 = (%v, %v)", v, ok)
	}
	if _, ok := slidercore.ParseNumber("23", 0, 100, 5); ok {
		t.Fatal("ParseNumber off-step should fail")
	}
	if _, ok := slidercore.ParseNumber("NaN", 0, 100, 0); ok {
		t.Fatal("ParseNumber NaN should fail")
	}
	if _, ok := slidercore.ParseNumber("50", 100, 0, 0); ok {
		t.Fatal("ParseNumber inverted bounds should fail")
	}
	if _, ok := slidercore.ParseNumber("50", 0, 100, -1); ok {
		t.Fatal("ParseNumber negative step should fail")
	}

	if slidercore.FloatSignificantDigits(0) != 1 || slidercore.FloatSignificantDigits(1.25) != 3 || slidercore.FloatSignificantDigits(100) != 1 {
		t.Fatal("FloatSignificantDigits mismatch")
	}
	if slidercore.FloatDecimals(0) != 0 || slidercore.FloatDecimals(0.05) != 2 || slidercore.FloatDecimals(10) != 0 {
		t.Fatal("FloatDecimals mismatch")
	}

	ring, rad, w, ok := slidercore.FocusRingGeometry(slidercore.Rect{X: 10, Y: 10, W: 20, H: 20}, 8, 2, 0, 2)
	if !ok || w != 2 || rad != 12 || ring != (slidercore.Rect{X: 6, Y: 6, W: 28, H: 28}) {
		t.Fatalf("FocusRingGeometry = (%+v, %v, %v, %v)", ring, rad, w, ok)
	}
	if _, _, _, ok := slidercore.FocusRingGeometry(slidercore.Rect{X: float32(math.NaN()), W: 10, H: 10}, 0, 1, 2, 2); ok {
		t.Fatal("FocusRingGeometry NaN should fail")
	}

	if got := slidercore.CyclePhase(time.Unix(10, 0), 0); got != 0 {
		t.Fatalf("CyclePhase zero period = %v", got)
	}
	if got := slidercore.CyclePhase(time.Unix(3, 0), 6*time.Second); math.Abs(got-0.5) > 1e-9 {
		t.Fatalf("CyclePhase half = %v, want 0.5", got)
	}
	if got := slidercore.CyclePhase(time.Unix(-3, 0), 6*time.Second); math.Abs(got-0.5) > 1e-9 {
		t.Fatalf("CyclePhase pre-epoch = %v, want 0.5", got)
	}
	longPeriod := time.Duration(1<<54 + 7)
	pLong := slidercore.CyclePhase(time.Unix(10000000, 123456789), longPeriod)
	if pLong < 0 || pLong >= 1 || math.IsNaN(pLong) {
		t.Fatalf("CyclePhase long period = %v", pLong)
	}
}

func TestPrecisionGeometryAndZeroAllocs(t *testing.T) {
	if got := slidercore.PrecisionFillStart(0, 200, 10, false); got != 2 {
		t.Fatalf("PrecisionFillStart LTR = %v, want 2", got)
	}
	if got := slidercore.PrecisionFillStart(0, 200, 10, true); got != 198 {
		t.Fatalf("PrecisionFillStart RTL = %v, want 198", got)
	}
	if got := slidercore.PrecisionFillStart(float32(math.NaN()), 200, 10, false); got != 0 {
		t.Fatalf("PrecisionFillStart NaN = %v", got)
	}

	geom := slidercore.ComputePrecisionTrack(slidercore.Rect{X: 0, Y: 0, W: 200, H: 20}, 10, 10, 2, 100)
	if !geom.Valid || !geom.HasFill || geom.TrackRect.W <= 0 || geom.FillRect.W <= 0 {
		t.Fatalf("ComputePrecisionTrack = %+v", geom)
	}
	narrow := slidercore.ComputePrecisionTrack(slidercore.Rect{X: 0, Y: 0, W: 10, H: 20}, 10, 10, 0, 10)
	if !narrow.Valid || narrow.XMin != 5 || narrow.XMax != 5 {
		t.Fatalf("ComputePrecisionTrack narrow = %+v", narrow)
	}
	if bad := slidercore.ComputePrecisionTrack(slidercore.Rect{W: 0, H: 20}, 10, 10, 0, 10); bad.Valid {
		t.Fatalf("ComputePrecisionTrack empty should be invalid")
	}

	var buf [slidercore.PrecisionMaxTicks]slidercore.PrecisionTick
	ticks := slidercore.AppendPrecisionTicks(buf[:0], geom, 11)
	if len(ticks) != 11 || !ticks[0].Filled || ticks[10].Filled {
		t.Fatalf("AppendPrecisionTicks count=%d first=%v last=%v", len(ticks), ticks[0].Filled, ticks[10].Filled)
	}
	if capped := slidercore.AppendPrecisionTicks(buf[:0], geom, 100); len(capped) != slidercore.PrecisionMaxTicks {
		t.Fatalf("AppendPrecisionTicks cap = %d, want %d", len(capped), slidercore.PrecisionMaxTicks)
	}

	allocs := testing.AllocsPerRun(200, func() {
		g := slidercore.ComputePrecisionTrack(slidercore.Rect{X: 0, Y: 0, W: 200, H: 20}, 10, 10, 2, 100)
		_ = slidercore.AppendPrecisionTicks(buf[:0], g, 11)
	})
	if allocs != 0 {
		t.Fatalf("precision track+ticks allocs = %v, want 0", allocs)
	}

	thumb := slidercore.ComputePrecisionThumb(50, 10, 0.5, 1.0, 2, 2, 0, true, true, true)
	if thumb.OuterR != slidercore.PrecisionThumbActiveR || thumb.InnerR != slidercore.PrecisionThumbHCInnerR || !thumb.HasHalo {
		t.Fatalf("ComputePrecisionThumb = %+v", thumb)
	}
	nanF := float32(math.NaN())
	safeThumb := slidercore.ComputePrecisionThumb(nanF, nanF, nanF, nanF, -1, nanF, nanF, false, true, true)
	if !slidercore.IsFinite32(safeThumb.OuterR) || !slidercore.IsFinite32(safeThumb.HaloRadius) {
		t.Fatalf("ComputePrecisionThumb non-finite = %+v", safeThumb)
	}
}

func TestRangeSliderLogicAndOverlapResolution(t *testing.T) {
	lo, hi := slidercore.NormalizeRange(80, 20, 0, 100)
	if lo != 20 || hi != 80 {
		t.Fatalf("NormalizeRange swap = (%v, %v)", lo, hi)
	}
	lo, hi = slidercore.NormalizeRange(math.NaN(), math.NaN(), 10, 90)
	if lo != 10 || hi != 90 {
		t.Fatalf("NormalizeRange NaN = (%v, %v)", lo, hi)
	}
	lo, hi = slidercore.NormalizeRange(5, 6, math.NaN(), 10)
	if lo != 0 || hi != 0 {
		t.Fatalf("NormalizeRange invalid bounds = (%v, %v)", lo, hi)
	}

	if got := slidercore.RangeSelectThumb(50, 20, 80); got != 0 {
		t.Fatalf("RangeSelectThumb exact tie should favor low, got %d", got)
	}
	if got := slidercore.RangeSelectThumb(90, 20, 80); got != 1 {
		t.Fatalf("RangeSelectThumb > high should pick high, got %d", got)
	}

	// Keyboard edits enforce non-crossing bounds.
	lo, hi, ch := slidercore.RangeApplyKey(40, 50, 0, 100, 10, 0, slidercore.KeyEnd)
	if !ch || lo != 50 || hi != 50 {
		t.Fatalf("RangeApplyKey low End = (%v, %v, %v)", lo, hi, ch)
	}
	lo, hi, ch = slidercore.RangeApplyKey(50, 50, 0, 100, 10, 0, slidercore.KeyStepForward)
	if ch || lo != 50 || hi != 50 {
		t.Fatalf("RangeApplyKey low blocked by high = (%v, %v, %v)", lo, hi, ch)
	}
	lo, hi, ch = slidercore.RangeApplyKey(50, 50, 0, 100, 10, 1, slidercore.KeyStepForward)
	if !ch || lo != 50 || hi != 60 {
		t.Fatalf("RangeApplyKey high Forward = (%v, %v, %v)", lo, hi, ch)
	}
	lo, hi, ch = slidercore.RangeApplyKey(50, 60, 0, 100, 10, 1, slidercore.KeyHome)
	if !ch || lo != 50 || hi != 50 {
		t.Fatalf("RangeApplyKey high Home = (%v, %v, %v)", lo, hi, ch)
	}
	lo, hi, ch = slidercore.RangeApplyKey(50, 60, 0, 100, 10, 1, slidercore.KeyPageForward)
	if !ch || hi != 70 {
		t.Fatalf("RangeApplyKey high PageForward = (%v, %v, %v)", lo, hi, ch)
	}
	lo, hi, ch = slidercore.RangeApplyKey(50, 70, 0, 100, 10, 1, slidercore.KeyPageBack)
	if !ch || hi != 60 {
		t.Fatalf("RangeApplyKey high PageBack = (%v, %v, %v)", lo, hi, ch)
	}
	lo, hi, ch = slidercore.RangeApplyKey(50, 60, 0, 100, 10, 0, slidercore.KeyStepBack)
	if !ch || lo != 40 {
		t.Fatalf("RangeApplyKey low StepBack = (%v, %v, %v)", lo, hi, ch)
	}
	if _, _, ch := slidercore.RangeApplyKey(50, 60, 0, 100, 10, 2, slidercore.KeyStepBack); ch {
		t.Fatal("invalid knob should not change")
	}

	// Overlapping thumbs wait for first effective directional step (LTR and RTL).
	for _, rtl := range []bool{false, true} {
		var drag slidercore.RangeDrag
		if drag.Knob() != -1 {
			t.Fatalf("zero-value RangeDrag.Knob() = %d, want -1", drag.Knob())
		}
		// Width 220, inset 10 -> span 200. Overlap at 50 -> localX = 110.
		r1 := drag.Update(slidercore.RangeDragInput{
			Hit: 1, LocalX: 110, DragDX: 0, Width: 220, Inset: 10, RTL: rtl,
			Low: 50, High: 50, MinVal: 0, MaxVal: 100, Step: 10,
		})
		if r1.Applied || r1.Changed || r1.Low != 50 || r1.High != 50 {
			t.Fatalf("rtl=%v initial overlap press should stay pending: %+v", rtl, r1)
		}
		// Move toward lower value: LTR moves left (-25px), RTL moves right (+25px).
		targetX := float32(85)
		if rtl {
			targetX = 135
		}
		r2 := drag.Update(slidercore.RangeDragInput{
			Hit: 1, LocalX: targetX, DragDX: targetX - 110, Width: 220, Inset: 10, RTL: rtl,
			Low: 50, High: 50, MinVal: 0, MaxVal: 100, Step: 10,
		})
		if !r2.Applied || !r2.Changed || r2.ActiveKnob != 0 || r2.Low != 40 || r2.High != 50 {
			t.Fatalf("rtl=%v overlap pull toward min = %+v", rtl, r2)
		}

		// Second test: overlap pull toward high selects knob 1.
		drag.Reset()
		_ = drag.Update(slidercore.RangeDragInput{
			Hit: 0, LocalX: 110, DragDX: 0, Width: 220, Inset: 10, RTL: rtl,
			Low: 50, High: 50, MinVal: 0, MaxVal: 100, Step: 10,
		})
		highX := float32(135)
		if rtl {
			highX = 85
		}
		r3 := drag.Update(slidercore.RangeDragInput{
			Hit: 0, LocalX: highX, DragDX: highX - 110, Width: 220, Inset: 10, RTL: rtl,
			Low: 50, High: 50, MinVal: 0, MaxVal: 100, Step: 10,
		})
		if !r3.Applied || !r3.Changed || r3.ActiveKnob != 1 || r3.Low != 50 || r3.High != 60 {
			t.Fatalf("rtl=%v overlap pull toward max = %+v", rtl, r3)
		}
		drag.MarkKeyClaimed()
		if !drag.KeyClaimed() {
			t.Fatal("KeyClaimed should be true")
		}
		drag.Reset()
		if drag.KeyClaimed() || drag.Knob() != -1 {
			t.Fatal("Reset should clear state")
		}
	}

	// Single-frame track click.
	clickLow := slidercore.ClickTrack(30, 220, 10, false, 30, 80, 0, 100, 5)
	if !clickLow.Changed || clickLow.ActiveKnob != 0 || clickLow.Low != 10 {
		t.Fatalf("ClickTrack low = %+v", clickLow)
	}
	clickHigh := slidercore.ClickTrack(190, 220, 10, false, 30, 80, 0, 100, 5)
	if !clickHigh.Changed || clickHigh.ActiveKnob != 1 || clickHigh.High != 90 {
		t.Fatalf("ClickTrack high = %+v", clickHigh)
	}

	if slidercore.RangeKnobLabel("", 0) != "minimum" || slidercore.RangeKnobLabel("Price", 1) != "Price maximum" {
		t.Fatal("RangeKnobLabel mismatch")
	}
	if slidercore.RangeActiveThumb(0, true, 1, false, false) != 1 ||
		slidercore.RangeActiveThumb(1, false, -1, true, false) != 0 ||
		slidercore.RangeActiveThumb(0, false, -1, false, true) != 1 ||
		slidercore.RangeActiveThumb(1, false, -1, false, false) != 1 {
		t.Fatal("RangeActiveThumb mismatch")
	}
	if !slidercore.RangeLowOnTop(0, true, false, false) || !slidercore.RangeLowOnTop(1, false, false, true) || slidercore.RangeLowOnTop(1, true, false, false) {
		t.Fatal("RangeLowOnTop mismatch")
	}
}
