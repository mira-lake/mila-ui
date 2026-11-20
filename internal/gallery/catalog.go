package gallery

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

// CatalogEntry registers one discoverable form, its fixed English name, stable
// component code, original slug and retained numeric alias.
type CatalogEntry struct {
	ID                                      string
	Code, EnglishName                       string
	Index                                   int
	Name, ShortName, Category, Purpose, Doc string
	NavigationGroup, NavigationModule       string
	NavigationOrder                         int // Explicit one-based position within the current module.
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

const pendingGroup = "待整理"

var browserGroups = []string{"视觉标准", "基础控件", "专业组件", "场景组合", "AI 组件", "editor组件", pendingGroup}

var navigationModules = organizedNavigationModules()

// Retained consumers and old group URLs keep their original category aliases.
var catalogCategories = []string{"基础与动作", "输入与选择", "导航与组织", "布局与容器", "数据展示", "反馈与状态", "阅读与媒体", "Mila 专用组合"}

func navigationGroup(e CatalogEntry) string {
	if slices.Contains(navigationModules[e.NavigationGroup], e.NavigationModule) {
		return e.NavigationGroup
	}
	return pendingGroup
}

// Catalog returns independent descriptors in legacy navigation order.
func Catalog() []CatalogEntry {
	entries := append([]CatalogEntry(nil), catalogEntries...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Index < entries[j].Index })
	return entries
}

func catalogEntry(page int) CatalogEntry {
	if entry, ok := LookupCatalogPage(page); ok {
		return entry
	}
	panic(fmt.Sprintf("unregistered gallery page %d", page))
}

// Retired locators point to the surviving form for both routing and search.
var catalogPageAliases = map[int]int{
	223: 222, // Retired static-fluid form.
	228: 229, // Read-only context window.
	377: 230, // Context gauge.
	633: 632, // Attachment count is content within the unified form.
	634: 632,
	711: 632,
}

var catalogIDAliases = map[string]string{
	"context-window-details":    contextWindowID,
	"context-gauge":             contextPercentID,
	"message-images-compact":    messageAttachmentsID,
	"message-images-collected":  messageAttachmentsID,
	"message-attachments-mixed": messageAttachmentsID,
	"message-search":            "message-chapter-rail",
	"message-chapter-directory": "message-chapter-rail",
	"mila-code-03":              "shell-layout",
	"working-orb-static":        "working-orb",
	"spoiler-account":           "spoiler-veil",
}

// LookupCatalogPage resolves retained numeric locators, including retired aliases.
func LookupCatalogPage(page int) (CatalogEntry, bool) {
	if canonical, ok := catalogPageAliases[page]; ok {
		page = canonical
	}
	prepareCatalogNavigation()
	entry, ok := catalogSearch.byPage[page]
	return entry, ok
}

// LookupCatalogID resolves stable component identity without depending on row order.
func LookupCatalogID(id string) (CatalogEntry, bool) {
	if canonical, ok := catalogIDAliases[id]; ok {
		id = canonical
	}
	for _, e := range catalogEntries {
		if e.ID == id {
			return e, true
		}
	}
	return CatalogEntry{}, false
}

func legacyPageNames() []string {
	entries := Catalog()
	limit := 0
	for _, e := range entries {
		limit = max(limit, e.Index+1)
	}
	names := make([]string, limit)
	for _, e := range entries {
		names[e.Index] = e.Name
	}
	names[223] = names[222]
	return names
}
func browserEntry(page int) CatalogEntry { return catalogEntry(page) }
func browserGroup(page int) string       { return navigationGroup(catalogEntry(page)) }
func browserName(e CatalogEntry) string  { return displayName("zh-Hans", e) }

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
	return searchCatalog(query, group, true)
}

func sortNavigationEntries(entries []CatalogEntry) {
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		ag, bg := navigationGroup(a), navigationGroup(b)
		if ag != bg {
			return slices.Index(browserGroups, ag) < slices.Index(browserGroups, bg)
		}
		am, bm := slices.Index(navigationModules[ag], a.NavigationModule), slices.Index(navigationModules[bg], b.NavigationModule)
		if ag != pendingGroup && am != bm {
			return am < bm
		}
		ao, bo := a.NavigationOrder, b.NavigationOrder
		return ao < bo
	})
}

// SearchCatalog matches names, uses, categories, documentation and stable indices.
func SearchCatalog(query, category string) []CatalogEntry {
	return searchCatalog(query, category, false)
}

// Registration and embedded translations are immutable for the process. Keep
// one bounded derived index, not per-query results or retained UI/model state.
type catalogSubsection struct {
	key, module string
	entries     []CatalogEntry
}

func buildGroupSubsections(group string, entries []CatalogEntry) []catalogSubsection {
	if group == pendingGroup {
		return []catalogSubsection{{key: pendingGroup, entries: entries}}
	}
	// Entries already carry this query's stable ranking. First occurrence gives
	// each module its best descendant without flattening the ownership tree.
	var modules []string
	for _, e := range entries {
		if !slices.Contains(modules, e.NavigationModule) {
			modules = append(modules, e.NavigationModule)
		}
	}
	out := make([]catalogSubsection, 0, len(modules))
	for _, module := range modules {
		var sub []CatalogEntry
		for _, e := range entries {
			if e.NavigationModule == module {
				sub = append(sub, e)
			}
		}
		if len(sub) > 0 {
			out = append(out, catalogSubsection{key: browserModuleKey(group, module), module: module, entries: sub})
		}
	}
	return out
}

var catalogSearch struct {
	once               sync.Once
	numeric            []CatalogEntry
	byPage             map[int]CatalogEntry
	navigation         []CatalogEntry
	byGroup            map[string][]CatalogEntry
	byGroupSubsections map[string][]catalogSubsection
	byModule           map[string][]CatalogEntry
	moduleSlugs        map[string]string
	slugModules        map[string]string
}

var searchCategoryAliases = map[string]string{
	"通用组合": "场景组合",
	"AI组件": "AI 组件",
	"基础":   "基础与动作",
	"交互":   "输入与选择",
	"布局":   "布局与容器",
	"阅读":   "阅读与媒体",
	"工作台":  "Mila 专用组合",
	"设置":   "Mila 专用组合",
}

func prepareCatalogNavigation() {
	catalogSearch.once.Do(func() {
		catalogSearch.numeric = Catalog()
		catalogSearch.byPage = make(map[int]CatalogEntry, len(catalogSearch.numeric))
		for _, entry := range catalogSearch.numeric {
			catalogSearch.byPage[entry.Index] = entry
		}
		catalogSearch.navigation = slices.Clone(catalogSearch.numeric)
		sortNavigationEntries(catalogSearch.navigation)
		catalogSearch.byGroup = make(map[string][]CatalogEntry, len(browserGroups))
		catalogSearch.byModule = make(map[string][]CatalogEntry, 32)
		catalogSearch.moduleSlugs = make(map[string]string, 32)
		catalogSearch.slugModules = make(map[string]string, 32)
		for _, module := range catalogModules {
			key := browserModuleKey(module.group, module.name)
			catalogSearch.moduleSlugs[key] = module.slug
			catalogSearch.slugModules[module.slug] = key
		}
		for _, e := range catalogSearch.navigation {
			g := navigationGroup(e)
			catalogSearch.byGroup[g] = append(catalogSearch.byGroup[g], e)
			if g != pendingGroup && e.NavigationModule != "" {
				modKey := browserModuleKey(g, e.NavigationModule)
				catalogSearch.byModule[modKey] = append(catalogSearch.byModule[modKey], e)
			}
		}
		catalogSearch.byGroupSubsections = make(map[string][]catalogSubsection, len(browserGroups))
		for _, group := range browserGroups {
			if entries := catalogSearch.byGroup[group]; len(entries) > 0 {
				catalogSearch.byGroupSubsections[group] = buildGroupSubsections(group, entries)
			}
		}
	})
}

// Navigation can resolve routes without materializing bilingual search text.
var catalogFullText = sync.OnceValue(func() map[string]catalogSearchFields {
	prepareCatalogNavigation()
	fields := make(map[string]catalogSearchFields, len(catalogSearch.numeric))
	for _, e := range catalogSearch.numeric {
		f := catalogSearchFields{
			identity:    strings.ToLower(fmt.Sprintf("%s %s %d", e.Code, e.ID, e.Index)),
			names:       []string{strings.ToLower(e.Name), strings.ToLower(e.EnglishName)},
			module:      strings.ToLower(e.Category + " " + navigationGroup(e) + " " + e.NavigationModule + " " + navigationEnglishNames[navigationGroup(e)] + " " + navigationEnglishNames[e.NavigationModule] + " " + retainedNavigationNames[e.NavigationModule] + " " + retainedNavigationNames[navigationGroup(e)] + " " + retainedFormNames[e.Code]),
			description: strings.ToLower(e.Purpose + " " + e.Doc),
		}
		for _, language := range galleryCatalog.Languages() {
			f.names = append(f.names, strings.ToLower(catalogText(language, e, "name")), strings.ToLower(browserName(e)))
			f.module += " " + strings.ToLower(navigationLocalizedText(language, navigationGroup(e))+" "+navigationLocalizedText(language, e.NavigationModule))
			f.description += " " + strings.ToLower(catalogText(language, e, "purpose"))
		}
		for alias, target := range catalogModuleAliases {
			if target == browserModuleKey(navigationGroup(e), e.NavigationModule) {
				f.module += " " + strings.ToLower(alias)
			}
		}
		if navigationGroup(e) == "AI 组件" {
			f.module += " ai组件"
		}
		for alias, code := range catalogCodeAliases {
			if code == e.Code {
				f.identity += " " + alias
			}
		}
		for alias, id := range catalogIDAliases {
			if id == e.ID {
				f.identity += " " + alias
			}
		}
		for alias, page := range catalogPageAliases {
			if page == e.Index {
				f.identity += fmt.Sprintf(" %d", alias)
			}
		}
		f.locators = strings.Fields(f.identity)
		fields[e.ID] = f
	}
	return fields
})

func browserCatalogGroupEntries(query, category string) (int, func(string) []CatalogEntry) {
	prepareCatalogNavigation()
	if category == "全部组件" || category == "全部分类" {
		category = ""
	}
	if strings.TrimSpace(query) == "" {
		if category == "" {
			return len(catalogSearch.navigation), func(group string) []CatalogEntry {
				return catalogSearch.byGroup[group]
			}
		}
		if slices.Contains(browserGroups, category) {
			entries := catalogSearch.byGroup[category]
			return len(entries), func(group string) []CatalogEntry {
				if group == category {
					return entries
				}
				return nil
			}
		}
	}
	matches := browserMatches(query, category)
	grouped := make(map[string][]CatalogEntry, len(browserGroups))
	for _, e := range matches {
		g := navigationGroup(e)
		grouped[g] = append(grouped[g], e)
	}
	return len(matches), func(group string) []CatalogEntry {
		return grouped[group]
	}
}

func browserCatalogGroupSubsections(query, category string) (int, func(string) ([]CatalogEntry, []catalogSubsection)) {
	prepareCatalogNavigation()
	if category == "全部组件" || category == "全部分类" {
		category = ""
	}
	if strings.TrimSpace(query) == "" {
		if category == "" {
			return len(catalogSearch.navigation), func(group string) ([]CatalogEntry, []catalogSubsection) {
				return catalogSearch.byGroup[group], catalogSearch.byGroupSubsections[group]
			}
		}
		if slices.Contains(browserGroups, category) {
			entries := catalogSearch.byGroup[category]
			subsections := catalogSearch.byGroupSubsections[category]
			return len(entries), func(group string) ([]CatalogEntry, []catalogSubsection) {
				if group == category {
					return entries, subsections
				}
				return nil, nil
			}
		}
	}
	matches := browserMatches(query, category)
	grouped := make(map[string][]CatalogEntry, len(browserGroups))
	for _, e := range matches {
		g := navigationGroup(e)
		grouped[g] = append(grouped[g], e)
	}
	subgrouped := make(map[string][]catalogSubsection, len(grouped))
	for group, entries := range grouped {
		subgrouped[group] = buildGroupSubsections(group, entries)
	}
	return len(matches), func(group string) ([]CatalogEntry, []catalogSubsection) {
		return grouped[group], subgrouped[group]
	}
}

func searchCatalog(query, category string, navigation bool) []CatalogEntry {
	prepareCatalogNavigation()
	// Keep the earlier internal category names as search aliases.
	if alias, ok := searchCategoryAliases[category]; ok {
		category = alias
	}
	query = strings.TrimSpace(strings.ToLower(query))
	words := strings.Fields(query)
	var fullText map[string]catalogSearchFields
	if len(words) > 0 {
		fullText = catalogFullText()
	}
	navigationFilter := false
	for _, group := range browserGroups {
		navigationFilter = navigationFilter || category == group
	}
	entries := catalogSearch.numeric
	if navigation {
		entries = catalogSearch.navigation
	}
	if len(words) == 0 && (category == "" || category == "全部分类") {
		return slices.Clone(entries)
	}
	var out []CatalogEntry
	scores := make(map[string]int)
	for _, e := range entries {
		if navigationFilter && navigationGroup(e) != category {
			continue
		}
		if !navigationFilter && category != "" && category != "全部分类" && category != e.Category {
			continue
		}
		if len(words) == 0 {
			out = append(out, e)
		} else if score := catalogMatchScore(fullText[e.ID], words, query); score > 0 {
			out = append(out, e)
			scores[e.ID] = score
		}
	}
	if len(words) > 0 {
		// Start in original navigation order so ties are independent of numeric
		// aliases, registration order and map iteration.
		sortNavigationEntries(out)
		sort.SliceStable(out, func(i, j int) bool { return scores[out[i].ID] > scores[out[j].ID] })
	}
	return out
}

// A bounded immutable field index; query scores never retain UI or query history.
type catalogSearchFields struct {
	identity, module, description string
	locators                      []string
	names                         []string
}

func catalogMatchScore(f catalogSearchFields, words []string, query string) int {
	best, total := 0, 0
	for _, word := range words {
		rank := 0
		if strings.Contains(f.description, word) {
			rank = 1
		}
		if strings.Contains(f.module, word) {
			rank = 2
		}
		for _, name := range f.names {
			if strings.Contains(name, word) {
				rank = 3
				break
			}
		}
		if strings.Contains(f.identity, word) {
			rank = max(rank, 2)
		}
		if rank == 0 {
			return 0
		}
		best = max(best, rank)
		total += rank
	}
	if slices.Contains(f.locators, query) {
		return 10000
	}
	for _, name := range f.names {
		if query == name {
			return 5000
		}
	}
	return best*1000 + total*100/len(words)
}

// Stable first occurrence in ranked results determines group order. Empty
// groups stay present for hidden edited preview retention in the overview.
func catalogQueryGroups(query, category string) []string {
	if strings.TrimSpace(query) == "" {
		return browserGroups
	}
	var groups []string
	for _, e := range browserMatches(query, category) {
		g := navigationGroup(e)
		if !slices.Contains(groups, g) {
			groups = append(groups, g)
		}
	}
	for _, g := range browserGroups {
		if !slices.Contains(groups, g) {
			groups = append(groups, g)
		}
	}
	return groups
}

func splitBrowserModuleKey(modKey string) (group, module string) {
	group, module, _ = strings.Cut(modKey, "/")
	return group, module
}

func browserModuleEntries(modKey string) []CatalogEntry {
	prepareCatalogNavigation()
	return catalogSearch.byModule[modKey]
}

func browserModuleSlug(modKey string) string {
	prepareCatalogNavigation()
	if slug, ok := catalogSearch.moduleSlugs[modKey]; ok {
		return slug
	}
	return modKey
}

func lookupBrowserModule(value string) (string, bool) {
	prepareCatalogNavigation()
	value = strings.TrimSpace(value)
	if target, ok := catalogModuleAliases[strings.ToLower(value)]; ok {
		value = target
	}
	if value == "" {
		return "", false
	}
	if modKey, ok := catalogSearch.slugModules[strings.ToLower(value)]; ok && len(catalogSearch.byModule[modKey]) > 0 {
		return modKey, true
	}
	if len(catalogSearch.byModule[value]) > 0 {
		return value, true
	}
	for _, group := range browserGroups {
		for _, module := range navigationModules[group] {
			modKey := browserModuleKey(group, module)
			if len(catalogSearch.byModule[modKey]) == 0 {
				continue
			}
			if strings.EqualFold(module, value) || strings.EqualFold(navigationEnglishNames[module], value) {
				return modKey, true
			}
		}
	}
	return "", false
}

func siblingModuleEntries(entry CatalogEntry) ([]CatalogEntry, int) {
	g := navigationGroup(entry)
	if entry.Legacy || g == pendingGroup || entry.NavigationModule == "" {
		return nil, -1
	}
	entries := browserModuleEntries(browserModuleKey(g, entry.NavigationModule))
	for i, e := range entries {
		if e.Index == entry.Index {
			return entries, i
		}
	}
	return entries, -1
}
