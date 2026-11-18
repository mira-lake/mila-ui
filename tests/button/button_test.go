package button_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNativeActionsAndIdentity(t *testing.T) {
	var busy, disabled, reorder bool
	count := 0
	view := func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		button.ActionGroup(c).Children(func() {
			keys := []string{"first", "second"}
			if reorder {
				keys = []string{"second", "first"}
			}
			for _, key := range keys {
				c.Key(key)
				button.StyleButton(c, ui.Button(c, key), button.ButtonStyle{Busy: busy && key == "first", Disabled: disabled && key == "first"}).OnClick(func() {
					if key == "first" {
						count++
					} else {
						count += 10
					}
				})
			}
		})
	}
	tt := ui.NewTester(view, 400, 240)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("first") {
		t.Fatal("Tab did not focus first")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if count != 2 {
		t.Fatalf("Enter/Space count=%d, want 2", count)
	}
	reorder = true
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
	before, _ := tt.Find("first")
	busy = true
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "first")
	if !ok || !info.Busy || !info.Disabled {
		t.Fatalf("busy accessibility=%+v found=%v", info, ok)
	}
	after, _ := tt.Find("first")
	if before.W != after.W || before.H != after.H {
		t.Fatalf("busy resized button: %v -> %v", before, after)
	}
	_ = tt.Click("first")
	tt.Key(0, ui.KeyEnter)
	if count != 2 {
		t.Fatalf("busy activated count=%d", count)
	}
	busy = false
	disabled = true
	tt.Frame()
	_ = tt.Click("first")
	if count != 2 {
		t.Fatal("disabled button activated")
	}
	disabled = false
	tt.Frame()
	if err := tt.Click("first"); err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("re-enabled action count=%d", count)
	}
}

func TestStyleButtonPreservesNativeDisabled(t *testing.T) {
	for _, busy := range []bool{false, true} {
		t.Run(fmt.Sprintf("busy=%v", busy), func(t *testing.T) {
			disabled := true
			calls := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Padding(12).Background(c.Theme().Background).Children(func() {
					b := ui.Button(c, "Action").Disabled(disabled)
					button.StyleButton(c, b, button.ButtonStyle{Variant: button.Primary, Busy: busy}).OnClick(func() { calls++ })
					ui.Button(c, "Next")
				})
			}, 300, 120)
			info, ok := tt.AccessByRole(ui.RoleButton, "Action")
			if !ok || !info.Disabled || info.Busy != busy {
				t.Fatalf("native disabled/busy state lost: %+v, found=%v", info, ok)
			}
			x, y := int(info.Bounds.X)+8, int(info.Bounds.Y)+8
			dimmed := tt.Image().RGBAAt(x, y)
			tt.ClickAt(info.Bounds.X+30, info.Bounds.Y+18)
			tt.Key(0, ui.KeyTab)
			if calls != 0 || !tt.Focused("Next") {
				t.Fatalf("disabled action took input: calls=%d, focused=%v", calls, tt.Focused("Action"))
			}
			tt.Move(0, 0)
			disabled = false
			tt.Frame()
			if tt.Image().RGBAAt(x, y) == dimmed {
				t.Fatal("removing native disabled state did not restore face contrast")
			}
			if !busy {
				if err := tt.Click("Action"); err != nil {
					t.Fatal(err)
				}
				if calls != 1 {
					t.Fatalf("enabled action fired %d times, want 1", calls)
				}
			}
		})
	}
}
