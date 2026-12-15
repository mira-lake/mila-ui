package gallery

import (
	"fmt"
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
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
		if e.ID == "rename" && d.ShowHints.Get() {
			e.Shortcut = menuShortcut("F2", 0, ui.KeyF2)
		}
		if e.ID == "export" && d.ShowHints.Get() {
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

func memoMenuActions(fn func() []menu.ActionItem) (get, peek func() []menu.ActionItem) {
	var cur []menu.ActionItem
	ver := memoVersion(func() bool {
		cur = fn()
		return true
	})
	return func() []menu.ActionItem { ver.Get(); return cur },
		func() []menu.ActionItem { ver.Peek(); return cur }
}

func bindSessionHints(owner ui.Element, peekActions func() []menu.ActionItem, objectID string) {
	owner.OnKey(func(k ui.KeyEvent) bool {
		for _, a := range peekActions() {
			if hint := a.Shortcut; hint != nil && !a.Disabled && a.OnInvoke != nil && k.Key == hint.Key && k.Mods == hint.Modifiers {
				a.OnInvoke(objectID)
				return true
			}
		}
		return false
	})
}

func renderSessionMenu(d *menuDemo) {
	c := ui.Current()
	language := c.Locale()
	const objectID = "example-session"
	getActions, peekActions := memoMenuActions(func() []menu.ActionItem {
		specs := sessionCommandSpecs(d, language)
		result := make([]menu.ActionItem, 0, len(specs))
		for _, x := range specs {
			e := x.entry
			result = append(result, menu.ActionItem{ID: e.ID, Label: e.Label, Command: e.Prefix, Section: x.section, Danger: e.Danger, HoldDuration: x.holdDuration, Shortcut: e.Shortcut, TrailingIcon: e.TrailingIcon, Icon: e.Icon, OnInvoke: func(originalID string) {
				if originalID != objectID {
					return
				}
				if e.ID == "delete" {
					d.Last.Set(menuCopy(language, "Delete"))
				} else {
					d.Last.Set(e.Label)
				}
			}})
		}
		return result
	})
	size := c.Size()
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(48), s.Align(s.Center), s.Gap(12))
	bindSessionHints(row, peekActions, objectID)
	row.Children(func() {
		ui.Box().Style(s.Size(36), s.NoShrink(true), theme.Style(func(tok *theme.Tokens) s.Attr { return s.Radius(tok.Radius.Card) }), s.Background(s.Palette.TextMuted.Alpha(.1)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Icon(brands.OpenAI()).Style(s.Size(20), s.TextColor(s.Palette.TextMuted)).AccessHidden(true)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(menuCopy(language, "SessionTitle")).Style(paintutil.BodySize(theme.TokensOf()), s.FontWeight(600), s.SingleLine(true), s.MinWidth(0))
			ui.Text(menuCopy(language, "SessionDetail")).Style(paintutil.CaptionSize(theme.TokensOf()), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.MinWidth(0))
		})
		ui.DynamicOn(func() uint64 {
			var maxH float32
			if winH := size.Get().Height; winH > 0 && winH <= 960 {
				maxH = max(240, winH-380)
			}
			mode := menuTrailingIconModeValue(d.TrailingMode.Get())
			return (uint64(math.Float32bits(maxH)) << 8) | uint64(mode)
		}, func(packed uint64) {
			maxH := math.Float32frombits(uint32(packed >> 8))
			mode := menu.TrailingIconMode(packed & 0xff)
			menu.ActionMenu(&d.Object, menu.ActionMenuOptions{
				ObjectID:         prop.Str(objectID),
				Title:            prop.Str(menuCopy(language, "SessionTitle")),
				Detail:           prop.Str(menuCopy(language, "SessionDetail")),
				HeaderIcon:       brands.OpenAI,
				TriggerLabel:     prop.Str(menuCopy(language, "SessionTrigger")),
				MaxHeight:        maxH,
				TrailingIconMode: mode,
				Actions:          getActions,
			}, ui.Element{})
		})
	})
}

func sessionMenuCode(language string, d *menuDemo) string {
	var b strings.Builder
	b.WriteString("// Retain model.Menu (menu.ActionMenuState) per original object/window.\n// requestOriginal receives the original object ID and action ID.\nactions := []menu.ActionItem{\n")
	for _, x := range sessionCommandSpecs(d, language) {
		e := x.entry
		fmt.Fprintf(&b, "{ID: %q, Label: %q, Command: %q, Section: %d, Danger: %t,\n Icon: %s, Shortcut: %s, TrailingIcon: %s,\n", e.ID, e.Label, e.Prefix, x.section, e.Danger, iconSource(e.Icon), menuShortcutCode(e.Shortcut), iconSource(e.TrailingIcon))
		if x.holdDuration > 0 {
			fmt.Fprintf(&b, " HoldDuration: %d * time.Millisecond,\n", x.holdDuration/time.Millisecond)
		}
		fmt.Fprintf(&b, " OnInvoke: func(id string) { requestOriginal(id, %q) }},\n", e.ID)
	}
	b.WriteString("}\nrow := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(48), style.Align(style.Center), style.Gap(12))\n")
	if d.ShowHints.Get() {
		b.WriteString("row.OnShortcut(0, ui.KeyF2, func() { requestOriginal(originalObjectID, \"rename\") })\nrow.OnShortcut(ui.Alt, ui.KeyE, func() { requestOriginal(originalObjectID, \"export\") })\n")
	}
	trailingLine := ""
	if mode := menuTrailingIconModeValue(d.TrailingMode.Get()); mode != menu.TrailingIconWatermark {
		trailingLine = fmt.Sprintf("\n        TrailingIconMode: %s,", menuTrailingIconModeGoName(d.TrailingMode.Get()))
	}
	fmt.Fprintf(&b, `row.Children(func() {
    ui.Box().Style(style.Size(36), style.NoShrink(true),
        theme.Style(func(tok *theme.Tokens) style.Attr { return style.Radius(tok.Radius.Card) }),
        style.Background(style.Palette.TextMuted.Alpha(.1)), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
        ui.Icon(brands.OpenAI()).Style(style.Size(20), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
    })
    ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
        ui.Text(%q).Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.FontSize(tok.Typography.Body) }), style.FontWeight(600), style.SingleLine(true), style.MinWidth(0))
        ui.Text(%q).Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.FontSize(tok.Typography.Caption) }), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.MinWidth(0))
    })
    menu.ActionMenu(&model.Menu, menu.ActionMenuOptions{
        ObjectID: prop.Str(originalObjectID), Title: prop.Str(%q), Detail: prop.Str(%q), HeaderIcon: brands.OpenAI,
        TriggerLabel: prop.Str(%q),%s Actions: func() []menu.ActionItem { return actions },
    }, ui.Element{})
})`, menuCopy(language, "SessionTitle"), menuCopy(language, "SessionDetail"), menuCopy(language, "SessionTitle"), menuCopy(language, "SessionDetail"), menuCopy(language, "SessionTrigger"), trailingLine)
	return b.String()
}
