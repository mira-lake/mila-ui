package gallery

import (
	"fmt"
	"strings"
)

// Catalog modules list every form in teaching order. These are references to the
// sole registrations in catalog_entries.go, never additional registrations.
type catalogModule struct {
	group, name, slug string
	codes             []string
}

type catalogPartition struct {
	id, name string
	groups   []string
}

var catalogPartitions = []catalogPartition{
	{
		id:   "partition-core",
		name: "基础界面",
		groups: []string{
			"视觉与动效",
			"操作与导航",
			"输入与编辑",
			"选择与日期",
			"内容与集合",
			"反馈与状态",
			"布局、浮层与设置",
		},
	},
	{
		id:   "partition-engineering",
		name: "专业与工程",
		groups: []string{
			"数据可视化",
			"阅读与开发",
		},
	},
	{
		id:   "partition-ai",
		name: "AI 工作台",
		groups: []string{
			"AI 对话与执行",
			"AI 协同与编排",
			"AI 观测与装配",
		},
	},
}

func catalogPartitionForGroup(group string) (catalogPartition, bool) {
	for _, p := range catalogPartitions {
		for _, g := range p.groups {
			if g == group {
				return p, true
			}
		}
	}
	return catalogPartition{}, false
}

var catalogModules = []catalogModule{
	// 基础界面 · 视觉与动效
	{"视觉与动效", "设计基础", "design-foundations", strings.Fields("DesignFoundation-01 DesignFoundation-02 DesignFoundation-03 DesignFoundation-04")},
	{"视觉与动效", "页面过渡", "page-transition", strings.Fields("PageTransition-01")},
	{"视觉与动效", "面板滑出揭示", "panel-reveal", strings.Fields("PanelReveal-01")},
	{"视觉与动效", "文本动效", "text-motion", strings.Fields("Motion-01")},
	{"视觉与动效", "双态变形图标", "morph-icon", strings.Fields("Icons-01")},
	{"视觉与动效", "视图对比", "compare", strings.Fields("Compare-01 Compare-02 Compare-03")},
	{"视觉与动效", "交互底纹", "backdrop", strings.Fields("Backdrop-01")},

	// 基础界面 · 操作与导航
	{"操作与导航", "按钮", "button", strings.Fields("Button-01 Button-02 Button-03 Button-04 Button-05 Button-06 Button-07 Button-08 Button-09 HoldButton-01 HoldButton-02 HoldButton-03 Button-10 Button-11 Button-12 UndoButton-01 UndoButton-02 PixelButton-01 SlideConfirm-01")},
	{"操作与导航", "链接", "link", strings.Fields("Link-01 Link-02 Link-03")},
	{"操作与导航", "液态操作组", "action-cluster", strings.Fields("ActionCluster-01 ActionCluster-02 ActionCluster-03")},
	{"操作与导航", "可撤销操作", "reversible-actions", strings.Fields("UndoButton-03")},
	{"操作与导航", "菜单", "menu", strings.Fields("Menu-01 Menu-02 Menu-03 Menu-04 Menu-05 Menu-06 Menu-07 Menu-08 Menu-09 Menu-10 Menu-11 Menu-12 ContextMenu-01 ActionMenu-01 ActionMenu-02")},
	{"操作与导航", "菜单栏", "menu-bar", strings.Fields("MenuBar-01 MenuBar-02 MenuBar-03 MenuBar-04")},
	{"操作与导航", "工具栏", "toolbar", strings.Fields("Toolbar-01 Toolbar-02 Toolbar-03 Toolbar-04")},
	{"操作与导航", "命令面板", "command-palette", strings.Fields("CommandPalette-01")},
	{"操作与导航", "搜索结果", "search-results", strings.Fields("SearchResults-01")},
	{"操作与导航", "面包屑", "breadcrumb", strings.Fields("Breadcrumb-01 Breadcrumb-02 Breadcrumb-03 Breadcrumb-04 Breadcrumb-05")},
	{"操作与导航", "标签页", "tabs", strings.Fields("Tabs-01 Tabs-02 Tabs-03 Tabs-04")},
	{"操作与导航", "侧边栏", "sidebar", strings.Fields("Sidebar-01 Sidebar-02 Sidebar-03 Sidebar-04 Sidebar-05 Sidebar-06 Sidebar-07 Sidebar-08 " + sidebarIconTreeCode)},
	{"操作与导航", "步骤条", "stepper", strings.Fields("Stepper-01 Stepper-02 Stepper-03 Stepper-04 Stepper-05 Stepper-06 Stepper-07")},
	{"操作与导航", "分页", "pagination", strings.Fields("Pagination-01 Pagination-02")},

	// 基础界面 · 输入与编辑
	{"输入与编辑", "输入框", "input", strings.Fields("Input-01 Input-02 Input-03 Input-04 Input-05 Input-06 Input-07 Input-08 Input-09 FloatInput-01 NumberInput-02 TagInput-01 TagInput-02 EditableText-01 EditableText-02 EnvEditor-01")},
	{"输入与编辑", "多行输入框", "text-area", strings.Fields("TextArea-01 TextArea-02")},
	{"输入与编辑", "组合输入框", "input-group", strings.Fields("InputGroup-01 InputGroup-02 InputGroup-03 InputGroup-04")},
	{"输入与编辑", "验证码输入", "code-input", strings.Fields("CodeInput-01")},
	{"输入与编辑", "数字输入", "number-input", strings.Fields("NumberInput-01")},
	{"输入与编辑", "快捷键", "shortcuts", strings.Fields("ShortcutKeys-01 ShortcutRecorder-01 ShortcutRecorder-02 ShortcutRecorder-03")},
	{"输入与编辑", "录音", "recorder", strings.Fields("Recorder-01 Recorder-02 Recorder-03")},
	{"输入与编辑", "文件拖放区", "file-dropzone", strings.Fields("Dropzone-01 Dropzone-02")},

	// 基础界面 · 选择与日期
	{"选择与日期", "复选框", "checkbox", strings.Fields("Checkbox-01 Checkbox-02 Checkbox-03 Checkbox-04 CheckboxGroup-01 CheckboxGroup-02")},
	{"选择与日期", "多选卡片", "checkbox-cards", strings.Fields("CheckboxCards-01 CheckboxCards-02 CheckboxCards-03")},
	{"选择与日期", "单选卡片", "radio-cards", strings.Fields("RadioCards-01 RadioCards-02 RadioCards-03 RadioCards-04 RadioCards-05 RadioCards-06")},
	{"选择与日期", "开关", "switch", strings.Fields("Switch-01 Switch-02 Switch-03 Switch-04 Switch-05 Switch-06 Switch-07")},
	{"选择与日期", "分段选择器", "segmented", strings.Fields("Segmented-01 Segmented-02 Segmented-03 Segmented-04 Segmented-05 Segmented-06 Segmented-07 Segmented-08")},
	{"选择与日期", "切换按钮组", "toggle-group", strings.Fields("ToggleGroup-01 ToggleGroup-02 ToggleGroup-03")},
	{"选择与日期", "选择器", "select", strings.Fields("Select-01 Select-02 Select-03 Select-04 Select-05 Select-06 Select-07 Select-08 Select-09 Select-10 Select-11 Select-12 Select-13")},
	{"选择与日期", "滑块", "slider", strings.Fields("Slider-01 Slider-02 Slider-03 Slider-04 Slider-05 Slider-06 Slider-07 Slider-08")},
	{"选择与日期", "图标选择器", "icon-picker", strings.Fields("IconPicker-01")},
	{"选择与日期", "颜色选择器", "color-picker", strings.Fields("ColorPicker-01")},
	{"选择与日期", "日历", "calendar", strings.Fields("Calendar-01 Calendar-02 Calendar-03")},
	{"选择与日期", "日期选择", "date-picker", strings.Fields("DatePicker-01 DatePicker-02 DatePicker-03 DatePicker-04 DatePicker-05 DatePicker-06 DatePicker-07 DatePicker-08")},
	{"选择与日期", "日期范围", "date-range-picker", strings.Fields("DateRangePicker-01 DateRangePicker-02 DateRangePicker-03")},
	{"选择与日期", "日期时间滚轮", "date-time-reels", strings.Fields("DateReel-01 DateReel-02 DateReel-03 DateReel-04")},

	// 基础界面 · 内容与集合
	{"内容与集合", "表格", "table", strings.Fields("Table-01 Table-02 Table-03 Table-04 TreeTable-01 TreeTable-02 TreeTable-03")},
	{"内容与集合", "列表与时间线", "lists-timelines", strings.Fields("List-01 List-02 List-03 List-04")},
	{"内容与集合", "拖拽排序列表", "reorderable-list", strings.Fields("ReorderList-01 ReorderList-02 ReorderList-03 ReorderList-04 ReorderList-05 ReorderList-06 ReorderList-07")},
	{"内容与集合", "任务清单", "task-checklist", strings.Fields("Checklist-01 Checklist-02")},
	{"内容与集合", "描述列表", "descriptions", strings.Fields("Descriptions-01 Descriptions-02 Descriptions-03 Descriptions-04 Descriptions-05 Descriptions-06 Descriptions-07 Descriptions-08 Descriptions-09 Statistic-01")},
	{"内容与集合", "条件筛选器", "condition-filter", strings.Fields("Filter-01 Filter-02 Filter-03")},
	{"内容与集合", "多选操作条", "selection-toolbar", strings.Fields("SelectionBar-01")},
	{"内容与集合", "标签", "tag", strings.Fields("Tag-01 Tag-02 Tag-03 Tag-04 Tag-05 Tag-06 Tag-07")},
	{"内容与集合", "徽标", "badge", strings.Fields("Badge-01 Badge-02 Badge-03 Badge-04 Badge-05 Badge-06")},
	{"内容与集合", "分隔线", "divider", strings.Fields("Divider-01 Divider-02 Divider-03 Divider-04 Divider-05 Divider-06")},
	{"内容与集合", "长文本折叠", "expandable-text", strings.Fields("ExpandableText-01 ExpandableText-02 ExpandableText-03")},
	{"内容与集合", "遮盖文本", "spoiler-text", strings.Fields("Spoiler-01 Spoiler-02 Spoiler-03")},
	{"内容与集合", "图片查看器", "image-viewer", strings.Fields("ImageViewer-01 ImageViewer-02")},

	// 基础界面 · 反馈与状态
	{"反馈与状态", "通知提醒", "notification", strings.Fields("Notification-01 Notification-02 Notification-03 Notification-04 Notification-05 Notification-06 Notification-07")},
	{"反馈与状态", "通知中心", "notification-center", strings.Fields("NotificationCenter-01")},
	{"反馈与状态", "状态指示器", "status-indicator", strings.Fields("StatusIndicator-01")},
	{"反馈与状态", "加载圈", "spinner", strings.Fields("Spinner-01")},
	{"反馈与状态", "进度环", "progress-ring", strings.Fields("ProgressRing-01")},
	{"反馈与状态", "滚动阅读进度", "scroll-progress", strings.Fields("ScrollProgress-01")},
	{"反馈与状态", "骨架屏", "skeleton", strings.Fields("Skeleton-01 Skeleton-02 Skeleton-03 Skeleton-04 Skeleton-05 Skeleton-06 Skeleton-07 Skeleton-08")},
	{"反馈与状态", "活动指示器", "activity-indicator", strings.Fields("ParticleOrb-01 ParticleRing-01")},
	{"反馈与状态", "服务状态条", "status-bar", strings.Fields("StatusBar-01")},
	{"反馈与状态", "用量条", "usage-meter", strings.Fields("UsageMeter-01 UsageMeter-02 UsageMeter-03 UsageMeter-04 UsageMeter-05 UsageMeter-06 CapacityBar-01 CapacityBar-02 CapacityBar-03 ReadingRow-01 ReadingRow-02 ReadingRow-03 ReadingRow-04 ReadingRow-05 ReadingRow-06 BarStrip-01")},
	{"反馈与状态", "计时器", "timer", strings.Fields("Timer-01 Timer-02 Timer-03 Timer-04 Timer-05 Timer-06 Timer-07")},
	{"反馈与状态", "相对时间", "relative-time", strings.Fields("RelativeTime-01 RelativeTime-02")},

	// 基础界面 · 布局、浮层与设置
	{"布局、浮层与设置", "对话框", "dialog", strings.Fields("Dialog-01 Dialog-02 Dialog-03 Dialog-04 Dialog-05 Dialog-06")},
	{"布局、浮层与设置", "抽屉", "drawer", strings.Fields("Drawer-01 Drawer-02")},
	{"布局、浮层与设置", "浮动面板", "floating-panel", strings.Fields("FloatingPanel-01 FloatingPanel-02 FloatingPanel-03")},
	{"布局、浮层与设置", "悬浮卡片", "hover-card", strings.Fields("HoverCard-01 HoverCard-02 HoverCard-03")},
	{"布局、浮层与设置", "帮助气泡", "help-tip", strings.Fields("HelpTip-01 HelpTip-02 HelpTip-03")},
	{"布局、浮层与设置", "可折叠面板", "collapsible-panels", strings.Fields("ExpandableCard-01 ExpandableCard-02 ExpandableCard-03 ExpandableCard-04 ExpandableCard-05 ExpandableCard-06 ExpandableCard-07 ExpandableCard-08")},
	{"布局、浮层与设置", "可调分栏", "resizable", strings.Fields("Split-01 Split-02 Split-03 Split-04 Split-05 Split-06")},
	{"布局、浮层与设置", "默认工作台布局", "workbench-layout", strings.Fields("ShellLayout-01 ShellLayout-02 ShellLayout-03")},
	{"布局、浮层与设置", "基础设置项", "settings-primitives", strings.Fields("Settings-01 Settings-02")},
	{"布局、浮层与设置", "外观设置", "appearance-settings", strings.Fields("Appearance-01 Appearance-02")},
	{"布局、浮层与设置", "设置开关", "setting-switch", strings.Fields("AutoSaveSwitch-01 SwitchRow-01 SwitchRow-02")},
	{"布局、浮层与设置", "快捷键设置", "keybindings-settings", strings.Fields("Keybindings-01")},

	// 专业与工程 · 数据可视化
	{"数据可视化", "折线图", "line-chart", strings.Fields("LineChart-01 LineChart-02 LineChart-03 LineChart-04 LineChart-05 LineChart-06")},
	{"数据可视化", "面积图", "area-chart", strings.Fields("AreaChart-01 AreaChart-02 AreaChart-03 AreaChart-04 AreaChart-05")},
	{"数据可视化", "柱状图", "bar-chart", strings.Fields("BarChart-01 BarChart-02 BarChart-03 BarChart-04 BarChart-05 BarChart-06 BarChart-07 BarChart-08 BarChart-09")},
	{"数据可视化", "饼环图", "pie-donut", strings.Fields("PieChart-01 PieChart-02 PieChart-03 PieChart-04")},
	{"数据可视化", "迷你趋势图", "sparkline", strings.Fields("Sparkline-01 Sparkline-02 Sparkline-03")},
	{"数据可视化", "环形仪表", "gauge", strings.Fields("Gauge-01 Gauge-02 Gauge-03 Gauge-04 Gauge-05")},
	{"数据可视化", "活动热力图", "activity-heatmap", strings.Fields("ActivityHeatmap-01 ActivityHeatmap-02 ActivityHeatmap-03 ActivityHeatmap-04 ActivityHeatmap-05 ActivityHeatmap-06")},
	{"数据可视化", "活动地形", "activity-terrain", strings.Fields("ActivityTerrain-01 ActivityTerrain-02 ActivityTerrain-03 ActivityTerrain-04")},

	// 专业与工程 · 阅读与开发
	{"阅读与开发", "文件树", "file-tree", strings.Fields("FileTree-01 FileTree-02 FileTree-03 FileTree-04 FileTree-05 FileTree-06 FileTree-07 FileTree-08 FileTree-09 FileTree-10")},
	{"阅读与开发", "路径选择器", "path-picker", strings.Fields("PathPicker-01 PathPicker-02")},
	{"阅读与开发", "文章目录", "table-of-contents", strings.Fields("TableOfContents-01")},
	{"阅读与开发", "Markdown 阅读器", "markdown-reader", strings.Fields("MarkdownReader-01 MarkdownReader-02 MarkdownReader-03 MarkdownReader-04 MarkdownReader-05 MarkdownReader-06 MarkdownReader-07 MarkdownReader-08 MarkdownReader-09 MarkdownReader-10 MarkdownReader-11 MarkdownReader-12 MarkdownReader-13 MarkdownReader-14")},
	{"阅读与开发", "Markdown 编辑器", "markdown-editor", strings.Fields("MarkdownEditor-01 MarkdownEditor-02")},
	{"阅读与开发", "代码展示", "code-display", strings.Fields("CodeBlock-01 CodeBlock-02 CodeBlock-03 CodeBlock-04 CodeBlock-05 CodeBlock-06 CodeBlock-07 CodeBlock-08 CodeBlock-09 CodeBlock-10 CodeBlock-11")},
	{"阅读与开发", "代码编辑器", "code-editor", strings.Fields("CodeEditor-01 CodeEditor-02 CodeEditor-03 CodeEditor-04 CodeEditor-05 CodeEditor-06 CodeEditor-07 CodeEditor-08 CodeEditor-09 CodeEditor-10 CodeEditor-11 CodeEditor-12 CodeEditor-13")},
	{"阅读与开发", "差异对比", "diff-viewer", strings.Fields("DiffViewer-01 DiffViewer-02 DiffViewer-03 DiffViewer-04 DiffViewer-05 DiffViewer-06 DiffViewer-07 DiffViewer-08 DiffViewer-09 DiffViewer-10 DiffViewer-11 DiffViewer-12 DiffViewer-13 DiffViewer-14 DiffViewer-15 DiffViewer-16")},
	{"阅读与开发", "正文差异", "text-diff", strings.Fields("TextDiff-01 TextDiff-02 TextDiff-03 TextDiff-04 TextDiff-05 TextDiff-06")},
	{"阅读与开发", "文本批注", "text-annotation", strings.Fields("Annotation-01 Annotation-02 Annotation-03 Annotation-04 Annotation-05 Annotation-06")},
	{"阅读与开发", "变更统计", "change-statistics", strings.Fields("DiffStats-01 DiffStats-02 DiffStats-03")},

	// AI 工作台 · AI 对话与执行
	{"AI 对话与执行", "AI 输入框", "composer", strings.Fields("Composer-01 Composer-02 Composer-03 Composer-04 Composer-05 Composer-06 Composer-07 Composer-08 Composer-09")},
	{"AI 对话与执行", "发送按钮", "send-button", strings.Fields("SendButton-01")},
	{"AI 对话与执行", "模型选择器", "model-selector", strings.Fields("ModelPicker-01 ModelPicker-02 ModelPicker-03")},
	{"AI 对话与执行", "消息气泡", "speech-bubbles", strings.Fields("SpeechBubble-01 SpeechBubble-02 SpeechBubble-03 SpeechBubble-04 SpeechBubble-05 SpeechBubble-06")},
	{"AI 对话与执行", "流式回复", "streaming-replies", strings.Fields("MarkdownReader-15 MarkdownReader-16 MarkdownReader-17 MarkdownReader-18")},
	{"AI 对话与执行", "Turn 与章节", "message-navigation", strings.Fields("MessageNav-01 MessageNav-02")},
	{"AI 对话与执行", "AI 行内编辑", "ai-inline-edit", strings.Fields("InlineEdit-01 InlineEdit-02 InlineEdit-03 InlineEdit-04 InlineEdit-05 InlineEdit-06")},
	{"AI 对话与执行", "工具调用", "tool-calls", strings.Fields("ToolCall-01 ToolCall-02 ToolCall-03 ToolCall-04 ToolCall-05 ToolCall-06 ToolCall-07 ToolCall-08 Approval-01 Approval-02 Approval-03 Approval-04")},
	{"AI 对话与执行", "计划审阅", "plan-review", strings.Fields("PlanReview-01")},
	{"AI 对话与执行", "状态栏入口", "status-entry", strings.Fields("StatusEntry-01")},
	{"AI 对话与执行", "工作状态", "working-state", strings.Fields("Working-01 Working-02 Working-03 Working-04 Working-05 Working-06 Working-07 Working-08 Working-09 Working-10 Working-11")},
	{"AI 对话与执行", "Turn 变更", "turn-changes", strings.Fields("TurnChanges-01")},

	// AI 工作台 · AI 协同与编排
	{"AI 协同与编排", "项目与会话导航", "projects-sessions", strings.Fields("Sidebar-10 Session-03 Sidebar-11 WorkspaceTree-01 WorkspaceTree-02")},
	{"AI 协同与编排", "会话状态", "session-status", strings.Fields("Session-01 Session-02")},
	{"AI 协同与编排", "会话动作菜单", "session-action-menu", strings.Fields("ActionMenu-03 WorktreeActionMenu-01")},
	{"AI 协同与编排", "会话面板", "session-info-panel", strings.Fields("ThreadPanel-01 ThreadPanel-02 ChangesPanel-01 ThreadPanel-03 FilePanel-01 ThreadPanel-04")},
	{"AI 协同与编排", "派工卡片", "task-cards", strings.Fields("TaskCard-01 TaskCard-02")},
	{"AI 协同与编排", "后台进程", "task-monitor", strings.Fields("TaskMonitor-01")},

	// AI 工作台 · AI 观测与装配
	{"AI 观测与装配", "上下文", "context", strings.Fields("ContextMeter-01 ContextMeter-02 ContextMeter-03")},
	{"AI 观测与装配", "额度池", "quota-pool", strings.Fields("QuotaPool-01 QuotaPool-02 QuotaPool-03 QuotaPool-04")},
	{"AI 观测与装配", "机器视图", "machine-view", strings.Fields("MachineView-01")},
}

func organizedNavigationModules() map[string][]string {
	result := make(map[string][]string)
	for _, module := range catalogModules {
		result[module.group] = append(result[module.group], module.name)
	}
	return result
}

func organizeCatalog(registrations []*CatalogEntry) []CatalogEntry {
	return organizeCatalogWith(registrations, catalogModules)
}

func organizeCatalogWith(registrations []*CatalogEntry, modules []catalogModule) []CatalogEntry {
	// Keep large value copies out of each call site in the catalog initializer.
	// Release the temporary pointers once the entries are contiguous.
	raw := make([]CatalogEntry, len(registrations))
	byCode := make(map[string]int, len(raw))
	for i, entry := range registrations {
		raw[i] = *entry
		registrations[i] = nil
		if _, duplicate := byCode[entry.Code]; duplicate {
			panic("duplicate catalog registration: " + entry.Code)
		}
		byCode[entry.Code] = i
	}
	activeGroups := browserGroups[:len(browserGroups)-1]
	lastGroup := -1
	entries := make([]CatalogEntry, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, module := range modules {
		groupIdx := stringIndex(activeGroups, module.group)
		if groupIdx < 0 {
			panic("unlisted catalog module group: " + module.group)
		}
		if groupIdx < lastGroup {
			panic("catalog module group out of browserGroups order: " + module.group)
		}
		lastGroup = groupIdx
		for position, code := range module.codes {
			i, exists := byCode[code]
			if !exists || seen[code] {
				panic("missing or repeated catalog position: " + code)
			}
			seen[code] = true
			entry := raw[i]
			entry.slot = len(entries)
			entry.NavigationGroup, entry.NavigationModule = module.group, module.name
			entry.NavigationOrder = position + 1
			entries = append(entries, entry)
		}
	}
	for _, entry := range raw {
		if !seen[entry.Code] {
			panic(fmt.Sprintf("catalog form %s needs an intentional position", entry.Code))
		}
	}
	return entries
}
