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
		{"'Context-02'", "", []string{"Context-02"}},
		{"「context-02」。", "", []string{"Context-02"}},
		{"（Context-02），", "", []string{"Context-02"}},
		{"说明Context-02的入口", "", []string{"Context-02"}},
		{"See“Context-02”here", "", []string{"Context-02"}},
		{"Refs: Context-02, `Button-01` and Context-02.", "", []string{"Context-02", "Button-01"}},
		{"Refs: Context-02, Button-01", "操作与导航", []string{"Button-01"}},
		{"https://ui.withmila.dev/?font=system#components/Context-02?q=Button-01", "", []string{"Context-02"}},
		{"[Button-01](https://commit.preview.example.test/#components/Context-02?group=AI+Components)", "", []string{"Context-02"}},
		{"#components/86?x=Context-02", "", []string{"Button-01"}},
		{"#components/button?x=Context-02", "", []string{"Button-01"}},
		{"http://127.0.0.1:8000/#components/Context-02", "", []string{"Context-02"}},
		{"https://example.test/style/gallery/#components/Context-02", "", []string{"Context-02"}},
		{"Context-020", "", nil},
		{"See preContext-02 and Context-02_suffix.", "", nil},
		{"See docs/Context-02.md and q=Context-02.", "", nil},
		{`See https://example.test/?q="Context-02" and continue.`, "", nil},
		{"See https://example.test/?q=「Context-02」 and continue.", "", nil},
		{"See [the form](https://example.test/gallery/#components/Context-02)、Button-01", "", []string{"Context-02", "Button-01"}},
		{"See https://example.test/?q=Context-02 and https://example.test/#notes/Context-02.", "", nil},
		{"[Context-02](https://example.test/refs)", "", nil},
		{"https://example.test/style/gallery/Context-02#notes", "", nil},
		{"https://example.test/style/gallery/#components/Context-020", "", nil},
		{"#components?q=Context-02", "", nil},
		{"#components/module/Context-02", "", nil},
		{"#components/Context-02/extra", "", nil},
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
		{"wrapped", "zh-Hans", "「`Context-02`」", 390, true},
		{"link", "en", "[Open the context panel](https://ui.withmila.dev/#components/Context-02?q=Button-01)", 1440, true},
		{"link with context", "en", "See https://example.test/gallery/#components/Context-02?mode=light for comparison", 1440, false},
		{"prose", "zh-Hans", "看一下 Context-02 的复用入口", 390, false},
		{"two codes", "en", "Compare Context-02 and Button-01", 1440, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components")
			tt := ui.NewTester(s.View, tc.width, 900)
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
			entry, _ := LookupCatalogCode("Context-02")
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
				tt.ClickAt(result.Bounds.X+result.Bounds.W/2, result.Bounds.Y+result.Bounds.H/2)
			}
			if s.Mode != "" || s.Page != entry.Index || s.Query != tc.query || s.Browser.NavigationOpen {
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
	tt := ui.NewTester(s.View, 1440, 900)
	tt.SetLocale("zh-Hans")
	mustClick(t, tt, galleryText("zh-Hans", "shellSearchLabel"))
	tt.Type("看")
	tt.Compose("Context-02", 10)
	if s.Query != "看" || s.Mode != "catalog" {
		t.Fatalf("preedit changed the committed search: %q, %q", s.Query, s.Mode)
	}
	tt.Type("Context-02")
	const original = "看Context-02"
	if s.Query != original {
		t.Fatalf("composed search = %q, want %q", s.Query, original)
	}
	if matches := browserMatches(s.Query, ""); len(matches) != 1 || matches[0].Code != "Context-02" {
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
