// Package gallery implements the interactive component showcase and usage browser.
package gallery

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"

	"github.com/mira-lake/mila-ui/ui/theme"
)

// State holds the demonstration data for one gallery window.
type State struct {
	window         *galleryWindow
	Composers      composerFamily
	ModelSelectors modelSelectorFamily
	QuotaPools     quotaPoolFamily
	PathPickers    pathPickerFamily
	EnvEditors     envEditorFamily
	Dividers       dividerFamily
	TagInputs      tagInputFamily

	EditableTexts            [2]editableTextDemo
	EditableModules          [2]editableTextDemo
	EditablePreviews         [2]editableTextDemo
	SearchResults            searchResultsFamily
	CommandPalettes          commandPaletteFamily
	ThreadInfoNavigate       func(string)
	ThreadInfos              [2]threadInfoModel
	ThreadInfoGits           [2]threadInfoGitModel
	ThreadInfoChanges        [2]threadInfoChangesModel
	ThreadInfoArtifacts      [2]threadInfoArtifactsModel
	ThreadInfoFiles          [2]threadInfoFilesModel
	ThreadInfoCollaborations [2]threadInfoCollaborationModel
	Recorders                recorderFamily
	Drawers                  drawerFamily
	Dialogs                  dialogFamily
	Spoilers                 spoilerFamily
	SessionStatuses          sessionStatusFamily
	SessionRuntimeBadges     sessionRuntimeBadgesFamily
	NavRows                  navRowsFamily
	SessionHoverCards        sessionHoverCardsFamily
	NavWorkbench             navWorkbenchFamily
	NavSettings              navWorkbenchFamily
	ContextPercents          contextPercentFamily
	ContextWindows           contextWindowFamily
	UsageMeters              usageFamily
	ExpandableCards          expandableCardFamily
	Metadata                 metadataFamily
	ColorPickers             colorPickerFamily
	IconPickers              iconPickerFamily
	Dropzones                dropzoneFamily
	HoverCards               hoverCardFamily
	HelpTips                 helpTipFamily
	Toolbars                 toolbarFamily
	ImageViewers             imageViewerFamily
	MessageImages            messageImagesFamily

	locale         string
	setLocale      func(string)
	cardExamples   catalogCardExamples
	Browser        browserState
	ComponentsOnly bool
	PreviewVersion string
	PreviewCommit  string
	Mode           string
	Query          string
	Category       string
	closed         bool
	update         func(func())

	fontFamily                    string
	Appearance                    *theme.Appearance
	appearanceSelection           theme.AppearanceMode
	appearanceTint                theme.Tint
	tintPreviewing                bool
	motionPolicy                  motion.Policy
	zoom                          float32
	zoomPending                   bool
	tooltipDelay                  time.Duration
	codeStyle                     codeblock.CodeStyle
	readingWidth                  string
	HighContrast                  bool
	HighContrastDiff              bool
	Dark                          bool
	Page                          int
	Scroll                        []*ui.ScrollState
	sidebarForms                  *sidebarDemo
	projectNavigation             projectNavigationExamples
	ButtonFamily                  buttonFamilyDemo
	SendButtons                   sendButtonFamily
	PixelButtons                  pixelButtonFamily
	SlideConfirms                 slideConfirmFamily
	InputFamily                   inputFamilyDemo
	FloatInputs                   floatInputFamily
	AutoValueInputs               autoValueInputFamily
	Skeletons                     skeletonFamily
	StatusIndicator               statusIndicatorDemo
	StatusBars                    statusBarFamily
	MachineViews                  machineViewFamily
	TaskChecklist                 taskChecklistFamily
	toolCall                      toolCallDemo
	toolCallModule                *toolCallDemo
	toolCallThinking              toolCallThinkingDemo
	moduleToolCallThinking        toolCallThinkingDemo
	storyVisible                  *ui.Signal[bool]
	settingsPrimitives            settingsPrimitivesDemo
	moduleSettingsPrimitives      settingsPrimitivesDemo
	appearanceSettings            appearance.SettingsState
	moduleAppearanceSettings      appearance.SettingsState
	drawerAppearanceSettings      appearance.SettingsState
	designFoundation              designFoundationFamily
	ExpandableTexts               expandableTextFamily
	fileTypeIcons                 fileTypeIconsDemo
	moduleFileTypeIcons           fileTypeIconsDemo
	speechBubbleLines             [3]float64
	moduleSpeechBubbleLines       [3]float64
	speechBubbleInline            speechBubbleInlineDemo
	moduleSpeechBubbleInline      speechBubbleInlineDemo
	speechBubbleTranslation       speechBubbleTranslationDemo
	moduleSpeechBubbleTranslation speechBubbleTranslationDemo
	messageNavs                   [2]*messageNavDemo
	moduleMessageNavs             [2]*messageNavDemo
	tableOfContents               *contentsDemo
	moduleTableOfContents         *contentsDemo
	taskCards                     [2]*dispatchHost
	moduleTaskCards               [2]*dispatchHost
	AITodo                        todoDemo
	AITodoModule                  todoDemo
	AITodoPreview                 todoDemo
	TaskMonitor                   taskMonitorDemo
	TaskMonitorModule             taskMonitorDemo
	TaskMonitorPreview            taskMonitorDemo
	Spinner                       spinnerDemo
	ProgressRing                  progressRingDemo
	ScrollProgress                scrollProgressFamily
	Steppers                      stepperFamily
	Tabs                          tabsFamily
	Breadcrumbs                   breadcrumbFamily
	Segmented                     segmentedFamily
	PageTransitions               pageTransitionFamily
	Compare                       compareFamily
	PanelReveals                  panelRevealFamily
	TextMotions                   textMotionFamily
	MorphIcons                    morphIconFamily
	Backdrops                     backdropFamily
	ActionClusters                actionClusterFamily
	FloatingPanels                floatingPanelFamily
	ToggleGroup                   toggleGroupFamily
	Layouts                       layoutFamily
	CheckboxCards                 checkboxCardFamily
	RadioCards                    radioCardFamily
	Tags                          tagFamily
	FileTrees                     fileTreeFamily
	CodeBlocks                    codeBlockFamily
	CodeEditors                   codeEditorFamily
	DiffViewers                   diffViewerFamily
	TurnChanges                   turnChangesFamily
	TextDiffs                     textDiffFamily
	InlineEdits                   inlineEditFamily
	Annotations                   annotationFamily
	MarkdownReaders               markdownReaderFamily
	MarkdownEditors               markdownEditorFamily
	Heatmaps                      heatmapFamily
	Terrains                      terrainFamily
	Badges                        badgeFamily
	Gauges                        gaugeFamily
	Lists                         listFamily
	ReorderLists                  reorderListFamily
	Timers                        timerFamily
	InlineReadouts                inlineReadoutFamily
	NoticeFamily                  notificationFamily
	NotificationCenter            [3]notificationCenterDemo
	Approvals                     [len(approvalIDs)]approvalOwners
	PieCharts                     pieChartFamily
	BarCharts                     barChartFamily
	BarSegmented                  barSegmentedFamily
	AreaCharts                    areaChartFamily
	LineCharts                    lineChartFamily
	Sparklines                    sparklineFamily
	WorkingBars                   workingBarFamily
	Calendars                     calendarFamily
	Filters                       filterFamily
	DateReels                     dateReelFamily
	Tables                        tableFamily
	SelectionToolbars             selectionToolbarFamily
	TreeTables                    treeTableFamily
	Paginations                   paginationFamily
	Links                         linkFamily
	Menus                         menuFamily
	IdentityMenus                 identityMenuFamily
	DescriptiveMenus              descriptiveMenuFamily
	ControlMenus                  controlMenuFamily
	HoldMenus                     holdMenuFamily
	WorktreeMenus                 worktreeMenuFamily
	Sliders                       sliderFamily
	Selects                       selectFamily
	Switches                      switchFamily
	Checkboxes                    checkboxFamily
	NavScroll                     *ui.ScrollState

	CompactDescriptions compactDescriptionsFamily
	Shortcuts           shortcutFamily
	Keybindings         keybindingsFamily
}

// New returns the initial gallery model.
func New() *State {
	s := &State{
		Shortcuts:       newShortcutFamily(),
		Metadata:        newMetadataFamily(),
		Skeletons:       newSkeletonFamily(),
		Layouts:         newLayoutFamily(),
		Segmented:       newSegmentedFamily(),
		PageTransitions: newPageTransitionFamily(),
		Compare:         newCompareFamily(),
		PanelReveals:    newPanelRevealFamily(),
		TextMotions:     newTextMotionFamily(),
		MorphIcons:      newMorphIconFamily(),
		Backdrops:       newBackdropFamily(),
		ActionClusters:  newActionClusterFamily(),
		FloatingPanels:  newFloatingPanelFamily(),
		ToggleGroup:     newToggleGroupFamily(),
		Steppers:        newStepperFamily(),
		Tabs:            newTabsFamily(),
		Tags:            newTagFamily(),
		SlideConfirms:   newSlideConfirmFamily(),
		FloatInputs:     newFloatInputFamily(),
		AutoValueInputs: newAutoValueInputFamily(),
		CheckboxCards:   newCheckboxCardFamily(),
		RadioCards:      newRadioCardFamily(),
		Badges:          newBadgeFamily(),
		Links:           newLinkFamily(),
		Menus:           newMenuFamily(),
		HoldMenus:       newHoldMenuFamily(),
		WorktreeMenus:   newWorktreeMenuFamily(),
		Sliders:         newSliderFamily(),
		Selects:         newSelectFamily(),
		Switches:        newSwitchFamily(),
		Checkboxes:      newCheckboxFamily(),
		TaskChecklist:   newTaskChecklists(),
		AITodo:          todoDemo{completed: 1},
		AITodoModule:    todoDemo{completed: 1},
		AITodoPreview:   todoDemo{completed: 1},
		NavScroll:       ui.NewScrollState(),
		zoom:            1,
		readingWidth:    "regular",
	}
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
	s.ThreadInfoNavigate = func(code string) {
		if entry, ok := LookupCatalogCode(code); ok {
			s.browserNavigate(entry.Index, "~")
		}
	}
	s.WorkingBars = newWorkingBarFamily()
	s.LineCharts = newLineChartFamily()
	s.Sparklines = newSparklineFamily()
	s.Recorders.open = availableMicrophone()
	s.Browser.init()
	return s
}

// AdoptAppearance updates the gallery window's active theme and appearance state.
func (s *State) AdoptAppearance(a *theme.Appearance) {
	if a == nil {
		return
	}
	s.applyAppearance(a)
	s.settingsChanged()
}

// applyAppearance also runs before binding a window, when there are no
// readers to notify and a previous window may still be retiring.
func (s *State) applyAppearance(a *theme.Appearance) {
	if a.Options.Typography.UIFont == "" && s.fontFamily != "" {
		a.Theme.Font = s.fontFamily
	}
	a.Theme.TooltipDelay = s.tooltipDelay
	s.Appearance = a
	if !s.tintPreviewing {
		s.appearanceTint = a.Options.Tint
	}
	s.Dark = a.Theme.Dark
	s.HighContrast = a.Options.HighContrast
	s.HighContrastDiff = a.Options.HighContrastDiff
	s.appearanceSelection = theme.ModeOf(a.Theme)
	s.RadioCards.Forms[6].Mode = s.appearanceSelection
	s.RadioCards.Modules[6].Mode = s.appearanceSelection
}

// pageNames is a derived compatibility view for indexed entries.
var pageNames []string

func init() { pageNames = legacyPageNames() }

// PageCount reports discoverable examples; retired numeric slots are not examples.
func PageCount() int { return len(catalogEntries) }

func action(key, label string, o button.Style, fn func()) {
	button.Button(label, button.Options{Style: o}).Key(key).OnClick(fn)
}

func text(s string, size float32, color style.Color) {
	ui.Text(s).Style(style.FontSize(size), style.TextColor(color), style.LineHeight(1.55))
}

var catalogCategoryKeys = map[string]string{
	"基础与动作":     "shellCatBasics",
	"输入与选择":     "shellCatInput",
	"导航与组织":     "shellCatNav",
	"布局与容器":     "shellCatLayout",
	"数据展示":      "shellCatData",
	"反馈与状态":     "shellCatFeedback",
	"阅读与媒体":     "shellCatReading",
	"Mila 专用组合": "shellCatMila",
}

func galleryWithReduced[B ui.BoolValue](local B, build func(), attrs ...style.Attr) ui.Element {
	read, _, _ := readers.Bool(local)
	el := theme.WithReducedMotion(readers.FlagOf(read), build)
	if len(attrs) > 0 {
		el.Style(attrs...)
	}
	return el
}

func galleryWithReducedOverlay[B ui.BoolValue](local B, build func()) ui.Element {
	read, _, _ := readers.Bool(local)
	return theme.WithReducedMotion(readers.FlagOf(read), build).
		Style(paintutil.AnchorStyle).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true)
}

func galleryReduced(reduced bool, build func(), attrs ...style.Attr) {
	if !reduced {
		build()
		return
	}
	galleryWithReduced(prop.True, build, attrs...)
}

func catalogCategoryLabel(locale, category string) string {
	if category == "" || category == "全部分类" {
		return galleryText(locale, "shellAllCategories")
	}
	if key, ok := catalogCategoryKeys[category]; ok {
		return galleryText(locale, key)
	}
	return category
}
