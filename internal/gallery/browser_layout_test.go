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
	s.RestoreBrowserLocation("#components/input-text")
	tt := newGalleryTester(t, s.View, 390, 844)
	mustClick(t, tt, "项目名称")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("布局切换后保留的稿")
	mustClick(t, tt, "组件目录")
	if !s.Browser.NavigationOpen {
		t.Fatal("navigation did not open")
	}
	mustClick(t, tt, navigationText("zh-Hans", "输入框"))
	if s.Browser.NavigationOpen || s.Mode != "module" {
		t.Fatal("navigation did not select and dismiss")
	}
	s.BrowserBack()
	tt.Frame()
	if s.Page != 96 || inputExampleState(&s.InputFamily.Examples, "plain").Value.Peek() != "布局切换后保留的稿" {
		t.Fatal("back lost original example draft")
	}
	mustClick(t, tt, "组件目录")
	tt.Key(0, ui.KeyEscape)
	if s.Browser.NavigationOpen || !tt.Focused("组件目录") {
		t.Fatal("navigation dismissal did not restore focus")
	}
	for _, width := range []int{768, 1180, 1280, 1440, 390} {
		tt.Resize(float32(width), 844)
		tt.Frame()
	}
	if inputExampleState(&s.InputFamily.Examples, "plain").Value.Peek() != "布局切换后保留的稿" || s.Page != 96 {
		t.Fatal("layout changes lost original example state")
	}
}

func TestBrowserContentsSurfaceStaysClosedAfterWideLayout(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/DesignFoundation-01")
	tt := newGalleryTester(t, s.View, 390, 844)
	mustClick(t, tt, "本页目录")
	if !s.Browser.InfoOpen {
		t.Fatal("contents surface did not open")
	}
	tt.Resize(1280, 844)
	tt.Resize(390, 844)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "本页目录"); ok || s.Browser.InfoOpen {
		t.Fatal("contents surface reopened without activation")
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
	s.RestoreBrowserLocation("#components/86")
	if s.Mode != "" || s.Page != 86 {
		t.Fatal("explicit numeric example alias no longer opens")
	}
}

func TestBrowserSidebarSeparatesDisclosureAndRoute(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly, s.Page = true, 86
	tt := newGalleryTester(t, s.View, 1440, 900)
	before := s.BrowserLocation()
	clickGroupArrow := func() {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", browserGroup(86)))
		if !ok {
			t.Fatal("missing group row")
		}
		tt.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W - 16, Y: row.Bounds.Y + row.Bounds.H/2})
	}
	clickGroupArrow()
	if *s.browserGroupOpen(browserGroup(86)) || s.BrowserLocation() != before {
		t.Fatal("section disclosure navigated or failed to fold")
	}
	// Search exposes matches without overwriting the saved folded state.
	s.Query = "按钮"
	s.routeChanged()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", catalogEntry(86))); !ok || *s.browserGroupOpen(browserGroup(86)) {
		t.Fatal("search did not expose the match independently of saved disclosure")
	}
	s.Query = ""
	s.routeChanged()
	tt.Frame()
	clickGroupArrow()
	// These retained entries remain adjacent within their original module;
	// foundation now has its own explicit Visual Standards destination.
	mustClick(t, tt, sidebarName("zh-Hans", catalogEntry(86)))
	tt.Key(0, ui.KeyDown)
	if s.Page != 87 || s.Browser.NavigationSelected != "button-icon-text" {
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
	tt := newGalleryTester(t, s.View, 390, 844)
	mustClick(t, tt, "代码展示")
	for range 2 {
		mustClick(t, tt, "显示图标")
		if s.sidebarExamples().Forms[1].Selected != "code" || s.sidebarExamples().Forms[1].Changes != 1 || !s.sidebarExamples().Forms[1].Nodes[1].Expanded || !s.sidebarExamples().Forms[1].Nodes[2].Expanded || s.Page != 95 {
			t.Fatal("icon presentation changed navigation, disclosure or callback count")
		}
	}
	tt.Resize(1440, 900)
	tt.Frame()
	if !s.sidebarExamples().Forms[1].WithIcons || s.sidebarExamples().Forms[1].Selected != "code" {
		t.Fatal("responsive layout discarded the selected variant or item")
	}
	mustClick(t, tt, galleryText("zh-Hans", "shellLight"))
	if s.Dark {
		t.Fatal("the appearance segments did not apply the light theme")
	}
	if s.sidebarExamples().Forms[1].Selected != "code" || !s.sidebarExamples().Forms[1].WithIcons {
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
			tt := newGalleryTester(t, s.View, float32(width), float32(height))
			name := fmt.Sprintf("layout-dark%v-%d", dark, width)
			shot(t, tt, name+"-top")
			tt.Scroll(ui.Point{X: float32(width) / 2, Y: float32(height) - 80}, 0, 420)
			tt.Frame()
			shot(t, tt, name+"-middle")
			tt.Scroll(ui.Point{X: float32(width) / 2, Y: float32(height) - 80}, 0, 10000)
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
	for _, tc := range []struct {
		name, route string
		w, h        int
		dark        bool
	}{
		{"detail-button-1920-light", "#components/Button-01", 1920, 1000, false},
		{"detail-badge-1920-light", "#components/Badge-01", 1920, 1000, false},
		{"detail-checkbox-1920-dark", "#components/Checkbox-01", 1920, 1000, true},
		{"detail-table-1920-light", "#components/Table-01", 1920, 1000, false},
		{"module-badge-1920-light", "#components/module/badge", 1920, 1000, false},
		{"catalog-1920-light", "#components", 1920, 1000, false},
		{"detail-button-390-light", "#components/Button-01", 390, 844, false},
	} {
		s := New()
		s.ComponentsOnly, s.Dark = true, tc.dark
		s.RestoreBrowserLocation(tc.route)
		tt := newGalleryTester(t, s.View, float32(tc.w), float32(tc.h))
		shot(t, tt, tc.name)
		s.Close()
	}
}

func TestBrowserUltrawideKeepsExampleBesideUsage(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly, s.Page = true, 86
	s.Category = browserGroup(86)
	tt := newGalleryTester(t, s.View, 1920, 900)
	var prevGap float32
	for _, width := range []int{1920, 2160, 2560} {
		tt.Resize(float32(width), 900)
		tt.Frame()
		example, ok := tt.Find("保存")
		if !ok {
			t.Fatal("example missing")
		}
		info, ok := tt.Find("本页目录")
		if !ok {
			t.Fatal("context missing")
		}
		group, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", browserGroup(86)))
		if !ok {
			t.Fatal("sidebar missing")
		}
		if group.Bounds.X > 32 {
			t.Fatalf("sidebar not anchored to left edge at %d: x=%g", width, group.Bounds.X)
		}
		if float32(width)-info.X > 220 {
			t.Fatalf("contents not anchored to right edge at %d: x=%g", width, info.X)
		}
		gap := info.X - example.X
		if width > 1920 && gap <= prevGap {
			t.Fatalf("center stage did not expand breathing room at %d: prev=%g now=%g", width, prevGap, gap)
		}
		prevGap = gap
		mustClick(t, tt, "保存")
	}
	group, _ := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", browserGroup(86)))
	component, _ := tt.AccessByRole(ui.RoleTreeItem, sidebarName("zh-Hans", catalogEntry(86)))
	if group.Selected || group.Checked || !(component.Selected || component.Checked) {
		t.Fatal("group and current component selection are ambiguous")
	}
	// Single-section pages hide the right-side TOC completely to reclaim full content width.
	s.RestoreBrowserLocation("#components/Sidebar-02")
	tt.Resize(1920, 900)
	tt.Frame()
	if _, ok := tt.Find("本页目录"); ok {
		t.Fatal("single-section Sidebar-02 unexpectedly rendered right-side TOC at 1920")
	}
	s.Category = browserGroup(86)
	s.browserNavigate(86, "~")
	tt.Frame()
	mustClick(t, tt, "返回目录")
	group, _ = tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", browserGroup(86)))
	if s.Category != browserGroup(86) || !group.Selected {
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
					siblings, _ := siblingModuleEntries(catalogEntry(s.Page))
					if len(siblings) == 0 {
						t.Fatal("Sidebar-02 has no sibling module entries")
					}
					tt := newGalleryTester(t, s.View, float32(width), 844)
					tt.SetLocale(language)
					for _, label := range []string{
						galleryText(language, "shellBack"),
						galleryText(language, "moduleViewAll", map[string]any{"count": len(siblings)}),
						galleryText(language, "siblingPrev"), galleryText(language, "siblingNext"),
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
					if _, ok := tt.AccessByRole(ui.RoleButton, galleryText(language, "shellContents")); ok {
						t.Fatal("single-section Sidebar-02 should hide narrow contents button")
					}
					// Multi-section page shows the narrow contents trigger and opens its drawer.
					s.RestoreBrowserLocation("#components/DesignFoundation-01")
					tt.Frame()
					mustClick(t, tt, galleryText(language, "shellContents"))
					if !s.Browser.InfoOpen {
						t.Fatal("contents action did not open drawer on multi-section page")
					}
				})
			}
		}
	}
}
