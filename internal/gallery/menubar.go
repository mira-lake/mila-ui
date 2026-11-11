package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

func menuBarDemoMenus(c *ui.Context, index int, d *menuDemo) []mila.MenuBarMenu {
	label := func(key string) string { return menuCopy(c.Locale(), key) }
	entry := func(id, key string) mila.MenuEntry { return mila.MenuEntry{ID: id, Label: label(key)} }
	file := []mila.MenuEntry{entry("new", "BarNew"), entry("open", "BarOpen"), entry("save", "BarSave")}
	edit := []mila.MenuEntry{entry("rename", "Rename"), entry("export", "BarExport")}
	edit[0].Shortcut = menuShortcut("F2", 0, ui.KeyF2)
	edit[1].Shortcut = menuShortcut("Alt+E", ui.Alt, ui.KeyE)
	more := []mila.MenuEntry{entry("settings", "Settings"), entry("help", "BarHelp")}
	menus := []mila.MenuBarMenu{
		{ID: "file", Label: label("BarFile"), Groups: []mila.MenuGroup{{ID: "file-actions", Items: file}}},
		{ID: "edit", Label: label("BarEdit"), Groups: []mila.MenuGroup{{ID: "edit-actions", Items: edit}}},
		{ID: "more", Label: label("BarMore"), Groups: []mila.MenuGroup{{ID: "more-actions", Items: more}}},
	}
	switch index {
	case 12:
		find := entry("find", "BarFind")
		scope := entry("scope", "BarFindIn")
		scope.Children = []mila.MenuGroup{{ID: "scope-options", Items: []mila.MenuEntry{entry("current", "BarCurrent"), entry("workspace", "BarWorkspace")}}}
		find.Children = []mila.MenuGroup{{ID: "find-actions", Items: []mila.MenuEntry{entry("next", "BarNext"), entry("previous", "BarPrevious"), scope}}}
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
		menus[2].Groups = append(menus[2].Groups, mila.MenuGroup{ID: "lifecycle", Items: []mila.MenuEntry{del}})
	case 14:
		check := entry("timestamps", "Timestamps")
		check.Checked = &d.Checked
		check.KeepOpen = true
		blocked := entry("unavailable", "Unavailable")
		blocked.Disabled = true
		blocked.Description = label("UnavailableReason")
		menus[1] = mila.MenuBarMenu{ID: "view", Label: label("BarView"), Groups: []mila.MenuGroup{{ID: "view-actions", Items: []mila.MenuEntry{check, blocked}}}}
		menus = append(menus, mila.MenuBarMenu{ID: "sync", Label: label("BarSync"), Disabled: true})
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
	mila.MenuBar(c, &d.BarOpen, menus, mila.MenuBarOptions{Label: menuCopy(c.Locale(), "BarLabel"), Disabled: d.Disabled, Width: 224, OnAction: invoke})
}

func buildMenuBarCode(c *ui.Context, index int, d *menuDemo) string {
	var b strings.Builder
	b.WriteString("// Retain model.BarOpen (string) and model.Checked (bool) per window.\n// requestedAction handles intent; the host owns execution.\nc.Key(\"application-menu\")\nmenus := []mila.MenuBarMenu{\n")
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
	fmt.Fprintf(&b, "mila.MenuBar(c, &model.BarOpen, menus, mila.MenuBarOptions{\n Label: %q, Disabled: %t, Width: 224, OnAction: requestedAction,\n})", menuCopy(c.Locale(), "BarLabel"), d.Disabled)
	return b.String()
}
