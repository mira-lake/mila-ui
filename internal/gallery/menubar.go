package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	uimenu "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func menuBarDemoMenus(language string, index int, d *menuDemo) []menubar.MenuBarMenu {
	label := func(key string) string { return menuCopy(language, key) }
	entry := func(id, key string) uimenu.Entry { return uimenu.Entry{ID: id, Label: label(key)} }
	file := []uimenu.Entry{entry("new", "BarNew"), entry("open", "BarOpen"), entry("save", "BarSave")}
	edit := []uimenu.Entry{entry("rename", "Rename"), entry("export", "BarExport")}
	edit[0].Shortcut = menuShortcut("F2", 0, ui.KeyF2)
	edit[1].Shortcut = menuShortcut("Alt+E", ui.Alt, ui.KeyE)
	more := []uimenu.Entry{entry("settings", "Settings"), entry("help", "BarHelp")}
	menus := []menubar.MenuBarMenu{
		{ID: "file", Label: label("BarFile"), Groups: []uimenu.MenuGroup{{ID: "file-actions", Items: file}}},
		{ID: "edit", Label: label("BarEdit"), Groups: []uimenu.MenuGroup{{ID: "edit-actions", Items: edit}}},
		{ID: "more", Label: label("BarMore"), Groups: []uimenu.MenuGroup{{ID: "more-actions", Items: more}}},
	}
	switch index {
	case 12:
		find := entry("find", "BarFind")
		scope := entry("scope", "BarFindIn")
		scope.Children = []uimenu.MenuGroup{{ID: "scope-options", Items: []uimenu.Entry{entry("current", "BarCurrent"), entry("workspace", "BarWorkspace")}}}
		find.Children = []uimenu.MenuGroup{{ID: "find-actions", Items: []uimenu.Entry{entry("next", "BarNext"), entry("previous", "BarPrevious"), scope}}}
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
		menus[2].Groups = append(menus[2].Groups, uimenu.MenuGroup{ID: "lifecycle", Items: []uimenu.Entry{del}})
	case 14:
		check := entry("timestamps", "Timestamps")
		check.Checked = d.Checked
		check.KeepOpen = true
		blocked := entry("unavailable", "Unavailable")
		blocked.Disabled = true
		blocked.Description = label("UnavailableReason")
		menus[1] = menubar.MenuBarMenu{ID: "view", Label: label("BarView"), Groups: []uimenu.MenuGroup{{ID: "view-actions", Items: []uimenu.Entry{check, blocked}}}}
		menus = append(menus, menubar.MenuBarMenu{ID: "sync", Label: label("BarSync"), Disabled: true})
	}
	return menus
}

func renderMenuBar(index int, d *menuDemo) {
	c := ui.Current()
	menus := menuBarDemoMenus(c.Locale(), index, d)
	invoke := func(id string) {
		for _, m := range menus {
			if label := menuIntentLabel(m.Groups, id); label != "" {
				d.Last.Set(label)
				return
			}
		}
	}
	bar := menubar.MenuBar(d.BarOpen, menus, menubar.Options{Label: prop.Str(menuCopy(c.Locale(), "BarLabel")), Width: 224, OnAction: invoke}).Disabled(d.Disabled.Get)
	for _, m := range menus {
		if !m.Disabled {
			menuBindHints(bar, m.Groups, d, invoke)
		}
	}
}

func buildMenuBarCode(language string, index int, d *menuDemo) string {
	var b strings.Builder
	b.WriteString("// Initialize model.BarOpen with ui.NewSignal(\"\") and model.Checked with ui.NewSignal(false).\nmenus := []menubar.MenuBarMenu{\n")
	menus := menuBarDemoMenus(language, index, d)
	for _, m := range menus {
		fmt.Fprintf(&b, "{ID: %q, Label: %q, Icon: %s, Disabled: %t, Groups: ", m.ID, m.Label, iconSource(m.Icon), m.Disabled)
		menuGroupsCode(&b, m.Groups)
		b.WriteString("},\n")
	}
	b.WriteString("}\n")
	if index != 14 {
		b.WriteString("bar := ")
	}
	fmt.Fprintf(&b, "menubar.MenuBar(model.BarOpen, menus, menubar.Options{\n Label: prop.Str(%q), Width: 224, OnAction: requestedAction,\n}).Disabled(%t)", menuCopy(language, "BarLabel"), d.Disabled.Get())
	if index != 14 {
		fmt.Fprintf(&b, "\nif !%t {\n bar.OnShortcut(0, ui.KeyF2, func() { requestedAction(\"rename\") })\n bar.OnShortcut(ui.Alt, ui.KeyE, func() { requestedAction(\"export\") })\n}", d.Disabled.Get())
	}
	return b.String()
}
