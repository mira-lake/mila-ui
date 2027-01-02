package recorder_test

import (
	"bytes"
	"fmt"
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRecorderInterruptedPress(t *testing.T) {
	for _, event := range []string{"hidden", "inactive", "focus"} {
		t.Run(event, func(t *testing.T) {
			mode, label := recorder.Centered, "Cancel recording"
			if event == "hidden" {
				mode, label = recorder.InPlace, "Finish recording"
			}
			calls := 0
			activate := func() { calls++ }
			h := testkit.New(t, func() {
				ui.Row().Children(func() {
					recorder.Recorder(recorder.Options{Phase: constPhase(recorder.Recording), Expansion: mode, OnCancel: activate, OnConfirm: activate})
					ui.Button("Outside")
				})
			}, testkit.WithSize(500, 100), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			r, ok := h.Find(label)
			if !ok {
				t.Fatal("missing action")
			}
			p := pt(r.X+r.W/2, r.Y+r.H/2)
			h.Press(p, 0)
			switch event {
			case "hidden":
				h.SetWindowHidden(true)
				h.Frame()
				h.SetWindowHidden(false)
			case "inactive":
				h.SetWindowActive(false)
				h.Frame()
				h.SetWindowActive(true)
			case "focus":
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyTab)
				if !h.Focused("Outside") {
					t.Fatal("did not leave recorder")
				}
				h.Key(0, ui.KeyTab)
				if !h.Focused(label) {
					t.Fatal("did not return to recorder")
				}
			}
			h.Frame()
			h.Release(p)
			if calls != 0 {
				t.Fatal("release activated an interrupted press")
			}
			h.ClickAt(p)
			if calls != 1 {
				t.Fatal("fresh pointer press failed")
			}
			h.Key(0, ui.KeyEnter)
			if calls != 2 {
				t.Fatal("fresh key press failed")
			}
		})
	}
}

func TestRecorderSlideFocusAcrossReversal(t *testing.T) {
	for _, ph := range []recorder.Phase{recorder.Recording, recorder.Processing} {
		for _, label := range []string{"Cancel recording", "Outside"} {
			t.Run(fmt.Sprintf("%d/%s", ph, label), func(t *testing.T) {
				align := ui.NewSignal(s.End)
				canceled := 0
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Justify(align), s.Padding(10)).Children(func() {
							recorder.Recorder(recorder.Options{Expansion: recorder.SlideAuto, Phase: constPhase(ph), OnConfirm: func() {}, OnCancel: func() { canceled++ }})
						})
						ui.Button("Outside")
					})
				}, testkit.WithSize(420, 140))
				h.SetLocale("en")
				h.Advance(time.Second)
				if err := h.Focus(label); err != nil {
					t.Fatal(err)
				}
				align.Set(s.Start)
				h.Frame()
				h.Frame()
				h.Advance(time.Second)
				if !h.Focused(label) {
					t.Errorf("lost focus on %s", label)
				}
				h.Key(0, ui.KeyEscape)
				if (canceled == 1) != (label == "Cancel recording") {
					t.Errorf("canceled %d times", canceled)
				}
			})
		}
	}
}

func TestRecorderSlideReopensWhileClosing(t *testing.T) {
	align := ui.NewSignal(s.Start)
	phase := ui.NewSignal(recorder.Recording)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(align)).Children(func() {
			recorder.Recorder(recorder.Options{Expansion: recorder.SlideAuto, Phase: phase.Get, OnCancel: func() {}, OnConfirm: func() {}})
		})
	}, testkit.WithSize(760, 120))
	h.SetLocale("en")
	h.Advance(time.Second)
	align.Set(s.Center)
	h.Advance(time.Second)
	check := func() {
		c, ok := h.Find("Cancel recording")
		f, active := h.Find("Finish recording")
		if !ok || !active || c.X <= f.X {
			t.Fatalf("cancel switched sides: cancel=%v finish=%v", c, f)
		}
	}
	check()
	phase.Set(recorder.Idle)
	h.Frame()
	h.Advance(50 * time.Millisecond)
	phase.Set(recorder.Recording)
	h.Frame()
	check()
	h.Advance(time.Second)
	check()
}

func TestRecorderProcessingRing(t *testing.T) {
	for _, width := range []float32{100, 360} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			disabled, reduced := ui.NewSignal(false), ui.NewSignal(false)
			h := testkit.New(t, func() {
				theme.WithReducedMotion(reduced, func() {
					ui.Row().Style(s.Width(s.Fill)).Disabled(disabled).Children(func() {
						recorder.Recorder(recorder.Options{Phase: constPhase(recorder.Processing), BusyLabel: prop.Str("Pending")})
					})
				})
			}, testkit.WithSize(width, 100))
			h.SetLocale("en")
			h.Advance(time.Second)
			btn, ok := h.AccessByRole(ui.RoleButton, "Finish recording")
			if !ok || !btn.Disabled || !btn.Busy {
				t.Fatal("processing action is not busy and disabled")
			}
			if width == 100 && btn.Description != "Pending" {
				t.Errorf("narrow processing description %q", btn.Description)
			}
			r := btn.Bounds
			region := image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
			check := func(want bool) {
				t.Helper()
				h.Advance(300 * time.Millisecond)
				before := cropImageBytes(h.Image(), region)
				h.Advance(200 * time.Millisecond)
				if bytes.Equal(before, cropImageBytes(h.Image(), region)) == want {
					t.Errorf("ring motion, want moving=%t", want)
				}
			}
			check(true)
			for _, pause := range []func(bool){func(v bool) { disabled.Set(v) }, func(v bool) { reduced.Set(v) }, func(v bool) { h.SetWindowHidden(v) }} {
				pause(true)
				check(false)
				pause(false)
				check(true)
			}
		})
	}
}

func TestRecorderCancelStaysAvailableDuringProcessing(t *testing.T) {
	phase := ui.NewSignal(recorder.Recording)
	calls := 0
	h := testkit.New(t, func() {
		recorder.Recorder(recorder.Options{Phase: phase.Get, OnCancel: func() { calls++ }})
	}, testkit.WithSize(360, 100), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	r, ok := h.Find("Cancel recording")
	if !ok {
		t.Fatal("missing Cancel")
	}
	p := pt(r.X+r.W/2, r.Y+r.H/2)
	h.Press(p, 0)
	phase.Set(recorder.Processing)
	h.Frame()
	h.Release(p)
	if calls != 1 {
		t.Fatalf("continuous Cancel action invoked %d times", calls)
	}
}

func recorderClickTarget(t *testing.T, mode recorder.Expansion) (*testkit.Harness, *ui.Signal[recorder.Phase], ui.Point) {
	t.Helper()
	phase := ui.NewSignal(recorder.Idle)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(480), s.Justify(s.Center)).Children(func() {
			recorder.Recorder(recorder.Options{
				Phase: phase.Get, Expansion: mode,
				OnStart:   func() { phase.Set(recorder.Recording) },
				OnConfirm: func() { phase.Set(recorder.Processing) },
				OnCancel:  func() { phase.Set(recorder.Idle) },
			})
		})
	}, testkit.WithSize(480, 120), testkit.WithReduceMotion(mode != recorder.Centered))
	h.SetLocale("en")
	return h, phase, h.MustAccessByRole(ui.RoleButton, "Start recording").Bounds.Center()
}

func TestRecorderDoubleClickDoesNotFinishRecording(t *testing.T) {
	for _, mode := range []recorder.Expansion{recorder.Centered, recorder.SlideLeft, recorder.InPlace} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			h, phase, p := recorderClickTarget(t, mode)
			h.ClickAt(p)
			if mode == recorder.Centered {
				// Even a separate click must not finish while the microphone
				// is still displayed at the start of the expansion.
				h.ClickAt(p)
			} else {
				if !h.MustFind("Finish recording").Contains(p) {
					t.Fatal("finish target moved away from the microphone")
				}
				h.ClickCount(p, 2)
			}
			if phase.Peek() != recorder.Recording {
				t.Fatalf("double click left recording in phase %v", phase.Peek())
			}
			h.Advance(time.Second)
			if err := h.Click("Finish recording"); err != nil || phase.Peek() != recorder.Processing {
				t.Fatalf("fresh click failed: phase=%v err=%v", phase.Peek(), err)
			}
		})
	}
}

func TestRecorderClickSequenceAllowsSameAction(t *testing.T) {
	for _, mode := range []recorder.Expansion{recorder.SlideLeft, recorder.InPlace} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			h, phase, p := recorderClickTarget(t, mode)
			h.ClickAt(p)
			h.Key(0, ui.KeyEscape)
			if phase.Peek() != recorder.Idle {
				t.Fatal("Escape did not cancel recording")
			}
			h.ClickCount(p, 2)
			if phase.Peek() != recorder.Recording {
				t.Fatal("second start was ignored after Escape")
			}
			h.ClickCount(p, 3)
			if phase.Peek() != recorder.Recording {
				t.Fatal("third click finished the recording")
			}
			finish := h.MustFind("Finish recording")
			h.ClickAt(ui.Point{X: finish.X - 1, Y: p.Y})
			h.ClickCount(ui.Point{X: finish.X + 1, Y: p.Y}, 2)
			if phase.Peek() != recorder.Processing {
				t.Fatal("correcting a near miss did not finish the recording")
			}
		})
	}
}

func TestRecorderMissDuringTripleClickDoesNotFinish(t *testing.T) {
	h, phase, p := recorderClickTarget(t, recorder.InPlace)
	p.X = h.MustFind("Start recording").X + 1
	h.ClickAt(p)
	h.ClickCount(ui.Point{X: p.X - 2, Y: p.Y}, 2)
	h.ClickCount(p, 3)
	if phase.Peek() != recorder.Recording {
		t.Fatalf("returning to the button after a miss left phase %v", phase.Peek())
	}
}

func TestRecorderRetryAfterDragOut(t *testing.T) {
	h, phase, start := recorderClickTarget(t, recorder.SlideLeft)
	h.ClickAt(start)
	p := h.MustFind("Cancel recording").Center()
	h.Press(p, 0)
	out := ui.Point{X: p.X, Y: 90}
	h.MoveTo(out)
	h.Release(out)
	if phase.Peek() != recorder.Recording {
		t.Fatal("dragging out canceled the recording")
	}
	h.ClickCount(p, 2)
	if phase.Peek() != recorder.Idle {
		t.Fatal("retrying Cancel after dragging out was ignored")
	}
}

func TestRecorderWaveformPreservesEscape(t *testing.T) {
	for _, target := range []string{"waveform", "margin", "elapsed", "processing"} {
		t.Run(target, func(t *testing.T) {
			h, phase, start := recorderClickTarget(t, recorder.Centered)
			h.ClickAt(start)
			if phase.Peek() != recorder.Recording {
				t.Fatal("recording did not start")
			}
			h.Advance(time.Second)
			r := h.MustAccessByRole(ui.RoleGroup, "Voice recorder").Bounds
			p := r.Center()
			switch target {
			case "margin":
				p.Y = r.Y + 3
			case "elapsed":
				p = h.MustFind("0:00").Center()
			case "processing":
				if err := h.Click("Finish recording"); err != nil || phase.Peek() != recorder.Processing {
					t.Fatalf("could not enter processing: %v", err)
				}
			}
			h.ClickAt(p)
			h.Key(0, ui.KeyEscape)
			if phase.Peek() != recorder.Idle {
				t.Fatal("clicking the recording strip disabled Escape")
			}
		})
	}
}

func TestRecorderPhaseTransitionRespectsHostFocus(t *testing.T) {
	for _, mode := range []string{"watcher-focus", "flush-then-focus", "overlay-focus", "normal-keyboard"} {
		t.Run(mode, func(t *testing.T) {
			initPhase := recorder.Recording
			if mode == "normal-keyboard" {
				initPhase = recorder.Idle
			}
			phase := ui.NewSignal(initPhase)
			dlgOpen := ui.NewSignal(false)
			var composer, dlgBtn ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Gap(8)).Children(func() {
					recorder.Recorder(recorder.Options{
						Phase: phase.Get,
						OnStart: func() {
							phase.Set(recorder.Recording)
						},
						OnCancel: func() {
							phase.Set(recorder.Idle)
						},
						OnConfirm: func() {
							if mode == "normal-keyboard" {
								phase.Set(recorder.Processing)
								return
							}
							phase.Set(recorder.Idle)
							switch mode {
							case "flush-then-focus":
								ui.Flush()
								composer.Focus()
							case "overlay-focus":
								ui.Flush()
								dlgOpen.Set(true)
								ui.Flush()
								dlgBtn.Focus()
							}
						},
					})
					composer = ui.TextInput(ui.NewSignal("")).Label("Composer")
					if mode == "watcher-focus" {
						ui.Watch(phase.Get, func(next, prev recorder.Phase) {
							if prev == recorder.Recording && next == recorder.Idle {
								composer.Focus()
							}
						})
					}
					ui.DialogBase(dlgOpen, func(_, panel ui.Element) {
						panel.Children(func() {
							dlgBtn = ui.Button("ReviewTranscript")
						})
					})
				})
			}, testkit.WithSize(460, 180))
			h.SetLocale("en")
			h.Advance(time.Second)

			if mode == "normal-keyboard" {
				if err := h.Focus("Start recording"); err != nil {
					t.Fatal(err)
				}
				h.Key(0, ui.KeyEnter)
				h.Advance(300 * time.Millisecond)
				if !h.Focused("Cancel recording") {
					t.Fatal("Idle -> Recording did not hand off focus to Cancel recording")
				}
				h.Key(0, ui.KeyTab)
				if !h.Focused("Finish recording") {
					t.Fatal("Tab did not reach Finish recording")
				}
				h.Key(0, ui.KeyEnter)
				h.Advance(300 * time.Millisecond)
				if !h.Focused("Cancel recording") {
					t.Fatal("Recording -> Processing did not hand off focus to Cancel recording")
				}
				h.Key(0, ui.KeyEnter)
				h.Advance(300 * time.Millisecond)
				if !h.Focused("Start recording") {
					t.Fatal("Processing -> Idle did not hand off focus to Start recording")
				}
				return
			}

			if err := h.Focus("Finish recording"); err != nil {
				t.Fatal(err)
			}
			h.Key(0, ui.KeyEnter)
			h.Advance(300 * time.Millisecond)

			if mode == "overlay-focus" {
				if !dlgBtn.Focused() || h.Focused("Start recording") {
					t.Fatalf("recorder stole focus from overlay: dlgFocused=%v micFocused=%v", dlgBtn.Focused(), h.Focused("Start recording"))
				}
				return
			}
			if !composer.Focused() || h.Focused("Start recording") {
				t.Fatalf("recorder stole focus from %s: composerFocused=%v micFocused=%v", mode, composer.Focused(), h.Focused("Start recording"))
			}
		})
	}
}

func TestRecorderPhaseTransitionPreservesOuterScroll(t *testing.T) {
	phase := ui.NewSignal(recorder.Recording)
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().TrackScroll(scroll).Style(s.Width(400), s.Height(160)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				recorder.Recorder(recorder.Options{
					Phase:     phase.Get,
					OnStart:   func() { phase.Set(recorder.Recording) },
					OnConfirm: func() { phase.Set(recorder.Processing) },
					OnCancel:  func() { phase.Set(recorder.Idle) },
				})
				ui.Box().Style(s.Width(s.Fill), s.Height(500))
			})
		})
	}, testkit.WithSize(420, 200))
	h.SetLocale("en")
	h.Advance(time.Second)

	if err := h.Focus("Cancel recording"); err != nil {
		t.Fatal(err)
	}
	scroll.ScrollTo(0, 300)
	h.Frame()
	if scroll.Y() != 300 {
		t.Fatalf("expected outer scroll y=300 before transition, got %v", scroll.Y())
	}

	phase.Set(recorder.Idle)
	h.Advance(300 * time.Millisecond)
	if scroll.Y() != 300 {
		t.Fatalf("Recording -> Idle transition jumped outer ScrollView from 300 to %v", scroll.Y())
	}
	if !h.Focused("Start recording") {
		t.Fatal("Recording -> Idle did not hand off focus to Start recording")
	}

	phase.Set(recorder.Recording)
	h.Advance(300 * time.Millisecond)
	if scroll.Y() != 300 {
		t.Fatalf("Idle -> Recording transition jumped outer ScrollView from 300 to %v", scroll.Y())
	}
	if !h.Focused("Cancel recording") {
		t.Fatal("Idle -> Recording did not hand off focus to Cancel recording")
	}
}
