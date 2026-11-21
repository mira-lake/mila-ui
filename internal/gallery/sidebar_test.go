package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSidebarGalleryConnectedInteractionSettles(t *testing.T) {
	for _, index := range []int{6, 7} {
		code := fmt.Sprintf("Sidebar-%02d", index+1)
		t.Run(code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 1000)
			tt.SetLocale("en")
			d := &s.sidebarExamples().Forms[index]
			group, destination := d.Nodes[1].Label, d.Nodes[1].Children[1].Label
			clickRow := func(label string) {
				t.Helper()
				row, ok := tt.AccessByRole(ui.RoleTreeItem, label)
				if !ok || row.Bounds.W == 0 || row.Bounds.H == 0 {
					t.Fatalf("missing visible tree row %q: %+v", label, row)
				}
				tt.ClickAt(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
			}
			clickRow(destination)
			clickRow(group)
			tt.Advance(time.Second)
			if _, visible := tt.AccessByRole(ui.RoleTreeItem, destination); visible || d.Nodes[1].Expanded || d.Selected != "fields" || d.Changes != 1 {
				t.Fatalf("folding the live example: %q open=%v selected=%q changes=%d", group, d.Nodes[1].Expanded, d.Selected, d.Changes)
			}
			tt.Key(0, ui.KeyRight)
			tt.Advance(time.Second)
			row, ok := tt.AccessByRole(ui.RoleTreeItem, destination)
			if !d.Nodes[1].Expanded || !ok || !row.Selected || d.Changes != 1 {
				t.Fatalf("keyboard reopening lost the live example selection: %+v", row)
			}
			tt.Move(0, 0)
			assertIdle := func() {
				t.Helper()
				tt.Advance(time.Second)
				before := builds
				tt.Advance(time.Second)
				if builds != before || tt.FramePending() {
					t.Fatalf("idle gallery kept building: %d to %d, pending=%v", before, builds, tt.FramePending())
				}
			}
			assertIdle()
			s.browserNavigate(-1, "~")
			tt.Frame()
			assertIdle()
			s.BrowserBack()
			tt.Frame()
			row, ok = tt.AccessByRole(ui.RoleTreeItem, destination)
			if !ok || !row.Selected || !d.Nodes[1].Expanded || d.Changes != 1 {
				t.Fatalf("returning to the form discarded its state: %+v", row)
			}
			assertIdle()
		})
	}
}

func TestSidebarGalleryIdentityAndLocale(t *testing.T) {
	for index, id := range sidebarFormIDs {
		entry, ok := LookupCatalogID(id)
		code := fmt.Sprintf("Sidebar-%02d", index+1)
		wantModule, wantGroup := "侧边栏", "基础控件"
		if index == projectNavigationFormIndex {
			code, wantModule, wantGroup = "ProjectNavigation-01", "项目与会话导航", "AI 组件"
		}
		if !ok || entry.Index != sidebarFormIndices[index] || entry.Code != code || entry.Legacy || entry.NavigationModule != wantModule || entry.NavigationGroup != wantGroup {
			t.Fatalf("identity %s: %+v", id, entry)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := ui.NewTester(s.View, width, 1000)
			var d *sidebarForm
			if index == projectNavigationFormIndex {
				d = &s.projectNavigation.detail.sidebarForm
			} else {
				d = &s.sidebarExamples().Forms[index]
			}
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
			if index == projectNavigationFormIndex && (!strings.Contains(code, "HideDisclosure: true") || !strings.Contains(code, "sidebar.RowAction") || !strings.Contains(code, "status.SessionStatusDot") || !strings.Contains(code, "ContextOnly: true")) {
				t.Fatal("project/session composition omitted a public primitive")
			}
			if index >= 6 && !strings.Contains(code, "TreeGuides: true") {
				t.Fatal("connected sidebar usage omitted its public guide option")
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package main\nfunc example(){\n"+code+"\n}", parser.AllErrors); err != nil {
				t.Fatal(err)
			}
			wantCall := "sidebar.Sidebar("
			if !strings.Contains(code, wantCall) || !strings.Contains(code, "SelectedID: selectedID") || !strings.Contains(code, "OnSelect: navigateOriginalDestination") {
				t.Fatalf("sidebar selection contract absent for index %d", index)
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
	for _, code := range []string{"Button-01", "Sidebar-01", "Sidebar-02", "Sidebar-03", "Sidebar-05", "Sidebar-07", "Sidebar-08", "ProjectNavigation-01"} {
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

func TestSidebarCatalogRetiresSessionForms(t *testing.T) {
	for _, code := range []string{"SessionSidebar-01", "SessionSidebar-02"} {
		if _, ok := LookupCatalogCode(code); ok {
			t.Fatalf("retired form %s is still discoverable", code)
		}
	}
	for _, id := range []string{"session-sidebar", "session-sidebar-agents"} {
		if _, ok := LookupCatalogID(id); ok {
			t.Fatalf("retired form %s is still registered", id)
		}
	}
	for _, page := range []int{186} {
		if _, ok := LookupCatalogPage(page); ok {
			t.Fatalf("retired page %d was reused", page)
		}
	}
	entry, ok := LookupCatalogCode("Sidebar-07")
	if !ok || entry.ID != "sidebar-collapsible" || entry.Index != 421 {
		t.Fatal("connected sidebar lost its retained identity")
	}
	for page, code := range map[int]string{
		392: "SpeechBubble-01", 393: "SpeechBubble-02", 394: "SpeechBubble-03",
		395: "Timer-01", 421: "Sidebar-07", 422: "Sidebar-08", 423: "ProjectNavigation-01",
	} {
		entry, ok := LookupCatalogPage(page)
		if !ok || entry.Code != code {
			t.Fatalf("page %d resolved to %q, want %s", page, entry.Code, code)
		}
	}
}
