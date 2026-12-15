// Package checkboxexamples contains canonical, compilable Mila UI checkbox,
// checkbox group, and checkbox card usage examples.
package checkboxexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned state for checkbox and checkbox group examples.
type Model struct {
	ShowLineNumbers *ui.Signal[bool]
	LockedOn        *ui.Signal[bool]
	LockedOff       *ui.Signal[bool]
	DesktopAlerts   *ui.Signal[bool]
	Colors          [5]*ui.Signal[bool]
	Favorite        *ui.Signal[bool]
	Bookmark        *ui.Signal[bool]
	Mail            *ui.Signal[bool]
	Desktop         *ui.Signal[bool]
	Mention         *ui.Signal[bool]
	SystemLocked    *ui.Signal[bool]
}

// Checkbox01 demonstrates an interactive checkbox alongside disabled checked
// and unchecked states.
//
//mila:example Checkbox-01
func Checkbox01(model *Model) {
	// Initialize model.ShowLineNumbers, model.LockedOn (true), and model.LockedOff (false)
	// with ui.NewSignal on the owning model.

	// Interactive checkbox
	checkbox.Checkbox(model.ShowLineNumbers, checkbox.Options{
		Label: prop.Str("Show line numbers"),
	})

	// Disabled states
	checkbox.Checkbox(model.LockedOn, checkbox.Options{
		Label: prop.Str("Checked and locked"),
	}).Disabled(true)
	checkbox.Checkbox(model.LockedOff, checkbox.Options{
		Label: prop.Str("Unchecked and locked"),
	}).Disabled(true)
}

// Checkbox02 demonstrates a checkbox with supporting description copy.
//
//mila:example Checkbox-02
func Checkbox02(model *Model) {
	// Initialize model.DesktopAlerts with ui.NewSignal(true) on the owning model.
	checkbox.Checkbox(model.DesktopAlerts, checkbox.Options{
		Label:       prop.Str("Enable desktop notifications"),
		Description: prop.Str("Get alerts only when something needs attention. You can still see updates in the conversation when alerts are off."),
	})
}

// Checkbox03 demonstrates custom accent colors for checkboxes.
//
//mila:example Checkbox-03
func Checkbox03(model *Model) {
	// Initialize each model.Colors entry with ui.NewSignal(true) on the owning model.
	swatches := []struct {
		key   string
		label string
		hex   string
	}{
		{"cerulean", "Cerulean blue", "#3987be"},
		{"purple", "Purple", "#9562b9"},
		{"green", "Green", "#3e9266"},
		{"amber", "Amber orange", "#c58021"},
		{"magenta", "Magenta", "#be4774"},
	}
	ui.Row().Style(style.Wrap(true), style.GapX(theme.SpaceSection), style.GapY(theme.SpaceTight)).Children(func() {
		for i, item := range swatches {
			hex := item.hex
			checkbox.Checkbox(model.Colors[i], checkbox.Options{
				Label: prop.Str(item.label),
				Color: func() style.Color { return style.Hex(hex) },
			}).Key(item.key)
		}
	})
}

// Checkbox04 demonstrates icon checkboxes that swap glyphs when checked.
//
//mila:example Checkbox-04
func Checkbox04(model *Model) {
	// Initialize model.Favorite and model.Bookmark with ui.NewSignal on the owning model.
	ui.Row().Style(style.Gap(theme.SpaceControl)).Children(func() {
		checkbox.IconCheckbox(model.Favorite, checkbox.IconCheckboxOptions{
			Label:       prop.Str("Favorite"),
			Icon:        icons.Heart,
			CheckedIcon: icons.HeartFilled,
		})
		checkbox.IconCheckbox(model.Bookmark, checkbox.IconCheckboxOptions{
			Label:       prop.Str("Bookmark"),
			Icon:        icons.Bookmark,
			CheckedIcon: icons.BookmarkFilled,
		})
	})
}

// CheckboxGroup01 demonstrates a flat select-all checkbox group with a locked item.
//
//mila:example CheckboxGroup-01
func CheckboxGroup01(model *Model) {
	// Initialize model.Mail, model.Desktop, and model.SystemLocked with ui.NewSignal on the owning model.
	checkbox.Group([]checkbox.Item{
		{ID: "mail", Label: prop.Str("Email notifications"), Checked: model.Mail},
		{ID: "desktop", Label: prop.Str("Desktop notifications"), Checked: model.Desktop},
		{ID: "locked", Label: prop.Str("System notifications (always on)"), Checked: model.SystemLocked, Disabled: prop.True},
	}, checkbox.CheckboxGroupOptions{
		Label:  prop.Str("Select all editable notification channels"),
		Inline: true,
	})
}

// CheckboxGroup02 demonstrates a nested checkbox group with parent and child levels.
//
//mila:example CheckboxGroup-02
func CheckboxGroup02(model *Model) {
	// Initialize model.Mail, model.Desktop, model.Mention, and model.SystemLocked on the owning model.
	checkbox.Group([]checkbox.Item{
		{
			ID:    "delivery",
			Label: prop.Str("Message notifications"),
			Children: []checkbox.Item{
				{ID: "mail", Label: prop.Str("Email notifications"), Checked: model.Mail},
				{ID: "desktop", Label: prop.Str("Desktop notifications"), Checked: model.Desktop},
			},
		},
		{
			ID:    "system",
			Label: prop.Str("Editable system alerts"),
			Children: []checkbox.Item{
				{ID: "mention", Label: prop.Str("Messages that mention me"), Checked: model.Mention},
				{ID: "locked", Label: prop.Str("System notifications (always on)"), Checked: model.SystemLocked, Disabled: prop.True},
			},
		},
	}, checkbox.CheckboxGroupOptions{
		Label: prop.Str("Select all editable notification preferences"),
	})
}
