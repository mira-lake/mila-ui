package menu_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSubmenuKeyboardReturn(t *testing.T) {
	for _, tc := range []struct {
		name              string
		key               ui.Key
		mods              ui.Modifiers
		search, root, rtl bool
	}{
		{name: "nested tab", key: ui.KeyTab},
		{name: "space release", key: ui.KeySpace},
		{name: "nested shift tab", key: ui.KeyTab, mods: ui.Shift},
		{name: "root pointer tab", key: ui.KeyTab, root: true},
		{name: "search tab", key: ui.KeyTab, search: true},
		{name: "search shift tab", key: ui.KeyTab, mods: ui.Shift, search: true},
		{name: "pointer escape", key: ui.KeyEscape},
		{name: "search clear pointer escape", key: ui.KeyEscape, search: true},
		{name: "pointer left", key: ui.KeyLeft},
		{name: "pointer right", key: ui.KeyRight, rtl: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			var trigger ui.Element
			var invoked bool
			more := menu.Entry{ID: "more", Label: "More", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "item", Label: "Item"}}}}}
			if tc.search {
				more.SearchPlaceholder = "Find"
			}
			mode := theme.AppearanceOptions{Mode: theme.AppearanceDark}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					trigger = menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{more}}}, menu.Options{Label: prop.Str("Actions"), Width: 200, OnAction: func(string) { invoked = true }})
				})
			}, testkit.WithSize(1200, 400), testkit.WithAppearanceOptions(mode), testkit.WithReduceMotion(true))
			tt := h.Tester
			if tc.rtl {
				tt.SetDirection(ui.RightToLeft)
				tt.Frame()
			}
			menuClick(t, tt, "Actions")
			parent := menuAccess(t, tt, ui.RoleMenuItem, "More").Bounds
			if tc.key == ui.KeySpace || tc.key == ui.KeyTab && !tc.root {
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeyRight)
				if tc.search {
					tt.Type("I")
					tt.Key(0, ui.KeyLeft)
					if !tt.Focused("Find") {
						t.Fatal("search lost focus on caret movement")
					}
				} else if !tt.Focused("Item") {
					t.Fatal("nested command did not get focus")
				}
			} else {
				tt.MoveTo(parent.Center())
				if tc.search {
					if !tt.Focused("Find") {
						t.Fatal("pointer submenu did not focus search")
					}
					tt.Type("I")
					clear := menuAccess(t, tt, ui.RoleButton, "")
					if clear.Name == "Actions" {
						t.Fatal("matched trigger instead of clear button")
					}
					field, ok := tt.Find("Find")
					if !ok {
						t.Fatal("missing search field")
					}
					tt.Drag(clear.Bounds.Center(), ui.Point{X: field.X + 4, Y: field.Center().Y})
					if !tt.Focused(clear.Name) {
						t.Fatal("clear button did not keep pointer focus")
					}
					if _, ok := tt.AccessByRole(ui.RoleButton, clear.Name); !ok {
						t.Fatal("drag off cleared search query")
					}
					if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
						tt.Key(0, ui.KeyEscape)
					}
				} else if !tc.root {
					tt.MoveTo(menuAccess(t, tt, ui.RoleMenuItem, "Item").Bounds.Center())
					if !tt.Focused("Item") {
						t.Fatal("pointer missed child")
					}
				}
			}
			if tc.key == ui.KeySpace {
				tt.KeyPress(0, ui.KeySpace)
				if invoked || !open.Peek() {
					t.Fatal("Space dispatched before release")
				}
				tt.KeyUp(0, ui.KeySpace)
			} else {
				tt.Key(tc.mods, tc.key)
			}
			if invoked != (tc.key == ui.KeySpace) {
				t.Fatalf("unexpected dispatch state %t", invoked)
			}
			if tc.key == ui.KeyTab || tc.key == ui.KeySpace {
				if open.Peek() || !trigger.Focused() || !trigger.FocusVisible() {
					t.Errorf("open=%t focused=%t visible=%t", open.Peek(), trigger.Focused(), trigger.FocusVisible())
				}
				return
			}
			if !open.Peek() || !tt.Focused("More") || tt.HasText("Item") {
				t.Fatal("did not return one level")
			}
			assertMenuRing(t, tt.Image(), parent, theme.NewAppearance(mode).Tokens())
		})
	}
}

func assertMenuRing(t *testing.T, img *image.RGBA, r ui.Rect, tok theme.Tokens) {
	t.Helper()
	x, y := int(r.Center().X), int(r.Y)
	ink := tok.Focus.Ring
	for i := -1; i <= int(tok.Focus.Width); i++ {
		p := img.RGBAAt(x, y+i)
		if (p.R == ink.R && p.G == ink.G && p.B == ink.B) != (i >= 0 && i < int(tok.Focus.Width)) {
			t.Errorf("row %v ring at offset %d = %v, want inset width %g ink %v", r, i, p, tok.Focus.Width, ink)
			return
		}
	}
}

func TestSubmenuInsetRingFollowsTheme(t *testing.T) {
	open := ui.NewSignal(false)
	app := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	children := []menu.MenuGroup{{Items: []menu.Entry{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}, {ID: "d", Label: "Delta"}}}}
	h := testkit.New(t, func() {
		theme.AdoptAppearance(app)
		menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "more", Label: "More", Children: children}}}}, menu.Options{Label: prop.Str("Actions"), Width: 224, MaxHeight: 92, OnAction: func(string) {}})
	}, testkit.WithSize(920, 500), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd)
	for _, hc := range []bool{false, true, false} {
		app.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: hc}))
		tt.Frame()
		if !tt.Focused("Delta") {
			t.Fatal("scroll lost focus")
		}
		assertMenuRing(t, tt.Image(), menuAccess(t, tt, ui.RoleMenuItem, "Delta").Bounds, app.Peek().Tokens())
	}
}

func TestSubmenuHoverThenKeyboardSibling(t *testing.T) {
	picked := ""
	open := ui.NewSignal(false)
	groups := []menu.MenuGroup{{Items: []menu.Entry{
		{ID: "move", Label: "Move", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "one", Label: "One"}}}}},
		{ID: "export", Label: "Export"},
	}}}
	h := testkit.New(t, func() {
		menu.DropdownMenu(open, groups, menu.Options{Width: 224, Label: prop.Str("Actions"), OnAction: func(id string) { picked = id }})
	}, testkit.WithSize(840, 400), testkit.WithReduceMotion(true))
	tt := h.Tester
	for _, tc := range []struct {
		key  ui.Key
		want string
	}{{ui.KeyEnter, "export"}, {ui.KeyEscape, ""}} {
		picked = ""
		menuClick(t, tt, "Actions")
		move := menuAccess(t, tt, ui.RoleMenuItem, "Move").Bounds
		tt.MoveTo(move.Center())
		if !tt.HasText("One") || !tt.Focused("Move") {
			t.Fatal("hover did not open branch")
		}
		tt.Key(0, ui.KeyDown)
		if !tt.Focused("Export") || tt.HasText("One") || menuAccess(t, tt, ui.RoleMenuItem, "Move").Expanded {
			t.Error("sibling retained previous branch")
		}
		tt.Key(0, tc.key)
		if open.Peek() || picked != tc.want {
			t.Fatalf("open=%t picked=%q", open.Peek(), picked)
		}
	}
}

// On the chevron's pointed side the ink is closest to the midline.
func assertMenuChevron(t *testing.T, img *image.RGBA, row ui.Rect, rtl, wantLeft bool) {
	t.Helper()
	// The 224 DIP panel has 7 DIP insets. The 14 DIP icon sits 10 DIP from the row edge.
	scale := row.W / 210
	center := row.X + row.W - 17*scale
	if rtl {
		center = row.X + 17*scale
	}
	y := int(row.Center().Y)
	bg := img.RGBAAt(int(row.Center().X), y)
	var left, right int
	for i := -int(7 * scale); i <= int(7*scale); i++ {
		for j := 0; j < int(7*scale); j++ {
			px := img.RGBAAt(int(center)+i, y+j)
			if absDiffU8Menu(px.R, bg.R)+absDiffU8Menu(px.G, bg.G)+absDiffU8Menu(px.B, bg.B) < 80 {
				continue
			}
			if i < 0 {
				left = max(left, j+1)
			} else {
				right = max(right, j+1)
			}
		}
	}
	if left == right || (left < right) != wantLeft {
		t.Errorf("chevron spans left=%d right=%d want left=%t for %v", left, right, wantLeft, row)
	}
}

func TestSubmenuActionTransfersFocus(t *testing.T) {
	open := ui.NewSignal(false)
	var editor ui.Element
	actions := []menu.MenuGroup{{Items: []menu.Entry{{ID: "edit", Label: "Edit"}}}}
	groups := []menu.MenuGroup{{Items: []menu.Entry{{ID: "more", Label: "More", Children: actions}}}}
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			menu.DropdownMenu(open, groups, menu.Options{
				Label: prop.Str("Actions"), Width: 224,
				OnAction: func(string) { editor.Focus() },
			})
			editor = ui.TextInput(ui.NewSignal("")).Label("Editor")
		})
	}, testkit.WithSize(860, 400), testkit.WithReduceMotion(true))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if open.Peek() || !editor.Focused() {
		t.Fatal("menu overrode the command's focus destination")
	}
}
