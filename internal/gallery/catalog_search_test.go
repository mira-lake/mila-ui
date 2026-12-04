package gallery

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestIndexedCatalogSearchPreservesMatchingAndOrder(t *testing.T) {
	// An independent scan verifies current descriptors, localized labels,
	// multi-word matching, retained categories and both ordering contracts.
	for _, query := range []string{"", "保持", "INPUT", "  input  plain ", "111", "MenuBar-01", "menubar-basic", "Menu Bar", "context-window-compaction", "229", "Layout, Overlays & Settings", "AI Workbench", "会话动作菜单", "Unsorted", "（旧）", "not-a-component"} {
		for _, category := range []string{"", "全部分类", "操作与导航", "待整理", "基础", "输入与选择", "unknown"} {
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
				text := strings.ToLower(strings.Join([]string{fmt.Sprint(e.Index), e.ID, e.Code, e.EnglishName, navigationEnglishNames[navigationGroup(e)], navigationEnglishNames[e.NavigationModule], e.Name, browserName(e), e.Category, e.Purpose, e.Topic, navigationGroup(e), e.NavigationModule}, " "))
				for _, language := range galleryCatalog.Languages() {
					text += " " + strings.ToLower(navigationLocalizedText(language, navigationGroup(e))+" "+navigationLocalizedText(language, e.NavigationModule)+" "+catalogText(language, e, "name")+" "+catalogText(language, e, "purpose"))
				}
				if part, ok := catalogPartitionForGroup(navigationGroup(e)); ok {
					text += " " + strings.ToLower(part.name+" "+navigationEnglishNames[part.name])
					for _, language := range galleryCatalog.Languages() {
						text += " " + strings.ToLower(navigationLocalizedText(language, part.name))
					}
					if part.id == "partition-ai" {
						text += " ai组件 ai 组件"
					}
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

	// Internal read-only view returns a capacity-clamped zero-alloc slice for unscoped queries.
	view := searchCatalogView("", "")
	if len(view) != len(result) || cap(view) != len(view) {
		t.Fatalf("searchCatalogView len=%d cap=%d, want len==cap==%d", len(view), cap(view), len(result))
	}
	if allocs := testing.AllocsPerRun(20, func() { _ = searchCatalogView("", "") }); allocs != 0 {
		t.Fatalf("searchCatalogView(\"\", \"\") allocated %g times, want 0", allocs)
	}
	if _, err := browserPreviewFiles.ReadFile("preview-assets/README.md"); err == nil {
		t.Fatal("browserPreviewFiles unexpectedly embedded preview-assets/README.md")
	}
	if w, h := ui.ImageSize(terrainPreviewImage()); w <= 0 || h <= 0 {
		t.Fatalf("terrainPreviewImage failed to decode from browserPreviewFiles: %gx%g", w, h)
	}
}
