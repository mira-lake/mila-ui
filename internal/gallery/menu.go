package gallery

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var menuIDs = []string{"menu-basic", "menu-grouped", "menu-hover", "menu-placement", "menu-style", "menu-scroll", "menu-decoration", "menu-submenu", "menu-session", "menu-context", "menu-session-context", "menubar-basic", "menubar-submenu", "menubar-icons", "menubar-checks"}
var menuPlacements = []string{"below-start", "below-end", "above-start", "above-end", "after", "before"}

func menuIndex(id string) int { return slices.Index(menuIDs, id) }

type menuDemo struct {
	code                                             exampleCodeCache[menuCodeKey]
	Open, Disabled, Checked, Custom, Tall, ShowHints bool
	Placement, Last, BarOpen                         string
	Object                                           menu.ActionMenuState
	Rows                                             [2]menu.ActionMenuState
	Current                                          string
}
type menuFamily struct {
	Forms, Previews [15]menuDemo
	Modules         [15]*menuDemo
}

func newMenuDemo() menuDemo {
	return menuDemo{Placement: "below-start", Custom: true, ShowHints: true, Current: "design"}
}

func newMenuFamily() menuFamily {
	var f menuFamily
	for i := range f.Forms {
		f.Forms[i] = newMenuDemo()
		f.Previews[i] = f.Forms[i]
	}
	return f
}
func menuCopy(language, key string) string { return galleryText(language, "menu"+key) }
func menuShortcut(hint string, mods ui.Modifiers, key ui.Key) *menu.MenuShortcut {
	return &menu.MenuShortcut{Hint: hint, Modifiers: mods, Key: key}
}
func menuDemoGroups(c *ui.Context, index int, d *menuDemo) []menu.MenuGroup {
	language := c.Locale()
	entry := func(id, key string, icon *ui.SVG) menu.MenuEntry {
		return menu.MenuEntry{ID: id, Label: menuCopy(language, key), Icon: icon}
	}
	basic := []menu.MenuEntry{entry("new", "New", icons.Plus()), entry("rename", "Rename", icons.Pencil()), entry("export", "Export", icons.Download())}
	switch index {
	case 1:
		check := entry("timestamps", "Timestamps", nil)
		check.Checked = &d.Checked
		check.KeepOpen = true
		del := entry("delete", "Delete", icons.Trash2())
		del.Danger = true
		return []menu.MenuGroup{{ID: "edit", Label: menuCopy(language, "GroupEdit"), Items: basic[:2]}, {ID: "view", Label: menuCopy(language, "GroupView"), Items: []menu.MenuEntry{check}}, {ID: "lifecycle", Items: []menu.MenuEntry{del}}}
	case 4:
		setting := entry("settings", "Settings", icons.Settings())
		if d.Custom {
			setting.Highlight = &menu.MenuHighlight{Background: c.Theme().Accent.Alpha(.2), Text: c.Theme().Text}
		}
		del := entry("delete", "Delete", icons.Trash2())
		del.Danger = true
		return []menu.MenuGroup{{ID: "profile", Items: []menu.MenuEntry{entry("details", "Details", icons.Info()), setting}}, {ID: "lifecycle", Items: []menu.MenuEntry{del}}}
	case 5:
		items := make([]menu.MenuEntry, 24)
		for i := range items {
			items[i] = menu.MenuEntry{ID: fmt.Sprintf("candidate-%02d", i+1), Label: galleryText(language, "menuCandidate", map[string]any{"number": i + 1})}
		}
		return []menu.MenuGroup{{ID: "candidates", Items: items}}
	case 6:
		basic[1].Prefix = "/rename"
		basic[1].Shortcut = menuShortcut("F2", 0, ui.KeyF2)
		basic[2].Prefix = "/export"
		basic[2].Shortcut = menuShortcut("Alt+E", ui.Alt, ui.KeyE)
		for i := range basic {
			basic[i].TrailingIcon = brands.OpenAI()
		}
		return []menu.MenuGroup{{ID: "actions", Items: basic}}
	case 7:
		move := entry("move", "Move", icons.Folder())
		more := entry("more", "MoreProjects", icons.FolderOpen())
		more.Children = []menu.MenuGroup{{ID: "other", Items: []menu.MenuEntry{{ID: "sandbox", Label: "Sandbox"}, {ID: "archive", Label: "Archive"}}}}
		move.Children = []menu.MenuGroup{{ID: "projects", Label: menuCopy(language, "Projects"), Items: []menu.MenuEntry{{ID: "ui", Label: "Mila UI"}, {ID: "code", Label: "Editor"}, more}}}
		return []menu.MenuGroup{{ID: "actions", Items: []menu.MenuEntry{basic[1], move, basic[2]}}}
	default:
		blocked := entry("unavailable", "Unavailable", icons.Lock())
		blocked.Disabled = true
		blocked.Description = menuCopy(language, "UnavailableReason")
		return []menu.MenuGroup{{ID: "actions", Items: append(basic, blocked)}}
	}
}
func menuDemoOptions(c *ui.Context, index int, d *menuDemo) menu.MenuOptions {
	o := menu.MenuOptions{Label: menuCopy(c.Locale(), "Trigger"), Hover: index == 2, Trigger: button.ButtonOptions{Style: button.ButtonStyle{Disabled: d.Disabled}}}
	if index == 3 {
		o.Placement = menu.MenuPlacement(max(0, slices.Index(menuPlacements, d.Placement)))
	}
	if index == 5 {
		o.MaxHeight = 224
		if d.Tall {
			o.MaxHeight = 320
		}
	}
	if index == 7 {
		o.Width = 224
	}
	return o
}
func menuBindHints(c *ui.Context, entries []menu.MenuGroup, invoke func(string)) {
	for _, group := range entries {
		for _, item := range group.Items {
			if item.Shortcut != nil && !item.Disabled {
				c.OnShortcut(item.Shortcut.Modifiers, item.Shortcut.Key, func() { invoke(item.ID) })
			}
		}
	}
}
func renderMenu(c *ui.Context, index int, d *menuDemo) {
	if index >= 11 {
		renderMenuBar(c, index, d)
		return
	}
	if index == 9 {
		renderContextMenu(c, d)
		return
	}
	if index == 10 {
		renderSessionContextMenu(c, d)
		return
	}
	if index == 8 {
		renderSessionMenu(c, d)
		return
	}
	o := menuDemoOptions(c, index, d)
	groups := menuDemoGroups(c, index, d)
	o.OnAction = func(id string) { d.Last = menuIntentLabel(groups, id) }
	if !d.Disabled {
		menuBindHints(c, groups, o.OnAction)
	}
	if index == 3 {
		ui.Box(c).FillWidth().Height(160).Center().Children(func() {
			ui.Row(c).FillWidth().Justify(ui.Center).Children(func() { menu.DropdownMenu(c, &d.Open, groups, o) })
		})
	} else {
		menu.DropdownMenu(c, &d.Open, groups, o)
	}
}
func menuIntentLabel(groups []menu.MenuGroup, id string) string {
	for _, g := range groups {
		for _, e := range g.Items {
			if e.ID == id {
				return e.Label
			}
			if label := menuIntentLabel(e.Children, id); label != "" {
				return label
			}
		}
	}
	return ""
}

var menuIconNames = sync.OnceValue(func() map[*ui.SVG]string {
	names := make(map[*ui.SVG]string)
	for _, x := range []struct {
		name string
		get  func() *ui.SVG
	}{
		{"icons.Save()", icons.Save}, {"icons.Plus()", icons.Plus}, {"icons.Pencil()", icons.Pencil}, {"icons.Download()", icons.Download}, {"icons.Trash2()", icons.Trash2}, {"icons.Settings()", icons.Settings}, {"icons.Info()", icons.Info}, {"icons.Lock()", icons.Lock}, {"icons.Folder()", icons.Folder}, {"icons.FolderOpen()", icons.FolderOpen}, {"icons.Pin()", icons.Pin}, {"icons.Smile()", icons.Smile}, {"icons.GitBranch()", icons.GitBranch}, {"icons.SlidersHorizontal()", icons.SlidersHorizontal}, {"icons.ListOrdered()", icons.ListOrdered}, {"icons.RotateCcw()", icons.RotateCcw}, {"icons.Square()", icons.Square}, {"icons.Archive()", icons.Archive}, {"brands.OpenAI()", brands.OpenAI},
		{"icons.Paperclip()", icons.Paperclip}, {"icons.Target()", icons.Target}, {"icons.ListChecks()", icons.ListChecks}, {"icons.FileText()", icons.FileText}, {"icons.Table2()", icons.Table2}, {"icons.Presentation()", icons.Presentation}, {"icons.CodeXml()", icons.CodeXml},
	} {
		names[x.get()] = x.name
	}
	return names
})

func menuIconCode(icon *ui.SVG) string {
	if icon == nil {
		return "nil"
	}
	if name, ok := menuIconNames()[icon]; ok {
		return name
	}
	panic("unregistered menu example icon")
}
func menuShortcutCode(s *menu.MenuShortcut) string {
	if s == nil {
		return "nil"
	}
	key, mods := "ui.KeyF2", "ui.Modifiers(0)"
	if s.Key == ui.KeyE {
		key = "ui.KeyE"
	}
	if s.Modifiers == ui.Alt {
		mods = "ui.Alt"
	}
	return fmt.Sprintf("&menu.MenuShortcut{Hint: %q, Modifiers: %s, Key: %s}", s.Hint, mods, key)
}
func menuGroupsCode(b *strings.Builder, groups []menu.MenuGroup) {
	b.WriteString("[]menu.MenuGroup{\n")
	for _, g := range groups {
		fmt.Fprintf(b, "{ID: %q, Label: %q, Items: []menu.MenuEntry{\n", g.ID, g.Label)
		for _, e := range g.Items {
			fmt.Fprintf(b, "{ID: %q, Label: %q, Prefix: %q, Icon: %s, Disabled: %t, Danger: %t, Description: %q", e.ID, e.Label, e.Prefix, menuIconCode(e.Icon), e.Disabled, e.Danger, e.Description)
			if e.InlineDescription {
				b.WriteString(", InlineDescription: true")
			}
			if e.Checked != nil {
				fmt.Fprintf(b, ", Checked: &model.Checked, KeepOpen: %t", e.KeepOpen)
			}
			if e.Shortcut != nil {
				fmt.Fprintf(b, ", Shortcut: %s", menuShortcutCode(e.Shortcut))
			}
			if e.TrailingIcon != nil {
				fmt.Fprintf(b, ", TrailingIcon: %s", menuIconCode(e.TrailingIcon))
			}
			if e.Highlight != nil {
				b.WriteString(", Highlight: &menu.MenuHighlight{Background: c.Theme().Accent.Alpha(.2), Text: c.Theme().Text}")
			}
			if len(e.Children) > 0 {
				b.WriteString(", Children: ")
				menuGroupsCode(b, e.Children)
			}
			b.WriteString("},\n")
		}
		b.WriteString("}},\n")
	}
	b.WriteString("}")
}
func buildMenuCode(c *ui.Context, index int, d *menuDemo) string {
	if index >= 11 {
		return buildMenuBarCode(c, index, d)
	}
	if index == 9 {
		return contextMenuCode(c, d)
	}
	if index == 10 {
		return sessionContextMenuCode(c, d)
	}
	if index == 8 {
		return sessionMenuCode(c, d)
	}
	o := menuDemoOptions(c, index, d)
	groups := menuDemoGroups(c, index, d)
	var b strings.Builder
	b.WriteString("// Retain model.Open and model.Checked outside the view.\n// requestedAction receives the stable action ID; host owns execution.\nc.Key(\"object-actions\")\ngroups := ")
	menuGroupsCode(&b, groups)
	b.WriteString("\n")
	if index == 6 {
		b.WriteString("// Same real bindings as the displayed hints, in this owner's focus scope.\nif !")
		fmt.Fprintf(&b, "%t {\n    c.OnShortcut(0, ui.KeyF2, func() { requestedAction(\"rename\") })\n    c.OnShortcut(ui.Alt, ui.KeyE, func() { requestedAction(\"export\") })\n}\n", d.Disabled)
	}
	placement := []string{"menu.MenuBelowStart", "menu.MenuBelowEnd", "menu.MenuAboveStart", "menu.MenuAboveEnd", "menu.MenuAfter", "menu.MenuBefore"}[int(o.Placement)]
	fmt.Fprintf(&b, "menu.DropdownMenu(c, &model.Open, groups, menu.MenuOptions{\n    Label: %q, Hover: %t, Placement: %s, Width: %g, MaxHeight: %g,\n    Trigger: button.ButtonOptions{Style: button.ButtonStyle{Disabled: %t}},\n    OnAction: requestedAction,\n})", o.Label, o.Hover, placement, o.Width, o.MaxHeight, d.Disabled)
	return b.String()
}
func (s *State) menuSections(index int) []documentSection {
	d := &s.Menus.Forms[index]
	if s.Browser.ModuleStageOnly {
		slot := &s.Menus.Modules[index]
		if *slot == nil {
			value := newMenuDemo()
			*slot = &value
		}
		d = *slot
	}
	return []documentSection{{ID: "usage", Title: menuCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		var feedback func()
		if d.Last != "" {
			feedback = func() {
				ui.Text(c, galleryText(c.Locale(), "menuIntent", map[string]any{"action": d.Last})).Role(ui.RoleStatus).FontSize(theme.FontBody)
			}
		}
		s.documentExample(c, documentExampleOptions{ID: "usage", Label: menuCopy(c.Locale(), "Usage"), Code: menuCode(c, index, d), Preview: func() {
			col := ui.Column(c).MaxWidth(480).MinWidth(0)
			if index == 3 || index >= 8 {
				col.FillWidth()
			}
			col.Children(func() { renderMenu(c, index, d) })
		}, Settings: func() {
			ui.Column(c).Gap(theme.SpaceControl).Children(func() {
				ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
					if index == 8 || index == 10 {
						checkbox.Checkbox(c, &d.ShowHints, checkbox.CheckboxOptions{Label: menuCopy(c.Locale(), "ShowHints")})
					} else {
						checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: menuCopy(c.Locale(), "Disabled")})
					}
					if index == 4 {
						checkbox.Checkbox(c, &d.Custom, checkbox.CheckboxOptions{Label: menuCopy(c.Locale(), "Custom")})
					}
				})
				if index == 3 {
					choices := make([]picker.SelectOption, len(menuPlacements))
					for i, id := range menuPlacements {
						choices[i] = picker.SelectOption{ID: id, Label: menuCopy(c.Locale(), "Placement"+fmt.Sprint(i))}
					}
					ui.Box(c).Width(220).Children(func() {
						picker.Select(c, &d.Placement, choices, picker.SelectOptions{Label: menuCopy(c.Locale(), "Direction")})
					})
				}
				if index == 5 {
					checkbox.Checkbox(c, &d.Tall, checkbox.CheckboxOptions{Label: menuCopy(c.Locale(), "Taller")})
				}
			})
		}, Feedback: feedback})
	}}, {ID: "contract", Title: menuCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		key := "Contract"
		if index >= 11 {
			key = "BarContract"
		}
		if index == 2 {
			key = "HoverContract"
		}
		if index == 9 {
			key = "ContextContract"
		}
		if index == 10 {
			key = "ContextSessionContract"
		}
		if index == 8 {
			key = "SessionContract"
		}
		ui.Text(c, menuCopy(c.Locale(), key)).FontSize(theme.FontBody).LineHeight(1.7)
	}}}
}
func menuCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	group, module := "基础控件", "菜单"
	if index >= 11 {
		module = "菜单栏"
	}
	if index == 8 {
		group, module = "工作台与场景", "会话动作菜单"
	}
	doc := "menu"
	if index >= 11 {
		doc = "menubar"
	}
	return CatalogEntry{Index: 145 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: group, NavigationModule: module, Category: "输入与选择", Doc: doc, Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.menuSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.menuSections(index) }}
}
