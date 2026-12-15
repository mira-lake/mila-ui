// Package drawerexamples contains canonical, compilable Mila UI drawer usage examples.
package drawerexamples

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

// Model holds host-owned state for drawer examples.
type Model struct {
	Open   *ui.Signal[bool]
	Saved  *ui.Signal[bool]
	Draft  *ui.Signal[string]
	Scroll *ui.ScrollState
}

// NewModel initializes host-owned drawer signals and scroll state.
func NewModel() *Model {
	return &Model{
		Open:   ui.NewSignal(false),
		Saved:  ui.NewSignal(false),
		Draft:  ui.NewSignal(""),
		Scroll: ui.NewScrollState(),
	}
}

// Drawer01 demonstrates a right-edge drawer with scrollable content and a fixed save footer.
//
//mila:example Drawer-01
func Drawer01(model *Model) {
	// Keep model.Open, model.Saved, model.Draft, and model.Scroll on the owning window model.
	button.Button("Open panel", button.Options{}).OnClick(func() {
		model.Open.Set(true)
	})
	ui.Show(model.Saved.Get, func() {
		ui.Text("Preferences saved").Role(ui.RoleStatus)
	})

	surface.Drawer(model.Open, surface.DrawerOptions{
		Title:       prop.Str("Reading preferences"),
		Description: prop.Str("Prepare a comfortable workspace for your next reading session."),
		Side:        surface.DrawerRight,
	}, func() {
		input.SettingRow(input.FieldOptions{
			Label:   prop.Str("Workspace name"),
			Stacked: true,
		}, func() ui.Element {
			field := input.Input(model.Draft, input.Options{
				Label: prop.Str("Workspace name"),
			})
			if ui.Untrack(model.Scroll.Y) == 0 {
				field.AutoFocus()
			}
			return field.Element
		})
		for i := range 14 {
			ui.Column().Style(style.Gap(6)).Children(func() {
				ui.Text(fmt.Sprintf("%02d · Reading and organization", i+1)).Style(style.FontWeight(500))
				ui.Text("Keep related materials in a workspace, with a clear title and source for each note. Arrange reading by topic and return to where you left off.").
					Style(style.TextColor(style.Palette.TextMuted), style.LineHeight(1.6))
			})
		}
	}, func() {
		button.Button("Save preferences", button.Options{
			Style: button.Style{Variant: button.Primary},
		}).OnClick(func() {
			model.Saved.Set(true)
			model.Open.Set(false)
		})
	}, model.Scroll)
}

// Drawer02 demonstrates a left-edge drawer with scrollable content and a fixed save footer.
//
//mila:example Drawer-02
func Drawer02(model *Model) {
	// Keep model.Open, model.Saved, model.Draft, and model.Scroll on the owning window model.
	button.Button("Open panel", button.Options{}).OnClick(func() {
		model.Open.Set(true)
	})
	ui.Show(model.Saved.Get, func() {
		ui.Text("Preferences saved").Role(ui.RoleStatus)
	})

	surface.Drawer(model.Open, surface.DrawerOptions{
		Title:       prop.Str("Reading preferences"),
		Description: prop.Str("Prepare a comfortable workspace for your next reading session."),
		Side:        surface.DrawerLeft,
	}, func() {
		input.SettingRow(input.FieldOptions{
			Label:   prop.Str("Workspace name"),
			Stacked: true,
		}, func() ui.Element {
			field := input.Input(model.Draft, input.Options{
				Label: prop.Str("Workspace name"),
			})
			if ui.Untrack(model.Scroll.Y) == 0 {
				field.AutoFocus()
			}
			return field.Element
		})
		for i := range 14 {
			ui.Column().Style(style.Gap(6)).Children(func() {
				ui.Text(fmt.Sprintf("%02d · Reading and organization", i+1)).Style(style.FontWeight(500))
				ui.Text("Keep related materials in a workspace, with a clear title and source for each note. Arrange reading by topic and return to where you left off.").
					Style(style.TextColor(style.Palette.TextMuted), style.LineHeight(1.6))
			})
		}
	}, func() {
		button.Button("Save preferences", button.Options{
			Style: button.Style{Variant: button.Primary},
		}).OnClick(func() {
			model.Saved.Set(true)
			model.Open.Set(false)
		})
	}, model.Scroll)
}
