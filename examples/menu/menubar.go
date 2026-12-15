package menuexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// MenuBar01 demonstrates a basic horizontal application menu bar with shortcuts.
//
//mila:example MenuBar-01
func MenuBar01(model *Model, onAction func(string)) {
	// Initialize model.BarOpen with ui.NewSignal("") on the owning model.
	menus := []menubar.MenuBarMenu{
		{
			ID:    "file",
			Label: "File",
			Groups: []menu.MenuGroup{{
				ID: "file-actions",
				Items: []menu.Entry{
					{ID: "new", Label: "New file"},
					{ID: "open", Label: "Open folder"},
					{ID: "save", Label: "Save"},
				},
			}},
		},
		{
			ID:    "edit",
			Label: "Edit",
			Groups: []menu.MenuGroup{{
				ID: "edit-actions",
				Items: []menu.Entry{
					{ID: "rename", Label: "Rename", Shortcut: &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2}},
					{ID: "export", Label: "Export…", Shortcut: &menu.MenuShortcut{Hint: "Alt+E", Modifiers: ui.Alt, Key: ui.KeyE}},
				},
			}},
		},
		{
			ID:    "more",
			Label: "More",
			Groups: []menu.MenuGroup{{
				ID: "more-actions",
				Items: []menu.Entry{
					{ID: "settings", Label: "Settings"},
					{ID: "help", Label: "Help"},
				},
			}},
		},
	}
	bar := menubar.MenuBar(model.BarOpen, menus, menubar.Options{
		Label:    prop.Str("Application menu bar"),
		Width:    224,
		OnAction: onAction,
	})
	bar.OnShortcut(0, ui.KeyF2, func() { onAction("rename") })
	bar.OnShortcut(ui.Alt, ui.KeyE, func() { onAction("export") })
}

// MenuBar02 demonstrates a menu bar containing nested cascading submenus.
//
//mila:example MenuBar-02
func MenuBar02(model *Model, onAction func(string)) {
	// Initialize model.BarOpen with ui.NewSignal("") on the owning model.
	menus := []menubar.MenuBarMenu{
		{
			ID:    "file",
			Label: "File",
			Groups: []menu.MenuGroup{{
				ID: "file-actions",
				Items: []menu.Entry{
					{ID: "new", Label: "New file"},
					{ID: "open", Label: "Open folder"},
					{ID: "save", Label: "Save"},
				},
			}},
		},
		{
			ID:    "edit",
			Label: "Edit",
			Groups: []menu.MenuGroup{{
				ID: "edit-actions",
				Items: []menu.Entry{
					{ID: "rename", Label: "Rename", Shortcut: &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2}},
					{ID: "export", Label: "Export…", Shortcut: &menu.MenuShortcut{Hint: "Alt+E", Modifiers: ui.Alt, Key: ui.KeyE}},
					{
						ID:    "find",
						Label: "Find",
						Children: []menu.MenuGroup{{
							ID: "find-actions",
							Items: []menu.Entry{
								{ID: "next", Label: "Find next"},
								{ID: "previous", Label: "Find previous"},
								{
									ID:    "scope",
									Label: "Find in",
									Children: []menu.MenuGroup{{
										ID: "scope-options",
										Items: []menu.Entry{
											{ID: "current", Label: "Current file"},
											{ID: "workspace", Label: "Workspace"},
										},
									}},
								},
							},
						}},
					},
				},
			}},
		},
		{
			ID:    "more",
			Label: "More",
			Groups: []menu.MenuGroup{{
				ID: "more-actions",
				Items: []menu.Entry{
					{ID: "settings", Label: "Settings"},
					{ID: "help", Label: "Help"},
				},
			}},
		},
	}
	bar := menubar.MenuBar(model.BarOpen, menus, menubar.Options{
		Label:    prop.Str("Application menu bar"),
		Width:    224,
		OnAction: onAction,
	})
	bar.OnShortcut(0, ui.KeyF2, func() { onAction("rename") })
	bar.OnShortcut(ui.Alt, ui.KeyE, func() { onAction("export") })
}

// MenuBar03 demonstrates a menu bar with trigger icons, item icons, and a danger group.
//
//mila:example MenuBar-03
func MenuBar03(model *Model, onAction func(string)) {
	// Initialize model.BarOpen with ui.NewSignal("") on the owning model.
	menus := []menubar.MenuBarMenu{
		{
			ID:    "file",
			Label: "File",
			Icon:  icons.FolderOpen(),
			Groups: []menu.MenuGroup{{
				ID: "file-actions",
				Items: []menu.Entry{
					{ID: "new", Label: "New file", Icon: icons.Plus()},
					{ID: "open", Label: "Open folder", Icon: icons.FolderOpen()},
					{ID: "save", Label: "Save", Icon: icons.Save()},
				},
			}},
		},
		{
			ID:    "edit",
			Label: "Edit",
			Groups: []menu.MenuGroup{{
				ID: "edit-actions",
				Items: []menu.Entry{
					{ID: "rename", Label: "Rename", Shortcut: &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2}},
					{ID: "export", Label: "Export…", Shortcut: &menu.MenuShortcut{Hint: "Alt+E", Modifiers: ui.Alt, Key: ui.KeyE}},
				},
			}},
		},
		{
			ID:    "more",
			Label: "More",
			Icon:  icons.Settings(),
			Groups: []menu.MenuGroup{
				{
					ID: "more-actions",
					Items: []menu.Entry{
						{ID: "settings", Label: "Settings", Icon: icons.Settings()},
						{ID: "help", Label: "Help", Icon: icons.Info()},
					},
				},
				{
					ID: "lifecycle",
					Items: []menu.Entry{
						{ID: "delete", Label: "Delete…", Icon: icons.Trash2(), Danger: true},
					},
				},
			},
		},
	}
	bar := menubar.MenuBar(model.BarOpen, menus, menubar.Options{
		Label:    prop.Str("Application menu bar"),
		Width:    224,
		OnAction: onAction,
	})
	bar.OnShortcut(0, ui.KeyF2, func() { onAction("rename") })
	bar.OnShortcut(ui.Alt, ui.KeyE, func() { onAction("export") })
}

// MenuBar04 demonstrates a stateful menu bar with a checkable item, a disabled item,
// and a disabled top-level menu.
//
//mila:example MenuBar-04
func MenuBar04(model *Model, onAction func(string)) {
	// Initialize model.BarOpen with ui.NewSignal("") and model.Checked with ui.NewSignal(false).
	menus := []menubar.MenuBarMenu{
		{
			ID:    "file",
			Label: "File",
			Groups: []menu.MenuGroup{{
				ID: "file-actions",
				Items: []menu.Entry{
					{ID: "new", Label: "New file"},
					{ID: "open", Label: "Open folder"},
					{ID: "save", Label: "Save"},
				},
			}},
		},
		{
			ID:    "view",
			Label: "View",
			Groups: []menu.MenuGroup{{
				ID: "view-actions",
				Items: []menu.Entry{
					{ID: "timestamps", Label: "Show timestamps", Checked: model.Checked, KeepOpen: true},
					{
						ID:          "unavailable",
						Label:       "Unavailable",
						Disabled:    true,
						Description: "Current object lacks permission for this action.",
					},
				},
			}},
		},
		{
			ID:    "more",
			Label: "More",
			Groups: []menu.MenuGroup{{
				ID: "more-actions",
				Items: []menu.Entry{
					{ID: "settings", Label: "Settings"},
					{ID: "help", Label: "Help"},
				},
			}},
		},
		{
			ID:       "sync",
			Label:    "Sync",
			Disabled: true,
		},
	}
	menubar.MenuBar(model.BarOpen, menus, menubar.Options{
		Label:    prop.Str("Application menu bar"),
		Width:    224,
		OnAction: onAction,
	})
}
