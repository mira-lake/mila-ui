package slider_test

import (
	"bytes"
	"syscall/js"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func TestReasoningMotionClock(t *testing.T) {
	date := js.Global().Get("Date")
	prototype := date.Get("prototype")
	getTime := prototype.Get("getTime")
	start := func(t *testing.T, at time.Time, ex reasoningExample, levels []slider.ReasoningLevel) *ui.Tester {
		t.Helper()
		// The tester samples the host clock on mount, then Advance drives it.
		prototype.Set("getTime", getTime.Call("bind", date.New(at.UnixMilli())))
		defer prototype.Set("getTime", getTime)
		selected := ex.level
		tt := ui.NewTester(func(c *ui.Context) {
			ex.build(c, &selected, levels, false)
		}, 240, 90)
		if !tt.Now().Equal(at) {
			t.Fatalf("track mounted at %v, want %v", tt.Now(), at)
		}
		return tt
	}
	for _, ex := range animatedReasoningExamples {
		for _, clock := range []struct {
			name string
			at   time.Time
		}{
			{"zero", time.Time{}},
			{"before Unix epoch", time.Unix(-1, 0)},
			{"Unix nanosecond rollover", time.Unix(0, 1<<63-1).Truncate(time.Second)},
		} {
			t.Run(ex.name+"/"+clock.name, func(t *testing.T) {
				tt := start(t, clock.at, ex, sampleReasoningLevels())
				r := sliderAccess(t, tt, ui.RoleSlider, "Effort").Bounds
				for _, delta := range []time.Duration{160 * time.Millisecond, time.Second} {
					before := captureTrackSample(tt, r)
					tt.Advance(delta)
					if !tt.FramePending() || bytes.Equal(before, captureTrackSample(tt, r)) {
						t.Fatalf("track stopped at %v", tt.Now())
					}
				}
			})
		}
	}
}
