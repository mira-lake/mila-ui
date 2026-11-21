package button_test

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
	"testing"
	"time"
)

func TestCopyButtonReceiptsRetryAndFeedbackClock(t *testing.T) {
	for _, iconOnly := range []bool{false, true} {
		t.Run(fmt.Sprint(iconOnly), func(t *testing.T) {
			content, disabled, shown := "原文\n  exact text", false, true
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				if shown {
					c.Key("original-reply")
					button.CopyButton(c, "Copy reply", content, button.CopyButtonOptions{Style: button.ButtonStyle{IconOnly: iconOnly, Disabled: disabled, ReduceMotion: true}})
				}
			}, 390, 120)
			tt.SetLocale("en")
			before, _ := tt.AccessByRole(ui.RoleButton, "Copy reply")
			if err := tt.Click("Copy reply"); err != nil {
				t.Fatal(err)
			}
			after, _ := tt.AccessByRole(ui.RoleButton, "Copy reply")
			if tt.Clipboard() != content || before.Bounds != after.Bounds || !iconOnly && !tt.HasText("Copied") {
				t.Fatal("receipt, exact copy or stable geometry lost")
			}
			tt.Advance(2500 * time.Millisecond)
			tt.Click("Copy reply")
			tt.Advance(time.Second)
			if !iconOnly && !tt.HasText("Copied") {
				t.Fatal("repeated copy did not restart feedback")
			}
			tt.Advance(2100 * time.Millisecond)
			if tt.HasText("Copied") {
				t.Fatal("feedback did not expire")
			}
			tt.SetClipboard("sentinel")
			tt.FailClipboard(errors.New("clipboard refused"))
			tt.Click("Copy reply")
			if tt.Clipboard() != "sentinel" || !iconOnly && !tt.HasText("Copy failed") {
				t.Fatal("failed write claimed success or replaced clipboard")
			}
			tt.FailClipboard(nil)
			tt.Click("Copy reply")
			if tt.Clipboard() != content || !iconOnly && !tt.HasText("Copied") {
				t.Fatal("failed copy cannot be retried")
			}
			content = "different source"
			tt.Frame()
			if tt.HasText("Copied") {
				t.Fatal("feedback followed a different source")
			}
			disabled = true
			tt.Frame()
			tt.Click("Copy reply")
			if tt.Clipboard() == content {
				t.Fatal("disabled action wrote clipboard")
			}
			disabled = false
			tt.Frame()
			tt.Move(380, 110)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			if tt.Clipboard() != content {
				t.Fatal("native keyboard activation failed")
			}
			tt.SetClipboard("no render writes")
			shown = false
			tt.Frame()
			tt.Advance(4 * time.Second)
			shown = true
			tt.Frame()
			if tt.Clipboard() != "no render writes" {
				t.Fatal("remount or rendering wrote the clipboard")
			}
		})
	}
}

func TestExpandingButtonNativeFocusAndIndependentActions(t *testing.T) {
	for _, mode := range []string{"animated", "local-reduced", "system-reduced"} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/rtl=%v", mode, rtl), func(t *testing.T) {
				calls, disabled := 0, false
				var original ui.Handle
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					row := ui.Row(c).Padding(20).Gap(theme.SpaceInline).AlignItems(ui.Center)
					if rtl {
						row.Direction(ui.RightToLeft)
					}
					row.Children(func() {
						c.Key("branch")
						button.ExpandingIconButton(c, "Branch from here", icons.GitFork(), button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: disabled, ReduceMotion: mode == "local-reduced"}).Bind(&original).OnClick(func() { calls++ })
						c.Key("next")
						button.IconButton(c, "Next", icons.Plus(), button.ButtonStyle{Size: button.Small}).OnClick(func() { calls += 10 })
					})
				}, 390, 120)
				if mode == "system-reduced" {
					tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				}
				collapsed, _ := tt.AccessByRole(ui.RoleButton, "Branch from here")
				if collapsed.Bounds.W != 28 {
					t.Fatalf("resting width=%v", collapsed.Bounds.W)
				}
				tt.Key(0, ui.KeyTab)
				tt.Advance(250 * time.Millisecond)
				expanded, _ := tt.AccessByRole(ui.RoleButton, "Branch from here")
				if expanded.Bounds.W <= collapsed.Bounds.W || !tt.Focused("Branch from here") {
					t.Fatal("keyboard focus did not reveal the label")
				}
				tt.Key(0, ui.KeySpace)
				if calls != 1 {
					t.Fatal("first native activation did not run once")
				}
				tt.Move(380, 110)
				tt.Key(0, ui.KeyTab)
				tt.Advance(250 * time.Millisecond)
				again, _ := tt.AccessByRole(ui.RoleButton, "Branch from here")
				if again.Bounds.W != collapsed.Bounds.W || !tt.Focused("Next") {
					t.Fatal("blur did not collapse or independent focus was lost")
				}
				tt.Key(0, ui.KeyEnter)
				if calls != 11 {
					t.Fatal("neighbor action was not independent")
				}
				tt.Move(again.Bounds.X+14, again.Bounds.Y+14)
				tt.Advance(250 * time.Millisecond)
				hovered, _ := tt.AccessByRole(ui.RoleButton, "Branch from here")
				if hovered.Bounds.W <= 28 {
					t.Fatal("hover did not expand")
				}
				disabled = true
				tt.Frame()
				tt.Advance(250 * time.Millisecond)
				tt.Click("Branch from here")
				if calls != 11 {
					t.Fatal("disabled button dispatched")
				}
			})
		}
	}
}

func TestCopyButtonMotionAndIdle(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprint(reduced), func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				button.CopyButton(c, "Copy", "text", button.CopyButtonOptions{Style: button.ButtonStyle{IconOnly: true, ReduceMotion: reduced}})
			}, 120, 90)
			tt.Click("Copy")
			tt.Move(110, 80)
			tt.Advance(4 * time.Second)
			before := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(time.Second)
			if tt.FramePending() || !bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("completed feedback kept an animation alive")
			}
		})
	}
}

func TestExpandingButtonLongLabelAndTouch(t *testing.T) {
	label := strings.Repeat("从这条原始回复创建独立分支", 8)
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		button.ExpandingIconButton(c, label, icons.GitFork(), button.ButtonStyle{Size: button.Small, ReduceMotion: true}).OnClick(func() { calls++ })
	}, 390, 120)
	tt.UsePointer(ui.PointerTouch, 1)
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	a, ok := tt.AccessByRole(ui.RoleButton, label)
	if calls != 1 || !ok || a.Bounds.W > 240 {
		t.Fatalf("touch needed another activation or long label escaped its cap: calls=%d, bounds=%v", calls, a.Bounds)
	}
}

func TestCopyButtonRetiresPendingReceipt(t *testing.T) {
	for _, unmount := range []bool{false, true} {
		t.Run(fmt.Sprintf("unmount=%t", unmount), func(t *testing.T) {
			content, shown, replaced := "first", true, false
			tt := ui.NewTester(func(c *ui.Context) {
				if !shown {
					return
				}
				b := button.CopyButton(c.Key("copy"), "Copy reply", content, button.CopyButtonOptions{})
				if b.IsDisabled() && !replaced {
					// The write was dispatched during this build. Replace the source
					// before Tester delivers its queued refusal on the next frame.
					replaced, shown = true, !unmount
					if !unmount {
						content = "replacement"
					}
				}
			}, 360, 100)
			tt.SetLocale("en")
			tt.SetClipboard("previous")
			tt.FailClipboard(errors.New("write refused"))
			if err := tt.Click("Copy reply"); err != nil {
				t.Fatal(err)
			}
			if !replaced || tt.Clipboard() != "previous" {
				t.Fatal("the original write did not enter its pending refusal")
			}
			shown = true
			tt.Frame()
			if tt.HasText("Copy failed") || tt.HasText("Copied") {
				t.Fatalf("replacement inherited the original receipt: %q", tt.Texts())
			}
			tt.FailClipboard(nil)
			if err := tt.Click("Copy reply"); err != nil {
				t.Fatal(err)
			}
			if tt.Clipboard() != content || !tt.HasText("Copied") {
				t.Fatalf("replacement copy: clipboard %q, feedback %q", tt.Clipboard(), tt.Texts())
			}
		})
	}
}
