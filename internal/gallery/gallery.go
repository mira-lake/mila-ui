// Package gallery implements the interactive component showcase and usage browser.
package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"

	// State holds only this window's local demonstration state.
	"github.com/mira-lake/mila-ui/ui/theme"
)

type State struct {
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

	locale             string
	setLocale          func(string)
	cardExamples       catalogCardExamples
	Browser            browserState
	workbench          *workbench.State
	workbenchReturnLoc string
	windowControls     WindowControls
	ComponentsOnly     bool
	PreviewVersion     string
	PreviewCommit      string
	Mode               string
	Query              string
	Category           string
	closed             bool
	update             func(func())

	fontFamily               string
	Appearance               *theme.Appearance
	appearanceSelection      theme.AppearanceMode
	appearanceTint           theme.Tint
	tintPreviewing           bool
	motionPolicy             motion.Policy
	zoom                     float32
	zoomPending              bool
	tooltipDelay             time.Duration
	codeStyle                codeblock.CodeStyle
	readingWidth             string
	HighContrast             bool
	HighContrastDiff         bool
	Dark                     bool
	Page                     int
	Size                     button.Size
	Disabled, Busy, Reduced  bool
	Count                    int
	Last                     string
	Scroll                   []ui.ScrollState
	sidebarForms             *sidebarDemo
	projectNavigation        projectNavigationExamples
	ButtonFamily             buttonFamilyDemo
	SendButtons              sendButtonFamily
	PixelButtons             pixelButtonFamily
	SlideConfirms            slideConfirmFamily
	InputFamily              inputFamilyDemo
	FloatInputs              floatInputFamily
	AutoValueInputs          autoValueInputFamily
	Skeletons                skeletonFamily
	StatusIndicator          statusIndicatorDemo
	StatusBars               statusBarFamily
	MachineViews             machineViewFamily
	TaskChecklist            taskChecklistFamily
	toolCall                 toolCallDemo
	toolCallModule           *toolCallDemo
	settingsPrimitives       settingsPrimitivesDemo
	moduleSettingsPrimitives settingsPrimitivesDemo
	appearanceSettings       appearance.SettingsState
	moduleAppearanceSettings appearance.SettingsState
	drawerAppearanceSettings appearance.SettingsState
	designFoundation         designFoundationFamily
	ExpandableTexts          expandableTextFamily
	fileTypeIcons            fileTypeIconsDemo
	moduleFileTypeIcons      fileTypeIconsDemo
	speechBubbleLines        [3]float64
	moduleSpeechBubbleLines  [3]float64
	speechBubbleInline       speechBubbleInlineDemo
	moduleSpeechBubbleInline speechBubbleInlineDemo
	messageNavs              [2]*messageNavDemo
	moduleMessageNavs        [2]*messageNavDemo
	tableOfContents          *contentsDemo
	moduleTableOfContents    *contentsDemo
	taskCards                [2]*dispatchHost
	moduleTaskCards          [2]*dispatchHost
	AITodo                   todoDemo
	AITodoModule             todoDemo
	AITodoPreview            todoDemo
	TaskMonitor              taskMonitorDemo
	TaskMonitorModule        taskMonitorDemo
	TaskMonitorPreview       taskMonitorDemo
	Spinner                  spinnerDemo
	ProgressRing             progressRingDemo
	ScrollProgress           scrollProgressFamily
	Steppers                 stepperFamily
	Tabs                     tabsFamily
	Breadcrumbs              breadcrumbFamily
	Segmented                segmentedFamily
	PageTransitions          pageTransitionFamily
	Compare                  compareFamily
	PanelReveals             panelRevealFamily
	TextMotions              textMotionFamily
	MorphIcons               morphIconFamily
	Backdrops                backdropFamily
	ActionClusters           actionClusterFamily
	FloatingPanels           floatingPanelFamily
	ToggleGroup              toggleGroupFamily
	Layouts                  layoutFamily
	CheckboxCards            checkboxCardFamily
	RadioCards               radioCardFamily
	Tags                     tagFamily
	FileTrees                fileTreeFamily
	CodeBlocks               codeBlockFamily
	CodeEditors              codeEditorFamily
	DiffViewers              diffViewerFamily
	TurnChanges              turnChangesFamily
	TextDiffs                textDiffFamily
	InlineEdits              inlineEditFamily
	Annotations              annotationFamily
	MarkdownReaders          markdownReaderFamily
	MarkdownEditors          markdownEditorFamily
	Heatmaps                 heatmapFamily
	Terrains                 terrainFamily
	Badges                   badgeFamily
	Gauges                   gaugeFamily
	Lists                    listFamily
	ReorderLists             reorderListFamily
	Timers                   timerFamily
	InlineReadouts           inlineReadoutFamily
	NoticeFamily             notificationFamily
	NotificationCenter       [3]notificationCenterDemo
	PieCharts                pieChartFamily
	BarCharts                barChartFamily
	BarSegmented             barSegmentedFamily
	AreaCharts               areaChartFamily
	LineCharts               lineChartFamily
	Sparklines               sparklineFamily
	WorkingBars              workingBarFamily
	Calendars                calendarFamily
	Filters                  filterFamily
	DateReels                dateReelFamily
	Tables                   tableFamily
	SelectionToolbars        selectionToolbarFamily
	TreeTables               treeTableFamily
	Paginations              paginationFamily
	Links                    linkFamily
	Menus                    menuFamily
	IdentityMenus            identityMenuFamily
	DescriptiveMenus         descriptiveMenuFamily
	ControlMenus             controlMenuFamily
	HoldMenus                holdMenuFamily
	WorktreeMenus            worktreeMenuFamily
	Sliders                  sliderFamily
	Selects                  selectFamily
	Switches                 switchFamily
	Checkboxes               checkboxFamily
	NavScroll                ui.ScrollState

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
		Scroll:          make([]ui.ScrollState, len(pageNames)),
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
	return s
}

// AdoptAppearance updates the gallery window's active theme and appearance state.
func (s *State) AdoptAppearance(a *theme.Appearance) {
	if a == nil {
		return
	}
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

func action(c *ui.Context, key, label string, o button.Style, fn func()) {
	c.Key(key)
	button.StyleButton(c, ui.Button(c, label), o).OnClick(fn)
}

func text(c *ui.Context, s string, size float32, color ui.Color) {
	ui.Text(c, s).FontSize(size).TextColor(color).LineHeight(1.55)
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

func catalogCategoryLabel(locale, category string) string {
	if category == "" || category == "全部分类" {
		return galleryText(locale, "shellAllCategories")
	}
	if key, ok := catalogCategoryKeys[category]; ok {
		return galleryText(locale, key)
	}
	return category
}

func (s *State) fallbackCategorySelect(c *ui.Context) {
	locale := c.Locale()
	identities := append([]string{"全部分类"}, catalogCategories...)
	if s.Category == "" {
		s.Category = "全部分类"
	}
	options := make([]string, len(identities))
	label := catalogCategoryLabel(locale, "全部分类")
	for i, cat := range identities {
		options[i] = catalogCategoryLabel(locale, cat)
		if s.Category == cat {
			label = options[i]
		}
	}
	ui.Select(c, &label, options).Label(galleryText(locale, "shellCategoryFilter")).FillWidth().OnChange(func() {
		for i, opt := range options {
			if label == opt {
				s.Category = identities[i]
				return
			}
		}
	})
}

// componentView builds the non-browser fallback shell.
func (s *State) componentView(c *ui.Context) {
	t := c.Theme()
	p := theme.TokensOf(c)
	locale := c.Locale()
	width, _ := c.Size()
	narrow := width < 720
	ui.Column(c).Fill().Background(t.Background).Children(func() {
		layout := ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch)
		if narrow {
			layout.Column()
		}
		layout.Children(func() {
			nav := ui.Scroll(c).TrackScroll(&s.NavScroll).Padding(24, 20).Gap(12)
			if narrow {
				nav.Row().Wrap().Padding(12, 20)
			} else {
				nav.Width(208).HeightPercent(100).BorderWidth(0, 1, 0, 0).BorderColor(t.Border.Alpha(.5))
			}
			nav.Children(func() {
				if narrow {
					entries := Catalog()
					labels := make([]string, len(entries))
					for i, entry := range entries {
						labels[i] = catalogLabel(entry, entry.Name)
					}
					current := catalogEntry(s.Page)
					label := catalogLabel(current, current.Name)
					ui.Select(c, &label, labels).Label(galleryText(locale, "shellDirectory")).FillWidth().OnChange(func() {
						s.Recorders.stopMicrophones()
						for i, n := range labels {
							if n == label {
								s.Page = entries[i].Index
							}
						}
					})
					return
				}
				if !narrow {
					text(c, galleryText(locale, "shellDirectory"), 12, p.Text.Tertiary)
				}
				input.StyleInput(c, ui.TextInput(c, &s.Query)).Label(galleryText(locale, "shellSearchLabel")).FillWidth()
				s.fallbackCategorySelect(c)
				for _, entry := range searchCatalogView(s.Query, s.Category) {
					i := entry.Index
					v := button.Quiet
					if i == s.Page {
						v = button.Neutral
					}
					c.Key(fmt.Sprint("nav", i))
					button.StyleButton(c, ui.Button(c, catalogLabel(entry, entry.Name)), button.Style{Variant: v}).
						FillWidth().Justify(ui.Start).OnClick(func() { s.Recorders.stopMicrophones(); s.Page = i })
				}
			})
			pad := float32(32)
			if narrow {
				pad = 20
			}
			viewportWidth := width
			if !narrow {
				viewportWidth -= 208
			}
			viewportWidth = componentViewportWidth(s.Page, viewportWidth, pad)
			s.componentBody(c, viewportWidth, pad, narrow)
		})
	})
}

// componentBody renders an interactive example under its configured frame.
func (s *State) componentBody(c *ui.Context, viewportWidth, pad float32, narrow bool) {
	entry := catalogEntry(s.Page)
	size := demoSize{max(float32(0), viewportWidth-2*pad), pad, narrow}
	c.Key(fmt.Sprint("page", s.Page))
	var container ui.Element
	if entry.frame == scrollFrame {
		container = ui.Scroll(c).TrackScroll(&s.Scroll[s.Page]).Grow(1).MinWidth(0).Padding(pad).Gap(28)
	} else {
		container = ui.Column(c).Grow(1).MinWidth(0).MinHeight(0)
	}
	container.MaxWidth(viewportWidth).Children(func() {
		if entry.frame == insetFrame {
			ui.Column(c).Fill().Padding(pad).Children(func() { entry.render(s, c, size) })
			return
		}
		entry.render(s, c, size)
		if entry.frame == scrollFrame {
			text(c, galleryText(c.Locale(), "shellFallbackFooter"), 12, theme.TokensOf(c).Text.Tertiary)
		}
	})
}

func (s *State) foundation(c *ui.Context) {
	width, _ := c.Size()
	for _, section := range s.designFoundationSections() {
		c.Key(section.ID)
		ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
			ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
			section.Body(c, width)
		})
	}
}
