package recorder_test

import (
	"bytes"
	"runtime"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRecorderNilTypedNilAndConstantClosureInputs(t *testing.T) {
	var nilFn func() recorder.Options
	var nilSig *ui.Signal[recorder.Options]
	var nilMemo *ui.Memo[recorder.Options]
	var nilAsync *ui.Async[recorder.Options]

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			recorder.Recorder(recorder.Options{})
			recorder.Recorder(nilFn)
			recorder.Recorder(nilSig)
			recorder.Recorder(nilMemo)
			recorder.Recorder(nilAsync)
			recorder.Recorder(func() recorder.Options {
				return recorder.Options{Phase: recorder.Idle, ReduceMotion: true}
			})
			recorder.Recorder(func() recorder.Options {
				return recorder.Options{Expansion: recorder.InPlace, Phase: recorder.Idle, ReduceMotion: true}
			})
		})
	}, testkit.WithSize(400, 360), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")
	h.Advance(time.Second)
	if frameActive(h) {
		t.Fatal("static or nil-source idle recorders kept requesting frames")
	}
}

func TestRecorderLiveThemeSwitchAndDynamicThemedSubtree(t *testing.T) {
	lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})

	subTheme := ui.NewSignal(lightApp.Theme)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(12), s.Background(s.Palette.Background)).Children(func() {
			recorder.Recorder(recorder.Options{
				Phase: recorder.Recording, Elapsed: 5 * time.Second,
				Samples: []float32{0.4, 0.8, 0.5}, ReduceMotion: true,
				OnConfirm: func() {}, OnCancel: func() {},
			})
			ui.Themed(subTheme).Children(func() {
				recorder.Recorder(recorder.Options{
					Expansion: recorder.InPlace, Phase: recorder.Recording,
					Elapsed: 5 * time.Second, Samples: []float32{0.5, 0.9, 0.6, 0.7},
					ReduceMotion: true, OnConfirm: func() {}, OnCancel: func() {},
				})
			})
		})
	}, testkit.WithSize(420, 180), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")

	lightPix := bytes.Clone(h.Image().Pix)

	subTheme.Set(darkApp.Theme)
	h.Frame()
	h.Frame()
	themedSubPix := bytes.Clone(h.Image().Pix)
	if bytes.Equal(lightPix, themedSubPix) {
		t.Fatal("dynamic ui.Themed(signal) subtree did not repaint in-place recorder")
	}

	h.SetMode(theme.AppearanceDark)
	darkPix := bytes.Clone(h.Image().Pix)
	if bytes.Equal(lightPix, darkPix) {
		t.Fatal("live switch from Light to Dark did not update recorder pixels")
	}

	h.SetMode(theme.AppearanceBlack)
	oledPix := bytes.Clone(h.Image().Pix)
	if bytes.Equal(darkPix, oledPix) {
		t.Fatal("live switch from Dark to OLED did not update recorder pixels")
	}
}

func TestRecorderCallerOwnedDisabledAndNonClobberingRootSlots(t *testing.T) {
	for _, exp := range []recorder.Expansion{recorder.Centered, recorder.InPlace} {
		t.Run("exp", func(t *testing.T) {
			extDisabled := ui.NewSignal(false)
			phase := ui.NewSignal(recorder.Idle)
			starts := 0
			rootDraws := 0
			rootHovers := 0

			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(20)).Children(func() {
					el := recorder.Recorder(func() recorder.Options {
						return recorder.Options{
							Expansion: exp, Phase: phase.Get(), ReduceMotion: true,
							OnStart: func() { starts++ },
						}
					})
					el.Disabled(extDisabled).
						DrawOver(func(_ *ui.Painter, _ ui.Rect) { rootDraws++ }).
						OnHover(func(in bool) {
							if in {
								rootHovers++
							}
						})
				})
			}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")

			if rootDraws == 0 {
				t.Fatal("root DrawOver slot was clobbered")
			}
			r, ok := h.Find("Start recording")
			if !ok {
				t.Fatal("missing start button")
			}
			center := pt(r.X+r.W/2, r.Y+r.H/2)
			h.MoveTo(center)
			if rootHovers == 0 {
				t.Fatal("root OnHover slot was clobbered")
			}

			extDisabled.Set(true)
			h.Frame()
			h.ClickAt(center)
			if starts != 0 {
				t.Fatalf("caller-chained root Disabled(true) did not block start: starts=%d", starts)
			}

			extDisabled.Set(false)
			h.Frame()
			h.ClickAt(center)
			if starts != 1 {
				t.Fatalf("re-enabling caller-chained root Disabled did not restore start: starts=%d", starts)
			}
		})
	}
}

func TestRecorderMidFlightReduceMotionToggleSettles(t *testing.T) {
	phase := ui.NewSignal(recorder.Idle)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20), s.Gap(16)).Children(func() {
			recorder.Recorder(func() recorder.Options {
				return recorder.Options{
					Phase: phase.Get(), Samples: []float32{0.3, 0.9, 0.5},
					OnStart: func() {}, OnConfirm: func() {}, OnCancel: func() {},
				}
			})
			recorder.Recorder(func() recorder.Options {
				return recorder.Options{
					Expansion: recorder.InPlace, Phase: phase.Get(),
					OnStart: func() {}, OnConfirm: func() {}, OnCancel: func() {},
				}
			})
		})
	}, testkit.WithSize(500, 120), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")

	phase.Set(recorder.Recording)
	h.Advance(60 * time.Millisecond)
	if !frameActive(h) {
		t.Fatal("expected active motion mid-flight")
	}
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	h.Advance(100 * time.Millisecond)
	if frameActive(h) {
		t.Fatal("mid-flight ReduceMotion toggle did not settle all frames and timers")
	}
}

func recorderCallStackHasPaintDraw() bool {
	var pcs [32]uintptr
	n := runtime.Callers(2, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	for {
		fr, more := frames.Next()
		if strings.Contains(fr.Function, "(*engine).paint") || strings.Contains(fr.Function, "paintNode") {
			return true
		}
		if !more {
			break
		}
	}
	return false
}

func TestRecorderDynamicExpansionSwitchesAcrossInPlaceWhileRecording(t *testing.T) {
	phase := ui.NewSignal(recorder.Recording)
	exp := ui.NewSignal(recorder.Centered)
	var starts, confirms, cancels int
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(24)).Children(func() {
			recorder.Recorder(func() recorder.Options {
				return recorder.Options{
					Phase:     phase.Get(),
					Expansion: exp.Get(),
					Elapsed:   3 * time.Second,
					Samples:   []float32{0.3, 0.8, 0.5, 0.7},
					OnStart:   func() { starts++ },
					OnConfirm: func() { confirms++ },
					OnCancel:  func() { cancels++ },
				}
			})
		})
	}, testkit.WithSize(460, 120), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")

	// Start in Centered Recording: both Cancel and Finish buttons exist.
	cancelBtn, okCancel := h.AccessByRole(ui.RoleButton, "Cancel recording")
	if !okCancel {
		t.Fatal("Centered Recording missing Cancel recording button")
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Finish recording"); !ok {
		t.Fatal("Centered Recording missing Finish recording button")
	}

	// Hold primary press on Cancel, switch to InPlace mid-press, then release:
	// stale press must be retired and must not fire Cancel or Confirm.
	cancelCenter := cancelBtn.Bounds.Center()
	h.Press(cancelCenter, 0)
	exp.Set(recorder.InPlace)
	h.Frame()
	h.Release(cancelCenter)
	if cancels != 0 || confirms != 0 {
		t.Fatalf("stale press across Centered->InPlace fired callbacks: cancels=%d confirms=%d", cancels, confirms)
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Cancel recording"); ok {
		t.Fatal("InPlace Recording still exposed strip Cancel button")
	}
	inPlaceBtn, okFinish := h.AccessByRole(ui.RoleButton, "Finish recording")
	if !okFinish || !inPlaceBtn.Focused {
		t.Fatalf("Centered->InPlace did not preserve focus on in-place Finish button: ok=%v btn=%+v", okFinish, inPlaceBtn)
	}

	// Escape on focused InPlace Recording cancels cleanly.
	h.Key(0, ui.KeyEscape)
	if cancels != 1 {
		t.Fatalf("Escape after Centered->InPlace switch: cancels=%d, want 1", cancels)
	}

	// Switch back InPlace -> Centered while Recording and focused.
	exp.Set(recorder.Centered)
	h.Frame()
	cancelAfter, okCancelAfter := h.AccessByRole(ui.RoleButton, "Cancel recording")
	if !okCancelAfter || !cancelAfter.Focused {
		t.Fatalf("InPlace->Centered did not restore strip Cancel button and focus: ok=%v btn=%+v", okCancelAfter, cancelAfter)
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Finish recording"); !ok {
		t.Fatal("InPlace->Centered missing Finish recording button")
	}
	h.Key(0, ui.KeyEscape)
	if cancels != 2 {
		t.Fatalf("Escape after InPlace->Centered switch: cancels=%d, want 2", cancels)
	}

	// Return to Idle and settle: zero leaked timers or animations.
	phase.Set(recorder.Idle)
	h.Advance(time.Second)
	if frameActive(h) || h.Timers() != 0 {
		t.Fatalf("leaked work after bidirectional expansion switch: active=%v timers=%d", frameActive(h), h.Timers())
	}
}

func TestRecorderDisableMidFlightDoesNotPublishInsideDraw(t *testing.T) {
	phase := ui.NewSignal(recorder.Recording)
	ancDis := ui.NewSignal(false)
	focusInDraw := false

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(24)).Disabled(ancDis).Children(func() {
			rec := recorder.Recorder(func() recorder.Options {
				return recorder.Options{
					Phase:     phase.Get(),
					Expansion: recorder.Centered,
					Elapsed:   2 * time.Second,
					Samples:   []float32{0.5, 0.9, 0.7},
					OnStart:   func() {},
					OnConfirm: func() {},
					OnCancel:  func() {},
				}
			})
			rec.OnFocus(func(bool) {
				if recorderCallStackHasPaintDraw() {
					focusInDraw = true
				}
			})
		})
	}, testkit.WithSize(460, 120), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")

	// Start closing transition (expandAnim animating from 1 -> 0).
	phase.Set(recorder.Idle)
	h.Advance(48 * time.Millisecond)
	if !frameActive(h) {
		t.Fatal("expected active closing animation before disable")
	}

	// Disable ancestor mid-flight: expandAnim.Stop() must not run inside Draw.
	ancDis.Set(true)
	h.Frame()
	if h.FrameRequested() {
		h.Frame()
	}
	h.Advance(time.Second)

	if focusInDraw {
		t.Fatal("focus callback executed synchronously inside Draw stack")
	}
	if frameActive(h) || h.Timers() != 0 {
		t.Fatalf("disabled active recorder left pending work: active=%v timers=%d", frameActive(h), h.Timers())
	}
}
