package choiceinput

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestChoiceBindings(t *testing.T) {
	t.Run("checkbox", func(t *testing.T) {
		testChoiceBinding(t, ui.RoleCheckBox, Checkbox, false, true, false)
	})
	t.Run("switch", func(t *testing.T) {
		testChoiceBinding(t, ui.RoleSwitch, Switch, false, true, false)
	})
	t.Run("toggle", func(t *testing.T) {
		testChoiceBinding(t, ui.RoleToggleButton, Toggle, false, true, false)
	})
	t.Run("mixed checkbox", func(t *testing.T) {
		testChoiceBinding(t, ui.RoleCheckBox, CheckboxState, ui.CheckMixed, ui.CheckOn, ui.CheckOff)
	})
	t.Run("radio with zero option", func(t *testing.T) {
		testChoiceBinding(t, ui.RoleRadio, func(c *ui.Context, value *int, unavailable bool) ui.Element {
			return Radio(c, value, 0, unavailable)
		}, 1, 0, 0)
	})
}

func testChoiceBinding[T comparable](t *testing.T, role ui.Role, build func(*ui.Context, *T, bool) ui.Element, initial, on, afterSecondClick T) {
	t.Helper()
	var binding *T
	unavailable := true
	tt := ui.NewTester(func(c *ui.Context) {
		build(c, binding, unavailable).Label("Choice").Size(100, 40)
	}, 120, 60)
	check := func(checked, mixed bool) {
		t.Helper()
		node, ok := tt.AccessByRole(role, "Choice")
		if !ok || node.Checked != checked || node.Mixed != mixed {
			t.Fatalf("role %v found=%t, checked=%t mixed=%t, want %t %t", role, ok, node.Checked, node.Mixed, checked, mixed)
		}
	}
	click := func() {
		t.Helper()
		if err := tt.Click("Choice"); err != nil {
			t.Fatal(err)
		}
	}
	for _, unavailable = range []bool{true, false} {
		tt.Frame()
		click()
		check(false, false)
	}

	value := initial
	binding = &value
	tt.Frame()
	tt.Press(30, 20)
	// Withdraw the binding's permission between press and release.
	unavailable = true
	tt.Release(30, 20)
	if value != initial {
		t.Fatalf("release after becoming unavailable wrote %v, want %v", value, initial)
	}
	click()
	if value != initial {
		t.Fatalf("unavailable click wrote %v, want %v", value, initial)
	}
	check(false, any(initial) == ui.CheckMixed)
	value = on
	tt.Frame()
	check(true, false)

	value, unavailable = initial, false
	tt.Frame()
	click()
	if value != on {
		t.Fatalf("first native click wrote %v, want %v", value, on)
	}
	check(true, false)
	click()
	if value != afterSecondClick {
		t.Fatalf("second native click wrote %v, want %v", value, afterSecondClick)
	}
	check(afterSecondClick == on, false)
}
