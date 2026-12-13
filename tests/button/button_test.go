package button_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func motionPending(h *testkit.Harness) bool {
	return h.FrameRequested() || h.Animating() || h.Timers() > 0
}

func TestNativeActionsAndIdentity(t *testing.T) {
	busy := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	keys := ui.NewSignalFunc([]string{"first", "second"}, nil)
	count := 0
	tt := testkit.New(t, func() {
		button.ActionGroup().Children(func() {
			ui.For(keys, func(k string) string { return k }, func(key string) {
				isFirst := key == "first"
				button.StyleButton(ui.Button(key), button.Style{
					Busy: func() bool { return isFirst && busy.Get() },
				}).Disabled(func() bool { return isFirst && disabled.Get() }).OnClick(func() {
					if isFirst {
						count++
					} else {
						count += 10
					}
				})
			})
		})
	}, testkit.WithSize(400, 240), testkit.WithMode(theme.AppearanceDark))
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("first") {
		t.Fatal("Tab did not focus first")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if count != 2 {
		t.Fatalf("Enter/Space count=%d, want 2", count)
	}
	keys.Set([]string{"second", "first"})
	tt.Frame()
	if !tt.Focused("first") {
		t.Fatal("keyed button lost focus after reorder")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("second") {
		t.Fatal("Tab did not follow reordered group")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("first") {
		t.Fatal("Shift Tab did not return")
	}
	before := tt.MustFind("first")
	busy.Set(true)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "first")
	if !ok || !info.Busy || !info.Disabled {
		t.Fatalf("busy accessibility=%+v found=%v", info, ok)
	}
	after := tt.MustFind("first")
	if before.W != after.W || before.H != after.H {
		t.Fatalf("busy resized button: %v -> %v", before, after)
	}
	_ = tt.Click("first")
	tt.Key(0, ui.KeyEnter)
	if count != 2 {
		t.Fatalf("busy activated count=%d", count)
	}
	busy.Set(false)
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("first")
	if count != 2 {
		t.Fatal("disabled button activated")
	}
	disabled.Set(false)
	tt.Frame()
	tt.MustClick("first")
	if count != 3 {
		t.Fatalf("re-enabled action count=%d", count)
	}
}

func TestStyleButtonPreservesNativeDisabled(t *testing.T) {
	for _, busy := range []bool{false, true} {
		t.Run(fmt.Sprintf("busy=%v", busy), func(t *testing.T) {
			disabled := ui.NewSignal(true)
			calls := 0
			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(
					s.Padding(12),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					b := ui.Button("Action").Disabled(disabled)
					button.StyleButton(b, button.Style{Variant: button.Primary, Busy: prop.Flag(busy)}).OnClick(func() { calls++ })
					ui.Button("Next")
				})
			}, testkit.WithSize(300, 120), testkit.WithMode(theme.AppearanceLight))
			info := tt.MustAccessByRole(ui.RoleButton, "Action")
			if !info.Disabled || info.Busy != busy {
				t.Fatalf("native disabled/busy state lost: %+v", info)
			}
			x, y := int(info.Bounds.X)+8, int(info.Bounds.Y)+8
			dimmed := tt.Image().RGBAAt(x, y)
			tt.ClickAt(ui.Point{X: info.Bounds.X + 30, Y: info.Bounds.Y + 18})
			tt.Key(0, ui.KeyTab)
			if calls != 0 || !tt.Focused("Next") {
				t.Fatalf("disabled action took input: calls=%d, focused=%v", calls, tt.Focused("Action"))
			}
			tt.MoveTo(ui.Point{})
			disabled.Set(false)
			tt.Frame()
			if tt.Image().RGBAAt(x, y) == dimmed {
				t.Fatal("removing native disabled state did not restore face contrast")
			}
			if !busy {
				tt.MustClick("Action")
				if calls != 1 {
					t.Fatalf("enabled action fired %d times, want 1", calls)
				}
			}
		})
	}
}
