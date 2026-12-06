package gallery

import (
	"embed"
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/icons"

	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/taskcard"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

//go:embed preview-assets/*.png
var browserPreviewFiles embed.FS

func liveBrowserPreview(page int) bool { return catalogEntry(page).LivePreview }

// retainsHiddenCatalogPreview reports whether a visited directory card mounts
// native widget state (editors, local scrollbars, pinned inspection focus or
// open searchable popups) that must stay in the hidden tree across offscreen
// scrolling or detail visits. Unvisited offscreen cards and model-bound
// read-only previews do not mount here.
func (s *State) retainsHiddenCatalogPreview(e CatalogEntry) bool {
	if !e.LivePreview || !s.Browser.VisitedCatalogCards[e.Index] || !s.Browser.InteractedCatalogCards[e.Index] {
		return false
	}
	if e.Index == 2 || e.ID == "slider-input" || e.ID == "env-editor" || e.ID == composerShellID || e.ID == composerCompletionID || e.ID == composerAttachmentsID || e.ID == composerToolbarID || e.ID == modelSelectorSessionID || e.ID == modelSelectorBasicID || e.ID == modelSelectorCodexID {
		return true
	}
	if !e.Legacy && (e.Topic == "input" || e.Topic == "textarea") {
		return true
	}
	if index := codeEditorIndex(e.ID); index >= 0 {
		return s.CodeEditors.Previews[index] != nil
	}
	if index := fileTreeIndex(e.ID); index >= 0 {
		d := s.FileTrees.Previews[index]
		if d == nil {
			return false
		}
		if index == 7 {
			return d.Tree.Query != ""
		}
		return true
	}
	if e.ID == contextPercentID || usageMeterIndex(e.ID) >= 0 || calendarIndex(e.ID) >= 0 || dateReelIndex(e.ID) >= 0 || sidebarIndex(e.ID) >= 0 || tabsIndex(e.ID) >= 0 || reorderListIndex(e.ID) >= 0 {
		return true
	}
	if e.ID == "tag-input-suggestions" || e.ID == "select-search" || e.ID == "select-multiple-search" || e.ID == "tag-editable" || e.ID == colorPickerID {
		return true
	}
	return false
}

// hasRetainedCatalogPreview never materializes a fixture while deciding whether
// an absent group/module needs its original keyed ancestors.
func (s *State) hasRetainedCatalogPreview(entries []CatalogEntry) bool {
	if len(s.Browser.InteractedCatalogCards) == 0 {
		return false
	}
	for _, e := range entries {
		if s.retainsHiddenCatalogPreview(e) {
			return true
		}
	}
	return false
}

func (s *State) renderHiddenCatalogGroup(c *ui.Context, group string) {
	if !s.hasRetainedCatalogPreview(catalogSearch.byGroup[group]) {
		return
	}
	c.Key(group)
	ui.Column(c).Hidden(true).Children(func() {
		for _, sec := range catalogSearch.byGroupCatalogSections[group] {
			s.renderHiddenCatalogSection(c, sec)
		}
	})
}

func (s *State) renderHiddenCatalogSection(c *ui.Context, sec catalogSection) {
	if !s.hasRetainedCatalogPreview(sec.entries) {
		return
	}
	c.Key(sec.key)
	ui.Column(c).Hidden(true).Children(func() {
		c.Key("cards")
		ui.Row(c).Children(func() { s.renderExcludedCatalogPreviews(c, sec.entries, nil) })
	})
}

// renderExcludedCatalogPreviews runs inside the original cards parent. Entries
// still in the projection already have a visible or windowed retention path.
func (s *State) renderExcludedCatalogPreviews(c *ui.Context, entries, projected []CatalogEntry) {
	if len(s.Browser.InteractedCatalogCards) == 0 || len(entries) == len(projected) {
		return
	}
	for _, e := range entries {
		if s.retainsHiddenCatalogPreview(e) && !slices.ContainsFunc(projected, func(visible CatalogEntry) bool { return visible.Index == e.Index }) {
			s.renderHiddenCatalogPreview(c, e)
		}
	}
}

func renderToolCallTileGroup(c *ui.Context, prefs *toolCallIconSettings, rows func()) {
	owner := ui.Column(c.Key("tool-preview-group")).FillWidth().MinWidth(0)
	state := ui.Local(owner, "group", func() card.ToolGroupState { return card.ToolGroupState{} })
	owner.Children(func() {
		card.ToolGroup(c.Key("group"), state, card.ToolGroupOptions{
			Style:  prefs.selectedGroupStyle(),
			Header: card.ToolCallOptions{Name: galleryText(c.Locale(), "callGroupName"), Icon: icons.Layers(), Succeeded: true, HideStatusText: true},
			Rows:   rows,
		})
	})
}

// A binding holds only immutable form identity. Model and native state belong
// to the window rendering the card, and are touched only when it mounts.
type catalogCardRenderer func(*State, *ui.Context)

var catalogCardRenderers map[string]catalogCardRenderer

func init() {
	catalogCardRenderers = make(map[string]catalogCardRenderer, len(catalogEntries))
	for _, e := range catalogEntries {
		catalogCardRenderers[e.ID] = selectCatalogPreview(e)
	}
}

func (s *State) browserPreview(c *ui.Context, e CatalogEntry) {
	if render := catalogCardRenderers[e.ID]; render != nil {
		render(s, c)
		return
	}
	ui.Text(c, galleryText(c.Locale(), "previewOpenExample")).TextColor(c.Theme().TextMuted)
}

func (s *State) staticCatalogPreview(c *ui.Context, page int) {
	b := &s.Browser
	if b.Images == nil || b.ImageDark != s.Dark {
		b.Images = make(map[int]ui.ImageSource)
		b.ImageDark = s.Dark
	}
	src := b.Images[page]
	if src == nil {
		mode := "light"
		if s.Dark {
			mode = "dark"
		}
		data, err := browserPreviewFiles.ReadFile(fmt.Sprintf("preview-assets/%s-%02d.png", mode, page))
		if err == nil {
			src, err = ui.DecodeImage(data)
			if err == nil {
				b.Images[page] = src
			}
		}
	}
	if src != nil {
		ui.Image(c, src).FillWidth().Height(152)
	} else {
		ui.Text(c, galleryText(c.Locale(), "previewOpenExample")).FontSize(14).TextColor(c.Theme().TextMuted)
	}
}

func selectCatalogPreview(e CatalogEntry) catalogCardRenderer {
	id := e.ID
	if !e.LivePreview {
		page := e.Index
		return func(s *State, c *ui.Context) { s.staticCatalogPreview(c, page) }
	}

	if index := dividerIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderDivider(c, index, s.Dividers.demo(index, true, false), true) }
	}
	if index := slices.Index(editableTextIDs[:], id); index >= 0 {
		return func(s *State, c *ui.Context) { renderEditableText(c, index, &s.EditablePreviews[index]) }
	}
	if index := skeletonIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderSkeleton(c, index, &skeletonDemo{}, true) }
	}
	if index := treeTableIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderTreeTable(c, index, s.TreeTables.demo(index, true, false), true) }
	}
	if index := sidebarIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			if index == projectNavigationFormIndex {
				projectNavigationExample(&s.projectNavigation.preview).render(c, true)
				return
			}
			renderSidebarForm(c, index, &s.sidebarExamples().Previews[index], true)
		}
	}
	if index := stepperIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderStepper(c, index, &s.Steppers.Previews[index]) }
	}
	if index := tabsIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderTabs(c, index, &s.Tabs.Previews[index], true) }
	}
	if index := breadcrumbIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderBreadcrumb(c, index, &s.Breadcrumbs.Previews[index], s.sourceRef())
		}
	}
	if index := floatingPanelIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderFloatingPanel(c, index, &s.FloatingPanels.Previews[index], true)
		}
	}
	if index := segmentedIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderSegmented(c, index, &s.Segmented.Previews[index]) }
	}
	if index := checkboxCardIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderCheckboxCards(c, index, &s.CheckboxCards.Previews[index]) }
	}
	if index := toggleGroupIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderToggleGroup(c, index, &s.ToggleGroup.Previews[index]) }
	}
	if index := radioCardIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { s.renderRadioCards(c, index, &s.RadioCards.Previews[index], false) }
	}
	if index := tagIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderTag(c, index, &s.Tags.Previews[index], true) }
	}
	if index := descriptionsIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderDescriptions(c, index) }
	}
	if index := metadataIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderMetadata(c, index, &s.Metadata.Previews[index]) }
	}
	if index := drawerIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderDrawer(c, index, &s.Drawers.Previews[index]) }
	}
	if index := dialogIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderDialog(c, index, &s.Dialogs.Previews[index], true) }
	}
	if index := spoilerIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderSpoiler(c, index, &s.Spoilers.Previews[index], true) }
	}
	if index := dropzoneIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			s.renderDropzone(c, dropzoneExample(&s.Dropzones.Previews, index, true, c.Locale()))
		}
	}
	if index := recorderIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderRecorder(c, recorderExample(&s.Recorders.Previews, index)) }
	}
	if index := expandableTextIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderExpandableText(c, index) }
	}
	if index := speechBubbleIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderSpeechBubble(c, index, true) }
	}
	if id == speechBubbleInlineTagsID {
		return func(_ *State, c *ui.Context) { renderSpeechBubbleInlinePreview(c) }
	}
	if index := pieChartIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderPieChart(c, index, &s.PieCharts.Previews[index], true) }
	}
	if index := barChartIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderBarChart(c, index, &s.BarCharts.Previews[index], true) }
	}
	if index := barSegmentedIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderBarSegmented(c, index, &s.BarSegmented.Previews[index], true) }
	}
	if index := areaChartIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderAreaChart(c, index, &s.AreaCharts.Previews[index], true) }
	}
	if index := lineChartIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderLineChart(c, index, &s.LineCharts.Previews[index], true) }
	}
	if index := sparklineIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderSparklinePreview(c, index, &s.Sparklines.Previews[index]) }
	}
	if index := workingIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			if index == 10 || index == 12 {
				ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
					opts := working.ParticleOrbOptions{Size: 72, Phase: working.OrbResting}
					if index == 12 {
						working.ParticleRing(c, opts)
					} else {
						working.ParticleOrb(c, opts)
					}
				})
				return
			}
			renderWorkingBar(c, index, &s.WorkingBars.Previews[index])
		}
	}
	if index := hoverCardIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderHoverCardPreview(c, index, &s.HoverCards.Previews[index])
		}
	}
	if index := toolbarIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderToolbarPreview(c, index, &s.Toolbars.Previews[index])
		}
	}
	if index := imageViewerIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderImageViewerPreview(c, index, &s.ImageViewers.Previews[index])
		}
	}
	if index := expandableCardIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderExpandableCard(c, index, &s.ExpandableCards.Previews[index]) }
	}
	if index := usageMeterIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderUsageMeter(c, index, &s.UsageMeters.Previews[index]) }
	}
	if index := calendarIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderCalendarForm(c, index, s.Calendars.Previews.at(index)) }
	}
	if index := listIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderInformationList(c, index, &s.Lists.Previews[index], true) }
	}
	if index := reorderListIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderReorderableList(c, index, &s.ReorderLists.Previews[index], true) }
	}
	if index := inlineReadoutIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderInlineReadout(c, index, &s.InlineReadouts.Previews[index], true, s.previewStageActive(c))
		}
	}
	if index := dateReelIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderDateReelForm(c, index, s.DateReels.Previews.at(index), true) }
	}
	if index := timerIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderTimer(c, index, &s.Timers.Previews[index], true, s.previewStageActive(c))
		}
	}
	if index := gaugeIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderGauge(c, index, &s.Gauges.Previews[index]) }
	}
	if index := notificationIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			s.renderNotificationDemo(c, index, &s.NoticeFamily.Previews[index])
		}
	}
	if index := markdownReaderIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderMarkdownReaderWithStyle(c, index, s.MarkdownReaders.form(index, true), s.previewStageActive(c), s.codeStyle)
		}
	}
	if index := inlineEditIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderInlineEdit(c, s.InlineEdits.owner(index, true, false, c.Locale()), true)
		}
	}
	if index := annotationIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderAnnotation(c, s.Annotations.owner(index, true, false, c.Locale()), true)
		}
	}
	if index := textDiffIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderTextDiff(c, s.TextDiffs.owner(index, true, false, c.Locale()), true)
		}
	}
	if index := diffViewerIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderDiffViewerWithStyle(c, index, s.DiffViewers.form(index, true), s.codeStyle)
		}
	}
	if index := codeEditorIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderCodeEditorWithStyle(c, index, s.CodeEditors.form(index, true), s.codeStyle)
		}
	}
	if index := codeBlockIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderCodeBlockWithStyle(c, index, s.CodeBlocks.form(index, true), s.codeStyle)
		}
	}
	if index := fileTreeIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderFileTree(c, index, s.FileTrees.form(index, true)) }
	}
	if index := badgeIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderBadge(c, index, &s.Badges.Previews[index], true) }
	}
	if index := linkIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderLink(c, index, &s.Links.Previews[index]) }
	}
	if index := menuIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderMenuPreview(c, index, &s.Menus.Previews[index]) }
	}
	if index := slices.Index(identityMenuIDs[:], id); index >= 0 {
		return func(s *State, c *ui.Context) { renderIdentityMenu(c, index, &s.IdentityMenus.Previews[index]) }
	}
	if index := sliderIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderSlider(c, index, &s.Sliders.Previews[index]) }
	}
	if index := selectIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderSelect(c, index, &s.Selects.Previews[index]) }
	}
	if index := switchIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { renderSwitch(c, index, &s.Switches.Previews[index], true) }
	}
	if index := checkboxIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) { s.checkboxPreview(c, index) }
	}
	if index := shortcutIndex(id); index >= 0 {
		return func(s *State, c *ui.Context) {
			renderShortcutExample(c, index, s.Shortcuts.owner(index, true, false), true)
		}
	}
	if index := slices.Index(paginationIDs[:], id); index >= 0 {
		return func(s *State, c *ui.Context) { renderPaginationStage(c, &s.Paginations.Previews[index], index) }
	}
	if index := slices.Index([]string{"condition-filter", "condition-filter-sidebar", "condition-filter-cascading"}, id); index >= 0 {
		height := catalogPreviewHeight(e) - 2*catalogPreviewInset
		return func(s *State, c *ui.Context) {
			ui.Scroll(c.Key("conditions")).FillWidth().MaxHeight(height).Children(func() {
				renderFilter(c, &s.Filters.Previews[index], index)
			})
		}
	}

	switch id {
	case composerShellID:
		return func(s *State, c *ui.Context) { renderComposer(c, &s.Composers.Preview, true) }
	case composerCompletionID:
		return func(s *State, c *ui.Context) { renderComposerCompletion(c, &s.Composers.CompletionPreview, true) }
	case composerAttachmentsID:
		return func(s *State, c *ui.Context) {
			renderComposerAttachments(c, &s.Composers.AttachmentsPreview, true, nil)
		}
	case composerToolbarID:
		return func(s *State, c *ui.Context) { s.renderComposerToolbar(c, &s.Composers.ToolbarPreview, true) }
	case composerSettingsID:
		return func(s *State, c *ui.Context) { renderComposerSettings(c, &s.Composers.SettingsPreview, true) }
	case composerOrchestrationID:
		return func(s *State, c *ui.Context) { renderComposerOrchestration(c, &s.Composers.OrchestrationPreview, true) }
	case composerUtilityRailID:
		return func(s *State, c *ui.Context) { renderComposerUtilityRail(c, &s.Composers.UtilityRailPreview, true) }
	case composerConversationID:
		return func(s *State, c *ui.Context) {
			c.Key("conversation-card")
			stage := ui.Column(c).FillWidth().MinWidth(0)
			s.renderComposerConversation(c, &s.Composers.ConversationPreview, stage, 0, true)
		}
	case modelSelectorSessionID:
		return func(s *State, c *ui.Context) { renderModelSelectorSession(c, &s.ModelSelectors.SessionPreview, true) }
	case modelSelectorBasicID:
		return func(s *State, c *ui.Context) { renderBasicReasoningBar(c, &s.ModelSelectors.BasicPreview, true) }
	case modelSelectorCodexID:
		return func(s *State, c *ui.Context) { renderCodexUltraBar(c, &s.ModelSelectors.CodexPreview, true) }
	case quotaPoolBadgeID:
		return func(s *State, c *ui.Context) {
			renderQuotaPoolIndicatorShowcase(c, &s.QuotaPools.BadgePreview, quotapool.VariantCornerBadge, true)
		}
	case quotaPoolSubmergedID:
		return func(s *State, c *ui.Context) {
			renderQuotaPoolIndicatorShowcase(c, &s.QuotaPools.SubmergedPreview, quotapool.VariantSubmergedLogo, true)
		}
	case quotaPoolRailID:
		return func(s *State, c *ui.Context) { renderQuotaPoolRailDemo(c, &s.QuotaPools.RailPreview, true) }
	case quotaPoolWorkbenchID:
		return func(s *State, c *ui.Context) {
			renderQuotaPoolWorkbench(c, &s.QuotaPools.WorkbenchPreview, 320, 196, true)
		}
	case pathPickerDialogID:
		return func(s *State, c *ui.Context) {
			renderPathPickerBrowserShowcase(c, &s.PathPickers.BrowserPreview, true)
		}
	case pathPickerInputID:
		return func(s *State, c *ui.Context) {
			renderPathPickerInputShowcase(c, &s.PathPickers.InputPreview, true)
		}
	case helpTipBasicID:
		return func(s *State, c *ui.Context) {
			renderHelpTipBasicShowcase(c, &s.HelpTips.BasicPreview, true)
		}
	case helpTipShortcutsID:
		return func(s *State, c *ui.Context) {
			renderHelpTipShortcutsShowcase(c, &s.HelpTips.ShortcutsPreview, true)
		}
	case helpTipSectionsID:
		return func(s *State, c *ui.Context) {
			renderHelpTipSectionsShowcase(c, &s.HelpTips.SectionsPreview, true)
		}
	case "env-editor":
		return func(s *State, c *ui.Context) { renderEnvEditor(c, &s.EnvEditors.Preview) }
	case "table-value-bars":
		return func(s *State, c *ui.Context) { renderValueBarTable(c, s.Tables.valueBarsDemo(true, false), true) }
	case "table-columns":
		return func(s *State, c *ui.Context) { renderTable(c, s.Tables.columnsDemo(true, false), true) }
	case "table-sortable":
		return func(s *State, c *ui.Context) { renderTable(c, s.Tables.demo(true), true) }
	case "selection-toolbar":
		return func(s *State, c *ui.Context) {
			renderSelectionToolbarPreview(c, s.SelectionToolbars.demo(0, true, false))
		}
	case pageTransitionID:
		return func(s *State, c *ui.Context) { renderPageTransition(c, &s.PageTransitions.Previews[0], true) }
	case compareSliderID:
		return func(s *State, c *ui.Context) { renderCompareSliderDemo(c, &s.Compare.SliderPreview, true) }
	case compareLiveID:
		return func(s *State, c *ui.Context) { renderCompareLiveDemo(c, &s.Compare.LivePreview, true) }
	case compareWipeID:
		return func(s *State, c *ui.Context) { renderCompareWipeDemo(c, &s.Compare.WipePreview, true) }
	case panelRevealID:
		return func(s *State, c *ui.Context) { renderPanelRevealPreview(c, &s.PanelReveals.Previews[0]) }
	case textMotionID:
		return func(s *State, c *ui.Context) { renderTextMotionPreview(c, &s.TextMotions.Previews[0]) }
	case morphIconID:
		return func(s *State, c *ui.Context) { renderMorphIconPreview(c, &s.MorphIcons.Previews[0]) }
	case backdropID:
		return func(s *State, c *ui.Context) { renderBackdropPreview(c, &s.Backdrops.Previews[0]) }
	case markdownEditorIDs[0]:
		return func(s *State, c *ui.Context) { s.renderMarkdownEditorStage(c, s.MarkdownEditors.form(0, true), true) }
	case markdownEditorIDs[1]:
		return func(s *State, c *ui.Context) { s.renderMarkdownEditorStage(c, s.MarkdownEditors.form(1, true), true) }
	case actionClusterIDs[0]:
		return func(s *State, c *ui.Context) { renderActionClusterPreview(c, 0) }
	case actionClusterIDs[1]:
		return func(s *State, c *ui.Context) { renderActionClusterPreview(c, 1) }
	case actionClusterIDs[2]:
		return func(s *State, c *ui.Context) { renderActionClusterPreview(c, 2) }
	case "command-palette":
		return func(s *State, c *ui.Context) { renderCommandPalette(c, &s.CommandPalettes.Preview, true) }
	case compactDescriptionsID:
		return func(s *State, c *ui.Context) { renderCompactDescriptions(c, &s.CompactDescriptions.Preview) }
	case "taskcard-sent", "taskcard-received":
		return func(s *State, c *ui.Context) {
			side := taskcard.Sent
			if id == "taskcard-received" {
				side = taskcard.Received
			}
			root := ui.Column(c).FillWidth().MinWidth(0).Disabled(true).DimDisabled(false)
			host := ui.Local(root, "taskcard-preview", func() dispatchHost { return newDispatchHost(c.Locale(), side) })
			r := &host.Records[0]
			root.Children(func() {
				taskcard.Card(c, &r.Reading[side], taskcard.Options{Attempt: r.Envelope, Observation: r.Fact, Side: side, Labels: taskLabels(c.Locale()), ReduceMotion: true})
			})
		}
	case workingStateID:
		return func(s *State, c *ui.Context) { renderWorkingDefinitions(c) }
	case workingRoundMetricsID:
		return func(s *State, c *ui.Context) { renderWorkingRoundMetrics(c, &s.WorkingBars.RoundPrv, true) }
	case turnChangesID:
		return func(s *State, c *ui.Context) { renderTurnChanges(c, &s.TurnChanges.Preview, true) }
	case contextWindowID:
		return func(s *State, c *ui.Context) { renderContextWindow(c, &s.ContextWindows.Preview) }
	case sessionStatusID:
		return func(s *State, c *ui.Context) { renderSessionStatus(c, &s.SessionStatuses.Preview) }
	case sessionRuntimeBadgesID:
		return func(s *State, c *ui.Context) { renderSessionRuntimeBadges(c, &s.SessionRuntimeBadges.Preview) }
	case projectNavigationRowsID:
		return func(s *State, c *ui.Context) { renderNavRowsPreview(c, &s.NavRows.Preview, true) }
	case projectNavigationHoverID:
		return func(s *State, c *ui.Context) {
			renderSessionHoverTriggers(c, &s.SessionHoverCards.Preview, true)
		}
	case projectNavigationWorkbenchID:
		return func(s *State, c *ui.Context) {
			renderNavWorkbenchPane(c, &s.NavWorkbench.Preview, nil, true)
		}
	case projectNavigationSettingsID:
		return func(s *State, c *ui.Context) {
			renderNavSettingsOverview(c, &s.NavSettings.Preview, nil, true)
		}
	case sendButtonID:
		return func(s *State, c *ui.Context) { renderSendButtonPreview(c) }
	case "tag-input-suggestions":
		return func(s *State, c *ui.Context) { renderTagInputMode(c, &s.TagInputs.SuggestionsPreview, true) }
	case "tag-input":
		return func(s *State, c *ui.Context) { renderTagInput(c, &s.TagInputs.Preview) }
	case "icon-picker":
		return func(s *State, c *ui.Context) { s.IconPickers.Preview.render(c) }
	case colorPickerID:
		return func(s *State, c *ui.Context) { renderColorPickerPreview(c, &s.ColorPickers.Preview) }
	case contextPercentID:
		return func(s *State, c *ui.Context) { renderContextPercent(c, &s.ContextPercents.Preview, "percent-preview") }
	case holdMenuID:
		return func(s *State, c *ui.Context) { renderHoldMenu(c, &s.HoldMenus.Preview) }
	case worktreeMenuID:
		return func(s *State, c *ui.Context) { renderWorktreeMenu(c, &s.WorktreeMenus.Preview, true) }
	case descriptiveMenuID:
		return func(s *State, c *ui.Context) { renderDescriptiveMenu(c, &s.DescriptiveMenus.Preview) }
	case controlMenuID:
		return func(s *State, c *ui.Context) { renderControlMenu(c, &s.ControlMenus.Preview, true) }
	case keybindingsSettingsID:
		return func(s *State, c *ui.Context) { renderKeybindingsPreview(c, s.Keybindings.owner(true, false)) }
	case "tool-call":
		return func(s *State, c *ui.Context) {
			prefs := &s.toolCall.iconSettings
			for _, entry := range menuSession {
				if entry.Item.Type == "CommandExecution" {
					head := entry.header(c.Locale())
					head.Style = prefs.selectedCardStyle()
					head.IconColor = entry.iconColor(c, prefs)
					renderToolCallTileGroup(c, prefs, func() { card.ToolCall(c.Key("read"), nil, head) })
					break
				}
			}
		}
	case "tool-call-states":
		return func(s *State, c *ui.Context) {
			prefs := &s.toolCall.iconSettings
			// The directory tile shows the waiting, allowed and denied cards together.
			nameWidth := toolCallStatesNameWidth(c)
			renderToolCallTileGroup(c, prefs, func() {
				for _, row := range toolCallStateGroups[1].rows {
					row.card(c.Key(row.outcome), nameWidth, prefs)
				}
			})
		}
	case "tool-call-groups":
		return func(s *State, c *ui.Context) {
			prefs := &s.toolCall.iconSettings
			o, failureText := groupHeader(c, groupRecording[1:len(groupRecording)-1], true, prefs)
			o.Style = prefs.selectedCardStyle()
			if failureText != "" {
				o.Summary += " · " + failureText
			}
			card.ToolCall(c, nil, o)
		}
	case "tool-call-effects":
		return func(s *State, c *ui.Context) {
			prefs := &s.toolCall.iconSettings
			renderToolCallTileGroup(c, prefs, func() {
				card.ToolCall(c.Key("outline"), nil, card.ToolCallOptions{Style: prefs.selectedCardStyle(), Name: galleryText(c.Locale(), "callCommand"), Icon: icons.Terminal(), IconColor: prefs.colorForCategory(c, "command"), BusyIconAccent: prefs.busyIconAccentEnabled(),
					Summary: galleryText(c.Locale(), "callEffectOutline"), Status: galleryText(c.Locale(), "callEffectIdle"), HideStatusText: true})
			})
		}
	case "tool-call-icon-colors":
		return func(s *State, c *ui.Context) {
			prefs := &s.toolCall.iconSettings
			t := c.Theme()
			ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					for _, tone := range card.ToolIconTones() {
						col := prefs.colorForKind(c, tone)
						if col.A == 0 {
							col = t.TextMuted
						}
						ui.Box(c).Size(10, 10).Radius(theme.RadiusPill).Background(col).AccessHidden(true)
					}
				})
				renderToolCallTileGroup(c, prefs, func() {
					card.ToolCall(c.Key("edit"), nil, card.ToolCallOptions{Style: prefs.selectedCardStyle(), Name: galleryText(c.Locale(), "callHeadEditName"), Icon: icons.FilePenLine(),
						IconColor: prefs.colorForCategory(c, "edit"), Summary: "ui/card/tool_call.go", Status: galleryText(c.Locale(), "callDone"), Succeeded: true})
				})
			})
		}
	case "tool-call-story":
		return func(s *State, c *ui.Context) {
			prefs := &s.toolCall.iconSettings
			t := c.Theme()
			locale := c.Locale()
			cardStyle := prefs.selectedCardStyle()
			nameWidth := s.toolCall.story.nameWidth.measure(c)
			bubbleBg := t.Surface
			bubbleEdge := t.Text.Alpha(.08)
			if !t.Dark {
				bubbleBg = theme.TokensOf(c).Surface.Raised
			}
			ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).Justify(ui.End).Children(func() {
					ui.Row(c).MaxWidthPercent(88).Padding(5, 10).Radius(theme.TokensOf(c).Radius.Panel, theme.TokensOf(c).Radius.Panel, theme.TokensOf(c).Radius.Micro, theme.TokensOf(c).Radius.Panel).
						Background(bubbleBg).Border(1, bubbleEdge).Children(func() {
						ui.Text(c, galleryText(locale, "callStoryPreviewPrompt")).FontSize(11.5).LineHeight(1.35).
							MinWidth(0).SingleLine().Ellipsis("\u2026")
					})
				})
				renderToolCallTileGroup(c, prefs, func() {
					card.ToolCall(c.Key("story-prev-think"), nil, card.ToolCallOptions{
						Style:          cardStyle,
						NameWidth:      nameWidth,
						Name:           galleryText(locale, "callHeadApproachName"),
						Icon:           icons.Sparkles(),
						IconColor:      prefs.colorForCategory(c, "think"),
						Summary:        "Refining chart variant taxonomy",
						Status:         galleryText(locale, "callHeadApproachStatus"),
						HideStatusText: true,
					})
					card.ToolCall(c.Key("story-prev-edit"), nil, card.ToolCallOptions{
						Style:     cardStyle,
						NameWidth: nameWidth,
						Name:      galleryText(locale, "callHeadEditName"),
						Icon:      icons.FilePenLine(),
						IconColor: prefs.colorForCategory(c, "edit"),
						Summary:   "pie_chart.go  +6 \u22128",
						Status:    galleryText(locale, "callDone"),
						Elapsed:   "0.1 s",
						Succeeded: true,
					})
				})
			})
		}
	case "tool-call-question-story":
		return func(s *State, c *ui.Context) {
			prefs := &s.toolCall.iconSettings
			locale := c.Locale()
			cardStyle := prefs.selectedCardStyle()
			nameWidth := s.toolCall.questionStory.measureNameWidth(c)
			ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
				card.ToolCall(c.Key("qstory-prev-ask"), nil, card.ToolCallOptions{
					Style:          cardStyle,
					NameWidth:      nameWidth,
					Name:           galleryText(locale, "callHeadAskName"),
					Icon:           icons.MessageCircle(),
					IconColor:      prefs.colorForCategory(c, "interaction"),
					Summary:        galleryText(locale, "callQuestionStoryBlockingTopic"),
					Status:         galleryText(locale, "callAskOriginal"),
					Succeeded:      true,
					HideStatusText: true,
				})
				card.ToolCall(c.Key("qstory-prev-receipt"), nil, card.ToolCallOptions{
					Style:          cardStyle,
					NameWidth:      nameWidth,
					Name:           galleryText(locale, "callAskReceiptName"),
					Icon:           icons.CornerDownRight(),
					IconColor:      prefs.colorForCategory(c, "interaction"),
					Summary:        galleryText(locale, "callQuestionStoryQueueOpt1"),
					Status:         galleryText(locale, "callAskTurnReceipt", map[string]any{"asked": 1, "answered": 2}),
					Succeeded:      true,
					HideStatusText: true,
				})
			})
		}
	case "spinner-arc":
		return func(s *State, c *ui.Context) {
			ui.Row(c).FillWidth().Center().Gap(24).Children(func() {
				for _, size := range []spinner.Size{spinner.Small, spinner.Medium, spinner.Large} {
					c.Key(size)
					spinner.Spinner(c, spinner.Options{Size: size, Color: c.Theme().Text})
				}
			})
		}
	case "ai-todo-popover":
		return func(s *State, c *ui.Context) {
			ui.Column(c).FillWidth().Center().Gap(12).Children(func() {
				ui.Text(c, galleryText(c.Locale(), "aiTodoPlanLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				checklist.TodoPopover(c, &s.AITodoPreview.popup, s.AITodoPreview.options(c.Locale()))
			})
		}
	case "task-monitor":
		return func(s *State, c *ui.Context) {
			ui.Column(c).FillWidth().Center().Gap(10).Children(func() {
				ui.Text(c, galleryText(c.Locale(), "taskMonitorBarLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				taskmonitor.Popover(c, &s.TaskMonitorPreview.popover, s.TaskMonitorPreview.options(c.Locale()))
			})
		}
	case "task-checklist":
		return func(s *State, c *ui.Context) {
			checklist.TaskChecklist(c, checklist.TaskChecklistOptions{Title: galleryText(c.Locale(), "checklistPreviewTitle"), Items: []checklist.TaskChecklistItem{
				{ID: "first", Title: galleryText(c.Locale(), "checklistTaskcopy"), State: status.StatusDone},
				{ID: "second", Title: galleryText(c.Locale(), "checklistTaskspacing"), State: status.StatusPending},
			}})
		}
	case "status-indicator":
		return func(s *State, c *ui.Context) {
			status.StatusIndicator(c, status.StatusIndicatorOptions{State: status.StatusDone, Label: galleryText(c.Locale(), "indicatorPreview")})
		}
	case "foundation":
		return func(s *State, c *ui.Context) {
			ui.Column(c).FillWidth().Gap(4).Children(func() {
				tok := theme.TokensOf(c)
				ui.Text(c, galleryText(c.Locale(), "foundationOverviewPreviewTitle")).FontSize(22).FixedLineHeight(26).FontWeight(600)
				ui.Row(c).Gap(8).Children(func() {
					for _, color := range []ui.Color{tok.Text.Primary, tok.Text.Secondary, tok.Brand.Primary, tok.Action.Primary} {
						ui.Box(c).Size(38, 26).Radius(tok.Radius.Panel).Background(color)
					}
				})
				ui.Text(c, galleryText(c.Locale(), "foundationOverviewPreviewScale")).FontSize(12).FixedLineHeight(18).TextColor(tok.Text.Tertiary)
			})
		}
	case "foundation-color-system":
		return func(s *State, c *ui.Context) {
			ui.Column(c).FillWidth().Gap(4).Children(func() {
				tok := theme.TokensOf(c)
				ui.Text(c, "Tokens · WCAG AA").FontSize(14).FixedLineHeight(20).FontWeight(600).TextColor(tok.Text.Primary)
				ui.Row(c).Gap(6).Children(func() {
					for _, col := range []ui.Color{tok.Brand.Primary, tok.Status.Success.Fill, tok.Status.Warning.Fill, tok.Status.Danger.Fill, tok.Status.Info.Fill} {
						ui.Box(c).Size(28, 22).Radius(tok.Radius.Small).Background(col)
					}
				})
				ui.Text(c, "Light · Dark · OLED").Font(theme.TokensOf(c).Typography.MonoFont).FontSize(11).FixedLineHeight(16).TextColor(tok.Text.Tertiary)
			})
		}
	case "foundation-scales":
		return func(s *State, c *ui.Context) {
			ui.Column(c).FillWidth().Gap(4).Children(func() {
				tok := theme.TokensOf(c)
				scaleLine := fmt.Sprintf("%g / %g / %g / %g / %g / %g",
					theme.TokensOf(c).Typography.Display, theme.TokensOf(c).Typography.Title, theme.TokensOf(c).Typography.Heading, theme.TokensOf(c).Typography.ReadingSize, theme.TokensOf(c).Typography.Body, theme.TokensOf(c).Typography.Caption)
				heightsLine := fmt.Sprintf("%g / %g / %g DIP",
					theme.ControlHeightSmall, theme.ControlHeightMedium, theme.ControlHeightLarge)
				ui.Text(c, scaleLine).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(13).FixedLineHeight(18).FontWeight(600).TextColor(tok.Text.Primary)
				ui.Row(c).Gap(6).AlignItems(ui.End).Children(func() {
					for _, h := range []float32{14, 20, 26, 32} {
						ui.Box(c).Size(28, h).Radius(tok.Radius.Small).Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Base)
					}
				})
				ui.Text(c, heightsLine).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(11).FixedLineHeight(16).TextColor(tok.Text.Tertiary)
			})
		}
	case "foundation-governance":
		return func(s *State, c *ui.Context) {
			ui.Column(c).FillWidth().Gap(4).Children(func() {
				tok := theme.TokensOf(c)
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(44, 24).Radius(tok.Radius.Control).Background(tok.Action.Primary)
					ui.Box(c).Size(44, 24).Radius(tok.Radius.Control).Background(tok.Surface.Inset).Border(theme.BorderWidthStrong, tok.Focus.Ring)
					ui.Box(c).Size(44, 24).Radius(tok.Radius.Control).Background(tok.Status.Danger.Surface).Border(theme.BorderWidthStrong, tok.Focus.InvalidRing)
				})
				ui.Text(c, "States · Recipes · Ratchet").Font(theme.TokensOf(c).Typography.MonoFont).FontSize(11).FixedLineHeight(16).TextColor(tok.Text.Tertiary)
			})
		}
	case "table-of-contents":
		return (*State).contentsCard
	case messageAttachmentsID:
		return renderAttachmentCard
	case "notification-center":
		return func(s *State, c *ui.Context) { s.NotificationCenter[1].renderHeader(c, nil) }
	case "message-turn-rail":
		return func(s *State, c *ui.Context) { renderMessageRailCard(c, &s.cardExamples.turn, false) }
	case "message-chapter-rail":
		return func(s *State, c *ui.Context) { renderMessageRailCard(c, &s.cardExamples.chapter, true) }
	case "progress-ring":
		return renderProgressRingCard
	case scrollProgressID:
		return func(s *State, c *ui.Context) { renderScrollProgressShowcase(c, &s.ScrollProgress.Preview, true) }
	case statusBarID:
		return func(s *State, c *ui.Context) { renderStatusBarPreviewCard(c, &s.StatusBars.Preview) }
	case machineViewID:
		return func(s *State, c *ui.Context) { renderMachineViewPreviewCard(c, &s.MachineViews.Preview) }
	case "file-tree-icons":
		return renderFileIconsCard
	case settingsPrimitiveIDs[0]:
		return (*State).settingsSectionCard
	case settingsPrimitiveIDs[1]:
		return (*State).settingsSubnavCard
	case appearanceSettingsID:
		return (*State).settingsAppearanceCard
	}
	if !e.Legacy && (e.Topic == "input" || e.Topic == "textarea") {
		return selectInputPreview(id)
	}
	return selectButtonPreview(id)
}
