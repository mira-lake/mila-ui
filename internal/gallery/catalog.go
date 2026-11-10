package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"slices"
	"sort"
	"strings"
)

// CatalogEntry registers one discoverable form and its retained numeric alias.
type CatalogEntry struct {
	ID                                      string
	Index                                   int
	Name, ShortName, Category, Purpose, Doc string
	NavigationGroup, NavigationModule       string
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

var browserGroups = []string{"基础控件", "专业组件", "场景组合", "完整页面", pendingGroup}

var navigationModules = map[string][]string{
	"基础控件": {"按钮", "输入框", "多行输入框", "组合输入框", "验证码输入", "数字输入", "复选框", "开关", "选择器", "选择控件", "菜单", "导航", "分组侧栏", "排版", "数据展示", "状态与反馈", "弹层", "布局与容器"},
	"专业组件": {"Markdown 阅读器", "代码展示", "代码编辑器", "终端", "日期与时间", "数据图表"},
	"场景组合": {"复选组合", "设置开关", "表单与设置", "项目与会话导航", "消息与过程", "会话输入区", "问答与审批", "任务与计划", "文件与 Git", "模型与资源管理", "上下文与用量", "工作台外壳"},
	"完整页面": {"工作台", "设置页面", "资源管理页面"},
}

// Retained consumers and old group URLs keep their original category aliases.
var catalogCategories = []string{"基础与动作", "输入与选择", "导航与组织", "布局与容器", "数据展示", "反馈与状态", "阅读与媒体", "Mila 专用组合"}

func navigationGroup(e CatalogEntry) string {
	if !e.Legacy && slices.Contains(navigationModules[e.NavigationGroup], e.NavigationModule) {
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
func browserGroup(page int) string       { return navigationGroup(catalogEntry(page)) }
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
	entries := SearchCatalog(query, group)
	sortNavigationEntries(entries)
	return entries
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
		return a.Index < b.Index
	})
}

// SearchCatalog matches names, uses, categories, documentation and stable indices.
func SearchCatalog(query, category string) []CatalogEntry {
	// Keep the earlier internal category names as search aliases.
	aliases := map[string]string{"基础": "基础与动作", "交互": "输入与选择", "布局": "布局与容器", "阅读": "阅读与媒体", "工作台": "Mila 专用组合", "设置": "Mila 专用组合"}
	if alias, ok := aliases[category]; ok {
		category = alias
	}
	words := strings.Fields(strings.ToLower(query))
	navigationFilter := false
	for _, group := range browserGroups {
		navigationFilter = navigationFilter || category == group
	}
	var out []CatalogEntry
	for _, e := range Catalog() {
		if navigationFilter && navigationGroup(e) != category {
			continue
		}
		if !navigationFilter && category != "" && category != "全部分类" && category != e.Category {
			continue
		}
		english := catalogText("en", e, "name") + " " + catalogText("en", e, "purpose")
		haystack := strings.ToLower(english + " " + fmt.Sprintf("%d %s %s %s %s %s %s %s", e.Index, e.Name, browserName(e), e.Category, e.Purpose, e.Doc, navigationGroup(e), e.NavigationModule))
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
