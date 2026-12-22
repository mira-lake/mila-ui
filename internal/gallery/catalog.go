package gallery

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/mira-lake/mila-ui/internal/catalogref"
)

// CatalogEntry registers one discoverable form, its fixed English name, stable
// component code, entry slug and numeric page index.
type CatalogEntry struct {
	ID                                 string
	Code, EnglishName                  string
	Index                              int
	Name, ShortName, Category, Purpose string
	PurposeKey                         string // Optional locale key when Purpose does not use catalog_<id>_purpose.
	Topic                              string // Stable subject shared by related forms and their usage snippets.
	Guide                              string // Explicit canonical Agent Guide slug for this form.
	sourceFile                         string // Gallery source for this form, within this package.
	NavigationGroup, NavigationModule  string
	NavigationOrder                    int // Explicit one-based position within the current module.
	Measure                            MeasureKind
	LivePreview                        bool
	Legacy                             bool
	frame                              exampleFrame
	customRender                       func(*State, demoSize)
	sections                           func(*State) documentDetail
	readingSections                    func(*State) []documentReadingSection
}

func (e CatalogEntry) hasRenderer() bool {
	return e.customRender != nil || e.sections != nil
}

func (e CatalogEntry) render(s *State, z demoSize) {
	if e.customRender != nil {
		e.customRender(s, z)
		return
	}
	if e.sections != nil {
		s.renderDocumentDetail(e.sections(s), z.ContentWidth)
	}
}

type exampleFrame uint8

const (
	scrollFrame exampleFrame = iota
	insetFrame
)

type demoSize struct {
	ContentWidth, Padding float32
	Narrow                bool
}

const pendingGroup = "待整理"

// browserGroups remains a composite literal so static AST readers can evaluate
// it without executing package init; TestCatalogTaxonomyGuardrails enforces exact
// ordered parity with catalogPartitions.
var browserGroups = []string{
	"视觉与动效",
	"操作与导航",
	"输入与编辑",
	"选择与日期",
	"内容与集合",
	"反馈与状态",
	"布局、浮层与设置",
	"数据可视化",
	"阅读与开发",
	"AI 对话与执行",
	"AI 协同与编排",
	"AI 观测与装配",
	pendingGroup,
}

var navigationModules = organizedNavigationModules()

// Retained consumers and old group URLs keep their original category aliases.
var catalogCategories = []string{"基础与动作", "输入与选择", "导航与组织", "布局与容器", "数据展示", "反馈与状态", "阅读与媒体", "Mila 专用组合"}

func catalogEntriesContain(entries []CatalogEntry, index int) bool {
	for _, e := range entries {
		if e.Index == index {
			return true
		}
	}
	return false
}

func cloneCatalogEntries(entries []CatalogEntry) []CatalogEntry {
	if entries == nil {
		return nil
	}
	out := make([]CatalogEntry, len(entries))
	copy(out, entries)
	return out
}

func navigationGroup(e CatalogEntry) string {
	if stringContains(navigationModules[e.NavigationGroup], e.NavigationModule) {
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

// LookupCatalogPage resolves a registered numeric page index.
func LookupCatalogPage(page int) (CatalogEntry, bool) {
	prepareCatalogNavigation()
	return catalogEntryValue(catalogSearch.byPage[page])
}

// LookupCatalogID resolves stable component identity without depending on row order.
func LookupCatalogID(id string) (CatalogEntry, bool) {
	prepareCatalogNavigation()
	return catalogEntryValue(catalogSearch.byID[id])
}

func catalogEntryValue(entry *CatalogEntry) (CatalogEntry, bool) {
	if entry == nil {
		return CatalogEntry{}, false
	}
	return *entry, true
}

func legacyPageNames() []string {
	limit := 0
	for _, e := range catalogEntries {
		limit = max(limit, e.Index+1)
	}
	names := make([]string, limit)
	for _, e := range catalogEntries {
		names[e.Index] = e.Name
	}
	return names
}
func browserGroup(page int) string      { return navigationGroup(catalogEntry(page)) }
func browserName(e CatalogEntry) string { return displayName("zh-Hans", e) }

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
	return searchCatalog(query, group, true, false)
}

func sortNavigationEntries(entries []CatalogEntry) {
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		ag, bg := navigationGroup(a), navigationGroup(b)
		if ag != bg {
			return stringIndex(browserGroups, ag) < stringIndex(browserGroups, bg)
		}
		am, bm := stringIndex(navigationModules[ag], a.NavigationModule), stringIndex(navigationModules[bg], b.NavigationModule)
		if ag != pendingGroup && am != bm {
			return am < bm
		}
		ao, bo := a.NavigationOrder, b.NavigationOrder
		return ao < bo
	})
}

// SearchCatalog matches names, uses, categories, documentation and stable indices.
func SearchCatalog(query, category string) []CatalogEntry {
	return searchCatalog(query, category, false, true)
}

// searchCatalogView returns a read-only view of matching catalog entries for
// package-internal callers. For empty queries with no category filter, it
// returns a capacity-clamped view into the shared backing slice without copying;
// callers must never mutate, sort, or append to the returned slice.
func searchCatalogView(query, category string) []CatalogEntry {
	return searchCatalog(query, category, false, false)
}

// Registration and embedded translations are immutable for the process. Keep
// one bounded derived index, not per-query results or retained UI/model state.
type catalogSubsection struct {
	key, module string
	entries     []CatalogEntry
}

// catalogSection is one catalog grid section. Consecutive single-item modules
// within a group share one permanent canonical key so filtering, scrolling,
// and detail navigation never remount retained preview widgets.
type catalogSection struct {
	key, module   string
	entries       []CatalogEntry
	mergedSingles bool
}

func buildGroupSubsections(group string, entries []CatalogEntry) []catalogSubsection {
	if group == pendingGroup {
		return []catalogSubsection{{key: pendingGroup, entries: entries}}
	}
	// Entries already carry this query's stable ranking. First occurrence gives
	// each module its best descendant without flattening the ownership tree.
	var modules []string
	for _, e := range entries {
		if !stringContains(modules, e.NavigationModule) {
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

func isCanonicalSingleModule(sub catalogSubsection) bool {
	return sub.module != "" && len(catalogSearch.byModule[sub.key]) == 1
}

func buildCanonicalCatalogSections(group string, rawSubs []catalogSubsection) []catalogSection {
	out := make([]catalogSection, 0, len(rawSubs))
	for i := 0; i < len(rawSubs); {
		if isCanonicalSingleModule(rawSubs[i]) {
			end := i + 1
			for end < len(rawSubs) && isCanonicalSingleModule(rawSubs[end]) {
				end++
			}
			runKey := group + "::singles::" + rawSubs[i].key
			merged := make([]CatalogEntry, 0, end-i)
			for j := i; j < end; j++ {
				merged = append(merged, rawSubs[j].entries...)
				catalogSearch.canonicalSectionKey[rawSubs[j].key] = runKey
			}
			catalogSearch.byCatalogSection[runKey] = merged
			out = append(out, catalogSection{key: runKey, entries: merged, mergedSingles: true})
			i = end
			continue
		}
		sub := rawSubs[i]
		catalogSearch.canonicalSectionKey[sub.key] = sub.key
		if sub.key == pendingGroup {
			catalogSearch.byCatalogSection[sub.key] = catalogSearch.byGroup[pendingGroup]
		} else {
			catalogSearch.byCatalogSection[sub.key] = catalogSearch.byModule[sub.key]
		}
		out = append(out, catalogSection{key: sub.key, module: sub.module, entries: sub.entries})
		i++
	}
	return out
}

func buildFilteredCatalogSections(subsections []catalogSubsection, visibleKeys map[string]bool) []catalogSection {
	out := make([]catalogSection, 0, len(subsections))
	indexByKey := make(map[string]int, len(subsections))
	for _, sub := range subsections {
		canonKey := catalogSearch.canonicalSectionKey[sub.key]
		if canonKey == "" {
			canonKey = sub.key
		}
		mergedSingles := isCanonicalSingleModule(sub)
		if idx, exists := indexByKey[canonKey]; exists {
			out[idx].entries = append(out[idx].entries, sub.entries...)
			continue
		}
		indexByKey[canonKey] = len(out)
		visibleKeys[canonKey] = true
		if mergedSingles {
			entries := make([]CatalogEntry, len(sub.entries))
			copy(entries, sub.entries)
			out = append(out, catalogSection{key: canonKey, entries: entries, mergedSingles: true})
		} else {
			out = append(out, catalogSection{key: canonKey, module: sub.module, entries: sub.entries})
		}
	}
	return out
}

var catalogSearch struct {
	once                   sync.Once
	numeric                []CatalogEntry // Frozen in page order; the lookup maps point into this slice.
	byPage                 map[int]*CatalogEntry
	byCode, byID           map[string]*CatalogEntry
	navigation             []CatalogEntry
	byGroup                map[string][]CatalogEntry
	byGroupSubsections     map[string][]catalogSubsection
	byGroupCatalogSections map[string][]catalogSection
	canonicalSectionKey    map[string]string
	byCatalogSection       map[string][]CatalogEntry
	byModule               map[string][]CatalogEntry
	moduleSlugs            map[string]string
	slugModules            map[string]string
}

var searchCategoryAliases = map[string]string{
	"AI组件": "AI 工作台",
	"基础":   "基础与动作",
	"交互":   "输入与选择",
	"布局":   "布局与容器",
	"阅读":   "阅读与媒体",
	"工作台":  "Mila 专用组合",
	"设置":   "Mila 专用组合",
}

// catalogDiscoveryAliases holds the search phrases shared by Gallery and MCP.
// Each phrase belongs to the form that demonstrates that use.
var catalogDiscoveryAliases = map[string][]string{
	"Approval-01":        {"审批卡片", "approval card", "命令审批", "command approval"},
	"Approval-02":        {"审批卡片", "approval card", "文件审批", "file review"},
	"Approval-03":        {"审批卡片", "approval card", "只读结果", "read-only result"},
	"Approval-04":        {"审批卡片", "approval card", "自由回答", "free-form answer"},
	"Button-13":          {"复制按钮划勾", "划勾"},
	"Timer-04":           {"compact duration"},
	"TagInput-01":        {"标签输入", "标签输入框"},
	"MachineView-01":     {"机器状态", "机器监控"},
	"TextArea-01":        {"笔记", "note", "multiline input", "多行输入"},
	"QuotaPool-01":       {"额度池", "quota pool"},
	"CapacityBar-02":     {"elapsed time", "time marker", "时间进度", "时间标尺", "时间刻线", "进度标尺"},
	"ReadingRow-05":      {"reset time", "quota reset", "quota countdown", "重置时间", "额度倒计时", "重置倒计时"},
	"ReadingRow-06":      {"stacked meter", "legend", "capacity legend", "full width meter", "quiet reading", "双层额度", "进度图例", "余量", "额度图例", "已用和余量", "已用和剩余", "全宽进度条", "顶栏静默读数", "紧凑额度行"},
	"BarStrip-01":        {"bar strip", "period selector", "cycle history", "vertical bar selector", "柱状周期直选", "历史柱条", "周期对比条"},
	"Statistic-01":       {"metric", "statistic", "key figure", "数值指标", "大数字", "统计值"},
	"CapacityBar-03":     {"projection", "forecast", "actual vs projected", "预测值", "预估", "实际与预测", "实际与预估", "预测条", "预估条", "usage comparison", "用量对比", "金额对比"},
	"Badge-05":           {"tiletint", "tinted icon", "brand icon", "品牌图标", "字母图标", "图标底色"},
	"Table-03":           {"value bar", "data bars", "数值条", "单元格数据条", "比例条"},
	"Table-04":           {"row details", "expandable rows", "detail panel", "master detail", "行内展开", "展开行", "行详情", "表格展开", "可展开表格", "行内详情", "行内明细", "展开明细", "表格排序展开", "fitcontent", "auto height table", "随页表格", "表格自适应高度"},
	"ReorderableList-06": {"drag handle", "header drag", "标题拖拽", "拖动标题", "自定义拖拽区域", "拖拽手柄"},
	"ReorderableGrid-01": {"reorderable grid", "sortable grid", "grid drag and drop", "拖拽网格", "拖动网格", "卡片排序", "网格排序", "拖拽排序网格", "多列拖拽"},
	"TagInput-02":        {"tag autocomplete", "标签自动补全"},
	"InputGroup-03":      {"input with dropdown", "输入框下拉选择"},
	"Select-01":          {"dropdown select", "下拉选择"},
	"Select-02":          {"combobox", "combo box", "组合框", "searchable dropdown", "autocomplete", "下拉选择", "可搜索下拉选择", "自动补全"},
	"Select-08":          {"multi-select combobox", "多选组合框"},
	"Select-10":          {"compact combobox", "紧凑组合框"},
	"CodeEditor-08":      {"code autocomplete", "代码补全", "代码自动补全"},
	"Composer-02":        {"mention autocomplete", "slash command autocomplete", "提及自动补全", "命令自动补全"},
	"TextMotion-01":      {"text motion", "blur out up", "text shimmer", "text swap", "numeric rolling", "文本动效", "柔焦上浮", "文字微光", "数字滚动"},
	"MorphIcon-01":       {"morph icon", "morphing icons", "two state icon", "geometry morph", "双态变形图标", "几何变形图标", "图标变形"},
	"Backdrop-01":        {"backdrop", "hexagon backdrop", "honeycomb", "interactive background", "surface pattern", "交互底纹", "蜂窝背景", "六边形背景", "首页底纹"},
	"ActionCluster-01":   {"action cluster", "liquid menu", "metaball menu", "floating action", "fan menu", "液态操作组", "融球展开菜单", "悬浮快捷按钮", "扇形展开"},
	"ActionCluster-02":   {"corner action cluster", "bottom right menu", "quadrant menu", "shortcut badges", "右下角操作组", "直角散开", "快捷数字角标"},
	"ActionCluster-03":   {"vertical action stack", "bot rail", "guard cluster", "header drop stack", "竖排收纳", "守护操作组", "右上角下拉收纳"},
	"MarkdownEditor-01":  {"笔记编辑", "note editor", "markdown editor", "rich text editor", "wysiwyg", "slash command", "frontmatter", "Markdown 编辑器", "富文本编辑器", "斜杠命令", "双模编辑"},
	"MarkdownEditor-02":  {"frameless markdown editor", "embedded editor", "inspector notes", "无框编辑器", "嵌入式编辑器"},
}

func prepareCatalogNavigation() {
	catalogSearch.once.Do(func() {
		catalogSearch.numeric = Catalog()
		catalogSearch.byPage = make(map[int]*CatalogEntry, len(catalogSearch.numeric))
		catalogSearch.byCode = make(map[string]*CatalogEntry, len(catalogSearch.numeric))
		catalogSearch.byID = make(map[string]*CatalogEntry, len(catalogSearch.numeric))
		for i := range catalogSearch.numeric {
			entry := &catalogSearch.numeric[i]
			catalogSearch.byPage[entry.Index] = entry
			catalogSearch.byCode[strings.ToLower(entry.Code)] = entry
			catalogSearch.byID[entry.ID] = entry
		}
		catalogSearch.navigation = cloneCatalogEntries(catalogSearch.numeric)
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
		catalogSearch.byGroupCatalogSections = make(map[string][]catalogSection, len(browserGroups))
		catalogSearch.canonicalSectionKey = make(map[string]string, len(catalogSearch.byModule)+1)
		catalogSearch.byCatalogSection = make(map[string][]CatalogEntry, len(catalogSearch.byModule)+1)
		for _, group := range browserGroups {
			if entries := catalogSearch.byGroup[group]; len(entries) > 0 {
				rawSubs := buildGroupSubsections(group, entries)
				catalogSearch.byGroupSubsections[group] = rawSubs
				catalogSearch.byGroupCatalogSections[group] = buildCanonicalCatalogSections(group, rawSubs)
			}
		}
	})
}

// Navigation can resolve routes without materializing bilingual search text.
var catalogFullText = sync.OnceValue(func() []catalogSearchFields {
	prepareCatalogNavigation()
	fields := make([]catalogSearchFields, len(catalogSearch.navigation))
	for i, e := range catalogSearch.navigation {
		f := catalogSearchFields{
			identity:    strings.ToLower(fmt.Sprintf("%s %s %d", e.Code, e.ID, e.Index)),
			names:       []string{strings.ToLower(e.Name), strings.ToLower(e.EnglishName), strings.ToLower(browserName(e))},
			aliases:     catalogDiscoveryAliases[e.Code],
			module:      strings.ToLower(e.Category + " " + navigationGroup(e) + " " + e.NavigationModule + " " + navigationEnglishNames[navigationGroup(e)] + " " + navigationEnglishNames[e.NavigationModule]),
			description: strings.ToLower(e.Purpose + " " + e.Topic),
		}
		for _, language := range galleryCatalog.Languages() {
			f.names = append(f.names, strings.ToLower(catalogText(language, e, "name")))
			f.module += " " + strings.ToLower(navigationLocalizedText(language, navigationGroup(e))+" "+navigationLocalizedText(language, e.NavigationModule))
			f.description += " " + strings.ToLower(catalogText(language, e, "purpose"))
		}
		group := navigationGroup(e)
		if part, ok := catalogPartitionForGroup(group); ok {
			f.module += " " + strings.ToLower(part.name+" "+navigationEnglishNames[part.name])
			for _, language := range galleryCatalog.Languages() {
				f.module += " " + strings.ToLower(navigationLocalizedText(language, part.name))
			}
			if part.id == "partition-ai" {
				f.module += " ai组件 ai 组件"
			}
		}
		f.locators = strings.Fields(f.identity)
		fields[i] = f
	}
	return fields
})

type catalogProjection struct {
	total              int
	groups             []string
	entries            map[string][]CatalogEntry
	subsections        map[string][]catalogSubsection
	catalogSections    map[string][]catalogSection
	visibleSectionKeys map[string]bool
	onlyGroup          string
}

func (p catalogProjection) groupSubsections(group string) ([]CatalogEntry, []catalogSubsection) {
	if p.onlyGroup != "" && p.onlyGroup != group {
		return nil, nil
	}
	return p.entries[group], p.subsections[group]
}

func (p catalogProjection) groupCatalogSections(group string) ([]CatalogEntry, []catalogSection) {
	if p.onlyGroup != "" && p.onlyGroup != group {
		return nil, nil
	}
	return p.entries[group], p.catalogSections[group]
}

func browserCatalogProjection(query, category string) catalogProjection {
	prepareCatalogNavigation()
	if category == "全部组件" || category == "全部分类" {
		category = ""
	}
	hasQuery := strings.TrimSpace(query) != ""
	if !hasQuery && (category == "" || stringContains(browserGroups, category)) {
		total := len(catalogSearch.navigation)
		if category != "" {
			total = len(catalogSearch.byGroup[category])
		}
		return catalogProjection{
			total: total, groups: browserGroups, onlyGroup: category,
			entries: catalogSearch.byGroup, subsections: catalogSearch.byGroupSubsections,
			catalogSections: catalogSearch.byGroupCatalogSections,
		}
	}
	matches := browserMatches(query, category)
	p := catalogProjection{
		total: len(matches), groups: browserGroups,
		entries:            make(map[string][]CatalogEntry, len(browserGroups)),
		subsections:        make(map[string][]catalogSubsection, len(browserGroups)),
		catalogSections:    make(map[string][]catalogSection, len(browserGroups)),
		visibleSectionKeys: make(map[string]bool, 16),
	}
	if hasQuery {
		p.groups = make([]string, 0, len(browserGroups))
	}
	for _, e := range matches {
		g := navigationGroup(e)
		if hasQuery && len(p.entries[g]) == 0 {
			p.groups = append(p.groups, g)
		}
		p.entries[g] = append(p.entries[g], e)
	}
	for _, group := range browserGroups {
		if entries := p.entries[group]; len(entries) > 0 {
			rawSubs := buildGroupSubsections(group, entries)
			p.subsections[group] = rawSubs
			p.catalogSections[group] = buildFilteredCatalogSections(rawSubs, p.visibleSectionKeys)
		} else if hasQuery {
			// Hidden edited previews also need the groups with no matches.
			p.groups = append(p.groups, group)
		}
	}
	return p
}

func searchCatalog(query, category string, navigation, clone bool) []CatalogEntry {
	prepareCatalogNavigation()
	// Keep the earlier internal category names as search aliases.
	if alias, ok := searchCategoryAliases[category]; ok {
		category = alias
	}
	trimmed := strings.TrimSpace(query)
	var references []string
	var words []string
	var aliasPhrase string
	if trimmed != "" {
		_, references = catalogReferences(trimmed)
		query = catalogref.SearchText(trimmed)
		words = strings.Fields(query)
		aliasPhrase = strings.Join(words, " ")
	} else {
		query = ""
	}
	entries := catalogSearch.numeric
	if navigation || len(words) > 0 {
		entries = catalogSearch.navigation
	}
	if len(words) == 0 && (category == "" || category == "全部分类") {
		if clone {
			return cloneCatalogEntries(entries)
		}
		return entries[:len(entries):len(entries)]
	}
	navigationFilter := stringContains(browserGroups, category)
	var partitionGroups []string
	for _, p := range catalogPartitions {
		if category == p.name {
			partitionGroups = p.groups
			break
		}
	}
	var out []CatalogEntry
	type match struct{ index, score int }
	var matches []match
	var fullText []catalogSearchFields
	if len(words) > 0 {
		fullText = catalogFullText()
	}
	inCategory := func(e CatalogEntry) bool {
		if len(partitionGroups) > 0 {
			return stringContains(partitionGroups, navigationGroup(e))
		}
		if navigationFilter {
			return navigationGroup(e) == category
		}
		return category == "" || category == "全部分类" || category == e.Category
	}
	for _, code := range references {
		if e, ok := LookupCatalogCode(code); ok && inCategory(e) {
			out = append(out, e)
		}
	}
	for i, e := range entries {
		if !inCategory(e) || stringContains(references, e.Code) {
			continue
		}
		if len(words) == 0 {
			out = append(out, e)
		} else if score := catalogMatchScore(fullText[i], words, query, aliasPhrase); score > 0 {
			matches = append(matches, match{i, score})
		}
	}
	if len(matches) > 0 {
		// Matching already walks navigation order, so a stable score sort
		// preserves that order for ties.
		sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
		if cap(out)-len(out) < len(matches) {
			grown := make([]CatalogEntry, len(out), len(out)+len(matches))
			copy(grown, out)
			out = grown
		}
		for _, hit := range matches {
			out = append(out, entries[hit.index])
		}
	}
	return out
}

// A bounded immutable field index; query scores never retain UI or query history.
type catalogSearchFields struct {
	identity, module, description string
	locators                      []string
	names, aliases                []string
}

func (f catalogSearchFields) wordRank(word string) int {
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
		for _, alias := range f.aliases {
			if strings.Contains(alias, word) {
				rank = 1
				break
			}
		}
	}
	return rank
}

func catalogMatchScore(f catalogSearchFields, words []string, query, aliasPhrase string) int {
	best, total := 0, 0
	split := false
	for _, word := range words {
		rank := f.wordRank(word)
		if rank == 0 {
			if !catalogref.MatchCompound(word, func(part string) bool { return f.wordRank(part) > 0 }) {
				return 0
			}
			split = true
		}
		best = max(best, rank)
		total += rank
	}
	if split {
		return 1
	}
	if stringContains(f.locators, query) {
		return 10000
	}
	for _, name := range f.names {
		if query == name {
			return 5000
		}
	}
	if stringContains(f.aliases, aliasPhrase) {
		return 4000
	}
	return best*1000 + total*100/len(words)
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
	if value == "" {
		return "", false
	}
	if modKey, ok := catalogSearch.slugModules[strings.ToLower(value)]; ok && len(catalogSearch.byModule[modKey]) > 0 {
		return modKey, true
	}
	if len(catalogSearch.byModule[value]) > 0 {
		return value, true
	}
	for _, module := range catalogModules {
		if strings.EqualFold(module.name, value) || strings.EqualFold(navigationEnglishNames[module.name], value) {
			return browserModuleKey(module.group, module.name), true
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
