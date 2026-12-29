package gallery

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/gallery/locales"
)

// The Gallery loads and registers its embedded JSON catalog for both native
// and Wasm builds.
var galleryCatalog = locales.Catalog

func exampleLocale(tags []string) string {
	if len(tags) > 0 && tags[0] != "" {
		return tags[0]
	}
	return "zh-Hans"
}

func galleryText(language, key string, args ...map[string]any) string {
	if language == "" {
		language = "zh-Hans"
	}
	var values map[string]any
	if len(args) > 0 {
		values = args[0]
	}
	return galleryCatalog.Format(language, key, values)
}

// liveText wraps a locale-keyed lookup helper in a reactive string reader so
// examples resolve translations inside bindings instead of component bodies.
func liveText(lookup func(string, string) string, key string) func() string {
	c := ui.Current()
	return func() string { return lookup(c.Locale(), key) }
}

func liveGallery(key string, args ...map[string]any) func() string {
	c := ui.Current()
	return func() string { return galleryText(c.Locale(), key, args...) }
}

var navigationMessageKeys = map[string]string{
	"工作状态":   "navOrganizedworking_state",
	"工具调用":   "callNavigation",
	"条件筛选器":  "navOrganizedcondition_filter",
	"日期时间滚轮": "navOrganizeddate_time_reels",
	"上下文":    "navOrganizedcontext",
	"状态指示器":  "navOrganizedstatus_indicator",
	"可折叠面板":  "navOrganizedcollapsible_panels",
	"列表与时间线": "navOrganizedlists_timelines",
	"相对时间":   "navOrganizedrelative_time",
	"快捷键":    "navOrganizedshortcuts",
	"任务清单":   "navOrganizedtask_checklist",
	"可撤销操作":  "navOrganizedreversible_actions",
	"流式回复":   "navOrganizedstreaming_replies",
	"派工卡片":   "navOrganizedtask_cards",
	"消息气泡":   "navOrganizedspeech_bubbles",
	"搜索结果":   "navSearchResults",
	"命令面板":   "navCommandPalette",

	"图标选择器": "navIconPicker",
	"颜色选择器": "navColorPicker",

	"文件拖放区":        "navFileDropzone",
	"拖拽排序列表":       "navReorderableList",
	"录音":           "navRecorder",
	"信息列表":         "listNav",
	"事件时间":         "inlineReadoutNavTime",
	"变更统计":         "inlineReadoutNavStats",
	"抽屉":           "navDrawer",
	"对话框":          "navDialog",
	"骨架屏":          "navSkeleton",
	"饼环图":          "navPieChart",
	"柱状图":          "navBarChart",
	"面积图":          "navAreaChart",
	"折线图":          "navLineChart",
	"迷你趋势图":        "navSparkline",
	"描述列表":         "navDescriptions",
	"工作状态条":        "navWorkingBar",
	"活动指示器":        "navActivityIndicator",
	"状态定义":         "navStateDefinitions",
	"会话状态":         "navSessionStatus",
	"基础界面":         "navPartCoreUI",
	"专业与工程":        "navPartEngineering",
	"AI 工作台":       "navPartAIWorkbench",
	"视觉与动效":        "navGroupFoundationsMotion",
	"操作与导航":        "navGroupActionsNavigation",
	"输入与编辑":        "navGroupInputEditing",
	"选择与日期":        "navGroupSelectionDate",
	"内容与集合":        "navGroupContentCollections",
	"反馈与状态":        "navGroupFeedbackStatus",
	"布局、浮层与设置":     "navGroupLayoutOverlaysSettings",
	"数据可视化":        "navGroupDataVisualization",
	"阅读与开发":        "navGroupReadingDeveloper",
	"AI 对话与执行":     "navGroupAIConversation",
	"AI 协同与编排":     "navGroupAIAgentsSessions",
	"AI 观测与装配":     "navGroupAIOpsSetup",
	"设计基础":         "navDesignFoundations",
	"上下文窗口":        "navContextWindow",
	"读数标准":         "navReadingStandards",
	"信息面板":         "navExpandableCard",
	"用量条":          "navUsageMeter",
	"分段选择器":        "navSegmented",
	"切换按钮组":        "navToggleGroup",
	"可调分栏":         "navResizable",
	"基础设置项":        "navSettingsPrimitives",
	"多选卡片":         "navCheckboxCards",
	"单选卡片":         "navRadioCards",
	"外观设置":         "navAppearanceCards",
	"计时器":          "navTimer",
	"环形仪表":         "navGauge",
	"活动地形":         "navigation_activity_terrain",
	"活动热力图":        "navigation_activity_heatmap",
	"文件树":          "navigation_file_tree",
	"默认工作台布局":      "navWorkbenchLayout",
	"会话动作菜单":       "navSessionActionMenu",
	"会话面板":         "navSessionInfoPanel",
	"完整页面":         "navPages",
	"待整理":          "navPending",
	"按钮":           "navButtons",
	"输入框":          "navInputs",
	"多行输入框":        "navTextAreas",
	"组合输入框":        "navCombinedInputs",
	"验证码输入":        "navCodeInputs",
	"数字输入":         "navNumbers",
	"选择控件":         "navChoices",
	"菜单":           "navMenus",
	"菜单栏":          "navMenubars",
	"分隔线":          "navDivider",
	"工具栏":          "navToolbar",
	"链接":           "navLinks",
	"面包屑":          "navBreadcrumbs",
	"标签页":          "navTabs",
	"导航菜单":         "navNavigationMenu",
	"步骤条":          "navSteppers",
	"页面过渡":         "navPageTransition",
	"面板滑出揭示":       "navPanelReveal",
	"文本动效":         "navTextMotion",
	"双态变形图标":       "navMorphIcon",
	"交互底纹":         "navInteractiveBackdrop",
	"液态操作组":        "navActionCluster",
	"浮动面板":         "navFloatingPanel",
	"导航":           "navNavigation",
	"侧边栏":          "navSidebars",
	"分组侧栏":         "navSidebars",
	"排版":           "navTypography",
	"标签":           "navTag",
	"通知提醒":         "navNotification",
	"通知中心":         "ncTitle",
	"徽标":           "navBadge",
	"表格":           "navTable",
	"分页":           "navPagination",
	"数据展示":         "navData",
	"状态与反馈":        "navFeedback",
	"服务状态条":        "navStatusBar",
	"机器视图":         "navMachineView",
	"悬浮卡片":         "navHoverCard",
	"图片查看器":        "navImageViewer",
	"布局与容器":        "navLayout",
	"文章目录":         "navContents",
	"Markdown 阅读器": "navMarkdown",
	"Markdown 编辑器": "navMarkdownEditor",
	"代码展示":         "navCodeDisplay",
	"差异对比":         "navDiffViewer",
	"正文差异":         "navTextDiff",
	"AI 行内编辑":      "navInlineEdit",
	"文本批注":         "navTextAnnotation",
	"代码编辑器":        "navCodeEditor",
	"终端":           "navTerminal",
	"日历":           "navCalendar",
	"日期选择":         "navDatePicker",
	"日期范围":         "navDateRangePicker",
	"日期与时间":        "navDates",
	"数据图表":         "navCharts",
	"快捷键设置":        "navKeybindingsSettings",
	"项目与会话导航":      "navSessions",
	"遮盖文本":         "navSpoiler",
	"消息与过程":        "navMessages",
	"会话输入区":        "navComposer",
	"问答与审批":        "navApprovals",
	"选择器":          "navSelect",
	"滑块":           "navSlider",
	"开关":           "navSwitch",
	"设置开关":         "navSwitchSettings",
	"复选框":          "navCheckbox",
	"复选组合":         "navCheckboxGroup",
	"任务与计划":        "navTasks",
	"文件与 Git":      "navFiles",
	"模型与资源管理":      "navResources",
	"上下文与用量":       "navUsage",
	"工作台外壳":        "navWorkbenchShell",
	"工作台":          "navWorkbench",
	"设置页面":         "navSettings",
	"资源管理页面":       "navResourcePages",
}

func navigationLocalizedText(language, identity string) string {
	if key, ok := navigationMessageKeys[identity]; ok {
		return galleryText(language, key)
	}
	return identity
}

// catalogPurposeKeys resolves catalog entries whose localized purpose lives
// under a component-scoped message key rather than catalog_<id>_purpose.
var catalogPurposeKeys = map[string]string{
	"button-undo-icon":                "undoIconPurpose",
	"button-undo-row":                 "undoRowPurpose",
	"button-undo-text":                "undoTextPurpose",
	"capacity-projection":             "usageProjectionDescription",
	"composer-orchestration":          "composerOrchPurpose",
	"context-percent-standard":        "contextPercentDescription",
	"context-usage":                   "usageContextDescription",
	"context-window-compaction":       "contextWindowPurpose",
	"descriptions-icons":              "metadataPurpose0",
	"descriptions-interactive":        "metadataPurpose1",
	"descriptions-statistic":          "descriptionsDescription6",
	"expandable-card-actions":         "expandCardPurpose3",
	"expandable-card-compact":         "expandCardPurpose0",
	"expandable-card-description":     "expandCardPurpose1",
	"expandable-card-flat":            "expandCardPurpose5",
	"expandable-card-flat-stack":      "expandCardPurpose6",
	"expandable-card-morph":           "expandCardPurpose4",
	"expandable-card-updates":         "expandCardPurpose2",
	"gauge-basic":                     "gaugePurpose0",
	"bar-strip":                       "usageBarStripDescription",
	"gauge-compact":                   "gaugePurpose3",
	"gauge-range":                     "gaugePurpose2",
	"gauge-threshold":                 "gaugePurpose1",
	"gauge-unavailable":               "gaugePurpose4",
	"menu-control":                    "menuControlPurpose",
	"menu-worktree":                   "menuWorktreePurpose",
	"model-selector-basic-reasoning":  "modelSelectorBasicPurpose",
	"model-selector-codex-ultra":      "modelSelectorCodexPurpose",
	"path-picker-dialog":              "pathPickerBrowserPurpose",
	"path-picker-input":               "pathPickerInputPurpose",
	"pie-basic":                       "piePurpose0",
	"pie-donut":                       "piePurpose1",
	"pie-linked":                      "piePurpose3",
	"pie-metric":                      "piePurpose2",
	"project-navigation-hover-cards":  "projectNavHoverDescription",
	"project-navigation-row-elements": "projectNavRowsDescription",
	"project-navigation-settings":     "projectNavSettingsDescription",
	"project-navigation-workbench":    "projectNavWorkbenchDescription",
	"quota-pool-badge":                "quotaPoolBadgePurpose",
	"quota-pool-rail":                 "quotaPoolRailPurpose",
	"quota-pool-submerged":            "quotaPoolSubmergedPurpose",
	"quota-pool-workbench":            "quotaPoolWorkbenchPurpose",
	"reading-reset":                   "usageResetRowDescription",
	"reading-stacked":                 "usageStackedDescription",
	"recorder-inplace":                "recorderInPlaceDescription",
	"reorderable-grid":                "reorderListDemoPurpose5",
	"reorderable-list-header":         "reorderListDemoPurpose6",
	"reorderable-list-visibility":     "reorderListDemoPurpose4",
	"resizable-horizontal":            "layoutPurpose0",
	"resizable-nested":                "layoutPurpose4",
	"resizable-percent":               "layoutPurpose2",
	"resizable-restore":               "layoutPurpose5",
	"resizable-three":                 "layoutPurpose3",
	"resizable-vertical":              "layoutPurpose1",
	"select-minimal":                  "metadataPurpose2",
	"select-minimal-search":           "metadataPurpose3",
	"send-button-standard":            "sendButtonPurpose",
	"session-runtime-badges":          "sessionRuntimeDescription",
	"session-status-standard":         "sessionStandardDescription",
	"sidebar-icons":                   "sidebarCatalogEntry01",
	"sidebar-navigation":              "sidebarCatalogEntry01",
	"table-details":                   "tableDetailsPurpose",
	"timer-appearance":                "timerPurpose1",
	"timer-basic":                     "timerPurpose0",
	"timer-controls":                  "timerPurpose6",
	"timer-countdown":                 "timerPurpose5",
	"timer-formats":                   "timerPurpose3",
	"timer-sizes":                     "timerPurpose2",
	"timer-states":                    "timerPurpose4",
	"usage-basic":                     "usageBasicDescription",
	"usage-compact":                   "usageCompactDescription",
	"usage-near-limit":                "usageNearDescription",
	"usage-over-limit":                "usageOverDescription",
	"usage-segmented":                 "usageSegmentedDescription",
	"usage-unknown":                   "usageUnknownDescription",
}

func rawCatalogText(language string, entry CatalogEntry, field string) string {
	if field == "purpose" && entry.PurposeKey != "" {
		if _, _, ok := galleryCatalog.Message("zh-Hans", entry.PurposeKey); ok {
			return galleryText(language, entry.PurposeKey)
		}
	}
	key := "catalog_" + strings.ReplaceAll(entry.key, "-", "_") + "_" + field
	if _, _, ok := galleryCatalog.Message("zh-Hans", key); ok {
		return galleryText(language, key)
	}
	if field == "purpose" {
		if alt, ok := catalogPurposeKeys[entry.key]; ok {
			if _, _, ok := galleryCatalog.Message("zh-Hans", alt); ok {
				return galleryText(language, alt)
			}
		}
		return entry.Purpose
	}
	return entry.ShortName
}

func catalogText(language string, entry CatalogEntry, field string) string {
	switch field {
	case "name":
		return componentNames(language, entry).local
	case "purpose":
		return componentNames(language, entry).purpose
	case "short":
		return componentNames(language, entry).short
	default:
		return rawCatalogText(language, entry, field)
	}
}

// catalogSummary uses an optional directory-only sentence from the existing
// locale catalog. Detail purposes remain authoritative and are the fallback for
// entries without a short summary; text is never cut to an arbitrary length.
func catalogSummary(language string, entry CatalogEntry) string {
	return componentNames(language, entry).summary
}

func displayName(language string, entry CatalogEntry) string {
	return componentNames(language, entry).title
}

func navigationText(language, identity string) string {
	if language == "" {
		language = galleryCatalog.Source()
	}
	if names := catalogNameIndex(language); names != nil {
		if label, ok := names.navigation[identity]; ok {
			return label
		}
	}
	return navigationShortText(language, identity, navigationEnglishNames[identity])
}

// ConfigureLanguage connects the application-owned locale switch. No component
// or view changes global language/persistence on its own.
func (s *State) ConfigureLanguage(change func(string)) { s.setLocale = change }

// WindowTitle localizes the host-owned native window title.
func WindowTitle(language string) string { return galleryText(language, "windowTitle") }

func navigationShortText(language, identity, english string) string {
	if language == "en" || strings.HasPrefix(language, "en-") {
		return english
	}
	return navigationLocalizedText(language, identity)
}
