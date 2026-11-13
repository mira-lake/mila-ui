package status_test

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	statusui "github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
	"testing"
	"time"
)

func TestStatusIndicatorNamesShapesAndNoninteractiveSemantics(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		for _, dark := range []bool{false, true} {
			state := statusui.StatusUnknown
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Width(220).Children(func() {
					ui.Button(c, "Before")
					c.Key("rename")
					statusui.StatusIndicator(c, statusui.StatusIndicatorOptions{State: state, Label: "Rename", ReduceMotion: true})
					ui.Button(c, "After")
				})
			}, 390, 400)
			tt.SetLocale(locale)
			states := []statusui.StatusState{statusui.StatusUnknown, statusui.StatusPending, statusui.StatusRunning, statusui.StatusDone, statusui.StatusFailed, 255}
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
	state := statusui.StatusRunning
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("operation")
		statusui.StatusIndicator(c, statusui.StatusIndicatorOptions{State: state})
	}, 300, 100)
	before := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(100 * time.Millisecond)
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("running indicator did not animate")
	}
	tt.Advance(5 * time.Second)
	if state != statusui.StatusRunning || !tt.HasText("处理中") {
		t.Fatal("elapsed animation time completed a task")
	}
	state = statusui.StatusDone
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
	state = statusui.StatusFailed
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("失败") || state != statusui.StatusFailed || tt.FramePending() {
		t.Fatal("terminal failure changed or kept a spinner active")
	}
}

func TestStatusIndicatorReducedMotionAndWrapping(t *testing.T) {
	for _, system := range []bool{false, true} {
		tt := ui.NewTesterWith(func(c *ui.Context) {
			ui.Column(c).Width(140).Children(func() {
				statusui.StatusIndicator(c, statusui.StatusIndicatorOptions{
					State: statusui.StatusRunning, Label: strings.Repeat("较长的任务名称", 5), ReduceMotion: !system,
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
