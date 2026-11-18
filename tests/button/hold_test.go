package button_test

import (
	"bytes"
	"fmt"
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
						Style:     button.ButtonStyle{Variant: button.Danger, ReduceMotion: true},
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
							Duration: duration, Style: button.ButtonStyle{Disabled: disabled, Busy: busy, ReduceMotion: true},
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
				Style:     button.ButtonStyle{ReduceMotion: true},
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
				Style: button.ButtonStyle{Disabled: hidden},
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
