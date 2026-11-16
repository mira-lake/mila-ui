package gallery

import (
	"go/parser"
	"go/token"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDrawerSourceDoesNotAllocateWhenUnchanged(t *testing.T) {
	if drawerSource(0) == drawerSource(1) {
		t.Fatal("left and right sources are identical")
	}
	for i := range drawerIDs {
		if allocs := testing.AllocsPerRun(50, func() { drawerSource(i) }); allocs != 0 {
			t.Fatalf("drawerSource(%d) regenerated unchanged source: %g allocations", i, allocs)
		}
	}
}

func TestDrawerGalleryForms(t *testing.T) {
	for i := range drawerIDs {
		entry, ok := LookupCatalogCode([]string{"Drawer-01", "Drawer-02"}[i])
		if !ok || entry.ID != drawerIDs[i] || entry.NavigationModule != "抽屉" {
			t.Fatal("missing identity")
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "consumer.go", drawerSource(i), parser.AllErrors); err != nil {
			t.Fatal(err)
		}
		d := drawerDemo{}
		tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(true)); renderDrawer(c, i, &d) }, 1000, 700)
		tt.SetLocale("en")
		mustClick(t, tt, "Open panel")
		tt.Advance(time.Second)
		tt.Type("Night reading")
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if d.Open || d.Draft != "Night reading" {
			t.Fatalf("host state: %+v", d)
		}
		tt.SetLocale("en")
		mustClick(t, tt, "Open panel")
		tt.Advance(time.Second)
		mustClick(t, tt, "Save preferences")
		tt.Advance(time.Second)
		if !d.Saved || d.Open {
			t.Fatal("explicit save failed")
		}
	}
}
