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
		if index == 8 {
			code = "Sidebar-07"
		}
		wantModule := "侧边栏"
		if index == 6 || index == 7 {
			code = fmt.Sprintf("SessionSidebar-%02d", index-5)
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
			if index == 7 {
				if !tt.HasText("层级布局与连接线") {
					t.Fatal("nested agent example missing")
				}
				tt.SetLocale("en")
				if !tt.HasText("Hierarchy layout and connectors") || d.Selected != "agent-layout" {
					t.Fatal("agent locale lost hierarchy or selection")
				}
			} else if index == 6 {
				if len(d.Projects) == 0 || d.Projects[0].Name == "" {
					t.Fatal("empty default session sidebar projects")
				}
				original := d.Selected
				if _, hasTrigger := tt.AccessByRole(ui.RoleMenuButton, "对象菜单 · studio-app-右键对象菜单收敛"); hasTrigger {
					t.Fatal("session sidebar rendered redundant inline ⋯ button")
				}
				sessionTarget := "studio-app-右键对象菜单收敛 · 未读"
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
					t.Fatalf("wrong original action: last=%q selected=%q", d.Last, d.Selected)
				}
				if s.Sidebar.Previews[index].Last != "" {
					t.Fatal("preview state shared")
				}
				// The independent project add action must not collapse/select its row.
				stepperClick(t, tt, width, 1000, "新建会话 · studio-app")
				if !d.Projects[0].Expanded || d.Selected != original || d.Last != "create · project-workbench" {
					t.Fatalf("nested project action disclosed or navigated: expanded=%v selected=%q last=%q", d.Projects[0].Expanded, d.Selected, d.Last)
				}
				selected := d.Selected
				expanded := d.Projects[1].Expanded
				tt.SetLocale("en")
				if !tt.HasText("Usage and interaction") || d.Selected != selected || d.Projects[1].Expanded != expanded {
					t.Fatal("locale reset session sidebar model or left headings untranslated")
				}
				for _, p := range d.Projects {
					if p.Name == "" || strings.HasPrefix(p.Name, "project-") {
						t.Fatalf("project sample copy absent: %q", p.Name)
					}
				}
			} else {
				if d.Nodes[0].Label == "" {
					t.Fatal("empty default labels")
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
			if index == 8 && !strings.Contains(code, "TreeGuides: true") {
				t.Fatal("connected sidebar usage omitted its public guide option")
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package main\nfunc example(){\n"+code+"\n}", parser.AllErrors); err != nil {
				t.Fatal(err)
			}
			wantCall := "sidebar.Sidebar("
			if index == 6 || index == 7 {
				wantCall = "sidebar.SessionSidebar("
			}
			if !strings.Contains(code, wantCall) || !strings.Contains(code, "SelectedID: selectedID") || !strings.Contains(code, "OnSelect: navigateOriginalDestination") {
				t.Fatalf("sidebar selection contract absent for index %d", index)
			}
			if (index == 6 || index == 7) && !strings.Contains(code, "Trailing: buildOriginalObjectActions") {
				t.Fatal("object slot absent")
			}
			d.Selected = "another"
			if index == 6 || index == 7 {
				d.Projects[1].Expanded = !d.Projects[1].Expanded
			} else {
				d.Nodes[1].Expanded = !d.Nodes[1].Expanded
			}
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
	for _, code := range []string{"Button-01", "Sidebar-01", "Sidebar-02", "Sidebar-03", "Sidebar-05", "SessionSidebar-01", "SessionSidebar-02", "Sidebar-07"} {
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
