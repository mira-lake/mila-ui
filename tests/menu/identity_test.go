package menu_test

import (
	"image/color"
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

func TestIdentityMenuPointerAndKeyboardAlongsideSelection(t *testing.T) {
	custom := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	custom.Theme.FocusRingWidth = 0
	for _, app := range []*theme.Appearance{
		theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}),
		theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}),
		theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}),
		custom,
	} {
		mode := app.Options.Mode
		tt := testkit.New(t, func() {
			theme.AdoptAppearance(app)
			var items []menu.Entry
			for _, id := range []string{"Current", "Pointed", "Next"} {
				items = append(items, menu.Entry{ID: id, Label: id, Avatar: &badge.AvatarItem{Name: id}, Selected: ui.NewSignal(id == "Current")})
			}
			menu.DropdownMenu(ui.NewSignal(true), []menu.MenuGroup{{Items: items}}, menu.Options{
				Label: prop.Str("Accounts"), OnAction: func(string) { t.Fatal("navigation dispatched an action") },
			})
		}, testkit.WithoutTheme(), testkit.WithSize(500, 400)).Tester
		row := func(name string) ui.AccessInfo { return menuAccess(t, tt, ui.RoleMenuItemRadio, name) }
		pointed, next := row("Pointed").Bounds, row("Next").Bounds
		edge := func(r ui.Rect) color.RGBA { return tt.Image().RGBAAt(int(r.Center().X), int(r.Y)) }
		idle := edge(pointed)
		tt.MoveTo(pointed.Center())
		if !row("Pointed").Focused || edge(pointed) == idle {
			t.Fatalf("%s: pointer did not highlight account", mode)
		}
		tt.Key(0, ui.KeyDown)
		if !row("Current").Checked || !row("Next").Focused || row("Next").Bounds != next ||
			edge(next) == idle || edge(pointed) == idle || edge(next) == edge(pointed) {
			t.Fatalf("%s: account states not distinct: idle=%v hover=%v focus=%v", mode, idle, edge(pointed), edge(next))
		}
		tok := app.Tokens()
		width := int(app.Theme.FocusRingWidth)
		if width <= 0 {
			width = int(theme.BorderWidthStrong)
		}
		img := tt.Image()
		x, y := int(next.Center().X), int(next.Y)
		for i := 0; i < width; i++ {
			if got := img.RGBAAt(x, y+i); menuColorDist(got, tok.Focus.Ring) != 0 {
				t.Fatalf("%s: focus edge at inset %d = %v, want %v for %d DIP", mode, i, got, tok.Focus.Ring, width)
			}
		}
		if got, want := img.RGBAAt(x, y+width), img.RGBAAt(x, y+width+2); got != want || menuColorDist(got, tok.Focus.Ring) == 0 {
			t.Fatalf("%s: inside %d DIP ring got %v, want row fill %v", mode, width, got, want)
		}
		tt.MoveTo(ui.Point{X: 460, Y: 360})
		if edge(pointed) != idle || !row("Next").Focused {
			t.Fatalf("%s: leaving the row did not clear just the pointer feedback", mode)
		}
	}
}

func TestIdentityMenuPointerDescriptionContrast(t *testing.T) {
	for _, tc := range testkit.DarkMenuAppearances() {
		t.Run(tc.Name, func(t *testing.T) {
			h := testkit.New(t, func() {
				items := []menu.Entry{
					{ID: "current", Label: "Current", Avatar: &badge.AvatarItem{Name: "Current"}, Selected: ui.NewSignal(true)},
					{ID: "other", Label: "Other", Description: "MMMWWW", Avatar: &badge.AvatarItem{Name: "Other"}, Selected: ui.NewSignal(false)},
				}
				menu.DropdownMenu(ui.NewSignal(true), []menu.MenuGroup{{Items: items}}, menu.Options{Label: prop.Str("Accounts"), OnAction: func(string) {}})
			}, testkit.WithAppearanceOptions(tc.Opts), testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
			row := menuAccess(t, h.Tester, ui.RoleMenuItemRadio, "Other").Bounds
			h.MoveTo(row.Center())
			h.Key(0, ui.KeyHome)
			if !menuAccess(t, h.Tester, ui.RoleMenuItemRadio, "Current").Focused {
				t.Fatal("keyboard focus did not move to the first row")
			}
			bg := h.Image().RGBAAt(int(row.X+6), int(row.Center().Y))
			if want := h.Tokens().Peek().MenuRowSurface(false, true, false); !testkit.ColorNear(bg, want) {
				t.Errorf("hover = %v, want %v", bg, want)
			}
			h.AssertTextContrast("MMMWWW", bg, theme.ContrastNormalText)
		})
	}
}
