package gallery

import (
	"fmt"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBrowserNavigationDrawerRetainsOriginalDraft(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.Page = 2
	tt := ui.NewTester(s.View, 390, 844)
	mustClick(t, tt, "示例名称")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("布局切换后保留的稿")
	mustClick(t, tt, "组件目录")
	if !s.Browser.NavigationOpen {
		t.Fatal("navigation did not open")
	}
	// The active retained family opens without unrelated foundation modules.
	mustClick(t, tt, sidebarName("zh-Hans", catalogEntry(1)))
	if s.Browser.NavigationOpen || s.Page != 1 || s.Mode != "" {
		t.Fatal("navigation did not select and dismiss")
	}
	mustClick(t, tt, "主要动作")
	s.BrowserBack()
	tt.Frame()
	if s.Page != 2 || s.Fields.Name != "布局切换后保留的稿" {
		t.Fatal("back lost original example draft")
	}
	mustClick(t, tt, "组件目录")
	tt.Key(0, ui.KeyEscape)
	if s.Browser.NavigationOpen || !tt.Focused("组件目录") {
		t.Fatal("navigation dismissal did not restore focus")
	}
	for _, width := range []int{768, 1180, 1280, 1440, 390} {
		tt.SetSize(width, 844)
		tt.Frame()
	}
	if s.Fields.Name != "布局切换后保留的稿" || s.Page != 2 || s.Count != 1 {
		t.Fatal("layout changes lost original example state")
	}
}

func TestBrowserEmptyHistoryReturnsToCatalog(t *testing.T) {
	s := New()
	defer s.Close()
	s.RestoreBrowserLocation("")
	if s.Mode != "catalog" {
		t.Fatal("empty URL did not restore the catalog")
	}
	s.RestoreBrowserLocation("#components")
	if s.Mode != "catalog" {
		t.Fatal("explicit overview deep link changed")
	}
	s.RestoreBrowserLocation("#components/1")
	if s.Mode != "" || s.Page != 1 {
		t.Fatal("explicit legacy example no longer opens")
	}
}

func TestBrowserSidebarSeparatesDisclosureAndRoute(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly, s.Page = true, 1
	tt := ui.NewTester(s.View, 1440, 900)
	before := s.BrowserLocation()
	mustClick(t, tt, navigationText("zh-Hans", browserGroup(1)))
	if *s.browserGroupOpen(browserGroup(1)) || s.BrowserLocation() != before {
		t.Fatal("section disclosure navigated or failed to fold")
	}
	// Search exposes matches without overwriting the saved folded state.
	s.Query = "按钮"
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", catalogEntry(1))); !ok || *s.browserGroupOpen(browserGroup(1)) {
		t.Fatal("search did not expose the match independently of saved disclosure")
	}
	s.Query = ""
	tt.Frame()
	mustClick(t, tt, navigationText("zh-Hans", browserGroup(1)))
	// These retained entries remain adjacent within their original module;
	// foundation now has its own explicit Visual Standards destination.
	mustClick(t, tt, sidebarName("zh-Hans", catalogEntry(1)))
	tt.Key(0, ui.KeyDown)
	if s.Page != 2 || s.Browser.NavigationSelected != "text-body" {
		t.Fatal("native keyboard selection did not navigate the matching component")
	}
	s.RestoreBrowserLocation("#components/sidebar-navigation")
	tt.Frame()
	if s.Page != 85 || s.Browser.NavigationSelected != "sidebar-navigation" {
		t.Fatal("new component deep link and navigation disagree")
	}
}

func TestBrowserSidebarIconVariantRetainsState(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/sidebar-icons")
	tt := ui.NewTester(s.View, 390, 844)
	mustClick(t, tt, "本页目录")
	mustClick(t, tt, "跳转到用法与交互")
	tt.Frame()
	tt.Frame()
	mustClick(t, tt, "代码展示")
	for range 2 {
		mustClick(t, tt, "显示图标")
		if s.Sidebar.Forms[1].Selected != "code" || s.Sidebar.Forms[1].Changes != 1 || !s.Sidebar.Forms[1].Nodes[1].Expanded || !s.Sidebar.Forms[1].Nodes[2].Expanded || s.Page != 95 {
			t.Fatal("icon presentation changed navigation, disclosure or callback count")
		}
	}
	tt.SetSize(1440, 900)
	tt.Frame()
	if !s.Sidebar.Forms[1].WithIcons || s.Sidebar.Forms[1].Selected != "code" {
		t.Fatal("responsive layout discarded the selected variant or item")
	}
	mustClick(t, tt, "月之亮面")
	if s.Sidebar.Forms[1].Selected != "code" || !s.Sidebar.Forms[1].WithIcons {
		t.Fatal("theme change discarded the example state")
	}
}

func TestBrowserLayoutEvidence(t *testing.T) {
	if os.Getenv("MILA_EVIDENCE") == "" {
		t.Skip("explicit visual capture only")
	}
	for _, dark := range []bool{false, true} {
		for _, width := range []int{1440, 1180, 768, 390} {
			s := New()
			s.ComponentsOnly, s.Dark, s.Page = true, dark, 1
			height := 900
			if width == 390 {
				height = 844
			}
			tt := ui.NewTester(s.View, width, height)
			name := fmt.Sprintf("layout-dark%v-%d", dark, width)
			shot(t, tt, name+"-top")
			tt.Scroll(float32(width)/2, float32(height)-80, 0, 420)
			tt.Frame()
			shot(t, tt, name+"-middle")
			tt.Scroll(float32(width)/2, float32(height)-80, 0, 10000)
			tt.Frame()
			shot(t, tt, name+"-end")
			s.Close()
		}
	}
}

func TestBrowserUltrawideEvidence(t *testing.T) {
	if os.Getenv("MILA_EVIDENCE") == "" {
		t.Skip("explicit visual capture only")
	}
	for _, dark := range []bool{false, true} {
		for _, width := range []int{1440, 1920, 2160, 2560, 390} {
			s := New()
			s.ComponentsOnly, s.Dark, s.Page = true, dark, 1
			s.Category = browserGroup(1)
			tt := ui.NewTester(s.View, width, 900)
			shot(t, tt, fmt.Sprintf("wide-dark%v-%d", dark, width))
			s.Close()
		}
	}
}

func TestBrowserUltrawideKeepsExampleBesideUsage(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly, s.Page = true, 1
	s.Category = browserGroup(1)
	tt := ui.NewTester(s.View, 1920, 900)
	var distance float32
	for _, width := range []int{1920, 2160, 2560} {
		tt.SetSize(width, 900)
		tt.Frame()
		example, ok := tt.Find("主要动作")
		if !ok {
			t.Fatal("example missing")
		}
		info, ok := tt.Find("本页目录")
		if !ok {
			t.Fatal("context missing")
		}
		if width == 1920 {
			distance = info.X - example.X
		} else if info.X-example.X != distance {
			t.Fatal("surplus monitor width separated example from usage")
		}
		mustClick(t, tt, "主要动作")
	}
	group, _ := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", browserGroup(1)))
	component, _ := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", catalogEntry(1)))
	if group.Selected || group.Checked || !(component.Selected || component.Checked) {
		t.Fatal("group and current component selection are ambiguous")
	}
	mustClick(t, tt, "返回目录")
	overview, _ := tt.AccessByRole(ui.RoleTreeItem, "全部组件")
	if s.Category != browserGroup(1) || !(overview.Selected || overview.Checked) || s.Count != 3 {
		t.Fatal("overview lost the retained group filter or original example state")
	}
}

func TestBrowserDetailToolbarFitsNarrowWindows(t *testing.T) {
	for _, width := range []int{320, 390} {
		for _, language := range []string{"zh-Hans", "en"} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%d/%s/%t", width, language, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/Sidebar-02")
					tt := ui.NewTester(s.View, width, 844)
					tt.SetLocale(language)
					for _, label := range []string{
						galleryText(language, "shellBack"),
						galleryText(language, "moduleViewAll", map[string]any{"count": 6}),
						galleryText(language, "siblingPrev"), galleryText(language, "siblingNext"),
						galleryText(language, "shellContents"),
					} {
						button, ok := tt.AccessByRole(ui.RoleButton, label)
						if !ok {
							t.Fatalf("toolbar action missing: %s", label)
						}
						r := button.Bounds
						if r.X < 0 || r.X+r.W > float32(width)+.1 || r.Y < 0 || r.Y+r.H > 844 {
							t.Fatalf("toolbar action %q outside window: %v", label, r)
						}
					}
					mustClick(t, tt, galleryText(language, "shellContents"))
					if !s.Browser.InfoOpen {
						t.Fatal("contents action did not open drawer")
					}
				})
			}
		}
	}
}
