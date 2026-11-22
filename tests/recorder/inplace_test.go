package recorder_test

import (
	"bytes"
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
			phase := recorder.Idle
			elapsed := 12 * time.Second
			starts, confirms, cancels := 0, 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Row(c).Padding(20).Gap(6).AlignItems(ui.Center).Children(func() {
					c.Key("voice")
					recorder.Recorder(c, recorder.Options{
						Expansion:    recorder.InPlace,
						Size:         tc.size,
						Appearance:   recorder.Quiet,
						Phase:        phase,
						Elapsed:      elapsed,
						ReduceMotion: true,
						OnStart:      func() { starts++; phase = recorder.Recording },
						OnConfirm:    func() { confirms++; phase = recorder.Processing },
						OnCancel:     func() { cancels++; phase = recorder.Idle },
					})
					c.Key("send")
					button.SendButton(c, button.SendButtonOptions{
						Status: button.SendIdle, Empty: false, ReduceMotion: true,
						Size: button.Small, Shape: button.SendRound, OnSend: func() {},
					})
				})
			}, 240, 100)
			tt.SetLocale("en")

			idleRect, ok := tt.Find("Start recording")
			if !ok {
				t.Fatal("missing idle in-place recorder")
			}
			sendBefore, ok := tt.Find("Send")
			if !ok {
				t.Fatal("missing sibling Send button")
			}
			if idleRect.W != tc.slot || idleRect.H != tc.slot {
				t.Fatalf("idle rect = %+v, want %vx%v", idleRect, tc.slot, tc.slot)
			}

			// Click at center to start recording.
			cx, cy := idleRect.X+idleRect.W/2, idleRect.Y+idleRect.H/2
			tt.ClickAt(cx, cy)
			if starts != 1 || phase != recorder.Recording {
				t.Fatalf("click did not start recording: starts=%d phase=%v", starts, phase)
			}
			recRect, ok := tt.Find("Finish recording")
			if !ok {
				t.Fatal("missing finish button while recording")
			}
			sendDuring, _ := tt.Find("Send")
			if recRect != idleRect || sendDuring != sendBefore {
				t.Fatalf("recording shifted geometry: idle=%+v rec=%+v send=%+v->%+v", idleRect, recRect, sendBefore, sendDuring)
			}
			if acc, ok := tt.Access("Finish recording"); !ok || acc.Value != "0:12" {
				t.Fatalf("recording accessible value = %+v, want 0:12", acc)
			}

			// Click the exact same center to confirm and enter Processing.
			tt.ClickAt(cx, cy)
			if confirms != 1 || phase != recorder.Processing {
				t.Fatalf("second click did not enter processing: confirms=%d phase=%v", confirms, phase)
			}
			procRect, ok := tt.Find("Processing")
			if !ok {
				t.Fatal("missing processing button")
			}
			sendProc, _ := tt.Find("Send")
			if procRect != idleRect || sendProc != sendBefore {
				t.Fatalf("processing shifted geometry: idle=%+v proc=%+v send=%+v->%+v", idleRect, procRect, sendBefore, sendProc)
			}
			procAcc, ok := tt.AccessByRole(ui.RoleButton, "Processing")
			if !ok || !procAcc.Disabled || !procAcc.Busy {
				t.Fatalf("processing accessibility = %+v, want disabled+busy", procAcc)
			}

			// Clicking during Processing is ignored.
			tt.ClickAt(cx, cy)
			if starts != 1 || confirms != 1 || cancels != 0 || phase != recorder.Processing {
				t.Fatalf("click during processing emitted unexpected action: s=%d c=%d x=%d phase=%v", starts, confirms, cancels, phase)
			}

			// Focus remained on the button during Processing, so Escape cancels it.
			if !tt.Focused("Processing") {
				t.Fatal("processing dropped keyboard focus")
			}
			tt.Key(0, ui.KeyEscape)
			if cancels != 1 || phase != recorder.Idle || !tt.Focused("Start recording") {
				t.Fatalf("Escape during processing failed: cancels=%d phase=%v focused=%t", cancels, phase, tt.Focused("Start recording"))
			}
		})
	}
}

func TestRecorderInPlaceKeyboardFocusAndEscape(t *testing.T) {
	phase := recorder.Idle
	starts, confirms, cancels := 0, 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Padding(20).Children(func() {
			c.Key("voice")
			recorder.Recorder(c, recorder.Options{
				Expansion: recorder.InPlace,
				Size:      recorder.SizeSmall,
				Phase:     phase,
				Elapsed:   5 * time.Second,
				OnStart:   func() { starts++; phase = recorder.Recording },
				OnConfirm: func() { confirms++; phase = recorder.Processing },
				OnCancel:  func() { cancels++; phase = recorder.Idle },
			})
		})
	}, 200, 100)
	tt.SetLocale("en")

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Start recording") {
		t.Fatal("Tab did not focus idle in-place recorder")
	}
	tt.Key(0, ui.KeyEnter)
	if starts != 1 || phase != recorder.Recording || !tt.Focused("Finish recording") {
		t.Fatalf("Enter did not start or retain focus: starts=%d phase=%v focused=%t", starts, phase, tt.Focused("Finish recording"))
	}
	tt.Key(0, ui.KeyEscape)
	if cancels != 1 || phase != recorder.Idle || !tt.Focused("Start recording") {
		t.Fatalf("Escape did not cancel recording: cancels=%d phase=%v focused=%t", cancels, phase, tt.Focused("Start recording"))
	}

	// Space starts, Space confirms, Escape cancels Processing.
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeySpace)
	if starts != 2 || confirms != 1 || phase != recorder.Processing || !tt.Focused("Processing") {
		t.Fatalf("Space flow failed: starts=%d confirms=%d phase=%v focused=%t", starts, confirms, phase, tt.Focused("Processing"))
	}
	tt.Key(0, ui.KeyEscape)
	if cancels != 2 || phase != recorder.Idle || !tt.Focused("Start recording") {
		t.Fatalf("Escape did not cancel processing: cancels=%d phase=%v focused=%t", cancels, phase, tt.Focused("Start recording"))
	}
}

func TestRecorderInPlacePressDoesNotCrossHostPhaseChange(t *testing.T) {
	phase := recorder.Idle
	starts, confirms := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Padding(20).Children(func() {
			c.Key("voice")
			recorder.Recorder(c, recorder.Options{
				Expansion: recorder.InPlace,
				Size:      recorder.SizeSmall,
				Phase:     phase,
				OnStart:   func() { starts++; phase = recorder.Recording },
				OnConfirm: func() { confirms++; phase = recorder.Processing },
			})
		})
	}, 200, 100)
	tt.SetLocale("en")

	r, ok := tt.Find("Start recording")
	if !ok {
		t.Fatal("missing start button")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	phase = recorder.Recording
	tt.Frame()
	tt.Release(x, y)
	if starts != 0 || confirms != 0 {
		t.Fatalf("press crossed host phase change: starts=%d confirms=%d", starts, confirms)
	}
}

func TestRecorderInPlaceDisabledAndNilCallbacks(t *testing.T) {
	phase := recorder.Idle
	disabled := true
	calls := 0
	var onStart func() = func() { calls++ }
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Padding(20).Children(func() {
			c.Key("voice")
			recorder.Recorder(c, recorder.Options{
				Expansion:    recorder.InPlace,
				Size:         recorder.SizeSmall,
				Phase:        phase,
				Disabled:     disabled,
				ReduceMotion: true,
				OnStart:      onStart,
				OnConfirm:    func() { calls++ },
				OnCancel:     func() { calls++ },
			})
		})
	}, 200, 100)
	tt.SetLocale("en")

	_ = tt.Click("Start recording")
	phase = recorder.Recording
	tt.Frame()
	_ = tt.Click("Finish recording")
	tt.Key(0, ui.KeyEscape)
	if calls != 0 {
		t.Fatalf("disabled in-place recorder fired %d callbacks", calls)
	}

	disabled, phase, onStart = false, recorder.Idle, nil
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "Start recording")
	if !ok || !info.Disabled {
		t.Fatalf("nil OnStart remained enabled: %+v", info)
	}
	if tt.FramePending() {
		t.Fatal("disabled idle in-place recorder requested frames")
	}
}

func TestRecorderInPlaceMotionPaintsWithoutViewRebuildsAndSettles(t *testing.T) {
	phase := recorder.Idle
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Padding(20).Children(func() {
			c.Key("voice")
			recorder.Recorder(c, recorder.Options{
				Expansion: recorder.InPlace,
				Size:      recorder.SizeSmall,
				Phase:     phase,
				Elapsed:   3 * time.Second,
				OnStart:   func() { phase = recorder.Recording },
				OnConfirm: func() { phase = recorder.Processing },
				OnCancel:  func() { phase = recorder.Idle },
			})
		})
	}, 200, 100)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("idle in-place recorder kept requesting frames")
	}

	// Recording pulse paints without rebuilding the view and pauses when inactive/hidden/reduced.
	phase = recorder.Recording
	tt.Frame()
	tt.Advance(250 * time.Millisecond) // finish 150ms glyph crossfade
	assertAnimated := func(label string, moving bool) {
		t.Helper()
		beforeBuilds := builds
		beforePix := bytes.Clone(tt.Image().Pix)
		tt.Advance(300 * time.Millisecond)
		moved := !bytes.Equal(beforePix, tt.Image().Pix)
		if moved != moving || tt.FramePending() != moving {
			t.Fatalf("%s: moved=%v pending=%v, want %v", label, moved, tt.FramePending(), moving)
		}
		if builds != beforeBuilds {
			t.Fatalf("%s rebuilt view %d times during animation", label, builds-beforeBuilds)
		}
	}
	assertAnimated("recording active", true)
	tt.SetWindowActive(false)
	assertAnimated("recording inactive", false)
	tt.SetWindowActive(true)
	assertAnimated("recording active again", true)
	tt.SetWindowHidden(true)
	assertAnimated("recording hidden", false)
	tt.SetWindowHidden(false)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	assertAnimated("recording reduced", false)
	tt.SetPreferences(ui.Preferences{})

	// Processing ring paints without rebuilding the view and pauses properly.
	phase = recorder.Processing
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	assertAnimated("processing active", true)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	assertAnimated("processing reduced", false)
	tt.SetPreferences(ui.Preferences{})

	// Returning to Idle settles with zero pending frames.
	phase = recorder.Idle
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("settled idle in-place recorder kept requesting frames")
	}
}

func TestRecorderInPlaceTooltipWaitsForPointerReentry(t *testing.T) {
	phase := recorder.Idle
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Padding(20).Children(func() {
			c.Key("voice")
			recorder.Recorder(c, recorder.Options{
				Expansion:    recorder.InPlace,
				Size:         recorder.SizeSmall,
				Phase:        phase,
				Elapsed:      4 * time.Second,
				ReduceMotion: true,
				OnStart:      func() { phase = recorder.Recording },
				OnConfirm:    func() { phase = recorder.Processing },
				OnCancel:     func() { phase = recorder.Idle },
			})
		})
	}, 260, 120)
	tt.SetLocale("en")

	r, ok := tt.Find("Start recording")
	if !ok {
		t.Fatal("missing start button")
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	tt.Move(cx, cy)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("hovering idle in-place recorder did not show tooltip")
	}

	tt.ClickAt(cx, cy)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("tooltip stayed visible across phase change under stationary pointer")
	}
	acc, ok := tt.AccessByRole(ui.RoleButton, "Finish recording")
	if !ok || acc.Description == "" {
		t.Fatalf("accessible description lost while tooltip suppressed: %+v", acc)
	}

	// Moving out and back shows the new Recording tooltip with elapsed time.
	tt.Move(4, 4)
	tt.Move(cx, cy)
	tt.Advance(time.Second)
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || tip.Name != "Finish recording · 0:04 (Esc to cancel)" {
		t.Fatalf("re-entered recording tooltip = %+v, want elapsed+cancel hint", tip)
	}
}

func TestRecorderInPlaceSamplesDriveEqualizer(t *testing.T) {
	samples := []float32{0.05, 0.05, 0.05, 0.05}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Padding(20).Children(func() {
			c.Key("voice")
			recorder.Recorder(c, recorder.Options{
				Expansion: recorder.InPlace,
				Size:      recorder.SizeMedium,
				Phase:     recorder.Recording,
				Elapsed:   2 * time.Second,
				Samples:   samples,
				OnConfirm: func() {},
				OnCancel:  func() {},
			})
		})
	}, 140, 100)
	tt.SetLocale("en")
	tt.Advance(250 * time.Millisecond)
	tt.SetWindowActive(false) // pause clock so only sample amplitude varies
	tt.Frame()
	quietPix := bytes.Clone(tt.Image().Pix)

	samples = []float32{0.95, 1.0, 0.9, 1.0}
	tt.Frame()
	loudPix := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(quietPix, loudPix) {
		t.Fatal("live samples did not drive in-place equalizer visual output")
	}

	// Non-finite and out-of-range samples must sanitize cleanly without panicking.
	samples = []float32{float32(math.NaN()), float32(math.Inf(1)), -2.5, 4.0}
	tt.Frame()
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
		tok := theme.TokensForAppearance(app)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(app.Theme)
			ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Gap(16).Children(func() {
				ui.Text(c, fmt.Sprintf("In-Place Recorder · %s (Composer-08 28x28 pairing + Appearances & Sizes)", tm.name)).
					FontSize(14).FontWeight(600).TextColor(tok.Text.Primary)

				// Row 1: Composer card surface, 28x28 Quiet next to SendButton (ready & empty).
				ui.Text(c, "1. Beside SendButton on Composer surface (28 DIP Quiet)").FontSize(11).TextColor(tok.Text.Muted)
				ui.Row(c).Gap(12).Wrap().Children(func() {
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
						c.Key("cell-" + cl.key)
						ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Row(c).Height(44).Padding(0, 10).Gap(6).AlignItems(ui.Center).
								Radius(12).Background(tok.Surface.Raised).Border(1, tok.Border.Control).Children(func() {
								c.Key("rec-" + cl.key)
								recorder.Recorder(c, recorder.Options{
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
								c.Key("send-" + cl.key)
								button.SendButton(c, button.SendButtonOptions{
									Status: button.SendIdle, Empty: cl.sendEmp,
									Size: button.Small, Shape: button.SendRound,
									OnSend: func() {},
								})
							})
							ui.Text(c, cl.title).FontSize(11).TextColor(tok.Text.Muted)
						})
					}
				})

				// Row 2: Hover states on Quiet, Outline, Soft across Idle and Recording.
				ui.Text(c, "2. Appearances (Quiet / Outline / Soft) × Phases (Idle / Recording / Processing) at 36 DIP").FontSize(11).TextColor(tok.Text.Muted)
				ui.Row(c).Gap(18).Children(func() {
					for _, ap := range []struct {
						name string
						val  recorder.Appearance
					}{
						{"Quiet", recorder.Quiet},
						{"Outline", recorder.Outline},
						{"Soft", recorder.Soft},
					} {
						c.Key("ap-" + ap.name)
						ui.Column(c).Gap(6).Children(func() {
							ui.Text(c, ap.name).FontSize(11).FontWeight(500).TextColor(tok.Text.Secondary)
							ui.Row(c).Gap(10).AlignItems(ui.Center).Padding(8, 12).Radius(12).
								Background(tok.Surface.Raised).Border(1, tok.Border.Subtle).Children(func() {
								for _, ph := range []struct {
									k string
									p recorder.Phase
								}{
									{"idle", recorder.Idle},
									{"rec", recorder.Recording},
									{"proc", recorder.Processing},
								} {
									c.Key(ap.name + "-" + ph.k)
									recorder.Recorder(c, recorder.Options{
										Expansion:  recorder.InPlace,
										Size:       recorder.SizeMedium,
										Appearance: ap.val,
										Phase:      ph.p,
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

				// Row 3: Sizes (28 / 36 / 40 DIP) beside matching round SendButton.
				ui.Text(c, "3. Sizes (Small 28 / Medium 36 / Default 40 DIP)").FontSize(11).TextColor(tok.Text.Muted)
				ui.Row(c).Gap(18).AlignItems(ui.Center).Children(func() {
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
						c.Key("sz-" + sz.name)
						ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(8, 12).Radius(12).
								Background(tok.Surface.Raised).Border(1, tok.Border.Subtle).Children(func() {
								c.Key("sz-i-" + sz.name)
								recorder.Recorder(c, recorder.Options{
									Expansion: recorder.InPlace, Size: sz.val, Appearance: recorder.Outline,
									Phase: recorder.Idle, OnStart: func() {},
								})
								c.Key("sz-r-" + sz.name)
								recorder.Recorder(c, recorder.Options{
									Expansion: recorder.InPlace, Size: sz.val, Appearance: recorder.Outline,
									Phase: recorder.Recording, Elapsed: 7 * time.Second, OnConfirm: func() {}, OnCancel: func() {},
								})
								c.Key("sz-p-" + sz.name)
								recorder.Recorder(c, recorder.Options{
									Expansion: recorder.InPlace, Size: sz.val, Appearance: recorder.Outline,
									Phase: recorder.Processing, Elapsed: 7 * time.Second, OnCancel: func() {},
								})
								c.Key("sz-s-" + sz.name)
								sb := button.SendButton(c, button.SendButtonOptions{
									Status: button.SendIdle, Size: sz.bs, Shape: button.SendRound, OnSend: func() {},
								})
								if sz.d == 40 {
									sb.Size(40, 40).Radius(20)
								}
							})
							ui.Text(c, sz.name).FontSize(11).TextColor(tok.Text.Muted)
						})
					}
				})
			})
		}, 920, 420)
		tt.SetLocale("en")
		// Advance to mid-pulse (700ms) so the live breathing ring and processing arc are mid-motion.
		tt.Advance(700 * time.Millisecond)

		save := func(suffix string) {
			t.Helper()
			dst := filepath.Join(outDir, fmt.Sprintf("inplace-%s-%s.png", tm.slug, suffix))
			f, err := os.Create(dst)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if err := png.Encode(f, tt.Image()); err != nil {
				t.Fatal(err)
			}
		}

		// Capture resting sheet (with mid-pulse recording + spinning processing).
		save("sheet")

		// Capture keyboard focus on Idle, Recording, and Processing via Tab.
		for _, target := range []struct {
			suffix string
			label  string
		}{
			{"focus-idle", "start-idle-focus"},
			{"focus-recording", "confirm-rec-focus"},
			{"focus-processing", "busy-proc-focus"},
		} {
			for range 20 {
				if tt.Focused(target.label) {
					break
				}
				tt.Key(0, ui.KeyTab)
			}
			if !tt.Focused(target.label) {
				t.Fatalf("%s: could not Tab to %s", tm.slug, target.label)
			}
			save(target.suffix)
		}
	}
}
