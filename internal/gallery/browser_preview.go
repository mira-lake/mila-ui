package gallery

import (
	"embed"
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/quotapool"
	"github.com/mira-lake/mila-ui/x/taskcard"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
	"github.com/mira-lake/mila-ui/x/todo"
	"github.com/mira-lake/mila-ui/x/toolcall"
	"github.com/mira-lake/mila-ui/x/working"
)

//go:embed preview-assets/*.png
var browserPreviewFiles embed.FS

// retainsHiddenCatalogPreview reports whether a visited directory card mounts
// native widget state (editors, local scrollbars, pinned inspection focus or
// open searchable popups) that must stay in the hidden tree across offscreen
// scrolling or detail visits. Unvisited offscreen cards and model-bound
// read-only previews do not mount here.
func (s *State) retainsHiddenCatalogPreview(e CatalogEntry) bool {
	if !e.LivePreview || !s.Browser.VisitedCatalogCards[e.Code] || !s.Browser.InteractedCatalogCards[e.Code] {
		return false
	}
	if e.key == "slider-input" || e.key == "env-editor" || e.key == composerShellID || e.key == composerCompletionID || e.key == composerAttachmentsID || e.key == composerToolbarID || e.key == modelSelectorSessionID || e.key == modelSelectorBasicID || e.key == modelSelectorCodexID {
		return true
	}
	if !e.Legacy && (e.Topic == "input" || e.Topic == "textarea") {
		return true
	}
	if index := codeEditorIndex(e.key); index >= 0 {
		return s.CodeEditors.Previews[index] != nil
	}
	if index := fileTreeIndex(e.key); index >= 0 {
		d := s.FileTrees.Previews[index]
		if d == nil {
			return false
		}
		if index == 7 {
			return d.Tree.QueryValue() != ""
		}
		return true
	}
	if e.key == contextPercentID || usageMeterIndex(e.key) >= 0 || calendarIndex(e.key) >= 0 || dateReelIndex(e.key) >= 0 || sidebarIndex(e.key) >= 0 || tabsIndex(e.key) >= 0 || reorderListIndex(e.key) >= 0 {
		return true
	}
	if e.key == "tag-input-suggestions" || e.key == "select-search" || e.key == "select-multiple-search" || e.key == "tag-editable" || e.key == colorPickerID {
		return true
	}
	return false
}

func renderToolCallTileGroup(prefs *toolCallIconSettings, rows func()) {
	owner := ui.Column().Key("tool-preview-group").Style(style.Width(style.Fill), style.MinWidth(0))
	state := &toolcall.GroupState{}
	ui.OnCleanup(state.Dismiss)
	owner.Children(func() {
		prefs.mountToolGroup("", state, toolcall.GroupOptions{
			Header: toolcall.Options{Name: browserLabel("callGroupName"), Icon: icons.Layers(), Succeeded: prop.True, HideStatusText: prop.True},
			Rows:   rows,
		}).Key("group")
	})
}

// A binding holds only immutable form identity. Model and native state belong
// to the window rendering the card, and are touched only when it mounts.
type previewSpec struct {
	draw  func(*State, int)
	index int
}

var catalogCardRenderers []previewSpec

func init() {
	catalogCardRenderers = make([]previewSpec, len(catalogEntries))
	for _, e := range catalogEntries {
		catalogCardRenderers[e.slot] = selectCatalogPreview(e)
	}
}

func (s *State) browserPreview(e CatalogEntry) {
	if e.slot >= 0 && e.slot < len(catalogCardRenderers) && catalogEntries[e.slot].key == e.key {
		if spec := catalogCardRenderers[e.slot]; spec.draw != nil {
			spec.draw(s, spec.index)
			return
		}
	}
	if e.Code != "" {
		if resolved, ok := LookupCatalogCode(e.Code); ok {
			if spec := catalogCardRenderers[resolved.slot]; spec.draw != nil {
				spec.draw(s, spec.index)
				return
			}
		}
	}
	if spec := selectCatalogPreview(e); spec.draw != nil {
		spec.draw(s, spec.index)
		return
	}
	ui.Text(browserLabel("previewOpenExample")).Style(style.TextColor(style.Palette.TextMuted))
}

func (s *State) staticCatalogPreview(code string) {
	c := ui.Current()
	ui.DynamicOn(func() bool { return c.Theme().Dark }, func(dark bool) {
		b := &s.Browser
		if b.Images == nil || b.ImageDark != dark {
			b.Images = make(map[string]ui.ImageSource)
			b.ImageDark = dark
		}
		src := b.Images[code]
		if src == nil {
			mode := "light"
			if dark {
				mode = "dark"
			}
			data, err := browserPreviewFiles.ReadFile(fmt.Sprintf("preview-assets/%s-%s.png", mode, code))
			if err == nil {
				src, err = ui.DecodeImage(data)
				if err == nil {
					b.Images[code] = src
				}
			}
		}
		if src != nil {
			ui.Image(func() ui.ImageSource { return src }).Style(style.Width(style.Fill), style.Height(152))
		} else {
			ui.Text(browserLabel("previewOpenExample")).Style(style.FontSize(14), style.TextColor(style.Palette.TextMuted))
		}
	})
}

// The automatic examples already bind their reader and source to Style.
// Feed that signal while mounted and leave examples with a theme picker
// under local control. The renderer must not freeze a global override.
func (s *State) mountedCodeStyle(name *ui.Signal[string], inherit bool) codeblock.CodeStyle {
	if !inherit {
		return codeblock.CodeStyleAuto
	}
	if s.window == nil {
		return s.codeStyle
	}
	readers.WatchString(func() string { return string(s.liveSettings().CodeStyle) }, func(next, _ string) {
		if codeblock.CodeStyle(next) == codeblock.CodeStyleAuto {
			next = string(codeblock.CodeStyleMila)
		}
		name.Set(next)
	})
	return codeblock.CodeStyleAuto
}

var conditionFilterPreviewIDs = [...]string{"condition-filter", "condition-filter-sidebar", "condition-filter-cascading"}

func editableTextPreviewIndex(id string) int { return stringIndex(editableTextIDs[:], id) }
func identityMenuPreviewIndex(id string) int { return stringIndex(identityMenuIDs[:], id) }
func paginationPreviewIndex(id string) int   { return stringIndex(paginationIDs[:], id) }

func previewStatic(s *State, slot int) { s.staticCatalogPreview(catalogEntries[slot].Code) }
func previewNamed(s *State, slot int)  { s.renderNamedPreview(catalogEntries[slot].key) }

func previewDivider(s *State, index int) {
	renderDivider(index, s.Dividers.demo(index, true, false), true)
}
func previewEditableText(s *State, index int) {
	renderEditableText(index, &s.EditablePreviews[index])
}
func previewSkeleton(_ *State, index int) { renderSkeleton(index, &skeletonDemo{}, true) }
func previewTreeTable(s *State, index int) {
	renderTreeTable(index, s.TreeTables.demo(index, true, false), true)
}
func previewSidebar(s *State, index int) {
	if index == projectNavigationFormIndex {
		projectNavigationExample(&s.projectNavigation.preview).render(true)
		return
	}
	renderSidebarForm(index, &s.sidebarExamples().Previews[index], true)
}
func previewStepper(s *State, index int) { renderStepper(index, &s.Steppers.ensure().Previews[index]) }
func previewTabs(s *State, index int)    { renderTabs(index, &s.Tabs.ensure().Previews[index], true) }
func previewBreadcrumb(s *State, index int) {
	renderBreadcrumb(index, &s.Breadcrumbs.Previews[index], s.sourceRef())
}
func previewFloatingPanel(s *State, index int) {
	renderFloatingPanel(index, &s.FloatingPanels.ensure().Previews[index], true)
}
func previewSegmented(s *State, index int) {
	renderSegmented(index, &s.Segmented.ensure().Previews[index])
}
func previewCheckboxCards(s *State, index int) {
	renderCheckboxCards(index, &s.CheckboxCards.ensure().Previews[index])
}
func previewToggleGroup(s *State, index int) {
	renderToggleGroup(index, &s.ToggleGroup.ensure().Previews[index])
}
func previewRadioCards(s *State, index int) {
	s.renderRadioCards(index, &s.RadioCards.ensure(s.appearanceSelection).Previews[index], false)
}
func previewTag(s *State, index int)          { renderTag(index, &s.Tags.ensure().Previews[index], true) }
func previewDescriptions(_ *State, index int) { renderDescriptions(index) }
func previewMetadata(s *State, index int) {
	renderMetadata(index, &s.Metadata.ensure().Previews[index])
}
func previewDrawer(s *State, index int)  { renderDrawer(index, &s.Drawers.Previews[index]) }
func previewDialog(s *State, index int)  { renderDialog(index, &s.Dialogs.Previews[index], true) }
func previewSpoiler(s *State, index int) { renderSpoiler(index, &s.Spoilers.Previews[index], true) }
func previewDropzone(s *State, index int) {
	c := ui.Current()
	s.renderDropzone(dropzoneExample(&s.Dropzones.Previews, index, true, ui.Untrack(c.Locale)))
}
func previewRecorder(s *State, index int) {
	renderRecorder(recorderExample(&s.Recorders.Previews, index))
}
func previewExpandableText(_ *State, index int) { renderExpandableText(index) }
func previewSpeechBubble(_ *State, index int)   { renderSpeechBubble(index, true) }
func previewPieChart(s *State, index int)       { renderPieChart(index, &s.PieCharts.Previews[index], true) }
func previewBarChart(s *State, index int)       { renderBarChart(index, &s.BarCharts.Previews[index], true) }
func previewBarSegmented(s *State, index int) {
	renderBarSegmented(index, &s.BarSegmented.Previews[index], true)
}
func previewAreaChart(s *State, index int) {
	renderAreaChart(index, &s.AreaCharts.Previews[index], true)
}
func previewLineChart(s *State, index int) {
	renderLineChart(index, &s.LineCharts.Previews[index], true)
}
func previewSparkline(s *State, index int) {
	renderSparklinePreview(index, &s.Sparklines.Previews[index])
}
func previewWorking(s *State, index int) {
	if index == 10 || index == 12 {
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			opts := working.ParticleOrbOptions{Size: 72, Phase: func() working.WorkingOrbPhase { return working.OrbResting }}
			if index == 12 {
				working.ParticleRing(false, opts)
			} else {
				working.ParticleOrb(false, opts)
			}
		})
		return
	}
	renderWorkingBar(index, &s.WorkingBars.ensure().Previews[index])
}
func previewHoverCard(s *State, index int) {
	renderHoverCardPreview(index, &s.HoverCards.Previews[index])
}
func previewToolbar(s *State, index int) { renderToolbarPreview(index, &s.Toolbars.Previews[index]) }
func previewImageViewer(s *State, index int) {
	renderImageViewerPreview(index, &s.ImageViewers.Previews[index])
}
func previewExpandableCard(s *State, index int) {
	renderExpandableCard(index, &s.ExpandableCards.Previews[index])
}
func previewUsageMeter(s *State, index int) {
	renderUsageMeter(index, &s.UsageMeters.Previews[index])
}
func previewCalendar(s *State, index int) {
	renderCalendarForm(index, s.Calendars.Previews.at(index))
}
func previewInformationList(s *State, index int) {
	renderInformationList(index, &s.Lists.Previews[index], true)
}
func previewReorderableList(s *State, index int) {
	renderReorderableList(index, &s.ReorderLists.Previews[index], true)
}
func previewInlineReadout(s *State, index int) {
	renderInlineReadout(index, &s.InlineReadouts.Previews[index], true, s.previewStageActive())
}
func previewDateReel(s *State, index int) {
	renderDateReelForm(index, s.DateReels.Previews.at(index), true)
}
func previewTimer(s *State, index int) { renderTimer(index, &s.Timers.Previews[index], true, true) }
func previewGauge(s *State, index int) { renderGauge(index, &s.Gauges.Previews[index]) }
func previewNotification(s *State, index int) {
	s.renderNotificationDemo(index, &s.NoticeFamily.Previews[index])
}
func previewMarkdownReader(s *State, index int) {
	d := s.MarkdownReaders.form(index, true)
	renderMarkdownReaderWithStyle(index, d, true, s.mountedCodeStyle(d.Style, index != 8 && index != 16))
}
func previewInlineEdit(s *State, index int) {
	c := ui.Current()
	renderInlineEdit(s.InlineEdits.owner(index, true, false, ui.Untrack(c.Locale)), true)
}
func previewAnnotation(s *State, index int) {
	c := ui.Current()
	renderAnnotation(s.Annotations.owner(index, true, false, ui.Untrack(c.Locale)), true)
}
func previewTextDiff(s *State, index int) {
	c := ui.Current()
	renderTextDiff(s.TextDiffs.owner(index, true, false, ui.Untrack(c.Locale)), true)
}
func previewDiffViewer(s *State, index int) {
	d := s.DiffViewers.form(index, true)
	renderDiffViewerWithStyle(index, d, s.mountedCodeStyle(d.Style, index != 11))
}
func previewCodeEditor(s *State, index int) {
	d := s.CodeEditors.form(index, true)
	renderCodeEditorWithStyle(index, d, s.mountedCodeStyle(d.Style, index != 7))
}
func previewCodeBlock(s *State, index int) {
	d := s.CodeBlocks.form(index, true)
	renderCodeBlockWithStyle(index, d, s.mountedCodeStyle(d.Style, index < 9))
}
func previewFileTree(s *State, index int) { renderFileTree(index, s.FileTrees.form(index, true)) }
func previewBadge(s *State, index int)    { renderBadge(index, &s.Badges.ensure().Previews[index], true) }
func previewLink(s *State, index int)     { renderLink(index, &s.Links.ensure().Previews[index]) }
func previewMenu(s *State, index int)     { renderMenuPreview(index, &s.Menus.ensure().Previews[index]) }
func previewIdentityMenu(s *State, index int) {
	renderIdentityMenu(index, &s.IdentityMenus.Previews[index])
}
func previewSlider(s *State, index int) { renderSlider(index, &s.Sliders.ensure().Previews[index]) }
func previewSelect(s *State, index int) { renderSelect(index, &s.Selects.ensure().Previews[index]) }
func previewSwitch(s *State, index int) {
	renderSwitch(index, &s.Switches.ensure().Previews[index], true)
}
func previewCheckbox(s *State, index int) { s.checkboxPreview(index) }
func previewShortcut(s *State, index int) {
	renderShortcutExample(index, s.Shortcuts.owner(index, true, false), true)
}
func previewPagination(s *State, index int) {
	renderPaginationStage(&s.Paginations.Previews[index], index)
}
func previewConditionFilter(s *State, slot int) {
	e := catalogEntries[slot]
	index := stringIndex(conditionFilterPreviewIDs[:], e.key)
	height := catalogPreviewHeight(e) - 2*catalogPreviewInset
	ui.ScrollView().Key("conditions").Style(style.Width(style.Fill), style.MaxHeight(height)).Children(func() {
		renderFilter(&s.Filters.Previews[index], index)
	})
}

var indexedPreviewFamilies = [...]struct {
	lookup func(string) int
	draw   func(*State, int)
}{
	{dividerIndex, previewDivider},
	{editableTextPreviewIndex, previewEditableText},
	{skeletonIndex, previewSkeleton},
	{treeTableIndex, previewTreeTable},
	{sidebarIndex, previewSidebar},
	{stepperIndex, previewStepper},
	{tabsIndex, previewTabs},
	{breadcrumbIndex, previewBreadcrumb},
	{floatingPanelIndex, previewFloatingPanel},
	{segmentedIndex, previewSegmented},
	{checkboxCardIndex, previewCheckboxCards},
	{toggleGroupIndex, previewToggleGroup},
	{radioCardIndex, previewRadioCards},
	{tagIndex, previewTag},
	{descriptionsIndex, previewDescriptions},
	{metadataIndex, previewMetadata},
	{drawerIndex, previewDrawer},
	{dialogIndex, previewDialog},
	{spoilerIndex, previewSpoiler},
	{dropzoneIndex, previewDropzone},
	{recorderIndex, previewRecorder},
	{expandableTextIndex, previewExpandableText},
	{speechBubbleIndex, previewSpeechBubble},
	{pieChartIndex, previewPieChart},
	{barChartIndex, previewBarChart},
	{barSegmentedIndex, previewBarSegmented},
	{areaChartIndex, previewAreaChart},
	{lineChartIndex, previewLineChart},
	{sparklineIndex, previewSparkline},
	{workingIndex, previewWorking},
	{hoverCardIndex, previewHoverCard},
	{toolbarIndex, previewToolbar},
	{imageViewerIndex, previewImageViewer},
	{expandableCardIndex, previewExpandableCard},
	{usageMeterIndex, previewUsageMeter},
	{calendarIndex, previewCalendar},
	{listIndex, previewInformationList},
	{reorderListIndex, previewReorderableList},
	{inlineReadoutIndex, previewInlineReadout},
	{dateReelIndex, previewDateReel},
	{timerIndex, previewTimer},
	{approvalIndex, previewApproval},
	{gaugeIndex, previewGauge},
	{notificationIndex, previewNotification},
	{markdownReaderIndex, previewMarkdownReader},
	{inlineEditIndex, previewInlineEdit},
	{annotationIndex, previewAnnotation},
	{textDiffIndex, previewTextDiff},
	{diffViewerIndex, previewDiffViewer},
	{codeEditorIndex, previewCodeEditor},
	{codeBlockIndex, previewCodeBlock},
	{fileTreeIndex, previewFileTree},
	{badgeIndex, previewBadge},
	{linkIndex, previewLink},
	{menuIndex, previewMenu},
	{identityMenuPreviewIndex, previewIdentityMenu},
	{sliderIndex, previewSlider},
	{selectIndex, previewSelect},
	{switchIndex, previewSwitch},
	{checkboxIndex, previewCheckbox},
	{shortcutIndex, previewShortcut},
	{paginationPreviewIndex, previewPagination},
}

func selectCatalogPreview(e CatalogEntry) previewSpec {
	if !e.LivePreview {
		return previewSpec{draw: previewStatic, index: e.slot}
	}
	id := e.key
	for _, family := range indexedPreviewFamilies {
		if index := family.lookup(id); index >= 0 {
			return previewSpec{draw: family.draw, index: index}
		}
	}
	if stringIndex(conditionFilterPreviewIDs[:], id) >= 0 {
		return previewSpec{draw: previewConditionFilter, index: e.slot}
	}
	if !e.Legacy && (e.Topic == "input" || e.Topic == "textarea") {
		return selectInputPreview(e)
	}
	if spec := selectButtonPreview(e); spec.draw != nil {
		return spec
	}
	if id == "" || e.slot < 0 || e.slot >= len(catalogEntries) || catalogEntries[e.slot].key != id {
		return previewSpec{}
	}
	return previewSpec{draw: previewNamed, index: e.slot}
}

// Single-form previews share one binding. They need only the catalog ID,
// not a per-form renderer that captures a family index.
func (s *State) renderNamedPreview(id string) {
	switch id {
	case speechBubbleInlineTagsID:
		renderSpeechBubbleInlinePreview()
	case speechBubbleTranslationID:
		renderSpeechBubbleTranslationPreview()
	case toolCallThinkingID:
		s.toolCallThinkingOwner().render(true)
	case composerShellID:
		renderComposer(&s.Composers.Preview, true)
	case composerCompletionID:
		renderComposerCompletion(&s.Composers.CompletionPreview, true)
	case composerAttachmentsID:
		renderComposerAttachments(&s.Composers.AttachmentsPreview, true, nil)
	case composerToolbarID:
		s.renderComposerToolbar(&s.Composers.ToolbarPreview, true)
	case composerSettingsID:
		renderComposerSettings(&s.Composers.SettingsPreview, true)
	case composerOrchestrationID:
		renderComposerOrchestration(&s.Composers.OrchestrationPreview, true)
	case composerUtilityRailID:
		renderComposerUtilityRail(&s.Composers.UtilityRailPreview, true)
	case composerConversationID:
		stage := ui.Column().Key("conversation-card").Style(style.Width(style.Fill), style.MinWidth(0))
		s.renderComposerConversation(&s.Composers.ConversationPreview, stage, 0, true)
	case composerVerbatimID:
		renderComposerVerbatim(&s.Composers.VerbatimPreview, true)
	case modelSelectorSessionID:
		renderModelSelectorSession(&s.ModelSelectors.SessionPreview, true)
	case modelSelectorBasicID:
		renderBasicReasoningBar(&s.ModelSelectors.BasicPreview, true)
	case modelSelectorCodexID:
		renderCodexUltraBar(&s.ModelSelectors.CodexPreview, true)
	case quotaPoolBadgeID:
		renderQuotaPoolIndicatorShowcase(&s.QuotaPools.BadgePreview, quotapool.VariantCornerBadge, true)
	case quotaPoolSubmergedID:
		renderQuotaPoolIndicatorShowcase(&s.QuotaPools.SubmergedPreview, quotapool.VariantSubmergedLogo, true)
	case quotaPoolRailID:
		renderQuotaPoolRailDemo(&s.QuotaPools.RailPreview, true)
	case quotaPoolWorkbenchID:
		renderQuotaPoolWorkbench(&s.QuotaPools.WorkbenchPreview, 320, 196, true)
	case pathPickerDialogID:
		renderPathPickerBrowserShowcase(&s.PathPickers.BrowserPreview, true)
	case pathPickerInputID:
		renderPathPickerInputShowcase(&s.PathPickers.InputPreview, true)
	case helpTipBasicID:
		renderHelpTipBasicShowcase(&s.HelpTips.BasicPreview, true)
	case helpTipShortcutsID:
		renderHelpTipShortcutsShowcase(&s.HelpTips.ShortcutsPreview, true)
	case helpTipSectionsID:
		renderHelpTipSectionsShowcase(&s.HelpTips.SectionsPreview, true)
	case "env-editor":
		renderEnvEditor(&s.EnvEditors.Preview)
	case "table-details":
		renderDetailTable(s.Tables.details(2), true)
	case "table-value-bars":
		renderValueBarTable(s.Tables.valueBarsDemo(true, false), true)
	case "table-columns":
		renderTable(s.Tables.columnsDemo(true, false), true)
	case "table-sortable":
		renderTable(s.Tables.demo(true), true)
	case "selection-toolbar":
		renderSelectionToolbarPreview(s.SelectionToolbars.demo(0, true, false))
	case pageTransitionID:
		renderPageTransition(&s.PageTransitions.ensure().Previews[0], true)
	case compareSliderID:
		renderCompareSliderDemo(&s.Compare.SliderPreview, true)
	case compareLiveID:
		renderCompareLiveDemo(&s.Compare.LivePreview, true)
	case compareWipeID:
		renderCompareWipeDemo(&s.Compare.WipePreview, true)
	case panelRevealID:
		renderPanelRevealPreview(&s.PanelReveals.ensure().Previews[0])
	case textMotionID:
		renderTextMotionPreview(&s.TextMotions.ensure().Previews[0])
	case morphIconID:
		renderMorphIconPreview(&s.MorphIcons.ensure().Previews[0])
	case backdropID:
		renderBackdropPreview(&s.Backdrops.ensure().Previews[0])
	case markdownEditorIDs[0]:
		s.renderMarkdownEditorStage(s.MarkdownEditors.form(0, true), true)
	case markdownEditorIDs[1]:
		s.renderMarkdownEditorStage(s.MarkdownEditors.form(1, true), true)
	case actionClusterIDs[0]:
		renderActionClusterPreview(0)
	case actionClusterIDs[1]:
		renderActionClusterPreview(1)
	case actionClusterIDs[2]:
		renderActionClusterPreview(2)
	case "command-palette":
		renderCommandPalette(&s.CommandPalettes.Preview, true)
	case compactDescriptionsID:
		renderCompactDescriptions(&s.CompactDescriptions.Preview)
	case "taskcard-sent", "taskcard-received":
		c := ui.Current()
		side := taskcard.Sent
		if id == "taskcard-received" {
			side = taskcard.Received
		}
		root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Disabled(true).DimDisabled(false)
		reading := &taskcard.State{}
		root.Children(func() {
			galleryWithReduced(true, func() {
				ui.DynamicOn(c.Locale, func(locale string) {
					host := newDispatchHost(locale, side)
					record := &host.Records[0]
					taskcard.Card(reading, taskcard.Options{
						Attempt:     record.Envelope,
						Observation: func() taskcard.Observation { return record.Fact },
						Side:        side,
						Labels:      taskLabels(locale),
					})
				})
			}, style.Width(style.Fill), style.MinWidth(0))
		})
	case workingStateID:
		renderWorkingDefinitions()
	case workingRoundMetricsID:
		renderWorkingRoundMetrics(&s.WorkingBars.ensure().RoundPrv, true)
	case turnChangesID:
		renderTurnChanges(&s.TurnChanges.Preview, true)
	case contextWindowID:
		renderContextWindow(&s.ContextWindows.Preview)
	case sessionStatusID:
		renderSessionStatus(&s.SessionStatuses.Preview)
	case sessionRuntimeBadgesID:
		renderSessionRuntimeBadges(&s.SessionRuntimeBadges.Preview)
	case projectNavigationRowsID:
		renderNavRowsPreview(&s.NavRows.Preview, true)
	case projectNavigationHoverID:
		renderSessionHoverTriggers(&s.SessionHoverCards.Preview, true)
	case projectNavigationWorkbenchID:
		renderNavWorkbenchPane(&s.NavWorkbench.Preview, nil, true)
	case projectNavigationSettingsID:
		renderNavSettingsOverview(&s.NavSettings.Preview, nil, true)
	case sendButtonID:
		renderSendButtonPreview()
	case "tag-input-suggestions":
		renderTagInputMode(&s.TagInputs.SuggestionsPreview, true)
	case "tag-input":
		renderTagInput(&s.TagInputs.Preview)
	case "icon-picker":
		s.IconPickers.Preview.render()
	case colorPickerID:
		renderColorPickerPreview(&s.ColorPickers.Preview)
	case contextPercentID:
		renderContextPercent(&s.ContextPercents.Preview, "percent-preview")
	case holdMenuID:
		renderHoldMenu(&s.HoldMenus.ensure().Preview)
	case worktreeMenuID:
		renderWorktreeMenu(&s.WorktreeMenus.ensure().Preview, true)
	case descriptiveMenuID:
		renderDescriptiveMenu(&s.DescriptiveMenus.Preview)
	case controlMenuID:
		renderControlMenu(&s.ControlMenus.Preview, true)
	case keybindingsSettingsID:
		renderKeybindingsPreview(s.Keybindings.owner(true, false))
	case "tool-call":
		c := ui.Current()
		prefs := &s.toolCall.iconSettings
		for _, entry := range menuSession {
			if entry.Item.Type == "CommandExecution" {
				head := toolReceipt(func() toolcall.Options { return entry.header(c.Locale()) })
				renderToolCallTileGroup(prefs, func() { prefs.mountToolCall(entry.categoryID(), nil, head).Key("read") })
				break
			}
		}
	case "tool-call-states":
		prefs := &s.toolCall.iconSettings
		// The directory tile shows the waiting, allowed and denied cards together.
		c := ui.Current()
		nameWidth := ui.NewMemo(func() float32 { return toolCallStatesNameWidth(c.Locale()) })
		renderToolCallTileGroup(prefs, func() {
			ui.DynamicOn(nameWidth.Get, func(nw float32) {
				for _, row := range toolCallStateGroups[1].rows {
					o := toolcall.Options{
						NameWidth: nw,
						Name:      browserLabel(row.tool), Icon: row.icon(),
						BusyIconAccent: prefs.readBusyAccent, Summary: prop.Str(row.summary), Status: browserLabel(row.status),
						CompactStatus: func() string { return toolCallCompactStatus(c.Locale(), row.status) },
					}
					applyToolCallOutcome(&o, row.outcome)
					prefs.mountToolCall(row.category, nil, o)
				}
			})
		})
	case "tool-call-groups":
		c := ui.Current()
		prefs := &s.toolCall.iconSettings
		o := toolReceipt(func() toolcall.Options {
			head, failure := groupHeader(c.Locale(), groupRecording[1:len(groupRecording)-1], true, prefs)
			if failure != "" {
				head.Summary = prop.Str(prop.ReadText(head.Summary) + " · " + failure)
			}
			return head
		})
		o.Name = browserLabel("callGroupName")
		prefs.mountToolCall("system", nil, o)
	case "tool-call-effects":
		prefs := &s.toolCall.iconSettings
		renderToolCallTileGroup(prefs, func() {
			prefs.mountToolCall("command", nil, toolcall.Options{Name: browserLabel("callCommand"), Icon: icons.Terminal(), BusyIconAccent: prefs.readBusyAccent,
				Summary: browserLabel("callEffectOutline"), Status: browserLabel("callEffectIdle"), HideStatusText: prop.True}).Key("outline")
		})
	case "tool-call-icon-colors":
		prefs := &s.toolCall.iconSettings

		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
				prefs.ensureInit()
				tokens := theme.TokensOf()
				for _, tone := range toolcall.IconTones() {
					ui.Box().Style(style.Width(10), style.Height(10), style.Radius(theme.RadiusPill), style.Background(func() style.Color {
						if prefs.globalEnabled.Get() {
							if col := toolcall.IconTint(tokens.Get(), tone, prefs.effectiveTint()); col.A != 0 {
								return col
							}
						}
						return style.Palette.TextMuted
					})).AccessHidden(true)
				}
			})
			renderToolCallTileGroup(prefs, func() {
				prefs.mountToolCall("edit", nil, toolcall.Options{Name: browserLabel("callHeadEditName"), Icon: icons.FilePenLine(),
					Summary: prop.Str("x/toolcall/toolcall.go"), Status: browserLabel("callDone"), Succeeded: prop.True}).Key("edit")
			})
		})
	case "tool-call-story":
		c := ui.Current()
		prefs := &s.toolCall.iconSettings

		nameWidth := ui.NewMemo(func() float32 { return s.toolCall.story.nameWidth.measure(c.Locale()) })
		bubbleEdge := style.Palette.Text.Alpha(.08)
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(5)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Justify(style.End)).Children(func() {
				ui.Row().Style(style.MaxWidth(style.Percent(88)), style.Padding(5, 10), style.BorderWidth(1), style.BorderColor(bubbleEdge), theme.Style(func(t *theme.Tokens) style.Attr {
					bg := style.Palette.Surface
					if t.Mode == theme.AppearanceLight {
						bg = t.Surface.Raised
					}
					return style.Of(style.Background(bg), style.Radius(t.Radius.Panel, t.Radius.Panel, t.Radius.Micro, t.Radius.Panel))
				})).Children(func() {
					ui.Text(browserLabel("callStoryPreviewPrompt")).Style(style.FontSize(11.5), style.LineHeight(1.35), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("\u2026"))
				})
			})
			renderToolCallTileGroup(prefs, func() {
				ui.DynamicOn(nameWidth.Get, func(nw float32) {
					prefs.mountToolCall("think", nil, toolcall.Options{
						NameWidth:      nw,
						Name:           browserLabel("callHeadApproachName"),
						Icon:           icons.Sparkles(),
						Summary:        prop.Str("Refining chart variant taxonomy"),
						Status:         browserLabel("callHeadApproachStatus"),
						HideStatusText: prop.True,
					}).Key("story-prev-think")
					prefs.mountToolCall("edit", nil, toolcall.Options{
						NameWidth: nw,
						Name:      browserLabel("callHeadEditName"),
						Icon:      icons.FilePenLine(),
						Summary:   prop.Str("pie_chart.go  +6 \u22128"),
						Status:    browserLabel("callDone"),
						Elapsed:   prop.Str("0.1 s"),
						Succeeded: prop.True,
					}).Key("story-prev-edit")
				})
			})
		})
	case "tool-call-question-story":
		c := ui.Current()
		prefs := &s.toolCall.iconSettings

		nameWidth := ui.NewMemo(func() float32 { return s.toolCall.questionStory.measureNameWidth(c.Locale()) })
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(5)).Children(func() {
			ui.DynamicOn(nameWidth.Get, func(nw float32) {
				prefs.mountToolCall("interaction", nil, toolcall.Options{
					NameWidth:      nw,
					Name:           browserLabel("callHeadAskName"),
					Icon:           icons.MessageCircle(),
					Summary:        browserLabel("callQuestionStoryBlockingTopic"),
					Status:         browserLabel("callAskOriginal"),
					Succeeded:      prop.True,
					HideStatusText: prop.True,
				}).Key("qstory-prev-ask")
				prefs.mountToolCall("interaction", nil, toolcall.Options{
					NameWidth:      nw,
					Name:           browserLabel("callAskReceiptName"),
					Icon:           icons.CornerDownRight(),
					Summary:        browserLabel("callQuestionStoryQueueOpt1"),
					Status:         browserLabel("callAskTurnReceipt", map[string]any{"asked": 1, "answered": 2}),
					Succeeded:      prop.True,
					HideStatusText: prop.True,
				}).Key("qstory-prev-receipt")
			})
		})
	case "spinner-arc":
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Gap(24)).Children(func() {
			for _, size := range []spinner.Size{spinner.Small, spinner.Medium, spinner.Large} {
				spinner.Spinner(spinner.Options{Size: size, Color: func() style.Color { return style.Palette.Text }}).Key(size)
			}
		})
	case "plan-review":
		planReviewPreview(s.locale)
	case "ai-todo-popover":
		c := ui.Current()
		ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Gap(12)).Children(func() {
			ui.Text(browserLabel("aiTodoPlanLabel")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
			todo.Popover(&s.AITodoPreview.popup, func() []todo.Item { return s.AITodoPreview.items(c.Locale()) }, s.AITodoPreview.options())
		})
	case "task-monitor":
		c := ui.Current()
		ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Gap(10)).Children(func() {
			ui.Text(browserLabel("taskMonitorBarLabel")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
			taskmonitor.Popover(&s.TaskMonitorPreview.popover, func() []taskmonitor.Task { return s.TaskMonitorPreview.snapshots(c.Locale()) }, s.TaskMonitorPreview.options())
		})
	case "task-checklist":
		c := ui.Current()
		checklist.Checklist(func() []checklist.Item {
			return []checklist.Item{
				{ID: "first", Title: galleryText(c.Locale(), "checklistTaskcopy"), State: status.Done},
				{ID: "second", Title: galleryText(c.Locale(), "checklistTaskspacing"), State: status.Pending},
			}
		}, checklist.Options{Title: browserLabel("checklistPreviewTitle")})
	case "status-indicator":
		status.Indicator(func() status.State { return status.Done }, status.StatusIndicatorOptions{Label: browserLabel("indicatorPreview")})
	case "foundation":
		ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
			tok := theme.TokensOf()
			ui.Text(browserLabel("foundationOverviewPreviewTitle")).Style(style.FontSize(22), style.FixedLineHeight(26), style.FontWeight(600))
			ui.Row().Style(style.Gap(8)).Children(func() {
				for i := range 4 {
					ui.Box().Style(style.Width(38), style.Height(26), paintutil.PanelRadius(tok), style.Background(func() style.Color {
						t := tok.Get()
						return [...]style.Color{t.Text.Primary, t.Text.Secondary, t.Brand.Primary, t.Action.Primary}[i]
					}))
				}
			})
			ui.Text(browserLabel("foundationOverviewPreviewScale")).Style(style.FontSize(12), style.FixedLineHeight(18), paintutil.TertiaryText(tok))
		})
	case "foundation-color-system":
		ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
			tok := theme.TokensOf()
			ui.Text("Tokens · WCAG AA").Style(style.FontSize(14), style.FixedLineHeight(20), style.FontWeight(600), paintutil.PrimaryText(tok))
			ui.Row().Style(style.Gap(6)).Children(func() {
				for i := range 5 {
					ui.Box().Style(style.Width(28), style.Height(22), style.Radius(func() float32 { return tok.Get().Radius.Small }), style.Background(func() style.Color {
						t := tok.Get()
						return [...]style.Color{t.Brand.Primary, t.Status.Success.Fill, t.Status.Warning.Fill, t.Status.Danger.Fill, t.Status.Info.Fill}[i]
					}))
				}
			})
			ui.Text("Light · Dark · OLED").Style(style.Font(func() string { return tok.Get().Typography.MonoFont }), style.FontSize(11), style.FixedLineHeight(16), paintutil.TertiaryText(tok))
		})
	case "foundation-scales":
		ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
			tok := theme.TokensOf()
			scaleLine := func() string {
				tok := tok.Get()
				return fmt.Sprintf("%g / %g / %g / %g / %g / %g",
					tok.Typography.Display, tok.Typography.Title, tok.Typography.Heading, tok.Typography.ReadingSize, tok.Typography.Body, tok.Typography.Caption)
			}
			heightsLine := fmt.Sprintf("%g / %g / %g DIP",
				theme.ControlHeightSmall, theme.ControlHeightMedium, theme.ControlHeightLarge)
			ui.Text(scaleLine).Style(style.Font(func() string { return tok.Get().Typography.MonoFont }), style.FontSize(13), style.FixedLineHeight(18), style.FontWeight(600), paintutil.PrimaryText(tok))
			ui.Row().Style(style.Gap(6), style.Align(style.End)).Children(func() {
				for _, h := range []float32{14, 20, 26, 32} {
					ui.Box().Style(style.Width(28), style.Height(h), style.Radius(func() float32 { return tok.Get().Radius.Small }), paintutil.SurfaceInset(tok), style.BorderWidth(theme.BorderWidthBase), paintutil.BorderBase(tok))
				}
			})
			ui.Text(heightsLine).Style(style.Font(func() string { return tok.Get().Typography.MonoFont }), style.FontSize(11), style.FixedLineHeight(16), paintutil.TertiaryText(tok))
		})
	case "foundation-governance":
		ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
			tok := theme.TokensOf()
			ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
				ui.Box().Style(style.Width(44), style.Height(24), paintutil.ControlRadius(tok), style.Background(func() style.Color { return tok.Get().Action.Primary }))
				ui.Box().Style(style.Width(44), style.Height(24), paintutil.ControlRadius(tok), paintutil.SurfaceInset(tok), style.BorderWidth(theme.BorderWidthStrong), style.BorderColor(func() style.Color { return tok.Get().Focus.Ring }))
				ui.Box().Style(style.Width(44), style.Height(24), paintutil.ControlRadius(tok), style.Background(func() style.Color { return tok.Get().Status.Danger.Surface }), style.BorderWidth(theme.BorderWidthStrong), style.BorderColor(func() style.Color { return tok.Get().Focus.InvalidRing }))
			})
			ui.Text("States · Recipes · Ratchet").Style(style.Font(func() string { return tok.Get().Typography.MonoFont }), style.FontSize(11), style.FixedLineHeight(16), paintutil.TertiaryText(tok))
		})
	case "table-of-contents":
		s.contentsCard()
	case messageAttachmentsID:
		renderAttachmentCard(s)
	case "notification-center":
		s.NotificationCenter[1].renderHeader(nil)
	case "message-turn-rail":
		renderMessageRailCard(&s.cardExamples.turn, false)
	case "message-chapter-rail":
		renderMessageRailCard(&s.cardExamples.chapter, true)
	case "progress-ring":
		renderProgressRingCard(s)
	case scrollProgressID:
		renderScrollProgressShowcase(&s.ScrollProgress.Preview, true)
	case statusBarID:
		renderStatusBarPreviewCard(&s.StatusBars.Preview)
	case machineViewID:
		renderMachineViewPreviewCard(&s.MachineViews.Preview)
	case "file-tree-icons":
		renderFileIconsCard(s)
	case settingsPrimitiveIDs[0]:
		s.settingsSectionCard()
	case settingsPrimitiveIDs[1]:
		s.settingsSubnavCard()
	case appearanceSettingsID:
		s.settingsAppearanceCard()
	}
}
