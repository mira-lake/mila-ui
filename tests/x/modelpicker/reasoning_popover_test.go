package modelpicker_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestReasoningSliderInClippedCardPopoverAnimatesAndPausesOffscreen(t *testing.T) {
	for _, tc := range []struct {
		name  string
		basic bool
		speed modelpicker.Speed
	}{
		{name: "ReasoningSlider/Ultrafast", speed: modelpicker.SpeedUltrafast},
		{name: "BasicSlider/Max", basic: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const cardTop float32 = 380
			const cardHeight float32 = 184
			open := ui.NewSignal(false)
			selected := ui.NewSignal("xhigh")
			levels := sampleReasoningLevels()
			scroll := ui.NewScrollState()

			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Column().Style(
						s.Position(s.Absolute),
						s.Left(40),
						s.Top(cardTop),
						s.Width(320),
						s.Height(cardHeight),
						s.Overflow(s.Clip),
						s.Padding(16),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						trigger := button.Button(prop.Str("Model Settings"), button.Options{}).
							OnClick(func() { open.Set(!open.Peek()) })
						surface.PopoverWith(trigger, open, surface.PopoverOptions{
							Placement: surface.PlacementAboveStart,
							Width:     320,
							MaxHeight: 160,
							NoScroll:  true,
							NoPadding: true,
						}, func() {
							ui.ScrollView().TrackScroll(scroll).Scrollbars(false).Style(
								s.Width(s.Fill),
								s.Height(140),
								s.Padding(12),
							).Children(func() {
								ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
									if tc.basic {
										modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
											Label: prop.Str("Effort"),
										})
									} else {
										speed := tc.speed
										modelpicker.ReasoningSlider(selected, levels, modelpicker.ReasoningSliderOptions{
											Label: prop.Str("Effort"),
											Speed: func() modelpicker.Speed { return speed },
										})
									}
									ui.Box().Style(s.Width(s.Fill), s.Height(360))
								})
							})
						})
					})
				})
			}, testkit.WithSize(640, 620))

			h.Frame()
			if h.MotionPending() {
				t.Fatal("closed popover requested frames while idle")
			}

			trig := h.MustAccessByRole(ui.RoleButton, "Model Settings")
			h.ClickAt(ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2})
			h.Frame()
			h.Advance(240 * time.Millisecond)

			track := h.MustAccessByRole(ui.RoleSlider, "Effort")
			if track.Offscreen {
				t.Fatalf("popover slider reported offscreen: %+v", track)
			}
			if track.Bounds.Y+track.Bounds.H > cardTop {
				t.Fatalf("popover slider was not placed outside clipped card: slider=%+v cardTop=%.1f", track.Bounds, cardTop)
			}
			if !h.MotionPending() {
				t.Fatal("popover slider did not request animation frames outside clipped card")
			}

			first := captureTrackSample(h, track.Bounds)
			h.Advance(180 * time.Millisecond)
			second := captureTrackSample(h, track.Bounds)
			if bytes.Equal(first, second) || !h.MotionPending() {
				t.Fatalf("popover slider did not produce frame changes (pending=%v)", h.MotionPending())
			}

			// Scroll the slider genuinely outside the popover viewport.
			scroll.ScrollTo(0, 320)
			h.Frame()
			h.Frame()
			if h.MotionPending() {
				t.Fatalf("offscreen popover slider kept requesting frames (animating=%v frameRequested=%v timers=%d)",
					h.Animating(), h.FrameRequested(), h.Timers())
			}
			h.Advance(200 * time.Millisecond)
			if h.MotionPending() {
				t.Fatal("offscreen popover slider resumed requesting frames while scrolled out of view")
			}

			// Scroll back into view and confirm motion resumes.
			scroll.ScrollTo(0, 0)
			h.Frame()
			h.Advance(120 * time.Millisecond)
			if !h.MotionPending() {
				t.Fatal("popover slider did not resume animation after scrolling back into view")
			}
			resumedFirst := captureTrackSample(h, track.Bounds)
			h.Advance(180 * time.Millisecond)
			resumedSecond := captureTrackSample(h, track.Bounds)
			if bytes.Equal(resumedFirst, resumedSecond) {
				t.Fatal("popover slider did not paint changes after returning into view")
			}

			// Window hidden must also pause popover animation and resume on show.
			h.SetWindowHidden(true)
			h.Frame()
			if h.MotionPending() {
				t.Fatal("hidden window left popover slider animation active")
			}
			h.SetWindowHidden(false)
			h.Frame()
			if !h.MotionPending() {
				t.Fatal("restored window did not resume popover slider animation")
			}

			// Dismiss the popover and ensure zero idle timers remain.
			open.Set(false)
			h.Frame()
			h.Advance(200 * time.Millisecond)
			if h.MotionPending() {
				t.Fatal("dismissed popover left animation timers active")
			}
		})
	}
}

func TestElasticSliderInClippedCardPopoverAnimatesAndPausesOffscreen(t *testing.T) {
	const cardTop float32 = 380
	const cardHeight float32 = 184
	open := ui.NewSignal(false)
	val := ui.NewSignal(25.0)
	scroll := ui.NewScrollState()

	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(
				s.Position(s.Absolute),
				s.Left(40),
				s.Top(cardTop),
				s.Width(320),
				s.Height(cardHeight),
				s.Overflow(s.Clip),
				s.Padding(16),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(func() {
				trigger := button.Button(prop.Str("Tune"), button.Options{}).
					OnClick(func() { open.Set(!open.Peek()) })
				surface.PopoverWith(trigger, open, surface.PopoverOptions{
					Placement: surface.PlacementAboveStart,
					Width:     320,
					MaxHeight: 160,
					NoScroll:  true,
					NoPadding: true,
				}, func() {
					ui.ScrollView().TrackScroll(scroll).Scrollbars(false).Style(
						s.Width(s.Fill),
						s.Height(140),
						s.Padding(12),
					).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
							slider.ElasticSlider(val, 0, 100, slider.ElasticSliderOptions{
								Label: prop.Str("Elastic Level"),
							})
							ui.Box().Style(s.Width(s.Fill), s.Height(360))
						})
					})
				})
			})
		})
	}, testkit.WithSize(640, 620))

	trig := h.MustAccessByRole(ui.RoleButton, "Tune")
	h.ClickAt(ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2})
	h.Frame()

	track := h.MustAccessByRole(ui.RoleSlider, "Elastic Level")
	if track.Offscreen || track.Bounds.Y+track.Bounds.H > cardTop {
		t.Fatalf("popover elastic slider not placed visibly outside clipped card: %+v", track)
	}
	// Click toward 75% to trigger elastic bloom/wake motion.
	x, y := track.Bounds.X+track.Bounds.W*0.75, track.Bounds.Y+track.Bounds.H/2
	h.Press(ui.Point{X: x, Y: y}, 0)
	h.Release(ui.Point{X: x, Y: y})
	h.Frame()
	if !h.MotionPending() {
		t.Fatal("popover elastic slider did not animate after interaction")
	}

	// Scroll out of popover viewport: animation must stop immediately.
	scroll.ScrollTo(0, 320)
	h.Frame()
	h.Frame()
	if h.MotionPending() {
		t.Fatalf("offscreen popover elastic slider kept requesting frames (animating=%v frameRequested=%v timers=%d)",
			h.Animating(), h.FrameRequested(), h.Timers())
	}
}
