package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCompactBorderedDescriptionsForm(t *testing.T) {
	entry, ok := LookupCatalogCode("Descriptions-09")
	if !ok || entry.ID != compactDescriptionsID || entry.Index != 544 {
		t.Fatal("compact bordered form has no stable locator")
	}
	for _, language := range []string{"zh-Hans", "en"} {
		for _, dark := range []bool{false, true} {
			for _, width := range []int{280, 680} {
				d := compactDescriptionsDemo{}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).Fill().Padding(12).Children(func() { renderCompactDescriptions(c, &d) })
				}, width, 500)
				tt.SetLocale(language)
				for i, item := range compactDescriptionsOptions(&d, language).Items {
					originalItem := descriptionOptions(2, language).Items[i]
					if item.ID != originalItem.ID || item.Value != originalItem.Value {
						t.Fatal("compact variant changed original field identity or data")
					}
					if !tt.HasText(item.Label) || !tt.HasText(item.Value) {
						t.Fatal("compact variant changed the original bordered fields")
					}
				}
				compact, _ := tt.AccessByRole(ui.RoleList, galleryText(language, "compactBorderedDescriptionsLabel"))
				original := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).Fill().Padding(12).Children(func() { descriptions.Descriptions(c, descriptionOptions(2, language)) })
				}, width, 500)
				original.SetLocale(language)
				base, _ := original.AccessByRole(ui.RoleList, descCopy(language, "Profile"))
				if compact.Bounds.H >= base.Bounds.H*.8 || compact.Bounds.X+compact.Bounds.W > float32(width-11) {
					t.Fatalf("compact form did not reduce footprint within the container: %v / %v", compact.Bounds, base.Bounds)
				}
				saveDescriptionsEvidence(t, tt, fmt.Sprintf("Descriptions-09-%s-%d-dark-%v", language, width, dark))
				for _, long := range []bool{false, true} {
					d.LongText = long
					code := compactDescriptionsSource(&d, language)
					if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(c *ui.Context){\n"+code+"\n}", 0); err != nil {
						t.Fatal(err)
					}
					if !strings.Contains(code, "Compact: true, Bordered: true") {
						t.Fatal("usage lost the demonstrated composition")
					}
				}
			}
		}
	}
}

func TestCompactBorderedDescriptionsSettings(t *testing.T) {
	for _, width := range []int{390, 1440} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Descriptions-09")
		tt := ui.NewTester(s.View, width, 1000)
		mustClick(t, tt, metadataText("zh-Hans", "Narrow"))
		mustClick(t, tt, metadataText("zh-Hans", "LongText"))
		d := &s.CompactDescriptions.Form
		if !d.Narrow || !d.LongText || s.CompactDescriptions.Preview.Narrow || s.CompactDescriptions.Preview.LongText || s.Metadata.Forms[0].Narrow {
			t.Fatal("settings changed another mounted instance")
		}
		if !tt.HasText(galleryText("zh-Hans", "compactBorderedDescriptionsLongValue")) || !strings.Contains(compactDescriptionsSource(d, "zh-Hans"), "MaxWidth(280)") {
			t.Fatal("long text or matched usage did not follow settings")
		}
		saveDescriptionsEvidence(t, tt, fmt.Sprintf("Descriptions-09-long-page-%d", width))
		s.Close()
	}
}
