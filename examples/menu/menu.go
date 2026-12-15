// Package menuexamples contains canonical, compilable Mila UI menu usage examples.
package menuexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Model holds host-owned state for menu examples.
type Model struct {
	Open *ui.Signal[bool]
}

// Menu01 demonstrates a basic grouped dropdown menu with icons and a disabled item.
//
//mila:example Menu-01
func Menu01(model *Model, onAction func(string)) {
	// Initialize model.Open with ui.NewSignal(false) on the owning model.
	groups := []menu.MenuGroup{{
		ID: "actions",
		Items: []menu.Entry{
			{ID: "new", Label: "New session", Icon: icons.Plus()},
			{ID: "rename", Label: "Rename", Icon: icons.Pencil()},
			{ID: "export", Label: "Export session", Icon: icons.Download()},
			{
				ID:          "unavailable",
				Label:       "Unavailable",
				Icon:        icons.Lock(),
				Disabled:    true,
				Description: "Current object lacks permission for this action.",
			},
		},
	}}
	menu.DropdownMenu(model.Open, groups, menu.Options{
		Label:    prop.Str("Open menu"),
		OnAction: onAction,
	})
}
