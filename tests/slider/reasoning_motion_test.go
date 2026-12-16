package slider_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
)

type reasoningExample struct {
	name  string
	level string
	speed slider.ReasoningSpeed
	basic bool
}

var animatedReasoningExamples = []reasoningExample{
	{name: "Ultra", level: "xhigh"},
	{name: "Fast", level: "high", speed: slider.ReasoningSpeedFast},
	{name: "Ultrafast", level: "xhigh", speed: slider.ReasoningSpeedUltrafast},
	{name: "Basic", level: "xhigh", basic: true},
}

func (ex reasoningExample) build(selected *ui.Signal[string], levels []slider.ReasoningLevel, disabled bool) ui.Element {
	var el ui.Element
	if ex.basic {
		el = slider.BasicReasoningSlider(selected, levels, slider.BasicReasoningSliderOptions{Label: prop.Str("Effort")})
	} else {
		speed := ex.speed
		el = slider.ReasoningSlider(selected, levels, slider.ReasoningSliderOptions{
			Label: prop.Str("Effort"),
			Speed: func() slider.ReasoningSpeed { return speed },
		})
	}
	if disabled {
		el.Disabled(true)
	}
	return el
}

func TestReasoningMotionAvailability(t *testing.T) {
	const clipH = 64
	for _, ex := range animatedReasoningExamples {
		for _, cause := range []string{"hidden", "inactive", "clipped", "disabled ancestor", "late disabled track"} {
			t.Run(ex.name+"/"+cause, func(t *testing.T) {
				selected := ui.NewSignal(ex.level)
				levels := sampleReasoningLevels()
				top := ui.NewSignal(float32(0))
				disableParent := ui.NewSignal(false)
				disableTrack := ui.NewSignal(false)
				h := testkit.New(t, func() {
					ui.ScrollView().Style(s.Width(240), s.Height(clipH)).Scrollbars(false).Children(func() {
						ui.Column().Style(
							s.Position(s.Absolute),
							s.Width(240),
							s.Dynamic(func() s.Attr { return s.Top(top.Get()) }),
						).Disabled(disableParent).Children(func() {
							track := ex.build(selected, levels, false)
							if cause == "late disabled track" {
								track.Disabled(disableTrack)
							}
						})
					})
				}, testkit.WithSize(260, 150))
				pause := func(on bool) {
					switch cause {
					case "hidden":
						h.SetWindowHidden(on)
					case "inactive":
						h.SetWindowActive(!on)
					case "clipped":
						if on {
							top.Set(clipH + 2)
						} else {
							top.Set(0)
						}
					case "disabled ancestor":
						disableParent.Set(on)
					case "late disabled track":
						disableTrack.Set(on)
					}
					h.Frame()
				}
				if !h.MotionPending() {
					t.Fatal("visible track did not start animating")
				}
				r := sliderAccess(t, h, ui.RoleSlider, "Effort").Bounds
				running := captureTrackSample(h, r)
				pause(true)
				if cause == "late disabled track" {
					// Track motion and timers stop on frame 1; sibling stop labels
					// mirror caller-chained track.Disabled(...) on the next settle frame.
					if h.Animating() || h.Timers() > 0 {
						t.Fatalf("paused track kept animating or timers (animating=%v timers=%d)", h.Animating(), h.Timers())
					}
					h.Frame()
				}
				if h.MotionPending() {
					t.Fatalf("paused track kept requesting frames (animating=%v frameRequested=%v timers=%d)", h.Animating(), h.FrameRequested(), h.Timers())
				}
				if cause == "inactive" && !ex.basic {
					if !bytes.Equal(running, captureTrackSample(h, r)) {
						t.Fatal("losing focus changed the visible particle field")
					}
					h.Advance(100 * time.Millisecond)
					h.Frame()
					if !bytes.Equal(running, captureTrackSample(h, r)) {
						t.Fatal("inactive window advanced the particle field on repaint")
					}
				}
				if disableParent.Peek() || disableTrack.Peek() {
					refSel := ui.NewSignal(ex.level)
					ref := testkit.New(t, func() {
						ex.build(refSel, levels, true)
					}, testkit.WithSize(240, 90))
					refRect := sliderAccess(t, ref, ui.RoleSlider, "Effort").Bounds
					if !bytes.Equal(captureTrackSample(h, r), captureTrackSample(ref, refRect)) {
						t.Fatal("late disabled track differs from a track mounted disabled")
					}
				}
				// Changing the stop while paused must also settle its finite transitions.
				selected.Set("low")
				h.Frame()
				if h.MotionPending() {
					t.Fatal("changing the paused selection started an animation")
				}
				selected.Set(ex.level)
				h.Frame()
				before := bytes.Clone(h.Image().Pix)
				h.Advance(250 * time.Millisecond)
				if h.MotionPending() || !bytes.Equal(before, h.Image().Pix) {
					t.Fatal("paused selection changes left an animation running")
				}
				pause(false)
				if !h.MotionPending() {
					t.Fatal("restoring the track did not schedule its next frame")
				}
				h.Advance(300 * time.Millisecond)
				first := captureTrackSample(h, r)
				h.Advance(120 * time.Millisecond)
				if !h.MotionPending() || bytes.Equal(first, captureTrackSample(h, r)) {
					t.Fatal("restored track did not resume painting motion")
				}
			})
		}
	}
}

func TestReasoningMotionExtremeClocks(t *testing.T) {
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
				selected := ui.NewSignal(ex.level)
				h := testkit.New(t, func() {
					ex.build(selected, sampleReasoningLevels(), false)
				}, testkit.WithSize(240, 90), testkit.WithNow(clock.at))
				r := sliderAccess(t, h, ui.RoleSlider, "Effort").Bounds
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
