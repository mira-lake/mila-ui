package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/icons"
	uimenu "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
)

func menuBarDemoMenus(c *ui.Context, index int, d *menuDemo) []menubar.MenuBarMenu {
	label := func(key string) string { return menuCopy(c.Locale(), key) }
	entry := func(id, key string) uimenu.MenuEntry { return uimenu.MenuEntry{ID: id, Label: label(key)} }
	file := []uimenu.MenuEntry{entry("new", "BarNew"), entry("open", "BarOpen"), entry("save", "BarSave")}
	edit := []uimenu.MenuEntry{entry("rename", "Rename"), entry("export", "BarExport")}
	edit[0].Shortcut = menuShortcut("F2", 0, ui.KeyF2)
	edit[1].Shortcut = menuShortcut("Alt+E", ui.Alt, ui.KeyE)
	more := []uimenu.MenuEntry{entry("settings", "Settings"), entry("help", "BarHelp")}
	menus := []menubar.MenuBarMenu{
		{ID: "file", Label: label("BarFile"), Groups: []uimenu.MenuGroup{{ID: "file-actions", Items: file}}},
		{ID: "edit", Label: label("BarEdit"), Groups: []uimenu.MenuGroup{{ID: "edit-actions", Items: edit}}},
		{ID: "more", Label: label("BarMore"), Groups: []uimenu.MenuGroup{{ID: "more-actions", Items: more}}},
	}
	switch index {
	case 12:
		find := entry("find", "BarFind")
		scope := entry("scope", "BarFindIn")
		scope.Children = []uimenu.MenuGroup{{ID: "scope-options", Items: []uimenu.MenuEntry{entry("current", "BarCurrent"), entry("workspace", "BarWorkspace")}}}
		find.Children = []uimenu.MenuGroup{{ID: "find-actions", Items: []uimenu.MenuEntry{entry("next", "BarNext"), entry("previous", "BarPrevious"), scope}}}
		menus[1].Groups[0].Items = append(edit, find)
	case 13:
		menus[0].Icon = icons.FolderOpen()
		menus[2].Icon = icons.Settings()
		file[0].Icon = icons.Plus()
		file[1].Icon = icons.FolderOpen()
		file[2].Icon = icons.Save()
		more[0].Icon = icons.Settings()
		more[1].Icon = icons.Info()
		del := entry("delete", "BarDelete")
		del.Icon = icons.Trash2()
		del.Danger = true
		menus[2].Groups = append(menus[2].Groups, uimenu.MenuGroup{ID: "lifecycle", Items: []uimenu.MenuEntry{del}})
	case 14:
		check := entry("timestamps", "Timestamps")
		check.Checked = &d.Checked
		check.KeepOpen = true
		blocked := entry("unavailable", "Unavailable")
		blocked.Disabled = true
		blocked.Description = label("UnavailableReason")
		menus[1] = menubar.MenuBarMenu{ID: "view", Label: label("BarView"), Groups: []uimenu.MenuGroup{{ID: "view-actions", Items: []uimenu.MenuEntry{check, blocked}}}}
		menus = append(menus, menubar.MenuBarMenu{ID: "sync", Label: label("BarSync"), Disabled: true})
	}
	return menus
}

func renderMenuBar(c *ui.Context, index int, d *menuDemo) {
	menus := menuBarDemoMenus(c, index, d)
	invoke := func(id string) {
		for _, m := range menus {
			if label := menuIntentLabel(m.Groups, id); label != "" {
				d.Last = label
				return
			}
		}
	}
	if !d.Disabled {
		for _, menu := range menus {
			if !menu.Disabled {
				menuBindHints(c, menu.Groups, invoke)
			}
		}
	}
	menubar.MenuBar(c, &d.BarOpen, menus, menubar.MenuBarOptions{Label: menuCopy(c.Locale(), "BarLabel"), Disabled: d.Disabled, Width: 224, OnAction: invoke})
}

func buildMenuBarCode(c *ui.Context, index int, d *menuDemo) string {
	var b strings.Builder
	b.WriteString("// Retain model.BarOpen (string) and model.Checked (bool) per window.\n// requestedAction handles intent; the host owns execution.\nc.Key(\"application-menu\")\nmenus := []menubar.MenuBarMenu{\n")
	menus := menuBarDemoMenus(c, index, d)
	for _, m := range menus {
		fmt.Fprintf(&b, "{ID: %q, Label: %q, Icon: %s, Disabled: %t, Groups: ", m.ID, m.Label, menuIconCode(m.Icon), m.Disabled)
		menuGroupsCode(&b, m.Groups)
		b.WriteString("},\n")
	}
	b.WriteString("}\n")
	if index != 14 {
		fmt.Fprintf(&b, "if !%t {\n c.OnShortcut(0, ui.KeyF2, func() { requestedAction(\"rename\") })\n c.OnShortcut(ui.Alt, ui.KeyE, func() { requestedAction(\"export\") })\n}\n", d.Disabled)
	}
	fmt.Fprintf(&b, "menubar.MenuBar(c, &model.BarOpen, menus, menubar.MenuBarOptions{\n Label: %q, Disabled: %t, Width: 224, OnAction: requestedAction,\n})", menuCopy(c.Locale(), "BarLabel"), d.Disabled)
	return b.String()
}
