package gallery

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCatalogNavigationKeepsLegacyAndUnknownEntries(t *testing.T) {
	if !slices.Equal(browserGroups, []string{"视觉标准", "基础控件", "专业组件", "工作台与场景", "AI 组件", "待整理"}) {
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
	entries := browserModuleEntries(browserModuleKey("基础控件", "侧边栏"))
	var ids []string
	for _, entry := range entries {
		ids = append(ids, entry.ID)
	}
	if want := []string{"sidebar-navigation", "sidebar-icons", "navigation-nested", "navigation-accordion", "navigation-decorated", "navigation-scroll", "sidebar-collapsible", "sidebar-arrowless", "sidebar-icon-tree"}; !slices.Equal(ids, want) {
		t.Fatalf("sidebar module order = %v, want %v", ids, want)
	}
	if navigationGroup(CatalogEntry{NavigationGroup: "unknown"}) != pendingGroup {
		t.Fatal("unmapped work disappeared instead of entering the holding group")
	}
	if navigationGroup(CatalogEntry{NavigationGroup: "基础控件", NavigationModule: "unknown"}) != pendingGroup {
		t.Fatal("unmapped module was presented as classified")
	}
	ordered := []CatalogEntry{
		{ID: "navigation", Index: 0, NavigationGroup: "基础控件", NavigationModule: "侧边栏"},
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
			clickGroupArrow := func(group string) {
				t.Helper()
				row, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", group))
				if !ok {
					t.Fatalf("missing group row %q", group)
				}
				tt.ClickAt(row.Bounds.X+row.Bounds.W-16, row.Bounds.Y+row.Bounds.H/2)
			}
			// Collapse the revealed group before comparing the top-level order.
			clickGroupArrow("基础控件")
			lastY := float32(-1)
			for _, group := range browserGroups {
				label := navigationText("zh-Hans", group)
				if len(browserMatches("", group)) == 0 {
					if _, ok := tt.AccessByRole(ui.RoleTreeItem, label); ok {
						t.Fatal("empty navigation group visible")
					}
					continue
				}
				heading, ok := tt.AccessByRole(ui.RoleTreeItem, label)
				if !ok || heading.Bounds.Y <= lastY {
					t.Fatalf("missing or reordered group: %s", label)
				}
				lastY = heading.Bounds.Y
			}
			clickGroupArrow("视觉标准")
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

func TestDomainNavigationPreservesFormsAndModuleLinks(t *testing.T) {
	for _, item := range []struct {
		code, group, module, moduleSlug string
	}{
		{"ProjectNavigation-01", "AI 组件", "项目与会话导航", "projects-sessions"},
		{"Working-02", "AI 组件", "工作状态", "working-state"},
		{"AIInlineEdit-01", "AI 组件", "AI 行内编辑", "ai-inline-edit"},
		{"ShellLayout-01", "工作台与场景", "默认工作台布局", "workbench-layout"},
		{"ThreadInfo-01", "工作台与场景", "会话信息面板", "session-info-panel"},
		{"SessionMenu-01", "工作台与场景", "会话动作菜单", "session-action-menu"},
		{"AppearanceCards-01", "工作台与场景", "外观设置", "appearance-settings"},
		{"SettingSwitch-01", "工作台与场景", "设置开关", "setting-switch"},
		{"Keybindings-01", "工作台与场景", "快捷键设置", "keybindings-settings"},
		{"ReversibleAction-01", "工作台与场景", "可撤销操作", "reversible-actions"},
		{"HoverCard-01", "基础控件", "悬浮卡片", "hover-card"},
		{"ActionMenu-01", "基础控件", "菜单", "menu"},
		{"ActionMenu-02", "基础控件", "菜单", "menu"},
	} {
		t.Run(item.code, func(t *testing.T) {
			entry, ok := LookupCatalogCode(item.code)
			if !ok || navigationGroup(entry) != item.group || entry.NavigationModule != item.module {
				t.Fatalf("%s is missing from %s / %s", item.code, item.group, item.module)
			}
			s := New()
			defer s.Close()
			for _, locator := range []string{item.code, entry.ID, fmt.Sprint(entry.Index)} {
				s.RestoreBrowserLocation("#components/" + locator)
				if s.Mode != "" || s.Page != entry.Index || s.BrowserLocation() != "#components/"+item.code {
					t.Fatalf("form locator %q lost its stable identity", locator)
				}
			}
			s.RestoreBrowserLocation("#components/module/" + item.moduleSlug)
			wantModule := browserModuleKey(item.group, item.module)
			if s.Mode != "module" || s.Browser.Module != wantModule || s.BrowserLocation() != "#components/module/"+item.moduleSlug || !*s.browserGroupOpen(item.group) || !*s.browserModuleOpen(item.group, item.module) {
				t.Fatalf("module link %q did not open its canonical module", item.moduleSlug)
			}
		})
	}
}
