package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"slices"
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
			if got := tt.OpenedURLs(); len(got) != 1 || got[0] != repositoryURL {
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

func TestDocumentLinkOpensFormSourceAtPreviewRevision(t *testing.T) {
	s := New()
	defer s.Close()
	s.PreviewCommit = "first-version"
	entry, _ := LookupCatalogCode("Link-01")
	tt := ui.NewTester(func(c *ui.Context) { s.documentLink(c, entry) }, 600, 160)
	for _, item := range []struct{ ref, code, file, language string }{
		{"first-version", "Link-01", "link.go", "zh-Hans"},
		{"second-version", "Link-01", "link.go", "en"},
		{"second-version", "Composer-01", "composer.go", "en"},
		{"second-version", "Composer-02", "composer_completion.go", "zh-Hans"},
		{"", "ThreadInfo-01", "threadinfo.go", "en"},
	} {
		s.PreviewCommit = item.ref
		entry, _ = LookupCatalogCode(item.code)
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
		if opened[len(opened)-1] != "https://github.com/mira-lake/mila-ui/blob/"+ref+"/internal/gallery/"+item.file {
			t.Fatal("footer uses a stale source path or revision")
		}
	}
	if allocs := testing.AllocsPerRun(100, func() { s.documentTarget(entry) }); allocs != 0 {
		t.Fatal("unchanged document URL is reformatted")
	}
}

func TestLinkFormsDoNotTransferExampleFocusAcrossRoutes(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Link-01")
	tt := ui.NewTester(s.View, 1440, 900)
	label := linkCopy("zh-Hans", "Label")
	for i := 0; i < 100 && !tt.Focused(label); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused(label) {
		t.Fatal("Tab did not reach the Link-01 destination")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused(label) {
		t.Fatal("Shift+Tab did not return to the Link-01 destination")
	}
	tt.Frame()
	if !tt.Focused(label) {
		t.Fatal("rebuilding the same form lost destination focus")
	}

	s.RestoreBrowserLocation("#components/Link-03")
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleLink, label)
	if !ok || a.Description == "" {
		t.Fatalf("decorated Link-03 destination did not mount: %+v", a)
	}
	if a.Focused {
		t.Error("Link-03 inherited focus from Link-01")
	}
	tt.Key(0, ui.KeyEnter)
	if got := tt.OpenedURLs(); len(got) != 0 {
		t.Fatalf("Enter after route replacement activated an unselected destination: %q", got)
	}

	mustClick(t, tt, linkCopy("zh-Hans", "External"))
	s.RestoreBrowserLocation("#components/Link-02")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleLink, linkCopy("zh-Hans", "InlineLabel")); !ok {
		t.Fatal("inline Link-02 destination did not mount")
	}
	s.RestoreBrowserLocation("#components/Link-03")
	tt.Frame()
	a, ok = tt.AccessByRole(ui.RoleLink, label)
	if !ok || a.Focused || a.Description != "" {
		t.Fatalf("returning lost the Link-03 setting or transferred focus: %+v", a)
	}
	mustClick(t, tt, label)
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{repositoryURL}) {
		t.Fatalf("remounted Link-03 activation: %q", got)
	}
}
