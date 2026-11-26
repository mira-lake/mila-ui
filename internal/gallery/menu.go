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
			setting.Highlight = &menu.MenuHighlight{Background: c.Theme().Accent.Alpha(.2), Text: c.Theme().Text}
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
	o := menu.Options{Label: menuCopy(c.Locale(), "Trigger"), Hover: index == 2, Trigger: button.Options{Style: button.Style{Disabled: d.Disabled}}}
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

func renderMenuPreview(c *ui.Context, index int, d *menuDemo) {
	if index >= 8 {
		renderMenu(c, index, d)
		return
	}
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	black := tok.Mode == theme.AppearanceBlack
	o := menuDemoOptions(c, index, d)
	o.Trigger.Style.Size = button.Small
	groups := menuDemoGroups(c, index, d)
	o.OnAction = func(id string) { d.Last = menuIntentLabel(groups, id) }
	if !d.Disabled {
		menuBindHints(c, groups, o.OnAction)
	}

	previewPanel := func() ui.Element {
		panel := ui.Column(c).FillWidth().MinWidth(0).Padding(5, 6).Gap(2).Radius(theme.RadiusCard).
			Background(tok.Surface.Overlay).Border(theme.BorderWidthBase, tok.Border.Base)
		if black {
			panel.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Border.Floating)
		}
		return panel
	}
	previewBadge := func(text string, selected bool) {
		pill := ui.Row(c).Padding(2, 6).Radius(theme.RadiusSmall).AlignItems(ui.Center).Shrink(0).
			Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Subtle)
		fg := tok.Text.Secondary
		if selected {
			fg = tok.Selection.Text
			if black {
				pill.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Border.Base)
			} else {
				pill.Background(tok.Selection.Surface).Border(theme.BorderWidthBase, tok.Selection.Border)
			}
		} else if black {
			pill.Background(tok.Surface.Canvas)
		}
		pill.Children(func() {
			ui.Text(c, text).Font("monospace").FontSize(10).TextColor(fg).SingleLine()
		})
	}

	ui.Column(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Start).Children(func() {
		switch index {
		case 0:
			menu.DropdownMenu(c, &d.Open, groups, o)
			previewPanel().MaxWidth(210).Children(func() {
				for _, item := range []struct {
					key      string
					icon     *ui.SVG
					disabled bool
				}{
					{"New", icons.Plus(), false},
					{"Rename", icons.Pencil(), false},
					{"Unavailable", icons.Lock(), true},
				} {
					c.Key(item.key)
					fg := tok.Text.Primary
					if item.disabled {
						fg = tok.Disabled.Text
					}
					ui.Row(c).FillWidth().Padding(2, 6).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Icon(c, item.icon).Size(12, 12).TextColor(fg)
						ui.Text(c, menuCopy(locale, item.key)).FontSize(11).TextColor(fg).SingleLine()
					})
				}
			})
		case 1:
			menu.DropdownMenu(c, &d.Open, groups, o)
			previewPanel().MaxWidth(220).Children(func() {
				ui.Text(c, menuCopy(locale, "GroupEdit")).Padding(0, 6).FontSize(10).FontWeight(600).TextColor(tok.Text.Tertiary).SingleLine()
				ui.Row(c).FillWidth().Padding(2, 6).Gap(6).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					ui.Text(c, menuCopy(locale, "Timestamps")).FontSize(11).TextColor(tok.Text.Primary).SingleLine()
					ui.Icon(c, icons.Check()).Size(12, 12).TextColor(tok.Selection.Mark)
				})
				ui.Box(c).FillWidth().Height(1).Margin(2, 4).Background(tok.Border.Hairline)
				ui.Row(c).FillWidth().Padding(2, 6).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, icons.Trash2()).Size(12, 12).TextColor(tok.Status.Danger.Text)
					ui.Text(c, menuCopy(locale, "Delete")).FontSize(11).TextColor(tok.Status.Danger.Text).SingleLine()
				})
			})
		case 2:
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				menu.DropdownMenu(c, &d.Open, groups, o)
				previewBadge(menuCopy(locale, "PreviewHover"), true)
			})
			previewPanel().MaxWidth(210).Children(func() {
				ui.Row(c).FillWidth().Padding(2, 6).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, icons.Sparkles()).Size(12, 12).TextColor(tok.Brand.Text)
					ui.Text(c, menuCopy(locale, "PreviewHoverHint")).FontSize(11).TextColor(tok.Text.Secondary).SingleLine()
				})
				ui.Row(c).FillWidth().Padding(2, 6).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, icons.Download()).Size(12, 12).TextColor(tok.Text.Primary)
					ui.Text(c, menuCopy(locale, "Export")).FontSize(11).TextColor(tok.Text.Primary).SingleLine()
				})
			})
		case 3:
			ui.Column(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					previewBadge("↑ above-start", false)
					previewBadge("↑ above-end", false)
				})
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					previewBadge("← before", false)
					menu.DropdownMenu(c, &d.Open, groups, o)
					previewBadge("after →", false)
				})
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					previewBadge("↓ below-start", true)
					previewBadge("↓ below-end", false)
				})
			})
		case 4:
			menu.DropdownMenu(c, &d.Open, groups, o)
			previewPanel().MaxWidth(220).Children(func() {
				highlightRow := ui.Row(c).FillWidth().Padding(3, 6).Gap(6).Radius(theme.RadiusSmall).AlignItems(ui.Center)
				if black {
					highlightRow.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Brand.Primary)
				} else {
					highlightRow.Background(c.Theme().Accent.Alpha(.2))
				}
				highlightRow.Children(func() {
					ui.Icon(c, icons.Settings()).Size(12, 12).TextColor(tok.Text.Primary)
					ui.Text(c, menuCopy(locale, "Settings")).FontSize(11).FontWeight(500).TextColor(tok.Text.Primary).SingleLine()
				})
				ui.Row(c).FillWidth().Padding(3, 6).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, icons.Trash2()).Size(12, 12).TextColor(tok.Status.Danger.Text)
					ui.Text(c, menuCopy(locale, "Delete")).FontSize(11).TextColor(tok.Status.Danger.Text).SingleLine()
				})
			})
		case 5:
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				menu.DropdownMenu(c, &d.Open, groups, o)
				previewBadge("24 · max 224", false)
			})
			previewPanel().MaxWidth(220).Children(func() {
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Stretch).Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						for i := 1; i <= 3; i++ {
							c.Key(i)
							ui.Text(c, galleryText(locale, "menuCandidate", map[string]any{"number": i})).Padding(1, 6).FontSize(11).TextColor(tok.Text.Primary).SingleLine()
						}
					})
					ui.Column(c).Width(4).Padding(2, 0).Radius(theme.RadiusPill).Background(tok.Surface.Inset).Children(func() {
						ui.Box(c).FillWidth().Height(20).Radius(theme.RadiusPill).Background(tok.Border.Strong)
					})
				})
			})
		case 6:
			menu.DropdownMenu(c, &d.Open, groups, o)
			previewPanel().MaxWidth(256).Children(func() {
				for _, item := range []struct {
					prefix, key, shortcut string
				}{
					{"/rename", "Rename", "F2"},
					{"/export", "Export", "Alt+E"},
				} {
					c.Key(item.prefix)
					ui.Row(c).FillWidth().Padding(2, 6).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Text(c, item.prefix).Font("monospace").FontSize(10).TextColor(tok.Text.Tertiary).SingleLine()
						ui.Text(c, menuCopy(locale, item.key)).FontSize(11).TextColor(tok.Text.Primary).SingleLine()
						ui.Box(c).Grow(1)
						ui.Text(c, item.shortcut).Font("monospace").FontSize(10).TextColor(tok.Text.Muted).SingleLine()
						ui.Icon(c, brands.OpenAI()).Size(12, 12).TextColor(tok.Text.Secondary)
					})
				}
			})
		case 7:
			menu.DropdownMenu(c, &d.Open, groups, o)
			ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Start).Children(func() {
				previewPanel().Grow(1).MinWidth(0).Children(func() {
					selRow := ui.Row(c).FillWidth().Padding(2, 6).Gap(4).Radius(theme.RadiusSmall).AlignItems(ui.Center).Justify(ui.SpaceBetween)
					if black {
						selRow.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Border.Base)
					} else {
						selRow.Background(tok.Selection.Surface)
					}
					selRow.Children(func() {
						ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, icons.Folder()).Size(12, 12).TextColor(tok.Selection.Text)
							ui.Text(c, menuCopy(locale, "Move")).FontSize(11).FontWeight(500).TextColor(tok.Selection.Text).SingleLine()
						})
						ui.Icon(c, icons.ChevronRight()).Size(12, 12).TextColor(tok.Selection.Text)
					})
					ui.Row(c).FillWidth().Padding(2, 6).Gap(4).AlignItems(ui.Center).Children(func() {
						ui.Icon(c, icons.Download()).Size(12, 12).TextColor(tok.Text.Secondary)
						ui.Text(c, menuCopy(locale, "Export")).FontSize(11).TextColor(tok.Text.Secondary).SingleLine()
					})
				})
				previewPanel().Grow(1).MinWidth(0).Children(func() {
					ui.Text(c, "Mila UI").Padding(2, 6).FontSize(11).TextColor(tok.Text.Primary).SingleLine()
					ui.Row(c).FillWidth().Padding(2, 6).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, "Editor").FontSize(11).TextColor(tok.Text.Secondary).SingleLine()
						ui.Icon(c, icons.ChevronRight()).Size(11, 11).TextColor(tok.Text.Tertiary)
					})
				})
			})
		}
	})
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
	fmt.Fprintf(&b, "menu.DropdownMenu(c, &model.Open, groups, menu.Options{\n    Label: %q, Hover: %t, Placement: %s, Width: %g, MaxHeight: %g,\n    Trigger: button.Options{Style: button.Style{Disabled: %t}},\n    OnAction: requestedAction,\n})", o.Label, o.Hover, placement, o.Width, o.MaxHeight, d.Disabled)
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
				if index == 5 {
					checkbox.Checkbox(c, &d.Tall, checkbox.Options{Label: menuCopy(c.Locale(), "Taller")})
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
	topic := "menu"
	if index >= 11 {
		topic = "menubar"
	}
	return CatalogEntry{Index: 145 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: group, NavigationModule: module, Category: "输入与选择", Topic: topic, sourceFile: "menu.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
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
