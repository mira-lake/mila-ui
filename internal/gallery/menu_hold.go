package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const holdMenuID = "menu-session-hold"

type holdMenuDemo struct {
	Rows          [2]menu.ActionMenuState
	Current, Last string
	Disabled      bool
	code          exampleCodeCache[holdMenuCodeKey]
}
type holdMenuFamily struct{ Form, Module, Preview holdMenuDemo }

func newHoldMenuFamily() holdMenuFamily {
	return holdMenuFamily{
		Form:    holdMenuDemo{Current: "design"},
		Module:  holdMenuDemo{Current: "design"},
		Preview: holdMenuDemo{Current: "design"},
	}
}

func renderHoldMenu(c *ui.Context, d *holdMenuDemo) {
	language := c.Locale()
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(480).Gap(theme.SpaceInline).Children(func() {
		ui.Text(c, galleryText(language, "menuContextCurrent", map[string]any{"name": contextSessionName(language, d.Current)})).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		for i, id := range contextSessionIDs {
			c.Key(id)
			name := contextSessionName(language, id)
			row := button.StyleButton(c, ui.ButtonBase(c), button.Style{Variant: button.Quiet}).FillWidth().Height(44).MinWidth(0).Role(ui.RoleListItem).Label(name).OnClick(func() { d.Current = id })
			if d.Current == id {
				row.Background(c.Theme().Accent.Alpha(.12))
			}
			row.Children(func() {
				ui.Icon(c, icons.MessageSquare()).Size(theme.IconDefault, theme.IconDefault).AccessHidden(true)
				ui.Text(c, name).Grow(1).MinWidth(0).SingleLine()
				invoke := func(action string) func(string) {
					return func(originalID string) {
						d.Last = galleryText(language, "menuContextObjectIntent", map[string]any{"action": action, "name": contextSessionName(language, originalID)})
					}
				}
				menu.ActionMenu(c, &d.Rows[i], menu.ActionMenuOptions{ObjectID: id, Title: name, TriggerLabel: galleryText(language, "menuContextSessionActions", map[string]any{"name": name}), Actions: []menu.ActionItem{
					{ID: "rename", Label: menuCopy(language, "Rename"), Invoke: invoke(menuCopy(language, "Rename"))},
					{ID: "pin", Label: menuCopy(language, "Pin"), Invoke: invoke(menuCopy(language, "Pin"))},
					{ID: "delete", Label: menuCopy(language, "HoldDelete"), Danger: true, Section: 2, Disabled: d.Disabled, HoldDuration: 600 * time.Millisecond, Invoke: invoke(menuCopy(language, "Delete"))},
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
			Preview: func(c *ui.Context, _ float32) {
				renderHoldMenu(c, d)
			},
			Settings: func(c *ui.Context) {
				checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: menuCopy(c.Locale(), "HoldDisabled")})
			},
			Feedback: func(c *ui.Context) {
				text := menuCopy(c.Locale(), "HoldHint")
				if d.Last != "" {
					text = galleryText(c.Locale(), "menuIntent", map[string]any{"action": d.Last})
				}
				ui.Text(c, text).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(theme.TokensOf(c).Text.Secondary)
			},
		}},
		Code: d.source(s.locale),
	}
}

func holdMenuCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 202, ID: holdMenuID, Name: menuCopy("zh-Hans", "HoldTitle"), ShortName: menuCopy("zh-Hans", "HoldTitle"), Purpose: menuCopy("zh-Hans", "HoldPurpose"), NavigationGroup: "基础控件", NavigationModule: "菜单", Category: "基础与动作", Topic: "menu", Guide: "menu", sourceFile: "menu_hold.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.holdMenuSections(), d.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.holdMenuSections() },
	}
}

type holdMenuCodeKey struct {
	language string
	disabled bool
}

func (d *holdMenuDemo) source(language string) string {
	return d.code.get(holdMenuCodeKey{language, d.Disabled}, func() string {
		return fmt.Sprintf(`// model.Menus holds one *menu.ActionMenuState per original object and window.
// row is the current-build session row; right-click does not select it.
c.Key(object.ID)
menu.ActionMenu(c, model.Menus[object.ID], menu.ActionMenuOptions{
    ObjectID: object.ID, Title: object.Title, TriggerLabel: object.ActionsLabel,
    Actions: []menu.ActionItem{
        {ID: "rename", Label: %q, Invoke: requestRename},
        {ID: "pin", Label: %q, Invoke: requestPin},
        {ID: "delete", Label: %q, Danger: true, Section: 2,
            Disabled: %t, HoldDuration: 600 * time.Millisecond,
            Invoke: requestDelete}, // Original object ID, confirmation intent only.
    },
}, row)`, menuCopy(language, "Rename"), menuCopy(language, "Pin"), menuCopy(language, "HoldDelete"), d.Disabled)
	})
}
