// Package commandpaletteexamples contains canonical, compilable Mila UI command palette usage examples.
package commandpaletteexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// Model holds host-owned state for CommandPalette01.
type Model struct {
	Palette commandpalette.State
	Receipt *ui.Signal[string]
}

// CommandPalette01 demonstrates a grouped command palette with trigger button, shortcut, and search handoff.
//
//mila:example CommandPalette-01
func CommandPalette01(model *Model) {
	// Retain model.Palette (commandpalette.State) and model.Receipt (*ui.Signal[string]) on the owning host.
	items := []commandpalette.Item{
		{ID: "new-note", Label: "Create note", Group: "Suggestions", Icon: icons.Plus(), Shortcut: []string{"N"}},
		{ID: "new-folder", Label: "Create folder", Group: "Suggestions", Icon: icons.FolderPlus(), Shortcut: []string{"P"}},
		{ID: "search", Label: "Search workspace", Group: "Suggestions", Icon: icons.Search(), Shortcut: []string{"/"}},
		{ID: "switch", Label: "Switch workspace…", Group: "Suggestions", Icon: icons.ArrowLeftRight()},
		{ID: "theme", Label: "Change appearance", Group: "Suggestions", Icon: icons.Sun(), Shortcut: []string{"Ctrl", "⇧", "L"}},
		{ID: "outline", Label: "Outline the handbook", Group: "Recent documents", Icon: icons.CircleDot(), IconColor: &style.Palette.Success, Meta: "DOC-109"},
		{ID: "review", Label: "Review release notes", Group: "Recent documents", Icon: icons.Circle(), Meta: "DOC-118"},
		{ID: "release", Label: "Release checklist", Group: "Recent documents", Icon: icons.CircleDot(), IconColor: &style.Palette.Warning, Meta: "REL-103"},
		{ID: "home", Label: "Go to Home", Group: "Navigation", Icon: icons.House(), Shortcut: []string{"G", "H"}},
		{ID: "inbox", Label: "Go to Inbox", Group: "Navigation", Icon: icons.Inbox(), Shortcut: []string{"G", "I"}},
		{ID: "notes", Label: "Go to Notes", Group: "Navigation", Icon: icons.FileText(), Shortcut: []string{"G", "N"}},
		{ID: "projects", Label: "Go to Projects", Group: "Navigation", Icon: icons.Folder(), Shortcut: []string{"G", "P"}},
		{ID: "calendar", Label: "Go to Calendar", Group: "Navigation", Icon: icons.Calendar(), Shortcut: []string{"G", "C"}},
		{ID: "timeline", Label: "Go to Timeline", Group: "Navigation", Icon: icons.List()},
		{ID: "people", Label: "Go to People", Group: "Navigation", Icon: icons.Users()},
	}
	open := func() {
		model.Palette.Query.Set("")
		model.Palette.Open.Set(true)
	}
	ui.Column().Style(style.Gap(12)).Children(func() {
		button.Button("Search or jump to…", button.Options{
			Style: button.Style{Variant: button.Neutral},
		}).OnClick(open)
		ui.Show(func() bool { return model.Receipt.Get() != "" }, func() {
			ui.Text(model.Receipt).Role(ui.RoleStatus)
		})
	})
	ui.Shortcut(ui.Cmd, ui.KeyK, open)
	if ui.Ctrl != ui.Cmd {
		ui.Shortcut(ui.Ctrl, ui.KeyK, open)
	}
	commandpalette.Palette(&model.Palette, items, commandpalette.Options{
		OnChoose: func(id string) {
			// Replace this receipt with the host's command dispatch.
			for _, item := range items {
				if item.ID == id {
					model.Receipt.Set("Selected: " + item.Label)
					return
				}
			}
		},
		OnSearch: func(query string) {
			model.Receipt.Set("Workspace search requested: " + query)
		},
	})
}
