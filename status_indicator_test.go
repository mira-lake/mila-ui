package mila_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func TestStatusIndicatorNamesShapesAndNoninteractiveSemantics(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		for _, dark := range []bool{false, true} {
			state := mila.StatusUnknown
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(dark))
				ui.Column(c).Width(220).Children(func() {
					ui.Button(c, "Before")
					c.Key("rename")
					mila.StatusIndicator(c, mila.StatusIndicatorOptions{State: state, Label: "Rename", ReduceMotion: true})
					ui.Button(c, "After")
				})
			}, 390, 400)
			tt.SetLocale(locale)
			states := []mila.StatusState{mila.StatusUnknown, mila.StatusPending, mila.StatusRunning, mila.StatusDone, mila.StatusFailed, 255}
			labels := []string{"状态未知", "等待中", "处理中", "已完成", "失败", "状态未知"}
			if locale == "en" {
				labels = []string{"Status unknown", "Pending", "In progress", "Completed", "Failed", "Status unknown"}
			}
			var original ui.Rect
			for i, next := range states {
				state = next
				tt.Frame()
				name := "Rename，" + labels[i]
				if locale == "en" {
					name = "Rename, " + labels[i]
				}
				status, ok := tt.AccessByRole(ui.RoleStatus, name)
				if !ok || status.Focusable || status.Checked || status.Bounds.W <= 0 || status.Bounds.H < 24 {
					t.Fatalf("status lost noninteractive semantics: %s %+v", name, status)
				}
				if i == 0 {
					original = status.Bounds
				} else if status.Bounds != original {
					t.Fatalf("state changed the label/marker slot: %v -> %v", original, status.Bounds)
				}
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Before") {
				t.Fatal("first button did not take focus")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("After") {
				t.Fatal("indicator inserted a Tab stop")
			}
		}
	}
}

func TestStatusIndicatorMotionNeverCompletesTheHostTask(t *testing.T) {
	state := mila.StatusRunning
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("operation")
		mila.StatusIndicator(c, mila.StatusIndicatorOptions{State: state})
	}, 300, 100)
	before := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(100 * time.Millisecond)
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("running indicator did not animate")
	}
	tt.Advance(5 * time.Second)
	if state != mila.StatusRunning || !tt.HasText("处理中") {
		t.Fatal("elapsed animation time completed a task")
	}
	state = mila.StatusDone
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "已完成"); !ok {
		t.Fatal("completion semantics waited for the animation")
	}
	entering := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(300 * time.Millisecond)
	if bytes.Equal(entering, tt.Image().Pix) {
		t.Fatal("completion transition did not reveal the check")
	}
	if tt.FramePending() {
		t.Fatal("completed status kept requesting animation frames")
	}
	state = mila.StatusFailed
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("失败") || state != mila.StatusFailed || tt.FramePending() {
		t.Fatal("terminal failure changed or kept a spinner active")
	}
}

func TestStatusIndicatorReducedMotionAndWrapping(t *testing.T) {
	for _, system := range []bool{false, true} {
		tt := ui.NewTesterWith(func(c *ui.Context) {
			ui.Column(c).Width(140).Children(func() {
				mila.StatusIndicator(c, mila.StatusIndicatorOptions{
					State: mila.StatusRunning, Label: strings.Repeat("较长的任务名称", 5), ReduceMotion: !system,
				})
			})
		}, 160, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: system}})
		tt.Advance(300 * time.Millisecond)
		before := append([]byte(nil), tt.Image().Pix...)
		tt.Advance(time.Second)
		if !bytes.Equal(before, tt.Image().Pix) || tt.FramePending() {
			t.Fatal("reduced motion kept the running marker animated")
		}
		status, ok := tt.AccessByRole(ui.RoleStatus, strings.Repeat("较长的任务名称", 5)+"，处理中")
		if !ok || status.Bounds.H <= 24 || status.Bounds.X+status.Bounds.W > 160 {
			t.Fatalf("long task label did not wrap within its parent: %+v", status)
		}
	}
}
