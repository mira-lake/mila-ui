package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMenuCatalogFormsAndUsage(t *testing.T) {
	for index, id := range menuIDs {
		e, ok := LookupCatalogID(id)
		if !ok || e.Legacy || e.Index != 145+index || navigationGroup(e) == pendingGroup {
			t.Fatal(id)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
			tt := newGalleryTester(t, s.View, float32(width), 844)
			key := "Disabled"
			if index == 8 || index == 10 {
				key = "ShowHints"
			}
			if err := tt.Click(menuCopy("zh-Hans", key)); err != nil {
				t.Fatal(err)
			}
			d := &s.Menus.Forms[index]
			if index == 8 || index == 10 {
				if d.ShowHints.Peek() || !s.Menus.Previews[index].ShowHints.Peek() {
					t.Fatal("hint settings leaked")
				}
			} else if !d.Disabled.Peek() || s.Menus.Previews[index].Disabled.Peek() || s.Menus.Forms[(index+1)%len(menuIDs)].Disabled.Peek() {
				t.Fatal("disabled settings leaked")
			}
			detail := s.menuSections(index)
			code := detail.resolveCode()
			if index == 0 {
				want := compiledExample("Menu-01")
				if btn, ok := tt.AccessByRole(ui.RoleMenuButton, menuCopy("zh-Hans", "Trigger")); !ok || !btn.Disabled {
					t.Fatalf("Menu-01 live preview did not respond to Disabled setting: ok=%v acc=%+v", ok, btn)
				}
				if detail.BuildCode != nil || code != want {
					t.Fatalf("Menu-01 expected exact compiled example, dynamic=%v\ngot:\n%s\nwant:\n%s", detail.BuildCode != nil, code, want)
				}
				s.locale = "en"
				tt.SetLocale("en")
				tt.Frame()
				if btn, ok := tt.AccessByRole(ui.RoleMenuButton, menuCopy("en", "Trigger")); !ok || !btn.Disabled {
					t.Fatalf("Menu-01 English preview did not reflect Disabled setting: ok=%v acc=%+v", ok, btn)
				}
				if got := s.menuSections(index).resolveCode(); got != want {
					t.Fatalf("Menu-01 snippet changed under English locale:\ngot:\n%s\nwant:\n%s", got, want)
				}
			} else if (index < 8 || index >= 11) && !strings.Contains(code, ".Disabled(true)") {
				t.Fatal("usage disabled mismatch")
			}
			if index == 9 && !strings.Contains(code, "Disabled: prop.True") {
				t.Fatal("usage disabled mismatch")
			}
			if (index == 8 || index == 10) && strings.Contains(code, "Hint: \"F2\"") {
				t.Fatal("usage hint mismatch")
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(){\n"+code+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestHoverMenuGalleryTypeahead(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Menu-03")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	name := menuCopy("en", "Trigger")
	trigger, ok := tt.AccessByRole(ui.RoleMenuButton, name)
	if !ok {
		t.Fatal("missing Menu-03 trigger")
	}
	r := trigger.Bounds
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(161 * time.Millisecond)
	form := &s.Menus.Forms[menuIndex("menu-hover")]
	if !form.Open.Peek() {
		t.Fatal("hover did not open the menu")
	}
	tt.Key(0, ui.KeyE)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(250 * time.Millisecond)
	if !form.Open.Peek() || form.Last.Peek() != "" {
		t.Fatal("pointer leave dismissed the menu or dispatch occurred without activation")
	}
	tt.Key(0, ui.KeyEnter)
	trigger, ok = tt.AccessByRole(ui.RoleMenuButton, name)
	if form.Open.Peek() || form.Last.Peek() != menuCopy("en", "Export") || !ok || !trigger.Focused {
		t.Fatalf("typeahead activation or focus return failed: open=%t feedback=%q focused=%t", form.Open.Peek(), form.Last.Peek(), trigger.Focused)
	}
}

func TestNestedMenuGalleryKeyboardFocus(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Menu-08")
	tt := newGalleryTester(t, s.View, 390, 844)
	name := menuCopy("zh-Hans", "Trigger")
	mustClick(t, tt, name)
	form := &s.Menus.Forms[menuIndex("menu-submenu")]
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeySpace)
	// The submenu transfers keyboard focus to its first actionable child.
	leaf, ok := tt.AccessByRole(ui.RoleMenuItem, "Sandbox")
	if !ok || !leaf.Focused || form.Last.Peek() != "" {
		t.Fatal("opening the deepest level did not transfer focus")
	}
	tt.Key(0, ui.KeyEscape)
	_, hasDeepest := tt.AccessByRole(ui.RoleMenu, menuCopy("zh-Hans", "MoreProjects"))
	opener, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy("zh-Hans", "MoreProjects"))
	if !ok || !opener.Focused || !form.Open.Peek() || hasDeepest {
		t.Fatalf("Escape did not restore focus to the parent level: focused=%t open=%t deepest=%t", opener.Focused, form.Open.Peek(), hasDeepest)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	trigger, ok := tt.AccessByRole(ui.RoleMenuButton, name)
	if form.Open.Peek() || form.Last.Peek() != "Archive" || !ok || !trigger.Focused {
		t.Fatalf("nested leaf activation or focus return failed: open=%t feedback=%q focused=%t", form.Open.Peek(), form.Last.Peek(), trigger.Focused)
	}
}

func TestMenuDemoRealShortcutsAndStableSelection(t *testing.T) {
	d := newMenuFamily().Forms[6]
	tt := newGalleryTester(t, func() { ui.Column().Style(style.Padding(20)).Children(func() { renderMenu(6, &d) }) }, 500, 400)
	if err := tt.Click(menuCopy("zh-Hans", "Trigger")); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyF2)
	if d.Last.Peek() != menuCopy("zh-Hans", "Rename") {
		t.Fatalf("real shortcut %q", d.Last.Peek())
	}
	d.Disabled.Set(true)
	d.Last.Set("")
	tt.Frame()
	tt.Key(0, ui.KeyF2)
	if d.Last.Peek() != "" {
		t.Fatal("disabled shortcut fired")
	}
}

func TestSessionContextMenuPreservesCurrentAndOriginalAction(t *testing.T) {
	d := newMenuFamily().Forms[10]
	tt := newGalleryTester(t, func() { ui.Column().Style(style.Padding(20)).Children(func() { renderMenu(10, &d) }) }, 600, 420)
	release := menuCopy("zh-Hans", "ContextSessionRelease")
	if err := tt.RightClick(release); err != nil {
		t.Fatal(err)
	}
	if d.Current.Peek() != "design" || !d.Rows[1].IsContextOpen() {
		t.Fatal("right click changed current session")
	}
	if err := tt.Click(menuCopy("zh-Hans", "Export")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d.Last.Peek(), release) || d.Current.Peek() != "design" {
		t.Fatalf("wrong original %q current=%q", d.Last.Peek(), d.Current.Peek())
	}
	if err := tt.Click(release); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyF2)
	if !strings.Contains(d.Last.Peek(), menuCopy("zh-Hans", "Rename")) || !strings.Contains(d.Last.Peek(), release) {
		t.Fatalf("missing real per-row binding %q", d.Last.Peek())
	}
	d.ShowHints.Set(false)
	d.Last.Set("")
	tt.Frame()
	tt.Key(0, ui.KeyF2)
	if d.Last.Peek() != "" {
		t.Fatal("removed hint binding stayed registered")
	}
}

func TestMenuLongListFlipsAndRevealsLastAction(t *testing.T) {
	d := newMenuDemo()
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Justify(style.End)).Children(func() {
			renderMenu(5, &d)
		})
	}, 560, 460)
	trigger := menuCopy("zh-Hans", "Trigger")
	mustClick(t, tt, trigger)
	button, ok := tt.AccessByRole(ui.RoleMenuButton, trigger)
	panel, present := tt.AccessByRole(ui.RoleMenu, trigger)
	if !ok || !present || panel.Bounds.Y < 0 || panel.Bounds.Y+panel.Bounds.H > button.Bounds.Y {
		t.Fatalf("long menu did not flip above the bottom anchor: menu=%+v trigger=%+v", panel.Bounds, button.Bounds)
	}
	d.Tall.Set(true)
	tt.Frame()
	mustClick(t, tt, trigger)
	taller, present := tt.AccessByRole(ui.RoleMenu, trigger)
	if !present || taller.Bounds.H <= panel.Bounds.H || taller.Bounds.Y+taller.Bounds.H > button.Bounds.Y {
		t.Fatalf("open menu ignored the new height or lost its anchor: %+v", taller.Bounds)
	}
	last := galleryText("zh-Hans", "menuCandidate", map[string]any{"number": 24})
	tt.Key(0, ui.KeyEnd)
	row, ok := tt.AccessByRole(ui.RoleMenuItem, last)
	if !ok || row.Offscreen || !row.Focused || row.Bounds.H < 36 {
		t.Fatalf("last entry unavailable after End: %+v", row)
	}
	tt.Key(0, ui.KeyEnter)
	if d.Last.Peek() != last || d.Open.Peek() || !tt.Focused(trigger) {
		t.Fatalf("last selection did not dispatch and restore focus: %q", d.Last.Peek())
	}
}
