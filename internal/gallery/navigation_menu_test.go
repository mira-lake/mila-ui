package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestNavigationGalleryIdentityLocaleAndMenus(t *testing.T) {
	for index, id := range navigationMenuIDs {
		entry, ok := LookupCatalogID(id)
		code := fmt.Sprintf("NavigationMenu-%02d", index+1)
		if index == 4 {
			code = "SessionSidebar-01"
		}
		if !ok || entry.Index != 182+index || entry.Code != code || entry.Legacy {
			t.Fatal("identity")
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := ui.NewTester(s.View, width, 1000)
			d := &s.NavigationMenus.Forms[index]
			if d.Nodes[0].Label == "" {
				t.Fatal("empty default labels")
			}
			if index == 4 {
				original := d.Selected
				stepperClick(t, tt, width, 1000, "对象菜单 · 复核性能规则与资源寿命")
				if d.Selected != original {
					t.Fatal("menu selected another session")
				}
				stepperClick(t, tt, width, 1000, "重命名")
				if d.Last != "rename · session-review" || d.Selected != original {
					t.Fatal("wrong original action")
				}
				if s.NavigationMenus.Previews[index].Last != "" {
					t.Fatal("preview state shared")
				}
				// The independent project add action must not collapse/select its row.
				stepperClick(t, tt, width, 1000, "新建会话 · Mila Workbench")
				if !d.Nodes[0].Expanded || d.Selected != original || d.Last != "create · project-workbench" {
					t.Fatal("nested project action disclosed or navigated")
				}
			}
			selected := d.Selected
			expanded := d.Nodes[1].Expanded
			tt.SetLocale("en")
			if !tt.HasText("Usage and interaction") || d.Selected != selected || d.Nodes[1].Expanded != expanded {
				t.Fatal("locale reset model or left headings untranslated")
			}
			for _, n := range d.Nodes {
				if n.Label == "" || strings.HasPrefix(n.Label, "navDemo") {
					t.Fatal("sample copy absent")
				}
			}
			s.Close()
		}
	}
}
func TestNavigationCodeConfigurationAndCache(t *testing.T) {
	for index := range navigationMenuIDs {
		d := newNavigationDemo(index)
		for _, language := range []string{"zh-Hans", "en"} {
			code := navigationMenuCode(index, &d, language)
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package main\nfunc example(){\n"+code+"\n}", parser.AllErrors); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(code, "SelectedID: selectedID") || !strings.Contains(code, "OnSelect: navigateOriginalDestination") {
				t.Fatal("host selection contract absent")
			}
			if index == 4 && !strings.Contains(code, "Trailing: buildOriginalObjectActions") {
				t.Fatal("object slot absent")
			}
			d.Selected = "another"
			d.Nodes[0].Expanded = !d.Nodes[0].Expanded
			d.Last = "feedback"
			if code != navigationMenuCode(index, &d, language) {
				t.Fatal("interaction regenerated initialization example")
			}
			if allocs := testing.AllocsPerRun(100, func() { navigationMenuCode(index, &d, language) }); allocs != 0 {
				t.Fatalf("unchanged source allocates: %v", allocs)
			}
			d.Disabled = true
			if !strings.Contains(navigationMenuCode(index, &d, language), "Disabled: true") {
				t.Fatal("source settings stale")
			}
			d.Disabled = false
		}
	}
}
