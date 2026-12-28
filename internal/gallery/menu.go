package gallery

import (
	"fmt"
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
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var menuIDs = []string{"menu-basic", "menu-grouped", "menu-hover", "menu-placement", "menu-style", "menu-scroll", "menu-decoration", "menu-submenu", "menu-session", "menu-context", "menu-session-context", "menubar-basic", "menubar-submenu", "menubar-icons", "menubar-checks"}

var menuFormCodes = [15]string{
	"Menu-01", "Menu-02", "Menu-03", "Menu-04", "Menu-05", "Menu-06", "Menu-07", "Menu-08",
	"SessionMenu-01", "ContextMenu-01", "ActionMenu-01",
	"MenuBar-01", "MenuBar-02", "MenuBar-03", "MenuBar-04",
}

var menuPlacements = []string{"below-start", "below-end", "above-start", "above-end", "after", "before"}

func menuIndex(id string) int { return stringIndex(menuIDs, id) }

type menuDemo struct {
	Open, Disabled, Checked, Custom, Tall, ShowHints *ui.Signal[bool]
	Placement, Last, BarOpen, TrailingMode           *ui.Signal[string]
	Object                                           menu.ActionMenuState
	Rows                                             [2]menu.ActionMenuState
	Current                                          *ui.Signal[string]
}

type menuFamily struct {
	initialized     bool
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

func (f *menuFamily) ensure() *menuFamily {
	if f.initialized {
		return f
	}
	for i := range f.Forms {
		f.Forms[i] = newMenuDemo()
		f.Previews[i] = newMenuDemo()
	}
	f.initialized = true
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
		move.Children = menuProjectDestinations(language)
		return []menu.MenuGroup{{ID: "actions", Items: []menu.Entry{basic[1], move, basic[2]}}}
	default:
		blocked := entry("unavailable", "Unavailable", icons.Lock())
		blocked.Disabled = true
		blocked.Description = menuCopy(language, "UnavailableReason")
		return []menu.MenuGroup{{ID: "actions", Items: append(basic, blocked)}}
	}
}

func menuProjectDestinations(language string) []menu.MenuGroup {
	more := menu.Entry{
		ID: "more", Label: menuCopy(language, "MoreProjects"), Icon: icons.FolderOpen(),
		Children: []menu.MenuGroup{{ID: "other", Items: []menu.Entry{
			{ID: "sandbox", Label: "Sandbox"}, {ID: "archive", Label: "Archive"},
		}}},
	}
	return []menu.MenuGroup{{ID: "projects", Label: menuCopy(language, "Projects"), Items: []menu.Entry{
		{ID: "ui", Label: "Mila UI"}, {ID: "code", Label: "Editor"}, more,
	}}}
}

func menuDemoPlacement(d *menuDemo) menu.Placement {
	return menu.Placement(max(0, stringIndex(menuPlacements, d.Placement.Get())))
}

func menuDemoMaxHeight(d *menuDemo) float32 {
	if d.Tall.Get() {
		return 320
	}
	return 224
}

func menuDemoOptions(index int, d *menuDemo) menu.Options {
	label := "Trigger"
	if index == 2 {
		label = "HoverTrigger"
	}
	o := menu.Options{Label: liveText(menuCopy, label), Hover: index == 2}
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

func menuDropdown(index int, d *menuDemo, groups func() []menu.MenuGroup, hintGroups []menu.MenuGroup, o menu.Options) {
	o.OnAction = func(id string) {
		if index == 7 {
			// Resolve both the destination and the command in the current locale.
			d.Last.Set(id)
			return
		}
		d.Last.Set(menuIntentLabel(groups(), id))
	}
	switch index {
	case 3:
		ui.DynamicOn(func() menu.Placement { return menuDemoPlacement(d) }, func(pl menu.Placement) {
			opts := o
			opts.Placement = pl
			owner := menu.DropdownMenu(d.Open, groups, opts).Disabled(d.Disabled.Get)
			menuBindHints(owner, hintGroups, d, o.OnAction)
		})
		return
	case 4:
		menu.DropdownMenu(d.Open, groups, o).Disabled(d.Disabled.Get)
		return
	case 5:
		ui.DynamicOn(func() float32 { return menuDemoMaxHeight(d) }, func(mh float32) {
			opts := o
			opts.MaxHeight = mh
			owner := menu.DropdownMenu(d.Open, groups, opts).Disabled(d.Disabled.Get)
			menuBindHints(owner, hintGroups, d, o.OnAction)
		})
		return
	case 6:
		ui.DynamicOn(func() menu.TrailingIconMode { return menuTrailingIconModeValue(d.TrailingMode.Get()) }, func(tm menu.TrailingIconMode) {
			opts := o
			opts.TrailingIconMode = tm
			owner := menu.DropdownMenu(d.Open, groups, opts).Disabled(d.Disabled.Get)
			menuBindHints(owner, hintGroups, d, o.OnAction)
		})
		return
	}
	owner := menu.DropdownMenu(d.Open, groups, o).Disabled(d.Disabled.Get)
	menuBindHints(owner, hintGroups, d, o.OnAction)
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
	c := ui.Current()
	o := readers.UntrackValue(func() menu.Options { return menuDemoOptions(index, d) })
	groups := func() []menu.MenuGroup { return menuDemoGroups(c.Locale(), index, d) }
	hintGroups := readers.UntrackValue(func() []menu.MenuGroup { return menuDemoGroups("en", index, d) })
	if index == 3 {
		ui.Box().Style(style.Width(style.Fill), style.Height(280), style.Padding(80, 0, 0, 0), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() { menuDropdown(index, d, groups, hintGroups, o) })
		})
	} else {
		menuDropdown(index, d, groups, hintGroups, o)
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

func (s *State) menuSections(index int) documentDetail {
	s.Menus.ensure()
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
		c := ui.Current()
		ui.Row().Style(style.MinHeight(20), style.Align(style.Center)).Children(func() {
			ui.Text(func() string {
				locale := c.Locale()
				if last := d.Last.Get(); last != "" {
					if index == 7 {
						if project := menuIntentLabel(menuProjectDestinations(locale), last); project != "" {
							return galleryText(locale, "menuMoveRequest", map[string]any{"project": project})
						}
						last = menuIntentLabel(menuDemoGroups(locale, index, d), last)
					}
					return galleryText(locale, "menuIntent", map[string]any{"action": last})
				}
				return galleryText(locale, "menuIdleFeedback")
			}).Role(ui.RoleStatus).Style(paintutil.BodySize(theme.TokensOf()), theme.Style(func(tok *theme.Tokens) style.Attr {
				if d.Last.Get() != "" {
					return style.TextColor(tok.Text.Primary)
				}
				return style.TextColor(tok.Text.Muted)
			}))
		})
	}
	heading := "Usage"
	if index == 12 {
		heading = "BarFindPath"
	}
	detail := documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: menuCopy(s.locale, heading),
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
						choices := func() []picker.SelectOption {
							locale := c.Locale()
							out := make([]picker.SelectOption, len(menuPlacements))
							for i, id := range menuPlacements {
								out[i] = picker.SelectOption{ID: id, Label: menuCopy(locale, "Placement"+fmt.Sprint(i))}
							}
							return out
						}
						ui.Column().Style(style.Gap(theme.SpaceMicro)).Children(func() {
							label := func() string { return menuCopy(c.Locale(), "Direction") }
							ui.Text(label).Style(paintutil.SecondaryCaption(theme.TokensOf())).AccessHidden(true)
							ui.Box().Style(style.Width(220)).Children(func() {
								picker.Select(d.Placement, choices, picker.SelectOptions{Label: label})
							})
						})
					}
					if index == 6 || index == 8 {
						ui.Column().Style(style.Gap(theme.SpaceMicro)).Children(func() {
							label := func() string { return menuCopy(c.Locale(), "TrailingModeLabel") }
							ui.Text(label).Style(paintutil.SecondaryCaption(theme.TokensOf())).AccessHidden(true)
							segmented.Segmented(d.TrailingMode, func() []segmented.SegmentOption {
								locale := c.Locale()
								return []segmented.SegmentOption{
									{ID: "watermark", Label: menuCopy(locale, "TrailingWatermark")},
									{ID: "hover", Label: menuCopy(locale, "TrailingHoverOnly")},
									{ID: "off", Label: menuCopy(locale, "TrailingOff")},
								}
							}, segmented.Options{Label: label, Size: button.Small})
						})
					}
					if index == 5 {
						checkbox.Checkbox(d.Tall, checkbox.Options{Label: func() string { return menuCopy(c.Locale(), "Taller") }})
					}
				})
			},
			Feedback: feedback,
		}},
		Code: compiledExample(menuFormCodes[index]),
	}
	return detail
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
		sections: func(s *State) documentDetail { return s.menuSections(index) }}
}
