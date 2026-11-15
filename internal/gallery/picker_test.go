package gallery

import (
	"github.com/egoist/mygo/ui"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestSelectCatalogFormsAndCode(t *testing.T) {
	for i, id := range selectIDs {
		e, ok := LookupCatalogID(id)
		if !ok || e.Legacy || e.Index != selectPage(i) {
			t.Fatal(id)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
			tt := ui.NewTester(s.View, width, 844)
			if !tt.HasText(galleryText("zh-Hans", "selectUsage")) {
				t.Fatal("missing actual view")
			}
			if err := tt.Click(galleryText("zh-Hans", "selectDisabled")); err != nil {
				t.Fatal(err)
			}
			d := &s.Selects.Forms[i]
			if !d.Disabled || s.Selects.Previews[i].Disabled || s.Selects.Forms[(i+1)%len(selectIDs)].Disabled {
				t.Fatal("settings leaked")
			}
			code := selectCode(i, d, "zh-Hans")
			if !strings.Contains(code, "Disabled: true") {
				t.Fatal("mismatched code")
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(c *ui.Context){\n"+code+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			s.Close()
		}
	}
}

func selectPage(index int) int {
	if index >= 9 {
		return 425 + index - 9
	}
	if index == 8 {
		return 424
	}
	return 131 + index
}
