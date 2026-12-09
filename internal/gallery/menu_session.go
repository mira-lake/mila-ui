package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type sessionMenuSpec struct {
	entry        menu.Entry
	section      int
	confirm      string
	holdDuration time.Duration
}

func sessionMenuSpecs(d *menuDemo, language string) []sessionMenuSpec {
	specs := []sessionMenuSpec{}
	add := func(id, key, prefix string, icon, sourceIcon *ui.SVG, section int) {
		specs = append(specs, sessionMenuSpec{entry: menu.Entry{ID: id, Label: menuCopy(language, key), Prefix: prefix, Icon: icon, TrailingIcon: sourceIcon}, section: section})
	}
	hostBadge := icons.AppWindow()
	cliBadge := brands.OpenAI()
	add("label", "SessionLabel", "/tag", icons.Smile(), hostBadge, 0)
	add("pin", "Pin", "/pin", icons.Pin(), hostBadge, 0)
	add("rename", "Rename", "/rename", icons.Pencil(), cliBadge, 0)
	add("move", "Move", "/move", icons.Folder(), hostBadge, 0)
	add("cwd", "Cwd", "/cd", icons.FolderOpen(), cliBadge, 1)
	add("add-dir", "AddDir", "--add-dir", icons.Folder(), cliBadge, 1)
	add("fork", "Fork", "/fork", icons.GitBranch(), cliBadge, 1)
	add("config", "Config", "--config", icons.SlidersHorizontal(), cliBadge, 1)
	add("queue", "Queue", "codex queue", icons.ListOrdered(), cliBadge, 1)
	add("export", "Export", "/export", icons.Download(), cliBadge, 1)
	add("resume", "Resume", "/resume", icons.RotateCcw(), cliBadge, 2)
	add("quit", "Quit", "/quit", icons.Square(), cliBadge, 2)
	add("archive", "Archive", "/archive", icons.Archive(), cliBadge, 2)
	add("delete", "Delete", "/delete", icons.Trash2(), cliBadge, 2)
	add("details", "Details", "/info", icons.Info(), hostBadge, 3)
	for i := range specs {
		e := &specs[i].entry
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

func sessionCommandSpecs(d *menuDemo, language string) []sessionMenuSpec {
	specs := sessionMenuSpecs(d, language)
	for i := range specs {
		if specs[i].entry.ID == "delete" {
			specs[i].entry.Label = menuCopy(language, "HoldDelete")
			specs[i].confirm = ""
			specs[i].holdDuration = 600 * time.Millisecond
		}
	}
	return specs
}

func renderSessionMenu(c *ui.Context, d *menuDemo) {
	specs := sessionCommandSpecs(d, c.Locale())
	actions := make([]menu.ActionItem, 0, len(specs))
	invoke := func(id string) {
		for _, x := range specs {
			if x.entry.ID == id {
				d.Last = x.entry.Label
				if id == "delete" {
					d.Last = menuCopy(c.Locale(), "Delete")
				}
			}
		}
	}
	groups := []menu.MenuGroup{{ID: "bindings"}}
	for _, x := range specs {
		e := x.entry
		actions = append(actions, menu.ActionItem{ID: e.ID, Label: e.Label, Command: e.Prefix, Section: x.section, Danger: e.Danger, HoldDuration: x.holdDuration, Shortcut: e.Shortcut, TrailingIcon: e.TrailingIcon, LeadingIcon: e.Icon, OnInvoke: func(objectID string) {
			if objectID == "example-session" {
				invoke(e.ID)
			}
		}})
		groups[0].Items = append(groups[0].Items, e)
	}
	menuBindHints(c, groups, invoke)
	ui.Row(c).FillWidth().MinWidth(0).MinHeight(48).AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Box(c).Size(36, 36).Shrink(0).Radius(theme.TokensOf(c).Radius.Card).Background(c.Theme().TextMuted.Alpha(.1)).Center().Children(func() {
			ui.Icon(c, brands.OpenAI()).Size(20, 20).TextColor(c.Theme().TextMuted).AccessHidden(true)
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, menuCopy(c.Locale(), "SessionTitle")).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600).SingleLine().MinWidth(0)
			ui.Text(c, menuCopy(c.Locale(), "SessionDetail")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).SingleLine().MinWidth(0)
		})
		var maxH float32
		if _, winH := c.Size(); winH > 0 && winH <= 960 {
			maxH = max(float32(240), winH-380)
		}
		menu.ActionMenu(c, &d.Object, menu.ActionMenuOptions{
			ObjectID:         "example-session",
			Title:            menuCopy(c.Locale(), "SessionTitle"),
			Detail:           menuCopy(c.Locale(), "SessionDetail"),
			HeaderIcon:       brands.OpenAI(),
			TriggerLabel:     menuCopy(c.Locale(), "SessionTrigger"),
			MaxHeight:        maxH,
			TrailingIconMode: menuTrailingIconModeValue(d.TrailingMode),
			Actions:          actions,
		}, ui.Element{})
	})
}
func sessionMenuCode(language string, d *menuDemo) string {
	var b strings.Builder
	b.WriteString("// Retain model.Menu (menu.ActionMenuState) per original object/window.\n// requestOriginal receives the original object ID and action ID.\nc.Key(originalObjectID)\nactions := []menu.ActionItem{\n")
	for _, x := range sessionCommandSpecs(d, language) {
		e := x.entry
		fmt.Fprintf(&b, "{ID: %q, Label: %q, Command: %q, Section: %d, Danger: %t,\n LeadingIcon: %s, Shortcut: %s, TrailingIcon: %s,\n", e.ID, e.Label, e.Prefix, x.section, e.Danger, iconSource(e.Icon), menuShortcutCode(e.Shortcut), iconSource(e.TrailingIcon))
		if x.holdDuration > 0 {
			fmt.Fprintf(&b, " HoldDuration: %d * time.Millisecond,\n", x.holdDuration/time.Millisecond)
		}
		fmt.Fprintf(&b, " OnInvoke: func(id string) { requestOriginal(id, %q) }},\n", e.ID)
	}
	b.WriteString("}\n")
	if d.ShowHints {
		b.WriteString("c.OnShortcut(0, ui.KeyF2, func() { requestOriginal(originalObjectID, \"rename\") })\nc.OnShortcut(ui.Alt, ui.KeyE, func() { requestOriginal(originalObjectID, \"export\") })\n")
	}
	trailingLine := ""
	if mode := menuTrailingIconModeValue(d.TrailingMode); mode != menu.TrailingIconWatermark {
		trailingLine = fmt.Sprintf("\n        TrailingIconMode: %s,", menuTrailingIconModeGoName(d.TrailingMode))
	}
	fmt.Fprintf(&b, "ui.Row(c).FillWidth().MinWidth(0).MinHeight(48).AlignItems(ui.Center).Gap(12).Children(func() {\n    ui.Box(c).Size(36, 36).Shrink(0).Radius(theme.TokensOf(c).Radius.Card).Background(c.Theme().TextMuted.Alpha(.1)).Center().Children(func() {\n        ui.Icon(c, brands.OpenAI()).Size(20, 20).TextColor(c.Theme().TextMuted).AccessHidden(true)\n    })\n    ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {\n        ui.Text(c, %q).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600).SingleLine().MinWidth(0)\n        ui.Text(c, %q).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).SingleLine().MinWidth(0)\n    })\n    menu.ActionMenu(c, &model.Menu, menu.ActionMenuOptions{\n        ObjectID: originalObjectID, Title: %q, Detail: %q, HeaderIcon: brands.OpenAI(),\n        TriggerLabel: %q,%s Actions: actions,\n    }, ui.Element{})\n})", menuCopy(language, "SessionTitle"), menuCopy(language, "SessionDetail"), menuCopy(language, "SessionTitle"), menuCopy(language, "SessionDetail"), menuCopy(language, "SessionTrigger"), trailingLine)
	return b.String()
}
