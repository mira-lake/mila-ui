// Package appearanceexamples contains canonical, compilable Mila UI appearance usage examples.
package appearanceexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Host exposes window appearance options and adoption for appearance examples.
type Host struct {
	Options         *ui.Signal[theme.AppearanceOptions]
	AdoptAppearance func(*theme.Appearance)
}

// Model holds host-owned state for appearance card examples.
type Model struct {
	Picker appearance.ThemePickerState
}

// AppearanceCards01 demonstrates the three-tier theme picker bound to window appearance options.
//
//mila:example AppearanceCards-01
func AppearanceCards01(model *Model, host *Host) {
	// Keep model.Picker (appearance.ThemePickerState) on the window model.
	// host.Options is a *ui.Signal[theme.AppearanceOptions] updated on adoption.
	appearance.ThemePicker(&model.Picker, host.Options, appearance.ThemePickerOptions{
		OnChange: func(next theme.AppearanceOptions) {
			host.AdoptAppearance(theme.NewAppearance(next))
			// Dispatch persistence separately if required by the host.
		},
	})
}
