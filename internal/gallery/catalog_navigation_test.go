package gallery

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCatalogNavigationKeepsLegacyAndUnknownEntries(t *testing.T) {
	if !slices.Equal(browserGroups, []string{"视觉标准", "基础控件", "专业组件", "场景组合", "完整页面", "待整理"}) {
		t.Fatal("navigation order differs from the adopted taxonomy")
	}
	seen := map[string]bool{}
	for _, group := range browserGroups {
		for _, entry := range browserMatches("", group) {
			if seen[entry.ID] || (entry.Legacy && group != pendingGroup) {
				t.Fatalf("duplicate or misplaced entry: %s", entry.ID)
			}
			seen[entry.ID] = true
		}
	}
	if len(seen) != PageCount() {
		t.Fatal("navigation lost an existing example")
	}
	foundation, ok := LookupCatalogCode("DesignFoundation-01")
	if !ok || foundation.Index != 0 || foundation.ID != "foundation" || foundation.Legacy || navigationGroup(foundation) != "视觉标准" || foundation.NavigationModule != "设计基础" {
		t.Fatal("design foundations lost its current identity or visual-standards home")
	}
	entries := browserMatches("侧边栏", "基础控件")
	if len(entries) != 8 || entries[0].ID != "sidebar-navigation" || entries[1].ID != "sidebar-icons" || entries[2].ID != "navigation-nested" || entries[5].ID != "navigation-scroll" || entries[6].ID != "sidebar-collapsible" || entries[7].ID != "sidebar-project-sessions" {
		t.Fatalf("unified sidebar module entries unexpected: %d", len(entries))
	}
	if navigationGroup(CatalogEntry{NavigationGroup: "unknown"}) != pendingGroup {
		t.Fatal("unmapped work disappeared instead of entering the holding group")
	}
	if navigationGroup(CatalogEntry{NavigationGroup: "基础控件", NavigationModule: "unknown"}) != pendingGroup {
		t.Fatal("unmapped module was presented as classified")
	}
	ordered := []CatalogEntry{
		{ID: "navigation", Index: 0, NavigationGroup: "基础控件", NavigationModule: "导航"},
		{ID: "buttons", Index: 99, NavigationGroup: "基础控件", NavigationModule: "按钮"},
		{ID: "retained", Index: 1, Legacy: true},
	}
	sortNavigationEntries(ordered)
	if ordered[0].ID != "buttons" || ordered[1].ID != "navigation" || ordered[2].ID != "retained" {
		t.Fatal("module order incorrectly follows old page indices")
	}
	s := New()
	defer s.Close()
	s.RestoreBrowserLocation("#components/button?group=" + url.QueryEscape("基础控件"))
	if s.Page != 86 || s.Category != "基础控件" || len(browserMatches("", s.Category)) == 0 {
		t.Fatal("retained group deep link no longer resolves")
	}
}

func TestBrowserNavigationUsesAdoptedGroups(t *testing.T) {
	for _, width := range []int{1440, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/button")
			tt := ui.NewTester(s.View, width, 844)
			if width < 900 {
				mustClick(t, tt, "组件目录")
			}
			// The selected foundation now contains multiple button forms. Collapse
			// it before locating the later families, as a user can do.
			mustClick(t, tt, navigationText("zh-Hans", "基础控件"))
			lastY := float32(-1)
			for _, group := range browserGroups {
				label := navigationText("zh-Hans", group)
				if len(browserMatches("", group)) == 0 {
					label = galleryText("zh-Hans", "emptyGroup", map[string]any{"group": label})
				}
				heading, ok := tt.AccessByRole(ui.RoleTreeItem, label)
				if !ok || heading.Bounds.Y <= lastY {
					t.Fatalf("missing or reordered group: %s", label)
				}
				lastY = heading.Bounds.Y
			}
			mustClick(t, tt, navigationText("zh-Hans", "视觉标准"))
			modRow, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", "设计基础"))
			if !ok {
				t.Fatal("missing design foundation module row")
			}
			tt.ClickAt(modRow.Bounds.X+modRow.Bounds.W-16, modRow.Bounds.Y+modRow.Bounds.H/2)
			mustClick(t, tt, sidebarName("zh-Hans", catalogEntry(0)))
			if s.Page != 0 || s.Browser.NavigationOpen {
				t.Fatal("design foundation example cannot be opened from visual standards")
			}
		})
	}
}
