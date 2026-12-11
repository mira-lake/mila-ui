package choiceinput

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func assertClean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("untracked signal reads: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) > 0 {
		t.Errorf("owned signal writes: %v", got)
	}
	if got := tt.StaticEffects(); len(got) > 0 {
		t.Errorf("static effects: %v", got)
	}
	if got := tt.StoreWrites(); len(got) > 0 {
		t.Errorf("store writes: %v", got)
	}
}

func TestChoiceBindings(t *testing.T) {
	t.Run("checkbox", func(t *testing.T) {
		testChoiceBinding(t, ui.RoleCheckBox, Checkbox, false, true, false, true)
	})
	t.Run("switch", func(t *testing.T) {
		testChoiceBinding(t, ui.RoleSwitch, Switch, false, true, false, true)
	})
	t.Run("toggle", func(t *testing.T) {
		testChoiceBinding(t, ui.RoleToggleButton, Toggle, false, true, false, true)
	})
	t.Run("mixed checkbox", func(t *testing.T) {
		testChoiceBinding(t, ui.RoleCheckBox, CheckboxState, ui.CheckMixed, ui.CheckOn, ui.CheckOff, true)
	})
	t.Run("radio with zero option", func(t *testing.T) {
		testChoiceBinding(t, ui.RoleRadio, func(value ui.Reader[int], unavailable ui.Reader[bool]) ui.Element {
			return Radio(value, 0, unavailable)
		}, 1, 0, 0, false)
	})
}

func testChoiceBinding[T comparable](
	t *testing.T,
	role ui.AccessRole,
	build func(ui.Reader[T], ui.Reader[bool]) ui.Element,
	initial, on, afterSecondClick T,
	secondChanges bool,
) {
	t.Helper()

	check := func(tt *ui.Tester, checked, mixed bool) {
		t.Helper()
		node, ok := tt.AccessByRole(role, "Choice")
		if !ok || node.Checked != checked || node.Mixed != mixed {
			t.Fatalf("role %v found=%t checked=%t mixed=%t, want %t %t", role, ok, node.Checked, node.Mixed, checked, mixed)
		}
	}
	click := func(tt *ui.Tester) {
		t.Helper()
		if err := tt.Click("Choice"); err != nil {
			t.Fatal(err)
		}
	}

	// Absent bindings (untyped nil and typed nil) never panic or toggle.
	for _, tc := range []struct {
		name        string
		value       ui.Reader[T]
		unavailable ui.Reader[bool]
	}{
		{"nil/static-true", nil, Static(true)},
		{"nil/static-false", nil, Static(false)},
		{"nil/nil", nil, nil},
		{"typed-nil", (*ui.Signal[T])(nil), (*ui.Signal[bool])(nil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			tt := ui.NewTester(func() {
				build(tc.value, tc.unavailable).Label("Choice").Style(s.Width(100), s.Height(40))
			}, 120, 60)
			t.Cleanup(func() {
				assertClean(t, tt)
				tt.Close()
			})
			click(tt)
			check(tt, false, false)
		})
	}

	// Writable signal with dynamic availability withdrawal between press and release.
	t.Run("writable-availability", func(t *testing.T) {
		ui.TakeTurn(t)
		value := ui.NewSignal(initial)
		unavailable := ui.NewSignal(false)
		changes := 0

		tt := ui.NewTester(func() {
			build(value, unavailable).Label("Choice").
				Style(s.Width(100), s.Height(40)).
				OnChange(func() { changes++ })
		}, 120, 60)
		t.Cleanup(func() {
			assertClean(t, tt)
			tt.Close()
		})

		tt.Press(ui.Point{X: 30, Y: 20}, 0)
		// Withdraw the binding's permission between press and release.
		unavailable.Set(true)
		tt.Release(ui.Point{X: 30, Y: 20})
		if got := value.Peek(); got != initial || changes != 0 {
			t.Fatalf("release after becoming unavailable wrote %v (changes=%d), want %v", got, changes, initial)
		}

		click(tt)
		if got := value.Peek(); got != initial || changes != 0 {
			t.Fatalf("unavailable click wrote %v (changes=%d), want %v", got, changes, initial)
		}
		check(tt, false, any(initial) == ui.CheckMixed)

		// External updates still reflect in accessibility while unavailable.
		value.Set(on)
		tt.Frame()
		check(tt, true, false)

		value.Set(initial)
		unavailable.Set(false)
		tt.Frame()

		click(tt)
		if got := value.Peek(); got != on || changes != 1 {
			t.Fatalf("first native click wrote %v (changes=%d), want %v (1)", got, changes, on)
		}
		check(tt, true, false)

		click(tt)
		wantChanges := 1
		if secondChanges {
			wantChanges = 2
		}
		if got := value.Peek(); got != afterSecondClick || changes != wantChanges {
			t.Fatalf("second native click wrote %v (changes=%d), want %v (%d)", got, changes, afterSecondClick, wantChanges)
		}
		check(tt, afterSecondClick == on, false)
	})

	// Read-only ui.Reader (*ui.Memo) follows reactive updates without writing on click.
	t.Run("readonly-reader", func(t *testing.T) {
		ui.TakeTurn(t)
		backing := ui.NewSignal(initial)
		tt := ui.NewTester(func() {
			readonly := ui.NewMemo(backing.Get)
			build(readonly, nil).Label("Choice").Style(s.Width(100), s.Height(40))
		}, 120, 60)
		t.Cleanup(func() {
			assertClean(t, tt)
			tt.Close()
		})

		check(tt, false, any(initial) == ui.CheckMixed)
		click(tt)
		if got := backing.Peek(); got != initial {
			t.Fatalf("click on read-only binding mutated backing to %v", got)
		}
		check(tt, false, any(initial) == ui.CheckMixed)

		backing.Set(on)
		tt.Frame()
		check(tt, true, false)
	})
}
