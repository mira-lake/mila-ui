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
		{"词与字符级 Diff", "TextDiff-01"},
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
		want := "选择与日期"
		if q == "撤销" {
			want = "操作与导航"
		}
		if q == "撤销" && browserMatches(q, "")[0].Code != "Button-16" {
			t.Fatal("purpose-only hold duration still precedes undo title")
		}
		if groups[0] != want {
			t.Fatalf("%q first group=%s", q, groups[0])
		}
	}
	multi := browserMatches("日期 date-reel", "选择与日期")
	if len(multi) == 0 {
		t.Fatal("multi-field AND lost date reel matches")
	}
	for _, e := range multi {
		if e.Topic != "date-reel" || navigationGroup(e) != "选择与日期" {
			t.Fatalf("AND/filter leak: %s", e.Code)
		}
	}
	if len(browserMatches("date-picker-basic impossible-word", "")) != 0 {
		t.Fatal("OR replaced AND")
	}
	if len(browserMatches("DatePicker-01", "操作与导航")) != 0 {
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
		{"拖拽网格", "", "ReorderableGrid-01"},
		{"卡片排序", "", "ReorderableGrid-01"},
		{"拖动标题", "", "ReorderableList-06"},
		{"行内明细", "", "Table-04"},
		{"预估条", "", "CapacityBar-03"},
		{"标题拖拽", "", "ReorderableList-06"},
		{"行内展开", "", "Table-04"},
		{"数值条", "", "Table-03"},
		{"时间进度", "", "CapacityBar-02"},
		{"forecast", "", "CapacityBar-03"},
		{"重置倒计时", "", "ReadingRow-05"},
		{"额度图例", "", "ReadingRow-06"},
		{"数值指标", "", "Statistic-01"},
		{"品牌图标", "", "Badge-05"},
		{"TileTint", "", "Badge-05"},
		{"表格自适应高度", "", "Table-04"},
		{"FitContent", "", "Table-04"},
		{"用量对比", "", "CapacityBar-03"},
		{"配额池", "", "QuotaPool-01"},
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
		{"autocomplete", "阅读与开发", "CodeEditor-08"},
		{"autocomplete", "AI 对话与执行", "Composer-02"},
		{"combobox", "阅读与开发", ""},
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
	selectDetail := []string{"selectUsage"}
	for _, tc := range []struct {
		width               int
		locale, query, code string
		detailKeys          []string
	}{
		{1440, "en", "autocomplete", "Select-02", selectDetail},
		{390, "zh-Hans", "自动补全", "Select-02", selectDetail},
		{1440, "en", "dropdown select", "Select-01", selectDetail},
		{1440, "en", "代码补全", "CodeEditor-08", []string{
			"codeEditorUsage", "codeBlockWrap", "codeEditorReadOnly", "codeEditorCompletion",
		}},
	} {
		t.Run(tc.locale+"/"+tc.query, func(t *testing.T) {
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
			tt.ClickAt(result.Bounds.Center())
			if s.Mode != "" || s.Page != entry.Index || s.Browser.NavigationOpen {
				t.Fatalf("result did not open its form: %s", s.BrowserLocation())
			}
			purpose := catalogText(tc.locale, entry, "purpose")
			if purpose == "" || tc.locale == "en" && purpose == catalogText("zh-Hans", entry, "purpose") {
				t.Errorf("catalog metadata purpose for %s: %q", tc.locale, purpose)
			}
			if tt.HasText(purpose) {
				t.Errorf("minimal detail page should not render Purpose subtitle %q", purpose)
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
	tt := newGalleryTester(t, s.View, 1440, 900)
	for _, tc := range []struct{ query, group string }{{"日期", "选择与日期"}, {"撤销", "操作与导航"}, {"DatePicker-01", "选择与日期"}} {
		s.Query = tc.query
		s.routeChanged()
		s.Browser.CatalogScroll.ScrollTo(0, 0)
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
	s.routeChanged()
	tt.Frame()
	if len(s.Browser.navNodes) < 3 || !s.Browser.navNodes[1].Heading || s.Browser.navNodes[2].ID != "视觉与动效" || s.Browser.CatalogMountedRows[0].entries[0].Code != "DesignFoundation-01" {
		t.Fatal("default projection not restored")
	}
}

func TestMinimalDetailOmitsRemovedRelatedControls(t *testing.T) {
	for _, pair := range [][2]string{{"Button-16", "ReversibleAction-01"}, {"Toolbar-01", "SelectionToolbar-01"}, {"StatusIndicator-01", "SessionStatus-01"}, {"Working-02", "StatusIndicator-01"}} {
		t.Run(pair[0], func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + pair[0])
			tt := newGalleryTester(t, s.View, 1440, 900)
			s.documentState().Scroll.ScrollTo(0, s.documentState().Scroll.MaxY())
			tt.Frame()
			tt.Frame()
			target, _ := LookupCatalogCode(pair[1])
			if tt.HasText(target.Code + " · " + sidebarLabel("zh-Hans", target)) {
				t.Fatalf("minimal detail page should not render removed related control %s", target.Code)
			}
		})
	}
}

func TestCatalogCompoundDiscovery(t *testing.T) {
	for _, tc := range []struct{ query, code string }{
		{"展开明细", "Table-04"}, {"金额对比", "CapacityBar-03"}, {"时间刻线", "CapacityBar-02"},
		{"已用和剩余", "ReadingRow-06"}, {"表格排序展开", "Table-04"}, {"复制按钮划勾", "Button-13"},
		{"明细与展开", "Table-04"}, {"表格可展开明细", "Table-04"}, {"剩余和已用", "ReadingRow-06"},
		{"Compact duration", "Timer-04"},
	} {
		hits := browserMatches(tc.query, "")
		var first string
		if len(hits) > 0 {
			first = hits[0].Code
		}
		if first != tc.code {
			t.Errorf("search %q first = %q, want %s", tc.query, first, tc.code)
		}
	}
	for _, q := range []string{"表格展开星云", "明细与展开 impossible-word"} {
		if hits := browserMatches(q, ""); len(hits) != 0 {
			t.Errorf("%q unexpectedly matched %s", q, hits[0].Code)
		}
	}
	query := "展开明细"
	score := func(fields catalogSearchFields) int { return catalogMatchScore(fields, []string{query}, query, query) }
	split := score(catalogSearchFields{names: []string{"明细"}, description: "展开"})
	whole := score(catalogSearchFields{description: "查看展开明细"})
	if split <= 0 || whole <= split {
		t.Errorf("whole phrase score %d should exceed split score %d", whole, split)
	}
}
