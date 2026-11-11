package gallery

import (
	"github.com/egoist/mygo/ui"
	"go/parser"
	"go/token"
	"strings"
	"testing"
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
			if index == 8 {
				key = "ShowHints"
			}
			if err := tt.Click(menuCopy("zh-Hans", key)); err != nil {
				t.Fatal(err)
			}
			d := &s.Menus.Forms[index]
			if index == 8 {
				if d.ShowHints || !s.Menus.Previews[index].ShowHints {
					t.Fatal("hint settings leaked")
				}
			} else if !d.Disabled || s.Menus.Previews[index].Disabled || s.Menus.Forms[(index+1)%9].Disabled {
				t.Fatal("disabled settings leaked")
			}
			tt2 := ui.NewTester(func(c *ui.Context) {
				code := menuCode(c, index, d)
				if index < 8 && !strings.Contains(code, "Disabled: true") {
					t.Fatal("usage disabled mismatch")
				}
				if index == 8 && strings.Contains(code, "Hint: \"F2\"") {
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
