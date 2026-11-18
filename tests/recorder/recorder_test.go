package recorder_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRecorderControlledActionsKeyboardAndFocus(t *testing.T) {
	phase := recorder.Idle
	starts, finishes, cancels := 0, 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).FillWidth().Padding(20).Children(func() {
			c.Key("voice")
			recorder.Recorder(c, recorder.RecorderOptions{
				Phase: phase, Elapsed: 65 * time.Second,
				OnStart:   func() { starts++; phase = recorder.Recording },
				OnConfirm: func() { finishes++; phase = recorder.Processing },
				OnCancel:  func() { cancels++; phase = recorder.Idle },
			})
		})
	}, 400, 120)
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Start recording") {
		t.Fatal("microphone is not keyboard reachable")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if starts != 1 || phase != recorder.Recording || !tt.Focused("Cancel recording") {
		t.Fatalf("opening lost native focus or repeated action: phase=%v starts=%d focused=%t", phase, starts, tt.Focused("Cancel recording"))
	}
	if !tt.HasText("1:05") {
		t.Fatal("elapsed reading did not follow the supplied duration")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Finish recording") {
		t.Fatal("finish is not next in the strip's tab order")
	}
	tt.Key(0, ui.KeySpace)
	tt.Advance(5 * time.Second)
	if phase != recorder.Processing || finishes != 1 || !tt.HasText("Processing") {
		t.Fatal("processing completed without a caller receipt")
	}
	finish, ok := tt.AccessByRole(ui.RoleButton, "Finish recording")
	if !ok || !finish.Disabled {
		t.Fatal("processing allowed another finish")
	}
	if err := tt.Click("Cancel recording"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if phase != recorder.Idle || cancels != 1 || !tt.Focused("Start recording") {
		t.Fatal("cancel did not return focus to the microphone")
	}
	tt.Key(0, ui.KeySpace)
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if phase != recorder.Idle || starts != 2 || cancels != 2 || finishes != 1 {
		t.Fatal("focused Escape did not cancel exactly the current recording")
	}
	if tt.FramePending() {
		t.Fatal("collapsed recorder kept requesting frames")
	}
}

func TestRecorderActionsAreIntentsAndDisabled(t *testing.T) {
	phase, disabled, shown := recorder.Idle, false, true
	calls := 0
	var start func()
	start = func() { calls++ }
	tt := ui.NewTester(func(c *ui.Context) {
		if shown {
			recorder.Recorder(c, recorder.RecorderOptions{Phase: phase, Disabled: disabled, OnStart: start,
				OnCancel: func() { calls++ }, OnConfirm: func() { calls++ }})
		}
	}, 360, 100)
	tt.SetLocale("en")
	_ = tt.Click("Start recording")
	tt.Advance(time.Second)
	if phase != recorder.Idle || calls != 1 || tt.HasText("Finish recording") {
		t.Fatal("control invented host recording state")
	}
	disabled = true
	tt.Frame()
	_ = tt.Click("Start recording")
	if calls != 1 {
		t.Fatal("disabled microphone emitted an action")
	}
	disabled, phase = false, recorder.Recording
	tt.Frame()
	tt.Advance(time.Second)
	disabled = true
	tt.Frame()
	_ = tt.Click("Cancel recording")
	_ = tt.Click("Finish recording")
	tt.Key(0, ui.KeyEscape)
	shown = false
	tt.Frame()
	tt.Advance(time.Minute)
	if calls != 1 || phase != recorder.Recording {
		t.Fatal("disabled input or removal changed host capture")
	}
	shown, disabled, phase, start = true, false, recorder.Idle, nil
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "Start recording")
	if !ok || !info.Disabled {
		t.Fatal("nil start callback remained enabled")
	}
}

func TestRecorderNarrowGeometryAndInvalidSamples(t *testing.T) {
	for _, width := range []int{180, 240, 390, 820} {
		for _, appearance := range []recorder.Appearance{recorder.Outline, recorder.Soft} {
			t.Run(fmt.Sprintf("%d/%d", width, appearance), func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Row(c).FillWidth().Padding(10).Children(func() {
						recorder.Recorder(c, recorder.RecorderOptions{
							Phase: recorder.Recording, Appearance: appearance, ReduceMotion: true,
							Width: float32(math.NaN()), Elapsed: -time.Second,
							Samples:  []float32{-5, float32(math.NaN()), float32(math.Inf(1)), 4},
							OnCancel: func() {}, OnConfirm: func() {},
						})
					})
				}, width, 100)
				tt.SetLocale("en")
				left, a := tt.Find("Cancel recording")
				right, b := tt.Find("Finish recording")
				if !a || !b || left.W < 32 || right.W < 32 || left.X < 10 || right.X+right.W > float32(width-10)+1 || left.X+left.W > right.X {
					t.Fatalf("strip lost action geometry: cancel=%+v finish=%+v", left, right)
				}
				if !tt.HasText("0:00") {
					t.Fatal("negative elapsed time was not clamped")
				}
				tt.Advance(time.Second)
				if tt.FramePending() {
					t.Fatal("static reduced-motion samples requested frames")
				}
			})
		}
	}
}

func TestRecorderHonorsFiniteWidth(t *testing.T) {
	for _, width := range []float32{160, 220, 400} {
		tt := ui.NewTester(func(c *ui.Context) {
			recorder.Recorder(c, recorder.RecorderOptions{Phase: recorder.Recording, Width: width, ReduceMotion: true})
		}, 760, 100)
		tt.SetLocale("en")
		group, ok := tt.AccessByRole(ui.RoleGroup, "Voice recorder")
		if !ok || group.Bounds.W != width {
			t.Fatalf("finite width %v was replaced by the default: %+v", width, group.Bounds)
		}
	}
}

func TestRecorderPaintInterpolationSettlesWithoutBuilds(t *testing.T) {
	samples, builds := []float32{.2, .8, .4, 1}, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		recorder.Recorder(c, recorder.RecorderOptions{Phase: recorder.Recording, Samples: samples})
	}, 360, 100)
	tt.Advance(time.Second)
	samples = []float32{1, .1, .9, .2}
	tt.Frame()
	before, count := bytes.Clone(tt.Image().Pix), builds
	tt.Advance(50 * time.Millisecond)
	if builds != count || bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("sample smoothing must repaint without rebuilding the host")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("sample interpolation did not settle")
	}
	samples[0] = 0
	before = bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("paint retained caller's mutable sample slice")
	}
}

func TestRecorderHistoryPeakMovesWithoutChangingHeight(t *testing.T) {
	for _, count := range []int{20, 56} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			samples := make([]float32, count)
			samples[count-8] = .8
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				recorder.Recorder(c, recorder.RecorderOptions{Phase: recorder.Recording, Samples: samples[:]})
			}, 360, 100)
			tt.Advance(time.Second)
			peak := func() float64 {
				t.Helper()
				sum, count := 0, 0
				for x := 70; x < 230; x++ {
					pixel := tt.Image().RGBAAt(x, 12)
					if pixel.R < 80 && pixel.G < 80 && pixel.B < 80 {
						sum += x
						count++
					}
				}
				if count == 0 {
					t.Fatal("the captured peak lost its height during a history shift")
				}
				return float64(sum) / float64(count)
			}
			initial := peak()
			copy(samples[:], samples[1:])
			samples[count-1] = 0
			tt.Frame()
			tt.Advance(30 * time.Millisecond)
			moving := peak()
			if moving >= initial || moving <= initial-4 {
				t.Fatalf("peak jumped between slots instead of travelling: before=%v during=%v", initial, moving)
			}
			copy(samples[:], samples[1:])
			samples[count-1] = 0
			tt.Frame()
			if resumed := peak(); math.Abs(resumed-moving) > .6 {
				t.Fatalf("a following sample snapped the travelling peak: before=%v after=%v", moving, resumed)
			}
			tt.Advance(time.Second)
			if final := peak(); math.Abs(final-(initial-8)) > .6 || tt.FramePending() {
				t.Fatalf("history did not land two columns left and settle: before=%v after=%v", initial, final)
			}

		})
	}
}

func TestRecorderSilenceRailStaysStill(t *testing.T) {
	samples := []float32{.02, .04, .03}
	tt := ui.NewTester(func(c *ui.Context) {
		recorder.Recorder(c, recorder.RecorderOptions{Phase: recorder.Recording, Samples: samples})
	}, 360, 100)
	tt.Advance(time.Second)
	before := bytes.Clone(tt.Image().Pix)
	samples = []float32{.04, .03, .05}
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("sub-visible amplitudes made the silence rail move or flicker")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("a settled silence rail kept requesting frames")
	}
}

func TestRecorderBatchedHistoryKeepsScrollSpeed(t *testing.T) {
	const scale = 4
	samples := make([]float32, 56)
	samples[40] = .8
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		recorder.Recorder(c, recorder.RecorderOptions{Phase: recorder.Recording, Samples: samples})
	}, 360, 100)
	tt.SetScale(scale)
	tt.Advance(time.Second)
	appendSamples := func(count int) {
		copy(samples, samples[count:])
		clear(samples[len(samples)-count:])
		tt.Frame()
	}
	peak := func() float64 {
		t.Helper()
		tt.Frame()
		img := tt.Image()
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
		tt.Advance(70 * time.Millisecond)
		appendSamples(1)
	}
	before := peak()
	tt.Advance(48 * time.Millisecond)
	normal := before - peak()
	tt.Advance(22 * time.Millisecond)
	appendSamples(2)
	before = peak()
	tt.Advance(48 * time.Millisecond)
	batched := before - peak()
	t.Logf("trace travel over 48ms: normal=%v batched=%v DIPs", normal, batched)
	// Four device pixels per DIP bound software-raster rounding error.
	if normal <= 1 || math.Abs(batched-normal) > .6 {
		t.Fatalf("packet size changed the trace speed abruptly: normal=%v batched=%v", normal, batched)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("stopped history kept scrolling")
	}
}

func TestRecorderSystemReducedMotionAndIndependentInstances(t *testing.T) {
	phase := recorder.Idle
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			c.Key("one")
			recorder.Recorder(c, recorder.RecorderOptions{Phase: phase, StartLabel: "First", OnStart: func() { phase = recorder.Processing }})
			c.Key("two")
			recorder.Recorder(c, recorder.RecorderOptions{StartLabel: "Second", OnStart: func() {}})
		})
	}, 400, 160, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	_ = tt.Click("First")
	tt.Advance(time.Second)
	if _, ok := tt.Find("Second"); !ok || tt.FramePending() {
		t.Fatal("reduced processing animated or changed the independent recorder")
	}
}

func TestRecorderSlideLeftKeepsAnchorAndNeighborFixed(t *testing.T) {
	for _, width := range []int{300, 760} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			phase := recorder.Idle
			samples := []float32{.2, .8, .4, .9}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).FillWidth().Height(80).Padding(20).Justify(ui.End).AlignItems(ui.Center).Children(func() {
					ui.Button(c, "Neighbor")
					c.Key("voice")
					recorder.Recorder(c, recorder.RecorderOptions{
						Phase: phase, Expansion: recorder.SlideLeft, Width: min(320, float32(width-40)), Samples: samples,
						OnStart:   func() { phase = recorder.Recording },
						OnCancel:  func() { phase = recorder.Idle; samples = nil },
						OnConfirm: func() { phase = recorder.Processing },
					})
				})
			}, width, 120)
			tt.SetLocale("en")
			mic, _ := tt.Find("Start recording")
			anchor, _ := tt.AccessByRole(ui.RoleGroup, "Voice recorder")
			neighbor, _ := tt.Find("Neighbor")
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			for _, step := range []time.Duration{16, 32, 64, 120, 300} {
				tt.Advance(step * time.Millisecond)
				current, _ := tt.AccessByRole(ui.RoleGroup, "Voice recorder")
				done, ok := tt.Find("Finish recording")
				other, _ := tt.Find("Neighbor")
				if current.Bounds != anchor.Bounds || other != neighbor || !ok || math.Abs(float64(done.X+done.W/2-mic.X-mic.W/2)) > .1 {
					t.Fatalf("microphone anchor or neighboring layout moved: anchor=%+v current=%+v done=%+v neighbor=%+v", anchor.Bounds, current.Bounds, done, other)
				}
			}
			cancel, _ := tt.Find("Cancel recording")
			if cancel.X >= anchor.Bounds.X {
				t.Fatal("strip was not revealed outside the 40-DIP anchor slot")
			}
			if err := tt.Click("Cancel recording"); err != nil {
				t.Fatal(err)
			}
			if phase != recorder.Idle {
				t.Fatal("revealed action outside the slot did not receive input")
			}
			tt.Advance(60 * time.Millisecond)
			if _, ok := tt.AccessByRole(ui.RoleButton, "Cancel recording"); ok {
				t.Fatal("exit content remained an accessible active control")
			}
			current, _ := tt.Find("Start recording")
			if math.Abs(float64(current.X+current.W/2-mic.X-mic.W/2)) > .1 {
				t.Fatal("microphone moved while sliding back")
			}
			if err := tt.Click("Start recording"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if phase != recorder.Recording {
				t.Fatal("closing slide could not reverse")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			if phase != recorder.Idle || !tt.Focused("Start recording") || tt.FramePending() {
				t.Fatal("reversed slide failed to cancel and settle")
			}
		})
	}
}

func TestRecorderAnchorTooltipWaitsForPointerReentry(t *testing.T) {
	phase := recorder.Idle
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).FillWidth().Height(120).Padding(20).Justify(ui.End).AlignItems(ui.Center).Children(func() {
			recorder.Recorder(c, recorder.RecorderOptions{
				Phase: phase, Expansion: recorder.SlideLeft,
				OnStart: func() { phase = recorder.Recording }, OnConfirm: func() {}, OnCancel: func() {},
			})
		})
	}, 400, 160)
	tt.SetLocale("en")
	mic, _ := tt.Find("Start recording")
	x, y := mic.X+mic.W/2, mic.Y+mic.H/2
	tt.Move(x, y)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("idle microphone did not show its ordinary hover tooltip")
	}
	if err := tt.Click("Start recording"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("new finish tooltip appeared under the stationary pointer")
	}
	finish, ok := tt.AccessByRole(ui.RoleButton, "Finish recording")
	if !ok || finish.Description != "Finish recording" {
		t.Fatal("suppressing the visual tooltip lost the action's accessible description")
	}
	tt.Move(0, 0)
	tt.Move(x, y)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("finish tooltip did not return after pointer reentry")
	}
	phase = recorder.Idle
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("returning microphone tooltip appeared under the stationary pointer")
	}
	tt.Move(0, 0)
	tt.Move(x, y)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("returning microphone lost its hover tooltip")
	}
}

func TestRecorderProcessingFeedbackOnlyRepaintsAndRespectsReducedMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprint(reduced), func(t *testing.T) {
			phase, builds := recorder.Recording, 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				recorder.Recorder(c, recorder.RecorderOptions{
					Phase: phase, ReduceMotion: reduced, OnConfirm: func() { phase = recorder.Processing }, OnCancel: func() {},
				})
			}, 360, 100)
			tt.SetLocale("en")
			tt.Advance(time.Second)
			if err := tt.Click("Finish recording"); err != nil {
				t.Fatal(err)
			}
			tt.Move(350, 90)
			tt.Advance(time.Second)
			finish, ok := tt.AccessByRole(ui.RoleButton, "Finish recording")
			if !ok || !finish.Disabled || !finish.Busy || !tt.HasText("Processing") {
				t.Fatal("processing lost its disabled busy action or status label")
			}
			before, count := bytes.Clone(tt.Image().Pix), builds
			tt.Advance(200 * time.Millisecond)
			if builds != count || phase != recorder.Processing {
				t.Fatal("processing feedback rebuilt the caller or invented completion")
			}
			if same := bytes.Equal(before, tt.Image().Pix); same != reduced || tt.FramePending() == reduced {
				t.Fatal("processing paint did not follow the reduced-motion preference")
			}
			phase = recorder.Idle
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("processing feedback kept requesting frames after closing")
			}
		})
	}
}

func TestRecorderAutoPlacementKeepsActionsInsideArea(t *testing.T) {
	for _, width := range []int{160, 300, 760} {
		for _, align := range []ui.Align{ui.Start, ui.Center, ui.End} {
			t.Run(fmt.Sprintf("%d/%d", width, align), func(t *testing.T) {
				phase := recorder.Idle
				tt := ui.NewTester(func(c *ui.Context) {
					area := ui.Row(c).FillWidth().Height(100).Padding(10).Justify(align).AlignItems(ui.Center)
					area.Children(func() {
						recorder.Recorder(c, recorder.RecorderOptions{
							Phase: phase, Expansion: recorder.SlideAuto, SlideBounds: ui.Rect{X: 10, W: float32(width - 20)},
							OnStart: func() { phase = recorder.Recording }, OnConfirm: func() { phase = recorder.Processing }, OnCancel: func() { phase = recorder.Idle },
						})
					})
				}, width, 140)
				tt.SetLocale("en")
				tt.Advance(time.Millisecond)
				mic, _ := tt.Find("Start recording")
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyEnter)
				tt.Advance(time.Second)
				finish, ok := tt.Find("Finish recording")
				cancel, present := tt.Find("Cancel recording")
				if !ok || !present || math.Abs(float64(finish.X+finish.W/2-mic.X-mic.W/2)) > .1 || finish.Y != mic.Y {
					t.Fatalf("automatic reveal moved the anchor: mic=%+v finish=%+v", mic, finish)
				}
				if cancel.X < 10 || cancel.X+cancel.W > float32(width-10) || cancel.W < 32 || cancel.X < finish.X+finish.W && cancel.X+cancel.W > finish.X {
					t.Fatalf("automatic reveal clipped or overlapped actions: cancel=%+v finish=%+v", cancel, finish)
				}
				if (cancel.X > finish.X) != (align == ui.Start) {
					t.Fatal("automatic reveal did not select the available side")
				}
				if !tt.Focused("Cancel recording") {
					t.Fatal("opening lost trigger focus")
				}
				if err := tt.Click("Finish recording"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(time.Second)
				if phase != recorder.Processing {
					t.Fatal("finish was not usable outside the anchor slot")
				}
				if err := tt.Click("Cancel recording"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(40 * time.Millisecond)
				if err := tt.Click("Start recording"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(time.Second)
				tt.Key(0, ui.KeyEscape)
				tt.Advance(time.Second)
				if phase != recorder.Idle || !tt.Focused("Start recording") || tt.FramePending() {
					t.Fatal("reversed reveal lost Escape, focus or settling")
				}
			})
		}
	}
}

func TestRecorderRightSlideAndAutoResize(t *testing.T) {
	for _, expansion := range []recorder.Expansion{recorder.SlideLeft, recorder.SlideRight, recorder.SlideAuto} {
		t.Run(fmt.Sprint(expansion), func(t *testing.T) {
			phase := recorder.Idle
			tt := ui.NewTester(func(c *ui.Context) {
				area := ui.Row(c).FillWidth().Height(100).Padding(10).Justify(ui.Start).AlignItems(ui.Center)
				area.Children(func() {
					recorder.Recorder(c, recorder.RecorderOptions{Phase: phase, Expansion: expansion, SlideBounds: ui.Rect{X: area.Bounds().X + 10, W: area.Bounds().W - 20}, OnStart: func() { phase = recorder.Recording }, OnCancel: func() { phase = recorder.Idle }, OnConfirm: func() {}})
				})
			}, 760, 140)
			tt.SetLocale("en")
			if err := tt.Click("Start recording"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			tt.SetSize(180, 140)
			tt.Advance(time.Second)
			finish, _ := tt.Find("Finish recording")
			cancel, _ := tt.Find("Cancel recording")
			if cancel.X <= finish.X || cancel.X+cancel.W > 170.1 {
				t.Fatalf("resizing clipped the rightward reveal: %+v", cancel)
			}
			if err := tt.Click("Cancel recording"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("resized recorder kept polling geometry")
			}
		})
	}
}

func TestRecorderAutoInitialActiveMountAndStableDirection(t *testing.T) {
	phase, align := recorder.Recording, ui.Start
	tt := ui.NewTester(func(c *ui.Context) {
		area := ui.Row(c).FillWidth().Height(100).Padding(10).Justify(align).AlignItems(ui.Center)
		area.Children(func() {
			recorder.Recorder(c, recorder.RecorderOptions{
				Phase: phase, Expansion: recorder.SlideAuto, ReduceMotion: true,
				ConfirmLabel: "Finish", CancelLabel: "Cancel", StartLabel: "Start",
				OnStart: func() { phase = recorder.Recording }, OnConfirm: func() {}, OnCancel: func() { phase = recorder.Idle },
			})
		})
	}, 760, 140)
	tt.Advance(time.Millisecond)
	finish, _ := tt.Find("Finish")
	cancel, _ := tt.Find("Cancel")
	if cancel.X <= finish.X {
		t.Fatal("initial active mount did not measure the available side")
	}
	align = ui.Center
	tt.Frame()
	tt.Frame() // Bounds use the committed frame after the parent repositions.
	finish, _ = tt.Find("Finish")
	cancel, _ = tt.Find("Cancel")
	if cancel.X <= finish.X {
		t.Fatal("recording flipped direction while its chosen side still fit")
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Millisecond)
	if err := tt.Click("Start"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Millisecond)
	finish, _ = tt.Find("Finish")
	cancel, _ = tt.Find("Cancel")
	if cancel.X >= finish.X {
		t.Fatal("next recording did not reconsider placement")
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("reduced recorder kept measuring after returning idle")
	}
}

func TestRecorderKeyboardHandoffWithUnavailableActions(t *testing.T) {
	t.Run("processing", func(t *testing.T) {
		phase, cancels := recorder.Idle, 0
		tt := ui.NewTester(func(c *ui.Context) {
			recorder.Recorder(c, recorder.RecorderOptions{
				Phase: phase, ReduceMotion: true,
				OnStart:   func() { phase = recorder.Recording },
				OnConfirm: func() { phase = recorder.Processing },
				OnCancel:  func() { phase = recorder.Idle; cancels++ },
			})
		}, 360, 100)
		tt.SetLocale("en")
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Finish recording") {
			t.Fatal("finish did not receive keyboard focus")
		}
		tt.Key(0, ui.KeyEnter)
		if phase != recorder.Processing || !tt.Focused("Cancel recording") {
			t.Error("processing lost focus when Finish became disabled")
		}
		tt.Key(0, ui.KeyEscape)
		if cancels != 1 || phase != recorder.Idle || !tt.Focused("Start recording") {
			t.Fatal("Escape could not cancel processing and restore trigger focus")
		}
	})
	t.Run("no Cancel", func(t *testing.T) {
		phase := recorder.Idle
		var cancel func()
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Children(func() {
				recorder.Recorder(c, recorder.RecorderOptions{
					Phase: phase, ReduceMotion: true, OnCancel: cancel,
					OnStart:   func() { phase = recorder.Recording },
					OnConfirm: func() { phase = recorder.Idle },
				})
				ui.Button(c, "Outside")
			})
		}, 360, 120)
		tt.SetLocale("en")
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		if !tt.Focused("Finish recording") {
			t.Error("opening did not focus the enabled Finish action")
		}
		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		cancel = func() { phase = recorder.Idle }
		tt.Frame()
		if !tt.Focused("Outside") {
			t.Fatal("enabling Cancel stole focus via an old request")
		}
	})
}

func TestRecorderReopeningDropsPreviousWaveform(t *testing.T) {
	phase, samples := recorder.Recording, make([]float32, 20)
	samples[12] = .8
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		recorder.Recorder(c, recorder.RecorderOptions{Phase: phase, Samples: samples})
	}, 360, 100)
	peak := func() bool {
		for x := 65; x < 250; x++ {
			if tt.Image().RGBAAt(x, 12).R < 180 {
				return true
			}
		}
		return false
	}
	if !peak() {
		t.Fatal("fixture waveform did not paint its peak")
	}
	clear(samples)
	phase, samples = recorder.Idle, nil
	tt.Frame()
	if !peak() {
		t.Fatal("closing did not retain the previous waveform snapshot")
	}
	phase = recorder.Recording
	tt.Frame()
	if peak() {
		t.Fatal("reopening showed the previous capture's peak in the new empty history")
	}
}

func TestRecorderReducedMotionToggleKeepsSettledWidth(t *testing.T) {
	phase, reduced := recorder.Idle, false
	tt := ui.NewTester(func(c *ui.Context) {
		recorder.Recorder(c, recorder.RecorderOptions{Phase: phase, ReduceMotion: reduced})
	}, 360, 100)
	tt.SetLocale("en")
	phase, reduced = recorder.Recording, true
	tt.Frame()
	expanded, ok := tt.AccessByRole(ui.RoleGroup, "Voice recorder")
	if !ok || expanded.Bounds.W != 320 {
		t.Fatal("reduced-motion recording did not expand immediately")
	}
	reduced = false
	tt.Frame()
	current, _ := tt.AccessByRole(ui.RoleGroup, "Voice recorder")
	if current.Bounds != expanded.Bounds || tt.FramePending() {
		t.Fatal("re-enabling motion replayed an already completed expansion")
	}
}

func TestRecorderPhaseSwapDoesNotTransferPointerPress(t *testing.T) {
	phase, starts, finishes, cancels := recorder.Idle, 0, 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).FillWidth().Padding(10).Justify(ui.End).Children(func() {
			recorder.Recorder(c, recorder.RecorderOptions{
				Phase: phase, Expansion: recorder.SlideLeft, ReduceMotion: true,
				OnStart:   func() { starts++ },
				OnConfirm: func() { finishes++ },
				OnCancel:  func() { cancels++ },
			})
			ui.Button(c, "Outside")
		})
	}, 420, 120)
	tt.SetLocale("en")
	tt.Advance(time.Millisecond)
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	phase = recorder.Recording
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Outside") || cancels != 0 {
		t.Fatal("external opening captured another control's focus or Escape")
	}
	finish, ok := tt.Find("Finish recording")
	if !ok {
		t.Fatal("missing finish action")
	}
	x, y := finish.X+finish.W/2, finish.Y+finish.H/2
	tt.Press(x, y)
	phase = recorder.Idle
	tt.Frame()
	tt.Release(x, y)
	if finishes != 0 || starts != 0 {
		t.Fatalf("releasing an obsolete finish press invoked an action: starts=%d finishes=%d", starts, finishes)
	}
	if err := tt.Click("Start recording"); err != nil {
		t.Fatal(err)
	}
	if starts != 1 {
		t.Fatal("returning microphone did not accept a new press")
	}
}

func TestRecorderProcessingStopsPaintWhileHiddenOrUnmounted(t *testing.T) {
	shown, mounted, calls := true, true, 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Hidden(!shown).Children(func() {
			if mounted {
				recorder.Recorder(c, recorder.RecorderOptions{
					Phase: recorder.Processing, OnCancel: func() { calls++ },
				})
			}
		})
	}, 400, 120)
	tt.SetLocale("en")
	for _, hide := range []func(bool){
		func(hidden bool) { shown = !hidden },
		func(hidden bool) { mounted = !hidden },
	} {
		if !tt.FramePending() {
			t.Fatal("visible processing did not request paint")
		}
		hide(true)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Key(0, ui.KeyEscape)
		if tt.FramePending() || calls != 0 {
			t.Fatal("hidden or removed processing continued to schedule or take input")
		}
		hide(false)
		tt.Frame()
		status, ok := tt.AccessByRole(ui.RoleStatus, "Processing")
		if !tt.FramePending() || !ok || !status.Busy {
			t.Fatal("returning processing did not resume the host's busy presentation")
		}
	}
}
