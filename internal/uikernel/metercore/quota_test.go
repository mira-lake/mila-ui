package metercore

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestComplementaryQuotaText(t *testing.T) {
	for _, tc := range []struct {
		rem        float64
		left, used string
	}{
		{0, "0%", "100%"},
		{.05, "0%", "100%"},
		{.15, "0.2%", "99.8%"},
		{10.25, "10.2%", "89.8%"},
		{10.75, "10.8%", "89.2%"},
		{100, "100%", "0%"},
	} {
		for _, mode := range []DisplayMode{DisplayUsed, DisplayRemaining} {
			p := ProjectWindow(WindowInput{Remaining: tc.rem, ValueText: "host"}, 0, 0, mode)
			want := tc.used
			if mode == DisplayRemaining {
				want = tc.left
			}
			if p.ValueText != "host" || p.Remaining != tc.rem || p.Used != 100-tc.rem || p.ActivePercentText != want || p.UsedPercentText != tc.used || p.RemainingPercentText != tc.left {
				t.Errorf("remaining=%v mode=%v: %+v", tc.rem, mode, p)
			}
		}
	}
	elapsed := 30.0
	for _, w := range []WindowInput{{Unknown: true}, {Remaining: math.NaN()}} {
		w.Elapsed = &elapsed
		w.ValueText = "host"
		p := ProjectWindow(w, 0, 0, DisplayUsed)
		if p.Used != 0 || p.Tier != HealthUnknown || !p.HasElapsed || p.ValueText != "host" {
			t.Errorf("unknown: %+v", p)
		}
	}
}

func TestQuotaHalfEvenMatchesMeterLabel(t *testing.T) {
	for _, tc := range []struct {
		remaining float64
		label     string
	}{
		{.05, "0.0%"},
		{.15, "0.2%"},
		{10.25, "10.2%"},
		{10.75, "10.8%"},
		{27.24999, "27.2%"},
		{27.25, "27.2%"},
		{27.25001, "27.3%"},
		{50.75, "50.8%"},
	} {
		p := ProjectWindow(WindowInput{Remaining: tc.remaining}, 0, 0, DisplayRemaining)
		ratio, known := CapacityRatio(p.BarValue, 100, false)
		label := FormatCapacityBarLabel("", ratio, known, "", false)
		if label != tc.label || p.ValueText != strings.Replace(tc.label, ".0%", "%", 1) {
			t.Errorf("remaining %g: row %q and meter %q, want %q", tc.remaining, p.ValueText, label, tc.label)
		}
	}

	// Verify all 1000 decimal half-tenth values (0.05..99.95) agree across both
	// DisplayRemaining and DisplayUsed modes.
	for i := range 1000 {
		rem, err := strconv.ParseFloat(fmt.Sprintf("%d.%d5", i/10, i%10), 64)
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []DisplayMode{DisplayRemaining, DisplayUsed} {
			p := ProjectWindow(WindowInput{Remaining: rem}, 0, 0, mode)
			ratio, known := CapacityRatio(p.BarValue, 100, false)
			label := FormatCapacityBarLabel("", ratio, known, "", false)
			compact := strings.Replace(label, ".0%", "%", 1)
			if p.ValueText != compact {
				t.Fatalf("remaining=%v mode=%v: row %q mismatches meter label %q (barValue=%.17g)", rem, mode, p.ValueText, label, p.BarValue)
			}
		}
	}
}

func TestBottomAlignRangeAndPositionChange(t *testing.T) {
	var s BottomAlignState
	s.Step(100, 5, 0, 120)
	s.Step(100, 5, 120, 120)
	if a := s.Step(100, 6, 50, 160); a.ShouldScroll || s.WasAtBottom {
		t.Errorf("overrode upward scroll: %+v", a)
	}
	s.Step(100, 3, 50, 50)
	if a := s.Step(100, 4, 50, 90); !a.ShouldScroll || a.ScrollToY != 90 {
		t.Errorf("lost bottom: %+v", a)
	}
}

func TestTinyPopoverWithinViewport(t *testing.T) {
	for _, size := range []float32{1, 12, 24, 25, 160} {
		l := ComputePopoverLayout(size, size, Rect{}, Rect{X: size/2 - 4, Y: size/2 - 4, W: 8, H: 8}, 316, 400, false)
		if l.UseAnchored || l.AbsLeft < 0 || l.AbsTop < 0 || l.AbsLeft+l.EffWidth > size || l.AbsTop+l.EffMaxHeight > size {
			t.Errorf("size=%g: %+v", size, l)
		}
	}
}

func TestRailRefreshRechecksOwnershipAfterDelay(t *testing.T) {
	key := RailSource{Present: true}
	now := time.Unix(1, 0)
	s := RailSelection{BoundID: "a", OpenKey: key, PendingRefresh: RailRefresh{Key: key, At: now}}
	act, wait := s.StepPendingRefresh("a", now, true)
	if act != RefreshActionWait || wait <= 0 {
		t.Fatal("missing deferred turn")
	}
	if act, _ := s.StepPendingRefresh("b", now.Add(wait), true); act != RefreshActionNone || s.PendingRefresh.Key.Present {
		t.Fatal("stale refresh")
	}
}

func TestRailBuffersReleaseIDs(t *testing.T) {
	keys, seen := ResolveOccurrenceKeys(nil, nil, []string{"a", "b"})
	rows, reserved := ResolveRailPools(nil, nil, []RailPoolInput{{ID: "a"}, {ID: "b"}})
	ResolveOccurrenceKeys(keys, seen, []string{"x"})
	ResolveRailPools(rows, reserved, nil)
	if keys[1] != (OccurrenceKey{}) || rows[0] != (ResolvedRailPool{}) || rows[1] != (ResolvedRailPool{}) {
		t.Error("old IDs retained")
	}
}

func TestRippleSettlesContinuously(t *testing.T) {
	const duration = 720 * time.Millisecond
	var s RippleState
	now := time.Unix(1, 0)
	s.Settle(.5, 0, false)
	s.Step(now, duration, .5, 0, true, false)
	var before, after [WaveSampleCount][2]float32
	sample := func(elapsed time.Duration, out *[WaveSampleCount][2]float32) {
		phase, energy, active := s.Step(now.Add(elapsed), duration, .5, 0, true, false)
		if active != (elapsed < duration) {
			t.Fatalf("elapsed %v active=%v", elapsed, active)
		}
		SampleWave(out, Rect{W: 60, H: 60}, .5, RestingWavePhase+phase, WaveAmplitude(30, .5, energy))
	}
	sample(duration-16*time.Millisecond, &before)
	sample(duration, &after)
	for i := range before {
		if math.Abs(float64(before[i][1]-after[i][1])) > .02 {
			t.Fatalf("sample %d jumped %v to %v", i, before[i], after[i])
		}
	}
}

func TestHiddenRippleDoesNotStart(t *testing.T) {
	now := time.Unix(1, 0)
	for _, level := range []float32{0, .001, .985, .987, 1} {
		var s RippleState
		s.Settle(level, .4, false)
		if _, _, active := s.Step(now, time.Second, level, .4, true, false); active {
			t.Errorf("hover %v", level)
		}
		if _, _, active := s.Step(now, time.Second, level, .5, true, false); active {
			t.Errorf("secondary change %v", level)
		}
	}
	var s RippleState
	s.Settle(0, .4, false)
	if _, _, active := s.Step(now, time.Second, 0, .5, false, true); active {
		t.Error("unknown requested frame")
	}
	if _, _, active := s.Step(now, time.Second, .5, .5, false, false); !active {
		t.Error("no ripple after recovery")
	}
	if _, _, active := s.Step(now, time.Second, 1, .5, false, false); !active {
		t.Error("lost transition to full")
	}
	if _, _, active := s.Step(now, time.Second, 0, .5, false, true); active || !s.RippleStart.IsZero() {
		t.Error("unknown failed to settle")
	}
}

func TestContextPercentUnderflow(t *testing.T) {
	for v, want := range map[float64]string{0: "0.0%", math.SmallestNonzeroFloat64: "<0.1%", .05: "0.1%"} {
		if got := FormatContextPercent(Amount{Known: true, Amount: v}, Amount{Known: true, Amount: 100}); got != want {
			t.Errorf("amount=%g got %s want %s", v, got, want)
		}
	}
}

func TestBadgePrefix(t *testing.T) {
	for input, want := range map[string]string{" 甲乙 ": "甲乙", "a b": "a ", "\xffa": "\xffa", "\xffab": "�a"} {
		if got := ShortBadgeText(input); got != want {
			t.Errorf("%q got %q want %q", input, got, want)
		}
	}
}

func TestBottomAlignAccumulatesSmallRangeChanges(t *testing.T) {
	var s BottomAlignState
	y := s.Step(400, 5, 0, 120).ScrollToY
	for frame := 1; frame <= 6; frame++ {
		bottom := 120 + float32(frame)*0.4
		action := s.Step(400, 5, y, bottom)
		if action.ShouldScroll {
			y = action.ScrollToY
		}
		if !s.WasAtBottom || y > bottom || bottom-y > 0.5 {
			t.Fatalf("frame %d: offset %g, bottom %g, state %+v", frame, y, bottom, s)
		}
	}
}
