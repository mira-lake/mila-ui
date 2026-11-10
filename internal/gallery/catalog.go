package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"sort"
	"strings"
)

// CatalogEntry registers one primary example and its retained numeric alias.
type CatalogEntry struct {
	ID                                      string
	Index                                   int
	Name, ShortName, Category, Purpose, Doc string
	Measure                                 MeasureKind
	LivePreview                             bool
	Legacy                                  bool
	frame                                   exampleFrame
	render                                  func(*State, *ui.Context, demoSize)
	sections                                func(*State) []documentSection
}

type exampleFrame uint8

const (
	scrollFrame exampleFrame = iota
	plainFrame
	insetFrame
)

type demoSize struct {
	ViewportWidth, ContentWidth, Padding float32
	Narrow                               bool
}

var browserGroups = []string{"基础与动作", "输入与选择", "导航与组织", "布局与容器", "数据展示", "反馈与状态", "阅读与媒体", "Mila 专用组合"}
var catalogCategories = browserGroups

// Catalog returns independent descriptors in legacy navigation order.
func Catalog() []CatalogEntry {
	entries := append([]CatalogEntry(nil), catalogEntries...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Index < entries[j].Index })
	return entries
}

func catalogEntry(page int) CatalogEntry {
	for _, e := range catalogEntries {
		if e.Index == page {
			return e
		}
	}
	panic(fmt.Sprintf("unregistered gallery page %d", page))
}

// LookupCatalogID resolves stable component identity without depending on row order.
func LookupCatalogID(id string) (CatalogEntry, bool) {
	for _, e := range catalogEntries {
		if e.ID == id {
			return e, true
		}
	}
	return CatalogEntry{}, false
}

func legacyPageNames() []string {
	entries := Catalog()
	names := make([]string, len(entries))
	for _, e := range entries {
		names[e.Index] = e.Name
	}
	return names
}
func browserEntry(page int) CatalogEntry { return catalogEntry(page) }
func browserGroup(page int) string       { return catalogEntry(page).Category }
func browserName(e CatalogEntry) string  { return catalogLabel(e, e.ShortName) }

// Labels carry lifecycle annotations without changing names or route identity.
func catalogLabel(e CatalogEntry, name string) string {
	if e.Legacy {
		return name + "（旧）"
	}
	return name
}
func browserMatches(query, group string) []CatalogEntry {
	if group == "全部组件" {
		group = ""
	}
	return SearchCatalog(query, group)
}

// SearchCatalog matches names, uses, categories, documentation and stable indices.
func SearchCatalog(query, category string) []CatalogEntry {
	// Keep the earlier internal category names as search aliases.
	aliases := map[string]string{"基础": "基础与动作", "交互": "输入与选择", "布局": "布局与容器", "阅读": "阅读与媒体", "工作台": "Mila 专用组合", "设置": "Mila 专用组合"}
	if alias, ok := aliases[category]; ok {
		category = alias
	}
	words := strings.Fields(strings.ToLower(query))
	var out []CatalogEntry
	for _, e := range Catalog() {
		if category != "" && category != "全部分类" && category != e.Category {
			continue
		}
		haystack := strings.ToLower(fmt.Sprintf("%d %s %s %s %s %s", e.Index, e.Name, browserName(e), e.Category, e.Purpose, e.Doc))
		match := true
		for _, word := range words {
			if !strings.Contains(haystack, word) {
				match = false
				break
			}
		}
		if match {
			out = append(out, e)
		}
	}
	return out
}
