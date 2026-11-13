package gallery

import "github.com/egoist/mygo/ui"

// catalogEntries is the sole registration source. IDs and legacy indices are explicit;
// physical row order never determines navigation, documentation, measure or rendering.
var catalogEntries = []CatalogEntry{
	catalogIdentity("WorkingState-01", "Working State Definitions", workingStateCatalogEntry()),
	{ID: "foundation", Index: 0, Code: "DesignFoundation-01", EnglishName: "Design Foundations", Name: "设计基础", ShortName: "设计基础", NavigationGroup: "视觉标准", NavigationModule: "设计基础", Category: "基础与动作", Purpose: "统一配色、文字、间距与控件尺度。", Doc: "docs/foundation.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.foundation(c) }, sections: func(s *State) []documentSection { return s.designFoundationSections() }},
	{Legacy: true, ID: "buttons-actions", Index: 1, Code: "Legacy-002", EnglishName: "Buttons and Action Groups", Name: "按钮与动作组", ShortName: "按钮与动作组", Category: "基础与动作", Purpose: "用不同分量表达主要、普通和危险动作。", Doc: "docs/buttons.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.buttons(c) }},
	{Legacy: true, ID: "text-body", Index: 2, Code: "Legacy-003", EnglishName: "Text and Body Copy", Name: "文本与正文", ShortName: "文本与正文", Category: "输入与选择", Purpose: "编辑短文本或多行正文，保留当前草稿。", Doc: "docs/fields.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.fields(c, d.ContentWidth < 640) }},
	{Legacy: true, ID: "numbers-secrets", Index: 3, Code: "Legacy-004", EnglishName: "Numbers and Write-only Secrets", Name: "数字与只写密钥", ShortName: "数字与只写密钥", Category: "输入与选择", Purpose: "明确数值单位，保护只写密钥的编辑边界。", Doc: "docs/fields.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.fields(c, d.ContentWidth < 640) }},
	{Legacy: true, ID: "choices-save", Index: 4, Code: "Legacy-005", EnglishName: "Choices and Save Feedback", Name: "选择与保存", ShortName: "选择与保存", Category: "输入与选择", Purpose: "用原生选择控件表达选项与保存反馈。", Doc: "docs/fields.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.fields(c, d.ContentWidth < 640) }},
	{Legacy: true, ID: "search-select", Index: 5, Code: "Legacy-006", EnglishName: "Search Select", Name: "搜索选择", ShortName: "搜索选择", Category: "输入与选择", Purpose: "搜索候选，再明确选择一个对象。", Doc: "docs/navigation.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.navigation(c) }},
	{Legacy: true, ID: "segments-filters", Index: 6, Code: "Legacy-007", EnglishName: "Segments and Filters", Name: "分段与过滤", ShortName: "分段与过滤", Category: "输入与选择", Purpose: "在单选分段与独立过滤条件之间做选择。", Doc: "docs/navigation.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.navigation(c) }},
	{Legacy: true, ID: "tabs", Index: 7, Code: "Legacy-008", EnglishName: "Tabs", Name: "页签导航", ShortName: "页签导航", Category: "导航与组织", Purpose: "切换同层内容，保留各页签的本地状态。", Doc: "docs/navigation.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.navigation(c) }},
	{Legacy: true, ID: "menus", Index: 8, Code: "Legacy-009", EnglishName: "Menus and Submenus", Name: "菜单与子菜单", ShortName: "菜单与子菜单", Category: "导航与组织", Purpose: "展开属于当前对象的动作和子菜单。", Doc: "docs/navigation.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.navigation(c) }},
	{Legacy: true, ID: "tooltips-popovers", Index: 9, Code: "Legacy-010", EnglishName: "Tooltips and Popovers", Name: "提示与交互浮层", ShortName: "提示与交互浮层", Category: "布局与容器", Purpose: "让短帮助和可操作浮层各司其职。", Doc: "docs/panels.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.overlays(c) }},
	{Legacy: true, ID: "dialogs-drawers", Index: 10, Code: "Legacy-011", EnglishName: "Dialogs and Drawers", Name: "弹窗与侧抽屉", ShortName: "弹窗与侧抽屉", Category: "布局与容器", Purpose: "在原界面上打开对话框或侧边抽屉。", Doc: "docs/panels.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.overlays(c) }},
	{Legacy: true, ID: "disclosure-panels", Index: 11, Code: "Legacy-012", EnglishName: "Disclosure and Panel Headers", Name: "独立披露与面板头部", ShortName: "独立披露与面板头部", Category: "布局与容器", Purpose: "按需披露内容，保持清楚的面板层级。", Doc: "docs/panels.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.overlays(c) }},
	{Legacy: true, ID: "split-panes", Index: 12, Code: "Legacy-013", EnglishName: "Split Panes", Name: "分栏与恢复", ShortName: "分栏与恢复", Category: "布局与容器", Purpose: "调整相邻区域，展开后仍能恢复比例。", Doc: "docs/split.md", Measure: MeasureWide, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.splits(c) }},
	{Legacy: true, ID: "lists-query", Index: 13, Code: "Legacy-014", EnglishName: "Lists and Query Pagination", Name: "列表与查询分页", ShortName: "列表与查询分页", Category: "导航与组织", Purpose: "查询列表，并在真实页数边界内翻页。", Doc: "docs/collections.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.collections(c) }},
	{Legacy: true, ID: "data-tables", Index: 14, Code: "Legacy-015", EnglishName: "Data Tables", Name: "数据表与完整字段", ShortName: "数据表与完整字段", Category: "数据展示", Purpose: "比较行列数据，窄屏仍可查看完整字段。", Doc: "docs/collections.md", Measure: MeasureWide, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.collections(c) }},
	{Legacy: true, ID: "file-tree-rows", Index: 15, Code: "Legacy-016", EnglishName: "Trees and File Rows", Name: "层级树与文件行", ShortName: "层级树与文件行", Category: "导航与组织", Purpose: "展开层级关系，定位文件和子节点。", Doc: "docs/collections.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.fileTree(c) }},
	{Legacy: true, ID: "badges-keys", Index: 16, Code: "Legacy-017", EnglishName: "Badges and Key Bindings", Name: "徽标与绑定键", ShortName: "徽标与绑定键", Category: "反馈与状态", Purpose: "同时读懂状态和当前绑定的快捷键。", Doc: "docs/status.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.status(c) }},
	{Legacy: true, ID: "meters-progress", Index: 17, Code: "Legacy-018", EnglishName: "Meters and Progress", Name: "度量组成与进度", ShortName: "度量组成与进度", Category: "数据展示", Purpose: "表达进度、容量与各部分的真实组成。", Doc: "docs/status.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.status(c) }},
	{Legacy: true, ID: "working-metrics", Index: 18, Code: "Legacy-019", EnglishName: "Running State and Turn Usage", Name: "Working与原轮结算", ShortName: "执行中与轮次用量", Category: "Mila 专用组合", Purpose: "将执行中信息与原轮次的用量对应起来。", Doc: "docs/working-metrics.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.workingMetrics(c); s.status(c); s.sessionStatistics(c) }},
	{Legacy: true, ID: "collection-feedback", Index: 19, Code: "Legacy-020", EnglishName: "Collection Feedback", Name: "加载空错与局部反馈", ShortName: "加载空错与局部反馈", Category: "反馈与状态", Purpose: "区分加载、空结果、错误与局部反馈。", Doc: "docs/status.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.status(c) }},
	{Legacy: true, ID: "markdown-source", Index: 20, Code: "Legacy-021", EnglishName: "Markdown and Source Reading", Name: "Markdown与源码阅读", ShortName: "Markdown与源码阅读", Category: "阅读与媒体", Purpose: "在渲染正文和原始 Markdown 之间切换。", Doc: "docs/reading.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.reading(c) }},
	{Legacy: true, ID: "code-copy", Index: 21, Code: "Legacy-022", EnglishName: "Code and Copy Actions", Name: "代码与独立复制", ShortName: "代码与独立复制", Category: "阅读与媒体", Purpose: "阅读代码，并明确选择需要复制的内容。", Doc: "docs/reading.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.reading(c) }},
	{Legacy: true, ID: "json-raw", Index: 22, Code: "Legacy-023", EnglishName: "JSON and Exact Source", Name: "JSON与精确原文", ShortName: "JSON与精确原文", Category: "阅读与媒体", Purpose: "保留 JSON 数值与原始文本的准确表达。", Doc: "docs/reading.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.reading(c) }},
	{Legacy: true, ID: "content-availability", Index: 23, Code: "Legacy-024", EnglishName: "Media and Content Availability", Name: "媒体与正文可用性", ShortName: "媒体与正文可用性", Category: "阅读与媒体", Purpose: "区分正文、媒体与部分可用内容。", Doc: "docs/reading.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.reading(c) }},
	{Legacy: true, ID: "settings-navigation", Index: 24, Code: "Legacy-025", EnglishName: "Settings Navigation", Name: "设置目录与定位", ShortName: "设置目录与定位", Category: "导航与组织", Purpose: "在设置目录中定位到一个具体字段。", Doc: "docs/settings-layouts.md", Measure: MeasureWide, LivePreview: false, frame: plainFrame, render: func(s *State, c *ui.Context, d demoSize) { s.settings(c, d.ViewportWidth, d.Narrow) }},
	{Legacy: true, ID: "conditional-settings", Index: 25, Code: "Legacy-026", EnglishName: "Conditional Settings", Name: "条件与高级设置", ShortName: "条件与高级设置", Category: "布局与容器", Purpose: "按条件展示设置，并按需展开高级项。", Doc: "docs/settings-layouts.md", Measure: MeasureWide, LivePreview: false, frame: plainFrame, render: func(s *State, c *ui.Context, d demoSize) { s.settings(c, d.ViewportWidth, d.Narrow) }},
	{Legacy: true, ID: "date-filters", Index: 26, Code: "Legacy-027", EnglishName: "Date Filters", Name: "日期与可取消过滤", ShortName: "日期与可取消过滤", Category: "输入与选择", Purpose: "选择日期，也能明确取消日期过滤。", Doc: "docs/dates.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.dates(c) }},
	{Legacy: true, ID: "time-range", Index: 27, Code: "Legacy-028", EnglishName: "Time Range", Name: "明确时间范围", ShortName: "明确时间范围", Category: "输入与选择", Purpose: "编辑起止时间，不猜测缺失的端点。", Doc: "docs/dates.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.dates(c) }},
	{Legacy: true, ID: "report-periods", Index: 28, Code: "Legacy-029", EnglishName: "Report Periods", Name: "普通报告周期", ShortName: "普通报告周期", Category: "输入与选择", Purpose: "在明确的报告周期之间切换。", Doc: "docs/dates.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.dates(c) }},
	{Legacy: true, ID: "project-sessions", Index: 29, Code: "Legacy-030", EnglishName: "Projects and Sessions", Name: "项目与会话导航", ShortName: "项目与会话导航", Category: "导航与组织", Purpose: "组织项目和会话，让当前对象容易找到。", Doc: "docs/sessions.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.sessions(c) }},
	{Legacy: true, ID: "object-menus", Index: 30, Code: "Legacy-031", EnglishName: "Object Menus and Confirmation", Name: "行对象菜单与确认", ShortName: "行对象菜单与确认", Category: "导航与组织", Purpose: "在原对象上执行菜单和二次确认。", Doc: "docs/sessions.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.sessions(c) }},
	{Legacy: true, ID: "name-editing", Index: 31, Code: "Legacy-032", EnglishName: "Name Editing", Name: "名称前缀与表情", ShortName: "名称前缀与表情", Category: "输入与选择", Purpose: "编辑名称、前缀和完整表情字符串。", Doc: "docs/name-editing.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.nameEditing(c) }},
	{Legacy: true, ID: "directory-picker", Index: 32, Code: "Legacy-033", EnglishName: "Directory Picker", Name: "服务器目录与位置", ShortName: "服务器目录与位置", Category: "输入与选择", Purpose: "区分浏览位置与真正采用的服务器目录。", Doc: "docs/directory.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.directory(c) }},
	{Legacy: true, ID: "preparation", Index: 33, Code: "Legacy-034", EnglishName: "Program Preparation", Name: "程序与准备选择", ShortName: "程序与准备选择", Category: "输入与选择", Purpose: "准备程序、Agent 和目录选择。", Doc: "docs/preparation.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.preparation(c, d.ContentWidth < 720) }},
	{Legacy: true, ID: "archive-export", Index: 34, Code: "Legacy-035", EnglishName: "Archive and Export", Name: "归档、导出与分项结果", ShortName: "归档、导出与分项结果", Category: "Mila 专用组合", Purpose: "区分归档、导出及各部分的实际结果。", Doc: "docs/archive.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.archive(c); s.export(c) }},
	{Legacy: true, ID: "media-preview", Index: 35, Code: "Legacy-036", EnglishName: "Media Preview", Name: "附件与图片预览", ShortName: "附件与图片预览", Category: "阅读与媒体", Purpose: "查看原位置附件，按需打开图片预览。", Doc: "docs/media.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.media(c) }},
	{Legacy: true, ID: "question-cards", Index: 36, Code: "Legacy-037", EnglishName: "Questions", Name: "问题待答卡", ShortName: "问题待答卡", Category: "反馈与状态", Purpose: "组织问题、选项与用户的当前回答。", Doc: "docs/questions.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.questions(c) }},
	{Legacy: true, ID: "task-details", Index: 37, Code: "Legacy-038", EnglishName: "Tasks and Details", Name: "任务列表与四类详情", ShortName: "任务列表与四类详情", Category: "Mila 专用组合", Purpose: "在任务列表和不同类型的详情间切换。", Doc: "docs/tasks.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.tasks(c) }},
	{Legacy: true, ID: "activity-details", Index: 38, Code: "Legacy-039", EnglishName: "Activity Details", Name: "工具与公开思考详情", ShortName: "工具与公开思考详情", Category: "阅读与媒体", Purpose: "阅读工具调用、公开思考及原始详情。", Doc: "docs/activity.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.activity(c) }},
	{Legacy: true, ID: "round-errors", Index: 39, Code: "Legacy-040", EnglishName: "Round Errors", Name: "原生终轮错误", ShortName: "原生终轮错误", Category: "反馈与状态", Purpose: "把终轮错误保留在原轮次和原对象上。", Doc: "docs/round-error.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.roundError(c) }},
	{Legacy: true, ID: "approvals", Index: 40, Code: "Legacy-041", EnglishName: "Approvals", Name: "命令、文件与权限审批", ShortName: "命令、文件与权限审批", Category: "反馈与状态", Purpose: "核对请求内容，再表达审批决定。", Doc: "docs/approvals.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.approvals(c) }},
	{Legacy: true, ID: "elicitation", Index: 41, Code: "Legacy-042", EnglishName: "Elicitation", Name: "表单、链接与不支持请求", ShortName: "表单、链接与不支持请求", Category: "反馈与状态", Purpose: "呈现表单、外链与明确不支持的请求。", Doc: "docs/elicitation.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.elicitation(c) }},
	{Legacy: true, ID: "statistics-preferences", Index: 42, Code: "Legacy-043", EnglishName: "Statistics Preferences", Name: "统计显示偏好", ShortName: "统计显示偏好", Category: "数据展示", Purpose: "选择统计内容的显示方式。", Doc: "docs/statistics-preferences.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.statisticsPreferences(c) }},
	{Legacy: true, ID: "context-capacity", Index: 43, Code: "Legacy-044", EnglishName: "Context Capacity", Name: "上下文容量与分类", ShortName: "上下文容量与分类", Category: "数据展示", Purpose: "查看上下文容量与分类组成。", Doc: "docs/context-capacity.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.contextCapacity(c) }},
	{Legacy: true, ID: "proposal-review", Index: 44, Code: "Legacy-045", EnglishName: "Proposal Review", Name: "计划阅读与提案审阅", ShortName: "计划阅读与提案审阅", Category: "阅读与媒体", Purpose: "对照计划内容，明确提案审阅动作。", Doc: "docs/proposal.md", Measure: MeasureWide, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) { s.Proposal.View(c) }},
	{Legacy: true, ID: "context-reader", Index: 45, Code: "Legacy-046", EnglishName: "Context Reader", Name: "完整上下文阅读器", ShortName: "完整上下文阅读器", Category: "阅读与媒体", Purpose: "按输入顺序阅读上下文和来源。", Doc: "docs/context-reader.md", Measure: MeasureWide, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) { s.ContextReader.View(c) }},
	{Legacy: true, ID: "goals", Index: 46, Code: "Legacy-047", EnglishName: "Goals", Name: "持续目标与等待提示", ShortName: "持续目标与等待提示", Category: "反馈与状态", Purpose: "显示持续目标、等待与已知的执行事实。", Doc: "docs/goals.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.Goals.View(c) }},
	{Legacy: true, ID: "recaps", Index: 47, Code: "Legacy-048", EnglishName: "Turn Recaps", Name: "原轮即时回顾", ShortName: "原轮即时回顾", Category: "阅读与媒体", Purpose: "阅读当前轮次的即时回顾。", Doc: "docs/recaps.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.Recaps.View(c) }},
	{Legacy: true, ID: "sidechat", Index: 48, Code: "Legacy-049", EnglishName: "Side Chat", Name: "独立侧聊与来源", ShortName: "独立侧聊与来源", Category: "Mila 专用组合", Purpose: "在独立侧聊中保留原始来源。", Doc: "docs/sidechat.md", Measure: MeasureWide, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) { s.Sidechat.View(c) }},
	{Legacy: true, ID: "environment", Index: 49, Code: "Legacy-050", EnglishName: "Execution Environment", Name: "执行环境", ShortName: "执行环境", Category: "Mila 专用组合", Purpose: "查看执行环境与资源归属。", Doc: "docs/environment.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.Environment.View(c) }},
	{Legacy: true, ID: "message-flow", Index: 50, Code: "Legacy-051", EnglishName: "Message Flow", Name: "消息、过程与原轮末", ShortName: "消息、过程与原轮末", Category: "阅读与媒体", Purpose: "将消息、过程和原轮末信息连接起来。", Doc: "docs/message-flow.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.ensureMessageFlow().View(c) }},
	{Legacy: true, ID: "message-history", Index: 51, Code: "Legacy-052", EnglishName: "Message History", Name: "历史阅读与真实最新", ShortName: "历史阅读与真实最新", Category: "阅读与媒体", Purpose: "阅读历史，并明确返回真实最新位置。", Doc: "docs/message-history.md", Measure: MeasureWide, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) { s.ensureMessageHistory().View(c) }},
	{Legacy: true, ID: "chapter-navigation", Index: 52, Code: "Legacy-053", EnglishName: "Chapter Navigation", Name: "轮次与章节目录", ShortName: "轮次与章节目录", Category: "导航与组织", Purpose: "通过轮次和章节目录定位阅读内容。", Doc: "docs/chapters.md", Measure: MeasureWide, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) { s.Chapters.View(c) }},
	{Legacy: true, ID: "compression", Index: 53, Code: "Legacy-054", EnglishName: "Compression", Name: "每次独立原位压缩", ShortName: "每次独立原位压缩", Category: "阅读与媒体", Purpose: "在原位置查看每一次独立压缩。", Doc: "docs/compression.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.Compression.View(c) }},
	{Legacy: true, ID: "pending-queue", Index: 54, Code: "Legacy-055", EnglishName: "Pending Queue", Name: "待发队列与整组操作", ShortName: "待发队列与整组操作", Category: "Mila 专用组合", Purpose: "检查待发项及整组操作的实际边界。", Doc: "docs/pending-queue.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.PendingQueue.View(c) }},
	{Legacy: true, ID: "native-queue", Index: 55, Code: "Legacy-056", EnglishName: "Native Queue", Name: "原生队列与会话偏好", ShortName: "原生队列与会话偏好", Category: "Mila 专用组合", Purpose: "区分原生队列和会话偏好。", Doc: "docs/native-queue.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.NativeQueue.View(c) }},
	{Legacy: true, ID: "request-reader", Index: 56, Code: "Legacy-057", EnglishName: "Request Reader", Name: "一般请求与完成态阅读", ShortName: "一般请求与完成态阅读", Category: "阅读与媒体", Purpose: "阅读请求及其已知的完成结果。", Doc: "docs/request-reader.md", Measure: MeasureReading, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.RequestReader.View(c) }},
	{Legacy: true, ID: "file-workspace", Index: 57, Code: "Legacy-058", EnglishName: "File Workspace", Name: "文件树与版本化正文", ShortName: "文件树与版本化正文", Category: "阅读与媒体", Purpose: "在文件树与版本化正文间导航。", Doc: "docs/files.md", Measure: MeasureWide, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.Files.View(c) }},
	{Legacy: true, ID: "task-panel", Index: 58, Code: "Legacy-059", EnglishName: "Task Panel", Name: "完整任务面板", ShortName: "完整任务面板", Category: "Mila 专用组合", Purpose: "汇总当前任务与独立详情。", Doc: "docs/task-panel.md", Measure: MeasureReading, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) { s.TaskPanel.view(c, d.ContentWidth) }},
	{Legacy: true, ID: "runtime-overview", Index: 59, Code: "Legacy-060", EnglishName: "Runtime Overview", Name: "运行总览与资源归属", ShortName: "运行总览与资源归属", Category: "Mila 专用组合", Purpose: "看清运行对象、状态和资源归属。", Doc: "docs/runtime.md", Measure: MeasureReading, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) { s.Runtime.View(c) }},
	{Legacy: true, ID: "notification-inbox", Index: 60, Code: "Legacy-061", EnglishName: "Notification Inbox", Name: "异常收件箱与出口结果", ShortName: "异常收件箱与出口结果", Category: "反馈与状态", Purpose: "聚合异常，并查看各出口的实际结果。", Doc: "docs/notifications.md", Measure: MeasureReading, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) { s.Notifications.View(c) }},
	{Legacy: true, ID: "operation-feedback", Index: 61, Code: "Legacy-062", EnglishName: "Operation Feedback", Name: "后台操作与本窗反馈", ShortName: "后台操作与本窗反馈", Category: "反馈与状态", Purpose: "将后台操作与本窗反馈对应起来。", Doc: "docs/operation-feedback.md", Measure: MeasureReading, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) { s.OperationFeedback.View(c) }},
	{Legacy: true, ID: "repository-panel", Index: 62, Code: "Legacy-063", EnglishName: "Git Repository", Name: "Git仓库与改动", ShortName: "Git仓库与改动", Category: "Mila 专用组合", Purpose: "查看仓库、改动与原始操作意图。", Doc: "docs/git-panel.md", Measure: MeasureWide, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.GitPanel.View(c) }},
	{Legacy: true, ID: "repository-diff", Index: 63, Code: "Legacy-064", EnglishName: "Git Diff", Name: "Git连续差异阅读", ShortName: "Git连续差异阅读", Category: "阅读与媒体", Purpose: "连续阅读差异，保留原始文本。", Doc: "docs/git-diff.md", Measure: MeasureWide, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) { s.GitDiff.Appearance = s.Appearance; s.GitDiff.View(c) }},
	{Legacy: true, ID: "repository-history", Index: 64, Code: "Legacy-065", EnglishName: "Git History", Name: "Git提交记录", ShortName: "Git提交记录", Category: "阅读与媒体", Purpose: "浏览提交记录与解释内容。", Doc: "docs/git-history.md", Measure: MeasureWide, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.GitHistory.Appearance = s.Appearance
		s.GitHistory.View(c)
	}},
	{Legacy: true, ID: "settings-general", Index: 65, Code: "Legacy-066", EnglishName: "General Settings", Name: "常规设置 N01", ShortName: "常规设置", Category: "Mila 专用组合", Purpose: "表达常规偏好及独立的保存回执。", Doc: "docs/settings-general.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsGeneral.Host.Width = d.ContentWidth - 40
		s.SettingsGeneral.View(c)
	}},
	{Legacy: true, ID: "settings-appearance", Index: 66, Code: "Legacy-067", EnglishName: "Appearance Settings", Name: "外观与字体 N02", ShortName: "外观与字体", Category: "Mila 专用组合", Purpose: "预览外观和字体，并明确采用时机。", Doc: "docs/settings-appearance.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsAppearance.Host.Width = d.ContentWidth - 40
		s.SettingsAppearance.View(c)
	}},
	{Legacy: true, ID: "settings-chat", Index: 67, Code: "Legacy-068", EnglishName: "Chat Settings", Name: "对话与输入 N03", ShortName: "对话与输入", Category: "Mila 专用组合", Purpose: "组织对话与输入相关的偏好字段。", Doc: "docs/settings-chat.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsChat.Host.Width = d.ContentWidth - 40
		s.SettingsChat.View(c)
	}},
	{Legacy: true, ID: "settings-shortcuts", Index: 68, Code: "Legacy-069", EnglishName: "Shortcut Settings", Name: "快捷键 N04", ShortName: "快捷键", Category: "Mila 专用组合", Purpose: "查看和录入当前快捷键绑定。", Doc: "docs/settings-shortcuts.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsShortcuts.Width = d.ContentWidth - 40
		s.SettingsShortcuts.View(c)
	}},
	{Legacy: true, ID: "settings-notifications", Index: 69, Code: "Legacy-070", EnglishName: "Notification Settings", Name: "通知 N05", ShortName: "通知", Category: "Mila 专用组合", Purpose: "表达通知规则与能力边界。", Doc: "docs/settings-notifications.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsNotifications.Host.Width = d.ContentWidth - 40
		s.SettingsNotifications.View(c)
	}},
	{Legacy: true, ID: "settings-session-files-git", Index: 70, Code: "Legacy-071", EnglishName: "Session and File Settings", Name: "会话文件Git N06—08", ShortName: "会话文件Git", Category: "Mila 专用组合", Purpose: "组织会话、文件和 Git 的偏好字段。", Doc: "docs/settings-session-files-git.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsSessionsFilesGit.Host.Width = d.ContentWidth - 40
		s.SettingsSessionsFilesGit.View(c)
	}},
	{Legacy: true, ID: "usage-report", Index: 71, Code: "Legacy-072", EnglishName: "Usage Report", Name: "Token报告与年度活动", ShortName: "Token报告与年度活动", Category: "数据展示", Purpose: "阅读 Token 用量与年度活动。", Doc: "docs/usage-report.md", Measure: MeasureWide, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) { s.Usage.Appearance = s.Appearance; s.Usage.View(c) }},
	{Legacy: true, ID: "managed-agents", Index: 72, Code: "Legacy-073", EnglishName: "Managed Agents", Name: "Agent与共享资源", ShortName: "Agent与共享资源", Category: "Mila 专用组合", Purpose: "选择 Agent，查看其共享资源。", Doc: "docs/managed-agents.md", Measure: MeasureWide, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.ManagedAgents.Appearance = s.Appearance
		s.ManagedAgents.View(c)
	}},
	{Legacy: true, ID: "managed-resources", Index: 73, Code: "Legacy-074", EnglishName: "Managed Resources", Name: "受管资源库", ShortName: "受管资源库", Category: "Mila 专用组合", Purpose: "阅读和编辑受管资源的公开内容。", Doc: "docs/managed-resources.md", Measure: MeasureWide, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) { s.ManagedResources.View(c) }},
	{Legacy: true, ID: "settings-workspace", Index: 74, Code: "Legacy-075", EnglishName: "Workspace Settings", Name: "工作区 N12", ShortName: "工作区", Category: "Mila 专用组合", Purpose: "组织工作区位置与相关偏好。", Doc: "docs/settings-workspace.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsWorkspace.Host.Width = d.ContentWidth - 40
		s.SettingsWorkspace.View(c)
	}},
	{Legacy: true, ID: "settings-storage", Index: 75, Code: "Legacy-076", EnglishName: "Storage Settings", Name: "存储 N13", ShortName: "存储", Category: "Mila 专用组合", Purpose: "查看存储使用和明确的维护意图。", Doc: "docs/settings-storage.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsStorage.Host.Width = d.ContentWidth - 40
		s.SettingsStorage.View(c)
	}},
	{Legacy: true, ID: "settings-access", Index: 76, Code: "Legacy-077", EnglishName: "Access Settings", Name: "数据访问与远程 N14—15", ShortName: "数据访问与远程", Category: "Mila 专用组合", Purpose: "区分数据访问与远程连接的能力。", Doc: "docs/settings-access.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsAccess.Host.Width = d.ContentWidth - 40
		s.SettingsAccess.View(c)
	}},
	{Legacy: true, ID: "settings-about", Index: 77, Code: "Legacy-078", EnglishName: "About Settings", Name: "检测与关于 N16", ShortName: "检测与关于", Category: "Mila 专用组合", Purpose: "呈现检测结果、版本和关于信息。", Doc: "docs/settings-about.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsAbout.Host.Width = d.ContentWidth - 40
		s.SettingsAbout.Appearance = s.Appearance
		s.SettingsAbout.View(c)
	}},
	{Legacy: true, ID: "settings-programs", Index: 78, Code: "Legacy-079", EnglishName: "Program Settings", Name: "程序与共享图标", ShortName: "程序与共享图标", Category: "Mila 专用组合", Purpose: "选择程序并预览共享图标。", Doc: "docs/settings-programs.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsPrograms.Host.Width = d.ContentWidth - 40
		s.SettingsPrograms.View(c)
	}},
	{Legacy: true, ID: "settings-accounts", Index: 79, Code: "Legacy-080", EnglishName: "Account Settings", Name: "原生账号与登录阶段", ShortName: "原生账号与登录阶段", Category: "Mila 专用组合", Purpose: "呈现账号与真实的登录阶段。", Doc: "docs/settings-accounts.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsAccounts.Host.Width = d.ContentWidth - 40
		s.SettingsAccounts.View(c)
	}},
	{Legacy: true, ID: "settings-native-config", Index: 80, Code: "Legacy-081", EnglishName: "Native Configuration", Name: "原生固定配置与稳定默认", ShortName: "原生固定配置与稳定默认", Category: "Mila 专用组合", Purpose: "区分固定原生配置与稳定默认值。", Doc: "docs/settings-native-config.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsNativeConfig.Host.Width = d.ContentWidth - 40
		s.SettingsNativeConfig.View(c)
	}},
	{Legacy: true, ID: "settings-native-resources", Index: 81, Code: "Legacy-082", EnglishName: "Native Resources", Name: "CLI原生五类资源与直通", ShortName: "CLI原生五类资源与直通", Category: "Mila 专用组合", Purpose: "查看 CLI 原生资源和直通边界。", Doc: "docs/settings-native-resources.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsNativeResources.Host.Width = d.ContentWidth - 40
		s.SettingsNativeResources.View(c)
	}},
	{Legacy: true, ID: "settings-plugins-sync", Index: 82, Code: "Legacy-083", EnglishName: "Plugin Synchronization", Name: "工作台插件与记忆同步", ShortName: "工作台插件与记忆同步", Category: "Mila 专用组合", Purpose: "表达插件和记忆同步的已知状态。", Doc: "docs/settings-plugins-sync.md", Measure: MeasureForm, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		s.SettingsPluginsSync.Host.Width = d.ContentWidth - 40
		s.SettingsPluginsSync.View(c)
	}},
	{Legacy: true, ID: "command-output", Index: 83, Code: "Legacy-084", EnglishName: "Command Output", Name: "命令结果与独立原文", ShortName: "命令结果与独立原文", Category: "阅读与媒体", Purpose: "阅读命令结果和独立的原始输出。", Doc: "docs/command-output.md", Measure: MeasureWide, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) {
		ui.Scroll(c).Grow(1).MinHeight(0).FillWidth().TrackScroll(&s.Scroll[83]).Children(func() { s.CommandOutput.View(c) })
	}},
	{Legacy: true, ID: "terminal-session", Index: 84, Code: "Legacy-085", EnglishName: "Terminal Session", Name: "同会话CLI与独立Shell", ShortName: "同会话CLI与独立Shell", Category: "阅读与媒体", Purpose: "区分同会话 CLI 与独立 Shell 的呈现。", Doc: "docs/terminal-session.md", Measure: MeasureWide, LivePreview: false, frame: insetFrame, render: func(s *State, c *ui.Context, d demoSize) { s.Terminal.View(c) }},
	catalogIdentity("Sidebar-01", "Grouped Sidebar", sidebarCatalogEntry(0)),
	catalogIdentity("Button-01", "Text Button", buttonCatalogEntry(86, "button", galleryText("zh-Hans", "catalog_button_name"), galleryText("zh-Hans", "catalog_button_purpose"))),
	catalogIdentity("Button-02", "Icon and Text Button", buttonCatalogEntry(87, "button-icon-text", galleryText("zh-Hans", "catalog_button_icon_text_name"), galleryText("zh-Hans", "catalog_button_icon_text_purpose"))),
	catalogIdentity("Button-03", "Icon Button", buttonCatalogEntry(88, "button-icon", galleryText("zh-Hans", "catalog_button_icon_name"), galleryText("zh-Hans", "catalog_button_icon_purpose"))),
	catalogIdentity("Button-04", "Toggle Button", buttonCatalogEntry(89, "button-toggle", galleryText("zh-Hans", "catalog_button_toggle_name"), galleryText("zh-Hans", "catalog_button_toggle_purpose"))),
	catalogIdentity("Button-05", "Mode Button", buttonCatalogEntry(90, "button-mode", galleryText("zh-Hans", "catalog_button_mode_name"), galleryText("zh-Hans", "catalog_button_mode_purpose"))),
	catalogIdentity("Button-06", "Menu Button", buttonCatalogEntry(91, "button-menu", galleryText("zh-Hans", "catalog_button_menu_name"), galleryText("zh-Hans", "catalog_button_menu_purpose"))),
	catalogIdentity("Button-07", "Split Button", buttonCatalogEntry(92, "button-split", galleryText("zh-Hans", "catalog_button_split_name"), galleryText("zh-Hans", "catalog_button_split_purpose"))),
	catalogIdentity("Button-08", "Loading Button", buttonCatalogEntry(93, "button-loading", galleryText("zh-Hans", "catalog_button_loading_name"), galleryText("zh-Hans", "catalog_button_loading_purpose"))),
	catalogIdentity("Button-09", "Animated Icon Button", buttonCatalogEntry(94, "button-motion", galleryText("zh-Hans", "catalog_button_motion_name"), galleryText("zh-Hans", "catalog_button_motion_purpose"))),
	catalogIdentity("Sidebar-02", "Icon Sidebar", sidebarCatalogEntry(1)),
	catalogIdentity("Input-01", "Plain Input", inputCatalogEntry(96, "input-text", galleryText("zh-Hans", "catalog_input_text_name"), "输入框", galleryText("zh-Hans", "catalog_input_text_purpose"))),
	catalogIdentity("Input-02", "Icon Input", inputCatalogEntry(97, "input-icon", galleryText("zh-Hans", "catalog_input_icon_name"), "输入框", galleryText("zh-Hans", "catalog_input_icon_purpose"))),
	catalogIdentity("Input-03", "Prefix Input", inputCatalogEntry(98, "input-prefix", galleryText("zh-Hans", "catalog_input_prefix_name"), "输入框", galleryText("zh-Hans", "catalog_input_prefix_purpose"))),
	catalogIdentity("Input-04", "Affix Input", inputCatalogEntry(99, "input-affixes", galleryText("zh-Hans", "catalog_input_affixes_name"), "输入框", galleryText("zh-Hans", "catalog_input_affixes_purpose"))),
	catalogIdentity("Input-05", "Placeholder Input", inputCatalogEntry(100, "input-placeholder", galleryText("zh-Hans", "catalog_input_placeholder_name"), "输入框", galleryText("zh-Hans", "catalog_input_placeholder_purpose"))),
	catalogIdentity("Input-06", "Label and Help Input", inputCatalogEntry(101, "input-label-help", galleryText("zh-Hans", "catalog_input_label_help_name"), "输入框", galleryText("zh-Hans", "catalog_input_label_help_purpose"))),
	catalogIdentity("Input-07", "Tooltip Input", inputCatalogEntry(102, "input-tooltip", galleryText("zh-Hans", "catalog_input_tooltip_name"), "输入框", galleryText("zh-Hans", "catalog_input_tooltip_purpose"))),
	catalogIdentity("Input-08", "Password Input", inputCatalogEntry(103, "input-password", galleryText("zh-Hans", "catalog_input_password_name"), "输入框", galleryText("zh-Hans", "catalog_input_password_purpose"))),
	catalogIdentity("Input-09", "Input Appearance", inputCatalogEntry(104, "input-appearance", galleryText("zh-Hans", "catalog_input_appearance_name"), "输入框", galleryText("zh-Hans", "catalog_input_appearance_purpose"))),
	catalogIdentity("InputGroup-01", "Segmented Input", inputCatalogEntry(105, "input-segments", galleryText("zh-Hans", "catalog_input_segments_name"), "组合输入框", galleryText("zh-Hans", "catalog_input_segments_purpose"))),
	catalogIdentity("InputGroup-02", "Input with Action", inputCatalogEntry(106, "input-action", galleryText("zh-Hans", "catalog_input_action_name"), "组合输入框", galleryText("zh-Hans", "catalog_input_action_purpose"))),
	catalogIdentity("InputGroup-03", "Input with Select", inputCatalogEntry(107, "input-select", galleryText("zh-Hans", "catalog_input_select_name"), "组合输入框", galleryText("zh-Hans", "catalog_input_select_purpose"))),
	catalogIdentity("InputGroup-04", "Input with Status", inputCatalogEntry(108, "input-loading", galleryText("zh-Hans", "catalog_input_loading_name"), "组合输入框", galleryText("zh-Hans", "catalog_input_loading_purpose"))),
	catalogIdentity("CodeInput-01", "Code Input", inputCatalogEntry(109, "input-code", galleryText("zh-Hans", "catalog_input_code_name"), "验证码输入", galleryText("zh-Hans", "catalog_input_code_purpose"))),
	catalogIdentity("NumberInput-01", "Number Input", inputCatalogEntry(110, "input-number", galleryText("zh-Hans", "catalog_input_number_name"), "数字输入", galleryText("zh-Hans", "catalog_input_number_purpose"))),
	catalogIdentity("TextArea-01", "Fixed Text Area", inputCatalogEntry(111, "textarea-fixed", galleryText("zh-Hans", "catalog_textarea_fixed_name"), "多行输入框", galleryText("zh-Hans", "catalog_textarea_fixed_purpose"))),
	catalogIdentity("TextArea-02", "Growing Text Area", inputCatalogEntry(112, "textarea-auto", galleryText("zh-Hans", "catalog_textarea_auto_name"), "多行输入框", galleryText("zh-Hans", "catalog_textarea_auto_purpose"))),
	catalogIdentity("StatusIndicator-01", "Task Status Indicator", statusIndicatorCatalogEntry()),
	catalogIdentity("TaskChecklist-01", "Task Checklist", checklistCatalogEntry()),
	catalogIdentity("Checkbox-01", "Basic Checkbox", checkboxCatalogEntry(0, "checkbox")),
	catalogIdentity("Checkbox-02", "Descriptive Checkbox", checkboxCatalogEntry(1, "checkbox-description")),
	catalogIdentity("Checkbox-03", "Colored Checkbox", checkboxCatalogEntry(2, "checkbox-color")),
	catalogIdentity("Checkbox-04", "Icon Checkbox", checkboxCatalogEntry(3, "checkbox-icon")),
	catalogIdentity("CheckboxGroup-01", "Select All Group", checkboxCatalogEntry(4, "checkbox-all")),
	catalogIdentity("CheckboxGroup-02", "Nested Checkbox Group", checkboxCatalogEntry(5, "checkbox-nested")),
	catalogIdentity("Switch-01", "Basic Switch", switchCatalogEntry(0, "switch")),
	catalogIdentity("Switch-02", "Colored Switch", switchCatalogEntry(1, "switch-color")),
	catalogIdentity("Switch-03", "Icon Switch", switchCatalogEntry(2, "switch-icon")),
	catalogIdentity("Switch-04", "State Icon Switch", switchCatalogEntry(3, "switch-icon-state")),
	catalogIdentity("Switch-05", "Text Switch", switchCatalogEntry(4, "switch-text")),
	catalogIdentity("Switch-06", "Text and Icon Switch", switchCatalogEntry(5, "switch-text-icon")),
	catalogIdentity("Switch-07", "Descriptive Switch", switchCatalogEntry(6, "switch-description")),
	catalogIdentity("SettingSwitch-01", "Autosave Switch", switchCatalogEntry(7, "switch-autosave")),
	catalogIdentity("SettingSwitch-02", "Card Switch", switchCatalogEntry(8, "switch-card")),
	catalogIdentity("SettingSwitch-03", "Error Switch", switchCatalogEntry(9, "switch-error")),
	catalogIdentity("Select-01", "Basic Select", selectCatalogEntry(0, "select")),
	catalogIdentity("Select-02", "Searchable Select", selectCatalogEntry(1, "select-search")),
	catalogIdentity("Select-03", "Multiple Select", selectCatalogEntry(2, "select-multiple")),
	catalogIdentity("Select-04", "Grouped Select", selectCatalogEntry(3, "select-grouped")),
	catalogIdentity("Select-05", "Clearable Select", selectCatalogEntry(4, "select-clear")),
	catalogIdentity("Select-06", "Tag Select", selectCatalogEntry(5, "select-tags")),
	catalogIdentity("Select-07", "Icon Select", selectCatalogEntry(6, "select-icons")),
	catalogIdentity("Select-08", "Searchable Multiple Select", selectCatalogEntry(7, "select-multiple-search")),
	catalogIdentity("Slider-01", "Basic Slider", sliderCatalogEntry(0, "slider")),
	catalogIdentity("Slider-02", "Icon Slider", sliderCatalogEntry(1, "slider-icons")),
	catalogIdentity("Slider-03", "Stepped Slider", sliderCatalogEntry(2, "slider-step")),
	catalogIdentity("Slider-04", "Marked Slider", sliderCatalogEntry(3, "slider-marks")),
	catalogIdentity("Slider-05", "Range Slider", sliderCatalogEntry(4, "slider-range")),
	catalogIdentity("Slider-06", "Slider with Input", sliderCatalogEntry(5, "slider-input")),
	catalogIdentity("Menu-01", "Basic Menu", menuCatalogEntry(0, "menu-basic")),
	catalogIdentity("Menu-02", "Grouped Menu", menuCatalogEntry(1, "menu-grouped")),
	catalogIdentity("Menu-03", "Hover Menu", menuCatalogEntry(2, "menu-hover")),
	catalogIdentity("Menu-04", "Menu Placement", menuCatalogEntry(3, "menu-placement")),
	catalogIdentity("Menu-05", "Custom Menu Highlights", menuCatalogEntry(4, "menu-style")),
	catalogIdentity("Menu-06", "Scrollable Menu", menuCatalogEntry(5, "menu-scroll")),
	catalogIdentity("Menu-07", "Menu Decorations", menuCatalogEntry(6, "menu-decoration")),
	catalogIdentity("Menu-08", "Nested Menu", menuCatalogEntry(7, "menu-submenu")),
	catalogIdentity("SessionMenu-01", "Session Action Menu", menuCatalogEntry(8, "menu-session")),
	catalogIdentity("ContextMenu-01", "Context Menu", menuCatalogEntry(9, "menu-context")),
	catalogIdentity("SessionMenu-02", "Session Context Menu", menuCatalogEntry(10, "menu-session-context")),
	catalogIdentity("MenuBar-01", "Basic Menu Bar", menuCatalogEntry(11, "menubar-basic")),
	catalogIdentity("MenuBar-02", "Nested Menu Bar", menuCatalogEntry(12, "menubar-submenu")),
	catalogIdentity("MenuBar-03", "Icon Menu Bar", menuCatalogEntry(13, "menubar-icons")),
	catalogIdentity("MenuBar-04", "Stateful Menu Bar", menuCatalogEntry(14, "menubar-checks")),
	catalogIdentity("Sidebar-03", "Nested Tree Sidebar", sidebarCatalogEntry(2)),
	catalogIdentity("Sidebar-04", "Accordion Sidebar", sidebarCatalogEntry(3)),
	catalogIdentity("Sidebar-05", "Decorated Sidebar", sidebarCatalogEntry(4)),
	catalogIdentity("Sidebar-06", "Scrollable Sidebar", sidebarCatalogEntry(5)),
	catalogIdentity("SessionSidebar-01", "Project Session Sidebar", sidebarCatalogEntry(6)),
	catalogIdentity("Stepper-01", "Horizontal Stepper", stepperCatalogEntry(0, "stepper-basic")),
	catalogIdentity("Stepper-02", "Icon Stepper", stepperCatalogEntry(1, "stepper-icons")),
	catalogIdentity("Stepper-03", "Alternative Label Stepper", stepperCatalogEntry(2, "stepper-below")),
	catalogIdentity("Stepper-04", "Vertical Stepper", stepperCatalogEntry(3, "stepper-vertical")),
	catalogIdentity("Stepper-05", "Error Stepper", stepperCatalogEntry(4, "stepper-error")),
	catalogIdentity("Stepper-06", "Selectable Stepper", stepperCatalogEntry(5, "stepper-selectable")),
	catalogIdentity("Stepper-07", "Dot Stepper", stepperCatalogEntry(6, "stepper-dots")),
	catalogIdentity("TaskChecklist-02", "Live Task Plan", stepperCatalogEntry(7, "task-plan-updates")),
	catalogIdentity("Tabs-01", "Basic Tabs", tabsCatalogEntry(0, "tabs-basic")),
	catalogIdentity("Tabs-02", "Icon Tabs", tabsCatalogEntry(1, "tabs-icons")),
	catalogIdentity("Tabs-03", "Custom Accent Tabs", tabsCatalogEntry(2, "tabs-accent")),
	catalogIdentity("Tabs-04", "Closable Tabs", tabsCatalogEntry(3, "tabs-closable")),
	catalogIdentity("Tabs-05", "Scrollable Tabs", tabsCatalogEntry(4, "tabs-scrollable")),
	catalogIdentity("Tabs-06", "Controlled Tabs", tabsCatalogEntry(5, "tabs-controlled")),
	catalogIdentity("Breadcrumb-01", "Basic Breadcrumb", breadcrumbCatalogEntry(0, "breadcrumb-basic")),
	catalogIdentity("Breadcrumb-02", "Custom Separator Breadcrumb", breadcrumbCatalogEntry(1, "breadcrumb-separator")),
	catalogIdentity("Breadcrumb-03", "Icon Breadcrumb", breadcrumbCatalogEntry(2, "breadcrumb-icons")),
	catalogIdentity("Breadcrumb-04", "Dropdown Breadcrumb", breadcrumbCatalogEntry(3, "breadcrumb-dropdown")),
	catalogIdentity("Breadcrumb-05", "Collapsed Breadcrumb", breadcrumbCatalogEntry(4, "breadcrumb-collapsed")),
	catalogIdentity("Link-01", "Basic Link", linkCatalogEntry(0, "link-basic")),
	catalogIdentity("Link-02", "Inline Link", linkCatalogEntry(1, "link-inline")),
	catalogIdentity("Link-03", "Icon and External Link", linkCatalogEntry(2, "link-icons")),
	catalogIdentity("Tag-01", "Basic and Link Tag", tagCatalogEntry(0, "tag-basic")),
	catalogIdentity("Tag-02", "Closable Tag", tagCatalogEntry(1, "tag-closable")),
	catalogIdentity("Tag-03", "Status and Animated Tag", tagCatalogEntry(2, "tag-status")),
	catalogIdentity("Tag-04", "Icon and Colored Tag", tagCatalogEntry(3, "tag-color")),
	catalogIdentity("Tag-05", "Checkable Tag", tagCatalogEntry(4, "tag-checkable")),
	catalogIdentity("Tag-06", "Dynamic Editable Tags", tagCatalogEntry(5, "tag-editable")),
	catalogIdentity("Badge-01", "Count and Overflow Badge", badgeCatalogEntry(0, "badge-basic")),
	catalogIdentity("Badge-02", "Dot Notification Badge", badgeCatalogEntry(1, "badge-dot")),
	catalogIdentity("Badge-03", "Badge Visibility and Zero", badgeCatalogEntry(2, "badge-visibility")),
	catalogIdentity("Badge-04", "Colored Badge", badgeCatalogEntry(3, "badge-color")),
	catalogIdentity("Badge-05", "Online and Service Presence Badge", badgeCatalogEntry(4, "badge-presence")),
	catalogIdentity("Badge-06", "Menu and Sidebar Badges", badgeCatalogEntry(5, "badge-navigation")),
	catalogIdentity("Button-10", "Hold to Archive Button", buttonCatalogEntry(199, "button-hold-archive", holdCopy("zh-Hans", "ArchiveTitle"), holdCopy("zh-Hans", "ArchivePurpose"))),
	catalogIdentity("Button-11", "Hold to Delete Button", buttonCatalogEntry(200, "button-hold-delete", holdCopy("zh-Hans", "DeleteTitle"), holdCopy("zh-Hans", "DeletePurpose"))),
	catalogIdentity("Button-12", "Custom Hold Duration Button", buttonCatalogEntry(201, "button-hold-duration", holdCopy("zh-Hans", "DurationTitle"), holdCopy("zh-Hans", "DurationPurpose"))),
	catalogIdentity("SessionMenu-03", "Hold to Delete Session Menu", holdMenuCatalogEntry()),
	catalogIdentity("Notification-01", "Basic Notification", notificationCatalogEntry(0)),
	catalogIdentity("Notification-02", "Status Notification", notificationCatalogEntry(1)),
	catalogIdentity("Notification-03", "Actionable Notification", notificationCatalogEntry(2)),
	catalogIdentity("Notification-04", "Updated Notification", notificationCatalogEntry(3)),
	catalogIdentity("Notification-05", "Stacked Notifications", notificationCatalogEntry(4)),
	catalogIdentity("Notification-06", "Countdown Notification", notificationCatalogEntry(5)),
	catalogIdentity("Working-01", "Working Lifecycle", workingBarCatalogEntry(5)),
	catalogIdentity("Working-02", "Working Readings and Details", workingBarCatalogEntry(4)),
	catalogIdentity("Working-03", "Codex Sheen Dot", workingBarCatalogEntry(0)),
	catalogIdentity("Working-04", "Kimi Moon Phases", workingBarCatalogEntry(1)),
	catalogIdentity("Working-05", "Claude Starburst", workingBarCatalogEntry(2)),
	catalogIdentity("Working-06", "Gemini Color Dots", workingBarCatalogEntry(3)),
	catalogIdentity("Working-07", "Mila Five-Line Mark", workingBarCatalogEntry(6)),
	catalogIdentity("Working-08", "Fluid Orb", workingBarCatalogEntry(7)),
	catalogIdentity("Working-09", "Particle Orb", workingBarCatalogEntry(9)),
	catalogIdentity("Working-10", "Particle Ring", workingBarCatalogEntry(11)),
	catalogIdentity("ActivityIndicator-01", "Standalone Particle Orb", workingBarCatalogEntry(10)),
	catalogIdentity("ActivityIndicator-02", "Standalone Particle Ring", workingBarCatalogEntry(12)),
	catalogIdentity("Descriptions-01", "Basic Descriptions", descriptionsCatalogEntry(0)),
	catalogIdentity("Descriptions-02", "Compact Descriptions", descriptionsCatalogEntry(1)),
	catalogIdentity("Descriptions-03", "Bordered Descriptions", descriptionsCatalogEntry(2)),
	catalogIdentity("Descriptions-04", "Responsive Descriptions", descriptionsCatalogEntry(3)),
	catalogIdentity("Descriptions-05", "Vertical Descriptions", descriptionsCatalogEntry(4)),
	catalogIdentity("Descriptions-06", "Grouped Descriptions", descriptionsCatalogEntry(5)),
	catalogIdentity("RadioCards-01", "Basic Radio Cards", radioCardCatalogEntry(0)),
	catalogIdentity("RadioCards-02", "Icon Radio Cards", radioCardCatalogEntry(1)),
	catalogIdentity("RadioCards-03", "Metadata Radio Cards", radioCardCatalogEntry(2)),
	catalogIdentity("RadioCards-04", "List Radio Cards", radioCardCatalogEntry(3)),
	catalogIdentity("RadioCards-05", "Preview Radio Cards", radioCardCatalogEntry(4)),
	catalogIdentity("RadioCards-06", "Unavailable Radio Cards", radioCardCatalogEntry(5)),
	catalogIdentity("AppearanceCards-01", "Appearance Cards", radioCardCatalogEntry(6)),
	catalogIdentity("UsageMeter-01", "Basic Usage Meter", usageMeterCatalogEntry(0)),
	catalogIdentity("UsageMeter-02", "Segmented Usage Meter", usageMeterCatalogEntry(1)),
	catalogIdentity("UsageMeter-03", "Compact Usage Meter", usageMeterCatalogEntry(2)),
	catalogIdentity("UsageMeter-04", "Near-limit Usage Meter", usageMeterCatalogEntry(3)),
	catalogIdentity("UsageMeter-05", "Over-limit Usage Meter", usageMeterCatalogEntry(4)),
	catalogIdentity("UsageMeter-06", "Unknown Usage Meter", usageMeterCatalogEntry(5)),
	catalogIdentity("ContextUsage-01", "Context Usage Breakdown", usageMeterCatalogEntry(6)),
	catalogIdentity("ExpandableCard-01", "Compact Information Card", expandableCardCatalogEntry(0)),
	catalogIdentity("ExpandableCard-02", "Descriptive Information Card", expandableCardCatalogEntry(1)),
	catalogIdentity("ExpandableCard-03", "Updating Summary Card", expandableCardCatalogEntry(2)),
	catalogIdentity("ExpandableCard-04", "Independent Card Actions", expandableCardCatalogEntry(3)),
	catalogIdentity("ExpandableCard-05", "Morphing Information Card", expandableCardCatalogEntry(4)),
	catalogIdentity("ContextWindow-01", "Detailed Context Window", contextWindowCatalogEntry(0)),
	catalogIdentity("ContextWindow-02", "Context Compaction", contextWindowCatalogEntry(1)),
	catalogIdentity("ContextPercent-01", "Context Percent", contextPercentCatalogEntry()),
	catalogIdentity("SessionStatus-01", "Session Status", sessionStatusCatalogEntry()),
}
