package gallery

import (
	"fmt"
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
	code          exampleCodeCache
}

type holdMenuFamily struct{ Form, Module, Preview holdMenuDemo }

func newHoldMenuFamily() holdMenuFamily {
	newDemo := func() holdMenuDemo {
		return holdMenuDemo{Current: ui.NewSignal("design"), Last: ui.NewSignal(""), Disabled: ui.NewSignal(false)}
	}
	return holdMenuFamily{Form: newDemo(), Module: newDemo(), Preview: newDemo()}
}

func renderHoldMenu(d *holdMenuDemo) {
	c := ui.Current()
	language := c.Locale()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(480), style.Gap(theme.SpaceInline)).Children(func() {
		sessionCurrentLabel(language, d.Current)
		for i, id := range contextSessionIDs {
			name := contextSessionName(language, id)
			row := sessionMenuRow(id, name, d.Current, 44)
			row.Children(func() {
				ui.Icon(icons.MessageSquare()).Style(style.Width(theme.IconDefault), style.Height(theme.IconDefault)).AccessHidden(true)
				ui.Text(name).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true))
				invoke := func(action string) func(string) {
					return func(originalID string) {
						d.Last.Set(galleryText(language, "menuContextObjectIntent", map[string]any{"action": action, "name": contextSessionName(language, originalID)}))
					}
				}
				menu.ActionMenu(&d.Rows[i], menu.ActionMenuOptions{ObjectID: prop.Str(id), Title: prop.Str(name), TriggerLabel: prop.Str(galleryText(language, "menuContextSessionActions", map[string]any{"name": name})), Actions: func() []menu.ActionItem {
					return []menu.ActionItem{
						{ID: "rename", Label: menuCopy(language, "Rename"), OnInvoke: invoke(menuCopy(language, "Rename"))},
						{ID: "pin", Label: menuCopy(language, "Pin"), OnInvoke: invoke(menuCopy(language, "Pin"))},
						{ID: "delete", Label: menuCopy(language, "HoldDelete"), Danger: true, Section: 2, Disabled: d.Disabled.Get(), HoldDuration: 600 * time.Millisecond, OnInvoke: invoke(menuCopy(language, "Delete"))},
					}
				}}, row)
			})
		}
	})
}

func (s *State) holdMenuSections() documentDetail {
	d := &s.HoldMenus.Form
	if s.Browser.ModuleStageOnly {
		d = &s.HoldMenus.Module
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: menuCopy(s.locale, "HoldTitle"),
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
		BuildCode: func() string { return d.source(s.locale) },
	}
}

func holdMenuCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 202, ID: holdMenuID, Name: menuCopy("zh-Hans", "HoldTitle"), ShortName: menuCopy("zh-Hans", "HoldTitle"), Purpose: menuCopy("zh-Hans", "HoldPurpose"), NavigationGroup: "基础控件", NavigationModule: "菜单", Category: "基础与动作", Topic: "menu", Guide: "menu", sourceFile: "menu_hold.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.holdMenuSections(), d.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.holdMenuSections() },
	}
}

type holdMenuCodeKey struct {
	language string
	disabled bool
}

func (d *holdMenuDemo) source(language string) string {
	cacheKey := holdMenuCodeKey{language, d.Disabled.Get()}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.store(cacheKey, fmt.Sprintf(`// model.Menus holds one *menu.ActionMenuState per original object and window.
// row is the mounted session row; right-click does not select it.

menu.ActionMenu(model.Menus[object.ID], menu.ActionMenuOptions{
    ObjectID: prop.Str(object.ID), Title: prop.Str(object.Title), TriggerLabel: prop.Str(object.ActionsLabel),
    Actions: func() []menu.ActionItem {
        return []menu.ActionItem{
            {ID: "rename", Label: %q, OnInvoke: requestRename},
            {ID: "pin", Label: %q, OnInvoke: requestPin},
            {ID: "delete", Label: %q, Danger: true, Section: 2,
                Disabled: %t, HoldDuration: 600 * time.Millisecond,
                OnInvoke: requestDelete}, // Original object ID, confirmation intent only.
        }
    },
}, row)`, menuCopy(language, "Rename"), menuCopy(language, "Pin"), menuCopy(language, "HoldDelete"), d.Disabled.Get()))
}
