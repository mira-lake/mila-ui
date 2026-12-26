package modelpicker_test

import (
	"bytes"
	"syscall/js"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestReasoningMotionClock(t *testing.T) {
	date := js.Global().Get("Date")
	prototype := date.Get("prototype")
	getTime := prototype.Get("getTime")
	start := func(t *testing.T, at time.Time, ex reasoningExample, levels []modelpicker.Level) *testkit.Harness {
		t.Helper()
		prototype.Set("getTime", getTime.Call("bind", date.New(at.UnixMilli())))
		defer prototype.Set("getTime", getTime)
		selected := ui.NewSignal(ex.level)
		h := testkit.New(t, func() {
			ex.build(selected, levels, false)
		}, testkit.WithSize(240, 90), testkit.WithNow(at))
		if !h.Now().Equal(at) {
			t.Fatalf("track mounted at %v, want %v", h.Now(), at)
		}
		return h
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
				h := start(t, clock.at, ex, sampleReasoningLevels())
				r := h.MustAccessByRole(ui.RoleSlider, "Effort").Bounds
				for _, delta := range []time.Duration{160 * time.Millisecond, time.Second} {
					before := captureTrackSample(h, r)
					h.Advance(delta)
					if !h.MotionPending() || bytes.Equal(before, captureTrackSample(h, r)) {
						t.Fatalf("track stopped at %v", h.Now())
					}
				}
			})
		}
	}
}
