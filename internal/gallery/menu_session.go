package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
)

type sessionMenuSpec struct {
	entry   menu.MenuEntry
	section int
	confirm string
}

func sessionMenuSpecs(d *menuDemo, language string) []sessionMenuSpec {
	specs := []sessionMenuSpec{}
	add := func(id, key, prefix string, icon *ui.SVG, section int) {
		specs = append(specs, sessionMenuSpec{entry: menu.MenuEntry{ID: id, Label: menuCopy(language, key), Prefix: prefix, Icon: icon}, section: section})
	}
	add("label", "SessionLabel", "", icons.Smile(), 0)
	add("pin", "Pin", "", icons.Pin(), 0)
	add("rename", "Rename", "/rename", icons.Pencil(), 0)
	add("move", "Move", "", icons.Folder(), 0)
	add("cwd", "Cwd", "/cd", icons.FolderOpen(), 1)
	add("add-dir", "AddDir", "--add-dir", icons.Folder(), 1)
	add("fork", "Fork", "/fork", icons.GitBranch(), 1)
	add("config", "Config", "--config", icons.SlidersHorizontal(), 1)
	add("queue", "Queue", "codex queue", icons.ListOrdered(), 1)
	add("export", "Export", "/export", icons.Download(), 1)
	add("resume", "Resume", "/resume", icons.RotateCcw(), 2)
	add("quit", "Quit", "/quit", icons.Square(), 2)
	add("archive", "Archive", "/archive", icons.Archive(), 2)
	add("delete", "Delete", "/delete", icons.Trash2(), 2)
	add("details", "Details", "", icons.Info(), 3)
	for i := range specs {
		e := &specs[i].entry
		if e.Prefix != "" {
			e.TrailingIcon = brands.OpenAI()
		}
		if e.ID == "rename" && d.ShowHints {
			e.Shortcut = menuShortcut("F2", 0, ui.KeyF2)
		}
		if e.ID == "export" && d.ShowHints {
			e.Shortcut = menuShortcut("Alt+E", ui.Alt, ui.KeyE)
		}
		if e.ID == "delete" {
			e.Danger = true
			specs[i].confirm = menuCopy(language, "DeleteConfirm")
		}
	}
	return specs
}
func renderSessionMenu(c *ui.Context, d *menuDemo) {
	specs := sessionMenuSpecs(d, c.Locale())
	actions := make([]menu.ActionItem, 0, len(specs))
	invoke := func(id string) {
		for _, x := range specs {
			if x.entry.ID == id {
				d.Last = x.entry.Label
			}
		}
	}
	groups := []menu.MenuGroup{{ID: "bindings"}}
	for _, x := range specs {
		e := x.entry
		actions = append(actions, menu.ActionItem{ID: e.ID, Label: e.Label, Command: e.Prefix, Section: x.section, Danger: e.Danger, ConfirmLabel: x.confirm, Shortcut: e.Shortcut, TrailingIcon: e.TrailingIcon, Icon: func(c *ui.Context) { ui.Icon(c, e.Icon).Size(theme.IconDefault, theme.IconDefault) }, Invoke: func(objectID string) {
			if objectID == "example-session" {
				invoke(e.ID)
			}
		}})
		groups[0].Items = append(groups[0].Items, e)
	}
	menuBindHints(c, groups, invoke)
	ui.Row(c).AlignSelf(ui.Start).Children(func() {
		menu.ActionMenu(c, &d.Object, menu.ActionMenuOptions{ObjectID: "example-session", Title: menuCopy(c.Locale(), "SessionTitle"), HeaderIcon: brands.OpenAI(), TriggerLabel: menuCopy(c.Locale(), "SessionTrigger"), CancelLabel: menuCopy(c.Locale(), "CancelConfirm"), Actions: actions, MaxHeight: 640}, ui.Element{})
	})
}
func sessionMenuCode(c *ui.Context, d *menuDemo) string {
	var b strings.Builder
	b.WriteString("// Retain model.Menu (menu.ActionMenuState) per original object/window.\n// requestOriginal receives the original object ID and action ID.\nc.Key(originalObjectID)\nactions := []menu.ActionItem{\n")
	for _, x := range sessionMenuSpecs(d, c.Locale()) {
		e := x.entry
		fmt.Fprintf(&b, "{ID: %q, Label: %q, Command: %q, Section: %d, Danger: %t, ConfirmLabel: %q,\n Icon: func(c *ui.Context) { ui.Icon(c, %s).Size(theme.IconDefault, theme.IconDefault) },\n Shortcut: %s, TrailingIcon: %s,\n Invoke: func(id string) { requestOriginal(id, %q) }},\n", e.ID, e.Label, e.Prefix, x.section, e.Danger, x.confirm, menuIconCode(e.Icon), menuShortcutCode(e.Shortcut), menuIconCode(e.TrailingIcon), e.ID)
	}
	b.WriteString("}\n")
	if d.ShowHints {
		b.WriteString("c.OnShortcut(0, ui.KeyF2, func() { requestOriginal(originalObjectID, \"rename\") })\nc.OnShortcut(ui.Alt, ui.KeyE, func() { requestOriginal(originalObjectID, \"export\") })\n")
	}
	fmt.Fprintf(&b, "menu.ActionMenu(c, &model.Menu, menu.ActionMenuOptions{\n    ObjectID: originalObjectID, Title: %q, HeaderIcon: brands.OpenAI(),\n    TriggerLabel: %q, CancelLabel: %q, MaxHeight: 640,\n    Actions: actions,\n}, ui.Element{})", menuCopy(c.Locale(), "SessionTitle"), menuCopy(c.Locale(), "SessionTrigger"), menuCopy(c.Locale(), "CancelConfirm"))
	return b.String()
}
