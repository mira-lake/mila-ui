package button_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoldButtonContinuousPointerAndOnceOnly(t *testing.T) {
	for _, pointer := range []ui.PointerType{ui.PointerMouse, ui.PointerTouch, ui.PointerPen} {
		t.Run(string(rune('0'+pointer)), func(t *testing.T) {
			confirmed, calls, builds := false, 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Padding(20).Children(func() {
					button.HoldButton(c, &confirmed, "Hold to delete", button.HoldButtonOptions{
						Style:     button.Style{Variant: button.Danger, ReduceMotion: true},
						OnConfirm: func() { calls++ },
					})
				})
			}, 400, 160)
			tt.UsePointer(pointer, .5)
			r, _ := tt.Find("Hold to delete")
			x, y := r.X+r.W/2, r.Y+r.H/2
			_ = tt.Click("Hold to delete")
			if confirmed || calls != 0 {
				t.Fatal("a tap confirmed")
			}
			tt.Press(x, y)
			tt.Advance(350 * time.Millisecond)
			tt.Release(x, y)
			tt.Press(x, y)
			tt.Advance(350 * time.Millisecond)
			if confirmed {
				t.Fatal("separate holds accumulated")
			}
			frame, before := bytes.Clone(tt.Image().Pix), builds
			tt.Advance(100 * time.Millisecond)
			if bytes.Equal(frame, tt.Image().Pix) || builds != before {
				t.Fatal("fill must paint without view rebuilds")
			}
			tt.Advance(150 * time.Millisecond)
			if !confirmed || calls != 1 {
				t.Fatalf("threshold confirmed=%v calls=%d", confirmed, calls)
			}
			tt.Advance(2 * time.Second)
			if calls != 1 {
				t.Fatal("holding repeated the action")
			}
			info, ok := tt.AccessByRole(ui.RoleButton, "已确认")
			if !ok || !info.Disabled {
				t.Fatal("confirmation did not latch")
			}
			tt.Release(x, y)
			confirmed = false
			tt.Frame()
			tt.Press(x, y)
			tt.Advance(600 * time.Millisecond)
			if calls != 2 {
				t.Fatal("host reset did not rearm")
			}
		})
	}
}

func TestHoldButtonDangerRestrainedFillAcrossThemes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		tok := theme.TokensForAppearance(a)
		for _, pointer := range []bool{false, true} {
			input := "keyboard"
			if pointer {
				input = "pointer"
			}
			t.Run(fmt.Sprintf("%s/%s", mode, input), func(t *testing.T) {
				confirmed := false
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(a.Theme)
					ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
						button.HoldButton(c, &confirmed, "Hold to delete", button.HoldButtonOptions{
							Duration:  time.Second,
							Style:     button.Style{Variant: button.Danger, ReduceMotion: true},
							OnConfirm: func() { t.Fatal("confirmed early") },
						})
					})
				}, 400, 140)
				r, ok := tt.Find("Hold to delete")
				if !ok {
					t.Fatal("missing hold button")
				}
				if pointer {
					tt.Press(r.X+r.W-8, r.Y+r.H/2)
				} else {
					tt.Key(0, ui.KeyTab)
					tt.KeyDown(ui.KeySpace)
				}
				tt.Advance(400 * time.Millisecond)
				img := tt.Image()
				sampleAt := func(x, y int) ui.Color {
					p := img.RGBAAt(x, y)
					return ui.RGB(p.R, p.G, p.B)
				}
				topY := int(r.Y + 4)
				filled := sampleAt(int(r.X+r.W*.12), topY)
				unfilled := sampleAt(int(r.X+r.W-10), topY)
				edge := sampleAt(int(r.X+r.W*.40-1), topY)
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
					tt.Release(r.X+r.W-8, r.Y+r.H/2)
				} else {
					tt.KeyUp(ui.KeySpace)
				}
			})
		}
	}
}

func TestHoldButtonCancellationAndKeyboard(t *testing.T) {
	for _, mode := range []string{"leave", "cancel", "disabled", "busy", "hidden", "window-hidden", "removed", "blur", "pointer-tab", "escape", "duration"} {
		t.Run(mode, func(t *testing.T) {
			confirmed, disabled, busy, hidden, removed := false, false, false, false, false
			calls := 0
			duration := time.Second
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(20).Children(func() {
					ui.Column(c).Hidden(hidden).Children(func() {
						if removed {
							return
						}
						c.Key("hold")
						button.HoldButton(c, &confirmed, "Hold", button.HoldButtonOptions{
							Duration: duration, Style: button.Style{Disabled: disabled, Busy: busy, ReduceMotion: true},
							OnConfirm: func() { calls++ },
						})
					})
					ui.Button(c, "Other")
				})
			}, 400, 180)
			r, _ := tt.Find("Hold")
			x, y := r.X+r.W/2, r.Y+r.H/2
			keyboard := mode == "blur" || mode == "escape"
			if keyboard {
				tt.Key(0, ui.KeyTab)
				tt.KeyDown(ui.KeySpace)
			} else {
				tt.Press(x, y)
			}
			tt.Advance(500 * time.Millisecond)
			switch mode {
			case "leave":
				tt.Move(380, 160)
				tt.Move(x, y)
			case "cancel":
				tt.CancelPress()
			case "disabled":
				disabled = true
			case "busy":
				busy = true
			case "hidden":
				hidden = true
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "removed":
				removed = true
			case "blur", "pointer-tab":
				tt.Key(0, ui.KeyTab)
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "duration":
				duration = 2 * time.Second
			}
			tt.Frame()
			tt.Advance(3 * time.Second)
			if confirmed || calls != 0 {
				t.Fatalf("%s did not cancel", mode)
			}
			disabled, busy, hidden, removed = false, false, false, false
			tt.SetWindowHidden(false)
			tt.Release(x, y)
			tt.KeyUp(ui.KeySpace)
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("canceled hold keeps scheduling frames")
			}
		})
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		confirmed, calls := false, 0
		tt := ui.NewTester(func(c *ui.Context) {
			button.HoldButton(c, &confirmed, "Hold", button.HoldButtonOptions{OnConfirm: func() { calls++ }})
		}, 300, 100)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, key)
		if confirmed {
			t.Fatal("key tap confirmed")
		}
		tt.KeyDown(key)
		tt.Advance(300 * time.Millisecond)
		tt.KeyRepeat(0, key)
		tt.Advance(300 * time.Millisecond)
		if !confirmed || calls != 1 {
			t.Fatal("continuous key hold did not confirm once")
		}
		tt.KeyRepeat(0, key)
		tt.Advance(time.Second)
		if calls != 1 {
			t.Fatal("key repeat confirmed again")
		}
	}
}

func TestHoldButtonResetNeedsFreshInput(t *testing.T) {
	for _, keyboard := range []bool{false, true} {
		confirmed, calls := false, 0
		tt := ui.NewTester(func(c *ui.Context) {
			button.HoldButton(c, &confirmed, "Hold", button.HoldButtonOptions{
				Style:     button.Style{ReduceMotion: true},
				OnConfirm: func() { calls++; confirmed = false },
			})
		}, 300, 100)
		r, _ := tt.Find("Hold")
		x, y := r.X+r.W/2, r.Y+r.H/2
		if keyboard {
			tt.Key(0, ui.KeyTab)
			tt.KeyDown(ui.KeyEnter)
		} else {
			tt.Press(x, y)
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
			tt.KeyUp(ui.KeyEnter)
			tt.KeyDown(ui.KeyEnter)
		} else {
			tt.Release(x, y)
			tt.Press(x, y)
		}
		tt.Advance(600 * time.Millisecond)
		if calls != 2 {
			t.Fatal("fresh input did not rearm after immediate host reset")
		}
	}
}

func TestHoldButtonScopedActionKeysAndEscape(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		t.Run(fmt.Sprint(key), func(t *testing.T) {
			var confirmed bool
			var confirms, hostActions, escapes int
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Children(func() {
					c.OnShortcut(0, key, func() { hostActions++ })
					c.OnShortcut(0, ui.KeyEscape, func() { escapes++ })
					button.HoldButton(c, &confirmed, "Hold", button.HoldButtonOptions{
						OnConfirm: func() { confirms++ },
					})
					ui.Button(c, "Next")
				})
			}, 300, 120)
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Hold") {
				t.Fatal("Hold did not receive focus")
			}
			tt.KeyDown(key)
			tt.Advance(300 * time.Millisecond)
			if hostActions != 0 {
				t.Fatalf("holding the focused button fired the host action %d times", hostActions)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			if confirmed || confirms != 0 || escapes != 1 {
				t.Fatalf("Escape did not cancel and reach the host: confirmed=%v confirms=%d escapes=%d", confirmed, confirms, escapes)
			}
			tt.KeyUp(key)
			tt.KeyDown(key)
			tt.Advance(600 * time.Millisecond)
			if !confirmed || confirms != 1 || hostActions != 0 {
				t.Fatalf("fresh hold failed: confirmed=%v confirms=%d hostActions=%d", confirmed, confirms, hostActions)
			}
		})
	}
}

func TestHoldButtonHostDisablesAsItHidesAtDeadline(t *testing.T) {
	var hidden, confirmed bool
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Hidden(hidden).Children(func() {
			button.HoldButton(c, &confirmed, "Hold", button.HoldButtonOptions{
				Style: button.Style{Disabled: hidden},
			})
		})
	}, 300, 100)
	tt.Key(0, ui.KeyTab)
	tt.KeyDown(ui.KeyEnter)
	tt.Advance(599 * time.Millisecond)
	hidden = true
	tt.Advance(time.Millisecond)
	if confirmed {
		t.Fatal("host disable did not cancel the hold at the deadline")
	}
}

func TestHoldButtonSubpixelProgressAndSmoothRetract(t *testing.T) {
	confirmed, builds := false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Background(theme.TokensFor(c.Theme()).Surface.Canvas).Children(func() {
			button.HoldButton(c, &confirmed, "Hold to delete", button.HoldButtonOptions{
				Duration:  time.Second,
				Style:     button.Style{Variant: button.Danger},
				OnConfirm: func() { t.Fatal("early release confirmed") },
			})
		})
	}, 400, 140)
	r, ok := tt.Find("Hold to delete")
	if !ok {
		t.Fatal("missing hold button")
	}
	tt.Key(0, ui.KeyTab)
	tt.KeyDown(ui.KeySpace)
	// Advance past initial frames so only Draw progress paints.
	tt.Advance(150 * time.Millisecond)
	before := builds
	prev := bytes.Clone(tt.Image().Pix)
	for frame := range 10 {
		tt.Advance(time.Second / 60)
		if bytes.Equal(prev, tt.Image().Pix) {
			t.Fatalf("hold button skipped 60Hz refresh %d", frame+1)
		}
		copy(prev, tt.Image().Pix)
	}
	if builds != before {
		t.Fatalf("hold progress rebuilt view: %d -> %d", before, builds)
	}

	// Release early at ~32%: retract smoothly across multiple 60Hz frames
	// without rebuilding the view, then stop requesting frames cleanly.
	tt.KeyUp(ui.KeySpace)
	retractBuilds := builds
	retractPrev := bytes.Clone(tt.Image().Pix)
	retractSteps := 0
	for range 6 {
		tt.Advance(time.Second / 60)
		if !bytes.Equal(retractPrev, tt.Image().Pix) {
			retractSteps++
			copy(retractPrev, tt.Image().Pix)
		}
	}
	if retractSteps < 3 {
		t.Fatalf("early-release retract painted only %d changing frames, want smooth multi-frame retract", retractSteps)
	}
	if builds != retractBuilds {
		t.Fatalf("retract rebuilt view: %d -> %d", retractBuilds, builds)
	}
	tt.Advance(300 * time.Millisecond)
	if tt.FramePending() || confirmed {
		t.Fatalf("retract did not settle cleanly: pending=%v confirmed=%v", tt.FramePending(), confirmed)
	}
	_ = r
}
