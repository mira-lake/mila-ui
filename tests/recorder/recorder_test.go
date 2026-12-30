package recorder_test

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRecorderControlledActionsKeyboardAndFocus(t *testing.T) {
	phase := ui.NewSignal(recorder.Idle)
	starts, finishes, cancels := 0, 0, 0
	escapes := 0
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Percent(100)), s.Padding(20)).OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
			recorder.Recorder(recorder.Options{
				Phase: phase.Get, Elapsed: constDur(65 * time.Second),
				OnStart:   func() { starts++; phase.Set(recorder.Recording) },
				OnConfirm: func() { finishes++; phase.Set(recorder.Processing) },
				OnCancel:  func() { cancels++; phase.Set(recorder.Idle) },
			})
		})
	}, testkit.WithSize(400, 120), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	if !h.Focused("Start recording") {
		t.Fatal("microphone is not keyboard reachable")
	}
	h.Key(0, ui.KeyEnter)
	h.Advance(time.Second)
	if starts != 1 || phase.Peek() != recorder.Recording || !h.Focused("Cancel recording") {
		t.Fatalf("opening lost native focus or repeated action: phase=%v starts=%d focused=%t", phase.Peek(), starts, h.Focused("Cancel recording"))
	}
	if !h.HasText("1:05") {
		t.Fatal("elapsed reading did not follow the supplied duration")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Finish recording") {
		t.Fatal("finish is not next in the strip's tab order")
	}
	h.Key(0, ui.KeySpace)
	h.Advance(5 * time.Second)
	if phase.Peek() != recorder.Processing || finishes != 1 || !h.HasText("Processing") {
		t.Fatal("processing completed without a caller receipt")
	}
	finish, ok := h.AccessByRole(ui.RoleButton, "Finish recording")
	if !ok || !finish.Disabled {
		t.Fatal("processing allowed another finish")
	}
	if err := h.Click("Cancel recording"); err != nil {
		t.Fatal(err)
	}
	h.Advance(time.Second)
	if phase.Peek() != recorder.Idle || cancels != 1 || !h.Focused("Start recording") {
		t.Fatal("cancel did not return focus to the microphone")
	}
	h.Key(0, ui.KeySpace)
	h.Advance(time.Second)
	h.KeyPress(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	h.Advance(time.Second)
	if phase.Peek() != recorder.Idle || starts != 2 || cancels != 2 || finishes != 1 {
		t.Fatal("focused Escape did not cancel exactly the current recording")
	}
	if frameActive(h) {
		t.Fatal("collapsed recorder kept requesting frames")
	}
	if escapes != 0 {
		t.Fatal("held Escape reached host")
	}
	h.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Fatal("fresh Escape did not reach host")
	}
}

func TestRecorderActionsAreIntentsAndDisabled(t *testing.T) {
	phase := ui.NewSignal(recorder.Idle)
	disabled := ui.NewSignal(false)
	shown := ui.NewSignal(true)
	hasStart := ui.NewSignal(true)
	calls := 0
	h := testkit.New(t, func() {
		ui.Show(shown, func() {
			ui.DynamicOn(hasStart.Get, func(withStart bool) {
				var start func()
				if withStart {
					start = func() { calls++ }
				}
				recorder.Recorder(recorder.Options{
					Phase: phase.Get, OnStart: start,
					OnCancel: func() { calls++ }, OnConfirm: func() { calls++ },
				}).Disabled(disabled)
			})
		})
	}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")
	_ = h.Click("Start recording")
	h.Advance(time.Second)
	if phase.Peek() != recorder.Idle || calls != 1 || h.HasText("Finish recording") {
		t.Fatal("control invented host recording state")
	}
	disabled.Set(true)
	h.Frame()
	_ = h.Click("Start recording")
	if calls != 1 {
		t.Fatal("disabled microphone emitted an action")
	}
	disabled.Set(false)
	phase.Set(recorder.Recording)
	h.Frame()
	h.Advance(time.Second)
	disabled.Set(true)
	h.Frame()
	_ = h.Click("Cancel recording")
	_ = h.Click("Finish recording")
	h.Key(0, ui.KeyEscape)
	shown.Set(false)
	h.Frame()
	h.Advance(time.Minute)
	if calls != 1 || phase.Peek() != recorder.Recording {
		t.Fatal("disabled input or removal changed host capture")
	}
	shown.Set(true)
	disabled.Set(false)
	phase.Set(recorder.Idle)
	hasStart.Set(false)
	h.Frame()
	info, ok := h.AccessByRole(ui.RoleButton, "Start recording")
	if !ok || !info.Disabled {
		t.Fatal("nil start callback remained enabled")
	}
}

func TestRecorderNarrowGeometryAndInvalidSamples(t *testing.T) {
	for _, width := range []int{180, 240, 390, 820} {
		for _, appearance := range []recorder.Appearance{recorder.Outline, recorder.Soft} {
			t.Run(fmt.Sprintf("%d/%d", width, appearance), func(t *testing.T) {
				h := testkit.New(t, func() {
					ui.Row().Style(s.Width(s.Percent(100)), s.Padding(10)).Children(func() {
						recorder.Recorder(recorder.Options{
							Phase: constPhase(recorder.Recording), Appearance: appearance,
							Width: float32(math.NaN()), Elapsed: constDur(-time.Second),
							Samples:  constSamples([]float32{-5, float32(math.NaN()), float32(math.Inf(1)), 4}),
							OnCancel: func() {}, OnConfirm: func() {},
						})
					})
				}, testkit.WithSize(float32(width), 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				left, a := h.Find("Cancel recording")
				right, b := h.Find("Finish recording")
				if !a || !b || left.W < 32 || right.W < 32 || left.X < 10 || right.X+right.W > float32(width-10)+1 || left.X+left.W > right.X {
					t.Fatalf("strip lost action geometry: cancel=%+v finish=%+v", left, right)
				}
				if !h.HasText("0:00") {
					t.Fatal("negative elapsed time was not clamped")
				}
				h.Advance(time.Second)
				if frameActive(h) {
					t.Fatal("static reduced-motion samples requested frames")
				}
			})
		}
	}
}

func TestRecorderHonorsFiniteWidth(t *testing.T) {
	for _, width := range []float32{160, 220, 400} {
		h := testkit.New(t, func() {
			recorder.Recorder(recorder.Options{Phase: constPhase(recorder.Recording), Width: width})
		}, testkit.WithSize(760, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		group, ok := h.AccessByRole(ui.RoleGroup, "Voice recorder")
		if !ok || group.Bounds.W != width {
			t.Fatalf("finite width %v was replaced by the default: %+v", width, group.Bounds)
		}
	}
}

func TestRecorderPaintInterpolationSettlesWithoutBuilds(t *testing.T) {
	samples := ui.NewSignalFunc([]float32{.2, .8, .4, 1}, nil)
	h := testkit.New(t, func() {
		recorder.Recorder(recorder.Options{Phase: constPhase(recorder.Recording), Samples: samples.Get})
	}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight))
	h.Advance(time.Second)
	nextSamples := []float32{1, .1, .9, .2}
	samples.Set(nextSamples)
	h.Frame()
	before := bytes.Clone(h.Image().Pix)
	h.AssertBudget("waveform-interpolation", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(50 * time.Millisecond)
	})
	if bytes.Equal(before, h.Image().Pix) {
		t.Fatal("sample smoothing must repaint without rebuilding the host")
	}
	h.Advance(time.Second)
	if frameActive(h) {
		t.Fatal("sample interpolation did not settle")
	}
	nextSamples[0] = 0
	before = bytes.Clone(h.Image().Pix)
	h.Advance(time.Second)
	if !bytes.Equal(before, h.Image().Pix) {
		t.Fatal("paint retained caller's mutable sample slice")
	}
}

func TestRecorderHistoryPeakMovesWithoutChangingHeight(t *testing.T) {
	for _, count := range []int{20, 56} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			raw := make([]float32, count)
			raw[count-8] = .8
			samples := ui.NewSignalFunc(slices.Clone(raw), nil)
			h := testkit.New(t, func() {
				recorder.Recorder(recorder.Options{Phase: constPhase(recorder.Recording), Samples: samples.Get})
			}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight))
			h.Advance(time.Second)
			peak := func() float64 {
				t.Helper()
				sum, cnt := 0, 0
				for x := 70; x < 230; x++ {
					pixel := h.Image().RGBAAt(x, 12)
					if pixel.R < 80 && pixel.G < 80 && pixel.B < 80 {
						sum += x
						cnt++
					}
				}
				if cnt == 0 {
					t.Fatal("the captured peak lost its height during a history shift")
				}
				return float64(sum) / float64(cnt)
			}
			initial := peak()
			copy(raw, raw[1:])
			raw[count-1] = 0
			samples.Set(slices.Clone(raw))
			h.Frame()
			h.Advance(30 * time.Millisecond)
			moving := peak()
			if moving >= initial || moving <= initial-4 {
				t.Fatalf("peak jumped between slots instead of travelling: before=%v during=%v", initial, moving)
			}
			copy(raw, raw[1:])
			raw[count-1] = 0
			samples.Set(slices.Clone(raw))
			h.Frame()
			// One 16ms frame advances the continuing scroll by ~0.7 DIPs without snapping.
			if resumed := peak(); math.Abs(resumed-moving) > 1.2 || resumed > moving+0.2 {
				t.Fatalf("a following sample snapped the travelling peak: before=%v after=%v", moving, resumed)
			}
			h.Advance(time.Second)
			if final := peak(); math.Abs(final-(initial-8)) > .6 || frameActive(h) {
				t.Fatalf("history did not land two columns left and settle: before=%v after=%v", initial, final)
			}
		})
	}
}

func TestRecorderSilenceRailStaysStill(t *testing.T) {
	samples := ui.NewSignalFunc([]float32{.02, .04, .03}, nil)
	h := testkit.New(t, func() {
		recorder.Recorder(recorder.Options{Phase: constPhase(recorder.Recording), Samples: samples.Get})
	}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight))
	h.Advance(time.Second)
	before := bytes.Clone(h.Image().Pix)
	samples.Set([]float32{.04, .03, .05})
	h.Frame()
	h.Advance(30 * time.Millisecond)
	if !bytes.Equal(before, h.Image().Pix) {
		t.Fatal("sub-visible amplitudes made the silence rail move or flicker")
	}
	if frameActive(h) {
		t.Fatal("silent waveform requested another frame")
	}
	h.Advance(time.Second)
	if frameActive(h) {
		t.Fatal("a settled silence rail kept requesting frames")
	}
}

func TestRecorderBatchedHistoryKeepsScrollSpeed(t *testing.T) {
	const scale = 4
	raw := make([]float32, 56)
	raw[40] = .8
	samples := ui.NewSignalFunc(slices.Clone(raw), nil)
	h := testkit.New(t, func() {
		recorder.Recorder(recorder.Options{Phase: constPhase(recorder.Recording), Samples: samples.Get})
	}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight))
	h.SetScale(scale)
	h.Advance(time.Second)
	appendSamples := func(count int) {
		copy(raw, raw[count:])
		clear(raw[len(raw)-count:])
		samples.Set(slices.Clone(raw))
		h.Frame()
	}
	peak := func() float64 {
		t.Helper()
		img := h.Image()
		background := int(img.RGBAAt(70*scale, 12*scale).R)
		var sum, weight float64
		for x := 70 * scale; x < 230*scale; x++ {
			ink := float64(max(0, background-int(img.RGBAAt(x, 12*scale).R)))
			sum += float64(x) * ink
			weight += ink
		}
		if weight == 0 {
			t.Fatal("travelling peak disappeared")
		}
		return sum / weight / scale
	}
	for range 4 {
		h.Advance(54 * time.Millisecond)
		appendSamples(1)
	}
	before := peak()
	h.Advance(32 * time.Millisecond)
	normal := before - peak()
	h.Advance(22 * time.Millisecond)
	appendSamples(2)
	before = peak()
	h.Advance(32 * time.Millisecond)
	batched := before - peak()
	t.Logf("trace travel over 48ms: normal=%v batched=%v DIPs", normal, batched)
	if normal <= 1 || math.Abs(batched-normal) > .6 {
		t.Fatalf("packet size changed the trace speed abruptly: normal=%v batched=%v", normal, batched)
	}
	h.Advance(time.Second)
	if frameActive(h) {
		t.Fatal("stopped history kept scrolling")
	}
}

func TestRecorderSystemReducedMotionAndIndependentInstances(t *testing.T) {
	phase := ui.NewSignal(recorder.Idle)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			recorder.Recorder(recorder.Options{Phase: phase.Get, StartLabel: prop.Str("First"), OnStart: func() { phase.Set(recorder.Processing) }})
			recorder.Recorder(recorder.Options{StartLabel: prop.Str("Second"), OnStart: func() {}})
		})
	}, testkit.WithSize(400, 160), testkit.WithPreferences(ui.Preferences{ReduceMotion: true}))
	_ = h.Click("First")
	h.Advance(time.Second)
	if _, ok := h.Find("Second"); !ok || frameActive(h) {
		t.Fatal("reduced processing animated or changed the independent recorder")
	}
}

func TestRecorderSlideLeftKeepsAnchorAndNeighborFixed(t *testing.T) {
	for _, width := range []int{300, 760} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			phase := ui.NewSignal(recorder.Idle)
			samples := ui.NewSignalFunc([]float32{.2, .8, .4, .9}, nil)
			h := testkit.New(t, func() {
				ui.Row().Style(
					s.Width(s.Percent(100)), s.Height(80), s.Padding(20),
					s.Justify(s.End), s.Align(s.Center),
				).Children(func() {
					ui.Button("Neighbor")
					recorder.Recorder(recorder.Options{
						Phase: phase.Get, Expansion: recorder.SlideLeft, Width: min(320, float32(width-40)), Samples: samples.Get,
						OnStart:   func() { phase.Set(recorder.Recording) },
						OnCancel:  func() { phase.Set(recorder.Idle); samples.Set(nil) },
						OnConfirm: func() { phase.Set(recorder.Processing) },
					})
				})
			}, testkit.WithSize(float32(width), 120), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")
			h.Advance(time.Millisecond)
			mic, _ := h.Find("Start recording")
			anchor, _ := h.AccessByRole(ui.RoleGroup, "Voice recorder")
			neighbor, _ := h.Find("Neighbor")
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			for _, step := range []time.Duration{16, 32, 64, 120, 300} {
				h.Advance(step * time.Millisecond)
				current, _ := h.AccessByRole(ui.RoleGroup, "Voice recorder")
				done, ok := h.Find("Finish recording")
				other, _ := h.Find("Neighbor")
				if current.Bounds != anchor.Bounds || other != neighbor || !ok || math.Abs(float64(done.X+done.W/2-mic.X-mic.W/2)) > .1 {
					t.Fatalf("microphone anchor or neighboring layout moved: anchor=%+v current=%+v done=%+v neighbor=%+v", anchor.Bounds, current.Bounds, done, other)
				}
			}
			cancel, _ := h.Find("Cancel recording")
			if cancel.X >= anchor.Bounds.X {
				t.Fatal("strip was not revealed outside the 40-DIP anchor slot")
			}
			if err := h.Click("Cancel recording"); err != nil {
				t.Fatal(err)
			}
			if phase.Peek() != recorder.Idle {
				t.Fatal("revealed action outside the slot did not receive input")
			}
			h.Advance(60 * time.Millisecond)
			if _, ok := h.AccessByRole(ui.RoleButton, "Cancel recording"); ok {
				t.Fatal("exit content remained an accessible active control")
			}
			current, _ := h.Find("Start recording")
			if math.Abs(float64(current.X+current.W/2-mic.X-mic.W/2)) > .1 {
				t.Fatal("microphone moved while sliding back")
			}
			if err := h.Click("Start recording"); err != nil {
				t.Fatal(err)
			}
			h.Advance(time.Second)
			if phase.Peek() != recorder.Recording {
				t.Fatal("closing slide could not reverse")
			}
			h.Key(0, ui.KeyEscape)
			h.Advance(time.Second)
			if phase.Peek() != recorder.Idle || !h.Focused("Start recording") || frameActive(h) {
				t.Fatal("reversed slide failed to cancel and settle")
			}
		})
	}
}

func TestRecorderAnchorTooltipWaitsForPointerReentry(t *testing.T) {
	phase := ui.NewSignal(recorder.Idle)
	h := testkit.New(t, func() {
		ui.Row().Style(
			s.Width(s.Percent(100)), s.Height(120), s.Padding(20),
			s.Justify(s.End), s.Align(s.Center),
		).Children(func() {
			recorder.Recorder(recorder.Options{
				Phase: phase.Get, Expansion: recorder.SlideLeft,
				OnStart: func() { phase.Set(recorder.Recording) }, OnConfirm: func() {}, OnCancel: func() {},
			})
		})
	}, testkit.WithSize(400, 160), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")
	h.Advance(time.Millisecond)
	mic, _ := h.Find("Start recording")
	center := pt(mic.X+mic.W/2, mic.Y+mic.H/2)
	h.MoveTo(center)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("idle microphone did not show its ordinary hover tooltip")
	}
	if err := h.Click("Start recording"); err != nil {
		t.Fatal(err)
	}
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("new finish tooltip appeared under the stationary pointer")
	}
	finish, ok := h.AccessByRole(ui.RoleButton, "Finish recording")
	if !ok || finish.Description != "Finish recording" {
		t.Fatal("suppressing the visual tooltip lost the action's accessible description")
	}
	h.MoveTo(pt(0, 0))
	h.MoveTo(center)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("finish tooltip did not return after pointer reentry")
	}
	phase.Set(recorder.Idle)
	h.Frame()
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("returning microphone tooltip appeared under the stationary pointer")
	}
	h.MoveTo(pt(0, 0))
	h.MoveTo(center)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("returning microphone lost its hover tooltip")
	}
}

func TestRecorderProcessingFeedbackOnlyRepaintsAndRespectsReducedMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprint(reduced), func(t *testing.T) {
			phase := ui.NewSignal(recorder.Recording)
			h := testkit.New(t, func() {
				recorder.Recorder(recorder.Options{
					Phase:     phase.Get,
					OnConfirm: func() { phase.Set(recorder.Processing) },
					OnCancel:  func() {},
				})
			}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(reduced))
			h.SetLocale("en")
			h.Advance(time.Second)
			if err := h.Click("Finish recording"); err != nil {
				t.Fatal(err)
			}
			h.MoveTo(pt(350, 90))
			h.Advance(time.Second)
			finish, ok := h.AccessByRole(ui.RoleButton, "Finish recording")
			if !ok || !finish.Disabled || !finish.Busy || !h.HasText("Processing") {
				t.Fatal("processing lost its disabled busy action or status label")
			}
			before := bytes.Clone(h.Image().Pix)
			h.AssertBudget("processing-repaint", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(200 * time.Millisecond)
			})
			if phase.Peek() != recorder.Processing {
				t.Fatal("processing feedback invented completion")
			}
			if same := bytes.Equal(before, h.Image().Pix); same != reduced || frameActive(h) == reduced {
				t.Fatalf("processing paint did not follow reduced-motion preference: same=%v active=%v reduced=%v", same, frameActive(h), reduced)
			}
			phase.Set(recorder.Idle)
			h.Frame()
			h.Advance(time.Second)
			if frameActive(h) {
				t.Fatal("processing feedback kept requesting frames after closing")
			}
		})
	}
}

func TestRecorderAutoPlacementKeepsActionsInsideArea(t *testing.T) {
	for _, width := range []int{160, 300, 760} {
		for _, align := range []s.Alignment{s.Start, s.Center, s.End} {
			t.Run(fmt.Sprintf("%d/%d", width, align), func(t *testing.T) {
				phase := ui.NewSignal(recorder.Idle)
				h := testkit.New(t, func() {
					ui.Row().Style(
						s.Width(s.Percent(100)), s.Height(100), s.Padding(10),
						s.Justify(align), s.Align(s.Center),
					).Children(func() {
						recorder.Recorder(recorder.Options{
							Phase: phase.Get, Expansion: recorder.SlideAuto, SlideBounds: constRect(ui.Rect{X: 10, W: float32(width - 20)}),
							OnStart:   func() { phase.Set(recorder.Recording) },
							OnConfirm: func() { phase.Set(recorder.Processing) },
							OnCancel:  func() { phase.Set(recorder.Idle) },
						})
					})
				}, testkit.WithSize(float32(width), 140), testkit.WithMode(theme.AppearanceLight))
				h.SetLocale("en")
				h.Advance(time.Millisecond)
				mic, _ := h.Find("Start recording")
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyEnter)
				h.Advance(time.Second)
				finish, ok := h.Find("Finish recording")
				cancel, present := h.Find("Cancel recording")
				if !ok || !present || math.Abs(float64(finish.X+finish.W/2-mic.X-mic.W/2)) > .1 || finish.Y != mic.Y {
					t.Fatalf("automatic reveal moved the anchor: mic=%+v finish=%+v", mic, finish)
				}
				if cancel.X < 10 || cancel.X+cancel.W > float32(width-10) || cancel.W < 32 || cancel.X < finish.X+finish.W && cancel.X+cancel.W > finish.X {
					t.Fatalf("automatic reveal clipped or overlapped actions: cancel=%+v finish=%+v", cancel, finish)
				}
				if (cancel.X > finish.X) != (align == s.Start) {
					t.Fatal("automatic reveal did not select the available side")
				}
				if !h.Focused("Cancel recording") {
					t.Fatal("opening lost trigger focus")
				}
				if err := h.Click("Finish recording"); err != nil {
					t.Fatal(err)
				}
				h.Advance(time.Second)
				if phase.Peek() != recorder.Processing {
					t.Fatal("finish was not usable outside the anchor slot")
				}
				if err := h.Click("Cancel recording"); err != nil {
					t.Fatal(err)
				}
				h.Advance(40 * time.Millisecond)
				if err := h.Click("Start recording"); err != nil {
					t.Fatal(err)
				}
				h.Advance(time.Second)
				h.Key(0, ui.KeyEscape)
				h.Advance(time.Second)
				if phase.Peek() != recorder.Idle || !h.Focused("Start recording") || frameActive(h) {
					t.Fatal("reversed reveal lost Escape, focus or settling")
				}
			})
		}
	}
}

func TestRecorderRightSlideAndAutoResize(t *testing.T) {
	for _, expansion := range []recorder.Expansion{recorder.SlideLeft, recorder.SlideRight, recorder.SlideAuto} {
		t.Run(fmt.Sprint(expansion), func(t *testing.T) {
			phase := ui.NewSignal(recorder.Idle)
			h := testkit.New(t, func() {
				area := ui.Row().Style(
					s.Width(s.Percent(100)), s.Height(100), s.Padding(10),
					s.Justify(s.Start), s.Align(s.Center),
				)
				areaSize := area.Size()
				area.Children(func() {
					recorder.Recorder(recorder.Options{
						Phase: phase.Get, Expansion: expansion, SlideBounds: func() ui.Rect {
							w := areaSize.Get().Width
							if w > 20 {
								return ui.Rect{X: 10, W: w - 20}
							}
							return ui.Rect{}
						},
						OnStart: func() { phase.Set(recorder.Recording) }, OnCancel: func() { phase.Set(recorder.Idle) }, OnConfirm: func() {},
					})
				})
			}, testkit.WithSize(760, 140), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")
			h.Advance(time.Millisecond)
			if err := h.Click("Start recording"); err != nil {
				t.Fatal(err)
			}
			h.Advance(time.Second)
			h.Resize(180, 140)
			h.Advance(time.Second)
			finish, _ := h.Find("Finish recording")
			cancel, _ := h.Find("Cancel recording")
			if cancel.X <= finish.X || cancel.X+cancel.W > 170.1 {
				t.Fatalf("resizing clipped the rightward reveal: cancel=%+v finish=%+v", cancel, finish)
			}
			if err := h.Click("Cancel recording"); err != nil {
				t.Fatal(err)
			}
			h.Advance(time.Second)
			if frameActive(h) {
				t.Fatal("resized recorder kept polling geometry")
			}
		})
	}
}

func TestRecorderAutoInitialActiveMountAndStableDirection(t *testing.T) {
	phase := ui.NewSignal(recorder.Recording)
	align := ui.NewSignal(s.Start)
	h := testkit.New(t, func() {
		ui.Row().Style(
			s.Width(s.Percent(100)), s.Height(100), s.Padding(10),
			s.Justify(align), s.Align(s.Center),
		).Children(func() {
			recorder.Recorder(recorder.Options{
				Phase: phase.Get, Expansion: recorder.SlideAuto,
				ConfirmLabel: prop.Str("Finish"), CancelLabel: prop.Str("Cancel"), StartLabel: prop.Str("Start"),
				OnStart: func() { phase.Set(recorder.Recording) }, OnConfirm: func() {}, OnCancel: func() { phase.Set(recorder.Idle) },
			})
		})
	}, testkit.WithSize(760, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.Advance(time.Millisecond)
	finish, _ := h.Find("Finish")
	cancel, _ := h.Find("Cancel")
	if cancel.X <= finish.X {
		t.Fatal("initial active mount did not measure the available side")
	}
	align.Set(s.Center)
	h.Frame()
	h.Frame() // Bounds use the committed frame after the parent repositions.
	finish, _ = h.Find("Finish")
	cancel, _ = h.Find("Cancel")
	if cancel.X <= finish.X {
		t.Fatal("recording flipped direction while its chosen side still fit")
	}
	if err := h.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	h.Advance(time.Millisecond)
	if err := h.Click("Start"); err != nil {
		t.Fatal(err)
	}
	h.Advance(time.Millisecond)
	finish, _ = h.Find("Finish")
	cancel, _ = h.Find("Cancel")
	if cancel.X >= finish.X {
		t.Fatal("next recording did not reconsider placement")
	}
	if err := h.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	h.Advance(time.Second)
	if frameActive(h) {
		t.Fatal("reduced recorder kept measuring after returning idle")
	}
}

func TestRecorderKeyboardHandoffWithUnavailableActions(t *testing.T) {
	t.Run("processing", func(t *testing.T) {
		phase := ui.NewSignal(recorder.Idle)
		cancels := 0
		h := testkit.New(t, func() {
			recorder.Recorder(recorder.Options{
				Phase:     phase.Get,
				OnStart:   func() { phase.Set(recorder.Recording) },
				OnConfirm: func() { phase.Set(recorder.Processing) },
				OnCancel:  func() { phase.Set(recorder.Idle); cancels++ },
			})
		}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		h.Key(0, ui.KeyTab)
		if !h.Focused("Finish recording") {
			t.Fatal("finish did not receive keyboard focus")
		}
		h.Key(0, ui.KeyEnter)
		if phase.Peek() != recorder.Processing || !h.Focused("Cancel recording") {
			t.Error("processing lost focus when Finish became disabled")
		}
		h.Key(0, ui.KeyEscape)
		if cancels != 1 || phase.Peek() != recorder.Idle || !h.Focused("Start recording") {
			t.Fatal("Escape could not cancel processing and restore trigger focus")
		}
	})
	t.Run("no Cancel", func(t *testing.T) {
		phase := ui.NewSignal(recorder.Idle)
		hasCancel := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Children(func() {
				ui.DynamicOn(hasCancel.Get, func(withCancel bool) {
					var cancel func()
					if withCancel {
						cancel = func() { phase.Set(recorder.Idle) }
					}
					recorder.Recorder(recorder.Options{
						Phase: phase.Get, OnCancel: cancel,
						OnStart:   func() { phase.Set(recorder.Recording) },
						OnConfirm: func() { phase.Set(recorder.Idle) },
					})
				})
				ui.Button("Outside")
			})
		}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		if !h.Focused("Finish recording") {
			t.Error("opening did not focus the enabled Finish action")
		}
		if err := h.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		hasCancel.Set(true)
		h.Frame()
		if !h.Focused("Outside") {
			t.Fatal("enabling Cancel stole focus via an old request")
		}
	})
}

func TestRecorderReopeningDropsPreviousWaveform(t *testing.T) {
	phase := ui.NewSignal(recorder.Recording)
	initSamples := make([]float32, 20)
	initSamples[12] = .8
	samples := ui.NewSignalFunc(initSamples, nil)
	h := testkit.New(t, func() {
		recorder.Recorder(recorder.Options{Phase: phase.Get, Samples: samples.Get})
	}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight))
	peak := func() bool {
		for x := 65; x < 250; x++ {
			if h.Image().RGBAAt(x, 12).R < 180 {
				return true
			}
		}
		return false
	}
	if !peak() {
		t.Fatal("fixture waveform did not paint its peak")
	}
	clear(initSamples)
	phase.Set(recorder.Idle)
	samples.Set(nil)
	h.Frame()
	if !peak() {
		t.Fatal("closing did not retain the previous waveform snapshot")
	}
	phase.Set(recorder.Recording)
	h.Frame()
	if peak() {
		t.Fatal("reopening showed the previous capture's peak in the new empty history")
	}
}

func TestRecorderReducedMotionToggleKeepsSettledWidth(t *testing.T) {
	phase := ui.NewSignal(recorder.Idle)
	reduced := ui.NewSignal(false)
	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			recorder.Recorder(recorder.Options{Phase: phase.Get})
		})
	}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")
	phase.Set(recorder.Recording)
	reduced.Set(true)
	h.Frame()
	expanded, ok := h.AccessByRole(ui.RoleGroup, "Voice recorder")
	if !ok || expanded.Bounds.W != 320 {
		t.Fatal("reduced-motion recording did not expand immediately")
	}
	reduced.Set(false)
	h.Frame()
	current, _ := h.AccessByRole(ui.RoleGroup, "Voice recorder")
	if current.Bounds != expanded.Bounds || frameActive(h) {
		t.Fatal("re-enabling motion replayed an already completed expansion")
	}
}

func TestRecorderPhaseSwapDoesNotTransferPointerPress(t *testing.T) {
	phase := ui.NewSignal(recorder.Idle)
	starts, finishes, cancels := 0, 0, 0
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Percent(100)), s.Padding(10), s.Justify(s.End)).Children(func() {
			recorder.Recorder(recorder.Options{
				Phase: phase.Get, Expansion: recorder.SlideLeft,
				OnStart:   func() { starts++ },
				OnConfirm: func() { finishes++ },
				OnCancel:  func() { cancels++ },
			})
			ui.Button("Outside")
		})
	}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(time.Millisecond)
	if err := h.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	phase.Set(recorder.Recording)
	h.Frame()
	if !h.Focused("Outside") {
		t.Fatal("external opening captured another control's focus")
	}
	h.Key(0, ui.KeyEscape)
	if cancels != 0 {
		t.Fatalf("external opening captured Escape while focus was outside: cancels=%d", cancels)
	}
	finish, ok := h.Find("Finish recording")
	if !ok {
		t.Fatal("missing finish action")
	}
	p := pt(finish.X+finish.W/2, finish.Y+finish.H/2)
	h.Press(p, 0)
	phase.Set(recorder.Idle)
	h.Frame()
	h.Release(p)
	if finishes != 0 || starts != 0 {
		t.Fatalf("releasing an obsolete finish press invoked an action: starts=%d finishes=%d", starts, finishes)
	}
	if err := h.Click("Start recording"); err != nil {
		t.Fatal(err)
	}
	if starts != 1 {
		t.Fatal("returning microphone did not accept a new press")
	}
}

func TestRecorderProcessingStopsPaintWhileHiddenOrUnmounted(t *testing.T) {
	shown := ui.NewSignal(true)
	mounted := ui.NewSignal(true)
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Hidden(func() bool { return !shown.Get() }).Children(func() {
			ui.Show(mounted, func() {
				recorder.Recorder(recorder.Options{
					Phase: constPhase(recorder.Processing), OnCancel: func() { calls++ },
				})
			})
		})
	}, testkit.WithSize(400, 120), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")
	for _, hide := range []func(bool){
		func(hidden bool) { shown.Set(!hidden) },
		func(hidden bool) { mounted.Set(!hidden) },
	} {
		if !frameActive(h) {
			t.Fatal("visible processing did not request paint")
		}
		hide(true)
		h.Frame()
		h.Advance(time.Second)
		h.Key(0, ui.KeyEscape)
		if frameActive(h) || calls != 0 {
			t.Fatal("hidden or removed processing continued to schedule or take input")
		}
		hide(false)
		h.Frame()
		status, ok := h.AccessByRole(ui.RoleStatus, "Processing")
		if !frameActive(h) || !ok || !status.Busy {
			t.Fatal("returning processing did not resume the host's busy presentation")
		}
	}
}

func TestRecorderSizesLayoutExpansionAndNarrow(t *testing.T) {
	cases := []struct {
		name          string
		size          recorder.Size
		slot          float32
		cancelSize    float32
		minWidth      float32
		hideTimeWidth float32
		twoActions    float32
	}{
		{"default", recorder.SizeDefault, 40, 32, 160, 160, 80},
		{"medium", recorder.SizeMedium, 36, 28, 144, 144, 72},
		{"small", recorder.SizeSmall, 28, 22, 128, 128, 56},
		{"unsupported", recorder.Size(99), 40, 32, 160, 160, 80},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			phase := ui.NewSignal(recorder.Idle)
			width := tc.minWidth
			h := testkit.New(t, func() {
				ui.Row().Style(s.Width(s.Percent(100)), s.Padding(10)).Children(func() {
					recorder.Recorder(recorder.Options{
						Phase: phase.Get, Size: tc.size, Width: width, Elapsed: constDur(42 * time.Second),
						Samples:   constSamples([]float32{.2, .7, .4, .9}),
						OnStart:   func() { phase.Set(recorder.Recording) },
						OnConfirm: func() { phase.Set(recorder.Processing) },
						OnCancel:  func() { phase.Set(recorder.Idle) },
					})
				})
			}, testkit.WithSize(400, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			group, ok := h.AccessByRole(ui.RoleGroup, "Voice recorder")
			if !ok || group.Bounds.W != tc.slot || group.Bounds.H != tc.slot {
				t.Fatalf("idle slot = %+v, want %vx%v", group.Bounds, tc.slot, tc.slot)
			}
			if err := h.Click("Start recording"); err != nil {
				t.Fatal(err)
			}
			group, _ = h.AccessByRole(ui.RoleGroup, "Voice recorder")
			cancelAcc, okCancel := h.AccessByRole(ui.RoleButton, "Cancel recording")
			finishAcc, okFinish := h.AccessByRole(ui.RoleButton, "Finish recording")
			cancel, finish := cancelAcc.Bounds, finishAcc.Bounds
			if group.Bounds.W != tc.minWidth || group.Bounds.H != tc.slot {
				t.Fatalf("expanded bounds = %+v, want %vx%v", group.Bounds, tc.minWidth, tc.slot)
			}
			if !okCancel || !okFinish || cancel.W != tc.cancelSize || cancel.H != tc.cancelSize {
				t.Fatalf("action bounds mismatch: cancel=%+v (want %v) finish=%+v", cancel, tc.cancelSize, finish)
			}
			if !h.HasText("0:42") {
				t.Fatal("elapsed text missing at minWidth")
			}
			if err := h.Click("Finish recording"); err != nil {
				t.Fatal(err)
			}
			if !h.HasText("Processing") {
				t.Fatal("processing text missing at minWidth")
			}
		})
	}

	for _, tc := range []struct {
		name           string
		size           recorder.Size
		slot           float32
		narrowNoTime   float32
		twoActionsOnly float32
	}{
		{"medium", recorder.SizeMedium, 36, 120, 72},
		{"small", recorder.SizeSmall, 28, 100, 56},
	} {
		t.Run("narrow/"+tc.name, func(t *testing.T) {
			phase := ui.NewSignal(recorder.Idle)
			bounds := ui.NewSignal(ui.Rect{X: 100, W: tc.narrowNoTime})
			h := testkit.New(t, func() {
				ui.Row().Style(
					s.Width(s.Percent(100)), s.Height(80), s.Padding(0, 10),
					s.Justify(s.End), s.Align(s.Center),
				).Children(func() {
					ui.Box().Style(
						s.Position(s.Absolute),
						s.Top(20),
						s.Left(func() float32 { b := bounds.Get(); return b.X + b.W - tc.slot }),
					).Children(func() {
						recorder.Recorder(recorder.Options{
							Phase: phase.Get, Size: tc.size, Expansion: recorder.SlideLeft,
							SlideBounds: bounds.Get, Elapsed: constDur(42 * time.Second),
							Samples:   constSamples([]float32{.3, .8, .5}),
							OnStart:   func() { phase.Set(recorder.Recording) },
							OnConfirm: func() {},
							OnCancel:  func() { phase.Set(recorder.Idle) },
						})
					})
				})
			}, testkit.WithSize(400, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Advance(time.Millisecond)
			mic, _ := h.Find("Start recording")
			if err := h.Click("Start recording"); err != nil {
				t.Fatal(err)
			}
			finish, okF := h.Find("Finish recording")
			cancel, okC := h.Find("Cancel recording")
			bCur := bounds.Peek()
			if !okF || !okC || cancel.X < bCur.X-.1 || cancel.X+cancel.W > finish.X+.1 {
				t.Fatalf("narrow no-time strip broke action geometry: cancel=%+v finish=%+v bounds=%+v", cancel, finish, bCur)
			}
			if math.Abs(float64(finish.X+finish.W/2-mic.X-mic.W/2)) > .1 {
				t.Fatalf("anchor shifted: mic=%+v finish=%+v", mic, finish)
			}
			if h.HasText("0:42") {
				t.Fatal("elapsed text should be omitted below hide-time threshold")
			}

			bounds.Set(ui.Rect{X: 100, W: tc.twoActionsOnly})
			h.Frame()
			h.Advance(time.Millisecond)
			finish, okF = h.Find("Finish recording")
			cancel, okC = h.Find("Cancel recording")
			bCur = bounds.Peek()
			if !okF || !okC || cancel.X < bCur.X-.1 || cancel.X+cancel.W > finish.X+.1 {
				t.Fatalf("two-action-only strip overlapped or clipped: cancel=%+v finish=%+v bounds=%+v", cancel, finish, bCur)
			}
			if err := h.Click("Cancel recording"); err != nil {
				t.Fatal(err)
			}
			if phase.Peek() != recorder.Idle {
				t.Fatal("cancel was not clickable at slot*2 width")
			}

			revBounds := ui.Rect{X: 100, W: tc.twoActionsOnly + 40}
			revPhase := ui.NewSignal(recorder.Recording)
			h2 := testkit.New(t, func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(revBounds.X), s.Top(20)).Children(func() {
					recorder.Recorder(recorder.Options{
						Phase: revPhase.Get, Size: tc.size, Expansion: recorder.SlideLeft,
						SlideBounds: constRect(revBounds),
						OnConfirm:   func() {}, OnCancel: func() { revPhase.Set(recorder.Idle) },
					})
				})
			}, testkit.WithSize(400, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h2.SetLocale("en")
			h2.Advance(time.Millisecond)
			finish, _ = h2.Find("Finish recording")
			cancel, _ = h2.Find("Cancel recording")
			if cancel.X <= finish.X || cancel.X+cancel.W > revBounds.X+revBounds.W+.1 {
				t.Fatalf("SlideLeft did not reverse when left space < slot*2: cancel=%+v finish=%+v", cancel, finish)
			}
		})
	}
}

func TestOLEDRecorderCapsuleHasBlackFaceAndNoShadow(t *testing.T) {
	for _, highContrast := range []bool{false, true} {
		t.Run(fmt.Sprintf("high-contrast=%v", highContrast), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: highContrast})
			tok := app.Tokens()
			backdrop := s.Hex("#c0c0c0")
			h := testkit.New(t, func() {
				ui.Row().Style(
					s.Size(s.Fill), s.Background(backdrop),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					recorder.Recorder(recorder.Options{
						Phase: constPhase(recorder.Recording), Appearance: recorder.Soft,
						OnConfirm: func() {}, OnCancel: func() {},
					})
				})
			}, testkit.WithSize(400, 100), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: highContrast}), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			group, ok := h.AccessByRole(ui.RoleGroup, "Voice recorder")
			if !ok {
				t.Fatal("missing recorder group")
			}
			img := h.Image()
			x, y := int(group.Bounds.X+group.Bounds.W/2), int(group.Bounds.Y)
			if got := img.RGBAAt(x, y+3); got.R != 0 || got.G != 0 || got.B != 0 || got.A != 255 {
				t.Errorf("OLED capsule face = %v, want opaque black", got)
			}
			if got, want := img.RGBAAt(x, y), tok.Border.Subtle; got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
				t.Errorf("OLED capsule border = %v, want %v", got, want)
			}
			if got, want := img.RGBAAt(x, int(group.Bounds.Y+group.Bounds.H)+2), img.RGBAAt(4, 4); got != want {
				t.Errorf("outside OLED capsule = %v, want backdrop %v", got, want)
			}
			anchor, ok := h.AccessByRole(ui.RoleButton, "Finish recording")
			if !ok {
				t.Fatal("missing active recorder anchor")
			}
			r, want := anchor.Bounds, tok.Surface.Inverse
			px := img.RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/4))
			if px.R != want.R || px.G != want.G || px.B != want.B || px.A != 255 || theme.ContrastRatio(want, tok.Surface.Canvas) < theme.ContrastNonText {
				t.Errorf("active disc face = %v, want contrasting inverse face %v", px, want)
			}
		})
	}
}

func TestRecorderQuietAppearanceIdleVsExpanded(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
	} {
		t.Run(tc.name, func(t *testing.T) {
			phase := ui.NewSignal(recorder.Idle)
			h := testkit.New(t, func() {
				ui.Row().Style(
					s.Size(s.Fill), s.Background(s.Palette.Background),
					s.Padding(20), s.Align(s.Center),
				).Children(func() {
					recorder.Recorder(recorder.Options{
						Phase: phase.Get, Appearance: recorder.Quiet, Size: recorder.SizeSmall,
						OnStart:   func() { phase.Set(recorder.Recording) },
						OnConfirm: func() {},
						OnCancel:  func() { phase.Set(recorder.Idle) },
					})
				})
			}, testkit.WithSize(400, 100), testkit.WithMode(tc.mode))
			h.SetLocale("en")

			bg := h.Image().RGBAAt(4, 4)
			group, ok := h.AccessByRole(ui.RoleGroup, "Voice recorder")
			if !ok {
				t.Fatal("missing recorder group")
			}
			edgeX := int(group.Bounds.X + group.Bounds.W/2)
			edgeY := int(group.Bounds.Y + 1)
			if got := h.Image().RGBAAt(edgeX, edgeY); got != bg {
				t.Fatalf("idle Quiet painted an outer border/fill at (%d,%d): got=%v bg=%v", edgeX, edgeY, got, bg)
			}

			mic, _ := h.Find("Start recording")
			h.MoveTo(pt(mic.X+mic.W/2, mic.Y+mic.H/2))
			h.Frame()
			hoverSample := h.Image().RGBAAt(int(mic.X+mic.W/2), int(mic.Y+2))
			if hoverSample == bg {
				t.Fatalf("hovered idle Quiet did not show hover face: sample=%v bg=%v", hoverSample, bg)
			}
			h.MoveTo(pt(4, 4))
			h.Frame()
			if cleared := h.Image().RGBAAt(int(mic.X+mic.W/2), int(mic.Y+2)); cleared != bg {
				t.Fatalf("leaving idle Quiet left hover fill behind: got=%v bg=%v", cleared, bg)
			}

			if err := h.Click("Start recording"); err != nil {
				t.Fatal(err)
			}
			h.MoveTo(pt(4, 4))
			h.Advance(time.Second)
			expanded, _ := h.AccessByRole(ui.RoleGroup, "Voice recorder")
			midX := int(expanded.Bounds.X + expanded.Bounds.W/2)
			midY := int(expanded.Bounds.Y + 3)
			topEdgeY := int(expanded.Bounds.Y)
			if fill := h.Image().RGBAAt(midX, midY); fill == bg {
				t.Fatalf("expanded Quiet did not paint a lifted capsule fill: fill=%v bg=%v", fill, bg)
			}
			if border := h.Image().RGBAAt(midX, topEdgeY); border == bg {
				t.Fatalf("expanded Quiet did not paint a capsule border: border=%v bg=%v", border, bg)
			}

			if err := h.Click("Cancel recording"); err != nil {
				t.Fatal(err)
			}
			h.MoveTo(pt(4, 4))
			h.Advance(time.Second)
			if frameActive(h) {
				t.Fatal("closed Quiet recorder kept requesting frames")
			}
			if after := h.Image().RGBAAt(edgeX, edgeY); after != bg {
				t.Fatalf("closed Quiet left residual border/fill: got=%v bg=%v", after, bg)
			}
		})
	}
}

func TestRecorderIdleMountHasNoFirstFrameOpacityFlash(t *testing.T) {
	for _, appearance := range []recorder.Appearance{recorder.Outline, recorder.Quiet} {
		t.Run(fmt.Sprint(appearance), func(t *testing.T) {
			h := testkit.New(t, func() {
				ui.Row().Style(
					s.Size(s.Fill), s.Background(s.Palette.Background),
					s.Padding(20), s.Justify(s.End), s.Align(s.Center),
				).Children(func() {
					recorder.Recorder(recorder.Options{
						Phase: constPhase(recorder.Idle), Appearance: appearance, Size: recorder.SizeSmall,
						Expansion: recorder.SlideLeft,
						OnStart:   func() {},
					})
				})
			}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")
			bg := h.Image().RGBAAt(4, 4)
			group, ok := h.AccessByRole(ui.RoleGroup, "Voice recorder")
			if !ok {
				t.Fatal("missing idle sliding recorder on first frame")
			}
			painted := false
			for y := int(group.Bounds.Y); y < int(group.Bounds.Y+group.Bounds.H); y++ {
				for x := int(group.Bounds.X); x < int(group.Bounds.X+group.Bounds.W); x++ {
					if h.Image().RGBAAt(x, y) != bg {
						painted = true
						break
					}
				}
				if painted {
					break
				}
			}
			if !painted {
				t.Fatal("idle sliding recorder flashed Opacity(0) on first frame")
			}
		})
	}
}

func TestRecorderSlideBoundsResizeRemeasuresAndSettles(t *testing.T) {
	phase := ui.NewSignal(recorder.Recording)
	bounds := ui.NewSignal(ui.Rect{X: 0, W: 560})
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill)).Children(func() {
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(func() float32 { b := bounds.Get(); return b.X + b.W - 36 }),
				s.Top(40),
			).Children(func() {
				recorder.Recorder(recorder.Options{
					Phase: phase.Get, Size: recorder.SizeMedium, Expansion: recorder.SlideAuto,
					SlideBounds: bounds.Get,
					OnStart:     func() { phase.Set(recorder.Recording) },
					OnConfirm:   func() {},
					OnCancel:    func() { phase.Set(recorder.Idle) },
				})
			})
		})
	}, testkit.WithSize(760, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(time.Millisecond)
	if frameActive(h) {
		t.Fatal("initial settled SlideBounds kept requesting frames")
	}
	cancel, _ := h.Find("Cancel recording")
	finish, _ := h.Find("Finish recording")
	if cancel.X >= finish.X || finish.X+finish.W-cancel.X < 250 {
		t.Fatalf("wide split pane did not expand leftward: cancel=%+v finish=%+v", cancel, finish)
	}

	bounds.Set(ui.Rect{X: 0, W: 160})
	h.Frame()
	h.Advance(time.Millisecond)
	cancel, _ = h.Find("Cancel recording")
	finish, _ = h.Find("Finish recording")
	bCur := bounds.Peek()
	if cancel.X < bCur.X-.1 || cancel.X+cancel.W > finish.X+.1 || finish.X+finish.W > bCur.X+bCur.W+.1 {
		t.Fatalf("shrunk SlideBounds left placement stale: cancel=%+v finish=%+v bounds=%+v", cancel, finish, bCur)
	}
	h.Advance(time.Second)
	if frameActive(h) {
		t.Fatal("SlideBounds remeasure did not settle")
	}

	// Nonfinite SlideBounds must normalize cleanly without causing a frame loop.
	bounds.Set(ui.Rect{X: float32(math.NaN()), W: 200})
	h.Frame()
	h.Advance(time.Millisecond)
	h.Advance(time.Second)
	if frameActive(h) {
		t.Fatal("nonfinite SlideBounds triggered a frame loop")
	}
}

func TestRecorderSlidingActiveZIndexOverlaysSiblings(t *testing.T) {
	phase := ui.NewSignal(recorder.Recording)
	canceled, siblingClicks := 0, 0
	siblingRed := s.Hex("#d03030")
	h := testkit.New(t, func() {
		ui.Row().Style(
			s.Size(s.Fill), s.Background(s.Palette.Background),
			s.Padding(20), s.Gap(8), s.Align(s.Center),
		).Children(func() {
			recorder.Recorder(recorder.Options{
				Phase: phase.Get, Size: recorder.SizeSmall, Expansion: recorder.SlideRight,
				Width:     200,
				OnConfirm: func() {},
				OnCancel:  func() { canceled++; phase.Set(recorder.Idle) },
			})
			ui.Button("Focused sibling").Style(
				s.Width(200), s.Height(28), s.ZIndex(1), s.Background(siblingRed),
			).OnClick(func() { siblingClicks++ })
		})
	}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(time.Millisecond)

	cancel, ok := h.Find("Cancel recording")
	if !ok {
		t.Fatal("missing Cancel recording button in expanded strip")
	}
	sampleX := int(cancel.X - 10)
	sampleY := int(cancel.Y + cancel.H/2)
	if px := h.Image().RGBAAt(sampleX, sampleY); px.R > 180 && px.G < 80 && px.B < 80 {
		t.Fatalf("ZIndex(1) sibling painted over active sliding capsule at (%d,%d): %v", sampleX, sampleY, px)
	}
	if err := h.Click("Cancel recording"); err != nil {
		t.Fatal(err)
	}
	if canceled != 1 || siblingClicks != 0 {
		t.Fatalf("ZIndex(1) sibling intercepted active strip click: canceled=%d siblingClicks=%d", canceled, siblingClicks)
	}
}

func TestRecorderPausesPaintWhenWindowInactiveHiddenOrOffscreen(t *testing.T) {
	t.Run("processing", func(t *testing.T) {
		top := ui.NewSignal(float32(10))
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(360), s.Height(60), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(10), s.Top(top)).Children(func() {
					recorder.Recorder(recorder.Options{
						Phase: constPhase(recorder.Processing), Size: recorder.SizeSmall,
						OnCancel: func() {},
					})
				})
			})
		}, testkit.WithSize(400, 120), testkit.WithMode(theme.AppearanceLight))
		h.SetLocale("en")
		h.Advance(time.Second)
		if !frameActive(h) {
			t.Fatal("visible active processing did not schedule frames")
		}

		for _, pause := range []func(){
			func() { h.SetWindowActive(false) },
			func() { h.SetWindowHidden(true) },
		} {
			pause()
			h.Advance(time.Second)
			still := bytes.Clone(h.Image().Pix)
			h.AssertBudget("processing-paused", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(time.Second)
			})
			if frameActive(h) || !bytes.Equal(still, h.Image().Pix) {
				t.Fatal("inactive or hidden processing continued painting")
			}
			h.SetWindowActive(true)
			h.SetWindowHidden(false)
			still = bytes.Clone(h.Image().Pix)
			h.Advance(200 * time.Millisecond)
			if !frameActive(h) || bytes.Equal(still, h.Image().Pix) {
				t.Fatal("restored window did not resume processing animation")
			}
		}

		top.Set(120)
		h.Frame()
		h.Advance(100 * time.Millisecond)
		still := bytes.Clone(h.Image().Pix)
		h.AssertBudget("processing-offscreen", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
			h.Advance(300 * time.Millisecond)
		})
		if frameActive(h) || !bytes.Equal(still, h.Image().Pix) {
			t.Fatal("offscreen processing kept requesting frames")
		}
		top.Set(10)
		h.Frame()
		still = bytes.Clone(h.Image().Pix)
		h.Advance(200 * time.Millisecond)
		if !frameActive(h) || bytes.Equal(still, h.Image().Pix) {
			t.Fatal("returning onscreen processing did not resume paint")
		}
	})

	t.Run("waveform", func(t *testing.T) {
		top := ui.NewSignal(float32(10))
		samples := ui.NewSignalFunc([]float32{.2, .8, .4, 1}, nil)
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(360), s.Height(60), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(10), s.Top(top)).Children(func() {
					recorder.Recorder(recorder.Options{
						Phase: constPhase(recorder.Recording), Size: recorder.SizeMedium,
						Samples: samples.Get,
					})
				})
			})
		}, testkit.WithSize(400, 120), testkit.WithMode(theme.AppearanceLight))
		h.Advance(time.Second)

		h.SetWindowActive(false)
		samples.Set([]float32{1, .1, .9, .2})
		h.Frame()
		if frameActive(h) {
			t.Fatal("inactive window waveform scheduled animation frames")
		}
		h.SetWindowActive(true)
		h.Advance(time.Second)

		h.SetWindowHidden(true)
		samples.Set([]float32{.3, .9, .2, .8})
		h.Frame()
		if frameActive(h) {
			t.Fatal("hidden window waveform scheduled animation frames")
		}
		h.SetWindowHidden(false)
		h.Advance(time.Second)

		top.Set(120)
		h.Frame()
		samples.Set([]float32{.9, .2, .8, .1})
		h.Frame()
		if frameActive(h) {
			t.Fatal("offscreen waveform scheduled animation frames")
		}

		top.Set(10)
		h.Frame()
		samples.Set([]float32{.1, .9, .3, .7})
		h.Frame()
		if !frameActive(h) {
			t.Fatal("onscreen waveform did not animate after returning into view")
		}
		h.Advance(time.Second)
		if frameActive(h) {
			t.Fatal("onscreen waveform did not settle")
		}
	})
}

func TestRecorderSlideAutoRepositionedKeepsCancelVisible(t *testing.T) {
	phase := ui.NewSignal(recorder.Recording)
	align := ui.NewSignal(s.End)
	h := testkit.New(t, func() {
		ui.Row().Style(
			s.Width(s.Percent(100)), s.Height(100), s.Padding(10),
			s.Justify(align), s.Align(s.Center),
		).Children(func() {
			recorder.Recorder(recorder.Options{
				Phase: phase.Get, Expansion: recorder.SlideAuto,
				OnStart:   func() { phase.Set(recorder.Recording) },
				OnConfirm: func() {},
				OnCancel:  func() { phase.Set(recorder.Idle) },
			})
		})
	}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(time.Millisecond)

	cancel, okC := h.Find("Cancel recording")
	finish, okF := h.Find("Finish recording")
	if !okC || !okF || cancel.X >= finish.X || cancel.X < 0 {
		t.Fatalf("initial right-edge SlideAuto layout unexpected: cancel=%+v finish=%+v", cancel, finish)
	}

	align.Set(s.Start)
	h.Frame()
	h.Frame()

	cancel, okC = h.Find("Cancel recording")
	finish, okF = h.Find("Finish recording")
	if !okC || !okF {
		t.Fatalf("actions missing after moving active recorder: okC=%v okF=%v", okC, okF)
	}
	if cancel.X < 0 || cancel.X+cancel.W > 420 || cancel.W <= 0 || cancel.X <= finish.X {
		t.Fatalf("moving active SlideAuto recorder hid or failed to flip Cancel: cancel=%+v finish=%+v", cancel, finish)
	}
	if frameActive(h) {
		t.Fatalf("repositioned reduced-motion recorder did not settle: animating=%v frameReq=%v timers=%d", h.Animating(), h.FrameRequested(), h.Timers())
	}
	if err := h.Click("Cancel recording"); err != nil {
		t.Fatalf("Cancel not clickable after moving active recorder: %v", err)
	}
	if phase.Peek() != recorder.Idle {
		t.Fatal("clicking Cancel after repositioning did not cancel recording")
	}
}

func TestRecorderAncestorDisableSettlesActiveForms(t *testing.T) {
	for _, expansion := range []recorder.Expansion{recorder.Centered, recorder.SlideLeft} {
		for _, phase := range []recorder.Phase{recorder.Recording, recorder.Processing} {
			t.Run(fmt.Sprintf("exp=%d/phase=%d", expansion, phase), func(t *testing.T) {
				disabled := ui.NewSignal(false)
				current := ui.NewSignal(recorder.Idle)
				cancels := 0
				samples := ui.NewSignalFunc([]float32{.2, .3, .4}, nil)
				h := testkit.New(t, func() {
					ui.Row().Style(s.Padding(24, 360)).Disabled(disabled).Children(func() {
						recorder.Recorder(recorder.Options{
							Expansion: expansion, Phase: current.Get, Samples: samples.Get,
							OnCancel: func() { cancels++ },
						})
					})
				}, testkit.WithSize(900, 100), testkit.WithMode(theme.AppearanceLight))
				h.Advance(time.Millisecond)
				current.Set(phase)
				h.Frame()
				if !frameActive(h) {
					t.Fatalf("phase %v in form %v did not animate", phase, expansion)
				}
				disabled.Set(true)
				h.Frame()
				h.Advance(100 * time.Millisecond)
				if frameActive(h) {
					t.Fatalf("disabled phase %v form %v kept requesting frames", phase, expansion)
				}
				still := bytes.Clone(h.Image().Pix)
				h.Advance(200 * time.Millisecond)
				if !bytes.Equal(still, h.Image().Pix) {
					t.Fatal("disabled recorder continued to paint active feedback")
				}
				h.Key(0, ui.KeyEscape)
				if cancels != 0 {
					t.Fatal("unavailable recorder consumed Escape")
				}
				disabled.Set(false)
				samples.Set(append(slices.Clone(samples.Peek()), .8))
				h.Frame()
				before := bytes.Clone(h.Image().Pix)
				h.Advance(200 * time.Millisecond)
				if bytes.Equal(before, h.Image().Pix) {
					t.Fatalf("enabled phase %v form %v did not resume feedback", phase, expansion)
				}
			})
		}
	}
}

func TestCenteredRecorderUsesCommittedParentWidth(t *testing.T) {
	width := ui.NewSignal(float32(320))
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(width)).Children(func() {
			recorder.Recorder(recorder.Options{
				Width: 320, Phase: constPhase(recorder.Processing), Elapsed: constDur(7 * time.Second), BusyLabel: prop.Str("Transcribing"),
				OnCancel: func() {},
			})
		})
	}, testkit.WithSize(1000, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	if !h.HasText("0:07") || !h.HasText("Transcribing") {
		t.Fatal("wide recorder omitted its feedback")
	}
	width.Set(100)
	h.Frame()
	h.Frame()
	if h.HasText("0:07") || h.HasText("Transcribing") || frameActive(h) {
		t.Fatalf("100 DIP recorder retained feedback or a pending layout: %v", h.Texts())
	}
	width.Set(320)
	h.Frame()
	h.Frame()
	if !h.HasText("0:07") || !h.HasText("Transcribing") || frameActive(h) {
		t.Fatal("widening did not restore and settle feedback")
	}
}

func TestRecorderProcessingShimmerShortCJKAndRTL(t *testing.T) {
	for _, tc := range []struct {
		name  string
		label string
		dir   ui.Direction
		mode  theme.AppearanceMode
	}{
		{"zh-dark", "转写中…", ui.LeftToRight, theme.AppearanceDark},
		{"zh-short-light", "处理", ui.LeftToRight, theme.AppearanceLight},
		{"zh-oled", "思考中…", ui.LeftToRight, theme.AppearanceBlack},
		{"rtl-dark", "جاري التفريغ…", ui.RightToLeft, theme.AppearanceDark},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			h := testkit.New(t, func() {
				ui.Row().Direction(tc.dir).Style(
					s.Size(s.Fill), s.Background(app.Theme.Background),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					recorder.Recorder(recorder.Options{
						Phase:     constPhase(recorder.Processing),
						Elapsed:   constDur(4 * time.Second),
						BusyLabel: prop.Str(tc.label),
						OnCancel:  func() {},
					})
				})
			}, testkit.WithSize(360, 88), testkit.WithMode(tc.mode))

			status, ok := h.AccessByRole(ui.RoleStatus, tc.label)
			if !ok || !status.Busy {
				t.Fatalf("missing busy status label %q", tc.label)
			}
			h.Advance(450 * time.Millisecond)
			before := bytes.Clone(h.Image().Pix)
			h.AssertBudget("processing-shimmer-cjk-rtl", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(220 * time.Millisecond)
			})
			if bytes.Equal(before, h.Image().Pix) {
				t.Fatalf("processing shimmer for %q did not animate", tc.label)
			}
		})
	}
}

func TestRecorderRTLStripKeepsPhysicalOrder(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Row().Direction(ui.RightToLeft).Style(
			s.Size(s.Fill), s.Padding(16), s.Justify(s.End), s.Align(s.Center),
		).Children(func() {
			recorder.Recorder(recorder.Options{
				Phase:     constPhase(recorder.Recording),
				Expansion: recorder.SlideRight,
				Elapsed:   constDur(3 * time.Second),
				Samples:   constSamples([]float32{0.3, 0.7, 0.5}),
				OnCancel:  func() {},
				OnConfirm: func() {},
			})
		})
	}, testkit.WithSize(420, 96), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(time.Millisecond)

	confirmBtn, ok := h.AccessByRole(ui.RoleButton, "Finish recording")
	if !ok {
		t.Fatal("missing confirm button")
	}
	cancelBtn, ok := h.AccessByRole(ui.RoleButton, "Cancel recording")
	if !ok {
		t.Fatal("missing cancel button")
	}
	if cancelBtn.Bounds.X <= confirmBtn.Bounds.X {
		t.Fatalf("SlideRight strip reversed in RTL: confirm=%+v cancel=%+v", confirmBtn.Bounds, cancelBtn.Bounds)
	}
}

func TestRecorderWaveformRapidABABeforePaintSkipsStaleB(t *testing.T) {
	sampleA := []float32{0.12, 0.12, 0.12, 0.12, 0.12, 0.12}
	sampleB := []float32{0.95, 0.95, 0.95, 0.95, 0.95, 0.95}
	samples := ui.NewSignalFunc(sampleA, nil)

	h := testkit.New(t, func() {
		recorder.Recorder(recorder.Options{
			Phase:     constPhase(recorder.Recording),
			Samples:   samples.Get,
			Elapsed:   constDur(5 * time.Second),
			OnCancel:  func() {},
			OnConfirm: func() {},
		})
	}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight))
	h.SettleMotion(2 * time.Second)
	if frameActive(h) {
		t.Fatal("settled waveform unexpectedly kept requesting frames")
	}
	settledA := bytes.Clone(h.Image().Pix)

	// Rapid A -> B -> A transition before paint must clear stale pending B and
	// schedule zero animation frames.
	samples.Set(sampleB)
	samples.Set(sampleA)
	h.Frame()
	if frameActive(h) {
		t.Fatal("rapid A -> B -> A update before paint animated stale B")
	}
	if !bytes.Equal(h.Image().Pix, settledA) {
		t.Fatal("rapid A -> B -> A update before paint painted stale B pixels")
	}
	h.AssertClean()
}

func TestRecorderReduceDuringWaveformMorph(t *testing.T) {
	for _, source := range []string{"theme", "policy"} {
		t.Run(source, func(t *testing.T) {
			samples := ui.NewSignalFunc([]float32{0}, nil)
			reduced := ui.NewSignal(false)
			h := testkit.New(t, func() {
				// Leave enough time between ticks to observe the policy change alone.
				motion.Adopt(func() motion.Policy {
					return motion.Policy{MaxFPS: 25, ReduceMotion: source == "policy" && reduced.Get()}
				})
				draw := func() {
					recorder.Recorder(recorder.Options{Phase: constPhase(recorder.Recording), Samples: samples.Get})
				}
				if source == "theme" {
					theme.WithReducedMotion(reduced, draw)
				} else {
					draw()
				}
			}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight))
			h.Advance(time.Second)
			silent := bytes.Clone(h.Image().Pix)
			samples.Set([]float32{1})
			h.Frame()
			h.Advance(time.Second)
			loud := bytes.Clone(h.Image().Pix)
			samples.Set([]float32{0})
			h.Frame()
			h.Advance(40 * time.Millisecond)
			if bytes.Equal(h.Image().Pix, silent) || bytes.Equal(h.Image().Pix, loud) {
				t.Fatal("expected intermediate waveform")
			}
			if delay, ok := h.NextTimer(); !ok || delay <= 16*time.Millisecond {
				t.Fatalf("next repaint due in %v, pending %t", delay, ok)
			}
			reduced.Set(true)
			h.Frame()
			if !bytes.Equal(h.Image().Pix, silent) {
				t.Fatal("reduced motion did not repaint the target before the next tick")
			}
			if frameActive(h) {
				t.Fatal("reduced motion kept requesting frames")
			}
		})
	}
}

func TestAsyncRecorder(t *testing.T) {
	for _, mode := range []recorder.Expansion{recorder.Centered, recorder.InPlace} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			var src *ui.AsyncSource[recorder.Phase]
			h := testkit.New(t, func() {
				phase, supply := ui.NewAsyncSource[recorder.Phase]()
				src = supply
				recorder.Recorder(recorder.Options{Phase: phase.Get, Expansion: mode, OnStart: func() {}, OnConfirm: func() {}})
			}, testkit.WithReduceMotion(true))
			h.Frame()
			src.Resolve(recorder.Recording)
			h.Frame()
			h.Frame()
			first := bytes.Clone(h.Image().Pix)
			src.Resolve(recorder.Idle)
			h.Frame()
			src.Resolve(recorder.Recording)
			h.Frame()
			h.Frame()
			if !bytes.Equal(first, h.Image().Pix) {
				t.Fatal("first recording differs from subsequent recording")
			}
		})
	}
}
