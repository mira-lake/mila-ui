package gallery

import (
	"strconv"
	"strings"
	"sync"
)

// Canonical names and component codes are registration data, not translations.
// Codes are explicit allocations: never derive them from Index or row order.
func catalogIdentity(code, english string, entry CatalogEntry) CatalogEntry {
	entry.Code, entry.EnglishName = code, english
	return entry
}

var navigationEnglishNames = map[string]string{
	"工具调用":    "Tool Calls",
	"长文本折叠":   "Expandable Text",
	"搜索结果":    "Search results",
	"工作状态":    "Working State",
	"条件筛选器":   "Condition Filter",
	"日期时间滚轮":  "Date-Time Reels",
	"上下文":     "Context",
	"状态指示器":   "Status Indicator",
	"可折叠面板":   "Collapsible Panels",
	"列表与时间线":  "Lists & Timelines",
	"相对时间":    "Relative Time",
	"快捷键":     "Shortcuts",
	"AI 任务清单": "AI Todo List",
	"后台任务":    "Background Tasks",
	"任务清单":    "Task Checklist",
	"可撤销操作":   "Reversible Actions",
	"流式回复":    "Streaming Replies",
	"派工卡片":    "Task Cards",
	"消息气泡":    "Speech Bubbles",
	"命令面板":    "Command Palette",
	"发送按钮":    "Send Button",
	"轮次与章节":   "Turns & Chapters",

	"图标选择器": "Icon Picker",
	"颜色选择器": "Color Picker",

	"文件投放区":        "File Dropzone",
	"拖拽排序列表":       "Reorderable List",
	"录音":           "Recorder",
	"信息列表":         "Information List",
	"事件时间":         "Relative Time",
	"变更统计":         "Change Statistics",
	"抽屉":           "Drawer",
	"对话框":          "Dialog",
	"加载圈":          "Spinner",
	"进度环":          "Progress Ring",
	"骨架屏":          "Skeleton",
	"饼环图":          "Pie & Donut",
	"柱状图":          "Bar Chart",
	"面积图":          "Area Chart",
	"折线图":          "Line Chart",
	"迷你趋势图":        "Sparkline",
	"描述列表":         "Descriptions",
	"状态定义":         "State Definitions",
	"会话状态":         "Session Status",
	"视觉标准":         "Visual Standards",
	"设计基础":         "Design Foundations",
	"读数标准":         "Reading Standards",
	"上下文窗口":        "Context Window",
	"信息面板":         "Expandable Card",
	"用量条":          "Usage Meter",
	"分段选择器":        "Segmented",
	"切换按钮组":        "Toggle Group",
	"可调分栏":         "Resizable Panels",
	"设置原语":         "Settings Primitives",
	"多选卡片":         "Checkbox Cards",
	"单选卡片":         "Radio Cards",
	"外观设置":         "Appearance Settings",
	"计时器":          "Timer",
	"环形仪表":         "Gauge",
	"活动地形":         "Activity Terrain",
	"基础控件":         "Basic Controls",
	"专业组件":         "Specialized",
	"AI 组件":        "AI Components",
	"AI 输入框":       "AI Composer",
	"模型选择器":        "Model Selector",
	"订阅水池":         "Quota Pools",
	"editor组件":   "editor Components",
	"布局默认":         "Workbench Layout",
	"A2区":          "Session Action Menu (A2)",
	"C1区":          "Session Information Panel (C1)",
	"场景组合":         "General Compositions",
	"完整页面":         "Pages",
	"待整理":          "Unsorted",
	"按钮":           "Button",
	"输入框":          "Input",
	"多行输入框":        "Text Area",
	"组合输入框":        "Input Group",
	"验证码输入":        "Verification Code Input",
	"数字输入":         "Number Input",
	"复选框":          "Checkbox",
	"开关":           "Switch",
	"选择器":          "Select",
	"滑块":           "Slider",
	"选择控件":         "Choice",
	"菜单":           "Menu",
	"菜单栏":          "Menu Bar",
	"分隔线":          "Divider",
	"工具栏":          "Toolbar",
	"链接":           "Link",
	"面包屑":          "Breadcrumb",
	"标签页":          "Tabs",
	"导航菜单":         "Navigation Menu",
	"步骤条":          "Stepper",
	"页面过渡":         "Page Transition",
	"浮动面板":         "Floating Panel",
	"导航":           "Navigation",
	"侧边栏":          "Sidebar",
	"分组侧栏":         "Sidebar",
	"排版":           "Typography",
	"标签":           "Tag",
	"通知提醒":         "Notification",
	"通知中心":         "Notification Center",
	"徽标":           "Badge",
	"表格":           "Table",
	"分页":           "Pagination",
	"多选操作条":        "Selection Toolbar",
	"数据展示":         "Data Display",
	"状态与反馈":        "Status & Feedback",
	"弹层":           "Hover Card",
	"图片查看器":        "Image Viewer",
	"布局与容器":        "Layout",
	"活动热力图":        "Activity Heatmap",
	"文件树":          "File Tree",
	"文章目录":         "Table of Contents",
	"Markdown 阅读器": "Markdown Reader",
	"代码展示":         "Code Display",
	"差异对比":         "Diff Viewer",
	"正文差异":         "Text Diff",
	"AI 行内编辑":      "AI Inline Edit",
	"文本批注":         "Text Annotation",
	"代码编辑器":        "Code Editor",
	"终端":           "Terminal",
	"日历":           "Calendar",
	"日期选择":         "Date Picker",
	"日期范围":         "Date Range Picker",
	"日期与时间":        "Date & Time",
	"数据图表":         "Chart",
	"复选组合":         "Checkbox Group",
	"设置开关":         "Setting Switch",
	"表单与设置":        "Keyboard Shortcut Settings",
	"项目与会话导航":      "Projects & Sessions",
	"遮盖文本":         "Spoiler Text",
	"消息与过程":        "Message Flow",
	"工作状态条":        "Working Bar",
	"活动指示器":        "Activity Indicator",
	"会话输入区":        "Composer",
	"问答与审批":        "Questions & Approvals",
	"任务与计划":        "Tasks & Plans",
	"文件与 Git":      "Files & Git",
	"模型与资源管理":      "Models & Resources",
	"上下文与用量":       "Context & Usage",
	"工作台外壳":        "Workbench Shell",
	"工作台":          "Workbench",
	"设置页面":         "Settings Page",
	"资源管理页面":       "Resource Page",
}

type catalogNames struct {
	title, sidebar, sidebarLabel, sidebarBadge, local, purpose, short string
	id, code, english, rawPurpose, rawShort                           string
	legacy                                                            bool
}

func (n catalogNames) matches(entry CatalogEntry) bool {
	return n.id != "" &&
		n.id == entry.ID &&
		n.code == entry.Code &&
		n.english == entry.EnglishName &&
		n.rawPurpose == entry.Purpose &&
		n.rawShort == entry.ShortName &&
		n.legacy == entry.Legacy
}

type catalogLocaleNames struct {
	byIndex    []catalogNames
	entries    map[string]catalogNames
	navigation map[string]string
}

// Embedded translations/registrations are immutable. Retain only labels for
// declared languages, with no query history, model pointers or build values.
var catalogNameIndex = sync.OnceValue(func() map[string]catalogLocaleNames {
	maxIndex := -1
	for _, entry := range catalogEntries {
		if entry.Index > maxIndex {
			maxIndex = entry.Index
		}
	}
	result := make(map[string]catalogLocaleNames)
	for _, language := range galleryCatalog.Languages() {
		names := catalogLocaleNames{
			byIndex:    make([]catalogNames, maxIndex+1),
			entries:    make(map[string]catalogNames, len(catalogEntries)),
			navigation: make(map[string]string, len(navigationEnglishNames)),
		}
		for _, entry := range catalogEntries {
			built := buildCatalogNames(language, entry)
			names.entries[entry.ID] = built
			if entry.Index >= 0 && entry.Index < len(names.byIndex) {
				names.byIndex[entry.Index] = built
			}
		}
		for id, english := range navigationEnglishNames {
			names.navigation[id] = navigationShortText(language, id, english)
		}
		result[language] = names
	}
	return result
})

func bilingualName(language, english, localized string) string {
	if english == "" {
		return localized
	}
	if localized == "" || strings.EqualFold(english, localized) || language == "en" || strings.HasPrefix(language, "en-") {
		return english
	}
	return english + "（" + localized + "）"
}
func buildCatalogNames(language string, entry CatalogEntry) catalogNames {
	local := rawCatalogText(language, entry, "name")
	purpose := rawCatalogText(language, entry, "purpose")
	short := rawCatalogText(language, entry, "short")
	title := bilingualName(language, entry.EnglishName, local)
	leaf := local
	if (language == "en" || strings.HasPrefix(language, "en-")) && entry.EnglishName != "" {
		leaf = entry.EnglishName
	}
	if leaf == "" {
		leaf = title
	}
	badge := ""
	if entry.NavigationOrder > 0 {
		badge = fmtModulePosition(entry.NavigationOrder)
	}
	if entry.Legacy {
		title = galleryText(language, "legacyName", map[string]any{"name": title})
		leaf = galleryText(language, "legacyName", map[string]any{"name": leaf})
	}
	sidebar := leaf
	if badge != "" {
		sidebar = leaf + " · " + badge
	}
	return catalogNames{
		title:        title,
		sidebar:      sidebar,
		sidebarLabel: leaf,
		sidebarBadge: badge,
		local:        local,
		purpose:      purpose,
		short:        short,
		id:           entry.ID,
		code:         entry.Code,
		english:      entry.EnglishName,
		rawPurpose:   entry.Purpose,
		rawShort:     entry.ShortName,
		legacy:       entry.Legacy,
	}
}
func componentNames(language string, entry CatalogEntry) catalogNames {
	if language == "" {
		language = galleryCatalog.Source()
	}
	if names, ok := catalogNameIndex()[language]; ok {
		if entry.Index >= 0 && entry.Index < len(names.byIndex) && names.byIndex[entry.Index].matches(entry) {
			return names.byIndex[entry.Index]
		}
		if label, ok := names.entries[entry.ID]; ok && label.matches(entry) {
			return label
		}
	}
	return buildCatalogNames(language, entry)
}
func sidebarName(language string, entry CatalogEntry) string {
	return componentNames(language, entry).sidebar
}
func sidebarLabel(language string, entry CatalogEntry) string {
	return componentNames(language, entry).sidebarLabel
}
func sidebarBadge(entry CatalogEntry) string {
	return componentNames("en", entry).sidebarBadge
}

// LookupCatalogCode resolves an exact component code independently of locale,
// current classification, display order or retained numeric page aliases.
var catalogCodeAliases = map[string]string{
	"contextwindow-02":     "ContextWindow-01",
	"contextgauge-01":      "ContextPercent-01",
	"speechbubble-05":      "SpeechBubble-04",
	"speechbubble-06":      "SpeechBubble-04",
	"speechbubble-07":      "SpeechBubble-04",
	"sessionmenu-02":       "ActionMenu-01",
	"sessionmenu-03":       "ActionMenu-02",
	"legacy-001":           "DesignFoundation-01",
	"editor-03":          "ShellLayout-01",
	"navigationmenu-01":    "Sidebar-03",
	"navigationmenu-02":    "Sidebar-04",
	"navigationmenu-03":    "Sidebar-05",
	"navigationmenu-04":    "Sidebar-06",
	"messagenavigation-03": "MessageNavigation-02",
	"messagenavigation-04": "MessageNavigation-02",
}

func LookupCatalogCode(code string) (CatalogEntry, bool) {
	code = strings.TrimSpace(code)
	if canonical, ok := catalogCodeAliases[strings.ToLower(code)]; ok {
		code = canonical
	}
	for _, entry := range catalogEntries {
		if entry.Code != "" && strings.EqualFold(entry.Code, code) {
			return entry, true
		}
	}
	return CatalogEntry{}, false
}

// Explicit locators accept current codes, original slugs and numeric aliases.
// Partial names remain filters and never silently open an arbitrary first match.
func catalogLocator(value string) (CatalogEntry, bool) {
	value = strings.TrimSpace(value)
	if entry, ok := LookupCatalogCode(value); ok {
		return entry, true
	}
	if entry, ok := LookupCatalogID(value); ok {
		return entry, true
	}
	if index, err := strconv.Atoi(value); err == nil {
		return LookupCatalogPage(index)
	}
	return CatalogEntry{}, false
}

func fmtModulePosition(position int) string {
	if position < 10 {
		return "0" + strconv.Itoa(position)
	}
	return strconv.Itoa(position)
}

// Retained display vocabulary remains searchable without changing module keys.
var retainedNavigationNames = map[string]string{
	"验证码输入": "Code Input Code inputs",
	"基础控件":  "Foundation",
	"弹层":    "Overlay",
	"A2区":   "A2 Area",
	"C1区":   "C1 Area",
	"布局默认":  "Default Layout",
	"表单与设置": "Form & Settings",
	"可调分栏":  "Resizable",
}

// Earlier form titles are keywords, never replacement identities.
var retainedFormNames = map[string]string{
	"CodeInput-01":      "Code Input 分格验证码输入",
	"DateReel-03":       "Date Reel Picker 弹出式日期时间滚轮 Date reel picker",
	"AreaChart-05":      "Normalized Area Chart",
	"BarChart-05":       "Normalized Bar Chart",
	"CodeEditor-13":     "Code Editor Host Completions 宿主补全接点",
	"DiffViewer-07":     "Local Diff Hunk Actions 内存块操作",
	"DiffViewer-10":     "Host Diff Hunk Intent 宿主块请求",
	"MarkdownReader-10": "Markdown and Exact Source 正文与原文",
	"Button-04":         "开关按钮",
	"Button-07":         "分裂按钮",
	"Select-10":         "Minimal 搜索单选 Minimal Searchable Select",
	"TextDiff-01":       "中英文词级差异 Word changes 英文按词 中文按字符",
	"MarkdownReader-11": "媒体与透明回退 Markdown Media and Fallbacks",
}
