package mila_test

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func TestNotificationCountdownHoverFocusAndIdle(t *testing.T) {
	for _, skip := range []bool{false, true} {
		t.Run(map[bool]string{false: "pause", true: "continue"}[skip], func(t *testing.T) {
			var state mila.NotificationState
			builds, closed := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(mila.Theme(false))
				mila.Button(c, "Show", mila.ButtonOptions{Style: mila.ButtonStyle{ReduceMotion: true}}).OnClick(func() {
					state.Show(c, mila.NotificationOptions{Title: "Countdown", Duration: time.Second, ShowProgress: true, NoPauseOnHover: skip, OnClose: func() { closed++ }})
				})
				mila.NotificationViewport(c, &state)
			}, 640, 400)
			if err := tt.Click("Show"); err != nil {
				t.Fatal(err)
			}
			tt.Move(5, 350)
			before, frame := builds, bytes.Clone(tt.Image().Pix)
			tt.Advance(200 * time.Millisecond)
			if bytes.Equal(frame, tt.Image().Pix) || builds != before {
				t.Fatalf("countdown should paint without rebuilding: before=%d after=%d", before, builds)
			}
			r, _ := tt.Find("Countdown")
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.Advance(2 * time.Second)
			if skip {
				if tt.HasText("Countdown") || closed != 1 {
					t.Fatal("hover-independent notice failed to expire")
				}
			} else {
				if !tt.HasText("Countdown") || closed != 0 {
					t.Fatal("hover failed to pause")
				}
				tt.Move(5, 350)
				tt.Advance(850 * time.Millisecond)
				if tt.HasText("Countdown") || closed != 1 {
					t.Fatal("leave failed to resume remaining time")
				}
			}
			before = builds
			tt.Advance(time.Second)
			if builds != before || closed != 1 {
				t.Fatal("closed stack did not settle")
			}
		})
	}
}

func TestNotificationKeyboardActionAndEscape(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
		var state mila.NotificationState
		actions, closes := 0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			mila.Button(c, "Show", mila.ButtonOptions{Style: mila.ButtonStyle{ReduceMotion: true}}).OnClick(func() {
				state.Show(c, mila.NotificationOptions{Title: "Action notice", Duration: time.Second, NoPauseOnHover: true, Action: "View file", OnAction: func() { actions++ }, OnClose: func() { closes++ }})
			})
			mila.NotificationViewport(c, &state)
		}, 640, 400)
		_ = tt.Click("Show")
		tt.Move(4, 350)
		tt.Key(0, ui.KeyTab)
		if a, ok := tt.AccessByRole(ui.RoleButton, "View file"); !ok || !a.Focused {
			t.Fatal("notification stole focus or action is not Tab reachable")
		}
		tt.Advance(2 * time.Second)
		if !tt.HasText("Action notice") {
			t.Fatal("keyboard focus must pause even without hover pause")
		}
		tt.Key(0, key)
		if tt.HasText("Action notice") || closes != 1 {
			t.Fatal("native dismissal failed")
		}
		if key == ui.KeyEnter && actions != 1 || key == ui.KeyEscape && actions != 0 {
			t.Fatal("dismissal changed the wrong action")
		}
	}
}

func TestNotificationUpdateCapacityAndPersistent(t *testing.T) {
	var state mila.NotificationState
	closes := 0
	next, update, clearAll := false, false, false
	sequence := 0
	tt := ui.NewTester(func(c *ui.Context) {
		if next {
			next = false
			sequence++
			state.Show(c, mila.NotificationOptions{ID: string(rune('a' + sequence)), Title: string(rune('A' + sequence)), Duration: -1, OnClose: func() { closes++ }})
		}
		if update {
			update = false
			state.Show(c, mila.NotificationOptions{ID: "e", Title: "Updated", Duration: time.Second})
		}
		if clearAll {
			clearAll = false
			state.Close(c, "")
		}
		mila.NotificationViewport(c, &state)
	}, 640, 400)
	for i := 0; i < 4; i++ {
		next = true
		tt.Frame()
	}
	if tt.HasText("B") || !tt.HasText("C") || !tt.HasText("D") || !tt.HasText("E") || closes != 1 {
		t.Fatal("capacity should dismiss oldest and retain three")
	}
	tt.Move(0, 350)
	tt.Advance(time.Hour)
	if !tt.HasText("E") {
		t.Fatal("persistent notice expired")
	}
	update = true
	tt.Frame()
	if tt.HasText("E") || !tt.HasText("Updated") || closes != 1 {
		t.Fatal("same-ID update must replace without dismissal")
	}
	tt.Advance(time.Second)
	if tt.HasText("Updated") {
		t.Fatal("updated timeout did not restart")
	}
	clearAll = true
	tt.Frame()
	if tt.HasText("C") || tt.HasText("D") || closes != 3 {
		t.Fatalf("clear failed: closes=%d", closes)
	}
}

func TestNotificationNarrowThemesAndRendering(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []float32{320, 1280} {
			var state mila.NotificationState
			show := true
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(dark))
				if show {
					show = false
					state.Show(c, mila.NotificationOptions{Title: "导出已完成", Description: "会话记录已准备好，可以继续当前工作。", Tone: mila.NotificationSuccess, Duration: 8 * time.Second, ShowProgress: true, Action: "查看文件"})
				}
				mila.NotificationViewport(c, &state)
			}, int(width), 500)
			tt.Move(1, 490)
			tt.Advance(time.Second)
			for _, label := range []string{"导出已完成", "会话记录已准备好，可以继续当前工作。", "查看文件"} {
				r, ok := tt.Find(label)
				if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > width || r.Y+r.H > 500 {
					t.Fatalf("content outside viewport: %s %+v", label, r)
				}
			}
			if dir := os.Getenv("MILA_NOTIFICATION_EVIDENCE"); dir != "" {
				name := "light"
				if dark {
					name = "dark"
				}
				if width == 320 {
					name += "-narrow"
				}
				f, err := os.Create(filepath.Join(dir, name+".png"))
				if err != nil {
					t.Fatal(err)
				}
				if err := png.Encode(f, tt.Image()); err != nil {
					t.Fatal(err)
				}
				if err := f.Close(); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func TestNotificationIndependentHoverPoliciesAndReset(t *testing.T) {
	var state mila.NotificationState
	open, update := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		if open {
			open = false
			state.Show(c, mila.NotificationOptions{ID: "paused", Title: "Paused", Duration: time.Second, ShowProgress: true})
			state.Show(c, mila.NotificationOptions{ID: "running", Title: "Running", Duration: time.Second, ShowProgress: true, NoPauseOnHover: true})
		}
		if update {
			update = false
			state.Show(c, mila.NotificationOptions{ID: "paused", Title: "Reset", Duration: time.Second, ShowProgress: true})
		}
		mila.NotificationViewport(c, &state)
	}, 640, 400)
	r, _ := tt.Find("Paused")
	tt.Move(r.X+2, r.Y+2)
	tt.Advance(2 * time.Second)
	if !tt.HasText("Paused") || tt.HasText("Running") {
		t.Fatal("one hover policy affected the other notification")
	}
	tt.Move(1, 390)
	tt.Advance(800 * time.Millisecond)
	update = true
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	if !tt.HasText("Reset") {
		t.Fatal("same-ID update retained old elapsed time")
	}
	tt.Advance(250 * time.Millisecond)
	if tt.HasText("Reset") {
		t.Fatal("reset countdown failed to expire")
	}
}

func TestNotificationCloseCallbackReplacementSurvivesOldExpiry(t *testing.T) {
	var state mila.NotificationState
	first := true
	tt := ui.NewTester(func(c *ui.Context) {
		if first {
			first = false
			state.Show(c, mila.NotificationOptions{ID: "first", Title: "First", Duration: time.Second, OnClose: func() {
				state.Show(c, mila.NotificationOptions{ID: "second", Title: "Replacement", Duration: -1})
			}})
			state.Show(c, mila.NotificationOptions{ID: "second", Title: "Second", Duration: time.Second})
		}
		mila.NotificationViewport(c, &state)
	}, 640, 400)
	tt.Move(1, 390)
	tt.Advance(2 * time.Second)
	if !tt.HasText("Replacement") || tt.HasText("First") || tt.HasText("Second") {
		t.Fatal("expiry of an old notice closed its callback's fresh replacement")
	}
}
