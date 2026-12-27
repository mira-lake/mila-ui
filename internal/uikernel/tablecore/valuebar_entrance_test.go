package tablecore

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

func TestValueBarScale(t *testing.T) {
	if got := ValueBarScale(5, nil); got != 0 {
		t.Fatalf("nil callback = %v, want 0", got)
	}
	if got := ValueBarScale(0, func(int) (float64, bool) { return 10, true }); got != 0 {
		t.Fatalf("n=0 = %v, want 0", got)
	}
	if got := ValueBarScale(-3, func(int) (float64, bool) { return 10, true }); got != 0 {
		t.Fatalf("n<0 = %v, want 0", got)
	}
	vals := []struct {
		v  float64
		ok bool
	}{
		{math.NaN(), true},
		{math.Inf(1), true},
		{math.Inf(-1), true},
		{-4, true},
		{0, true},
		{999, false},
		{18.5, true},
		{42.25, true},
		{10, true},
	}
	got := ValueBarScale(len(vals), func(i int) (float64, bool) { return vals[i].v, vals[i].ok })
	if got != 42.25 {
		t.Fatalf("ValueBarScale = %v, want 42.25", got)
	}
}

func TestResolveValueBarAndAnchorSymmetry(t *testing.T) {
	// Unknown inputs (explicit, NaN, ±Inf, negative).
	for _, in := range []ValueBarInput{
		{Value: 10, Scale: 100, Unknown: true},
		{Value: math.NaN(), Scale: 100},
		{Value: math.Inf(1), Scale: 100},
		{Value: math.Inf(-1), Scale: 100},
		{Value: -0.01, Scale: 100},
	} {
		p := ResolveValueBar(in)
		if !p.IsUnknown || p.IsZero || p.HasPositiveBar || p.TargetRatio != 0 || p.UnknownText != "—" {
			t.Fatalf("expected unknown plan for %+v, got %+v", in, p)
		}
	}

	// Custom UnknownText and measured zero (including -0.0).
	pZero := ResolveValueBar(ValueBarInput{Value: math.Copysign(0, -1), Scale: 100, UnknownText: "N/A"})
	if pZero.IsUnknown || !pZero.IsZero || pZero.HasPositiveBar || pZero.UnknownText != "N/A" {
		t.Fatalf("negative zero plan mismatch: %+v", pZero)
	}

	// Invalid scales drop bar while preserving non-unknown state.
	for _, scale := range []float64{0, -10, math.NaN(), math.Inf(1), math.Inf(-1)} {
		p := ResolveValueBar(ValueBarInput{Value: 50, Scale: scale})
		if p.IsUnknown || p.IsZero || p.HasPositiveBar || p.TargetRatio != 0 {
			t.Fatalf("invalid scale %v mismatch: %+v", scale, p)
		}
	}

	// Overflow clamps to 1; underflow preserves HasPositiveBar with TargetRatio == 0.
	pOver := ResolveValueBar(ValueBarInput{Value: 1e308, Scale: 1e-308})
	if !pOver.HasPositiveBar || pOver.TargetRatio != 1 {
		t.Fatalf("overflow ratio = %+v", pOver)
	}
	pUnder := ResolveValueBar(ValueBarInput{Value: 1e-300, Scale: 1e300})
	if !pUnder.HasPositiveBar || pUnder.TargetRatio != 0 {
		t.Fatalf("underflow ratio = %+v", pUnder)
	}

	// MinHeight normalization.
	for _, h := range []float32{0, -5, float32(math.NaN()), float32(math.Inf(1))} {
		if got := ResolveValueBar(ValueBarInput{MinHeight: h}).MinHeight; got != valueBarDefaultMinHeight {
			t.Fatalf("MinHeight(%v) = %v, want %v", h, got, valueBarDefaultMinHeight)
		}
	}
	if got := ResolveValueBar(ValueBarInput{MinHeight: 40}).MinHeight; got != 40 {
		t.Fatalf("MinHeight(40) = %v", got)
	}

	// AnchorEnd x RTL 4-way matrix.
	for _, tc := range []struct {
		anchorEnd, rtl, wantRight bool
	}{
		{true, false, true},
		{true, true, false},
		{false, false, false},
		{false, true, true},
	} {
		p := ResolveValueBar(ValueBarInput{AnchorEnd: tc.anchorEnd, RTL: tc.rtl})
		if p.AnchorRight != tc.wantRight {
			t.Fatalf("AnchorEnd=%v RTL=%v -> AnchorRight=%v, want %v", tc.anchorEnd, tc.rtl, p.AnchorRight, tc.wantRight)
		}
	}
}

func TestValueBarRatioStateTransitions(t *testing.T) {
	var nilState *ValueBarRatioState
	if op, target := nilState.Step(false, 0.5, 1, "k", false, true); op != ValueBarRatioJump || target != 0 {
		t.Fatalf("nil state no-bar = (%v, %v)", op, target)
	}
	if op, target := nilState.Step(true, 0.5, 1, "k", false, true); op != ValueBarRatioJump || target != 0.5 {
		t.Fatalf("nil state bar = (%v, %v)", op, target)
	}

	var s ValueBarRatioState
	// Mid-entrance pins channel to targetRatio.
	if op, target := s.Step(true, 0.6, 0.25, "v1", false, true); op != ValueBarRatioJump || target != 0.6 {
		t.Fatalf("mid-entrance = (%v, %v)", op, target)
	}
	// Settled positive -> positive update animates smoothly.
	if op, target := s.Step(true, 0.8, 1, "v1", false, true); op != ValueBarRatioAnimate || target != 0.8 {
		t.Fatalf("settled update = (%v, %v)", op, target)
	}
	// Instant or off-screen jumps directly.
	if op, target := s.Step(true, 0.4, 1, "v1", true, true); op != ValueBarRatioJump || target != 0.4 {
		t.Fatalf("instant update = (%v, %v)", op, target)
	}
	if op, target := s.Step(true, 0.5, 1, "v1", false, false); op != ValueBarRatioJump || target != 0.5 {
		t.Fatalf("off-screen update = (%v, %v)", op, target)
	}
	// New generation jumps.
	if op, target := s.Step(true, 0.7, 1, "v2", false, true); op != ValueBarRatioJump || target != 0.7 {
		t.Fatalf("new generation = (%v, %v)", op, target)
	}
	// Clearing to zero/unknown jumps to 0, and returning to positive jumps rather than animating from 0.
	if op, target := s.Step(false, 0.7, 1, "v2", false, true); op != ValueBarRatioJump || target != 0 {
		t.Fatalf("clear bar = (%v, %v)", op, target)
	}
	if op, target := s.Step(true, 0.9, 1, "v2", false, true); op != ValueBarRatioJump || target != 0.9 {
		t.Fatalf("restore after clear = (%v, %v)", op, target)
	}
}

func TestResolveValueBarRect(t *testing.T) {
	posEnd := ResolveValueBar(ValueBarInput{Value: 50, Scale: 100, AnchorEnd: true})
	posStart := ResolveValueBar(ValueBarInput{Value: 50, Scale: 100, AnchorEnd: false})
	zeroPlan := ResolveValueBar(ValueBarInput{Value: 0, Scale: 100})
	unkPlan := ResolveValueBar(ValueBarInput{Value: 50, Scale: 100, Unknown: true})

	bounds := Rect{X: 10, Y: 20, W: 200, H: 28}
	// Zero / unknown / invalid bounds / zero progress do not paint.
	for _, tc := range []struct {
		name      string
		b         Rect
		plan      ValueBarPlan
		ratio, ep float32
	}{
		{"zero", bounds, zeroPlan, 0.5, 1},
		{"unknown", bounds, unkPlan, 0.5, 1},
		{"nan-bounds", Rect{X: float32(math.NaN()), Y: 0, W: 100, H: 28}, posEnd, 0.5, 1},
		{"zero-w", Rect{X: 0, Y: 0, W: 0, H: 28}, posEnd, 0.5, 1},
		{"thin-h", Rect{X: 0, Y: 0, W: 100, H: 2}, posEnd, 0.5, 1},
		{"zero-progress", bounds, posEnd, 0.5, 0},
		{"nan-progress", bounds, posEnd, 0.5, float32(math.NaN())},
	} {
		if _, ok := ResolveValueBarRect(tc.b, tc.plan, tc.ratio, tc.ep, 6); ok {
			t.Fatalf("%s unexpectedly painted a bar", tc.name)
		}
	}

	// Normal right-anchored vs left-anchored bars (centered 16-DIP bar in 28-DIP lane).
	rEnd, ok := ResolveValueBarRect(bounds, posEnd, 0.5, 1, 6)
	if !ok || rEnd.Rect != (Rect{X: 110, Y: 26, W: 100, H: 16}) || rEnd.Radius != 6 {
		t.Fatalf("right-anchored bar = (%+v, %v)", rEnd, ok)
	}
	rStart, ok := ResolveValueBarRect(bounds, posStart, 0.5, 1, 6)
	if !ok || rStart.Rect != (Rect{X: 10, Y: 26, W: 100, H: 16}) || rStart.Radius != 6 {
		t.Fatalf("left-anchored bar = (%+v, %v)", rStart, ok)
	}
	// Short lane caps bar height to bounds.H - 2*insetY.
	rShort, ok := ResolveValueBarRect(Rect{X: 10, Y: 20, W: 100, H: 10}, posStart, 0.5, 1, 6)
	if !ok || rShort.Rect != (Rect{X: 10, Y: 21, W: 50, H: 8}) || rShort.Radius != 4 {
		t.Fatalf("short lane bar = (%+v, %v)", rShort, ok)
	}

	// Track trimming reserves breathing gap before readout and collapses cleanly when narrow.
	if tr, ok := ResolveValueBarTrack(Rect{X: 10, Y: 20, W: 100, H: 26}, 8, false); !ok || tr != (Rect{X: 10, Y: 20, W: 92, H: 26}) {
		t.Fatalf("LTR track = (%+v, %v)", tr, ok)
	}
	if tr, ok := ResolveValueBarTrack(Rect{X: 10, Y: 20, W: 100, H: 26}, 8, true); !ok || tr != (Rect{X: 18, Y: 20, W: 92, H: 26}) {
		t.Fatalf("RTL track = (%+v, %v)", tr, ok)
	}
	if _, ok := ResolveValueBarTrack(Rect{X: 10, Y: 20, W: 8, H: 26}, 8, false); ok {
		t.Fatal("track width equal to gap should collapse cleanly")
	}
	if _, ok := ResolveValueBarTrack(Rect{X: 10, Y: 20, W: 4, H: 26}, 8, true); ok {
		t.Fatal("track narrower than gap should collapse cleanly")
	}

	// Sliver minimum width on tiny/underflow ratio, radius clamped to barW/2.
	rSliver, ok := ResolveValueBarRect(bounds, posEnd, 0, 1, 8)
	if !ok || rSliver.Rect.W != 3 || rSliver.Radius != 1.5 {
		t.Fatalf("sliver bar = (%+v, %v)", rSliver, ok)
	}
	// Negative / NaN corner radius clamps to 0.
	if rNeg, ok := ResolveValueBarRect(bounds, posEnd, 0.5, 1, -4); !ok || rNeg.Radius != 0 {
		t.Fatalf("negative radius = (%+v, %v)", rNeg, ok)
	}
	if rNaN, ok := ResolveValueBarRect(bounds, posEnd, 0.5, 1, float32(math.NaN())); !ok || rNaN.Radius != 0 {
		t.Fatalf("NaN radius = (%+v, %v)", rNaN, ok)
	}
	// Float32 X+W overflow falls back to float64 safely; unrepresentable X returns false.
	overflowBounds := Rect{X: math.MaxFloat32 * 0.75, Y: 0, W: math.MaxFloat32 * 0.5, H: 28}
	if r, ok := ResolveValueBarRect(overflowBounds, posEnd, 0.8, 1, 4); !ok || !kernelbase.IsFinite32(r.Rect.X) {
		t.Fatalf("float64 fallback overflow bounds failed: (%+v, %v)", r, ok)
	}
	unrepBounds := Rect{X: math.MaxFloat32, Y: 0, W: math.MaxFloat32, H: 28}
	if _, ok := ResolveValueBarRect(unrepBounds, posEnd, 0.1, 1, 4); ok {
		t.Fatal("unrepresentable right-edge X should not paint")
	}
}

func TestValueBarEase(t *testing.T) {
	if got := ValueBarEase(float32(math.NaN())); got != 0 {
		t.Fatalf("NaN ease = %v", got)
	}
	if got := ValueBarEase(float32(math.Inf(-1))); got != 0 {
		t.Fatalf("-Inf ease = %v", got)
	}
	if got := ValueBarEase(float32(math.Inf(1))); got != 1 {
		t.Fatalf("+Inf ease = %v", got)
	}
	if got := ValueBarEase(-0.5); got != 0 {
		t.Fatalf("negative ease = %v", got)
	}
	if got := ValueBarEase(0); got != 0 {
		t.Fatalf("0 ease = %v", got)
	}
	if got := ValueBarEase(1); got != 1 {
		t.Fatalf("1 ease = %v", got)
	}
	if got := ValueBarEase(2); got != 1 {
		t.Fatalf(">1 ease = %v", got)
	}
	prev := float32(0)
	for i := 1; i <= 100; i++ {
		x := float32(i) / 100
		y := ValueBarEase(x)
		if y < prev || y > 1 {
			t.Fatalf("non-monotonic ease at x=%v: prev=%v cur=%v", x, prev, y)
		}
		// Ease-out (0.22, 1, 0.36, 1) rises faster than linear for all x in (0, 1).
		if i < 100 && y <= x {
			t.Fatalf("expected ease-out y > x at x=%v, got %v", x, y)
		}
		prev = y
	}
}

func TestSampleEntranceLifecycleAndNonMonotonicClock(t *testing.T) {
	const (
		testDur     = 2100 * time.Millisecond
		testStagger = 200 * time.Millisecond
	)
	// Zero time.Time is a valid origin (not misclassified as settled).
	var clock EntranceClock
	var cell EntranceCellState
	t0 := time.Time{}
	p, delay := SampleEntrance(&clock, true, &cell, t0, EntranceSampleInput{
		RowIndex: 2, EntranceKey: "k1", Duration: testDur, Stagger: testStagger,
	})
	if p != 0 || delay != 400*time.Millisecond {
		t.Fatalf("zero-time origin: p=%v delay=%v, want (0, 400ms)", p, delay)
	}
	// Advance past stagger into active animation.
	pMid, delay := SampleEntrance(&clock, true, &cell, t0.Add(1000*time.Millisecond), EntranceSampleInput{
		RowIndex: 2, EntranceKey: "k1", Duration: testDur, Stagger: testStagger,
	})
	if !(pMid > 0 && pMid < 1) || delay != 0 {
		t.Fatalf("mid-animation: p=%v delay=%v", pMid, delay)
	}
	// Non-monotonic backward clock jump must never rewind cell progress.
	pBack, delay := SampleEntrance(&clock, true, &cell, t0.Add(100*time.Millisecond), EntranceSampleInput{
		RowIndex: 2, EntranceKey: "k1", Duration: testDur, Stagger: testStagger,
	})
	if delay != 0 {
		t.Errorf("active cell resumed stagger for %v", delay)
	}
	if pBack != pMid {
		t.Fatalf("backward clock jump rewound progress: %v -> %v", pMid, pBack)
	}
	// Advancing past stagger + duration settles to (1, 0).
	pDone, delay := SampleEntrance(&clock, true, &cell, t0.Add(4*time.Second), EntranceSampleInput{
		RowIndex: 2, EntranceKey: "k1", Duration: testDur, Stagger: testStagger,
	})
	if pDone != 1 || delay != 0 {
		t.Fatalf("settled sample = (%v, %v), want (1, 0)", pDone, delay)
	}
	// Re-sampling settled cell returns (1, 0) immediately without needing clock.
	pAgain, delay := SampleEntrance(nil, true, &cell, t0, EntranceSampleInput{
		RowIndex: 2, EntranceKey: "k1", Duration: testDur, Stagger: testStagger,
	})
	if pAgain != 1 || delay != 0 {
		t.Fatalf("already settled cell = (%v, %v)", pAgain, delay)
	}

	// Shared clock: first reduced host initializes origin without snapping peers.
	var sharedClock EntranceClock
	var c0, c1 EntranceCellState
	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	if p, d := SampleEntrance(&sharedClock, true, &c0, base, EntranceSampleInput{
		EntranceKey: "open", Duration: testDur, ReduceMotion: true,
	}); p != 1 || d != 0 {
		t.Fatalf("first reduced host = (%v, %v)", p, d)
	}
	if p, d := SampleEntrance(&sharedClock, true, &c1, base.Add(200*time.Millisecond), EntranceSampleInput{
		EntranceKey: "open", Duration: testDur, Stagger: 0,
	}); !(p > 0 && p < 1) || d != 0 {
		t.Fatalf("sibling joining shared clock = (%v, %v)", p, d)
	}

	// Unshared cell-local clock: local ReduceMotion settles its own clock immediately.
	var localClock EntranceClock
	var lc EntranceCellState
	if p, _ := SampleEntrance(&localClock, false, &lc, base, EntranceSampleInput{
		EntranceKey: "open", Duration: testDur, ReduceMotion: true,
	}); p != 1 || !localClock["open"].settled {
		t.Fatalf("unshared reduced host did not settle clock: p=%v settled=%v", p, localClock["open"].settled)
	}

	// WindowInstant settles shared clock even when called on a previously settled cell.
	if p, _ := SampleEntrance(&sharedClock, true, &c0, base.Add(300*time.Millisecond), EntranceSampleInput{
		EntranceKey: "open", Duration: testDur, WindowInstant: true,
	}); p != 1 || !sharedClock["open"].settled {
		t.Fatalf("WindowInstant did not settle shared clock: p=%v settled=%v", p, sharedClock["open"].settled)
	}

	// Nonpositive Duration settles immediately once stagger elapses.
	var instantClock EntranceClock
	var ic EntranceCellState
	if p, d := SampleEntrance(&instantClock, true, &ic, base, EntranceSampleInput{
		RowIndex: 1, EntranceKey: "zero-dur", Duration: 0, Stagger: 100 * time.Millisecond,
	}); p != 0 || d != 100*time.Millisecond {
		t.Fatalf("zero-duration during stagger = (%v, %v)", p, d)
	}
	if p, d := SampleEntrance(&instantClock, true, &ic, base.Add(100*time.Millisecond), EntranceSampleInput{
		RowIndex: 1, EntranceKey: "zero-dur", Duration: 0, Stagger: 100 * time.Millisecond,
	}); p != 1 || d != 0 {
		t.Fatalf("zero-duration after stagger = (%v, %v), want (1, 0)", p, d)
	}

	// Nil clock snaps to 1.
	if p, d := SampleEntrance(nil, false, nil, base, EntranceSampleInput{EntranceKey: "x", Duration: testDur}); p != 1 || d != 0 {
		t.Fatalf("nil clock = (%v, %v)", p, d)
	}

	// Row stagger capping, nonpositive stagger, and extreme overflow protection.
	if del := valueBarEntranceDelay(10, 50*time.Millisecond); del != 400*time.Millisecond {
		t.Fatalf("capped row stagger = %v, want 400ms", del)
	}
	if del := valueBarEntranceDelay(5, -1); del != 0 {
		t.Fatalf("negative stagger = %v, want 0", del)
	}
	if del := valueBarEntranceDelay(-2, 50*time.Millisecond); del != 0 {
		t.Fatalf("negative row index stagger = %v, want 0", del)
	}
	if del := valueBarEntranceDelay(2, time.Duration(math.MaxInt64)); del != time.Duration(math.MaxInt64) {
		t.Fatalf("extreme stagger overflow guard = %v", del)
	}
}

func TestFormatValueBarEntranceTextAndTemplates(t *testing.T) {
	// Invalid values fall back verbatim.
	for _, v := range []float64{-1, math.NaN(), math.Inf(1)} {
		if got, anim := FormatValueBarEntranceText("10.0", v, 0.5, nil); got != "10.0" || anim {
			t.Fatalf("invalid value %v -> (%q, %v)", v, got, anim)
		}
	}
	// Custom FormatValue always animates with clamped progress.
	got, anim := FormatValueBarEntranceText("12.3%", 0.123, 0.5, func(v float64) string {
		return fmt.Sprintf("%.1f%%", v*100)
	})
	if !anim || got != "6.2%" {
		t.Fatalf("custom FormatValue = (%q, %v)", got, anim)
	}
	// Non-finite progress clamps to 0 cleanly (never produces "-0.0").
	got, anim = FormatValueBarEntranceText("10.0", 10, float32(math.NaN()), nil)
	if !anim || got != "0.0" {
		t.Fatalf("NaN progress = (%q, %v), want (0.0, true)", got, anim)
	}

	// Valid templates.
	valid := []struct {
		text  string
		value float64
		p     float32
		want  string
	}{
		{"42", 42, 0.5, "21"},
		{"¥1,234.50 元", 1234.50, 0, "¥0.00 元"},
		{"$1,234,567.89 USD", 1234567.89, 1, "$1,234,567.89 USD"},
		{"约 12.3 小时", 12.3, 0, "约 0.0 小时"},
		{"12.3", 12.349, 0, "0.0"},
	}
	for _, tc := range valid {
		got, anim := FormatValueBarEntranceText(tc.text, tc.value, tc.p, nil)
		if !anim || got != tc.want {
			t.Fatalf("valid %q (p=%v) = (%q, %v), want (%q, true)", tc.text, tc.p, got, anim, tc.want)
		}
	}

	// Rejected ambiguous templates.
	rejected := []struct {
		text  string
		value float64
	}{
		{"", 1},
		{"no digits", 1},
		{"-12.3", 12.3},
		{"+12.3", 12.3},
		{".5", 0.5},
		{",5", 5},
		{"12.", 12},
		{"12,", 12},
		{"1.2e5", 1.2e5},
		{"1.2E-3", 1.2e-3},
		{"12:30", 12},
		{"12 of 30", 12},
		{"12.3%", 0.123},
		{"12,3 h", 12.3},
		{"0012.3", 12.3},
		{"1.0000000000", 1.0},
		{"12.3,456", 12.3456},
		{"1234,567", 1234567},
		{"1,23,456", 123456},
		{"01,234", 1234},
		{"12.3", 12.351},
		{"1," + strings.Repeat("000,", 105) + "000", 1e300}, // >309 integer digits
		{"1" + strings.Repeat("0", 310), 1e300},             // >309 ungrouped integer digits
	}
	for _, tc := range rejected {
		if got, anim := FormatValueBarEntranceText(tc.text, tc.value, 0.5, nil); anim || got != tc.text {
			t.Fatalf("ambiguous %q (v=%v) unexpectedly animated: (%q, %v)", tc.text, tc.value, got, anim)
		}
	}

	// Guard malformed numberTemplateSpec in format().
	bad := numberTemplateSpec{start: -1, end: 2}
	if got := bad.format("abc", 1); got != "abc" {
		t.Fatalf("malformed spec = %q", got)
	}
	clamped := numberTemplateSpec{start: 0, end: 1, decimals: -2}
	if got := clamped.format("1", math.NaN()); got != "0" {
		t.Fatalf("clamped negative decimals = %q", got)
	}
	highDec := numberTemplateSpec{start: 0, end: 1, decimals: 99}
	if got := highDec.format("1", 1); got != "1.000000000" {
		t.Fatalf("clamped excessive decimals = %q", got)
	}

	// Scale projection preserves numeric template formatting (including zero rows) and rejects ambiguous/extreme scales.
	if got, ok := FormatValueBarScaleText("4.2", 4.2, 142.6); !ok || got != "142.6" {
		t.Fatalf("scale projection 4.2->142.6 = (%q, %v)", got, ok)
	}
	if got, ok := FormatValueBarScaleText("0.0", 0, 142.6); !ok || got != "142.6" {
		t.Fatalf("scale projection 0.0->142.6 = (%q, %v)", got, ok)
	}
	if got, ok := FormatValueBarScaleText("$0.65", 0.65, 64.20); !ok || got != "$64.20" {
		t.Fatalf("scale projection $0.65->$64.20 = (%q, %v)", got, ok)
	}
	if _, ok := FormatValueBarScaleText("142.6", 142.6, 142.6); ok {
		t.Fatal("scale projection should skip when scale <= value")
	}
	if _, ok := FormatValueBarScaleText("12.3%", 0.123, 1.0); ok {
		t.Fatal("scale projection should reject rescaled percentage templates")
	}
	if _, ok := FormatValueBarScaleText("1.0", 1.0, 1e300); ok {
		t.Fatal("scale projection should reject extreme scale >= 1e15")
	}
}

func TestSampleEntranceSiblingReplayDoesNotStallPeer(t *testing.T) {
	const dur = time.Second
	base := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

	var sharedClock, controlClock EntranceClock
	var cellA, cellB, controlA EntranceCellState

	inA := EntranceSampleInput{EntranceKey: "A", Duration: dur}
	inB := EntranceSampleInput{EntranceKey: "B", Duration: dur}

	// Start A and controlA together at t=0.
	pA0, _ := SampleEntrance(&sharedClock, true, &cellA, base, inA)
	pCtrl0, _ := SampleEntrance(&controlClock, true, &controlA, base, inA)
	if pA0 != pCtrl0 {
		t.Fatalf("t=0 mismatch: A=%v ctrl=%v", pA0, pCtrl0)
	}

	// Sample at 300ms, then sibling B replays with key B.
	pA300, _ := SampleEntrance(&sharedClock, true, &cellA, base.Add(300*time.Millisecond), inA)
	pCtrl300, _ := SampleEntrance(&controlClock, true, &controlA, base.Add(300*time.Millisecond), inA)
	if pA300 != pCtrl300 {
		t.Fatalf("t=300ms mismatch: A=%v ctrl=%v", pA300, pCtrl300)
	}
	pB300, _ := SampleEntrance(&sharedClock, true, &cellB, base.Add(300*time.Millisecond), inB)
	if pB300 != 0 {
		t.Fatalf("B fresh replay = %v, want 0", pB300)
	}

	// At 500ms, A must advance identically to controlA rather than stalling at pA300.
	pA500, _ := SampleEntrance(&sharedClock, true, &cellA, base.Add(500*time.Millisecond), inA)
	pCtrl500, _ := SampleEntrance(&controlClock, true, &controlA, base.Add(500*time.Millisecond), inA)
	if pA500 != pCtrl500 || pA500 <= pA300 {
		t.Fatalf("t=500ms stalled: A=%v ctrl=%v (was %v)", pA500, pCtrl500, pA300)
	}

	// At 1000ms, A finishes on its original schedule.
	pA1000, _ := SampleEntrance(&sharedClock, true, &cellA, base.Add(time.Second), inA)
	if pA1000 != 1 {
		t.Fatalf("t=1000ms did not finish: A=%v, want 1", pA1000)
	}
	// B is at 700ms elapsed of its 1s duration.
	pB1000, _ := SampleEntrance(&sharedClock, true, &cellB, base.Add(time.Second), inB)
	if !(pB1000 > 0 && pB1000 < 1) {
		t.Fatalf("B at 700ms = %v, want in (0, 1)", pB1000)
	}

	// WindowInstant still settles globally across active cells.
	var cellC EntranceCellState
	_, _ = SampleEntrance(&sharedClock, true, &cellC, base.Add(time.Second), EntranceSampleInput{
		EntranceKey: "B", Duration: dur, WindowInstant: true,
	})
	if pBInst, d := SampleEntrance(&sharedClock, true, &cellB, base.Add(1100*time.Millisecond), inB); pBInst != 1 || d != 0 {
		t.Fatalf("WindowInstant did not settle peer B: p=%v d=%v", pBInst, d)
	}
}

func TestNumberTemplateToleranceAndSignBoundaries(t *testing.T) {
	rejected := []struct {
		text  string
		value float64
	}{
		{"999999999100", 1e12},
		{"999999999999", 1e12},
		{"1.000000001", 1.0},
		{"12.3", 12.351},
		{"−1000000000000", 1e12},
		{"1000000000000-", 1e12},
		{"12.3−", 12.3},
		{"12.3+", 12.3},
		{"－12.3", 12.3},
		{"＋12.3", 12.3},
		{"±12.3", 12.3},
		{"-$12.3", 12.3},
		{"−$12.3", 12.3},
	}
	for _, tc := range rejected {
		if got, anim := FormatValueBarEntranceText(tc.text, tc.value, 0.5, nil); anim || got != tc.text {
			t.Fatalf("rejected template %q (v=%g) animated as (%q, %v)", tc.text, tc.value, got, anim)
		}
	}

	accepted := []struct {
		text  string
		value float64
		p     float32
		want  string
	}{
		{"1000000000000", 1e12, 0.5, "500000000000"},
		{"1.000000000", 1.0, 0.5, "0.500000000"},
		{"12.3", 12.349, 0.5, "6.2"},
		{"$12.30", 12.3, 0.5, "$6.15"},
		{"¥1,234.50 元", 1234.5, 0.5, "¥617.25 元"},
	}
	for _, tc := range accepted {
		if got, anim := FormatValueBarEntranceText(tc.text, tc.value, tc.p, nil); !anim || got != tc.want {
			t.Fatalf("accepted template %q (v=%g) = (%q, %v), want (%q, true)", tc.text, tc.value, got, anim, tc.want)
		}
	}
}

func BenchmarkValueBarNumberTemplateFormat(b *testing.B) {
	const text = "1,234.50 h"
	const val = 1234.50
	b.Run("reparse_per_frame", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = FormatValueBarEntranceText(text, val, 0.5, nil)
		}
	})
	b.Run("cached_template", func(b *testing.B) {
		tpl, ok := ParseValueBarNumberTemplate(text, val)
		if !ok {
			b.Fatal("template rejected")
		}
		b.ReportAllocs()
		for b.Loop() {
			_ = tpl.Format(text, val, 0.5)
		}
	})
}

func TestEntranceRemountWithMixedKeys(t *testing.T) {
	var clock EntranceClock
	now := time.Time{}
	for _, key := range []string{"", "dataset"} {
		in := EntranceSampleInput{EntranceKey: key, Duration: time.Second}
		var cell EntranceCellState
		SampleEntrance(&clock, true, &cell, now, in)
		SampleEntrance(&clock, true, &cell, now.Add(time.Second), in)
	}
	for _, key := range []string{"", "dataset"} {
		in := EntranceSampleInput{EntranceKey: key, Duration: time.Second}
		if p, d := SampleEntrance(&clock, true, &EntranceCellState{}, now.Add(2*time.Second), in); p != 1 || d != 0 {
			t.Errorf("remounted %q at (%v,%v)", key, p, d)
		}
	}
}

func TestEntranceAtStaggerBoundaryNeverWaitsAgain(t *testing.T) {
	var clock EntranceClock
	var cell EntranceCellState
	in := EntranceSampleInput{RowIndex: 1, Duration: time.Second, Stagger: time.Second}
	now := time.Time{}
	SampleEntrance(&clock, true, &cell, now, in)
	SampleEntrance(&clock, true, &cell, now.Add(time.Second), in)
	if _, d := SampleEntrance(&clock, true, &cell, now, in); d != 0 {
		t.Errorf("resumed stagger for %v", d)
	}
}

func TestNumberTemplateRejectsAmbiguousReadouts(t *testing.T) {
	for text, value := range map[string]float64{
		"12 / ３０": 12, "１２3": 3, "٣ / 12": 12, "12۴": 12, "2.01": 2.005,
		"9007199254740993": 9007199254740992, "9,007,199,254,740,993": 9007199254740992,
	} {
		if got, ok := FormatValueBarEntranceText(text, value, .5, nil); ok || got != text {
			t.Errorf("%q became %q", text, got)
		}
	}
}

func TestNumberTemplateReuse(t *testing.T) {
	var zero NumberTemplate
	if got := zero.Format("12", 12, .5); got != "12" {
		t.Errorf("zero template returned %q", got)
	}
	tpl, _ := ParseValueBarNumberTemplate("12", 12)
	if got := tpl.Format("元", 12, .5); got != "元" {
		t.Errorf("stale template returned %q", got)
	}
	for _, text := range []string{"$12 USD", "$12,000 USD"} {
		v := 12.
		if strings.Contains(text, ",") {
			v = 12000
		}
		tpl, _ := ParseValueBarNumberTemplate(text, v)
		prev := tpl.Format(text, v, .5)
		if n := testing.AllocsPerRun(100, func() {
			if got := tpl.Format(text, v, .500001); got != prev {
				t.Fatalf("rounded readout changed to %q", got)
			}
		}); n != 0 {
			t.Errorf("repeated %q allocated %g times", prev, n)
		}
	}
}

func TestOversizedReadout(t *testing.T) {
	for _, text := range []string{strings.Repeat("9", 1<<20), strings.Repeat("x", 1<<16) + "12"} {
		if n := testing.AllocsPerRun(3, func() {
			if _, ok := ParseValueBarNumberTemplate(text, 12); ok {
				t.Fatal("oversized text animated")
			}
		}); n != 0 {
			t.Errorf("rejection allocated %g times", n)
		}
	}
}

func BenchmarkReadout(b *testing.B) {
	for name, text := range map[string]string{"digits": strings.Repeat("9", 1<<20), "prefix": strings.Repeat("x", 1<<16) + "12", "grouped": "$12,000 USD"} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			if name == "digits" {
				for b.Loop() {
					_, _ = ParseValueBarNumberTemplate(text, 12)
				}
				return
			}
			v := 12.
			if name == "grouped" {
				v = 12000
			}
			tpl, _ := ParseValueBarNumberTemplate(text, v)
			for b.Loop() {
				_ = tpl.Format(text, v, .5)
			}
		})
	}
}
