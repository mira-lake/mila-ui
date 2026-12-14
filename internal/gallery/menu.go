package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var menuIDs = []string{"menu-basic", "menu-grouped", "menu-hover", "menu-placement", "menu-style", "menu-scroll", "menu-decoration", "menu-submenu", "menu-session", "menu-context", "menu-session-context", "menubar-basic", "menubar-submenu", "menubar-icons", "menubar-checks"}

var menuPlacements = []string{"below-start", "below-end", "above-start", "above-end", "after", "before"}

func menuIndex(id string) int { return slices.Index(menuIDs, id) }

type menuDemo struct {
	code                                             exampleCodeCache
	Open, Disabled, Checked, Custom, Tall, ShowHints *ui.Signal[bool]
	Placement, Last, BarOpen, TrailingMode           *ui.Signal[string]
	Object                                           menu.ActionMenuState
	Rows                                             [2]menu.ActionMenuState
	Current                                          *ui.Signal[string]
}

type menuFamily struct {
	Forms, Previews [15]menuDemo
	Modules         [15]*menuDemo
}

func newMenuDemo() menuDemo {
	return menuDemo{
		Open: ui.NewSignal(false), Disabled: ui.NewSignal(false), Checked: ui.NewSignal(false),
		Custom: ui.NewSignal(true), Tall: ui.NewSignal(false), ShowHints: ui.NewSignal(true),
		Placement: ui.NewSignal("below-start"), Last: ui.NewSignal(""), BarOpen: ui.NewSignal(""),
		Current: ui.NewSignal("design"), TrailingMode: ui.NewSignal("watermark"),
	}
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
		f.Previews[i] = newMenuDemo()
	}
	return f
}

func menuCopy(language, key string) string { return galleryText(language, "menu"+key) }

func menuShortcut(hint string, mods ui.Modifiers, key ui.Key) *menu.MenuShortcut {
	return &menu.MenuShortcut{Hint: hint, Modifiers: mods, Key: key}
}

func menuDemoGroups(language string, index int, d *menuDemo) []menu.MenuGroup {
	entry := func(id, key string, icon *ui.SVG) menu.Entry {
		return menu.Entry{ID: id, Label: menuCopy(language, key), Icon: icon}
	}
	basic := []menu.Entry{entry("new", "New", icons.Plus()), entry("rename", "Rename", icons.Pencil()), entry("export", "Export", icons.Download())}
	switch index {
	case 1:
		check := entry("timestamps", "Timestamps", nil)
		check.Checked = d.Checked
		check.KeepOpen = true
		del := entry("delete", "Delete", icons.Trash2())
		del.Danger = true
		return []menu.MenuGroup{{ID: "edit", Label: menuCopy(language, "GroupEdit"), Items: basic[:2]}, {ID: "view", Label: menuCopy(language, "GroupView"), Items: []menu.Entry{check}}, {ID: "lifecycle", Items: []menu.Entry{del}}}
	case 4:
		setting := entry("settings", "Settings", icons.Settings())
		if d.Custom.Get() {
			setting.Highlight = &menu.MenuHighlight{Background: style.Palette.Accent.Alpha(.2), Text: style.Palette.Text}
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

func menuDemoPlacement(d *menuDemo) menu.Placement {
	return menu.Placement(max(0, slices.Index(menuPlacements, d.Placement.Get())))
}

func menuDemoMaxHeight(d *menuDemo) float32 {
	if d.Tall.Get() {
		return 320
	}
	return 224
}

func menuDemoOptions(language string, index int, d *menuDemo) menu.Options {
	o := menu.Options{Label: prop.Str(menuCopy(language, "Trigger")), Hover: index == 2}
	switch index {
	case 3:
		o.Placement = menuDemoPlacement(d)
	case 5:
		o.MaxHeight = menuDemoMaxHeight(d)
	case 6:
		o.TrailingIconMode = menuTrailingIconModeValue(d.TrailingMode.Get())
	case 7:
		o.Width = 224
	}
	return o
}

func menuBindHints(owner ui.Element, entries []menu.MenuGroup, d *menuDemo, invoke func(string)) {
	for _, group := range entries {
		for _, item := range group.Items {
			if hint := item.Shortcut; hint != nil && !item.Disabled {
				owner.OnShortcut(hint.Modifiers, hint.Key, func() {
					if !d.Disabled.Peek() {
						invoke(item.ID)
					}
				})
			}
		}
	}
}

func menuDropdown(index int, d *menuDemo, groups []menu.MenuGroup, o menu.Options) {
	o.OnAction = func(id string) { d.Last.Set(menuIntentLabel(groups, id)) }
	switch index {
	case 3:
		ui.DynamicOn(func() menu.Placement { return menuDemoPlacement(d) }, func(pl menu.Placement) {
			opts := o
			opts.Placement = pl
			owner := menu.DropdownMenu(d.Open, groups, opts).Disabled(d.Disabled.Get)
			menuBindHints(owner, groups, d, o.OnAction)
		})
		return
	case 4:
		language := ui.Current().Locale()
		menu.DropdownMenu(d.Open, func() []menu.MenuGroup { return menuDemoGroups(language, index, d) }, o).Disabled(d.Disabled.Get)
		return
	case 5:
		ui.DynamicOn(func() float32 { return menuDemoMaxHeight(d) }, func(mh float32) {
			opts := o
			opts.MaxHeight = mh
			owner := menu.DropdownMenu(d.Open, groups, opts).Disabled(d.Disabled.Get)
			menuBindHints(owner, groups, d, o.OnAction)
		})
		return
	case 6:
		ui.DynamicOn(func() menu.TrailingIconMode { return menuTrailingIconModeValue(d.TrailingMode.Get()) }, func(tm menu.TrailingIconMode) {
			opts := o
			opts.TrailingIconMode = tm
			owner := menu.DropdownMenu(d.Open, groups, opts).Disabled(d.Disabled.Get)
			menuBindHints(owner, groups, d, o.OnAction)
		})
		return
	}
	owner := menu.DropdownMenu(d.Open, groups, o).Disabled(d.Disabled.Get)
	menuBindHints(owner, groups, d, o.OnAction)
}

func renderMenu(index int, d *menuDemo) {
	if index >= 11 {
		renderMenuBar(index, d)
		return
	}
	if index == 9 {
		renderContextMenu(d)
		return
	}
	if index == 10 {
		renderSessionContextMenu(d)
		return
	}
	if index == 8 {
		renderSessionMenu(d)
		return
	}
	language := ui.Current().Locale()
	o := readers.UntrackValue(func() menu.Options { return menuDemoOptions(language, index, d) })
	groups := readers.UntrackValue(func() []menu.MenuGroup { return menuDemoGroups(language, index, d) })
	if index == 3 {
		ui.Box().Style(style.Width(style.Fill), style.Height(160), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() { menuDropdown(index, d, groups, o) })
		})
	} else {
		menuDropdown(index, d, groups, o)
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
				fmt.Fprintf(b, ", Checked: model.Checked, KeepOpen: %t", e.KeepOpen)
			}
			if e.Shortcut != nil {
				fmt.Fprintf(b, ", Shortcut: %s", menuShortcutCode(e.Shortcut))
			}
			if e.TrailingIcon != nil {
				fmt.Fprintf(b, ", TrailingIcon: %s", iconSource(e.TrailingIcon))
			}
			if e.Highlight != nil {
				b.WriteString(", Highlight: &menu.MenuHighlight{Background: style.Palette.Accent.Alpha(.2), Text: style.Palette.Text}")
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
	o := readers.UntrackValue(func() menu.Options { return menuDemoOptions(language, index, d) })
	groups := menuDemoGroups(language, index, d)
	var b strings.Builder
	b.WriteString("// Initialize model.Open and model.Checked with ui.NewSignal(false).\n// requestedAction receives the stable action ID.\ngroups := ")
	menuGroupsCode(&b, groups)
	b.WriteString("\n")
	if index == 6 {
		b.WriteString("trigger := ")
	}
	placement := []string{"menu.MenuBelowStart", "menu.MenuBelowEnd", "menu.MenuAboveStart", "menu.MenuAboveEnd", "menu.MenuAfter", "menu.MenuBefore"}[int(o.Placement)]
	trailingOpt := ""
	if index == 6 && menuTrailingIconModeValue(d.TrailingMode.Get()) != menu.TrailingIconWatermark {
		trailingOpt = fmt.Sprintf(", TrailingIconMode: %s", menuTrailingIconModeGoName(d.TrailingMode.Get()))
	}
	fmt.Fprintf(&b, "menu.DropdownMenu(model.Open, groups, menu.Options{\n    Label: prop.Str(%q), Hover: %t, Placement: %s, Width: %g, MaxHeight: %g%s,\n    OnAction: requestedAction,\n}).Disabled(%t)", prop.ReadText(o.Label), o.Hover, placement, o.Width, o.MaxHeight, trailingOpt, d.Disabled.Get())
	if index == 6 {
		fmt.Fprintf(&b, "\nif !%t {\n    trigger.OnShortcut(0, ui.KeyF2, func() { requestedAction(\"rename\") })\n    trigger.OnShortcut(ui.Alt, ui.KeyE, func() { requestedAction(\"export\") })\n}", d.Disabled.Get())
	}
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
	feedback := func() {
		language := ui.Current().Locale()
		ui.Show(textDiffers(d.Last, ""), func() {
			ui.Text(func() string { return galleryText(language, "menuIntent", map[string]any{"action": d.Last.Get()}) }).Role(ui.RoleStatus).Style(paintutil.BodySize(theme.TokensOf()))
		})
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: menuCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				col := ui.Column().Style(style.MaxWidth(480), style.MinWidth(0))
				if index == 3 || index >= 8 {
					col.Style(style.Width(style.Fill))
				}
				col.Children(func() { renderMenu(index, d) })
			},
			Settings: func() {
				c := ui.Current()
				ui.Column().Style(style.Gap(theme.SpaceControl)).Children(func() {
					ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
						if index == 8 || index == 10 {
							checkbox.Checkbox(d.ShowHints, checkbox.Options{Label: func() string { return menuCopy(c.Locale(), "ShowHints") }})
						} else {
							checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return menuCopy(c.Locale(), "Disabled") }})
						}
						if index == 4 {
							checkbox.Checkbox(d.Custom, checkbox.Options{Label: func() string { return menuCopy(c.Locale(), "Custom") }})
						}
					})
					if index == 3 {
						choices := make([]picker.SelectOption, len(menuPlacements))
						for i, id := range menuPlacements {
							choices[i] = picker.SelectOption{ID: id, Label: menuCopy(c.Locale(), "Placement"+fmt.Sprint(i))}
						}
						ui.Box().Style(style.Width(220)).Children(func() {
							picker.Select(d.Placement, choices, picker.SelectOptions{Label: prop.Str(menuCopy(c.Locale(), "Direction"))})
						})
					}
					if index == 6 || index == 8 {
						segmented.Segmented(d.TrailingMode, []segmented.SegmentOption{
							{ID: "watermark", Label: menuCopy(c.Locale(), "TrailingWatermark")},
							{ID: "hover", Label: menuCopy(c.Locale(), "TrailingHoverOnly")},
							{ID: "off", Label: menuCopy(c.Locale(), "TrailingOff")},
						}, segmented.Options{Label: func() string { return menuCopy(c.Locale(), "TrailingModeLabel") }, Size: button.Small})
					}
					if index == 5 {
						checkbox.Checkbox(d.Tall, checkbox.Options{Label: func() string { return menuCopy(c.Locale(), "Taller") }})
					}
				})
			},
			Feedback: feedback,
		}},
		BuildCode: func() string { return menuCodeForLocale(s.locale, index, d) },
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
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.menuSections(index), d.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.menuSections(index) }}
}
