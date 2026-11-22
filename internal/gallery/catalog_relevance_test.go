package gallery

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCatalogRelevanceAndRestoration(t *testing.T) {
	for _, tc := range []struct{ query, code string }{
		{"DatePicker-01", "DatePicker-01"}, {"date-picker-basic", "DatePicker-01"},
		{"词与字符级差异", "TextDiff-01"},
		{"Custom Code Completions", "CodeEditor-08"},
		{"Verification Code Input", "CodeInput-01"},
		{"MarkdownReader-10", "MarkdownReader-10"}, {"Split Button", "Button-07"},
	} {
		matches := browserMatches(tc.query, "")
		if len(matches) == 0 || matches[0].Code != tc.code {
			t.Fatalf("%q first=%v, want %s", tc.query, matches, tc.code)
		}
	}
	for _, q := range []string{"日期", "撤销"} {
		groups := browserCatalogProjection(q, "").groups
		want := "专业组件"
		if q == "撤销" {
			want = "基础控件"
		}
		if q == "撤销" && browserMatches(q, "")[0].Code != "Button-16" {
			t.Fatal("purpose-only hold duration still precedes undo title")
		}
		if groups[0] != want {
			t.Fatalf("%q first group=%s", q, groups[0])
		}
	}
	multi := browserMatches("日期 docs/components/calendar.md", "专业组件")
	if len(multi) == 0 {
		t.Fatal("multi-field AND lost calendar matches")
	}
	for _, e := range multi {
		if e.Doc != "docs/components/calendar.md" || navigationGroup(e) != "专业组件" {
			t.Fatalf("AND/filter leak: %s", e.Code)
		}
	}
	if len(browserMatches("date-picker-basic impossible-word", "")) != 0 {
		t.Fatal("OR replaced AND")
	}
	if len(browserMatches("DatePicker-01", "基础控件")) != 0 {
		t.Fatal("group filter ignored")
	}
	normal := browserMatches("", "")
	browserMatches("日期", "")
	if !slices.EqualFunc(normal, browserMatches(" \t\n", ""), func(a, b CatalogEntry) bool { return a.ID == b.ID }) {
		t.Fatal("whitespace did not restore normal order")
	}
}

func TestCatalogDiscoveryAliases(t *testing.T) {
	for _, tc := range []struct{ query, group, first string }{
		{"CoMboBoX", "", "Select-02"},
		{"combo  box", "", "Select-02"},
		{"组合框", "", "Select-02"},
		{"autocomplete", "", "Select-02"},
		{"自动补全", "", "Select-02"},
		{"下拉选择", "", "Select-01"},
		{"searchable select", "", "Select-02"},
		{"Select-08", "", "Select-08"},
		{"autocomplete 代码编辑器", "", "CodeEditor-08"},
		{"code autocomplete", "", "CodeEditor-08"},
		{"代码补全", "", "CodeEditor-08"},
		{"tag autocomplete", "", "TagInput-02"},
		{"autocomplete", "专业组件", "CodeEditor-08"},
		{"autocomplete", "AI 组件", "Composer-02"},
		{"combobox", "专业组件", ""},
		{"combobox impossible-word", "", ""},
	} {
		hits := browserMatches(tc.query, tc.group)
		first := ""
		if len(hits) > 0 {
			first = hits[0].Code
		}
		if first != tc.first {
			t.Errorf("search %q / %q = %q, want %q", tc.query, tc.group, first, tc.first)
		}
	}
	hits := browserMatches("下拉选择", "")
	for _, code := range []string{"Select-02", "InputGroup-03"} {
		if !slices.ContainsFunc(hits, func(entry CatalogEntry) bool { return entry.Code == code }) {
			t.Errorf("下拉选择 lost %s", code)
		}
	}
}

func TestCatalogDiscoveryFromSearchField(t *testing.T) {
	selectDetail := []string{"selectContractTitle", "selectContract"}
	for _, tc := range []struct {
		width               int
		locale, query, code string
		detailKeys          []string
	}{
		{1440, "en", "autocomplete", "Select-02", selectDetail},
		{390, "zh-Hans", "自动补全", "Select-02", selectDetail},
		{1440, "en", "dropdown select", "Select-01", selectDetail},
		{1440, "en", "代码补全", "CodeEditor-08", []string{
			"codeEditorUsage", "codeEditorContractTitle", "codeEditorContract",
			"codeBlockWrap", "codeEditorReadOnly", "codeEditorCompletion",
		}},
	} {
		t.Run(tc.locale+"/"+tc.query, func(t *testing.T) {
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
			tt.Type(tc.query)
			tt.Key(0, ui.KeyEnter)
			if s.Query != tc.query || s.Mode != "catalog" {
				t.Fatal("search phrase did not remain a filter after Enter")
			}
			entry, ok := LookupCatalogCode(tc.code)
			if !ok {
				t.Fatalf("form %s is missing", tc.code)
			}
			label := sidebarName(tc.locale, entry)
			result, ok := tt.AccessByRole(ui.RoleTreeItem, label)
			if !ok || result.Bounds.H <= 0 {
				t.Fatalf("search did not expose %q in the navigation", label)
			}
			if tc.width == 1440 {
				if len(s.Browser.CatalogMountedRows) == 0 || s.Browser.CatalogMountedRows[0].entries[0].Code != entry.Code {
					t.Fatalf("%s was not the first directory card", tc.code)
				}
				summary := catalogSummary(tc.locale, entry)
				if !tt.HasText(summary) || tc.locale == "en" && summary == catalogSummary("zh-Hans", entry) {
					t.Fatalf("card did not show a translated summary: %q", summary)
				}
			}
			tt.ClickAt(result.Bounds.X+result.Bounds.W/2, result.Bounds.Y+result.Bounds.H/2)
			if s.Mode != "" || s.Page != entry.Index || s.Browser.NavigationOpen {
				t.Fatalf("result did not open its form: %s", s.BrowserLocation())
			}
			purpose := catalogText(tc.locale, entry, "purpose")
			if !tt.HasText(purpose) || tc.locale == "en" && purpose == catalogText("zh-Hans", entry, "purpose") {
				t.Errorf("detail purpose for %s: %q", tc.locale, purpose)
			}
			for _, key := range tc.detailKeys {
				text := galleryText(tc.locale, key)
				if !tt.HasText(text) || tc.locale == "en" && text == galleryText("zh-Hans", key) {
					t.Errorf("detail %s for %s: %q", key, tc.locale, text)
				}
			}
			if tc.code == "CodeEditor-08" {
				editor := s.CodeEditors.Forms[codeEditorIndex(entry.ID)].Views[0]
				if !strings.Contains(editor.Buffer.String(), "你好，世界") {
					t.Fatal("code specimen lost its Unicode example")
				}
				mustClick(t, tt, galleryText(tc.locale, "codeEditorCompletion"))
				if !tt.HasText("Println") || !tt.HasText("Printf") {
					t.Fatal("host completions did not open")
				}
				tt.Key(0, ui.KeyEnter)
				if !strings.HasPrefix(editor.Buffer.String(), "Println") {
					t.Fatal("completion did not insert the highlighted suggestion")
				}
			}
		})
	}
}

func TestRankedCatalogActualProjection(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=日期")
	tt := ui.NewTester(s.View, 1440, 900)
	for _, tc := range []struct{ query, group string }{{"日期", "专业组件"}, {"撤销", "基础控件"}, {"DatePicker-01", "专业组件"}} {
		s.Query = tc.query
		s.Browser.CatalogScroll.Y = 0
		tt.Frame()
		tt.Frame()
		groups := browserCatalogProjection(s.Query, "").groups
		if groups[0] != tc.group {
			t.Fatal(groups)
		}
		if len(s.Browser.navNodes) < 2 || s.Browser.navNodes[1].ID != tc.group {
			t.Fatalf("sidebar still fixed: %+v", s.Browser.navNodes)
		}
		_, subs := s.cachedCatalogProjection().groupSubsections(tc.group)
		first := subs[0].entries[0]
		title, ok := tt.AccessByRole(ui.RoleButton, catalogText("zh-Hans", first, "name"))
		if !ok {
			t.Fatalf("missing first card title: %s", first.Code)
		}
		bounds := title.Bounds
		if bounds.Y < 0 || bounds.Y > 650 || bounds.H <= 0 {
			t.Fatalf("best card not on first screen: %s %v", first.Code, bounds)
		}
		// A mounted row is the actual viewport projection, not the search slice.
		if len(s.Browser.CatalogMountedRows) == 0 || s.Browser.CatalogMountedRows[0].entries[0].ID != first.ID {
			t.Fatalf("card projection disagrees with sidebar: %s", first.Code)
		}
	}
	s.Query = " \t "
	tt.Frame()
	if s.Browser.navNodes[1].ID != "视觉标准" || s.Browser.CatalogMountedRows[0].entries[0].Code != "DesignFoundation-01" {
		t.Fatal("default projection not restored")
	}
}

func TestRelatedControlNavigationUsesCanonicalTarget(t *testing.T) {
	for _, pair := range [][2]string{{"Button-16", "ReversibleAction-01"}, {"Button-17", "ReversibleAction-01"}, {"Toolbar-01", "SelectionToolbar-01"}, {"SelectionToolbar-01", "Toolbar-01"}, {"StatusIndicator-01", "SessionStatus-01"}, {"ActivityIndicator-01", "Working-02"}, {"Working-02", "StatusIndicator-01"}} {
		t.Run(pair[0], func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + pair[0])
			tt := ui.NewTester(s.View, 1440, 900)
			s.documentState().Scroll.Y = s.documentState().Scroll.MaxY
			tt.Frame()
			tt.Frame()
			target, _ := LookupCatalogCode(pair[1])
			mustClick(t, tt, target.Code+" · "+sidebarLabel("zh-Hans", target))
			if s.Page != target.Index || s.Mode != "" {
				t.Fatalf("related control did not open %s", target.Code)
			}
		})
	}
}
