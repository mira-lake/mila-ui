package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLinkFormsSettingsUsageAndNativeNavigation(t *testing.T) {
	for index, id := range linkIDs {
		entry, ok := LookupCatalogID(id)
		if !ok || entry.Index != 160+index || entry.Code != fmt.Sprintf("Link-%02d", index+1) || entry.Legacy || navigationGroup(entry) == pendingGroup {
			t.Fatalf("link registration: %+v", entry)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + entry.Code)
			tt := ui.NewTester(s.View, width, 844)
			label := linkCopy("zh-Hans", "Label")
			if index == 1 {
				label = linkCopy("zh-Hans", "InlineLabel")
			}
			mustClick(t, tt, label)
			if got := tt.OpenedURLs(); len(got) != 1 || got[0] != linkDemoURL {
				t.Fatal("gallery replaced native navigation with a demo counter")
			}
			mustClick(t, tt, linkCopy("zh-Hans", "Disabled"))
			if !s.Links.Forms[index].Disabled || s.Links.Previews[index].Disabled || s.Links.Forms[(index+1)%3].Disabled {
				t.Fatal("settings crossed original demo owners")
			}
			mustClick(t, tt, label)
			if len(tt.OpenedURLs()) != 1 {
				t.Fatal("disabled gallery link navigated")
			}
			s.Close()
		}
	}
}
func TestLinkCodeCacheTracksEveryConfiguration(t *testing.T) {
	for index := range linkIDs {
		d := newLinkFamily().Forms[index]
		for _, language := range []string{"zh-Hans", "en", "zh-Hans"} {
			for _, change := range []func(){func() { d.Disabled = !d.Disabled }, func() { d.Underline = !d.Underline }, func() { d.External = !d.External }} {
				change()
				code := linkCode(index, &d, language)
				if !strings.Contains(code, "Disabled: "+strconv.FormatBool(d.Disabled)) || !strings.Contains(code, "Underline: "+strconv.FormatBool(d.Underline)) {
					t.Fatal("usage does not match preview settings")
				}
				if index == 1 && !strings.Contains(code, "ui.RichText") {
					t.Fatal("inline usage is not inline")
				}
				if index == 2 && !strings.Contains(code, "External: "+strconv.FormatBool(d.External)) {
					t.Fatal("external marker not reflected in usage")
				}
				if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(c *ui.Context){\n"+code+"\n}", 0); err != nil {
					t.Fatal(err)
				}
				if allocs := testing.AllocsPerRun(100, func() { linkCode(index, &d, language) }); allocs != 0 {
					t.Fatal("unchanged source is regenerated")
				}
			}
		}
	}
}

func TestDocumentLinkKeepsOriginalVersionAndDocument(t *testing.T) {
	s := New()
	defer s.Close()
	s.PreviewCommit = "first-version"
	entry, _ := LookupCatalogCode("Link-01")
	tt := ui.NewTester(func(c *ui.Context) { s.documentLink(c, entry) }, 600, 160)
	for _, item := range []struct{ ref, doc, language string }{
		{"first-version", "docs/components/link.md", "zh-Hans"},
		{"second-version", "docs/components/link.md", "en"},
		{"second-version", "docs/components/menu.md", "zh-Hans"},
		{"", "docs/components/link.md", "en"},
	} {
		s.PreviewCommit = item.ref
		entry.Doc = item.doc
		tt.SetLocale(item.language)
		label := galleryText(item.language, "documentLink01")
		a, ok := tt.AccessByRole(ui.RoleLink, label)
		if !ok || a.Disabled || a.Description == "" {
			t.Fatalf("current footer metadata: %+v", a)
		}
		mustClick(t, tt, label)
		opened := tt.OpenedURLs()
		ref := item.ref
		if ref == "" {
			ref = "main"
		}
		if opened[len(opened)-1] != "https://github.com/mira-lake/mila-ui/blob/"+ref+"/"+item.doc {
			t.Fatal("footer uses a stale version/document target")
		}
	}
	if allocs := testing.AllocsPerRun(100, func() { s.documentTarget(entry) }); allocs != 0 {
		t.Fatal("unchanged document URL is reformatted")
	}
}
