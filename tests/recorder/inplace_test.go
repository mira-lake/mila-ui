package recorder_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func cropImageBytes(img *image.RGBA, r image.Rectangle) []byte {
	b := r.Intersect(img.Bounds())
	out := make([]byte, 0, b.Dx()*b.Dy()*4)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		off := img.PixOffset(b.Min.X, y)
		out = append(out, img.Pix[off:off+b.Dx()*4]...)
	}
	return out
}

func TestRecorderInPlaceFixedGeometryAndLifecycle(t *testing.T) {
	for _, tc := range []struct {
		name string
		size recorder.Size
		slot float32
	}{
		{"default", recorder.SizeDefault, 40},
		{"medium", recorder.SizeMedium, 36},
		{"small", recorder.SizeSmall, 28},
	} {
		t.Run(tc.name, func(t *testing.T) {
			phase := ui.NewSignal(recorder.Idle)
			elapsed := 12 * time.Second
			starts, confirms, cancels := 0, 0, 0
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(20), s.Gap(6), s.Align(s.Center)).Children(func() {
					recorder.Recorder(func() recorder.Options {
						return recorder.Options{
							Expansion:    recorder.InPlace,
							Size:         tc.size,
							Appearance:   recorder.Quiet,
							Phase:        phase.Get(),
							Elapsed:      elapsed,
							ReduceMotion: true,
							OnStart:      func() { starts++; phase.Set(recorder.Recording) },
							OnConfirm:    func() { confirms++; phase.Set(recorder.Processing) },
							OnCancel:     func() { cancels++; phase.Set(recorder.Idle) },
						}
					})
					button.SendButton(button.SendButtonOptions{
						Status: func() button.SendStatus { return button.SendIdle },
						Size:   button.Small, Shape: button.SendRound, OnSend: func() {},
					})
				})
			}, testkit.WithSize(240, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			idleRect, ok := h.Find("Start recording")
			if !ok {
				t.Fatal("missing idle in-place recorder")
			}
			sendBefore, ok := h.Find("Send")
			if !ok {
				t.Fatal("missing sibling Send button")
			}
			if idleRect.W != tc.slot || idleRect.H != tc.slot {
				t.Fatalf("idle rect = %+v, want %vx%v", idleRect, tc.slot, tc.slot)
			}

			// Click at center to start recording.
			center := pt(idleRect.X+idleRect.W/2, idleRect.Y+idleRect.H/2)
			h.ClickAt(center)
			if starts != 1 || phase.Peek() != recorder.Recording {
				t.Fatalf("click did not start recording: starts=%d phase=%v", starts, phase.Peek())
			}
			recRect, ok := h.Find("Finish recording")
			if !ok {
				t.Fatal("missing finish button while recording")
			}
			sendDuring, _ := h.Find("Send")
			if recRect != idleRect || sendDuring != sendBefore {
				t.Fatalf("recording shifted geometry: idle=%+v rec=%+v send=%+v->%+v", idleRect, recRect, sendBefore, sendDuring)
			}
			if acc, ok := h.AccessByRole(ui.RoleButton, "Finish recording"); !ok || acc.Value != "0:12" {
				t.Fatalf("recording accessible value = %+v, want 0:12", acc)
			}

			// Click the exact same center to confirm and enter Processing.
			h.ClickAt(center)
			if confirms != 1 || phase.Peek() != recorder.Processing {
				t.Fatalf("second click did not enter processing: confirms=%d phase=%v", confirms, phase.Peek())
			}
			procRect, ok := h.Find("Processing")
			if !ok {
				t.Fatal("missing processing button")
			}
			sendProc, _ := h.Find("Send")
			if procRect != idleRect || sendProc != sendBefore {
				t.Fatalf("processing shifted geometry: idle=%+v proc=%+v send=%+v->%+v", idleRect, procRect, sendBefore, sendProc)
			}
			procAcc, ok := h.AccessByRole(ui.RoleButton, "Processing")
			if !ok || !procAcc.Disabled || !procAcc.Busy {
				t.Fatalf("processing accessibility = %+v, want disabled+busy", procAcc)
			}

			// Clicking during Processing is ignored.
			h.ClickAt(center)
			if starts != 1 || confirms != 1 || cancels != 0 || phase.Peek() != recorder.Processing {
				t.Fatalf("click during processing emitted unexpected action: s=%d c=%d x=%d phase=%v", starts, confirms, cancels, phase.Peek())
			}

			// Focus remained on the button during Processing, so Escape cancels it.
			if !h.Focused("Processing") {
				t.Fatal("processing dropped keyboard focus")
			}
			h.Key(0, ui.KeyEscape)
			if cancels != 1 || phase.Peek() != recorder.Idle || !h.Focused("Start recording") {
				t.Fatalf("Escape during processing failed: cancels=%d phase=%v focused=%t", cancels, phase.Peek(), h.Focused("Start recording"))
			}
		})
	}
}

func TestRecorderInPlaceCallbacksRunAfterConstruction(t *testing.T) {
	phase := ui.NewSignal(recorder.Idle)
	builtAfterRecorder := false
	startSawPostBuild := false
	confirmSawPostBuild := false
	starts, confirms := 0, 0

	h := testkit.New(t, func() {
		builtAfterRecorder = false
		ui.Row().Style(s.Padding(20)).Children(func() {
			recorder.Recorder(func() recorder.Options {
				return recorder.Options{
					Expansion:    recorder.InPlace,
					Size:         recorder.SizeSmall,
					Phase:        phase.Get(),
					ReduceMotion: true,
					OnStart: func() {
						starts++
						startSawPostBuild = builtAfterRecorder
						phase.Set(recorder.Recording)
					},
					OnConfirm: func() {
						confirms++
						confirmSawPostBuild = builtAfterRecorder
						phase.Set(recorder.Processing)
					},
				}
			})
			builtAfterRecorder = true
		})
	}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")

	r, ok := h.Find("Start recording")
	if !ok {
		t.Fatal("missing start button")
	}
	center := pt(r.X+r.W/2, r.Y+r.H/2)
	h.ClickAt(center)
	if starts != 1 || !startSawPostBuild {
		t.Fatalf("OnStart timing violation: starts=%d sawPostBuild=%v", starts, startSawPostBuild)
	}
	h.ClickAt(center)
	if confirms != 1 || !confirmSawPostBuild {
		t.Fatalf("OnConfirm timing violation: confirms=%d sawPostBuild=%v", confirms, confirmSawPostBuild)
	}
}

func TestRecorderInPlaceKeyboardFocusAndEscape(t *testing.T) {
	phase := ui.NewSignal(recorder.Idle)
	starts, confirms, cancels := 0, 0, 0
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			recorder.Recorder(func() recorder.Options {
				return recorder.Options{
					Expansion: recorder.InPlace,
					Size:      recorder.SizeSmall,
					Phase:     phase.Get(),
					Elapsed:   5 * time.Second,
					OnStart:   func() { starts++; phase.Set(recorder.Recording) },
					OnConfirm: func() { confirms++; phase.Set(recorder.Processing) },
					OnCancel:  func() { cancels++; phase.Set(recorder.Idle) },
				}
			})
		})
	}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")

	h.Key(0, ui.KeyTab)
	if !h.Focused("Start recording") {
		t.Fatal("Tab did not focus idle in-place recorder")
	}
	h.Key(0, ui.KeyEnter)
	if starts != 1 || phase.Peek() != recorder.Recording || !h.Focused("Finish recording") {
		t.Fatalf("Enter did not start or retain focus: starts=%d phase=%v focused=%t", starts, phase.Peek(), h.Focused("Finish recording"))
	}
	h.Key(0, ui.KeyEscape)
	if cancels != 1 || phase.Peek() != recorder.Idle || !h.Focused("Start recording") {
		t.Fatalf("Escape did not cancel recording: cancels=%d phase=%v focused=%t", cancels, phase.Peek(), h.Focused("Start recording"))
	}

	// Space starts, Space confirms, Escape cancels Processing.
	h.Key(0, ui.KeySpace)
	h.Key(0, ui.KeySpace)
	if starts != 2 || confirms != 1 || phase.Peek() != recorder.Processing || !h.Focused("Processing") {
		t.Fatalf("Space flow failed: starts=%d confirms=%d phase=%v focused=%t", starts, confirms, phase.Peek(), h.Focused("Processing"))
	}
	h.Key(0, ui.KeyEscape)
	if cancels != 2 || phase.Peek() != recorder.Idle || !h.Focused("Start recording") {
		t.Fatalf("Escape did not cancel processing: cancels=%d phase=%v focused=%t", cancels, phase.Peek(), h.Focused("Start recording"))
	}
}

func TestRecorderInPlacePressDoesNotCrossHostPhaseChange(t *testing.T) {
	for _, withIntermediateFrame := range []bool{true, false} {
		name := "same-frame"
		if withIntermediateFrame {
			name = "intermediate-frame"
		}
		t.Run(name, func(t *testing.T) {
			phase := ui.NewSignal(recorder.Idle)
			starts, confirms := 0, 0
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(20)).Children(func() {
					recorder.Recorder(func() recorder.Options {
						return recorder.Options{
							Expansion: recorder.InPlace,
							Size:      recorder.SizeSmall,
							Phase:     phase.Get(),
							OnStart:   func() { starts++; phase.Set(recorder.Recording) },
							OnConfirm: func() { confirms++; phase.Set(recorder.Processing) },
						}
					})
				})
			}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")

			r, ok := h.Find("Start recording")
			if !ok {
				t.Fatal("missing start button")
			}
			p := pt(r.X+r.W/2, r.Y+r.H/2)
			h.Press(p, 0)
			phase.Set(recorder.Recording)
			if withIntermediateFrame {
				h.Frame()
			}
			h.Release(p)
			if starts != 0 || confirms != 0 {
				t.Fatalf("press crossed host phase change: starts=%d confirms=%d", starts, confirms)
			}
		})
	}
}

func TestRecorderInPlaceDisabledAndNilCallbacks(t *testing.T) {
	phase := ui.NewSignal(recorder.Idle)
	disabled := ui.NewSignal(true)
	calls := 0
	hasStart := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			recorder.Recorder(func() recorder.Options {
				var onStart func()
				if hasStart.Get() {
					onStart = func() { calls++ }
				}
				return recorder.Options{
					Expansion:    recorder.InPlace,
					Size:         recorder.SizeSmall,
					Phase:        phase.Get(),
					Disabled:     disabled.Get(),
					ReduceMotion: true,
					OnStart:      onStart,
					OnConfirm:    func() { calls++ },
					OnCancel:     func() { calls++ },
				}
			})
		})
	}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")

	_ = h.Click("Start recording")
	phase.Set(recorder.Recording)
	h.Frame()
	_ = h.Click("Finish recording")
	h.Key(0, ui.KeyEscape)
	if calls != 0 {
		t.Fatalf("disabled in-place recorder fired %d callbacks", calls)
	}

	disabled.Set(false)
	phase.Set(recorder.Idle)
	hasStart.Set(false)
	h.Frame()
	info, ok := h.AccessByRole(ui.RoleButton, "Start recording")
	if !ok || !info.Disabled {
		t.Fatalf("nil OnStart remained enabled: %+v", info)
	}
	if frameActive(h) {
		t.Fatal("disabled idle in-place recorder requested frames")
	}
}

func TestRecorderInPlaceAncestorDisabledStopsFrames(t *testing.T) {
	phase := ui.NewSignal(recorder.Recording)
	ancestorDisabled := ui.NewSignal(true)
	calls := 0
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20)).Disabled(ancestorDisabled).Children(func() {
			recorder.Recorder(func() recorder.Options {
				return recorder.Options{
					Expansion: recorder.InPlace,
					Size:      recorder.SizeSmall,
					Phase:     phase.Get(),
					Elapsed:   5 * time.Second,
					OnStart:   func() { calls++ },
					OnConfirm: func() { calls++ },
					OnCancel:  func() { calls++ },
				}
			})
		})
	}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")
	h.Frame()

	if frameActive(h) {
		t.Fatal("ancestor-disabled recording in-place recorder kept requesting frames")
	}
	_ = h.Click("Finish recording")
	h.Key(0, ui.KeyEscape)
	if calls != 0 {
		t.Fatalf("ancestor-disabled recording fired %d callbacks", calls)
	}

	phase.Set(recorder.Processing)
	h.Frame()
	if frameActive(h) {
		t.Fatal("ancestor-disabled processing in-place recorder kept requesting frames")
	}
	h.Key(0, ui.KeyEscape)
	if calls != 0 {
		t.Fatalf("ancestor-disabled processing fired %d callbacks", calls)
	}
}

func TestRecorderInPlaceMotionPaintsWithoutViewRebuildsAndSettles(t *testing.T) {
	phase := ui.NewSignal(recorder.Idle)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			recorder.Recorder(func() recorder.Options {
				return recorder.Options{
					Expansion: recorder.InPlace,
					Size:      recorder.SizeSmall,
					Phase:     phase.Get(),
					Elapsed:   3 * time.Second,
					OnStart:   func() { phase.Set(recorder.Recording) },
					OnConfirm: func() { phase.Set(recorder.Processing) },
					OnCancel:  func() { phase.Set(recorder.Idle) },
				}
			})
		})
	}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")
	h.Advance(time.Second)
	if frameActive(h) {
		t.Fatal("idle in-place recorder kept requesting frames")
	}

	// Phase crossfade itself paints on the paint clock with Made==0, Measured==0.
	phase.Set(recorder.Recording)
	h.Frame()
	h.AssertBudget("inplace-crossfade", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(250 * time.Millisecond)
	})

	assertAnimated := func(label string, moving bool) {
		t.Helper()
		beforePix := bytes.Clone(h.Image().Pix)
		h.AssertBudget(label, testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
			h.Advance(300 * time.Millisecond)
		})
		moved := !bytes.Equal(beforePix, h.Image().Pix)
		active := frameActive(h)
		if moved != moving || active != moving {
			t.Fatalf("%s: moved=%v active=%v, want %v", label, moved, active, moving)
		}
	}
	assertAnimated("recording active", true)
	h.SetWindowActive(false)
	assertAnimated("recording inactive", false)

	// Switching phases immediately while unfocused must settle with zero pending
	// frames and zero extra node creation.
	for _, next := range []recorder.Phase{recorder.Processing, recorder.Idle, recorder.Recording, recorder.Idle} {
		phase.Set(next)
		h.Frame()
		if frameActive(h) {
			t.Fatalf("unfocused phase switch to %v left frame active", next)
		}
		h.AssertBudget("unfocused-phase", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
			h.Advance(100 * time.Millisecond)
		})
		if frameActive(h) {
			t.Fatalf("unfocused phase %v scheduled work", next)
		}
	}

	h.SetWindowActive(true)
	phase.Set(recorder.Recording)
	h.Frame()
	assertAnimated("recording active again", true)
	h.SetWindowHidden(true)
	assertAnimated("recording hidden", false)
	h.SetWindowHidden(false)
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	assertAnimated("recording reduced", false)
	h.SetPreferences(ui.Preferences{})

	// Processing ring paints with zero layout/node churn and pauses properly.
	phase.Set(recorder.Processing)
	h.Frame()
	h.Advance(250 * time.Millisecond)
	assertAnimated("processing active", true)
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	assertAnimated("processing reduced", false)
	h.SetPreferences(ui.Preferences{})

	// Returning to Idle crossfades without layout/node churn and settles idle.
	phase.Set(recorder.Idle)
	h.Frame()
	h.AssertBudget("inplace-idle-crossfade", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(300 * time.Millisecond)
	})
	if frameActive(h) {
		t.Fatal("settled idle in-place recorder did extra work")
	}
}

func TestRecorderInPlaceTooltipWaitsForPointerReentry(t *testing.T) {
	phase := ui.NewSignal(recorder.Idle)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			recorder.Recorder(func() recorder.Options {
				return recorder.Options{
					Expansion:    recorder.InPlace,
					Size:         recorder.SizeSmall,
					Phase:        phase.Get(),
					Elapsed:      4 * time.Second,
					ReduceMotion: true,
					OnStart:      func() { phase.Set(recorder.Recording) },
					OnConfirm:    func() { phase.Set(recorder.Processing) },
					OnCancel:     func() { phase.Set(recorder.Idle) },
				}
			})
		})
	}, testkit.WithSize(260, 120), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")

	r, ok := h.Find("Start recording")
	if !ok {
		t.Fatal("missing start button")
	}
	center := pt(r.X+r.W/2, r.Y+r.H/2)
	h.MoveTo(center)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("hovering idle in-place recorder did not show tooltip")
	}

	h.ClickAt(center)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("tooltip stayed visible across phase change under stationary pointer")
	}
	acc, ok := h.AccessByRole(ui.RoleButton, "Finish recording")
	if !ok || acc.Description == "" {
		t.Fatalf("accessible description lost while tooltip suppressed: %+v", acc)
	}

	// Moving out and back shows the new Recording tooltip with elapsed time.
	h.MoveTo(pt(4, 4))
	h.MoveTo(center)
	h.Advance(time.Second)
	tip, ok := h.AccessByRole(ui.RoleTooltip, "")
	if !ok || !h.HasText("Finish recording · 0:04 (Esc to cancel)") {
		t.Fatalf("re-entered recording tooltip = %+v, texts=%v, want elapsed+cancel hint", tip, h.Texts())
	}
}

func TestRecorderInPlaceSamplesDriveEqualizer(t *testing.T) {
	samples := ui.NewSignalFunc([]float32{0.95, 1.0, 0.9, 1.0}, nil)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			recorder.Recorder(func() recorder.Options {
				return recorder.Options{
					Expansion: recorder.InPlace,
					Size:      recorder.SizeMedium,
					Phase:     recorder.Recording,
					Elapsed:   2 * time.Second,
					Samples:   samples.Get(),
					OnConfirm: func() {},
					OnCancel:  func() {},
				}
			})
		})
	}, testkit.WithSize(140, 100), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")

	btnRect, ok := h.Find("Finish recording")
	if !ok {
		t.Fatal("missing finish button")
	}
	cx := int(math.Round(float64(btnRect.X + btnRect.W/2)))
	cy := int(math.Round(float64(btnRect.Y + btnRect.H/2)))
	centerBox := image.Rect(cx-10, cy-10, cx+10, cy+10)

	h.Advance(250 * time.Millisecond)
	loudCenter := cropImageBytes(h.Image(), centerBox)

	// Transitioning from loud voice to supplied silence must settle bars to the
	// quiet baseline rather than falling back to simulated wave bounce.
	samples.Set([]float32{0, 0, 0, 0})
	h.Frame()
	silentT0 := cropImageBytes(h.Image(), centerBox)
	if bytes.Equal(loudCenter, silentT0) {
		t.Fatal("supplied silence did not lower equalizer bars from loud samples")
	}
	h.Advance(250 * time.Millisecond)
	silentT1 := cropImageBytes(h.Image(), centerBox)
	if !bytes.Equal(silentT0, silentT1) {
		t.Fatal("supplied silence animated with synthetic bounce instead of holding quiet baseline")
	}

	// All-non-finite and negative samples must sanitize cleanly to the same silence baseline.
	samples.Set([]float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), -2.5})
	h.Frame()
	nonFiniteCenter := cropImageBytes(h.Image(), centerBox)
	if !bytes.Equal(silentT0, nonFiniteCenter) {
		t.Fatal("non-finite samples did not settle to the same silence baseline as zeros")
	}

	// Passing nil explicitly selects simulated vocal cadence, which rises above
	// the silence baseline and animates over time.
	samples.Set(nil)
	h.Frame()
	simT0 := cropImageBytes(h.Image(), centerBox)
	if bytes.Equal(silentT0, simT0) {
		t.Fatal("nil samples stayed flat at silence baseline instead of simulated cadence")
	}
	h.Advance(250 * time.Millisecond)
	simT1 := cropImageBytes(h.Image(), centerBox)
	if bytes.Equal(simT0, simT1) {
		t.Fatal("nil samples did not animate simulated cadence")
	}
}

func TestRecorderInPlaceQuietHighContrastBorders(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light-hc", theme.AppearanceLight},
		{"dark-hc", theme.AppearanceDark},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode, HighContrast: true})
			tok := app.Tokens()
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(20), s.Background(tok.Surface.Raised)).Children(func() {
					recorder.Recorder(recorder.Options{
						Expansion:    recorder.InPlace,
						Size:         recorder.SizeMedium,
						Appearance:   recorder.Quiet,
						Phase:        recorder.Idle,
						ReduceMotion: true,
						OnStart:      func() {},
					})
				})
			}, testkit.WithSize(140, 100), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: tc.mode, HighContrast: true}))
			h.SetLocale("en")

			r, ok := h.Find("Start recording")
			if !ok {
				t.Fatal("missing start button")
			}
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			edgeX := int(math.Round(float64(cx)))
			edgeY := int(math.Round(float64(r.Y)))

			restEdge := h.Image().RGBAAt(edgeX, edgeY)

			h.MoveTo(pt(cx, cy))
			hoverEdge := h.Image().RGBAAt(edgeX, edgeY)
			if hoverEdge == restEdge {
				t.Fatalf("%s: Quiet hover did not paint high-contrast border (rest=%+v hover=%+v)", tc.name, restEdge, hoverEdge)
			}

			h.Press(pt(cx, cy), 0)
			pressEdge := h.Image().RGBAAt(edgeX, edgeY)
			if pressEdge == restEdge {
				t.Fatalf("%s: Quiet press did not paint high-contrast border (rest=%+v press=%+v)", tc.name, restEdge, pressEdge)
			}
			if tok.Action.GhostBorderHover != tok.Action.GhostBorderPressed && pressEdge == hoverEdge {
				t.Fatalf("%s: Quiet press border did not change from hover border (%+v)", tc.name, pressEdge)
			}
		})
	}
}

// TestRecorderInPlaceVisualEvidence renders three-theme contact sheets
// (Moon Light, Moon Dark, OLED Pure Black) when MILA_RECORDER_SHOTS is set.
func TestRecorderInPlaceVisualEvidence(t *testing.T) {
	outDir := os.Getenv("MILA_RECORDER_SHOTS")
	if outDir == "" {
		return
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	modes := []struct {
		slug string
		name string
		mode theme.AppearanceMode
	}{
		{"light", "Moon Light", theme.AppearanceLight},
		{"dark", "Moon Dark", theme.AppearanceDark},
		{"oled", "OLED Pure Black", theme.AppearanceBlack},
	}

	for _, tm := range modes {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: tm.mode})
		tok := app.Tokens()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(20), s.Gap(16)).Children(func() {
				ui.Text(fmt.Sprintf("In-Place Recorder · %s (28x28 pairing + Appearances & Sizes)", tm.name)).
					Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(tok.Text.Primary))

				ui.Text("1. Beside SendButton on Composer surface (28 DIP Quiet)").
					Style(s.FontSize(11), s.TextColor(tok.Text.Muted))
				ui.Row().Style(s.Gap(12), s.Wrap(true)).Children(func() {
					type cell struct {
						key      string
						title    string
						phase    recorder.Phase
						disabled bool
						sendEmp  bool
					}
					cells := []cell{
						{"idle-ready", "Idle + Send", recorder.Idle, false, false},
						{"idle-focus", "Idle Focus", recorder.Idle, false, false},
						{"rec-ready", "Recording + Send", recorder.Recording, false, false},
						{"rec-focus", "Rec Focus", recorder.Recording, false, false},
						{"proc-ready", "Processing + Send", recorder.Processing, false, false},
						{"proc-focus", "Proc Focus", recorder.Processing, false, false},
						{"proc-empty", "Proc + Empty Send", recorder.Processing, false, true},
						{"disabled", "Disabled", recorder.Idle, true, true},
					}
					for _, cl := range cells {
						ui.Column().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
							ui.Row().Style(
								s.Height(44), s.Padding(0, 10), s.Gap(6), s.Align(s.Center),
								s.Radius(12), s.Background(tok.Surface.Raised), s.BorderWidth(1), s.BorderColor(tok.Border.Control),
							).Children(func() {
								recorder.Recorder(recorder.Options{
									Expansion:    recorder.InPlace,
									Size:         recorder.SizeSmall,
									Appearance:   recorder.Quiet,
									Phase:        cl.phase,
									Elapsed:      9 * time.Second,
									Disabled:     cl.disabled,
									StartLabel:   "start-" + cl.key,
									ConfirmLabel: "confirm-" + cl.key,
									BusyLabel:    "busy-" + cl.key,
									OnStart:      func() {},
									OnConfirm:    func() {},
									OnCancel:     func() {},
								})
								button.SendButton(button.SendButtonOptions{
									Status: func() button.SendStatus { return button.SendIdle }, Empty: prop.Flag(cl.sendEmp),
									Size: button.Small, Shape: button.SendRound,
									OnSend: func() {},
								})
							})
							ui.Text(cl.title).Style(s.FontSize(11), s.TextColor(tok.Text.Muted))
						})
					}
				})

				ui.Text("2. Appearances (Quiet / Outline / Soft) × Phases (Idle / Recording / Processing) at 36 DIP").
					Style(s.FontSize(11), s.TextColor(tok.Text.Muted))
				ui.Row().Style(s.Gap(18)).Children(func() {
					for _, ap := range []struct {
						name string
						val  recorder.Appearance
					}{
						{"Quiet", recorder.Quiet},
						{"Outline", recorder.Outline},
						{"Soft", recorder.Soft},
					} {
						ui.Column().Style(s.Gap(6)).Children(func() {
							ui.Text(ap.name).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(tok.Text.Secondary))
							ui.Row().Style(
								s.Gap(10), s.Align(s.Center), s.Padding(8, 12), s.Radius(12),
								s.Background(tok.Surface.Raised), s.BorderWidth(1), s.BorderColor(tok.Border.Subtle),
							).Children(func() {
								for _, ph := range []recorder.Phase{recorder.Idle, recorder.Recording, recorder.Processing} {
									recorder.Recorder(recorder.Options{
										Expansion:  recorder.InPlace,
										Size:       recorder.SizeMedium,
										Appearance: ap.val,
										Phase:      ph,
										Elapsed:    14 * time.Second,
										OnStart:    func() {},
										OnConfirm:  func() {},
										OnCancel:   func() {},
									})
								}
							})
						})
					}
				})

				ui.Text("3. Sizes (Small 28 / Medium 36 / Default 40 DIP)").
					Style(s.FontSize(11), s.TextColor(tok.Text.Muted))
				ui.Row().Style(s.Gap(18), s.Align(s.Center)).Children(func() {
					for _, sz := range []struct {
						name string
						val  recorder.Size
						bs   button.Size
						d    float32
					}{
						{"Small 28", recorder.SizeSmall, button.Small, 28},
						{"Medium 36", recorder.SizeMedium, button.Medium, 36},
						{"Default 40", recorder.SizeDefault, button.Medium, 40},
					} {
						ui.Column().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
							ui.Row().Style(
								s.Gap(8), s.Align(s.Center), s.Padding(8, 12), s.Radius(12),
								s.Background(tok.Surface.Raised), s.BorderWidth(1), s.BorderColor(tok.Border.Subtle),
							).Children(func() {
								recorder.Recorder(recorder.Options{
									Expansion: recorder.InPlace, Size: sz.val, Appearance: recorder.Outline,
									Phase: recorder.Idle, OnStart: func() {},
								})
								recorder.Recorder(recorder.Options{
									Expansion: recorder.InPlace, Size: sz.val, Appearance: recorder.Outline,
									Phase: recorder.Recording, Elapsed: 7 * time.Second, OnConfirm: func() {}, OnCancel: func() {},
								})
								recorder.Recorder(recorder.Options{
									Expansion: recorder.InPlace, Size: sz.val, Appearance: recorder.Outline,
									Phase: recorder.Processing, Elapsed: 7 * time.Second, OnCancel: func() {},
								})
								sb := button.SendButton(button.SendButtonOptions{
									Status: func() button.SendStatus { return button.SendIdle }, Size: sz.bs, Shape: button.SendRound, OnSend: func() {},
								})
								if sz.d == 40 {
									sb.Style(s.Width(40), s.Height(40), s.Radius(20))
								}
							})
							ui.Text(sz.name).Style(s.FontSize(11), s.TextColor(tok.Text.Muted))
						})
					}
				})
			})
		}, testkit.WithSize(920, 420), testkit.WithMode(tm.mode))
		h.SetLocale("en")
		h.Advance(700 * time.Millisecond)

		save := func(suffix string) {
			t.Helper()
			dst := filepath.Join(outDir, fmt.Sprintf("inplace-%s-%s.png", tm.slug, suffix))
			f, err := os.Create(dst)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if err := png.Encode(f, h.Image()); err != nil {
				t.Fatal(err)
			}
		}

		save("sheet")
		for _, target := range []struct {
			suffix string
			label  string
		}{
			{"focus-idle", "start-idle-focus"},
			{"focus-recording", "confirm-rec-focus"},
			{"focus-processing", "busy-proc-focus"},
		} {
			for range 20 {
				if h.Focused(target.label) {
					break
				}
				h.Key(0, ui.KeyTab)
			}
			if !h.Focused(target.label) {
				t.Fatalf("%s: could not Tab to %s", tm.slug, target.label)
			}
			save(target.suffix)
		}
	}
}

func TestRecorderInPlaceLateDisabledStopsAnimation(t *testing.T) {
	for _, phase := range []recorder.Phase{recorder.Recording, recorder.Processing} {
		disabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Padding(20)).Disabled(disabled).Children(func() {
				recorder.Recorder(recorder.Options{Expansion: recorder.InPlace, Phase: phase})
			})
		}, testkit.WithSize(220, 100), testkit.WithMode(theme.AppearanceLight))
		if !frameActive(h) {
			t.Fatalf("phase %v did not animate", phase)
		}
		disabled.Set(true)
		h.Frame()
		h.Advance(time.Second)
		if frameActive(h) {
			t.Fatalf("phase %v kept animating under a disabled ancestor", phase)
		}
		disabled.Set(false)
		h.Frame()
		h.Advance(100 * time.Millisecond)
		if !frameActive(h) {
			t.Fatalf("phase %v did not resume animation", phase)
		}
	}
}
