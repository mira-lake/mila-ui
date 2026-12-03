package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestIconPickerLocalizedCatalogAndSource(t *testing.T) {
	zhCat := iconPickerCatalogForLocale("zh-Hans")
	enCat := iconPickerCatalogForLocale("en")

	findLabel := func(locale string, id string) string {
		cat := enCat
		if locale == "zh-Hans" {
			cat = zhCat
		}
		for _, c := range cat.Categories() {
			if c.ID == id {
				return c.Label
			}
		}
		return ""
	}

	if got := findLabel("zh-Hans", "files"); got != "文件" {
		t.Fatalf("zh-Hans files category = %q, want 文件", got)
	}
	if got := findLabel("en", "files"); got != "Files" {
		t.Fatalf("en files category = %q, want Files", got)
	}
	for _, c := range zhCat.Categories() {
		if strings.TrimSpace(c.Label) == "" {
			t.Fatalf("zh-Hans category %q has empty label", c.ID)
		}
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/IconPicker-01")

	for _, tc := range []struct {
		locale      string
		wantSample  string
		wantLabel   string
	}{
		{"zh-Hans", `"files": "文件"`, `Label: "项目图标"`},
		{"en", `"files": "Files"`, `Label: "Project icon"`},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			tt := ui.NewTester(s.View, 1280, 900)
			tt.SetLocale(tc.locale)
			tt.Frame()
			code := s.iconPickerSections().Code
			for _, want := range []string{
				"iconpicker.DefaultCatalog()",
				"iconpicker.NewCatalog(base.Entries(), cats)",
				"Catalog: m.Catalog",
				tc.wantSample,
				tc.wantLabel,
			} {
				if !strings.Contains(code, want) {
					t.Fatalf("IconPicker-01 %s source missing %q:\n%s", tc.locale, want, code)
				}
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "iconpicker_example.go", "package example\n"+code, 0); err != nil {
				t.Fatalf("IconPicker-01 %s source failed to parse: %v\n%s", tc.locale, err, code)
			}
		})
	}
}
