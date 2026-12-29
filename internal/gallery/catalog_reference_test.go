package gallery

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCatalogSearchCopiedReferences(t *testing.T) {
	for _, tc := range []struct {
		query, group string
		codes        []string
	}{
		{"'ContextMeter-02'", "", []string{"ContextMeter-02"}},
		{"「contextmeter-02」。", "", []string{"ContextMeter-02"}},
		{"（ContextMeter-02），", "", []string{"ContextMeter-02"}},
		{"说明ContextMeter-02的入口", "", []string{"ContextMeter-02"}},
		{"See“ContextMeter-02”here", "", []string{"ContextMeter-02"}},
		{"Refs: ContextMeter-02, `Button-01` and ContextMeter-02.", "", []string{"ContextMeter-02", "Button-01"}},
		{"Refs: ContextMeter-02, Button-01", "操作与导航", []string{"Button-01"}},
		{"https://ui.withmila.dev/?font=system#components/ContextMeter-02?q=Button-01", "", []string{"ContextMeter-02"}},
		{"[Button-01](https://commit.preview.example.test/#components/ContextMeter-02?group=AI+Components)", "", []string{"ContextMeter-02"}},
		{"#components/86?x=ContextMeter-02", "", nil},
		{"#components/button?x=ContextMeter-02", "", nil},
		{"#components/Button-01?x=ContextMeter-02", "", []string{"Button-01"}},
		{"http://127.0.0.1:8000/#components/ContextMeter-02", "", []string{"ContextMeter-02"}},
		{"https://example.test/style/gallery/#components/ContextMeter-02", "", []string{"ContextMeter-02"}},
		{"ContextMeter-020", "", nil},
		{"See preContextMeter-02 and ContextMeter-02_suffix.", "", nil},
		{"See docs/ContextMeter-02.md and q=ContextMeter-02.", "", nil},
		{`See https://example.test/?q="ContextMeter-02" and continue.`, "", nil},
		{"See https://example.test/?q=「ContextMeter-02」 and continue.", "", nil},
		{"See [the form](https://example.test/gallery/#components/ContextMeter-02)、Button-01", "", []string{"ContextMeter-02", "Button-01"}},
		{"See https://example.test/?q=ContextMeter-02 and https://example.test/#notes/ContextMeter-02.", "", nil},
		{"[ContextMeter-02](https://example.test/refs)", "", nil},
		{"https://example.test/style/gallery/ContextMeter-02#notes", "", nil},
		{"https://example.test/style/gallery/#components/ContextMeter-020", "", nil},
		{"#components?q=ContextMeter-02", "", nil},
		{"#components/module/ContextMeter-02", "", nil},
		{"#components/ContextMeter-02/extra", "", nil},
	} {
		t.Run(tc.query, func(t *testing.T) {
			matches := SearchCatalog(tc.query, tc.group)
			codes := make([]string, 0, len(matches))
			for _, entry := range matches {
				codes = append(codes, entry.Code)
			}
			if !slices.Equal(codes, tc.codes) {
				t.Fatalf("search codes = %v, want %v", codes, tc.codes)
			}
		})
	}
}

func TestCatalogClipboardReferencesUseRealSearchField(t *testing.T) {
	for _, tc := range []struct {
		name, locale, query string
		width               int
		direct              bool
	}{
		{"wrapped", "zh-Hans", "「`ContextMeter-02`」", 390, true},
		{"link", "en", "[Open the context panel](https://ui.withmila.dev/#components/ContextMeter-02?q=Button-01)", 1440, true},
		{"link with context", "en", "See https://example.test/gallery/#components/ContextMeter-02?mode=light for comparison", 1440, false},
		{"prose", "zh-Hans", "看一下 ContextMeter-02 的复用入口", 390, false},
		{"two codes", "en", "Compare ContextMeter-02 and Button-01", 1440, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components")
			tt := newGalleryTester(t, s.View, float32(tc.width), 900)
			tt.SetLocale(tc.locale)
			if tc.width == 390 {
				mustClick(t, tt, galleryText(tc.locale, "shellDirectory"))
			}
			mustClick(t, tt, galleryText(tc.locale, "shellSearchLabel"))
			tt.SetClipboard(tc.query)
			tt.Key(ui.Ctrl, ui.KeyV)
			if s.Query != tc.query || s.Mode != "catalog" {
				t.Fatalf("pasting edited the query or navigated: %q, %q", s.Query, s.Mode)
			}
			entry, _ := LookupCatalogCode("ContextMeter-02")
			label := sidebarName(tc.locale, entry)
			result, visible := tt.AccessByRole(ui.RoleTreeItem, label)
			if !visible || result.Offscreen || result.Bounds.H <= 0 {
				t.Fatalf("clipboard query did not display %q", label)
			}
			tt.Key(0, ui.KeyEnter)
			if !tc.direct {
				if s.Mode != "catalog" || s.Query != tc.query {
					t.Fatal("Enter navigated from a prose or multi-code query")
				}
				tt.ClickAt(result.Bounds.Center())
			}
			if s.Mode != "" || s.Code != entry.Code || s.Query != tc.query || s.Browser.NavigationOpen {
				t.Fatalf("opening result lost its identity or original query: %s", s.BrowserLocation())
			}
			s.BrowserBack()
			tt.Frame()
			if s.Mode != "catalog" || s.Query != tc.query {
				t.Fatalf("history did not restore the original pasted filter: %s", s.BrowserLocation())
			}
		})
	}
}

func TestCatalogReferenceClipboardReplacementAndComposition(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("zh-Hans")
	mustClick(t, tt, galleryText("zh-Hans", "shellSearchLabel"))
	tt.Type("看")
	tt.Compose("ContextMeter-02", 10)
	if s.Query != "看" || s.Mode != "catalog" {
		t.Fatalf("preedit changed the committed search: %q, %q", s.Query, s.Mode)
	}
	tt.Type("ContextMeter-02")
	const original = "看ContextMeter-02"
	if s.Query != original {
		t.Fatalf("composed search = %q, want %q", s.Query, original)
	}
	if matches := browserMatches(s.Query, ""); len(matches) != 1 || matches[0].Code != "ContextMeter-02" {
		t.Fatal("committed input method text did not show its full code")
	}

	const replacement = "「Button-01」"
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.SetClipboard(replacement)
	tt.Key(ui.Ctrl, ui.KeyV)
	if s.Query != replacement || s.Mode != "catalog" {
		t.Fatalf("paste did not replace the native selection: %q, %q", s.Query, s.Mode)
	}
	if matches := browserMatches(s.Query, ""); len(matches) != 1 || matches[0].Code != "Button-01" {
		t.Fatal("search did not update from the pasted replacement")
	}
	tt.Command("undo")
	if s.Query != original || s.Mode != "catalog" {
		t.Fatalf("undo after paste = %q, %q", s.Query, s.Mode)
	}
}
