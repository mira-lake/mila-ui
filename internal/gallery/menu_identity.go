package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
)

var identityMenuIDs = [2]string{"menu-team", "menu-account"}

type identityMenuDemo struct {
	Open, Disabled  bool
	AccountID, Last string
	code            exampleCodeCache[identityMenuCodeKey]
}

type identityMenuCodeKey struct {
	language string
	index    int
	disabled bool
}

type identityMenuFamily struct{ Forms, Previews [2]identityMenuDemo }

func identityMenuCopy(language, key string) string { return galleryText(language, "menuIdentity"+key) }

func identityMenuConfig(language string, index int, d *identityMenuDemo) ([]menu.MenuGroup, menu.MenuOptions) {
	copy := func(key string) string { return identityMenuCopy(language, key) }
	identity := &menu.MenuIdentity{Name: copy("Team"), Detail: "studio@example.com", Avatar: badge.PresenceAvatarOptions{Monogram: "S", Background: ui.Hex("#dce7f5"), Foreground: ui.Hex("#315a88"), Shape: badge.AvatarTile}}
	o := menu.MenuOptions{Label: copy("TeamActions"), TriggerIdentity: identity, HeaderIdentity: identity, Width: 288, MaxHeight: 440}
	o.Trigger.Style.Disabled = d.Disabled
	if index == 0 {
		return []menu.MenuGroup{
			{ID: "workspace", Items: []menu.MenuEntry{
				{ID: "overview", Label: copy("Overview"), Icon: icons.LayoutDashboard()},
				{ID: "projects", Label: copy("Projects"), Icon: icons.Folder()},
				{ID: "messages", Label: copy("Messages"), Icon: icons.MessageSquare(), Badge: &badge.BadgeOptions{Count: 12, Tone: badge.BadgeNeutral}},
				{ID: "members", Label: copy("Members"), Icon: icons.Users()},
			}},
			{ID: "settings", Label: copy("Workspace"), Items: []menu.MenuEntry{
				{ID: "settings", Label: copy("Settings"), Icon: icons.Settings()},
				{ID: "billing", Label: copy("Billing"), Description: copy("Plan"), Icon: icons.CreditCard()},
			}},
		}, o
	}
	names := []string{"Ada Morgan", "Sam Rivera", "Lin Chen"}
	ids := []string{"ada", "sam", "lin"}
	backgrounds := []ui.Color{ui.Hex("#e9dfd5"), ui.Hex("#dfebdc"), ui.Hex("#e8e0f2")}
	selected := 0
	for i, id := range ids {
		if d.AccountID == id {
			selected = i
		}
	}
	items := make([]menu.MenuEntry, len(ids))
	for i, id := range ids {
		chosen := i == selected
		avatar := &badge.PresenceAvatarOptions{Name: names[i], Background: backgrounds[i]}
		items[i] = menu.MenuEntry{ID: id, Label: names[i], Description: strings.ToLower(strings.Fields(names[i])[0]) + "@example.com", Avatar: avatar, Selected: &chosen}
	}
	identity = &menu.MenuIdentity{Name: names[selected], Detail: copy("Personal"), Avatar: *items[selected].Avatar}
	o.Label, o.TriggerIdentity, o.HeaderIdentity = copy("AccountActions"), identity, identity
	o.Footer = []menu.MenuFooterAction{{ID: "add", Label: copy("Add"), Icon: icons.Plus()}, {ID: "manage", Label: copy("Manage"), Icon: icons.Settings()}}
	return []menu.MenuGroup{{ID: "accounts", Label: copy("Accounts"), Items: items}}, o
}

func renderIdentityMenu(c *ui.Context, index int, d *identityMenuDemo) {
	groups, o := identityMenuConfig(c.Locale(), index, d)
	o.OnAction = func(id string) {
		for _, group := range groups {
			for _, entry := range group.Items {
				if entry.ID == id {
					if entry.Selected != nil {
						d.AccountID = id
					}
					d.Last = entry.Label
					return
				}
			}
		}
		// Footer actions disclose a local choice; the host owns destination routing.
		for _, action := range o.Footer {
			if action.ID == id {
				d.Last = action.Label
			}
		}
	}
	ui.Row(c).Children(func() {
		c.Key(identityMenuIDs[index])
		menu.DropdownMenu(c, &d.Open, groups, o)
	})
}

func identityAvatarSource(a badge.PresenceAvatarOptions) string {
	shape := "badge.AvatarCircle"
	if a.Shape == badge.AvatarTile {
		shape = "badge.AvatarTile"
	}
	return fmt.Sprintf("badge.PresenceAvatarOptions{Name: %q, Monogram: %q, Background: ui.RGBA(%d, %d, %d, %g), Foreground: ui.RGBA(%d, %d, %d, %g), Shape: %s}", a.Name, a.Monogram, a.Background.R, a.Background.G, a.Background.B, float32(a.Background.A)/255, a.Foreground.R, a.Foreground.G, a.Foreground.B, float32(a.Foreground.A)/255, shape)
}

func identitySource(identity *menu.MenuIdentity) string {
	return fmt.Sprintf("&menu.MenuIdentity{Name: %q, Detail: %q, Avatar: %s}", identity.Name, identity.Detail, identityAvatarSource(identity.Avatar))
}

func identityMenuCode(language string, index int, d *identityMenuDemo) string {
	return d.code.get(identityMenuCodeKey{language, index, d.Disabled}, func() string {
		return buildIdentityMenuCode(language, index, d)
	})
}

func buildIdentityMenuCode(language string, index int, d *identityMenuDemo) string {
	groups, o := identityMenuConfig(language, index, d)
	var b strings.Builder
	b.WriteString("// Retain model.Open and model.AccountID per window.\nc.Key(\"identity-menu\")\n")
	for _, group := range groups {
		for _, e := range group.Items {
			if e.Selected != nil {
				if e.ID == "ada" {
					b.WriteString("selected_ada := model.AccountID == \"\" || model.AccountID == \"ada\"\n")
				} else {
					fmt.Fprintf(&b, "selected_%s := model.AccountID == %q\n", e.ID, e.ID)
				}
			}
		}
	}
	if index == 1 {
		for i, entry := range groups[0].Items {
			identity := &menu.MenuIdentity{Name: entry.Label, Detail: identityMenuCopy(language, "Personal"), Avatar: *entry.Avatar}
			if i == 0 {
				fmt.Fprintf(&b, "identity := %s\n", identitySource(identity))
			} else {
				fmt.Fprintf(&b, "if model.AccountID == %q { identity = %s }\n", entry.ID, identitySource(identity))
			}
		}
	} else {
		fmt.Fprintf(&b, "identity := %s\n", identitySource(o.TriggerIdentity))
	}
	b.WriteString("groups := []menu.MenuGroup{\n")
	for _, group := range groups {
		fmt.Fprintf(&b, "{ID: %q, Label: %q, Items: []menu.MenuEntry{\n", group.ID, group.Label)
		for _, e := range group.Items {
			fmt.Fprintf(&b, "{ID: %q, Label: %q, Description: %q", e.ID, e.Label, e.Description)
			if e.Icon != nil {
				fmt.Fprintf(&b, ", Icon: icons.Must(%q)", map[string]string{"overview": "layout-dashboard", "projects": "folder", "messages": "message-square", "members": "users", "settings": "settings", "billing": "credit-card"}[e.ID])
			}
			if e.Avatar != nil {
				fmt.Fprintf(&b, ", Avatar: &%s, Selected: &selected_%s", identityAvatarSource(*e.Avatar), e.ID)
			}
			if e.Badge != nil {
				fmt.Fprintf(&b, ", Badge: &badge.BadgeOptions{Count: %d, Tone: badge.BadgeNeutral}", e.Badge.Count)
			}
			b.WriteString("},\n")
		}
		b.WriteString("}},\n")
	}
	b.WriteString("}\n")
	fmt.Fprintf(&b, "menu.DropdownMenu(c, &model.Open, groups, menu.MenuOptions{\nLabel: %q, TriggerIdentity: identity, HeaderIdentity: identity, Width: 288, MaxHeight: 440,\nTrigger: button.ButtonOptions{Style: button.ButtonStyle{Disabled: %t}},\n", o.Label, d.Disabled)
	if len(o.Footer) > 0 {
		fmt.Fprintf(&b, "Footer: []menu.MenuFooterAction{{ID: \"add\", Label: %q, Icon: icons.Plus()}, {ID: \"manage\", Label: %q, Icon: icons.Settings()}},\n", o.Footer[0].Label, o.Footer[1].Label)
	}
	b.WriteString("OnAction: func(id string) {\n")
	if index == 1 {
		b.WriteString("    switch id { case \"ada\", \"sam\", \"lin\": model.AccountID = id }\n")
	}
	b.WriteString("    requestedAction(id) // Host owns navigation and execution.\n},\n})")
	return b.String()
}

func (s *State) identityMenuSections(index int) []documentSection {
	d := &s.IdentityMenus.Forms[index]
	return []documentSection{{ID: "usage", Title: menuCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		s.documentExample(c, documentExampleOptions{ID: identityMenuIDs[index], Label: menuCopy(c.Locale(), "Usage"), Code: identityMenuCode(c.Locale(), index, d), Preview: func() {
			ui.Column(c).FillWidth().MinHeight(100).Padding(12, 0).Justify(ui.Center).AlignItems(ui.Center).Children(func() { renderIdentityMenu(c, index, d) })
		}, Settings: func() {
			checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: menuCopy(c.Locale(), "Disabled")})
		}, Feedback: func() {
			if d.Last != "" {
				ui.Text(c, galleryText(c.Locale(), "menuIntent", map[string]any{"action": d.Last})).Role(ui.RoleStatus)
			}
		}})
	}}}
}

func identityMenuCatalogEntry(index int) CatalogEntry {
	key := []string{"Team", "Account"}[index]
	return CatalogEntry{Index: 733 + index, ID: identityMenuIDs[index], Name: identityMenuCopy("zh-Hans", key+"Title"), ShortName: identityMenuCopy("zh-Hans", key+"Title"), Purpose: identityMenuCopy("zh-Hans", key+"Purpose"), NavigationGroup: "基础控件", NavigationModule: "菜单", Category: "基础与动作", Doc: "docs/components/menu.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.identityMenuSections(index) {
				c.Key(section.ID)
				section.Body(c, size.ContentWidth)
			}
		},
		sections: func(s *State) []documentSection { return s.identityMenuSections(index) },
	}
}
