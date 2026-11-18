package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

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
			tt := ui.NewTester(s.View, width, 844)
			key := "Disabled"
			if index == 8 || index == 10 {
				key = "ShowHints"
			}
			if err := tt.Click(menuCopy("zh-Hans", key)); err != nil {
				t.Fatal(err)
			}
			d := &s.Menus.Forms[index]
			if index == 8 || index == 10 {
				if d.ShowHints || !s.Menus.Previews[index].ShowHints {
					t.Fatal("hint settings leaked")
				}
			} else if !d.Disabled || s.Menus.Previews[index].Disabled || s.Menus.Forms[(index+1)%len(menuIDs)].Disabled {
				t.Fatal("disabled settings leaked")
			}
			tt2 := ui.NewTester(func(c *ui.Context) {
				code := menuCode(c, index, d)
				if (index < 8 || index == 9 || index >= 11) && !strings.Contains(code, "Disabled: true") {
					t.Fatal("usage disabled mismatch")
				}
				if (index == 8 || index == 10) && strings.Contains(code, "Hint: \"F2\"") {
					t.Fatal("usage hint mismatch")
				}
				if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(c *ui.Context){\n"+code+"\n}", 0); err != nil {
					t.Fatal(err)
				}
			}, 400, 200)
			_ = tt2
			s.Close()
		}
	}
}

func TestHoverMenuGalleryTypeahead(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Menu-03")
	tt := ui.NewTester(s.View, 1440, 900)
	tt.SetLocale("en")
	name := menuCopy("en", "Trigger")
	trigger, ok := tt.AccessByRole(ui.RoleMenuButton, name)
	if !ok {
		t.Fatal("missing Menu-03 trigger")
	}
	r := trigger.Bounds
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(120 * time.Millisecond)
	form := &s.Menus.Forms[menuIndex("menu-hover")]
	if !form.Open {
		t.Fatal("hover did not open the menu")
	}
	tt.Key(0, ui.KeyE)
	tt.Move(2, 2)
	tt.Advance(250 * time.Millisecond)
	if !form.Open || form.Last != "" {
		t.Fatal("pointer leave dismissed the menu or dispatch occurred without activation")
	}
	tt.Key(0, ui.KeyEnter)
	trigger, ok = tt.AccessByRole(ui.RoleMenuButton, name)
	if form.Open || form.Last != menuCopy("en", "Export") || !ok || !trigger.Focused {
		t.Fatalf("typeahead activation or focus return failed: open=%t feedback=%q focused=%t", form.Open, form.Last, trigger.Focused)
	}
}

func TestNestedMenuGalleryKeyboardFocus(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Menu-08")
	tt := ui.NewTester(s.View, 390, 844)
	name := menuCopy("zh-Hans", "Trigger")
	mustClick(t, tt, name)
	form := &s.Menus.Forms[menuIndex("menu-submenu")]
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeySpace)
	if !tt.Focused(menuCopy("zh-Hans", "MoreProjects")) || form.Last != "" {
		t.Fatal("opening the deepest level did not transfer focus")
	}
	tt.Key(0, ui.KeyEscape)
	_, hasDeepest := tt.AccessByRole(ui.RoleMenu, menuCopy("zh-Hans", "MoreProjects"))
	if focused := tt.Focused(menuCopy("zh-Hans", "Move")); !focused || !form.Open || hasDeepest {
		t.Fatalf("Escape did not restore focus to the parent level: focused=%t open=%t deepest=%t", focused, form.Open, hasDeepest)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	trigger, ok := tt.AccessByRole(ui.RoleMenuButton, name)
	if form.Open || form.Last != "Archive" || !ok || !trigger.Focused {
		t.Fatalf("nested leaf activation or focus return failed: open=%t feedback=%q focused=%t", form.Open, form.Last, trigger.Focused)
	}
}
func TestMenuDemoRealShortcutsAndStableSelection(t *testing.T) {
	d := newMenuFamily().Forms[6]
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Padding(20).Children(func() { renderMenu(c, 6, &d) }) }, 500, 400)
	if err := tt.Click(menuCopy("zh-Hans", "Trigger")); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyF2)
	if d.Last != menuCopy("zh-Hans", "Rename") {
		t.Fatalf("real shortcut %q", d.Last)
	}
	d.Disabled = true
	d.Last = ""
	tt.Frame()
	tt.Key(0, ui.KeyF2)
	if d.Last != "" {
		t.Fatal("disabled shortcut fired")
	}
}

func TestSessionContextMenuPreservesCurrentAndOriginalAction(t *testing.T) {
	d := newMenuFamily().Forms[10]
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Padding(20).Children(func() { renderMenu(c, 10, &d) }) }, 600, 420)
	release := menuCopy("zh-Hans", "ContextSessionRelease")
	if err := tt.RightClick(release); err != nil {
		t.Fatal(err)
	}
	if d.Current != "design" || !d.Rows[1].ContextOpen {
		t.Fatal("right click changed current session")
	}
	if err := tt.Click(menuCopy("zh-Hans", "Export")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d.Last, release) || d.Current != "design" {
		t.Fatalf("wrong original %q current=%q", d.Last, d.Current)
	}
	if err := tt.Click(release); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyF2)
	if !strings.Contains(d.Last, menuCopy("zh-Hans", "Rename")) || !strings.Contains(d.Last, release) {
		t.Fatalf("missing real per-row binding %q", d.Last)
	}
	d.ShowHints = false
	d.Last = ""
	tt.Frame()
	tt.Key(0, ui.KeyF2)
	if d.Last != "" {
		t.Fatal("removed hint binding stayed registered")
	}
}
