package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCompactBorderedDescriptionsForm(t *testing.T) {
	entry, ok := LookupCatalogCode("Descriptions-04")
	if !ok || entry.ID != compactDescriptionsID || entry.Index != 544 {
		t.Fatal("compact bordered form has no stable locator")
	}
	for _, language := range []string{"zh-Hans", "en"} {
		for _, dark := range []bool{false, true} {
			for _, width := range []int{280, 680} {
				d := compactDescriptionsDemo{}
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(theme.Theme(dark))
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { renderCompactDescriptions(&d) })
				}, float32(width), 500)
				tt.SetLocale(language)
				compactItems, _ := compactDescriptionsOptions(&d, language)
				origItems, origOpts := descriptionOptions(2, language)
				for i, item := range compactItems {
					originalItem := origItems[i]
					if item.ID != originalItem.ID || prop.ReadText(item.Value) != prop.ReadText(originalItem.Value) {
						t.Fatal("compact variant changed original field identity or data")
					}
					if !tt.HasText(prop.ReadText(item.Label)) || !tt.HasText(prop.ReadText(item.Value)) {
						t.Fatal("compact variant changed the original bordered fields")
					}
				}
				compact, _ := tt.AccessByRole(ui.RoleList, galleryText(language, "compactBorderedDescriptionsLabel"))
				original := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(theme.Theme(dark))
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { descriptions.Descriptions(origItems, origOpts) })
				}, float32(width), 500)
				original.SetLocale(language)
				base, _ := original.AccessByRole(ui.RoleList, descCopy(language, "Profile"))
				if compact.Bounds.H >= base.Bounds.H*.8 || compact.Bounds.X+compact.Bounds.W > float32(width-11) {
					t.Fatalf("compact form did not reduce footprint within the container: %v / %v", compact.Bounds, base.Bounds)
				}
				saveDescriptionsEvidence(t, tt, fmt.Sprintf("Descriptions-04-%s-%d-dark-%v", language, width, dark))
				tt.Close()
				original.Close()
			}
		}
	}
	s := New()
	defer s.Close()
	want := compiledExample("Descriptions-04")
	for _, language := range []string{"zh-Hans", "en"} {
		s.locale = language
		detail := s.compactDescriptionsSections()
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("Descriptions-04 (%s) expected static compiled example", language)
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(){\n"+want+"\n}", 0); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(want, "Compact:  true") || !strings.Contains(want, "Bordered: true") {
		t.Fatal("usage lost the demonstrated composition")
	}
}

func TestCompactBorderedDescriptionsSettings(t *testing.T) {
	for _, width := range []int{390, 1440} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Descriptions-04")
		tt := newGalleryTester(t, s.View, float32(width), 1000)
		s.CompactDescriptions.Preview.init()
		s.CompactDescriptions.Module.init()
		mustClick(t, tt, metadataText("zh-Hans", "Narrow"))
		mustClick(t, tt, metadataText("zh-Hans", "LongText"))
		d := &s.CompactDescriptions.Form
		if !d.Narrow.Peek() || !d.LongText.Peek() || s.CompactDescriptions.Preview.Narrow.Peek() || s.CompactDescriptions.Preview.LongText.Peek() ||
			s.CompactDescriptions.Module.Narrow.Peek() || s.CompactDescriptions.Module.LongText.Peek() || s.Metadata.Forms[0].Narrow.Peek() {
			t.Fatal("settings changed another mounted instance")
		}
		if !tt.HasText(galleryText("zh-Hans", "compactBorderedDescriptionsLongValue")) {
			t.Fatal("long text did not follow settings")
		}
		detail := s.compactDescriptionsSections()
		if detail.BuildCode != nil || detail.resolveCode() != compiledExample("Descriptions-04") {
			t.Fatal("Descriptions-04 code should remain the static compiled example")
		}
		saveDescriptionsEvidence(t, tt, fmt.Sprintf("Descriptions-04-long-page-%d", width))
		tt.Close()
		s.Close()
	}
}

func TestCompactDescriptionsMountedBindings(t *testing.T) {
	var d compactDescriptionsDemo
	tt := newGalleryTester(t, func() { renderCompactDescriptions(&d) }, 680, 500)
	tt.SetLocale("en")
	label := galleryText("en", "compactBorderedDescriptionsLabel")
	note := galleryText("en", "compactBorderedDescriptionsLongValue")
	d.Narrow.Set(true)
	d.LongText.Set(true)
	tt.Frame()
	if list, ok := tt.AccessByRole(ui.RoleList, label); !ok || list.Bounds.W != 280 || !tt.HasText(note) {
		t.Fatalf("narrow description or long value missing: %+v", list)
	}
	d.LongText.Set(false)
	d.Narrow.Set(false)
	tt.Frame()
	if list, ok := tt.AccessByRole(ui.RoleList, label); !ok || list.Bounds.W != 520 || tt.HasText(note) {
		t.Fatalf("restoring the description left stale content: %+v", list)
	}
}
