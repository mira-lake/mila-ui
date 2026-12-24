package toggleexamples

import (
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

// SettingSwitch01 demonstrates an autosaving preference switch bound to a PreferenceField.
//
//mila:example SettingSwitch-01
func SettingSwitch01(model *Model, savePreference func(status.PreferenceChange), checkPreference func(status.PreferenceRequest)) {
	// Initialize model.Preference (status.PreferenceField[bool]) with its owner, ID, and known value.
	// Close it on window disposal, and reconcile receipts on the UI thread via model.Preference.Receive(...).
	settings.AutoSaveSwitch(&model.Preference, settings.AutoSaveSwitchOptions{
		Title:       prop.Str("Enable notifications"),
		Description: prop.Str("Save changes immediately and wait for confirmation."),
		Card:        true,
		OnSave:      savePreference,
		OnCheck:     checkPreference,
	})
}

// SettingSwitch02 demonstrates a card-styled setting switch row.
//
//mila:example SettingSwitch-02
func SettingSwitch02(model *Model) {
	// Initialize model.SyncDevices with ui.NewSignal(false) on the owning model.
	toggle.SwitchRow(model.SyncDevices, toggle.SwitchRowOptions{
		Title:       prop.Str("Share across devices"),
		Description: prop.Str("Sync this setting across your other devices."),
		Card:        true,
	})
}

// SettingSwitch03 demonstrates a setting switch row with reactive validation error copy.
//
//mila:example SettingSwitch-03
func SettingSwitch03(model *Model) {
	// Initialize model.AcceptedTerms with ui.NewSignal(false) on the owning model.
	validationError := func() string {
		if model.AcceptedTerms.Get() {
			return ""
		}
		return "Agreement is required. Turn on this switch to continue."
	}
	toggle.SwitchRow(model.AcceptedTerms, toggle.SwitchRowOptions{
		Title: prop.Str("Accept the terms of use"),
		Error: validationError,
	})
}
