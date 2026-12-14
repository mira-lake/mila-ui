package gallery

import (
	"fmt"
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
	code            exampleCodeCache
}

type identityMenuCodeKey struct {
	language string
	index    int
	disabled bool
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
				{ID: "messages", Label: copy("Messages"), Icon: icons.MessageSquare(), Badge: &badge.Item{Count: 12, Tone: badge.BadgeNeutral}},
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
	language := c.Locale()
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
}

func identityAvatarSource(a badge.AvatarItem) string {
	shape := "badge.AvatarCircle"
	if a.Shape == badge.AvatarTile {
		shape = "badge.AvatarTile"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "badge.AvatarItem{Name: %q, Monogram: %q, Shape: %s", a.Name, a.Monogram, shape)
	color := func(field string, c style.Color) {
		if c.IsSet() {
			fmt.Fprintf(&b, ", %s: style.RGBA(%d, %d, %d, %g)", field, c.R, c.G, c.B, float32(c.A)/255)
		}
	}
	color("Background", a.Background)
	color("Foreground", a.Foreground)
	b.WriteString("}")
	return b.String()
}

func identitySource(identity *menu.MenuIdentity) string {
	return fmt.Sprintf("&menu.MenuIdentity{Name: %q, Detail: %q, Avatar: %s}", identity.Name, identity.Detail, identityAvatarSource(identity.Avatar))
}

func identityMenuCode(language string, index int, d *identityMenuDemo) string {
	d.init()
	cacheKey := identityMenuCodeKey{language, index, d.Disabled.Get()}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.store(cacheKey, buildIdentityMenuCode(language, index, d))
}

func buildIdentityMenuCode(language string, index int, d *identityMenuDemo) string {
	groups, o := identityMenuConfig(language, index, d)
	var b strings.Builder
	b.WriteString("// Initialize model.Open with ui.NewSignal(false).\n")
	if index == 1 {
		b.WriteString("// model.AccountID is a string signal. An empty ID selects the first account.\n")
		for i, entry := range groups[0].Items {
			fmt.Fprintf(&b, "selected_%s := ui.NewMemo(func() bool { return model.AccountID.Get() == %q", entry.ID, entry.ID)
			if i == 0 {
				b.WriteString(" || model.AccountID.Get() == \"\"")
			}
			b.WriteString(" })\n")
		}
		b.WriteString("identity := ui.NewMemo(func() *menu.MenuIdentity {\n    switch model.AccountID.Get() {\n")
		for i, entry := range groups[0].Items {
			identity := &menu.MenuIdentity{Name: entry.Label, Detail: identityMenuCopy(language, "Personal"), Avatar: *entry.Avatar}
			if i == 0 {
				b.WriteString("    default: ")
			} else {
				fmt.Fprintf(&b, "    case %q: ", entry.ID)
			}
			fmt.Fprintf(&b, "return %s\n", identitySource(identity))
		}
		b.WriteString("    }\n})\n")
	} else {
		fmt.Fprintf(&b, "identity := %s\n", identitySource(o.TriggerIdentity()))
	}
	b.WriteString("groups := []menu.MenuGroup{\n")
	for _, group := range groups {
		fmt.Fprintf(&b, "{ID: %q, Label: %q, Items: []menu.Entry{\n", group.ID, group.Label)
		for _, e := range group.Items {
			fmt.Fprintf(&b, "{ID: %q, Label: %q, Description: %q", e.ID, e.Label, e.Description)
			if e.Icon != nil {
				fmt.Fprintf(&b, ", Icon: %s", iconSource(e.Icon))
			}
			if e.Avatar != nil {
				fmt.Fprintf(&b, ", Avatar: &%s, Selected: selected_%s", identityAvatarSource(*e.Avatar), e.ID)
			}
			if e.Badge != nil {
				fmt.Fprintf(&b, ", Badge: &badge.Item{Count: %d, Tone: badge.BadgeNeutral}", e.Badge.Count)
			}
			b.WriteString("},\n")
		}
		b.WriteString("}},\n")
	}
	b.WriteString("}\n")
	identityFields := "TriggerIdentity: func() *menu.MenuIdentity { return identity }, HeaderIdentity: func() *menu.MenuIdentity { return identity }"
	if index == 1 {
		identityFields = "TriggerIdentity: identity.Get, HeaderIdentity: identity.Get"
	}
	fmt.Fprintf(&b, "menu.DropdownMenu(model.Open, groups, menu.Options{\nLabel: prop.Str(%q), %s, Width: 288, MaxHeight: 440,\n", prop.ReadText(o.Label), identityFields)
	if o.Footer != nil {
		if footer := o.Footer(); len(footer) > 0 {
			fmt.Fprintf(&b, "Footer: func() []menu.MenuFooterAction { return []menu.MenuFooterAction{{ID: \"add\", Label: %q, Icon: icons.Plus()}, {ID: \"manage\", Label: %q, Icon: icons.Settings()}} },\n", footer[0].Label, footer[1].Label)
		}
	}
	b.WriteString("OnAction: func(id string) {\n")
	if index == 1 {
		b.WriteString("    switch id { case \"ada\", \"sam\", \"lin\": model.AccountID.Set(id) }\n")
	}
	fmt.Fprintf(&b, "    requestedAction(id) // Host owns navigation and execution.\n},\n}).Disabled(%t)", d.Disabled.Get())
	return b.String()
}

func (s *State) identityMenuSections(index int) documentDetail {
	d := &s.IdentityMenus.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.IdentityMenus.Modules[index]
	}
	d.init()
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
		BuildCode: func() string { return identityMenuCode(s.locale, index, d) },
	}
}

func identityMenuCatalogEntry(index int) CatalogEntry {
	key := []string{"Team", "Account"}[index]
	return CatalogEntry{Index: 733 + index, ID: identityMenuIDs[index], Name: identityMenuCopy("zh-Hans", key+"Title"), ShortName: identityMenuCopy("zh-Hans", key+"Title"), Purpose: identityMenuCopy("zh-Hans", key+"Purpose"), NavigationGroup: "基础控件", NavigationModule: "菜单", Category: "基础与动作", Topic: "menu", Guide: "menu", sourceFile: "menu_identity.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.identityMenuSections(index), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.identityMenuSections(index) },
	}
}
