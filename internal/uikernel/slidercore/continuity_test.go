package slidercore

import (
	"math"
	"testing"
	"time"
)

func TestBubbleAccumulatedVelocity(t *testing.T) {
	for _, tc := range []struct {
		dt time.Duration
		dx float32
	}{{16 * time.Millisecond, 1.92}, {8 * time.Millisecond, 1.6}, {4 * time.Millisecond, 3.2}} {
		var b BubbleTracker
		now := time.Unix(1000, 0)
		b.SampleTiltTarget(now, true, false, 0, 0)
		if angle, s := b.SampleTiltTarget(now.Add(tc.dt), true, false, 0, tc.dx); angle != 0 || s != BubbleScheduleNone {
			t.Errorf("first sample at %v: %g, %v", tc.dt, angle, s)
		}
		if angle, _ := b.SampleTiltTarget(now.Add(2*tc.dt), true, false, 0, 2*tc.dx); angle >= 0 {
			t.Errorf("second sample at %v: tilt = %g", tc.dt, angle)
		}
		if angle, s := b.SampleTiltTarget(now.Add(time.Second), true, false, 0, 2*tc.dx); angle != 0 || s != BubbleScheduleNone {
			t.Errorf("idle at %v: %g, %v", tc.dt, angle, s)
		}
	}
}

func TestScaleGridAndFormatting(t *testing.T) {
	if _, ok := ParseNumber("25.00000005", 0, 100, 5); ok {
		t.Error("accepted fractional deviation")
	}
	if _, ok := ParseNumber("100000001", 0, 1e9, 1e8); ok {
		t.Error("accepted integer deviation")
	}
	if ValidateScale(0, 100000001, 1e8) == ScaleOK || TickCount(0, 100000001, 1e8) != 0 {
		t.Error("accepted uneven scale")
	}
	if ValidateScale(0, 1, 1.0/49) != ScaleOK {
		t.Error("rejected rounded reciprocal")
	}
	if got := FormatNumber(math.Copysign(0, -1)); got != "0" {
		t.Errorf("negative zero = %q", got)
	}
	if ValidateMark(math.Inf(1), 0, math.Inf(1)) {
		t.Error("accepted infinite mark")
	}
	if got, want := FormatBubbleValue(1.0/3, 0, 1e-4, math.Inf(1), nil), FormatBubbleValue(1.0/3, 0, 1e-4, 0, nil); got != want {
		t.Errorf("infinite step: got %q, want %q", got, want)
	}
}

func TestOverlapDragDegenerateAndHugeSpans(t *testing.T) {
	for _, tc := range []struct {
		start, minVal, maxVal float64
		width, dx             float32
		want                  float64
	}{{50, 0, 100, 10, 3, 50}, {-1e308, -1e308, 1e308, 220, 180, 8e307}} {
		var d RangeDrag
		in := RangeDragInput{Low: tc.start, High: tc.start, MinVal: tc.minVal, MaxVal: tc.maxVal, Width: tc.width, Inset: 10, Hit: 0}
		d.Update(in)
		in.DragDX = tc.dx
		got := d.Update(in)
		if got.Low != tc.start || math.Abs(got.High/tc.want-1) > 1e-12 {
			t.Errorf("width %g: got %+v, want [%g,%g]", tc.width, got, tc.start, tc.want)
		}
	}
}

func TestReasoningSlowFrames(t *testing.T) {
	var s ReasoningStream
	now := time.Unix(1000, 0)
	s.Advance(now, true, 0)
	s.Advance(now.Add(250*time.Millisecond), true, 0)
	s.Advance(now.Add(time.Second), true, 0)
	if s.phase != 0.5 {
		t.Errorf("phase = %v, want 0.5", s.phase)
	}
}

func TestPixelPauseAndClockRollback(t *testing.T) {
	now := time.Unix(1000, 0)
	r := Rect{W: 200, H: 24}
	var f BasicPixelField
	prepare := func(at time.Time, maxed bool) {
		f.Prepare(at, true, maxed, false, false, false, 0, 0, BasicPixelPrepareOptions{})
	}
	prepare(now, false)
	prepare(now, true)
	if got := f.Step(now, r, r, 0, true); !got.Draw || got.Fade != 1 || got.RequestFrame {
		t.Errorf("paused peak = %+v", got)
	}
	f.Reset()
	prepare(now, true)
	f.Step(now, r, r, 0, false)
	prepare(now.Add(time.Second), false)
	if got := f.Step(now.Add(-time.Second), r, r, 0, false); got.RequestFrame || got.Draw {
		t.Errorf("rolled back exit = %+v", got)
	}
	f.Reset()
	prepare(now, false)
	prepare(now, true)
	first := f.Step(now, r, r, 0, false)
	if got := f.Step(now.Add(-time.Second), r, r, 0, false); got.Fade != first.Fade {
		t.Errorf("rollback advanced fade from %g to %g", first.Fade, got.Fade)
	}
}

func TestElasticCoalescedTrackJump(t *testing.T) {
	var w ElasticWake
	now := time.Unix(1000, 0)
	w.Prepare(now, 50, false, false, false, false, false, .9)
	w.Advance(now, 50, 0, 400, 8, 2, 360, false, false)
	w.Prepare(now, 50, false, true, true, false, false, .1)
	w.Prepare(now, 50, false, true, true, false, false, .1025)
	w.Advance(now, 50, 0, 400, 8, 2, 41, false, false)
	if w.Lit(25) != 0 || w.Wake(25) != 0 {
		t.Errorf("distant tick retained light %g or wake %g", w.Lit(25), w.Wake(25))
	}
}

func TestGridIndexDivisionRounding(t *testing.T) {
	for _, tc := range []struct{ end, step float64 }{{7, 7.0 / 12000}, {1e-11, 1e-15}} {
		if ValidateScale(0, tc.end, tc.step) != ScaleOK {
			t.Errorf("rejected evenly divided scale ending at %g with step %g", tc.end, tc.step)
		}
		if got, ok := ParseNumber(FormatNumber(tc.end), 0, tc.end, tc.step); !ok || got != tc.end {
			t.Errorf("endpoint %g parsed as %g, %v", tc.end, got, ok)
		}
	}
	for _, text := range []string{"1", "9999999999999"} {
		if _, ok := ParseNumber(text, 0, 1e13, 1e13); ok {
			t.Errorf("accepted off-grid input %s", text)
		}
	}
}

func TestOffsetGridDivision(t *testing.T) {
	for _, tc := range []struct{ start, end, step float64 }{
		{10.1, 10.8, (10.8 - 10.1) / 3},
		{10.1, 10.8, 0.7 / 100},
		{1.1, 1.4, (1.4 - 1.1) / 7},
		{100.1, 100.2, (100.2 - 100.1) / 3},
	} {
		if ValidateScale(tc.start, tc.end, tc.step) != ScaleOK {
			t.Errorf("rejected offset scale %+v", tc)
		}
		if got, ok := ParseNumber(FormatNumber(tc.end), tc.start, tc.end, tc.step); !ok || got != tc.end {
			t.Errorf("endpoint %g parsed as %g, %v", tc.end, got, ok)
		}
	}
}

func TestDenseGridRejectsHalfStep(t *testing.T) {
	if _, ok := ParseNumber("1200000000000000.5", 0, 2e15, 1); ok {
		t.Fatal("accepted a half step")
	}
}
