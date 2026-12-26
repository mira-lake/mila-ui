// Package choiceinput builds native selection controls from reactive bindings
// while guarding unavailable or read-only states. An absent binding presents an
// unchecked read-only control.
package choiceinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

var (
	choiceRowStyle       = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.NoShrink(true))
	choiceToggleRowStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
)

type staticBool bool

// Get returns the constant boolean value.
func (b staticBool) Get() bool { return bool(b) }

// Peek returns the constant boolean value without tracking dependencies.
func (b staticBool) Peek() bool { return bool(b) }

// Static returns a constant ui.Reader[bool] for callers with a fixed
// availability flag. Passing nil for unavailable is equivalent to Static(false).
func Static(v bool) ui.Reader[bool] {
	if v {
		return staticBool(true)
	}
	return staticBool(false)
}

func readOnlyRow(role ui.AccessRole, centered bool) ui.Element {
	base := choiceRowStyle
	if centered {
		base = choiceToggleRowStyle
	}
	return ui.Row().BaseStyle(base).Focusable().Role(role)
}

func bindBoolChoice(
	value ui.Reader[bool],
	unavailable ui.Reader[bool],
	native func(*ui.Signal[bool]) ui.Element,
	role ui.AccessRole,
	centered bool,
) ui.Element {
	if sig, ok := value.(*ui.Signal[bool]); ok && sig != nil {
		el := native(sig)
		if !readers.IsNil(unavailable) {
			el.OnClick(func() {
				if unavailable.Peek() {
					return
				}
				sig.Set(!sig.Peek())
				el.SetChanged()
			})
		}
		return el
	}
	row := readOnlyRow(role, centered)
	if readers.IsNil(value) {
		return row.Checked(false)
	}
	return row.Checked(value.Get)
}

// Checkbox builds a native checkbox from a writable *ui.Signal[bool].
// A read-only reader tracks its value. A missing binding presents a disabled,
// unchecked checkbox that cannot take focus. When unavailable reports true
// at activation time, writes and OnChange are blocked.
func Checkbox(value ui.Reader[bool], unavailable ui.Reader[bool]) ui.Element {
	if readers.IsNil(value) {
		return ui.Row().BaseStyle(choiceRowStyle).Role(ui.RoleCheckBox).Checked(false).AccessDisabled(true)
	}
	return bindBoolChoice(value, unavailable, ui.CheckboxBase, ui.RoleCheckBox, false)
}

// CheckboxState builds a native tri-state checkbox from a writable
// *ui.Signal[ui.CheckState], preserving the mixed state when read-only or
// unavailable.
func CheckboxState(value ui.Reader[ui.CheckState], unavailable ui.Reader[bool]) ui.Element {
	if sig, ok := value.(*ui.Signal[ui.CheckState]); ok && sig != nil {
		el := ui.CheckboxStateBase(sig)
		if !readers.IsNil(unavailable) {
			el.OnClick(func() {
				if unavailable.Peek() {
					return
				}
				if sig.Peek() == ui.CheckOn {
					sig.Set(ui.CheckOff)
				} else {
					sig.Set(ui.CheckOn)
				}
				el.SetChanged()
			})
		}
		return el
	}
	row := readOnlyRow(ui.RoleCheckBox, false)
	if readers.IsNil(value) {
		return row.Checked(false)
	}
	return row.Checked(func() bool { return value.Get() == ui.CheckOn }).
		AccessMixed(func() bool { return value.Get() == ui.CheckMixed })
}

// Switch builds a native switch from a writable *ui.Signal[bool], or presents
// a read-only switch when value is nil or read-only.
func Switch(value ui.Reader[bool], unavailable ui.Reader[bool]) ui.Element {
	return bindBoolChoice(value, unavailable, ui.SwitchBase, ui.RoleSwitch, false)
}

// Toggle builds a native toggle button from a writable *ui.Signal[bool], or
// presents a read-only toggle button when value is nil or read-only.
func Toggle(value ui.Reader[bool], unavailable ui.Reader[bool]) ui.Element {
	return bindBoolChoice(value, unavailable, ui.ToggleBase, ui.RoleToggleButton, true)
}

// Radio builds a native radio choice from a writable *ui.Signal[T], or
// presents a read-only radio choice when selected is nil or read-only.
func Radio[T comparable](selected ui.Reader[T], option T, unavailable ui.Reader[bool]) ui.Element {
	if sig, ok := selected.(*ui.Signal[T]); ok && sig != nil {
		el := ui.RadioBase(sig, option)
		if !readers.IsNil(unavailable) {
			el.OnClick(func() {
				if unavailable.Peek() {
					return
				}
				if sig.Peek() == option {
					return
				}
				sig.Set(option)
				el.SetChanged()
			})
		}
		return el
	}
	row := readOnlyRow(ui.RoleRadio, false)
	if readers.IsNil(selected) {
		return row.Checked(false)
	}
	return row.Checked(func() bool { return selected.Get() == option })
}
