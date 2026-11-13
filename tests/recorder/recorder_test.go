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
