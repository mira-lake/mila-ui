package slider_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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

func (ex reasoningExample) build(c *ui.Context, selected *string, levels []slider.ReasoningLevel, disabled bool) ui.Element {
	if ex.basic {
		return slider.BasicReasoningSlider(c, selected, levels, slider.BasicReasoningSliderOptions{Label: "Effort", Disabled: disabled})
	}
	return slider.ReasoningSlider(c, selected, levels, slider.ReasoningSliderOptions{Label: "Effort", Speed: ex.speed, Disabled: disabled})
}

func TestReasoningMotionAvailability(t *testing.T) {
	const clipH = 64
	for _, ex := range animatedReasoningExamples {
		for _, cause := range []string{"hidden", "inactive", "clipped", "disabled ancestor", "late disabled track"} {
			t.Run(ex.name+"/"+cause, func(t *testing.T) {
				selected, levels := ex.level, sampleReasoningLevels()
				var top float32
				var disableParent, disableTrack bool
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Scroll(c).Width(240).Height(clipH).Scrollbars(false).Children(func() {
						ui.Column(c).Absolute().Top(top).Width(240).Children(func() {
							track := ex.build(c, &selected, levels, false)
							if disableTrack {
								track.Disabled(true)
							}
						}).Disabled(disableParent)
					})
				}, 260, 150)
				pause := func(on bool) {
					switch cause {
					case "hidden":
						tt.SetWindowHidden(on)
					case "inactive":
						tt.SetWindowActive(!on)
					case "clipped":
						top = 0
						if on {
							top = clipH + 2 // Within the native painter's culling margin.
						}
					case "disabled ancestor":
						disableParent = on
					case "late disabled track":
						disableTrack = on
					}
					tt.Frame()
				}
				if !tt.FramePending() {
					t.Fatal("visible track did not start animating")
				}
				r := sliderAccess(t, tt, ui.RoleSlider, "Effort").Bounds
				running := captureTrackSample(tt, r)
				pause(true)
				if tt.FramePending() {
					t.Fatal("paused track kept requesting frames")
				}
				if cause == "inactive" && !ex.basic {
					if !bytes.Equal(running, captureTrackSample(tt, r)) {
						t.Fatal("losing focus changed the visible particle field")
					}
					tt.Advance(100 * time.Millisecond)
					tt.Frame()
					if !bytes.Equal(running, captureTrackSample(tt, r)) {
						t.Fatal("inactive window advanced the particle field on repaint")
					}
				}
				if disableParent || disableTrack {
					ref := ui.NewTester(func(c *ui.Context) {
						ex.build(c, &selected, levels, true)
					}, 240, 90)
					refRect := sliderAccess(t, ref, ui.RoleSlider, "Effort").Bounds
					if !bytes.Equal(captureTrackSample(tt, r), captureTrackSample(ref, refRect)) {
						t.Fatal("late disabled track differs from a track mounted disabled")
					}
				}
				// Changing the stop while paused must also settle its finite transitions.
				selected = "low"
				tt.Frame()
				if tt.FramePending() {
					t.Fatal("changing the paused selection started an animation")
				}
				selected = ex.level
				tt.Frame()
				before := bytes.Clone(tt.Image().Pix)
				tt.Advance(250 * time.Millisecond)
				if tt.FramePending() || !bytes.Equal(before, tt.Image().Pix) {
					t.Fatal("paused selection changes left an animation running")
				}
				pause(false)
				if !tt.FramePending() {
					t.Fatal("restoring the track did not schedule its next frame")
				}
				tt.Advance(300 * time.Millisecond)
				first := captureTrackSample(tt, r)
				tt.Advance(120 * time.Millisecond)
				if !tt.FramePending() || bytes.Equal(first, captureTrackSample(tt, r)) {
					t.Fatal("restored track did not resume painting motion")
				}
			})
		}
	}
}
