package gallery

import (
	"strconv"
	"strings"
	"sync"

	"github.com/mira-lake/mila-ui/internal/catalogref"
)

// Canonical names and component codes are registration data, not translations.
// Codes are explicit allocations: never derive them from Index or row order.
func catalogIdentity(code, english string, entry CatalogEntry) CatalogEntry {
	entry.Code, entry.EnglishName = code, english
	return entry
}

var navigationEnglishNames = map[string]string{
	"审批卡片":         "Approval Cards",
	"工具调用":         "Tool Calls",
	"长文本折叠":        "Expandable Text",
	"搜索结果":         "Search Results",
	"工作状态":         "Working State",
	"Turn 变更":      "Turn Changes",
	"条件筛选器":        "Condition Filter",
	"日期时间滚轮":       "Date-Time Reels",
	"上下文":          "Context",
	"状态指示器":        "Status Indicator",
	"可折叠面板":        "Collapsible Panels",
	"列表与时间线":       "Lists & Timelines",
	"相对时间":         "Relative Time",
	"快捷键":          "Shortcuts",
	"AI 任务清单":      "AI Todo List",
	"后台任务":         "Background Tasks",
	"任务清单":         "Task Checklist",
	"可撤销操作":        "Reversible Actions",
	"流式回复":         "Streaming Replies",
	"派工卡片":         "Task Cards",
	"消息气泡":         "Speech Bubbles",
	"命令面板":         "Command Palette",
	"发送按钮":         "Send Button",
	"Turn 与章节":     "Turns & Chapters",
	"图标选择器":        "Icon Picker",
	"颜色选择器":        "Color Picker",
	"文件拖放区":        "File Dropzone",
	"拖拽排序列表":       "Reorderable List",
	"录音":           "Recorder",
	"变更统计":         "Change Statistics",
	"抽屉":           "Drawer",
	"对话框":          "Dialog",
	"加载圈":          "Spinner",
	"进度环":          "Progress Ring",
	"滚动阅读进度":       "Scroll Progress",
	"骨架屏":          "Skeleton",
	"饼环图":          "Pie & Donut",
	"柱状图":          "Bar Chart",
	"面积图":          "Area Chart",
	"折线图":          "Line Chart",
	"迷你趋势图":        "Sparkline",
	"描述列表":         "Descriptions",
	"会话状态":         "Session Status",
	"基础界面":         "Core UI",
	"专业与工程":        "Data & Engineering",
	"AI 工作台":       "AI Workbench",
	"视觉与动效":        "Foundations & Motion",
	"操作与导航":        "Actions & Navigation",
	"输入与编辑":        "Input & Editing",
	"选择与日期":        "Selection & Date",
	"内容与集合":        "Content & Collections",
	"反馈与状态":        "Feedback & Status",
	"布局、浮层与设置":     "Layout, Overlays & Settings",
	"数据可视化":        "Data Visualization",
	"阅读与开发":        "Reading & Developer",
	"AI 对话与执行":     "AI Conversation",
	"AI 协同与编排":     "AI Agents & Sessions",
	"AI 观测与装配":     "AI Ops & Setup",
	"设计基础":         "Design Foundations",
	"用量条":          "Usage Meter",
	"分段选择器":        "Segmented",
	"切换按钮组":        "Toggle Group",
	"可调分栏":         "Resizable Panels",
	"基础设置项":        "Settings Primitives",
	"多选卡片":         "Checkbox Cards",
	"单选卡片":         "Radio Cards",
	"外观设置":         "Appearance Settings",
	"计时器":          "Timer",
	"环形仪表":         "Gauge",
	"活动地形":         "Activity Terrain",
	"AI 输入框":       "AI Composer",
	"模型选择器":        "Model Selector",
	"额度池":          "Quota Pools",
	"默认工作台布局":      "Workbench Layout",
	"会话动作菜单":       "Session Action Menu",
	"会话面板":         "Session Panels",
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
	"菜单":           "Menu",
	"菜单栏":          "Menu Bar",
	"分隔线":          "Divider",
	"工具栏":          "Toolbar",
	"链接":           "Link",
	"面包屑":          "Breadcrumb",
	"标签页":          "Tabs",
	"步骤条":          "Stepper",
	"页面过渡":         "Page Transition",
	"视图对比":         "Compare Viewports",
	"面板滑出揭示":       "Panel Reveal",
	"文本动效":         "Text Motion",
	"双态变形图标":       "Morphing Icons",
	"交互底纹":         "Interactive Backdrop",
	"液态操作组":        "Action Cluster",
	"浮动面板":         "Floating Panel",
	"侧边栏":          "Sidebar",
	"标签":           "Tag",
	"通知提醒":         "Notification",
	"通知中心":         "Notification Center",
	"徽标":           "Badge",
	"表格":           "Table",
	"分页":           "Pagination",
	"多选操作条":        "Selection Toolbar",
	"悬浮卡片":         "Hover Card",
	"帮助气泡":         "Help Tip",
	"图片查看器":        "Image Viewer",
	"布局与容器":        "Layout",
	"活动热力图":        "Activity Heatmap",
	"文件树":          "File Tree",
	"路径选择器":        "Path Picker",
	"文章目录":         "Table of Contents",
	"Markdown 阅读器": "Markdown Reader",
	"Markdown 编辑器": "Markdown Editor",
	"代码展示":         "Code Display",
	"差异对比":         "Diff Viewer",
	"正文差异":         "Text Diff",
	"AI 行内编辑":      "AI Inline Edit",
	"文本批注":         "Text Annotation",
	"代码编辑器":        "Code Editor",
	"日历":           "Calendar",
	"日期选择":         "Date Picker",
	"日期范围":         "Date Range Picker",
	"设置开关":         "Setting Switch",
	"快捷键设置":        "Keyboard Shortcut Settings",
	"项目与会话导航":      "Projects & Sessions",
	"遮盖文本":         "Spoiler Text",
	"活动指示器":        "Activity Indicator",
	"服务状态条":        "Status Bar",
	"机器视图":         "Machine View",
}

type catalogNames struct {
	title, sidebar, sidebarLabel, local, purpose, summary, short string
	id, code, english, rawPurpose, purposeKey, rawShort          string
	legacy                                                       bool
}

func (n catalogNames) matches(entry CatalogEntry) bool {
	return n.id != "" &&
		n.id == entry.ID &&
		n.code == entry.Code &&
		n.english == entry.EnglishName &&
		n.rawPurpose == entry.Purpose &&
		n.purposeKey == entry.PurposeKey &&
		n.rawShort == entry.ShortName &&
		n.legacy == entry.Legacy
}

type catalogLocaleNames struct {
	byIndex    []catalogNames
	entries    map[string]catalogNames
	navigation map[string]string
}

type catalogLocaleSlot struct {
	once  sync.Once
	names catalogLocaleNames
}

// The registry is read-only after publication. Each declared locale builds
// its own labels on first use.
var catalogLocaleSlots = sync.OnceValue(func() map[string]*catalogLocaleSlot {
	slots := make(map[string]*catalogLocaleSlot)
	for _, language := range galleryCatalog.Languages() {
		slots[language] = &catalogLocaleSlot{}
	}
	return slots
})

func catalogNameIndex(language string) *catalogLocaleNames {
	slot := catalogLocaleSlots()[language]
	if slot == nil {
		return nil
	}
	slot.once.Do(func() {
		names := catalogLocaleNames{
			byIndex:    make([]catalogNames, len(pageNames)),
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
		slot.names = names
	})
	return &slot.names
}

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
	summary := purpose
	short := rawCatalogText(language, entry, "short")
	title := bilingualName(language, entry.EnglishName, local)
	leaf := local
	if (language == "en" || strings.HasPrefix(language, "en-")) && entry.EnglishName != "" {
		leaf = entry.EnglishName
	}
	if entry.ID != "" {
		prefix := "catalog_" + strings.ReplaceAll(entry.ID, "-", "_")
		if _, _, ok := galleryCatalog.Message("zh-Hans", prefix+"_summary"); ok {
			summary = galleryText(language, prefix+"_summary")
		}
		if _, _, ok := galleryCatalog.Message("zh-Hans", prefix+"_sidebar"); ok {
			leaf = galleryText(language, prefix+"_sidebar")
		}
	}
	if leaf == "" {
		leaf = title
	}
	if entry.Legacy {
		title = galleryText(language, "legacyName", map[string]any{"name": title})
		leaf = galleryText(language, "legacyName", map[string]any{"name": leaf})
	}
	sidebar := leaf
	if badge := sidebarBadge(entry); badge != "" {
		sidebar = leaf + " · " + badge
	}
	return catalogNames{
		title:        title,
		sidebar:      sidebar,
		sidebarLabel: leaf,
		local:        local,
		purpose:      purpose,
		summary:      summary,
		short:        short,
		id:           entry.ID,
		code:         entry.Code,
		english:      entry.EnglishName,
		rawPurpose:   entry.Purpose,
		purposeKey:   entry.PurposeKey,
		rawShort:     entry.ShortName,
		legacy:       entry.Legacy,
	}
}
func componentNames(language string, entry CatalogEntry) catalogNames {
	if language == "" {
		language = galleryCatalog.Source()
	}
	if names := catalogNameIndex(language); names != nil {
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
	return fmtModulePosition(entry.NavigationOrder)
}

// LookupCatalogCode resolves an exact component code independently of locale,
// classification, display order or numeric page index.
func LookupCatalogCode(code string) (CatalogEntry, bool) {
	prepareCatalogNavigation()
	return catalogEntryValue(catalogSearch.byCode[strings.ToLower(strings.TrimSpace(code))])
}

// Explicit locators accept current codes, entry slugs and numeric page indices.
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

func catalogReferences(query string) (string, []string) {
	code := func(value string) string {
		if entry := catalogSearch.byCode[strings.ToLower(value)]; entry != nil {
			return entry.Code
		}
		return ""
	}
	route := func(value string) string {
		entry, _ := catalogLocator(value)
		return entry.Code
	}
	prepareCatalogNavigation()
	return catalogref.Read(query, code, route)
}

func submittedCatalogEntry(query string) (CatalogEntry, bool) {
	if entry, ok := catalogLocator(query); ok {
		return entry, true
	}
	code, _ := catalogReferences(query)
	return LookupCatalogCode(code)
}

func fmtModulePosition(position int) string {
	if position <= 0 {
		return ""
	}
	if position < 10 {
		return [...]string{"", "01", "02", "03", "04", "05", "06", "07", "08", "09"}[position]
	}
	return strconv.Itoa(position)
}
