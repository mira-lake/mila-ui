package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var menuIDs = []string{"menu-basic", "menu-grouped", "menu-hover", "menu-placement", "menu-style", "menu-scroll", "menu-decoration", "menu-submenu", "menu-session", "menu-context", "menu-session-context", "menubar-basic", "menubar-submenu", "menubar-icons", "menubar-checks"}
var menuPlacements = []string{"below-start", "below-end", "above-start", "above-end", "after", "before"}

func menuIndex(id string) int { return slices.Index(menuIDs, id) }

type menuDemo struct {
	code                                             exampleCodeCache[menuCodeKey]
	Open, Disabled, Checked, Custom, Tall, ShowHints bool
	Placement, Last, BarOpen, TrailingMode           string
	Object                                           menu.ActionMenuState
	Rows                                             [2]menu.ActionMenuState
	Current                                          string
}
type menuFamily struct {
	Forms, Previews [15]menuDemo
	Modules         [15]*menuDemo
}

func newMenuDemo() menuDemo {
	return menuDemo{Placement: "below-start", Custom: true, ShowHints: true, Current: "design", TrailingMode: "watermark"}
}

func menuTrailingIconModeValue(mode string) menu.TrailingIconMode {
	switch mode {
	case "hover":
		return menu.TrailingIconHoverOnly
	case "off":
		return menu.TrailingIconOff
	default:
		return menu.TrailingIconWatermark
	}
}

func menuTrailingIconModeGoName(mode string) string {
	switch mode {
	case "hover":
		return "menu.TrailingIconHoverOnly"
	case "off":
		return "menu.TrailingIconOff"
	default:
		return "menu.TrailingIconWatermark"
	}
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
	var highlight *menu.MenuHighlight
	if index == 4 && d.Custom {
		highlight = &menu.MenuHighlight{Background: c.Theme().Accent.Alpha(.2), Text: c.Theme().Text}
	}
	return menuDemoGroupsForLocale(c.Locale(), index, d, highlight)
}
func menuDemoGroupsForLocale(language string, index int, d *menuDemo, highlight *menu.MenuHighlight) []menu.MenuGroup {
	entry := func(id, key string, icon *ui.SVG) menu.Entry {
		return menu.Entry{ID: id, Label: menuCopy(language, key), Icon: icon}
	}
	basic := []menu.Entry{entry("new", "New", icons.Plus()), entry("rename", "Rename", icons.Pencil()), entry("export", "Export", icons.Download())}
	switch index {
	case 1:
		check := entry("timestamps", "Timestamps", nil)
		check.Checked = &d.Checked
		check.KeepOpen = true
		del := entry("delete", "Delete", icons.Trash2())
		del.Danger = true
		return []menu.MenuGroup{{ID: "edit", Label: menuCopy(language, "GroupEdit"), Items: basic[:2]}, {ID: "view", Label: menuCopy(language, "GroupView"), Items: []menu.Entry{check}}, {ID: "lifecycle", Items: []menu.Entry{del}}}
	case 4:
		setting := entry("settings", "Settings", icons.Settings())
		if d.Custom {
			if highlight == nil {
				highlight = &menu.MenuHighlight{}
			}
			setting.Highlight = highlight
		}
		del := entry("delete", "Delete", icons.Trash2())
		del.Danger = true
		return []menu.MenuGroup{{ID: "profile", Items: []menu.Entry{entry("details", "Details", icons.Info()), setting}}, {ID: "lifecycle", Items: []menu.Entry{del}}}
	case 5:
		items := make([]menu.Entry, 24)
		for i := range items {
			items[i] = menu.Entry{ID: fmt.Sprintf("candidate-%02d", i+1), Label: galleryText(language, "menuCandidate", map[string]any{"number": i + 1})}
		}
		return []menu.MenuGroup{{ID: "candidates", Items: items}}
	case 6:
		basic[0].Prefix = "/new"
		basic[0].TrailingIcon = icons.AppWindow()
		basic[1].Prefix = "/rename"
		basic[1].Shortcut = menuShortcut("F2", 0, ui.KeyF2)
		basic[1].TrailingIcon = brands.OpenAI()
		basic[2].Prefix = "/export"
		basic[2].Shortcut = menuShortcut("Alt+E", ui.Alt, ui.KeyE)
		basic[2].TrailingIcon = brands.OpenAI()
		return []menu.MenuGroup{{ID: "actions", Items: basic}}
	case 7:
		move := entry("move", "Move", icons.Folder())
		more := entry("more", "MoreProjects", icons.FolderOpen())
		more.Children = []menu.MenuGroup{{ID: "other", Items: []menu.Entry{{ID: "sandbox", Label: "Sandbox"}, {ID: "archive", Label: "Archive"}}}}
		move.Children = []menu.MenuGroup{{ID: "projects", Label: menuCopy(language, "Projects"), Items: []menu.Entry{{ID: "ui", Label: "Mila UI"}, {ID: "code", Label: "Editor"}, more}}}
		return []menu.MenuGroup{{ID: "actions", Items: []menu.Entry{basic[1], move, basic[2]}}}
	default:
		blocked := entry("unavailable", "Unavailable", icons.Lock())
		blocked.Disabled = true
		blocked.Description = menuCopy(language, "UnavailableReason")
		return []menu.MenuGroup{{ID: "actions", Items: append(basic, blocked)}}
	}
}
func menuDemoOptions(c *ui.Context, index int, d *menuDemo) menu.Options {
	return menuDemoOptionsForLocale(c.Locale(), index, d)
}
func menuDemoOptionsForLocale(language string, index int, d *menuDemo) menu.Options {
	o := menu.Options{Label: menuCopy(language, "Trigger"), Hover: index == 2, Trigger: button.Options{Style: button.Style{Disabled: d.Disabled}}}
	if index == 3 {
		o.Placement = menu.MenuPlacement(max(0, slices.Index(menuPlacements, d.Placement)))
	}
	if index == 5 {
		o.MaxHeight = 224
		if d.Tall {
			o.MaxHeight = 320
		}
	}
	if index == 6 {
		o.TrailingIconMode = menuTrailingIconModeValue(d.TrailingMode)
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
		fmt.Fprintf(b, "{ID: %q, Label: %q, Items: []menu.Entry{\n", g.ID, g.Label)
		for _, e := range g.Items {
			fmt.Fprintf(b, "{ID: %q, Label: %q, Prefix: %q, Icon: %s, Disabled: %t, Danger: %t, Description: %q", e.ID, e.Label, e.Prefix, iconSource(e.Icon), e.Disabled, e.Danger, e.Description)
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
				fmt.Fprintf(b, ", TrailingIcon: %s", iconSource(e.TrailingIcon))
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
func buildMenuCode(language string, index int, d *menuDemo) string {
	if index >= 11 {
		return buildMenuBarCode(language, index, d)
	}
	if index == 9 {
		return contextMenuCode(language, d)
	}
	if index == 10 {
		return sessionContextMenuCode(language, d)
	}
	if index == 8 {
		return sessionMenuCode(language, d)
	}
	o := menuDemoOptionsForLocale(language, index, d)
	groups := menuDemoGroupsForLocale(language, index, d, nil)
	var b strings.Builder
	b.WriteString("// Retain model.Open and model.Checked outside the view.\n// requestedAction receives the stable action ID; host owns execution.\nc.Key(\"object-actions\")\ngroups := ")
	menuGroupsCode(&b, groups)
	b.WriteString("\n")
	if index == 6 {
		b.WriteString("// Same real bindings as the displayed hints, in this owner's focus scope.\nif !")
		fmt.Fprintf(&b, "%t {\n    c.OnShortcut(0, ui.KeyF2, func() { requestedAction(\"rename\") })\n    c.OnShortcut(ui.Alt, ui.KeyE, func() { requestedAction(\"export\") })\n}\n", d.Disabled)
	}
	placement := []string{"menu.MenuBelowStart", "menu.MenuBelowEnd", "menu.MenuAboveStart", "menu.MenuAboveEnd", "menu.MenuAfter", "menu.MenuBefore"}[int(o.Placement)]
	trailingOpt := ""
	if index == 6 && menuTrailingIconModeValue(d.TrailingMode) != menu.TrailingIconWatermark {
		trailingOpt = fmt.Sprintf(", TrailingIconMode: %s", menuTrailingIconModeGoName(d.TrailingMode))
	}
	fmt.Fprintf(&b, "menu.DropdownMenu(c, &model.Open, groups, menu.Options{\n    Label: %q, Hover: %t, Placement: %s, Width: %g, MaxHeight: %g%s,\n    Trigger: button.Options{Style: button.Style{Disabled: %t}},\n    OnAction: requestedAction,\n})", o.Label, o.Hover, placement, o.Width, o.MaxHeight, trailingOpt, d.Disabled)
	return b.String()
}
func (s *State) menuSections(index int) documentDetail {
	d := &s.Menus.Forms[index]
	if s.Browser.ModuleStageOnly {
		slot := &s.Menus.Modules[index]
		if *slot == nil {
			value := newMenuDemo()
			*slot = &value
		}
		d = *slot
	}
	var feedback func(*ui.Context)
	if d.Last != "" {
		feedback = func(c *ui.Context) {
			ui.Text(c, galleryText(c.Locale(), "menuIntent", map[string]any{"action": d.Last})).Role(ui.RoleStatus).FontSize(theme.TokensOf(c).Typography.Body)
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: menuCopy(s.locale, "Usage"),
			Preview: func(c *ui.Context, _ float32) {
				col := ui.Column(c).MaxWidth(480).MinWidth(0)
				if index == 3 || index >= 8 {
					col.FillWidth()
				}
				col.Children(func() { renderMenu(c, index, d) })
			},
			Settings: func(c *ui.Context) {
				ui.Column(c).Gap(theme.SpaceControl).Children(func() {
					ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
						if index == 8 || index == 10 {
							checkbox.Checkbox(c, &d.ShowHints, checkbox.Options{Label: menuCopy(c.Locale(), "ShowHints")})
						} else {
							checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: menuCopy(c.Locale(), "Disabled")})
						}
						if index == 4 {
							checkbox.Checkbox(c, &d.Custom, checkbox.Options{Label: menuCopy(c.Locale(), "Custom")})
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
					if index == 6 || index == 8 {
						prev := d.TrailingMode
						if prev == "" {
							d.TrailingMode = "watermark"
							prev = d.TrailingMode
						}
						c.Key("menu-trailing-mode")
						segmented.Segmented(c, &d.TrailingMode, []segmented.SegmentOption{
							{ID: "watermark", Label: menuCopy(c.Locale(), "TrailingWatermark")},
							{ID: "hover", Label: menuCopy(c.Locale(), "TrailingHoverOnly")},
							{ID: "off", Label: menuCopy(c.Locale(), "TrailingOff")},
						}, segmented.Options{Label: menuCopy(c.Locale(), "TrailingModeLabel"), Size: button.Small})
						if d.TrailingMode != prev {
							d.code = exampleCodeCache[menuCodeKey]{}
						}
					}
					if index == 5 {
						checkbox.Checkbox(c, &d.Tall, checkbox.Options{Label: menuCopy(c.Locale(), "Taller")})
					}
				})
			},
			Feedback: feedback,
		}},
		Code: menuCodeForLocale(s.locale, index, d),
	}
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
	topic := "menu"
	if index >= 11 {
		topic = "menubar"
	}
	guide := "menu"
	if index >= 11 {
		guide = "menubar"
	}
	return CatalogEntry{Index: 145 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: group, NavigationModule: module, Category: "输入与选择", Topic: topic, Guide: guide, sourceFile: "menu.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.menuSections(index), d.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.menuSections(index) }}
}
