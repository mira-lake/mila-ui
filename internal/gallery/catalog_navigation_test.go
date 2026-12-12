package gallery

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCatalogNavigationKeepsLegacyAndUnknownEntries(t *testing.T) {
	want := []string{
		"视觉与动效", "操作与导航", "输入与编辑", "选择与日期", "内容与集合", "反馈与状态", "布局、浮层与设置",
		"数据可视化", "阅读与开发",
		"AI 对话与执行", "AI 协同与编排", "AI 观测与装配",
		"待整理",
	}
	if !slices.Equal(browserGroups, want) {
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
	if !ok || foundation.Index != 0 || foundation.ID != "foundation" || foundation.Legacy || navigationGroup(foundation) != "视觉与动效" || foundation.NavigationModule != "设计基础" {
		t.Fatal("design foundations lost its current identity or foundations-and-motion home")
	}
	entries := browserModuleEntries(browserModuleKey("操作与导航", "侧边栏"))
	var ids []string
	for _, entry := range entries {
		ids = append(ids, entry.ID)
	}
	if wantIDs := []string{"sidebar-navigation", "sidebar-icons", "navigation-nested", "navigation-accordion", "navigation-decorated", "navigation-scroll", "sidebar-collapsible", "sidebar-arrowless", "sidebar-icon-tree"}; !slices.Equal(ids, wantIDs) {
		t.Fatalf("sidebar module order = %v, want %v", ids, wantIDs)
	}
	if navigationGroup(CatalogEntry{NavigationGroup: "unknown"}) != pendingGroup {
		t.Fatal("unmapped work disappeared instead of entering the holding group")
	}
	if navigationGroup(CatalogEntry{NavigationGroup: "操作与导航", NavigationModule: "unknown"}) != pendingGroup {
		t.Fatal("unmapped module was presented as classified")
	}
	ordered := []CatalogEntry{
		{ID: "navigation", Index: 0, NavigationGroup: "操作与导航", NavigationModule: "侧边栏"},
		{ID: "buttons", Index: 99, NavigationGroup: "操作与导航", NavigationModule: "按钮"},
		{ID: "retained", Index: 1, Legacy: true},
	}
	sortNavigationEntries(ordered)
	if ordered[0].ID != "buttons" || ordered[1].ID != "navigation" || ordered[2].ID != "retained" {
		t.Fatal("module order incorrectly follows old page indices")
	}
	s := New()
	defer s.Close()
	s.RestoreBrowserLocation("#components/button?group=" + url.QueryEscape("操作与导航"))
	if s.Page != 86 || s.Category != "操作与导航" || len(browserMatches("", s.Category)) == 0 {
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
			tt := newGalleryTester(t, s.View, float32(width), 844)
			if width < 900 {
				mustClick(t, tt, "组件目录")
			}
			clickGroupArrow := func(group string) {
				t.Helper()
				row, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", group))
				if !ok {
					t.Fatalf("missing group row %q", group)
				}
				tt.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W - 16, Y: row.Bounds.Y + row.Bounds.H/2})
			}
			// Collapse the revealed group before comparing the top-level order.
			clickGroupArrow("操作与导航")
			for _, part := range catalogPartitions {
				label := navigationText("zh-Hans", part.name)
				if !tt.HasText(label) {
					t.Fatalf("missing sidebar partition heading %q", label)
				}
				if _, ok := tt.AccessByRole(ui.RoleTreeItem, label); ok {
					t.Fatalf("partition heading %q should not be a tree item", label)
				}
			}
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
			clickGroupArrow("视觉与动效")
			modRow, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", "设计基础"))
			if !ok {
				t.Fatal("missing design foundation module row")
			}
			tt.ClickAt(ui.Point{X: modRow.Bounds.X + modRow.Bounds.W - 16, Y: modRow.Bounds.Y + modRow.Bounds.H/2})
			mustClick(t, tt, sidebarName("zh-Hans", catalogEntry(0)))
			if s.Page != 0 || s.Browser.NavigationOpen {
				t.Fatal("design foundation example cannot be opened from foundations-and-motion")
			}
		})
	}
}

func TestDomainNavigationPreservesFormsAndModuleLinks(t *testing.T) {
	for _, item := range []struct {
		code, group, module, moduleSlug string
	}{
		{"ProjectNavigation-01", "AI 协同与编排", "项目与会话导航", "projects-sessions"},
		{"SessionMenu-01", "AI 协同与编排", "会话动作菜单", "session-action-menu"},
		{"ThreadInfo-01", "AI 协同与编排", "会话面板", "session-info-panel"},
		{"ThreadInfo-02", "AI 协同与编排", "会话面板", "session-info-panel"},
		{"ThreadInfo-03", "AI 协同与编排", "会话面板", "session-info-panel"},
		{"ThreadInfo-04", "AI 协同与编排", "会话面板", "session-info-panel"},
		{"ThreadInfo-05", "AI 协同与编排", "会话面板", "session-info-panel"},
		{"ThreadInfo-06", "AI 协同与编排", "会话面板", "session-info-panel"},
		{"Working-02", "AI 对话与执行", "工作状态", "working-state"},
		{"AIInlineEdit-01", "AI 对话与执行", "AI 行内编辑", "ai-inline-edit"},
		{"Context-01", "AI 观测与装配", "上下文", "context"},
		{"ShellLayout-01", "布局、浮层与设置", "默认工作台布局", "workbench-layout"},
		{"ShellLayout-02", "布局、浮层与设置", "默认工作台布局", "workbench-layout"},
		{"ShellLayout-03", "布局、浮层与设置", "默认工作台布局", "workbench-layout"},
		{"AppearanceCards-01", "布局、浮层与设置", "外观设置", "appearance-settings"},
		{"Settings-03", "布局、浮层与设置", "外观设置", "appearance-settings"},
		{"SettingSwitch-01", "布局、浮层与设置", "设置开关", "setting-switch"},
		{"Keybindings-01", "布局、浮层与设置", "快捷键设置", "keybindings-settings"},
		{"HoverCard-01", "布局、浮层与设置", "悬浮卡片", "hover-card"},
		{"ReversibleAction-01", "操作与导航", "可撤销操作", "reversible-actions"},
		{"ActionMenu-01", "操作与导航", "菜单", "menu"},
		{"ActionMenu-02", "操作与导航", "菜单", "menu"},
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
			if s.Mode != "module" || s.Browser.Module != wantModule || s.BrowserLocation() != "#components/module/"+item.moduleSlug || !*s.browserGroupOpen(item.group) || *s.browserModuleOpen(item.group, item.module) {
				t.Fatalf("module link %q did not open its canonical module", item.moduleSlug)
			}
		})
	}
}
