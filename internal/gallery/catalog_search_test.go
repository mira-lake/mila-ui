package gallery

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestIndexedCatalogSearchPreservesMatchingAndOrder(t *testing.T) {
	// An independent scan verifies current descriptors, translated aliases,
	// multi-word matching, retained categories and both ordering contracts.
	for _, query := range []string{"", "保持", "INPUT", "  Input  docs/components/input.md ", "111", "MenuBar-01", "menubar-basic", "Menu Bar", "context-window-details", "377", "Unsorted", "（旧）", "not-a-component"} {
		for _, category := range []string{"", "全部分类", "基础控件", "待整理", "基础", "输入与选择", "unknown"} {
			var want []string
			for _, e := range Catalog() {
				filter := category
				if filter == "基础" {
					filter = "基础与动作"
				}
				if slices.Contains(browserGroups, filter) {
					if navigationGroup(e) != filter {
						continue
					}
				} else if filter != "" && filter != "全部分类" && e.Category != filter {
					continue
				}
				text := strings.ToLower(strings.Join([]string{fmt.Sprint(e.Index), e.ID, e.Code, e.EnglishName, navigationEnglishNames[navigationGroup(e)], navigationEnglishNames[e.NavigationModule], e.Name, browserName(e), e.Category, e.Purpose, e.Doc, navigationGroup(e), e.NavigationModule, catalogText("en", e, "name"), catalogText("en", e, "purpose")}, " "))
				// The retained module and locator aliases are part of the search contract too.
				for alias, target := range catalogModuleAliases {
					if target == browserModuleKey(navigationGroup(e), e.NavigationModule) {
						text += " " + alias
					}
				}
				for alias, code := range catalogCodeAliases {
					if code == e.Code {
						text += " " + alias
					}
				}
				for alias, id := range catalogIDAliases {
					if id == e.ID {
						text += " " + alias
					}
				}
				for alias, page := range catalogPageAliases {
					if page == e.Index {
						text += fmt.Sprintf(" %d", alias)
					}
				}
				for _, language := range galleryCatalog.Languages() {
					text += " " + strings.ToLower(navigationLocalizedText(language, navigationGroup(e))+" "+navigationLocalizedText(language, e.NavigationModule))
				}
				if navigationGroup(e) == "AI 组件" {
					text += " ai组件"
				}
				matches := true
				for _, word := range strings.Fields(strings.ToLower(query)) {
					matches = matches && strings.Contains(text, word)
				}
				if matches {
					want = append(want, e.ID)
				}
			}
			got := SearchCatalog(query, category)
			ids := func(entries []CatalogEntry) []string {
				var result []string
				for _, e := range entries {
					result = append(result, e.ID)
				}
				return result
			}
			gotIDs := ids(got)
			slices.Sort(gotIDs)
			slices.Sort(want)
			if !slices.Equal(gotIDs, want) {
				t.Fatalf("search %q / %q = %v, want %v", query, category, ids(got), want)
			}
			if strings.TrimSpace(query) == "" {
				sortNavigationEntries(got)
			}
			if !slices.Equal(ids(browserMatches(query, category)), ids(got)) {
				t.Fatalf("navigation order changed for %q / %q", query, category)
			}
		}
	}
	// Callers own their result slice; mutations cannot poison the shared index.
	result := SearchCatalog("", "")
	first := result[0].ID
	result[0].ID = "changed"
	if SearchCatalog("", "")[0].ID != first || Catalog()[0].ID != first {
		t.Fatal("search returned shared mutable descriptors")
	}
}
