package menu_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestIdentityMenuSelectionFooterAndFocus(t *testing.T) {
	for _, width := range []int{360, 700} {
		open, account, calls := false, "ada", 0
		last := ""
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Padding(20).Children(func() {
				ada, sam := account == "ada", account == "sam"
				identity := &menu.MenuIdentity{Name: account, Detail: "Personal workspace"}
				menu.DropdownMenu(c, &open, []menu.MenuGroup{{ID: "accounts", Label: "Your accounts", Items: []menu.MenuEntry{
					{ID: "ada", Label: "Ada Morgan", Avatar: &badge.PresenceAvatarOptions{Name: "Ada Morgan"}, Selected: &ada},
					{ID: "sam", Label: "Sam Rivera", Description: "sam@example.com", Avatar: &badge.PresenceAvatarOptions{Name: "Sam Rivera"}, Selected: &sam},
				}}}, menu.MenuOptions{Label: "Switch account", TriggerIdentity: identity, HeaderIdentity: identity, Footer: []menu.MenuFooterAction{{ID: "add", Label: "Add account", Disabled: true}, {ID: "manage", Label: "Manage"}}, OnAction: func(id string) {
					calls++
					last = id
					if id == "ada" || id == "sam" {
						account = id
					}
				}})
			})
		}, width, 560)
		menuClick(t, tt, "Switch account")
		if calls != 0 || !menuAccess(t, tt, ui.RoleMenuItemRadio, "Ada Morgan").Checked {
			t.Fatal("opening changed selection")
		}
		ada := menuAccess(t, tt, ui.RoleMenuItemRadio, "Ada Morgan").Bounds
		sam := menuAccess(t, tt, ui.RoleMenuItemRadio, "Sam Rivera").Bounds
		manage := menuAccess(t, tt, ui.RoleMenuItem, "Manage").Bounds
		if ada.X != sam.X || ada.W != sam.W || sam.H < 44 || manage.X < 0 || manage.X+manage.W > float32(width) {
			t.Fatalf("identity row/footer geometry: %v %v %v", ada, sam, manage)
		}
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		if account != "sam" || calls != 1 || open || !tt.Focused("Switch account") {
			t.Fatal("radio action/focus")
		}
		menuClick(t, tt, "Switch account")
		if !menuAccess(t, tt, ui.RoleMenuItemRadio, "Sam Rivera").Checked {
			t.Fatal("host selection not reflected")
		}
		tt.Key(0, ui.KeyEnd)
		tt.Key(0, ui.KeyEnter)
		if last != "manage" || calls != 2 || open || account != "sam" {
			t.Fatal("footer action changed account or stayed open")
		}
		menuClick(t, tt, "Switch account")
		tt.Key(0, ui.KeyEscape)
		if open || calls != 2 || !tt.Focused("Switch account") {
			t.Fatal("dismissal/focus")
		}
	}
}

func TestIdentityRadioAndAvatarDescriptionAreHostOwned(t *testing.T) {
	open, selected := true, false
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		menu.DropdownMenu(c, &open, []menu.MenuGroup{{ID: "people", Items: []menu.MenuEntry{{ID: "sam", Label: "Sam", Selected: &selected, Avatar: &badge.PresenceAvatarOptions{Name: "Sam", Presence: badge.PresenceOnline, StatusLabel: "Available"}}}}}, menu.MenuOptions{Label: "People", OnAction: func(string) { calls++ }})
	}, 500, 400)
	if menuAccess(t, tt, ui.RoleMenuItemRadio, "Sam").Description != "Available" {
		t.Fatal("avatar status lost")
	}
	menuClick(t, tt, "Sam")
	if selected || calls != 1 {
		t.Fatal("component changed authoritative radio state")
	}
}
