package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDrawerSourceDoesNotAllocateWhenUnchanged(t *testing.T) {
	right := compiledExample("Drawer-01")
	left := compiledExample("Drawer-02")
	if right == left {
		t.Fatal("left and right sources are identical")
	}
	if !strings.Contains(right, "surface.DrawerRight") || !strings.Contains(left, "surface.DrawerLeft") {
		t.Fatalf("drawer sides mismatch:\nright:\n%s\nleft:\n%s", right, left)
	}
	s := New()
	defer s.Close()
	for i, code := range []string{"Drawer-01", "Drawer-02"} {
		want := compiledExample(code)
		detail := s.drawerSections(i)
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
		}
		if allocs := testing.AllocsPerRun(50, func() { _ = compiledExample(code) }); allocs != 0 {
			t.Fatalf("compiledExample(%q) allocated: %g", code, allocs)
		}
	}
}

func TestDrawerGalleryForms(t *testing.T) {
	for i := range drawerIDs {
		code := []string{"Drawer-01", "Drawer-02"}[i]
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.ID != drawerIDs[i] || entry.NavigationModule != "抽屉" {
			t.Fatal("missing identity")
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "consumer.go", "package example\nfunc view() {\n"+compiledExample(code)+"\n}\n", parser.AllErrors); err != nil {
			t.Fatal(err)
		}
		d := drawerDemo{}
		tt := newGalleryTester(t, func() { c := ui.Current(); c.SetTheme(theme.Theme(true)); renderDrawer(i, &d) }, 1000, 700)
		tt.SetLocale("en")
		mustClick(t, tt, "Open panel")
		tt.Advance(time.Second)
		tt.Type("Night reading")
		panel, ok := tt.AccessByRole(ui.RoleDialog, "Reading preferences")
		if !ok {
			t.Fatal("drawer is missing")
		}
		saveBefore, ok := tt.Find("Save preferences")
		if !ok {
			t.Fatal("fixed save action is missing")
		}
		tt.Wheel(ui.Point{X: panel.Bounds.X + panel.Bounds.W/2, Y: panel.Bounds.H / 2}, 0, 240, false, 0)
		tt.Advance(time.Second)
		offset := d.Scroll.Y()
		saveAfter, ok := tt.Find("Save preferences")
		if offset <= 0 || !ok || saveAfter != saveBefore {
			t.Fatalf("wheel did not scroll just the body: offset %v, save before %+v and after %+v", offset, saveBefore, saveAfter)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if d.Open.Peek() || d.Draft.Peek() != "Night reading" {
			t.Fatalf("host state: %+v", d)
		}
		mustClick(t, tt, "Open panel")
		tt.Advance(time.Second)
		if d.Scroll.Y() != offset {
			t.Fatalf("reopening changed scroll offset from %v to %v", offset, d.Scroll.Y())
		}
		mustClick(t, tt, "Save preferences")
		tt.Advance(time.Second)
		if !d.Saved.Peek() || d.Open.Peek() {
			t.Fatal("explicit save failed")
		}
	}
}
