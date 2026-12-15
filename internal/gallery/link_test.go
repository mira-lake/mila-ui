package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"slices"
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
			tt := newGalleryTester(t, s.View, float32(width), 844)
			label := linkCopy("zh-Hans", "Label")
			if index == 1 {
				label = linkCopy("zh-Hans", "InlineLabel")
			}
			mustClick(t, tt, label)
			if got := tt.OpenedURLs(); len(got) != 1 || got[0] != repositoryURL {
				t.Fatal("gallery replaced native navigation with a demo counter")
			}
			mustClick(t, tt, linkCopy("zh-Hans", "Disabled"))
			if !s.Links.Forms[index].Disabled.Peek() || s.Links.Previews[index].Disabled.Peek() || s.Links.Forms[(index+1)%3].Disabled.Peek() {
				t.Fatal("settings crossed original demo owners")
			}
			mustClick(t, tt, label)
			if len(tt.OpenedURLs()) != 1 {
				t.Fatal("disabled gallery link navigated")
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestLinkFormsUseCompiledCanonicalExamples(t *testing.T) {
	s := New()
	defer s.Close()
	for index := range linkIDs {
		codeID := fmt.Sprintf("Link-%02d", index+1)
		want := compiledExample(codeID)
		d := &s.Links.Forms[index]
		for _, language := range []string{"zh-Hans", "en"} {
			s.locale = language
			for _, change := range []func(){
				func() { d.Disabled.Set(!d.Disabled.Peek()) },
				func() { d.Underline.Set(!d.Underline.Peek()) },
				func() { d.External.Set(!d.External.Peek()) },
			} {
				change()
				detail := s.linkSections(index)
				if detail.BuildCode != nil || detail.resolveCode() != want {
					t.Fatalf("%s (%s): expected static compiled example, dynamic=%v", codeID, language, detail.BuildCode != nil)
				}
			}
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(){\n"+want+"\n}", 0); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDocumentLinkOpensFormSourceAtPreviewRevision(t *testing.T) {
	s := New()
	defer s.Close()
	s.PreviewCommit = "first-version"
	entry, _ := LookupCatalogCode("Link-01")
	type destination struct{ ref, code string }
	target := ui.NewSignal(destination{s.PreviewCommit, entry.Code})
	tt := newGalleryTester(t, func() {
		ui.DynamicOn(target.Get, func(destination) { s.documentLink(entry) })
	}, 600, 160)
	for _, item := range []struct{ ref, code, path, language string }{
		{"first-version", "Link-01", "examples/link/link.go", "zh-Hans"},
		{"second-version", "Link-01", "examples/link/link.go", "en"},
		{"second-version", "Button-01", "examples/button/button.go", "en"},
		{"second-version", "Slider-01", "examples/slider/slider.go", "zh-Hans"},
		{"second-version", "Slider-02", "examples/slider/slider.go", "en"},
		{"second-version", "Menu-01", "examples/menu/menu.go", "en"},
		{"second-version", "Menu-02", "examples/menu/menu.go", "zh-Hans"},
		{"second-version", "Composer-01", "examples/composer/composer.go", "en"},
		{"second-version", "Composer-02", "examples/composer/composer.go", "zh-Hans"},
		{"", "ThreadInfo-01", "examples/threadinfo/threadinfo.go", "en"},
		{"", "ToolCall-01", "internal/gallery/tool_call_states.go", "en"},
		{"", "Button-01", "examples/button/button.go", "zh-Hans"},
	} {
		s.PreviewCommit = item.ref
		entry, _ = LookupCatalogCode(item.code)
		target.Set(destination{item.ref, item.code})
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
		want := "https://github.com/mira-lake/mila-ui/blob/" + ref + "/" + item.path
		if got := opened[len(opened)-1]; got != want {
			t.Fatalf("%s: footer opened %q, want %q", item.code, got, want)
		}
	}
	if allocs := testing.AllocsPerRun(100, func() { s.documentTarget(entry) }); allocs != 0 {
		t.Fatal("unchanged migrated document URL is reformatted")
	}
	fallback, _ := LookupCatalogCode("ToolCall-01")
	_ = s.documentTarget(fallback)
	if allocs := testing.AllocsPerRun(100, func() { s.documentTarget(fallback) }); allocs != 0 {
		t.Fatal("unchanged fallback document URL is reformatted")
	}
}

func TestLinkFormsDoNotTransferExampleFocusAcrossRoutes(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Link-01")
	tt := newGalleryTester(t, s.View, 1440, 900)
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

	s.RestoreBrowserLocation("#components/Link-01")
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleLink, label); !ok || a.Offscreen || a.Focused || a.Description != "" {
		t.Fatalf("returning to the basic link after a click: %+v", a)
	}
	tt.Key(0, ui.KeyEnter)
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{repositoryURL}) {
		t.Fatalf("Enter followed the previous form's click: %q", got)
	}
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{repositoryURL, repositoryURL}) {
		t.Fatalf("explicitly focused basic link activation: %q", got)
	}
}

func TestLinkDecorationRetainsFocus(t *testing.T) {
	d := newLinkFamily().Forms[2]
	tt := newGalleryTester(t, func() { renderLink(2, &d) }, 480, 160)
	tt.SetLocale("en")
	label := linkCopy("en", "Label")
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	d.External.Set(false)
	d.Underline.Set(false)
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleLink, label); !ok || !a.Focused || a.Description != "" {
		t.Fatalf("setting change lost the link: %+v", a)
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(tt.OpenedURLs(), []string{repositoryURL}) {
		t.Fatal("focused link did not navigate exactly once")
	}
}
