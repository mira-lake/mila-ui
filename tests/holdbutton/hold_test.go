package holdbutton_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoldButtonContinuousPointerAndOnceOnly(t *testing.T) {
	for _, pointer := range []ui.PointerType{ui.PointerMouse, ui.PointerTouch, ui.PointerPen} {
		t.Run(string(rune('0'+pointer)), func(t *testing.T) {
			confirmed := ui.NewSignal(false)
			calls := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(20)).Children(func() {
					holdbutton.Button(confirmed, "Hold to delete", holdbutton.Options{
						Style:     button.Style{Variant: button.Danger},
						OnConfirm: func() { calls++ },
					})
				})
			}, testkit.WithSize(400, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.UsePointer(pointer, .5)
			r := tt.MustFind("Hold to delete")
			pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			_ = tt.Click("Hold to delete")
			if confirmed.Peek() || calls != 0 {
				t.Fatal("a tap confirmed")
			}
			tt.Press(pt, 0)
			tt.Advance(350 * time.Millisecond)
			tt.Release(pt)
			tt.Press(pt, 0)
			tt.Advance(350 * time.Millisecond)
			if confirmed.Peek() {
				t.Fatal("separate holds accumulated")
			}
			frame := bytes.Clone(tt.Image().Pix)
			tt.AssertBudget("hold progress paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				tt.Advance(100 * time.Millisecond)
			})
			if bytes.Equal(frame, tt.Image().Pix) {
				t.Fatal("fill did not paint during hold")
			}
			tt.Advance(150 * time.Millisecond)
			if !confirmed.Peek() || calls != 1 {
				t.Fatalf("threshold confirmed=%v calls=%d", confirmed.Peek(), calls)
			}
			tt.Advance(2 * time.Second)
			if calls != 1 {
				t.Fatal("holding repeated the action")
			}
			info, ok := tt.AccessByRole(ui.RoleButton, "已确认")
			if !ok || !info.Disabled {
				t.Fatal("confirmation did not latch")
			}
			tt.Release(pt)
			confirmed.Set(false)
			tt.Frame()
			tt.Press(pt, 0)
			tt.Advance(600 * time.Millisecond)
			if calls != 2 {
				t.Fatal("host reset did not rearm")
			}
			tt.Release(pt)
		})
	}
}

func TestHoldButtonDangerRestrainedFillAcrossThemes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, pointer := range []bool{false, true} {
			input := "keyboard"
			if pointer {
				input = "pointer"
			}
			t.Run(fmt.Sprintf("%s/%s", mode, input), func(t *testing.T) {
				confirmed := ui.NewSignal(false)
				tt := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Padding(20),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					).Children(func() {
						holdbutton.Button(confirmed, "Hold to delete", holdbutton.Options{
							Duration:  time.Second,
							Style:     button.Style{Variant: button.Danger},
							OnConfirm: func() { t.Fatal("confirmed early") },
						})
					})
				}, testkit.WithSize(400, 140), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				tok := tt.Tokens().Peek()
				r := tt.MustFind("Hold to delete")
				pt := ui.Point{X: r.X + r.W - 8, Y: r.Y + r.H/2}
				if pointer {
					tt.Press(pt, 0)
				} else {
					tt.Key(0, ui.KeyTab)
					tt.KeyPress(0, ui.KeySpace)
				}
				tt.Advance(384 * time.Millisecond)
				img := tt.Image()
				sampleAt := func(x, y int) s.Color {
					p := img.RGBAAt(x, y)
					return s.RGB(p.R, p.G, p.B)
				}
				topY := int(r.Y + 4)
				filled := sampleAt(int(r.X+r.W*.12), topY)
				unfilled := sampleAt(int(r.X+r.W-10), topY)
				edge := sampleAt(int(r.X+r.W*.40-1), topY)
				if edge != tok.Status.Danger.Mark {
					t.Fatalf("progress edge = %v, want solid danger mark %v", edge, tok.Status.Danger.Mark)
				}
				if filled == unfilled {
					t.Fatalf("filled region matches unfilled face %v", unfilled)
				}
				if ratio := theme.ContrastRatio(edge, unfilled); ratio < theme.ContrastNonText {
					t.Fatalf("edge contrast vs unfilled = %.2f (%v vs %v), want >= 3:1", ratio, edge, unfilled)
				}
				if ratio := theme.ContrastRatio(edge, filled); ratio < theme.ContrastNonText {
					t.Fatalf("edge contrast vs filled = %.2f (%v vs %v), want >= 3:1", ratio, edge, filled)
				}
				if ratio := theme.ContrastRatio(tok.Action.DangerText, filled); ratio < theme.ContrastNormalText {
					t.Fatalf("DangerText contrast on filled = %.2f (%v on %v), want >= 4.5:1", ratio, tok.Action.DangerText, filled)
				}
				if mode == theme.AppearanceBlack {
					if filled != tok.Action.DangerSurfacePressed {
						t.Fatalf("OLED danger hold fill = %v, want DangerSurfacePressed %v", filled, tok.Action.DangerSurfacePressed)
					}
					wantBorder := color.RGBA{R: tok.Action.DangerBorder.R, G: tok.Action.DangerBorder.G, B: tok.Action.DangerBorder.B, A: 255}
					borderHits := 0
					for x := int(r.X) + 8; x < int(r.X+r.W*.35); x++ {
						if img.RGBAAt(x, int(r.Y)) == wantBorder || img.RGBAAt(x, int(r.Y)+1) == wantBorder {
							borderHits++
						}
					}
					if borderHits < 4 {
						t.Fatalf("OLED danger border covered by hold fill: hits=%d want >= 4", borderHits)
					}
				}
				if pointer {
					tt.Release(pt)
				} else {
					tt.KeyRelease(0, ui.KeySpace)
				}
			})
		}
	}
}

func TestHoldButtonCancellationAndKeyboard(t *testing.T) {
	for _, mode := range []string{"leave", "cancel", "disabled", "busy", "hidden", "window-hidden", "removed", "blur", "pointer-tab", "escape", "duration"} {
		t.Run(mode, func(t *testing.T) {
			confirmed := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			busy := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			removed := ui.NewSignal(false)
			duration := ui.NewSignal(time.Second)
			calls := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(20)).Children(func() {
					ui.Column().Hidden(hidden).Children(func() {
						ui.Show(func() bool { return !removed.Get() }, func() {
							ui.DynamicOn(duration.Get, func(dur time.Duration) {
								holdbutton.Button(confirmed, "Hold", holdbutton.Options{
									Duration: dur,
									Style: button.Style{
										Busy: busy.Get,
									},
									OnConfirm: func() { calls++ },
								}).Disabled(disabled)
							})
						})
					})
					ui.Button("Other")
				})
			}, testkit.WithSize(400, 180), testkit.WithReduceMotion(true))
			r := tt.MustFind("Hold")
			pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			keyboard := mode == "blur" || mode == "escape"
			if keyboard {
				tt.Key(0, ui.KeyTab)
				tt.KeyPress(0, ui.KeySpace)
			} else {
				tt.Press(pt, 0)
			}
			tt.Advance(500 * time.Millisecond)
			switch mode {
			case "leave":
				tt.MoveTo(ui.Point{X: 380, Y: 160})
				tt.MoveTo(pt)
			case "cancel":
				tt.CancelPress()
			case "disabled":
				disabled.Set(true)
			case "busy":
				busy.Set(true)
			case "hidden":
				hidden.Set(true)
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "removed":
				removed.Set(true)
			case "blur", "pointer-tab":
				tt.Key(0, ui.KeyTab)
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "duration":
				duration.Set(2 * time.Second)
			}
			tt.Frame()
			tt.Advance(3 * time.Second)
			if confirmed.Peek() || calls != 0 {
				t.Fatalf("%s did not cancel", mode)
			}
			disabled.Set(false)
			busy.Set(false)
			hidden.Set(false)
			removed.Set(false)
			tt.SetWindowHidden(false)
			tt.Release(pt)
			tt.KeyRelease(0, ui.KeySpace)
			tt.Frame()
			tt.Advance(time.Second)
			if testkit.MotionPending(tt) {
				t.Fatalf("canceled hold keeps scheduling frames: frame=%t anim=%t timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
			}
		})
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		confirmed := ui.NewSignal(false)
		calls := 0
		tt := testkit.New(t, func() {
			holdbutton.Button(confirmed, "Hold", holdbutton.Options{OnConfirm: func() { calls++ }})
		}, testkit.WithSize(300, 100))
		tt.Key(0, ui.KeyTab)
		tt.Key(0, key)
		if confirmed.Peek() {
			t.Fatal("key tap confirmed")
		}
		tt.KeyPress(0, key)
		tt.Advance(300 * time.Millisecond)
		tt.KeyRepeat(0, key)
		tt.Advance(300 * time.Millisecond)
		if !confirmed.Peek() || calls != 1 {
			t.Fatal("continuous key hold did not confirm once")
		}
		tt.KeyRepeat(0, key)
		tt.Advance(time.Second)
		if calls != 1 {
			t.Fatal("key repeat confirmed again")
		}
		tt.KeyRelease(0, key)
	}
}

func TestHoldButtonResetNeedsFreshInput(t *testing.T) {
	for _, keyboard := range []bool{false, true} {
		confirmed := ui.NewSignal(false)
		calls := 0
		tt := testkit.New(t, func() {
			holdbutton.Button(confirmed, "Hold", holdbutton.Options{
				OnConfirm: func() { calls++; confirmed.Set(false) },
			})
		}, testkit.WithSize(300, 100), testkit.WithReduceMotion(true))
		r := tt.MustFind("Hold")
		pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
		if keyboard {
			tt.Key(0, ui.KeyTab)
			tt.KeyPress(0, ui.KeyEnter)
		} else {
			tt.Press(pt, 0)
		}
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
		if keyboard {
			tt.KeyRepeat(0, ui.KeyEnter)
		}
		tt.Advance(3 * time.Second)
		if calls != 1 {
			t.Fatalf("reset repeated held input: %d", calls)
		}
		if keyboard {
			tt.KeyRelease(0, ui.KeyEnter)
			tt.KeyPress(0, ui.KeyEnter)
		} else {
			tt.Release(pt)
			tt.Press(pt, 0)
		}
		tt.Advance(600 * time.Millisecond)
		if calls != 2 {
			t.Fatal("fresh input did not rearm after immediate host reset")
		}
		if keyboard {
			tt.KeyRelease(0, ui.KeyEnter)
		} else {
			tt.Release(pt)
		}
	}
}

func TestHoldButtonScopedActionKeysAndEscape(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		t.Run(fmt.Sprint(key), func(t *testing.T) {
			confirmed := ui.NewSignal(false)
			var confirms, hostActions, escapes int
			tt := testkit.New(t, func() {
				ui.Column().
					OnShortcut(0, key, func() { hostActions++ }).
					OnShortcut(0, ui.KeyEscape, func() { escapes++ }).
					Children(func() {
						holdbutton.Button(confirmed, "Hold", holdbutton.Options{
							OnConfirm: func() { confirms++ },
						})
						ui.Button("Next")
					})
			}, testkit.WithSize(300, 120))
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Hold") {
				t.Fatal("Hold did not receive focus")
			}
			tt.KeyPress(0, key)
			tt.Advance(300 * time.Millisecond)
			if hostActions != 0 {
				t.Fatalf("holding the focused button fired the host action %d times", hostActions)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			if confirmed.Peek() || confirms != 0 || escapes != 1 {
				t.Fatalf("Escape did not cancel and reach the host: confirmed=%v confirms=%d escapes=%d", confirmed.Peek(), confirms, escapes)
			}
			tt.KeyRelease(0, key)
			tt.KeyPress(0, key)
			tt.Advance(600 * time.Millisecond)
			if !confirmed.Peek() || confirms != 1 || hostActions != 0 {
				t.Fatalf("fresh hold failed: confirmed=%v confirms=%d hostActions=%d", confirmed.Peek(), confirms, hostActions)
			}
			tt.KeyRelease(0, key)
		})
	}
}

func TestHoldButtonHostDisablesAsItHidesAtDeadline(t *testing.T) {
	hidden := ui.NewSignal(false)
	confirmed := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Hidden(hidden).Children(func() {
			holdbutton.Button(confirmed, "Hold", holdbutton.Options{}).Disabled(hidden)
		})
	}, testkit.WithSize(300, 100))
	tt.Key(0, ui.KeyTab)
	tt.KeyPress(0, ui.KeyEnter)
	tt.Advance(580 * time.Millisecond)
	hidden.Set(true)
	tt.Advance(20 * time.Millisecond)
	if confirmed.Peek() {
		t.Fatal("host disable did not cancel the hold at the deadline")
	}
	tt.KeyRelease(0, ui.KeyEnter)
}

func TestHoldButtonSubpixelProgressAndSmoothRetract(t *testing.T) {
	confirmed := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		tokens := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Padding(20),
			s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
		).Children(func() {
			holdbutton.Button(confirmed, "Hold to delete", holdbutton.Options{
				Duration:  time.Second,
				Style:     button.Style{Variant: button.Danger},
				OnConfirm: func() { t.Fatal("early release confirmed") },
			})
		})
	}, testkit.WithSize(400, 140), testkit.WithMode(theme.AppearanceLight))
	_ = tt.MustFind("Hold to delete")
	tt.Key(0, ui.KeyTab)
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(150 * time.Millisecond)
	prev := bytes.Clone(tt.Image().Pix)
	tt.AssertBudget("hold 60Hz progress", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		for frame := range 10 {
			tt.Advance(time.Second / 60)
			if bytes.Equal(prev, tt.Image().Pix) {
				t.Fatalf("hold button skipped 60Hz refresh %d", frame+1)
			}
			copy(prev, tt.Image().Pix)
		}
	})

	tt.KeyRelease(0, ui.KeySpace)
	tt.Frame()
	retractPrev := bytes.Clone(tt.Image().Pix)
	retractSteps := 0
	tt.AssertBudget("hold retract", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		for range 6 {
			tt.Advance(time.Second / 60)
			if !bytes.Equal(retractPrev, tt.Image().Pix) {
				retractSteps++
				copy(retractPrev, tt.Image().Pix)
			}
		}
	})
	if retractSteps < 3 {
		t.Fatalf("early-release retract painted only %d changing frames, want smooth multi-frame retract", retractSteps)
	}
	tt.Advance(300 * time.Millisecond)
	if testkit.MotionPending(tt) || confirmed.Peek() {
		t.Fatalf("retract did not settle cleanly: frame=%v anim=%v timers=%d confirmed=%v", tt.FrameRequested(), tt.Animating(), tt.Timers(), confirmed.Peek())
	}
}

func TestHoldButtonRetractRestoresIdleFace(t *testing.T) {
	for _, switchTheme := range []bool{false, true} {
		t.Run(fmt.Sprintf("switch=%t", switchTheme), func(t *testing.T) {
			confirmed := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(20)).Children(func() {
					holdbutton.Button(confirmed, "Hold to archive", holdbutton.Options{Style: button.Style{Variant: button.Primary}})
				})
			}, testkit.WithSize(300, 100), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(false))
			r := tt.MustFind("Hold to archive")
			pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			sample := func() color.RGBA { return tt.Image().RGBAAt(int(r.X+10), int(r.Y+5)) }
			idle := sample()
			if switchTheme {
				tt.SetMode(theme.AppearanceLight)
			}
			tt.MoveTo(pt)
			tt.Advance(time.Second)
			tt.Press(pt, 0)
			tt.Release(pt)
			if switchTheme {
				tt.SetMode(theme.AppearanceDark)
			}
			tt.Advance(time.Second)
			tt.MoveTo(ui.Point{})
			tt.Advance(time.Second)
			if got := sample(); got != idle {
				t.Errorf("idle after retract=%v, want %v", got, idle)
			}
		})
	}
}

func TestHoldHintOnlyWhileActionable(t *testing.T) {
	done := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			holdbutton.Button(done, "Hold", holdbutton.Options{})
			holdbutton.Button(nil, "Unavailable", holdbutton.Options{})
		})
	})
	if tt.MustAccessByRole(ui.RoleButton, "Hold").Description == "" {
		t.Fatal("missing hold hint")
	}
	done.Set(true)
	tt.Frame()
	for _, name := range []string{"已确认", "Unavailable"} {
		if got := tt.MustAccessByRole(ui.RoleButton, name).Description; got != "" {
			t.Errorf("%s still hints %q", name, got)
		}
	}
}

func TestHoldPaintSkipsSelectionReads(t *testing.T) {
	reads := 0
	tt := testkit.New(t, func() {
		holdbutton.Button(ui.NewSignal(false), "Hold", holdbutton.Options{Style: button.Style{Selected: func() bool { reads++; return false }}})
	})
	for _, active := range []bool{false, true} {
		if active {
			tt.Key(0, ui.KeyTab)
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(100 * time.Millisecond)
		}
		reads = 0
		tt.SetScale(1)
		if reads != 0 {
			t.Errorf("active=%t: repaint read selection %d times", active, reads)
		}
	}
}

func BenchmarkHoldButtonRefresh(b *testing.B) {
	ui.TakeTurn(b)
	selected := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		holdbutton.Button(ui.NewSignal(false), "Hold", holdbutton.Options{Style: button.Style{Selected: selected.Get}})
	}, 200, 60)
	defer tt.Close()
	b.ReportAllocs()
	for b.Loop() {
		selected.Notify()
		tt.Frame()
	}
}

func TestHoldNeverVisibleKeyboard(t *testing.T) {
	confirmed := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			holdbutton.Button(confirmed, "Hold", holdbutton.Options{OnConfirm: func() { t.Error("offscreen hold") }})
		})
	}, testkit.WithSize(320, 5))
	h.Key(0, ui.KeyTab)
	if !h.Focused("Hold") {
		t.Fatal("hold button did not receive keyboard focus")
	}
	h.KeyPress(0, ui.KeySpace)
	if h.Timers() != 0 {
		t.Fatal("offscreen hold started timer")
	}
	h.Advance(2 * time.Second)
	h.KeyRelease(0, ui.KeySpace)
	if confirmed.Peek() {
		t.Fatal("offscreen confirmation")
	}
}

func TestHoldUnpaintedKeyboard(t *testing.T) {
	confirmed := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Opacity(0)).Children(func() {
			holdbutton.Button(confirmed, "Hold", holdbutton.Options{})
		})
	})
	h.Key(0, ui.KeyTab)
	if !h.Focused("Hold") {
		t.Fatal("hold button did not receive keyboard focus")
	}
	h.KeyPress(0, ui.KeySpace)
	if h.Timers() != 0 {
		t.Error("unpainted hold started timer")
	}
	h.Advance(2 * time.Second)
	h.KeyRelease(0, ui.KeySpace)
	if confirmed.Peek() {
		t.Fatal("unpainted hold confirmed")
	}
}
