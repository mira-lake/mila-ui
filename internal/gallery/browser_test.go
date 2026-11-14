package gallery

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBrowserScreenshots(t *testing.T) {
	if os.Getenv("MILA_EVIDENCE") == "" {
		t.Skip("explicit screenshot capture only")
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
			tt.Scroll(x, 600, 0, 1800)
			tt.Frame()
			shot(t, tt, prefix+"-end")
			s.Close()
		}
	}
}

// Static directory excerpts are generated offline from the original consumer.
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
			if pageNames[page] == "" || liveBrowserPreview(page) || (os.Getenv("MILA_PREVIEW_PAGE") != "" && os.Getenv("MILA_PREVIEW_PAGE") != fmt.Sprint(page)) {
				continue
			}
			s := New()
			s.Page = page
			s.Dark = dark
			appearance := theme.AppearanceLight
			if dark {
				appearance = theme.AppearanceDark
			}
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: appearance}))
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

func TestBrowserNavigationAndRoundTrip(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.Mode = "catalog"
	s.Query = "按钮"
	s.Category = browserGroups[1]
	catalog := s.BrowserLocation()
	s.browserNavigate(86, "~")
	detail := s.BrowserLocation()
	s.RestoreBrowserLocation(catalog)
	if s.Mode != "catalog" || s.Query != "按钮" || s.Category != browserGroups[1] {
		t.Fatal("catalog round trip")
	}
	s.RestoreBrowserLocation(detail)
	if s.Page != 86 || s.Mode != "" {
		t.Fatal("detail round trip")
	}
	before := s.BrowserLocation()
	s.RestoreBrowserLocation("#components/999")
	if s.BrowserLocation() != before {
		t.Fatal("invalid page changed route")
	}
}

func TestBrowserResizeRetainsCatalogAndDraft(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.Mode = "catalog"
	s.Query = "普通输入框"
	tt := ui.NewTester(s.View, 1440, 900)
	mustClick(t, tt, "项目名称")
	tt.Type("目录里的当前稿")
	for _, width := range []int{1180, 768, 390, 1440} {
		tt.SetSize(width, 844)
		tt.Frame()
	}
	if inputExampleState(&s.InputFamily.Previews, "input-text").Value != "目录里的当前稿" {
		t.Fatal("resize cleared draft")
	}
}
