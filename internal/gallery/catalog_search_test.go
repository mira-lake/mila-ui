package gallery

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestIndexedCatalogSearchPreservesMatchingAndOrder(t *testing.T) {
	// An independent scan verifies current descriptors, localized labels,
	// multi-word matching, retained categories and both ordering contracts.
	for _, query := range []string{"", "保持", "INPUT", "  input  plain ", "MenuBar-01", "Menu Bar", "Layout, Overlays & Settings", "AI Workbench", "会话动作菜单", "Unsorted", "（旧）", "not-a-component"} {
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
				text := strings.ToLower(strings.Join([]string{e.Code, e.EnglishName, navigationEnglishNames[navigationGroup(e)], navigationEnglishNames[e.NavigationModule], e.Name, browserName(e), e.Category, e.Purpose, e.Topic, navigationGroup(e), e.NavigationModule}, " "))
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
					want = append(want, e.Code)
				}
			}
			got := SearchCatalog(query, category)
			codes := func(entries []CatalogEntry) []string {
				var result []string
				for _, e := range entries {
					result = append(result, e.Code)
				}
				return result
			}
			gotCodes := codes(got)
			slices.Sort(gotCodes)
			slices.Sort(want)
			if !slices.Equal(gotCodes, want) {
				t.Fatalf("search %q / %q = %v, want %v", query, category, codes(got), want)
			}
			if !slices.Equal(codes(browserMatches(query, category)), codes(got)) {
				t.Fatalf("navigation order changed for %q / %q", query, category)
			}
		}
	}
	// Retired numeric page indices and entry slugs do not match search.
	for _, retired := range []string{"111", "229", "menubar-basic", "context-window-compaction", "button-hold-archive"} {
		if hits := SearchCatalog(retired, ""); len(hits) != 0 {
			t.Fatalf("retired query %q unexpectedly matched %v", retired, hits)
		}
	}
	// Callers own their result slice; mutations cannot poison the shared index.
	result := SearchCatalog("", "")
	first := result[0].Code
	result[0].Code = "changed"
	if SearchCatalog("", "")[0].Code != first || Catalog()[0].Code != first {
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
