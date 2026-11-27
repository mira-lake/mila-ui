// Package choiceinput builds native selection controls from the current availability
// of their host bindings. An absent binding presents an unchecked control.
package choiceinput

import "github.com/egoist/mygo/ui"

// MyGo applies pending value input as a native constructor returns, before
// the caller can set Disabled or Busy. For an unavailable choice, present
// its actual state without attaching a value input handler. The caller
// applies its usual disabled or busy appearance and accessibility state.
func readOnlyRow(c *ui.Context, role ui.Role, checked bool) ui.Element {
	return ui.Row(c).Focusable().Shrink(0).Role(role).Checked(checked)
}

// Checkbox builds a native checkbox, or presents its unavailable value.
func Checkbox(c *ui.Context, value *bool, unavailable bool) ui.Element {
	if unavailable || value == nil {
		return readOnlyRow(c, ui.RoleCheckBox, value != nil && *value)
	}
	return ui.CheckboxBase(c, value)
}

// CheckboxState preserves the mixed state when a checkbox becomes unavailable.
func CheckboxState(c *ui.Context, value *ui.CheckState, unavailable bool) ui.Element {
	if unavailable || value == nil {
		row := readOnlyRow(c, ui.RoleCheckBox, value != nil && *value == ui.CheckOn)
		if value != nil && *value == ui.CheckMixed {
			row.Mixed()
		}
		return row
	}
	return ui.CheckboxStateBase(c, value)
}

// Switch builds a native switch, or presents its unavailable value.
func Switch(c *ui.Context, value *bool, unavailable bool) ui.Element {
	if unavailable || value == nil {
		return readOnlyRow(c, ui.RoleSwitch, value != nil && *value)
	}
	return ui.SwitchBase(c, value)
}

// Toggle builds a native toggle button, or presents its unavailable value.
func Toggle(c *ui.Context, value *bool, unavailable bool) ui.Element {
	if unavailable || value == nil {
		return readOnlyRow(c, ui.RoleToggleButton, value != nil && *value).Center()
	}
	return ui.ToggleBase(c, value)
}

// Radio builds a native radio choice, or presents its unavailable selection.
func Radio[T comparable](c *ui.Context, selected *T, option T, unavailable bool) ui.Element {
	if unavailable || selected == nil {
		return readOnlyRow(c, ui.RoleRadio, selected != nil && *selected == option)
	}
	return ui.RadioBase(c, selected, option)
}
