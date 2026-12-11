// Package choiceinput builds native selection controls from reactive bindings
// while guarding unavailable or read-only states. An absent binding presents an
// unchecked read-only control.
package choiceinput

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	choiceRowStyle       = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.NoShrink(true))
	choiceToggleRowStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
)

type staticBool bool

func (b staticBool) Get() bool  { return bool(b) }
func (b staticBool) Peek() bool { return bool(b) }

// Static returns a constant ui.Reader[bool] for callers with a fixed
// availability flag. Passing nil for unavailable is equivalent to Static(false).
func Static(v bool) ui.Reader[bool] {
	if v {
		return staticBool(true)
	}
	return staticBool(false)
}

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	switch x := any(r).(type) {
	case *ui.Signal[T]:
		return x == nil
	case *ui.Memo[T]:
		return x == nil
	case staticBool:
		return false
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

func readOnlyRow(role ui.AccessRole, centered bool) ui.Element {
	base := choiceRowStyle
	if centered {
		base = choiceToggleRowStyle
	}
	return ui.Row().BaseStyle(base).Focusable().Role(role)
}

// Checkbox builds a native checkbox from a writable *ui.Signal[bool], or
// presents a read-only checkbox when value is nil or read-only. When
// unavailable reports true at activation time, writes and OnChange are blocked.
func Checkbox(value ui.Reader[bool], unavailable ui.Reader[bool]) ui.Element {
	if sig, ok := value.(*ui.Signal[bool]); ok && sig != nil {
		el := ui.CheckboxBase(sig)
		if !isNilReader(unavailable) {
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
	row := readOnlyRow(ui.RoleCheckBox, false)
	if isNilReader(value) {
		return row.Checked(false)
	}
	return row.Checked(value.Get)
}

// CheckboxState builds a native tri-state checkbox from a writable
// *ui.Signal[ui.CheckState], preserving the mixed state when read-only or
// unavailable.
func CheckboxState(value ui.Reader[ui.CheckState], unavailable ui.Reader[bool]) ui.Element {
	if sig, ok := value.(*ui.Signal[ui.CheckState]); ok && sig != nil {
		el := ui.CheckboxStateBase(sig)
		if !isNilReader(unavailable) {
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
	if isNilReader(value) {
		return row.Checked(false)
	}
	return row.Checked(func() bool { return value.Get() == ui.CheckOn }).
		AccessMixed(func() bool { return value.Get() == ui.CheckMixed })
}

// Switch builds a native switch from a writable *ui.Signal[bool], or presents
// a read-only switch when value is nil or read-only.
func Switch(value ui.Reader[bool], unavailable ui.Reader[bool]) ui.Element {
	if sig, ok := value.(*ui.Signal[bool]); ok && sig != nil {
		el := ui.SwitchBase(sig)
		if !isNilReader(unavailable) {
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
	row := readOnlyRow(ui.RoleSwitch, false)
	if isNilReader(value) {
		return row.Checked(false)
	}
	return row.Checked(value.Get)
}

// Toggle builds a native toggle button from a writable *ui.Signal[bool], or
// presents a read-only toggle button when value is nil or read-only.
func Toggle(value ui.Reader[bool], unavailable ui.Reader[bool]) ui.Element {
	if sig, ok := value.(*ui.Signal[bool]); ok && sig != nil {
		el := ui.ToggleBase(sig)
		if !isNilReader(unavailable) {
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
	row := readOnlyRow(ui.RoleToggleButton, true)
	if isNilReader(value) {
		return row.Checked(false)
	}
	return row.Checked(value.Get)
}

// Radio builds a native radio choice from a writable *ui.Signal[T], or
// presents a read-only radio choice when selected is nil or read-only.
func Radio[T comparable](selected ui.Reader[T], option T, unavailable ui.Reader[bool]) ui.Element {
	if sig, ok := selected.(*ui.Signal[T]); ok && sig != nil {
		el := ui.RadioBase(sig, option)
		if !isNilReader(unavailable) {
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
	if isNilReader(selected) {
		return row.Checked(false)
	}
	return row.Checked(func() bool { return selected.Get() == option })
}
