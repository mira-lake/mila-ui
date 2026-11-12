package gallery

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

// Capture the actual components-only entry at the same four viewport sizes.
func TestBrowserEvidence(t *testing.T) {
	if os.Getenv("MILA_EVIDENCE") == "" {
		t.Skip("screenshots requested explicitly")
	}
	for _, dark := range []bool{false, true} {
		for _, width := range []int{1440, 1180, 768, 390} {
			s := New()
			s.ComponentsOnly = true
			s.Mode = "catalog"
			s.Dark = dark
			height := 900
			if width == 390 {
				height = 844
			}
			tt := ui.NewTester(s.View, width, height)
			prefix := fmt.Sprintf("browser-dark%v-%d", dark, width)
			shot(t, tt, prefix+"-top")
			x := float32(width) / 2
			tt.Scroll(x, 600, 0, 850)
			tt.Frame()
			shot(t, tt, prefix+"-middle")
			tt.Scroll(x, 600, 0, 100000)
			tt.Frame()
			shot(t, tt, prefix+"-end")
			s.Close()
		}
	}
}

// Static directory excerpts are generated offline from the original consumer,
// at readable component scale. No gallery host or service execution is started.
func TestGenerateBrowserPreviews(t *testing.T) {
	if os.Getenv("MILA_GENERATE_PREVIEWS") != "1" {
		t.Skip("explicit asset generation only")
	}
	for _, dark := range []bool{false, true} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		for page := range pageNames {
			if liveBrowserPreview(page) {
				continue
			}
			s := New()
			s.Page = page
			s.Dark = dark
			appearance := mila.AppearanceLight
			if dark {
				appearance = mila.AppearanceDark
			}
			s.AdoptAppearance(mila.NewAppearance(mila.AppearanceOptions{Mode: appearance}))
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(s.Appearance.Theme)
				ui.Column(c).Fill().Background(c.Theme().Background).Children(func() { s.componentBody(c, 360, 16, true) })
			}, 360, 600)
			top := float32(600)
			for _, role := range []ui.Role{ui.RoleButton, ui.RoleTextField, ui.RoleCheckBox, ui.RolePopUpButton, ui.RoleTab} {
				if info, ok := tt.AccessByRole(role, ""); ok && info.Bounds.H > 0 && info.Bounds.Y < top {
					top = info.Bounds.Y
				}
			}
			y := max(0, min(424, int(top)-20))
			if top == 600 {
				y = 72
			}
			img := tt.Image().SubImage(image.Rect(0, y, 360, y+176))
			f, err := os.Create(fmt.Sprintf("preview-assets/%s-%02d.png", mode, page))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, img)
			closeErr := f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
			s.Close()
		}
	}
}

func TestBrowserTaxonomyAndAssets(t *testing.T) {
	if len(Catalog()) != PageCount() {
		t.Fatal("catalogue/page count mismatch")
	}
	seen := map[int]bool{}
	for _, group := range browserGroups {
		entries := browserMatches("", group)
		for _, e := range entries {
			if seen[e.Index] {
				t.Fatalf("duplicate %d", e.Index)
			}
			seen[e.Index] = true
			if browserUsage[e.Doc] == "" {
				t.Fatalf("missing usage for %d: %s", e.Index, e.Doc)
			}
			if _, err := os.Stat("../../" + e.Doc); err != nil {
				t.Fatal(err)
			}
			if !liveBrowserPreview(e.Index) {
				for _, mode := range []string{"light", "dark"} {
					if _, err := browserPreviewFiles.ReadFile(fmt.Sprintf("preview-assets/%s-%02d.png", mode, e.Index)); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
	if len(seen) != PageCount() {
		t.Fatalf("unclassified parts: %d", len(seen))
	}
}

func TestBrowserNavigationAndPreviewIsolation(t *testing.T) {
	for _, width := range []int{1440, 1180, 768, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.Mode = "catalog"
			tt := ui.NewTester(s.View, width, 844)
			if width < 900 {
				mustClick(t, tt, "组件目录")
			}
			if err := tt.Click("搜索名称或用途"); err != nil {
				t.Fatal(err)
			}
			tt.Type("按钮与动作组")
			if width < 900 {
				tt.Key(0, ui.KeyEscape)
			}
			if err := tt.Click("主要动作"); err != nil {
				t.Fatal(err)
			}
			if s.Mode != "catalog" || s.Browser.PreviewCount != 1 || s.Count != 0 {
				t.Fatal("card control navigated or contaminated full demo")
			}
			if err := tt.Click(browserName(catalogEntry(1))); err != nil {
				t.Fatal(err)
			}
			if s.Mode != "" || s.Page != 1 {
				t.Fatal("example route did not match component")
			}
			if err := tt.Click("主要动作"); err != nil {
				t.Fatal(err)
			}
			if s.Count != 1 {
				t.Fatal("original interactive body lost")
			}
			if width < 1380 {
				if err := tt.Click("本页目录"); err != nil {
					t.Fatal(err)
				}
				if !s.Browser.InfoOpen {
					t.Fatal("context panel not opened")
				}
				tt.Key(0, ui.KeyEscape)
				if s.Browser.InfoOpen {
					t.Fatal("Escape did not dismiss usage")
				}
			} else if _, ok := tt.Find("本页目录"); !ok {
				t.Fatal("wide context missing")
			}
			s.BrowserBack()
			tt.Frame()
			if s.Mode != "catalog" || s.Query != "按钮与动作组" || s.Browser.PreviewCount != 1 {
				t.Fatal("back lost catalog context")
			}
			s.BrowserForward()
			tt.Frame()
			if s.Page != 1 || s.Mode != "" || s.Count != 1 {
				t.Fatal("forward lost original demo state")
			}
			if err := tt.Click("返回目录"); err != nil {
				t.Fatal(err)
			}
			if s.Mode != "catalog" || s.Query != "按钮与动作组" {
				t.Fatal("return discarded query")
			}
			if err := tt.Click("清除筛选"); err != nil {
				t.Fatal(err)
			}
			if s.Query != "" || s.Category != "" {
				t.Fatal("reset incomplete")
			}
		})
	}
}

func TestBrowserLocationRoundTrip(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.Mode = "catalog"
	s.Query = "按钮 中文"
	s.Category = browserGroups[0]
	catalog := s.BrowserLocation()
	s.browserNavigate(1, "~")
	detail := s.BrowserLocation()
	s.RestoreBrowserLocation(catalog)
	if s.Mode != "catalog" || s.Query != "按钮 中文" || s.Category != browserGroups[0] {
		t.Fatal("catalog round trip")
	}
	s.RestoreBrowserLocation(detail)
	if s.Page != 1 || s.Mode != "" {
		t.Fatal("detail round trip")
	}
	before := s.BrowserLocation()
	s.RestoreBrowserLocation("#components/999")
	if s.BrowserLocation() != before {
		t.Fatal("invalid page changed route")
	}
}

// Check representative original consumers inside the new bounded shell, not
// just their isolated examples. Keep input/save and overlay semantics intact.
func TestBrowserOriginalConsumers(t *testing.T) {
	for _, width := range []int{1440, 1180, 768, 390} {
		for _, page := range []int{2, 5, 8, 10, 20, 45} {
			t.Run(fmt.Sprintf("%d-%d", width, page), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.Page = page
				s.Dark = false
				var readerBounds ui.Rect
				tt := ui.NewTester(func(c *ui.Context) {
					s.View(c)
					if page == 45 {
						readerBounds = s.ContextReader.Objects[0].Scroll.Bounds(c)
					}
				}, width, 844)
				tt.Frame()
				switch page {
				case 2:
					mustClick(t, tt, "示例名称")
					tt.Key(ui.Ctrl, ui.KeyA)
					tt.Type("保留的中文稿")
					tt.Key(0, ui.KeyEnter)
					if s.Fields.Name != "保留的中文稿" || s.Fields.NameSave != mila.Saving {
						t.Fatal("original input/submit changed")
					}
				case 5:
					mustClick(t, tt, "搜索候选")
					tt.Type("Beta")
					tt.Key(0, ui.KeyEscape)
					if s.Navigation.Selected != "item-a" || s.Navigation.Confirmations != 0 {
						t.Fatal("search implicitly selected")
					}
				case 8:
					mustClick(t, tt, "动作 object-a")
					tt.Key(0, ui.KeyEscape)
					if !tt.Focused("动作 object-a") {
						t.Fatal("menu focus return")
					}
				case 10:
					mustClick(t, tt, "打开对话框")
					mustClick(t, tt, "面板本地稿")
					tt.Type("浮层保留稿")
					tt.Key(0, ui.KeyEscape)
					if s.Overlays.Dialog || s.Overlays.Draft != "浮层保留稿" {
						t.Fatal("overlay dismiss changed draft")
					}
				case 20:
					before := s.Reading.Objects[0].Source
					mustClick(t, tt, "追加合成片段")
					if s.Reading.Objects[0].Source == before {
						t.Fatal("reading append unavailable")
					}
				case 45:
					if _, ok := tt.Find("分类与统计口径"); !ok {
						t.Fatal("complex reader missing")
					}
					if readerBounds.H < 100 || readerBounds.Y+readerBounds.H > 844 || readerBounds.X < 0 || readerBounds.X+readerBounds.W > float32(width) {
						t.Fatalf("complex reader bounds: %+v", readerBounds)
					}
				}
				shot(t, tt, fmt.Sprintf("browser-body-%d-%d", page, width))
			})
		}
	}
}

func TestBrowserResizeRetainsCatalogAndDraft(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.Mode = "catalog"
	// Keep the input preview in view while retaining enough results to scroll.
	s.Query = "输入与选择"
	s.Category = pendingGroup
	tt := ui.NewTester(s.View, 1440, 900)
	mustClick(t, tt, "预览项目名称")
	tt.Type("目录里的当前稿")
	tt.Scroll(800, 650, 0, 600)
	tt.Frame()
	offset := s.Browser.CatalogScroll.Y
	if offset <= 0 {
		t.Fatal("test did not exercise a scrolled directory")
	}
	for _, width := range []int{1180, 768, 390, 1440} {
		tt.SetSize(width, 844)
		tt.Frame()
	}
	if s.Browser.PreviewDraft != "目录里的当前稿" {
		t.Fatal("resize cleared draft")
	}
	// A shorter narrow document may clamp scroll; returning from a selected
	// example must retain the current directory offset rather than reset it.
	offset = s.Browser.CatalogScroll.Y
	s.browserNavigate(1, "~")
	tt.Frame()
	s.browserNavigate(-1, "~")
	tt.Frame()
	if s.Browser.CatalogScroll.Y != offset {
		t.Fatal("return reset directory scroll")
	}
}

func TestBrowserSmallPreviewsKeepNativeSelection(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.Mode = "catalog"
	// Exercise the retained native preview, independently of new search matches.
	s.Category = pendingGroup
	s.Query = "分段"
	tt := ui.NewTester(s.View, 390, 844)
	mustClick(t, tt, "详情")
	if s.Browser.PreviewSegment != 1 || s.Mode != "catalog" {
		t.Fatal("preview radio selection was lost or navigated")
	}
	mustClick(t, tt, "月之亮面")
	if s.Browser.PreviewSegment != 1 {
		t.Fatal("theme reset preview selection")
	}
	s.Query = "选择与保存"
	tt.Frame()
	mustClick(t, tt, "接收更新提醒")
	if !s.Browser.PreviewChecked || s.Mode != "catalog" {
		t.Fatal("preview checkbox lost native state")
	}
}
