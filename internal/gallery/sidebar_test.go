package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSidebarGalleryIdentityLocaleAndMenus(t *testing.T) {
	for index, id := range sidebarFormIDs {
		entry, ok := LookupCatalogID(id)
		code := fmt.Sprintf("Sidebar-%02d", index+1)
		wantModule := "侧边栏"
		if index == 6 {
			code = "SessionSidebar-01"
			wantModule = "项目与会话导航"
		}
		if !ok || entry.Index != sidebarFormIndices[index] || entry.Code != code || entry.Legacy || entry.NavigationModule != wantModule {
			t.Fatalf("identity %s: %+v", id, entry)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := ui.NewTester(s.View, width, 1000)
			d := &s.Sidebar.Forms[index]
			if d.Nodes[0].Label == "" {
				t.Fatal("empty default labels")
			}
			if index == 6 {
				original := d.Selected
				if _, hasTrigger := tt.AccessByRole(ui.RoleMenuButton, "对象菜单 · 复核性能规则与资源寿命"); hasTrigger {
					t.Fatal("session sidebar rendered redundant inline ⋯ button")
				}
				sessionTarget := "复核性能规则与资源寿命 · 未读"
				for range 4 {
					a, ok := tt.AccessByRole(ui.RoleTreeItem, sessionTarget)
					if !ok || (a.Bounds.Y >= 100 && a.Bounds.Y+a.Bounds.H <= 976) {
						break
					}
					tt.Scroll(float32(width)/2, 500, 0, a.Bounds.Y-500)
				}
				a, ok := tt.AccessByRole(ui.RoleTreeItem, sessionTarget)
				if !ok {
					t.Fatal("session tree item missing")
				}
				tt.RightClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
				tt.Frame()
				if d.Selected != original {
					t.Fatal("menu selected another session")
				}
				stepperClick(t, tt, width, 1000, "重命名")
				if d.Last != "rename · session-review" || d.Selected != original {
					t.Fatal("wrong original action")
				}
				if s.Sidebar.Previews[index].Last != "" {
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
				if n.Label == "" || strings.HasPrefix(n.Label, "navDemo") || strings.HasPrefix(n.Label, "sidebar") {
					t.Fatalf("sample copy absent: %q", n.Label)
				}
			}
			s.Close()
		}
	}
	// Legacy NavigationMenu-01..04 codes resolve cleanly to unified Sidebar-03..06.
	for i := 1; i <= 4; i++ {
		oldCode := fmt.Sprintf("NavigationMenu-%02d", i)
		wantCode := fmt.Sprintf("Sidebar-%02d", i+2)
		entry, ok := LookupCatalogCode(oldCode)
		if !ok || entry.Code != wantCode {
			t.Fatalf("legacy alias %s did not resolve to %s: %+v", oldCode, wantCode, entry)
		}
	}
}

func TestSidebarCodeConfigurationAndCache(t *testing.T) {
	for index := range sidebarFormIDs {
		d := newSidebarForm(index)
		for _, language := range []string{"zh-Hans", "en"} {
			code := sidebarFormCode(index, &d, language)
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package main\nfunc example(){\n"+code+"\n}", parser.AllErrors); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(code, "mila.Sidebar(") || !strings.Contains(code, "SelectedID: selectedID") || !strings.Contains(code, "OnSelect: navigateOriginalDestination") {
				t.Fatal("unified sidebar selection contract absent")
			}
			if index == 6 && !strings.Contains(code, "Trailing: buildOriginalObjectActions") {
				t.Fatal("object slot absent")
			}
			d.Selected = "another"
			d.Nodes[1].Expanded = !d.Nodes[1].Expanded
			d.Last = "feedback"
			if code != sidebarFormCode(index, &d, language) {
				t.Fatal("interaction regenerated initialization example")
			}
			if allocs := testing.AllocsPerRun(100, func() { sidebarFormCode(index, &d, language) }); allocs != 0 {
				t.Fatalf("unchanged source allocates: %v", allocs)
			}
			d.Disabled = true
			if !strings.Contains(sidebarFormCode(index, &d, language), "Disabled: true") {
				t.Fatal("source settings stale")
			}
			d.Disabled = false
		}
	}
}

func TestSidebarUnifiedEvidence(t *testing.T) {
	for _, code := range []string{"Button-01", "Sidebar-01", "Sidebar-02", "Sidebar-03", "Sidebar-05", "SessionSidebar-01"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + code)
		tt := ui.NewTester(s.View, 1440, 900)
		if strings.HasPrefix(code, "Sidebar-") {
			if row, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", "侧边栏")); ok && row.Bounds.Y > 560 {
				s.NavScroll.Y = row.Bounds.Y - 160
				tt.Frame()
			}
		}
		shot(t, tt, "unified-"+code)
		s.Close()
	}
}
