package gallery

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const holdMenuID = "menu-session-hold"

type holdMenuDemo struct {
	Rows          [2]menu.ActionMenuState
	Current, Last *ui.Signal[string]
	Disabled      *ui.Signal[bool]
}

type holdMenuFamily struct {
	initialized           bool
	Form, Module, Preview holdMenuDemo
}

func (f *holdMenuFamily) ensure() *holdMenuFamily {
	if f.initialized {
		return f
	}
	newDemo := func() holdMenuDemo {
		return holdMenuDemo{Current: ui.NewSignal("design"), Last: ui.NewSignal(""), Disabled: ui.NewSignal(false)}
	}
	*f = holdMenuFamily{Form: newDemo(), Module: newDemo(), Preview: newDemo()}
	f.initialized = true
	return f
}

func renderHoldMenu(d *holdMenuDemo) {
	c := ui.Current()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(480), style.Gap(theme.SpaceInline)).Children(func() {
		sessionCurrentLabel(d.Current)
		for i, id := range contextSessionIDs {
			i, id := i, id
			name := func() string { return contextSessionName(c.Locale(), id) }
			sessionMenuRow(id, name, d.Current, 44, &d.Rows[i], func(row ui.Element, state *menu.ActionMenuState) {
				ui.Icon(icons.MessageSquare()).Style(style.Width(theme.IconDefault), style.Height(theme.IconDefault)).AccessHidden(true)
				ui.Text(name).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true))
				invoke := func(actionKey string) func(string) {
					return func(originalID string) {
						language := c.Locale()
						d.Last.Set(galleryText(language, "menuContextObjectIntent", map[string]any{"action": menuCopy(language, actionKey), "name": contextSessionName(language, originalID)}))
					}
				}
				menu.ActionMenu(state, menu.ActionMenuOptions{
					ObjectID: prop.Str(id),
					Title:    name,
					TriggerLabel: func() string {
						return galleryText(c.Locale(), "menuContextSessionActions", map[string]any{"name": name()})
					},
					Actions: func() []menu.ActionItem {
						language := c.Locale()
						return []menu.ActionItem{
							{ID: "rename", Label: menuCopy(language, "Rename"), OnInvoke: invoke("Rename")},
							{ID: "pin", Label: menuCopy(language, "Pin"), OnInvoke: invoke("Pin")},
							{ID: "delete", Label: menuCopy(language, "HoldDelete"), Danger: true, Section: 2, Disabled: d.Disabled.Get(), HoldDuration: 600 * time.Millisecond, OnInvoke: invoke("Delete")},
						}
					},
				}, row)
			})
		}
	})
}

func (s *State) holdMenuSections() documentDetail {
	s.HoldMenus.ensure()
	d := &s.HoldMenus.Form
	if s.Browser.ModuleStageOnly {
		d = &s.HoldMenus.Module
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: menuCopy(s.locale, "HoldInstruction"),
			Preview: func(_ float32) {
				renderHoldMenu(d)
			},
			Settings: func() {
				c := ui.Current()
				checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return menuCopy(c.Locale(), "HoldDisabled") }})
			},
			Feedback: func() {
				c := ui.Current()
				ui.Text(func() string {
					if last := d.Last.Get(); last != "" {
						return galleryText(c.Locale(), "menuIntent", map[string]any{"action": last})
					}
					return menuCopy(c.Locale(), "HoldHint")
				}).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.FontSize(tok.Typography.Body), style.TextColor(tok.Text.Secondary))
				}), style.LineHeight(1.6))
			},
		}},
		Code: compiledExample("ActionMenu-02"),
	}
}

func holdMenuCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 202, ID: holdMenuID, Name: menuCopy("zh-Hans", "HoldTitle"), ShortName: menuCopy("zh-Hans", "HoldTitle"), Purpose: menuCopy("zh-Hans", "HoldPurpose"), NavigationGroup: "基础控件", NavigationModule: "菜单", Category: "基础与动作", Topic: "menu", Guide: "menu", sourceFile: "menu_hold.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.holdMenuSections() },
	}
}
