package gallery

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

var identityMenuIDs = [2]string{"menu-team", "menu-account"}

type identityMenuDemo struct {
	Open, Disabled  *ui.Signal[bool]
	AccountID, Last *ui.Signal[string]
}

type identityMenuFamily struct{ Forms, Modules, Previews [2]identityMenuDemo }

func identityMenuCopy(language, key string) string { return galleryText(language, "menuIdentity"+key) }

func (d *identityMenuDemo) init() {
	if d.Open != nil {
		return
	}
	d.Open, d.Disabled = ui.NewSignal(false), ui.NewSignal(false)
	d.AccountID, d.Last = ui.NewSignal(""), ui.NewSignal("")
}

func identityMenuConfig(language string, index int, d *identityMenuDemo) ([]menu.MenuGroup, menu.Options) {
	copy := func(key string) string { return identityMenuCopy(language, key) }
	identity := &menu.MenuIdentity{Name: copy("Team"), Detail: "studio@example.com", Avatar: badge.AvatarItem{Monogram: "S", Background: style.Hex("#dce7f5"), Foreground: style.Hex("#315a88"), Shape: badge.AvatarTile}}
	idFn := func() *menu.MenuIdentity { return identity }
	o := menu.Options{Label: prop.Str(copy("TeamActions")), TriggerIdentity: idFn, HeaderIdentity: idFn, Width: 288, MaxHeight: 440}
	if index == 0 {
		return []menu.MenuGroup{
			{ID: "workspace", Items: []menu.Entry{
				{ID: "overview", Label: copy("Overview"), Icon: icons.LayoutDashboard()},
				{ID: "projects", Label: copy("Projects"), Icon: icons.Folder()},
				{ID: "messages", Label: copy("Messages"), Icon: icons.MessageSquare(), Badge: &badge.Item{Count: 12, Tone: badge.Neutral}},
				{ID: "members", Label: copy("Members"), Icon: icons.Users()},
			}},
			{ID: "settings", Label: copy("Workspace"), Items: []menu.Entry{
				{ID: "settings", Label: copy("Settings"), Icon: icons.Settings()},
				{ID: "billing", Label: copy("Billing"), Description: copy("Plan"), Icon: icons.CreditCard()},
			}},
		}, o
	}
	names := []string{"Ada Morgan", "Sam Rivera", "Lin Chen"}
	ids := []string{"ada", "sam", "lin"}
	backgrounds := []style.Color{style.Hex("#e9dfd5"), style.Hex("#dfebdc"), style.Hex("#e8e0f2")}
	items := make([]menu.Entry, len(ids))
	for i, id := range ids {
		avatar := &badge.AvatarItem{Name: names[i], Background: backgrounds[i]}
		items[i] = menu.Entry{ID: id, Label: names[i], Description: strings.ToLower(strings.Fields(names[i])[0]) + "@example.com", Avatar: avatar}
	}
	o.Label = prop.Str(copy("AccountActions"))
	footer := []menu.MenuFooterAction{{ID: "add", Label: copy("Add"), Icon: icons.Plus()}, {ID: "manage", Label: copy("Manage"), Icon: icons.Settings()}}
	o.Footer = func() []menu.MenuFooterAction { return footer }
	return []menu.MenuGroup{{ID: "accounts", Label: copy("Accounts"), Items: items}}, o
}

func renderIdentityMenu(index int, d *identityMenuDemo) {
	c := ui.Current()
	d.init()
	ui.DynamicOn(c.Locale, func(language string) {
		groups, o := identityMenuConfig(language, index, d)
		if index == 1 {
			items := groups[0].Items
			for i, item := range items {
				items[i].Selected = ui.NewMemo(func() bool { id := d.AccountID.Get(); return id == item.ID || (i == 0 && id == "") })
			}
			identity := ui.NewMemo(func() *menu.MenuIdentity {
				selected := items[0]
				for _, item := range items {
					if item.Selected.Get() {
						selected = item
						break
					}
				}
				return &menu.MenuIdentity{Name: selected.Label, Detail: identityMenuCopy(language, "Personal"), Avatar: *selected.Avatar}
			})
			o.TriggerIdentity, o.HeaderIdentity = identity.Get, identity.Get
		}
		o.OnAction = func(id string) {
			for _, group := range groups {
				for _, entry := range group.Items {
					if entry.ID == id {
						if entry.Selected != nil {
							d.AccountID.Set(id)
						}
						d.Last.Set(entry.Label)
						return
					}
				}
			}
			// Footer actions disclose a local choice; the host owns destination routing.
			if o.Footer != nil {
				for _, action := range o.Footer() {
					if action.ID == id {
						d.Last.Set(action.Label)
					}
				}
			}
		}
		ui.Row().Children(func() {
			menu.DropdownMenu(d.Open, groups, o).Disabled(d.Disabled.Get)
		})
	})
}

func (s *State) identityMenuSections(index int) documentDetail {
	d := &s.IdentityMenus.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.IdentityMenus.Modules[index]
	}
	d.init()
	code := "Menu-09"
	if index == 1 {
		code = "Menu-10"
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: menuCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MinHeight(100), style.Padding(12, 0), style.Justify(style.Center), style.Align(style.Center)).Children(func() { renderIdentityMenu(index, d) })
			},
			Settings: func() {
				c := ui.Current()
				checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return menuCopy(c.Locale(), "Disabled") }})
			},
			Feedback: func() {
				c := ui.Current()
				ui.Show(textDiffers(d.Last, ""), func() {
					ui.Text(func() string { return galleryText(c.Locale(), "menuIntent", map[string]any{"action": d.Last.Get()}) }).Role(ui.RoleStatus)
				})
			},
		}},
		Code: compiledExample(code),
	}
}

func identityMenuCatalogEntry(index int) CatalogEntry {
	key := []string{"Team", "Account"}[index]
	return CatalogEntry{Index: 733 + index, ID: identityMenuIDs[index], Name: identityMenuCopy("zh-Hans", key+"Title"), ShortName: identityMenuCopy("zh-Hans", key+"Title"), Purpose: identityMenuCopy("zh-Hans", key+"Purpose"), NavigationGroup: "基础控件", NavigationModule: "菜单", Category: "基础与动作", Topic: "menu", Guide: "menu", sourceFile: "menu_identity.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.identityMenuSections(index) },
	}
}
