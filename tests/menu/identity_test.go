package menu_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestIdentityMenuSelectionFooterAndFocus(t *testing.T) {
	for _, width := range []float32{360, 700} {
		open := ui.NewSignal(false)
		account := ui.NewSignal("ada")
		calls := 0
		last := ""
		adaSel := ui.NewMemo(func() bool { return account.Get() == "ada" })
		samSel := ui.NewMemo(func() bool { return account.Get() == "sam" })
		readIdentity := func() *menu.MenuIdentity {
			return &menu.MenuIdentity{Name: account.Get(), Detail: "Personal workspace"}
		}

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(20)).Children(func() {
				menu.DropdownMenu(open, []menu.MenuGroup{{ID: "accounts", Label: "Your accounts", Items: []menu.Entry{
					{ID: "ada", Label: "Ada Morgan", Avatar: &badge.AvatarItem{Name: "Ada Morgan"}, Selected: adaSel},
					{ID: "sam", Label: "Sam Rivera", Description: "sam@example.com", Avatar: &badge.AvatarItem{Name: "Sam Rivera"}, Selected: samSel},
				}}}, menu.Options{
					Label:           prop.Str("Switch account"),
					TriggerIdentity: readIdentity,
					HeaderIdentity:  readIdentity,
					Footer: func() []menu.MenuFooterAction {
						return []menu.MenuFooterAction{{ID: "add", Label: "Add account", Disabled: true}, {ID: "manage", Label: "Manage"}}
					},
					OnAction: func(id string) {
						calls++
						last = id
						if id == "ada" || id == "sam" {
							account.Set(id)
						}
					},
				})
			})
		}, testkit.WithSize(width, 560), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester

		menuClick(t, tt, "Switch account")
		if calls != 0 || !menuAccess(t, tt, ui.RoleMenuItemRadio, "Ada Morgan").Checked {
			t.Fatal("opening changed selection")
		}
		ada := menuAccess(t, tt, ui.RoleMenuItemRadio, "Ada Morgan").Bounds
		sam := menuAccess(t, tt, ui.RoleMenuItemRadio, "Sam Rivera").Bounds
		manage := menuAccess(t, tt, ui.RoleMenuItem, "Manage").Bounds
		if ada.X != sam.X || ada.W != sam.W || sam.H < 44 || manage.X < 0 || manage.X+manage.W > width {
			t.Fatalf("identity row/footer geometry: %v %v %v", ada, sam, manage)
		}
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		if account.Peek() != "sam" || calls != 1 || open.Peek() || !tt.Focused("Switch account") {
			t.Fatal("radio action/focus")
		}
		menuClick(t, tt, "Switch account")
		if !menuAccess(t, tt, ui.RoleMenuItemRadio, "Sam Rivera").Checked {
			t.Fatal("host selection not reflected")
		}
		tt.Key(0, ui.KeyEnd)
		tt.Key(0, ui.KeyEnter)
		if last != "manage" || calls != 2 || open.Peek() || account.Peek() != "sam" {
			t.Fatal("footer action changed account or stayed open")
		}
		menuClick(t, tt, "Switch account")
		tt.Key(0, ui.KeyEscape)
		if open.Peek() || calls != 2 || !tt.Focused("Switch account") {
			t.Fatal("dismissal/focus")
		}
	}
}

func TestIdentityRadioAndAvatarDescriptionAreHostOwned(t *testing.T) {
	open := ui.NewSignal(true)
	selected := ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		menu.DropdownMenu(open, []menu.MenuGroup{{ID: "people", Items: []menu.Entry{{
			ID:       "sam",
			Label:    "Sam",
			Selected: selected,
			Avatar:   &badge.AvatarItem{Name: "Sam", Presence: badge.PresenceOnline, StatusLabel: "Available"},
		}}}}, menu.Options{Label: prop.Str("People"), OnAction: func(string) { calls++ }})
	}, testkit.WithSize(500, 400))
	tt := h.Tester
	if menuAccess(t, tt, ui.RoleMenuItemRadio, "Sam").Description != "Available" {
		t.Fatal("avatar status lost")
	}
	menuClick(t, tt, "Sam")
	if selected.Peek() || calls != 1 {
		t.Fatal("component changed authoritative radio state")
	}
}
