package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	uimenu "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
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
	menus := func() []menubar.MenuBarMenu { return menuBarDemoMenus(c.Locale(), index, d) }
	invoke := func(id string) {
		for _, m := range menus() {
			if label := menuIntentLabel(m.Groups, id); label != "" {
				d.Last.Set(label)
				return
			}
		}
	}
	bar := menubar.MenuBar(d.BarOpen, menus, menubar.Options{Label: liveText(menuCopy, "BarLabel"), Width: 224, OnAction: invoke}).Disabled(d.Disabled.Get)
	for _, m := range menuBarDemoMenus("en", index, d) {
		if !m.Disabled {
			menuBindHints(bar, m.Groups, d, invoke)
		}
	}
}
