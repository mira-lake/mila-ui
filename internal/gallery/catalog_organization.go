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

var catalogModules = []catalogModule{
	{"视觉标准", "设计基础", "design-foundations", strings.Fields("DesignFoundation-01 DesignFoundation-02 DesignFoundation-03 DesignFoundation-04")},
	{"基础控件", "按钮", "button", strings.Fields("Button-01 Button-02 Button-03 Button-04 Button-05 Button-06 Button-07 Button-08 Button-09 Button-10 Button-11 Button-12 Button-13 Button-14 Button-15 Button-16 Button-17 Button-18 Button-19")},
	{"基础控件", "链接", "link", strings.Fields("Link-01 Link-02 Link-03")},
	{"基础控件", "菜单", "menu", strings.Fields("Menu-01 Menu-02 Menu-03 Menu-04 Menu-05 Menu-06 Menu-07 Menu-08 Menu-09 Menu-10 Menu-11 Menu-12 ContextMenu-01 ActionMenu-01 ActionMenu-02")},
	{"基础控件", "菜单栏", "menu-bar", strings.Fields("MenuBar-01 MenuBar-02 MenuBar-03 MenuBar-04")},
	{"基础控件", "工具栏", "toolbar", strings.Fields("Toolbar-01 Toolbar-02 Toolbar-03 Toolbar-04")},
	{"基础控件", "命令面板", "command-palette", strings.Fields("CommandPalette-01")},
	{"基础控件", "搜索结果", "search-results", strings.Fields("SearchResults-01")},
	{"基础控件", "输入框", "input", strings.Fields("Input-01 Input-02 Input-03 Input-04 Input-05 Input-06 Input-07 Input-08 Input-09 Input-10 TagInput-01 TagInput-02 EditableText-01 EditableText-02 EnvEditor-01")},
	{"基础控件", "多行输入框", "text-area", strings.Fields("TextArea-01 TextArea-02")},
	{"基础控件", "组合输入框", "input-group", strings.Fields("InputGroup-01 InputGroup-02 InputGroup-03 InputGroup-04")},
	{"基础控件", "验证码输入", "code-input", strings.Fields("CodeInput-01")},
	{"基础控件", "数字输入", "number-input", strings.Fields("NumberInput-01")},
	{"基础控件", "快捷键", "shortcuts", strings.Fields("ShortcutKeys-01 ShortcutRecorder-01 ShortcutRecorder-02 ShortcutRecorder-03")},
	{"基础控件", "录音", "recorder", strings.Fields("Recorder-01 Recorder-02 Recorder-03")},
	{"基础控件", "文件投放区", "file-dropzone", strings.Fields("FileDropzone-01 FileDropzone-02")},
	{"基础控件", "复选框", "checkbox", strings.Fields("Checkbox-01 Checkbox-02 Checkbox-03 Checkbox-04 CheckboxGroup-01 CheckboxGroup-02")},
	{"基础控件", "多选卡片", "checkbox-cards", strings.Fields("CheckboxCards-01 CheckboxCards-02 CheckboxCards-03")},
	{"基础控件", "单选卡片", "radio-cards", strings.Fields("RadioCards-01 RadioCards-02 RadioCards-03 RadioCards-04 RadioCards-05 RadioCards-06")},
	{"基础控件", "开关", "switch", strings.Fields("Switch-01 Switch-02 Switch-03 Switch-04 Switch-05 Switch-06 Switch-07")},
	{"基础控件", "分段选择器", "segmented", strings.Fields("Segmented-01 Segmented-02 Segmented-03 Segmented-04 Segmented-05 Segmented-06 Segmented-07")},
	{"基础控件", "切换按钮组", "toggle-group", strings.Fields("ToggleGroup-01 ToggleGroup-02 ToggleGroup-03")},
	{"基础控件", "选择器", "select", strings.Fields("Select-01 Select-02 Select-03 Select-04 Select-05 Select-06 Select-07 Select-08 Select-09 Select-10 Select-11 Select-12 Select-13")},
	{"基础控件", "条件筛选器", "condition-filter", strings.Fields("Filter-01 Filter-02 Filter-03")},
	{"基础控件", "图标选择器", "icon-picker", strings.Fields("IconPicker-01")},
	{"基础控件", "颜色选择器", "color-picker", strings.Fields("ColorPicker-01")},
	{"基础控件", "滑块", "slider", strings.Fields("Slider-01 Slider-02 Slider-03 Slider-04 Slider-05 Slider-06 Slider-07 Slider-08")},
	{"基础控件", "面包屑", "breadcrumb", strings.Fields("Breadcrumb-01 Breadcrumb-02 Breadcrumb-03 Breadcrumb-04 Breadcrumb-05")},
	{"基础控件", "标签页", "tabs", strings.Fields("Tabs-01 Tabs-02 Tabs-03 Tabs-04 Tabs-05 Tabs-06 Tabs-07 Tabs-08")},
	{"基础控件", "侧边栏", "sidebar", strings.Fields("Sidebar-01 Sidebar-02 Sidebar-03 Sidebar-04 Sidebar-05 Sidebar-06 Sidebar-07 Sidebar-08 " + sidebarIconTreeCode)},
	{"基础控件", "步骤条", "stepper", strings.Fields("Stepper-01 Stepper-02 Stepper-03 Stepper-04 Stepper-05 Stepper-06 Stepper-07")},
	{"基础控件", "页面过渡", "page-transition", strings.Fields("PageTransition-01")},
	{"基础控件", "视图对比", "compare", strings.Fields("Compare-01 Compare-02 Compare-03")},
	{"基础控件", "面板滑出揭示", "panel-reveal", strings.Fields("PanelReveal-01")},
	{"基础控件", "文本动效", "text-motion", strings.Fields("TextMotion-01")},
	{"基础控件", "双态变形图标", "morph-icon", strings.Fields("MorphIcon-01")},
	{"基础控件", "液态动作簇", "action-cluster", strings.Fields("ActionCluster-01 ActionCluster-02 ActionCluster-03")},
	{"基础控件", "任务清单", "task-checklist", strings.Fields("TaskChecklist-01 TaskChecklist-02")},
	{"基础控件", "列表与时间线", "lists-timelines", strings.Fields("List-01 List-02 List-03 Timeline-01")},
	{"基础控件", "拖拽排序列表", "reorderable-list", strings.Fields("ReorderableList-01 ReorderableList-02 ReorderableList-03 ReorderableList-04 ReorderableList-05")},
	{"基础控件", "表格", "table", strings.Fields("Table-01 Table-02 Table-03 TreeTable-01 TreeTable-02 TreeTable-03")},
	{"基础控件", "多选操作条", "selection-toolbar", strings.Fields("SelectionToolbar-01")},
	{"基础控件", "分页", "pagination", strings.Fields("Pagination-01 Pagination-02")},
	{"基础控件", "分隔线", "divider", strings.Fields("Divider-01 Divider-02 Divider-03 Divider-04 Divider-05 Divider-06")},
	{"基础控件", "描述列表", "descriptions", strings.Fields("Descriptions-01 Descriptions-02 Descriptions-03 Descriptions-04 Descriptions-05 Descriptions-06 Descriptions-07 Descriptions-08 Descriptions-09")},
	{"基础控件", "标签", "tag", strings.Fields("Tag-01 Tag-02 Tag-03 Tag-04 Tag-05 Tag-06 Tag-07")},
	{"基础控件", "徽标", "badge", strings.Fields("Badge-01 Badge-02 Badge-03 Badge-04 Badge-05 Badge-06")},
	{"基础控件", "用量条", "usage-meter", strings.Fields("UsageMeter-01 UsageMeter-02 UsageMeter-03 UsageMeter-04 UsageMeter-05 UsageMeter-06 CapacityBar-01 CapacityBar-02 ReadingRow-01 ReadingRow-02 ReadingRow-03 ReadingRow-04")},
	{"基础控件", "计时器", "timer", strings.Fields("Timer-01 Timer-02 Timer-03 Timer-04 Timer-05 Timer-06 Timer-07")},
	{"基础控件", "相对时间", "relative-time", strings.Fields("RelativeTime-01 RelativeTime-02")},
	{"基础控件", "状态指示器", "status-indicator", strings.Fields("StatusIndicator-01")},
	{"基础控件", "加载圈", "spinner", strings.Fields("Spinner-01")},
	{"基础控件", "进度环", "progress-ring", strings.Fields("ProgressRing-01")},
	{"基础控件", "滚动阅读进度", "scroll-progress", strings.Fields("ScrollProgress-01")},
	{"基础控件", "骨架屏", "skeleton", strings.Fields("Skeleton-01 Skeleton-02 Skeleton-03 Skeleton-04 Skeleton-05 Skeleton-06 Skeleton-07 Skeleton-08")},
	{"基础控件", "通知提醒", "notification", strings.Fields("Notification-01 Notification-02 Notification-03 Notification-04 Notification-05 Notification-06 Notification-07")},
	{"基础控件", "通知中心", "notification-center", strings.Fields("NotificationCenter-01")},
	{"基础控件", "长文本折叠", "expandable-text", strings.Fields("ExpandableText-01 ExpandableText-02 ExpandableText-03")},
	{"基础控件", "遮盖文本", "spoiler-text", strings.Fields("Spoiler-01 Spoiler-02 Spoiler-03")},
	{"基础控件", "抽屉", "drawer", strings.Fields("Drawer-01 Drawer-02")},
	{"基础控件", "对话框", "dialog", strings.Fields("Dialog-01 Dialog-02 Dialog-03 Dialog-04 Dialog-05 Dialog-06")},
	{"基础控件", "浮动面板", "floating-panel", strings.Fields("FloatingPanel-01 FloatingPanel-02 FloatingPanel-03")},
	{"基础控件", "悬浮卡片", "hover-card", strings.Fields("HoverCard-01 HoverCard-02 HoverCard-03")},
	{"基础控件", "帮助气泡", "help-tip", strings.Fields("HelpTip-01 HelpTip-02 HelpTip-03")},
	{"基础控件", "图片查看器", "image-viewer", strings.Fields("ImageViewer-01 ImageViewer-02")},
	{"基础控件", "可折叠面板", "collapsible-panels", strings.Fields("ExpandableCard-01 ExpandableCard-02 ExpandableCard-03 ExpandableCard-04 ExpandableCard-05 ExpandableCard-06 ExpandableCard-07 ExpandableCard-08")},
	{"基础控件", "可调分栏", "resizable", strings.Fields("Resizable-01 Resizable-02 Resizable-03 Resizable-04 Resizable-05 Resizable-06")},
	{"基础控件", "设置原语", "settings-primitives", strings.Fields("Settings-01 Settings-02 Settings-03")},
	{"专业组件", "文件树", "file-tree", strings.Fields("FileTree-01 FileTree-02 FileTree-03 FileTree-04 FileTree-05 FileTree-06 FileTree-07 FileTree-08 FileTree-09 FileTree-10")},
	{"专业组件", "路径选择器", "path-picker", strings.Fields("PathPicker-01 PathPicker-02")},
	{"专业组件", "文章目录", "table-of-contents", strings.Fields("TableOfContents-01")},
	{"专业组件", "Markdown 阅读器", "markdown-reader", strings.Fields("MarkdownReader-01 MarkdownReader-02 MarkdownReader-03 MarkdownReader-04 MarkdownReader-05 MarkdownReader-06 MarkdownReader-07 MarkdownReader-08 MarkdownReader-09 MarkdownReader-10 MarkdownReader-11 MarkdownReader-12 MarkdownReader-13 MarkdownReader-14")},
	{"专业组件", "代码展示", "code-display", strings.Fields("CodeBlock-01 CodeBlock-02 CodeBlock-03 CodeBlock-04 CodeBlock-05 CodeBlock-06 CodeBlock-07 CodeBlock-08 CodeBlock-09 CodeBlock-10 CodeBlock-11")},
	{"专业组件", "代码编辑器", "code-editor", strings.Fields("CodeEditor-01 CodeEditor-02 CodeEditor-03 CodeEditor-04 CodeEditor-05 CodeEditor-06 CodeEditor-07 CodeEditor-08 CodeEditor-09 CodeEditor-10 CodeEditor-11 CodeEditor-12 CodeEditor-13")},
	{"专业组件", "差异对比", "diff-viewer", strings.Fields("DiffViewer-01 DiffViewer-02 DiffViewer-03 DiffViewer-04 DiffViewer-05 DiffViewer-06 DiffViewer-07 DiffViewer-08 DiffViewer-09 DiffViewer-10 DiffViewer-11 DiffViewer-12 DiffViewer-13 DiffViewer-14 DiffViewer-15 DiffViewer-16")},
	{"专业组件", "正文差异", "text-diff", strings.Fields("TextDiff-01 TextDiff-02 TextDiff-03 TextDiff-04 TextDiff-05 TextDiff-06")},
	{"专业组件", "文本批注", "text-annotation", strings.Fields("TextAnnotation-01 TextAnnotation-02 TextAnnotation-03 TextAnnotation-04 TextAnnotation-05 TextAnnotation-06")},
	{"专业组件", "变更统计", "change-statistics", strings.Fields("DiffStats-01 DiffStats-02 DiffStats-03")},
	{"专业组件", "日历", "calendar", strings.Fields("Calendar-01 Calendar-02 Calendar-03")},
	{"专业组件", "日期选择", "date-picker", strings.Fields("DatePicker-01 DatePicker-02 DatePicker-03 DatePicker-04 DatePicker-05 DatePicker-06 DatePicker-07 DatePicker-08")},
	{"专业组件", "日期范围", "date-range-picker", strings.Fields("DateRangePicker-01 DateRangePicker-02 DateRangePicker-03")},
	{"专业组件", "日期时间滚轮", "date-time-reels", strings.Fields("DateReel-01 DateReel-02 DateReel-03 DateReel-04")},
	{"专业组件", "折线图", "line-chart", strings.Fields("LineChart-01 LineChart-02 LineChart-03 LineChart-04 LineChart-05 LineChart-06")},
	{"专业组件", "面积图", "area-chart", strings.Fields("AreaChart-01 AreaChart-02 AreaChart-03 AreaChart-04 AreaChart-05")},
	{"专业组件", "柱状图", "bar-chart", strings.Fields("BarChart-01 BarChart-02 BarChart-03 BarChart-04 BarChart-05 BarChart-06 BarChart-07 BarChart-08 BarChart-09")},
	{"专业组件", "饼环图", "pie-donut", strings.Fields("PieChart-01 PieChart-02 PieChart-03 PieChart-04")},
	{"专业组件", "迷你趋势图", "sparkline", strings.Fields("Sparkline-01 Sparkline-02 Sparkline-03")},
	{"专业组件", "环形仪表", "gauge", strings.Fields("Gauge-01 Gauge-02 Gauge-03 Gauge-04 Gauge-05")},
	{"专业组件", "活动热力图", "activity-heatmap", strings.Fields("ActivityHeatmap-01 ActivityHeatmap-02 ActivityHeatmap-03 ActivityHeatmap-04 ActivityHeatmap-05 ActivityHeatmap-06")},
	{"专业组件", "活动地形", "activity-terrain", strings.Fields("ActivityTerrain-01 ActivityTerrain-02 ActivityTerrain-03 ActivityTerrain-04")},
	{"专业组件", "活动指示器", "activity-indicator", strings.Fields("ActivityIndicator-01 ActivityIndicator-02")},
	{"专业组件", "服务状态条", "status-bar", strings.Fields("StatusBar-01")},
	{"工作台与场景", "默认工作台布局", "workbench-layout", strings.Fields("ShellLayout-01")},
	{"工作台与场景", "会话动作菜单", "session-action-menu", strings.Fields("SessionMenu-01 WorktreeMenu-01")},
	{"工作台与场景", "会话信息面板", "session-info-panel", strings.Fields("ThreadInfo-01")},
	{"工作台与场景", "外观设置", "appearance-settings", strings.Fields("AppearanceCards-01")},
	{"工作台与场景", "设置开关", "setting-switch", strings.Fields("SettingSwitch-01 SettingSwitch-02 SettingSwitch-03")},
	{"工作台与场景", "快捷键设置", "keybindings-settings", strings.Fields("Keybindings-01")},
	{"工作台与场景", "可撤销操作", "reversible-actions", strings.Fields("ReversibleAction-01")},
	{"AI 组件", "项目与会话导航", "projects-sessions", strings.Fields("ProjectNavigation-01 ProjectNavigation-02 ProjectNavigation-03 ProjectNavigation-04 ProjectNavigation-05")},
	{"AI 组件", "会话状态", "session-status", strings.Fields("SessionStatus-01 SessionStatus-02")},
	{"AI 组件", "工具调用", "tool-calls", strings.Fields("ToolCall-01 ToolCall-02 ToolCall-03 ToolCall-04 ToolCall-05 ToolCall-06 ToolCall-07")},
	{"AI 组件", "AI 任务清单", "ai-todo", strings.Fields("TodoList-01")},
	{"AI 组件", "后台任务", "task-monitor", strings.Fields("TaskMonitor-01")},
	{"AI 组件", "派工卡片", "task-cards", strings.Fields("TaskCard-01 TaskCard-02")},
	{"AI 组件", "消息气泡", "speech-bubbles", strings.Fields("SpeechBubble-01 SpeechBubble-02 SpeechBubble-03 SpeechBubble-04 SpeechBubble-05")},
	{"AI 组件", "轮次与章节", "message-navigation", strings.Fields("MessageNavigation-01 MessageNavigation-02")},
	{"AI 组件", "流式回复", "streaming-replies", strings.Fields("MarkdownStream-01 MarkdownStream-02 MarkdownStream-03 MarkdownStream-04")},
	{"AI 组件", "发送按钮", "send-button", strings.Fields("SendButton-01")},
	{"AI 组件", "AI 行内编辑", "ai-inline-edit", strings.Fields("AIInlineEdit-01 AIInlineEdit-02 AIInlineEdit-03 AIInlineEdit-04 AIInlineEdit-05 AIInlineEdit-06")},
	{"AI 组件", "工作状态", "working-state", strings.Fields("Working-01 Working-02 Working-03 Working-04 Working-05 Working-06 Working-07 Working-08 Working-09 Working-10 Working-11 Working-12")},
	{"AI 组件", "回合变更", "turn-changes", strings.Fields("TurnChanges-01")},
	{"AI 组件", "上下文", "context", strings.Fields("Context-01 Context-02 Context-03")},
	{"AI 组件", "AI 输入框", "composer", strings.Fields("Composer-01 Composer-02 Composer-03 Composer-04 Composer-05 Composer-06 Composer-07 Composer-08")},
	{"AI 组件", "模型选择器", "model-selector", strings.Fields("ModelSelector-01 ModelSelector-02 ModelSelector-03")},
	{"AI 组件", "订阅水池", "quota-pool", strings.Fields("QuotaPool-01 QuotaPool-02 QuotaPool-03 QuotaPool-04")},
	{"AI 组件", "机器视图", "machine-view", strings.Fields("MachineView-01")},
}

func organizedNavigationModules() map[string][]string {
	result := make(map[string][]string)
	for _, module := range catalogModules {
		result[module.group] = append(result[module.group], module.name)
	}
	return result
}

func organizeCatalog(entries []CatalogEntry) []CatalogEntry {
	byCode := make(map[string]int, len(entries))
	for i, entry := range entries {
		if _, duplicate := byCode[entry.Code]; duplicate {
			panic("duplicate catalog registration: " + entry.Code)
		}
		byCode[entry.Code] = i
	}
	seen := make(map[string]bool, len(entries))
	for _, module := range catalogModules {
		for position, code := range module.codes {
			i, exists := byCode[code]
			if !exists || seen[code] {
				panic("missing or repeated catalog position: " + code)
			}
			seen[code] = true
			entries[i].NavigationGroup, entries[i].NavigationModule = module.group, module.name
			entries[i].NavigationOrder = position + 1
		}
	}
	for _, entry := range entries {
		if !seen[entry.Code] {
			panic(fmt.Sprintf("catalog form %s needs an intentional position", entry.Code))
		}
	}
	return entries
}
