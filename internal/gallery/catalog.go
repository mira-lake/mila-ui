package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"slices"
	"sort"
	"strings"
	"sync"
)

// CatalogEntry registers one discoverable form, its fixed English name, stable
// component code, original slug and retained numeric alias.
type CatalogEntry struct {
	ID                                      string
	Code, EnglishName                       string
	Index                                   int
	Name, ShortName, Category, Purpose, Doc string
	NavigationGroup, NavigationModule       string
	NavigationOrder                         int // Explicit form order; zero falls back to the retained page index.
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

var navigationModules = map[string][]string{
	"视觉标准":       {"设计基础", "读数标准", "状态定义", "会话状态"},
	"基础控件":       {"命令面板", "颜色选择器", "录音", "按钮", "输入框", "文字原位编辑", "多行输入框", "组合输入框", "验证码输入", "数字输入", "复选框", "单选卡片", "分段选择器", "开关", "选择器", "条件筛选器", "滑块", "选择控件", "文件投放区", "拖拽排序列表", "菜单", "菜单栏", "链接", "面包屑", "标签页", "步骤条", "侧边栏", "导航", "排版", "遮盖文本", "标签", "徽标", "计时器", "描述列表", "用量条", "表格", "数据展示", "状态与反馈", "骨架屏", "通知提醒", "对话框", "弹层", "悬浮预览卡", "信息面板", "可调分栏", "布局与容器", "信息列表", "事件时间"},
	"专业组件":       {"活动地形", "活动热力图", "环形仪表", "文件树", "Markdown 阅读器", "代码展示", "代码编辑器", "差异对比", "正文差异", "文本批注", "终端", "日历", "日期选择", "日期范围", "日期与时间", "折线图", "迷你趋势图", "面积图", "柱状图", "饼环图", "数据图表", "活动指示器", "变更统计"},
	"场景组合":       {"复选组合", "设置开关", "外观设置", "表单与设置"},
	"AI 组件":      {"项目与会话导航", "工作状态条", "消息与过程", "会话输入区", "问答与审批", "任务与计划", "文件与 Git", "模型与资源管理", "上下文与用量", "上下文窗口", "AI 行内编辑"},
	"editor组件": {"布局默认", "A2区", "C1区"},
}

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

// LookupCatalogPage resolves retained numeric locators, including retired aliases.
func LookupCatalogPage(page int) (CatalogEntry, bool) {
	if page == 223 {
		page = 222 // Retired static-fluid numeric locator.
	}
	prepareCatalogSearch()
	entry, ok := catalogSearch.byPage[page]
	return entry, ok
}

// LookupCatalogID resolves stable component identity without depending on row order.
func LookupCatalogID(id string) (CatalogEntry, bool) {
	if id == "mila-code-03" {
		id = "shell-layout"
	}
	if id == "working-orb-static" {
		id = "working-orb"
	}
	if id == "spoiler-account" {
		id = "spoiler-veil"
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
		if ao == 0 {
			ao = a.Index
		}
		if bo == 0 {
			bo = b.Index
		}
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
	modules := navigationModules[group]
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
	text               map[string]string
}

func slugifyModuleName(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

var searchCategoryAliases = map[string]string{
	"基础":  "基础与动作",
	"交互":  "输入与选择",
	"布局":  "布局与容器",
	"阅读":  "阅读与媒体",
	"工作台": "Mila 专用组合",
	"设置":  "Mila 专用组合",
}

func prepareCatalogSearch() {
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
		for _, group := range browserGroups {
			for _, module := range navigationModules[group] {
				modKey := browserModuleKey(group, module)
				slug := slugifyModuleName(navigationEnglishNames[module])
				if slug == "" {
					slug = modKey
				}
				if prev, taken := catalogSearch.slugModules[slug]; taken && prev != modKey {
					slug = slugifyModuleName(navigationEnglishNames[group]) + "-" + slug
				}
				catalogSearch.moduleSlugs[modKey] = slug
				catalogSearch.slugModules[slug] = modKey
			}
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
		catalogSearch.text = make(map[string]string, len(catalogSearch.numeric))
		for _, e := range catalogSearch.numeric {
			english := catalogText("en", e, "name") + " " + catalogText("en", e, "purpose") + " " + e.EnglishName + " " + e.Code + " " + e.ID + " " + navigationEnglishNames[navigationGroup(e)] + " " + navigationEnglishNames[e.NavigationModule]
			catalogSearch.text[e.ID] = strings.ToLower(english + " " + fmt.Sprintf("%d %s %s %s %s %s %s %s", e.Index, e.Name, browserName(e), e.Category, e.Purpose, e.Doc, navigationGroup(e), e.NavigationModule))
		}
	})
}

func browserCatalogGroupEntries(query, category string) (int, func(string) []CatalogEntry) {
	prepareCatalogSearch()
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
	prepareCatalogSearch()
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
	prepareCatalogSearch()
	// Keep the earlier internal category names as search aliases.
	if alias, ok := searchCategoryAliases[category]; ok {
		category = alias
	}
	words := strings.Fields(strings.ToLower(query))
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
	for _, e := range entries {
		if navigationFilter && navigationGroup(e) != category {
			continue
		}
		if !navigationFilter && category != "" && category != "全部分类" && category != e.Category {
			continue
		}
		match := true
		for _, word := range words {
			if !strings.Contains(catalogSearch.text[e.ID], word) {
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

func splitBrowserModuleKey(modKey string) (group, module string) {
	group, module, _ = strings.Cut(modKey, "/")
	return group, module
}

func browserModuleEntries(modKey string) []CatalogEntry {
	prepareCatalogSearch()
	return catalogSearch.byModule[modKey]
}

func browserModuleSlug(modKey string) string {
	prepareCatalogSearch()
	if slug, ok := catalogSearch.moduleSlugs[modKey]; ok {
		return slug
	}
	return modKey
}

func lookupBrowserModule(value string) (string, bool) {
	prepareCatalogSearch()
	value = strings.TrimSpace(value)
	switch strings.ToLower(value) {
	case "theme-and-scales", "theme and scales", "主题与尺度", "视觉标准/主题与尺度":
		value = "design-foundations"
	case "workbench-shell", "workbench shell", "工作台外壳", "场景组合/工作台外壳":
		value = "default-layout"
	}
	// Retain qualified module links from before the domain groups were split.
	if group, module, qualified := strings.Cut(value, "/"); qualified && (group == "场景组合" || group == "专业组件") {
		value = module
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
