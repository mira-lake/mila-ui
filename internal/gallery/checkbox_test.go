package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCheckboxCatalogIndependentExamplesAndMatchingCode(t *testing.T) {
	for index, id := range checkboxIDs {
		entry, ok := LookupCatalogID(id)
		if !ok || entry.Legacy {
			t.Fatalf("missing %s", id)
		}
		group := "基础控件"
		if index >= 4 {
			group = "场景组合"
		}
		if navigationGroup(entry) != group {
			t.Fatal("classification")
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
			tt := ui.NewTester(s.View, width, 844)
			if !tt.HasText(galleryText("zh-Hans", "checkUsage")) {
				t.Fatalf("%s not visible", id)
			}
			d := &s.Checkboxes.Forms[index]
			before := d.Values
			if err := tt.Click(galleryText("zh-Hans", "checkDisable")); err != nil {
				t.Fatal(err)
			}
			if !d.Disabled || d.Values != before || s.Checkboxes.Forms[(index+1)%6].Disabled {
				t.Fatal("disabled setting reset/leaked")
			}
			code := checkboxCode(index, d, "zh-Hans")
			if !strings.Contains(code, "Disabled: true") {
				t.Fatal("code missed disabled")
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(c *ui.Context){\n"+code+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			tt.SetLocale("en")
			if d.Values != before {
				t.Fatal("locale reset choices")
			}
			s.Close()
		}
	}
}
func TestCheckboxDirectoryPreviewsFitTheirSlots(t *testing.T) {
	s := New()
	defer s.Close()
	for _, width := range []int{208, 310} {
		for _, id := range checkboxIDs {
			e, _ := LookupCatalogID(id)
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Size(float32(width), 152).Clip().Children(func() { s.browserPreview(c, e) })
			}, width, 152)
			for _, label := range []string{"checkLabel", "checkDescriptionLabel", "checkFavorite", "checkBookmark", "checkColor0", "checkColor1", "checkColor2", "checkColor3", "checkColor4", "checkAllLabel", "checkParentLabel", "checkDelivery", "checkMail", "checkDesktop"} {
				if a, ok := tt.AccessByRole(ui.RoleCheckBox, galleryText("zh-Hans", label)); ok {
					if a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width)+.1 || a.Bounds.Y+a.Bounds.H > 152.1 {
						t.Fatalf("%s at%d clipped %s %+v", id, width, label, a.Bounds)
					}
				}
			}
		}
	}
}
