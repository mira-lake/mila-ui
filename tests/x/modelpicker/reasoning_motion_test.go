package modelpicker_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

type reasoningExample struct {
	name  string
	level string
	speed modelpicker.Speed
	basic bool
}

var animatedReasoningExamples = []reasoningExample{
	{name: "Ultra", level: "xhigh"},
	{name: "Fast", level: "high", speed: modelpicker.SpeedFast},
	{name: "Ultrafast", level: "xhigh", speed: modelpicker.SpeedUltrafast},
	{name: "Basic", level: "xhigh", basic: true},
}

func (ex reasoningExample) build(selected *ui.Signal[string], levels []modelpicker.Level, disabled bool) ui.Element {
	var el ui.Element
	if ex.basic {
		el = modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{Label: prop.Str("Effort")})
	} else {
		speed := ex.speed
		el = modelpicker.ReasoningSlider(selected, levels, modelpicker.ReasoningSliderOptions{
			Label: prop.Str("Effort"),
			Speed: func() modelpicker.Speed { return speed },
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
				r := h.MustAccessByRole(ui.RoleSlider, "Effort").Bounds
				running := captureTrackSample(h, r)
				pause(true)
				if disableTrack.Peek() || disableParent.Peek() {
					// Motion and timers stop immediately. The paint probe and sibling
					// labels may publish disabled state on the next frame.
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
					refRect := ref.MustAccessByRole(ui.RoleSlider, "Effort").Bounds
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
