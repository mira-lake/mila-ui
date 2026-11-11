package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSliderCatalogFormsAndCode(t *testing.T) {
	for i, id := range sliderIDs {
		e, ok := LookupCatalogID(id)
		if !ok || e.Legacy || e.Index != 139+i || navigationGroup(e) != "基础控件" {
			t.Fatal(id)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
			tt := ui.NewTester(s.View, width, 844)
			if !tt.HasText(galleryText("zh-Hans", "sliderUsage")) {
				t.Fatal("missing real view")
			}
			if err := tt.Click(galleryText("zh-Hans", "sliderDisabled")); err != nil {
				t.Fatal(err)
			}
			d := &s.Sliders.Forms[i]
			if !d.Disabled || s.Sliders.Previews[i].Disabled || s.Sliders.Forms[(i+1)%6].Disabled {
				t.Fatal("settings leaked")
			}
			code := sliderCode(i, d, "zh-Hans")
			if !strings.Contains(code, "Disabled: true") {
				t.Fatal("usage mismatch")
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(c *ui.Context){\n"+code+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			s.Close()
		}
	}
}
