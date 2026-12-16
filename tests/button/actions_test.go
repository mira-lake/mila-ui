package button_test

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCopyButtonReceiptsRetryAndFeedbackClock(t *testing.T) {
	for _, iconOnly := range []bool{false, true} {
		t.Run(fmt.Sprint(iconOnly), func(t *testing.T) {
			content := ui.NewSignal("原文\n  exact text")
			disabled := ui.NewSignal(false)
			shown := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				ui.Show(shown, func() {
					button.CopyButton("Copy reply", content, button.CopyButtonOptions{
						Style: button.Style{
							IconOnly: iconOnly,
						},
					}).Disabled(disabled)
				})
			}, testkit.WithSize(390, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			before, _ := tt.AccessByRole(ui.RoleButton, "Copy reply")
			if err := tt.Click("Copy reply"); err != nil {
				t.Fatal(err)
			}
			after, _ := tt.AccessByRole(ui.RoleButton, "Copy reply")
			if tt.Clipboard() != content.Peek() || before.Bounds != after.Bounds || !iconOnly && !tt.HasText("Copied") {
				t.Fatalf("receipt, exact copy or stable geometry lost: clip=%q before=%v after=%v texts=%v", tt.Clipboard(), before.Bounds, after.Bounds, tt.Texts())
			}
			tt.Advance(2500 * time.Millisecond)
			if err := tt.Click("Copy reply"); err != nil {
				t.Fatal(err)
			}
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
			if err := tt.Click("Copy reply"); err != nil {
				t.Fatal(err)
			}
			if tt.Clipboard() != "sentinel" || !iconOnly && !tt.HasText("Copy failed") {
				t.Fatal("failed write claimed success or replaced clipboard")
			}
			tt.FailClipboard(nil)
			if err := tt.Click("Copy reply"); err != nil {
				t.Fatal(err)
			}
			if tt.Clipboard() != content.Peek() || !iconOnly && !tt.HasText("Copied") {
				t.Fatal("failed copy cannot be retried")
			}
			content.Set("different source")
			tt.Frame()
			if tt.HasText("Copied") {
				t.Fatal("feedback followed a different source")
			}
			disabled.Set(true)
			tt.Frame()
			_ = tt.Click("Copy reply")
			if tt.Clipboard() == content.Peek() {
				t.Fatal("disabled action wrote clipboard")
			}
			disabled.Set(false)
			tt.Frame()
			tt.MoveTo(ui.Point{X: 380, Y: 110})
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			if tt.Clipboard() != content.Peek() {
				t.Fatal("native keyboard activation failed")
			}
			tt.SetClipboard("no render writes")
			shown.Set(false)
			tt.Frame()
			tt.Advance(4 * time.Second)
			shown.Set(true)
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
				calls := 0
				disabled := ui.NewSignal(false)
				opts := []testkit.Option{
					testkit.WithSize(390, 120),
					testkit.WithMode(theme.AppearanceLight),
				}
				if mode == "system-reduced" {
					opts = append(opts, testkit.WithReduceMotion(true))
				}
				tt := testkit.New(t, func() {
					row := ui.Row().Style(
						s.Padding(20),
						s.Gap(theme.SpaceInline),
						s.Align(s.Center),
					)
					if rtl {
						row.Direction(ui.RightToLeft)
					}
					row.Children(func() {
						mountExpanding := func() {
							button.ExpandingIconButton("Branch from here", icons.GitFork(), button.Style{
								Size:    button.Small,
								Variant: button.Quiet,
							}).Disabled(disabled).OnClick(func() { calls++ })
						}
						if mode == "local-reduced" {
							theme.WithReducedMotion(ui.NewSignal(true), mountExpanding)
						} else {
							mountExpanding()
						}
						button.IconButton("Next", icons.Plus(), button.Style{Size: button.Small}).OnClick(func() { calls += 10 })
					})
				}, opts...)
				collapsed, _ := tt.AccessByRole(ui.RoleButton, "Branch from here")
				if collapsed.Bounds.W != 28 {
					t.Fatalf("resting width=%v", collapsed.Bounds.W)
				}
				tt.Key(0, ui.KeyTab)
				tt.Advance(250 * time.Millisecond)
				expanded, _ := tt.AccessByRole(ui.RoleButton, "Branch from here")
				if expanded.Bounds.W <= collapsed.Bounds.W || !tt.Focused("Branch from here") {
					t.Fatalf("keyboard focus did not reveal the label: collapsed=%v expanded=%v focused=%v", collapsed.Bounds.W, expanded.Bounds.W, tt.Focused("Branch from here"))
				}
				tt.Key(0, ui.KeySpace)
				if calls != 1 {
					t.Fatalf("first native activation did not run once: calls=%d", calls)
				}
				tt.MoveTo(ui.Point{X: 380, Y: 110})
				tt.Key(0, ui.KeyTab)
				tt.Advance(250 * time.Millisecond)
				again, _ := tt.AccessByRole(ui.RoleButton, "Branch from here")
				if again.Bounds.W != collapsed.Bounds.W || !tt.Focused("Next") {
					t.Fatalf("blur did not collapse or independent focus was lost: width=%v focusedNext=%v", again.Bounds.W, tt.Focused("Next"))
				}
				tt.Key(0, ui.KeyEnter)
				if calls != 11 {
					t.Fatalf("neighbor action was not independent: calls=%d", calls)
				}
				tt.MoveTo(ui.Point{X: again.Bounds.X + 14, Y: again.Bounds.Y + 14})
				tt.Advance(250 * time.Millisecond)
				hovered, _ := tt.AccessByRole(ui.RoleButton, "Branch from here")
				if hovered.Bounds.W <= 28 {
					t.Fatalf("hover did not expand: width=%v", hovered.Bounds.W)
				}
				disabled.Set(true)
				tt.Frame()
				tt.Advance(250 * time.Millisecond)
				_ = tt.Click("Branch from here")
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
			tt := testkit.New(t, func() {
				button.CopyButton("Copy", "text", button.CopyButtonOptions{
					Style: button.Style{IconOnly: true},
				})
			}, testkit.WithSize(120, 90), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(reduced))
			tt.MustClick("Copy")
			tt.MoveTo(ui.Point{X: 110, Y: 80})
			tt.Advance(4 * time.Second)
			before := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(time.Second)
			if testkit.MotionPending(tt) || !bytes.Equal(before, tt.Image().Pix) {
				t.Fatalf("completed feedback kept an animation alive: frame=%v anim=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
			}
		})
	}
}

func TestExpandingButtonLongLabelAndTouch(t *testing.T) {
	label := strings.Repeat("从这条原始回复创建独立分支", 8)
	calls := 0
	tt := testkit.New(t, func() {
		button.ExpandingIconButton(label, icons.GitFork(), button.Style{
			Size: button.Small,
		}).OnClick(func() { calls++ })
	}, testkit.WithSize(390, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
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
			content := ui.NewSignal("first")
			shown := ui.NewSignal(true)
			replaced := false
			tt := testkit.New(t, func() {
				ui.Show(shown, func() {
					b := button.CopyButton("Copy reply", content, button.CopyButtonOptions{})
					b.OnFocus(func(focused bool) {
						if !focused && !replaced {
							// Pending clipboard write disables the button and clears focus
							// before the tester delivers its queued refusal.
							replaced = true
							if unmount {
								shown.Set(false)
							} else {
								content.Set("replacement")
							}
						}
					})
				})
			}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.Frame()
			tt.SetClipboard("previous")
			tt.FailClipboard(errors.New("write refused"))
			tt.MustClick("Copy reply")
			if !replaced || tt.Clipboard() != "previous" {
				t.Fatalf("the original write did not enter its pending refusal: replaced=%t clip=%q", replaced, tt.Clipboard())
			}
			shown.Set(true)
			tt.Frame()
			if tt.HasText("Copy failed") || tt.HasText("Copied") {
				t.Fatalf("replacement inherited the original receipt: %q", tt.Texts())
			}
			tt.FailClipboard(nil)
			tt.MustClick("Copy reply")
			if tt.Clipboard() != content.Peek() || !tt.HasText("Copied") {
				t.Fatalf("replacement copy: clipboard %q, want %q, feedback %q", tt.Clipboard(), content.Peek(), tt.Texts())
			}
		})
	}
}
