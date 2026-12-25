// Package toggleexamples contains canonical, compilable Mila UI switch and
// setting switch usage examples.
package toggleexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

// Model holds host-owned state for switch and setting switch examples.
type Model struct {
	WrapLines     *ui.Signal[bool]
	Colors        [5]*ui.Signal[bool]
	DarkMode      *ui.Signal[bool]
	PushAlerts    *ui.Signal[bool]
	Numeric       *ui.Signal[bool]
	Mood          *ui.Signal[bool]
	Notifications *ui.Signal[bool]
	SyncDevices   *ui.Signal[bool]
	AcceptedTerms *ui.Signal[bool]
	Preference    settings.PreferenceField[bool]
}

// Switch01 demonstrates a basic switch row bound to a boolean signal.
//
//mila:example Switch-01
func Switch01(model *Model) {
	// Initialize model.WrapLines with ui.NewSignal(true) on the owning model.
	toggle.SwitchRow(model.WrapLines, toggle.SwitchRowOptions{
		Title: prop.Str("Wrap lines"),
	})
}

// Switch02 demonstrates switches with custom active track colors.
//
//mila:example Switch-02
func Switch02(model *Model) {
	// Initialize each model.Colors entry with ui.NewSignal(true) on the owning model.
	swatches := []struct {
		key   string
		label string
		hex   string
	}{
		{"cerulean", "Cerulean blue", "#2d74a8"},
		{"purple", "Purple", "#7d51a0"},
		{"green", "Green", "#327c55"},
		{"amber", "Amber orange", "#ab6b1b"},
		{"magenta", "Magenta", "#be4774"},
	}
	ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
		for i, item := range swatches {
			hex := item.hex
			toggle.Switch(model.Colors[i], toggle.SwitchOptions{
				Label:   prop.Str(item.label),
				OnColor: func() style.Color { return style.Hex(hex) },
			}).Key(item.key)
		}
	})
}

// Switch03 demonstrates a switch with fixed track icons.
//
//mila:example Switch-03
func Switch03(model *Model) {
	// Initialize model.WrapLines with ui.NewSignal(false) on the owning model.
	toggle.Switch(model.WrapLines, toggle.SwitchOptions{
		Label:     prop.Str("Wrap lines"),
		TrackIcon: true,
		OnIcon:    icons.Check,
		OffIcon:   icons.Minus,
	})
}

// Switch04 demonstrates a thumb-icon state switch alongside a leading-icon switch row.
//
//mila:example Switch-04
func Switch04(model *Model) {
	// Initialize model.DarkMode and model.PushAlerts with ui.NewSignal on the owning model.

	// State icon switch
	toggle.Switch(model.DarkMode, toggle.SwitchOptions{
		Label:   prop.Str("Dark mode"),
		OnIcon:  icons.Moon,
		OffIcon: icons.Sun,
	})

	// Icon switch row
	toggle.SwitchRow(model.PushAlerts, toggle.SwitchRowOptions{
		Icon:        icons.Bell,
		Title:       prop.Str("Push notifications"),
		Description: prop.Str("Get notified when something needs your attention."),
		Card:        true,
	})
}

// Switch05 demonstrates switches with short track labels.
//
//mila:example Switch-05
func Switch05(model *Model) {
	// Initialize model.WrapLines and model.Numeric with ui.NewSignal on the owning model.
	ui.Column().Style(style.Gap(theme.SpaceControl)).Children(func() {
		toggle.Switch(model.WrapLines, toggle.SwitchOptions{
			Label:   prop.Str("Wrap lines"),
			OnText:  prop.Str("On"),
			OffText: prop.Str("Off"),
		})
		toggle.Switch(model.Numeric, toggle.SwitchOptions{
			Label:   prop.Str("Numeric state"),
			OnText:  prop.Str("1"),
			OffText: prop.Str("0"),
		})
	})
}

// Switch06 demonstrates a switch pairing track text with state icons.
//
//mila:example Switch-06
func Switch06(model *Model) {
	// Initialize model.Mood with ui.NewSignal(true) on the owning model.
	toggle.Switch(model.Mood, toggle.SwitchOptions{
		Label:     prop.Str("Happy mood"),
		OnText:    prop.Str("Happy"),
		OffText:   prop.Str("Sad"),
		TrackIcon: true,
		OnIcon:    icons.Smile,
		OffIcon:   icons.Frown,
	})
}

// Switch07 demonstrates a switch row with supporting description copy.
//
//mila:example Switch-07
func Switch07(model *Model) {
	// Initialize model.Notifications with ui.NewSignal(true) on the owning model.
	toggle.SwitchRow(model.Notifications, toggle.SwitchRowOptions{
		Title:       prop.Str("Enable notifications"),
		Description: prop.Str("Show notifications when tasks finish or need your attention. You can turn them off at any time."),
	})
}
