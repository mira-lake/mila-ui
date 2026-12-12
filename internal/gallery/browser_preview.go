package gallery

import (
	"embed"
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/codeblock"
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
			return d.Tree.QueryValue() != ""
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

func renderToolCallTileGroup(prefs *toolCallIconSettings, rows func()) {
	owner := ui.Column().Key("tool-preview-group").Style(style.Width(style.Fill), style.MinWidth(0))
	state := &card.ToolGroupState{}
	ui.OnCleanup(state.Close)
	owner.Children(func() {
		card.ToolGroup(state, card.ToolGroupOptions{
			StyleFunc: prefs.readGroupStyle,
			Header:    card.ToolCallOptions{NameFunc: browserLabel("callGroupName"), Icon: icons.Layers(), Succeeded: true, HideStatusText: true},
			Rows:      rows,
		}).Key("group")
	})
}

// A binding holds only immutable form identity. Model and native state belong
// to the window rendering the card, and are touched only when it mounts.
type catalogCardRenderer func(*State)

var catalogCardRenderers map[string]catalogCardRenderer

func init() {
	catalogCardRenderers = make(map[string]catalogCardRenderer, len(catalogEntries))
	for _, e := range catalogEntries {
		catalogCardRenderers[e.ID] = selectCatalogPreview(e)
	}
}

func (s *State) browserPreview(e CatalogEntry) {
	if render := catalogCardRenderers[e.ID]; render != nil {
		render(s)
		return
	}
	ui.Text(browserLabel("previewOpenExample")).Style(style.TextColor(style.Palette.TextMuted))
}

func (s *State) staticCatalogPreview(page int) {
	c := ui.Current()
	ui.DynamicOn(func() bool { return c.Theme().Dark }, func(dark bool) {
		b := &s.Browser
		if b.Images == nil || b.ImageDark != dark {
			b.Images = make(map[int]ui.ImageSource)
			b.ImageDark = dark
		}
		src := b.Images[page]
		if src == nil {
			mode := "light"
			if dark {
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
	readers.WatchSnapshot(func() codeblock.CodeStyle { return s.liveSettings().CodeStyle }, func(next, _ codeblock.CodeStyle) {
		if next == codeblock.CodeStyleAuto {
			next = codeblock.CodeStyleMila
		}
		name.Set(string(next))
	})
	return codeblock.CodeStyleAuto
}

func selectCatalogPreview(e CatalogEntry) catalogCardRenderer {
	id := e.ID
	if !e.LivePreview {
		page := e.Index
		return func(s *State) { s.staticCatalogPreview(page) }
	}

	if index := dividerIndex(id); index >= 0 {
		return func(s *State) { renderDivider(index, s.Dividers.demo(index, true, false), true) }
	}
	if index := slices.Index(editableTextIDs[:], id); index >= 0 {
		return func(s *State) { renderEditableText(index, &s.EditablePreviews[index]) }
	}
	if index := skeletonIndex(id); index >= 0 {
		return func(s *State) { renderSkeleton(index, &skeletonDemo{}, true) }
	}
	if index := treeTableIndex(id); index >= 0 {
		return func(s *State) { renderTreeTable(index, s.TreeTables.demo(index, true, false), true) }
	}
	if index := sidebarIndex(id); index >= 0 {
		return func(s *State) {
			if index == projectNavigationFormIndex {
				projectNavigationExample(&s.projectNavigation.preview).render(true)
				return
			}
			renderSidebarForm(index, &s.sidebarExamples().Previews[index], true)
		}
	}
	if index := stepperIndex(id); index >= 0 {
		return func(s *State) { renderStepper(index, &s.Steppers.Previews[index]) }
	}
	if index := tabsIndex(id); index >= 0 {
		return func(s *State) { renderTabs(index, &s.Tabs.Previews[index], true) }
	}
	if index := breadcrumbIndex(id); index >= 0 {
		return func(s *State) {
			renderBreadcrumb(index, &s.Breadcrumbs.Previews[index], s.sourceRef())
		}
	}
	if index := floatingPanelIndex(id); index >= 0 {
		return func(s *State) {
			renderFloatingPanel(index, &s.FloatingPanels.Previews[index], true)
		}
	}
	if index := segmentedIndex(id); index >= 0 {
		return func(s *State) { renderSegmented(index, &s.Segmented.Previews[index]) }
	}
	if index := checkboxCardIndex(id); index >= 0 {
		return func(s *State) { renderCheckboxCards(index, &s.CheckboxCards.Previews[index]) }
	}
	if index := toggleGroupIndex(id); index >= 0 {
		return func(s *State) { renderToggleGroup(index, &s.ToggleGroup.Previews[index]) }
	}
	if index := radioCardIndex(id); index >= 0 {
		return func(s *State) { s.renderRadioCards(index, &s.RadioCards.Previews[index], false) }
	}
	if index := tagIndex(id); index >= 0 {
		return func(s *State) { renderTag(index, &s.Tags.Previews[index], true) }
	}
	if index := descriptionsIndex(id); index >= 0 {
		return func(s *State) { renderDescriptions(index) }
	}
	if index := metadataIndex(id); index >= 0 {
		return func(s *State) { renderMetadata(index, &s.Metadata.Previews[index]) }
	}
	if index := drawerIndex(id); index >= 0 {
		return func(s *State) { renderDrawer(index, &s.Drawers.Previews[index]) }
	}
	if index := dialogIndex(id); index >= 0 {
		return func(s *State) { renderDialog(index, &s.Dialogs.Previews[index], true) }
	}
	if index := spoilerIndex(id); index >= 0 {
		return func(s *State) { renderSpoiler(index, &s.Spoilers.Previews[index], true) }
	}
	if index := dropzoneIndex(id); index >= 0 {
		return func(s *State) {
			c := ui.Current()
			s.renderDropzone(dropzoneExample(&s.Dropzones.Previews, index, true, ui.Untrack(c.Locale)))
		}
	}
	if index := recorderIndex(id); index >= 0 {
		return func(s *State) { renderRecorder(recorderExample(&s.Recorders.Previews, index)) }
	}
	if index := expandableTextIndex(id); index >= 0 {
		return func(s *State) { renderExpandableText(index) }
	}
	if index := speechBubbleIndex(id); index >= 0 {
		return func(s *State) { renderSpeechBubble(index, true) }
	}
	if id == speechBubbleInlineTagsID {
		return func(_ *State) { renderSpeechBubbleInlinePreview() }
	}
	if index := pieChartIndex(id); index >= 0 {
		return func(s *State) { renderPieChart(index, &s.PieCharts.Previews[index], true) }
	}
	if index := barChartIndex(id); index >= 0 {
		return func(s *State) { renderBarChart(index, &s.BarCharts.Previews[index], true) }
	}
	if index := barSegmentedIndex(id); index >= 0 {
		return func(s *State) { renderBarSegmented(index, &s.BarSegmented.Previews[index], true) }
	}
	if index := areaChartIndex(id); index >= 0 {
		return func(s *State) { renderAreaChart(index, &s.AreaCharts.Previews[index], true) }
	}
	if index := lineChartIndex(id); index >= 0 {
		return func(s *State) { renderLineChart(index, &s.LineCharts.Previews[index], true) }
	}
	if index := sparklineIndex(id); index >= 0 {
		return func(s *State) { renderSparklinePreview(index, &s.Sparklines.Previews[index]) }
	}
	if index := workingIndex(id); index >= 0 {
		return func(s *State) {
			if index == 10 || index == 12 {
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
					opts := working.ParticleOrbOptions{Size: 72, Phase: working.OrbResting}
					if index == 12 {
						working.ParticleRing(opts)
					} else {
						working.ParticleOrb(opts)
					}
				})
				return
			}
			renderWorkingBar(index, &s.WorkingBars.Previews[index])
		}
	}
	if index := hoverCardIndex(id); index >= 0 {
		return func(s *State) {
			renderHoverCardPreview(index, &s.HoverCards.Previews[index])
		}
	}
	if index := toolbarIndex(id); index >= 0 {
		return func(s *State) {
			renderToolbarPreview(index, &s.Toolbars.Previews[index])
		}
	}
	if index := imageViewerIndex(id); index >= 0 {
		return func(s *State) {
			renderImageViewerPreview(index, &s.ImageViewers.Previews[index])
		}
	}
	if index := expandableCardIndex(id); index >= 0 {
		return func(s *State) { renderExpandableCard(index, &s.ExpandableCards.Previews[index]) }
	}
	if index := usageMeterIndex(id); index >= 0 {
		return func(s *State) { renderUsageMeter(index, &s.UsageMeters.Previews[index]) }
	}
	if index := calendarIndex(id); index >= 0 {
		return func(s *State) { renderCalendarForm(index, s.Calendars.Previews.at(index)) }
	}
	if index := listIndex(id); index >= 0 {
		return func(s *State) { renderInformationList(index, &s.Lists.Previews[index], true) }
	}
	if index := reorderListIndex(id); index >= 0 {
		return func(s *State) { renderReorderableList(index, &s.ReorderLists.Previews[index], true) }
	}
	if index := inlineReadoutIndex(id); index >= 0 {
		return func(s *State) {
			renderInlineReadout(index, &s.InlineReadouts.Previews[index], true, s.previewStageActive())
		}
	}
	if index := dateReelIndex(id); index >= 0 {
		return func(s *State) { renderDateReelForm(index, s.DateReels.Previews.at(index), true) }
	}
	if index := timerIndex(id); index >= 0 {
		return func(s *State) {
			renderTimer(index, &s.Timers.Previews[index], true, true)
		}
	}
	if index := gaugeIndex(id); index >= 0 {
		return func(s *State) { renderGauge(index, &s.Gauges.Previews[index]) }
	}
	if index := notificationIndex(id); index >= 0 {
		return func(s *State) {
			s.renderNotificationDemo(index, &s.NoticeFamily.Previews[index])
		}
	}
	if index := markdownReaderIndex(id); index >= 0 {
		return func(s *State) {
			d := s.MarkdownReaders.form(index, true)
			renderMarkdownReaderWithStyle(index, d, true, s.mountedCodeStyle(d.Style, index != 8 && index != 16))
		}
	}
	if index := inlineEditIndex(id); index >= 0 {
		return func(s *State) {
			c := ui.Current()
			renderInlineEdit(s.InlineEdits.owner(index, true, false, ui.Untrack(c.Locale)), true)
		}
	}
	if index := annotationIndex(id); index >= 0 {
		return func(s *State) {
			c := ui.Current()
			renderAnnotation(s.Annotations.owner(index, true, false, ui.Untrack(c.Locale)), true)
		}
	}
	if index := textDiffIndex(id); index >= 0 {
		return func(s *State) {
			c := ui.Current()
			renderTextDiff(s.TextDiffs.owner(index, true, false, ui.Untrack(c.Locale)), true)
		}
	}
	if index := diffViewerIndex(id); index >= 0 {
		return func(s *State) {
			d := s.DiffViewers.form(index, true)
			renderDiffViewerWithStyle(index, d, s.mountedCodeStyle(d.Style, index != 11))
		}
	}
	if index := codeEditorIndex(id); index >= 0 {
		return func(s *State) {
			d := s.CodeEditors.form(index, true)
			renderCodeEditorWithStyle(index, d, s.mountedCodeStyle(d.Style, index != 7))
		}
	}
	if index := codeBlockIndex(id); index >= 0 {
		return func(s *State) {
			d := s.CodeBlocks.form(index, true)
			renderCodeBlockWithStyle(index, d, s.mountedCodeStyle(d.Style, index < 9))
		}
	}
	if index := fileTreeIndex(id); index >= 0 {
		return func(s *State) { renderFileTree(index, s.FileTrees.form(index, true)) }
	}
	if index := badgeIndex(id); index >= 0 {
		return func(s *State) { renderBadge(index, &s.Badges.Previews[index], true) }
	}
	if index := linkIndex(id); index >= 0 {
		return func(s *State) { renderLink(index, &s.Links.Previews[index]) }
	}
	if index := menuIndex(id); index >= 0 {
		return func(s *State) { renderMenuPreview(index, &s.Menus.Previews[index]) }
	}
	if index := slices.Index(identityMenuIDs[:], id); index >= 0 {
		return func(s *State) { renderIdentityMenu(index, &s.IdentityMenus.Previews[index]) }
	}
	if index := sliderIndex(id); index >= 0 {
		return func(s *State) { renderSlider(index, &s.Sliders.Previews[index]) }
	}
	if index := selectIndex(id); index >= 0 {
		return func(s *State) { renderSelect(index, &s.Selects.Previews[index]) }
	}
	if index := switchIndex(id); index >= 0 {
		return func(s *State) { renderSwitch(index, &s.Switches.Previews[index], true) }
	}
	if index := checkboxIndex(id); index >= 0 {
		return func(s *State) { s.checkboxPreview(index) }
	}
	if index := shortcutIndex(id); index >= 0 {
		return func(s *State) {
			renderShortcutExample(index, s.Shortcuts.owner(index, true, false), true)
		}
	}
	if index := slices.Index(paginationIDs[:], id); index >= 0 {
		return func(s *State) { renderPaginationStage(&s.Paginations.Previews[index], index) }
	}
	if index := slices.Index([]string{"condition-filter", "condition-filter-sidebar", "condition-filter-cascading"}, id); index >= 0 {
		height := catalogPreviewHeight(e) - 2*catalogPreviewInset
		return func(s *State) {
			ui.ScrollView().Key("conditions").Style(style.Width(style.Fill), style.MaxHeight(height)).Children(func() {
				renderFilter(&s.Filters.Previews[index], index)
			})
		}
	}

	switch id {
	case composerShellID:
		return func(s *State) { renderComposer(&s.Composers.Preview, true) }
	case composerCompletionID:
		return func(s *State) { renderComposerCompletion(&s.Composers.CompletionPreview, true) }
	case composerAttachmentsID:
		return func(s *State) {
			renderComposerAttachments(&s.Composers.AttachmentsPreview, true, nil)
		}
	case composerToolbarID:
		return func(s *State) { s.renderComposerToolbar(&s.Composers.ToolbarPreview, true) }
	case composerSettingsID:
		return func(s *State) { renderComposerSettings(&s.Composers.SettingsPreview, true) }
	case composerOrchestrationID:
		return func(s *State) { renderComposerOrchestration(&s.Composers.OrchestrationPreview, true) }
	case composerUtilityRailID:
		return func(s *State) { renderComposerUtilityRail(&s.Composers.UtilityRailPreview, true) }
	case composerConversationID:
		return func(s *State) {
			stage := ui.Column().Key("conversation-card").Style(style.Width(style.Fill), style.MinWidth(0))
			s.renderComposerConversation(&s.Composers.ConversationPreview, stage, 0, true)
		}
	case modelSelectorSessionID:
		return func(s *State) { renderModelSelectorSession(&s.ModelSelectors.SessionPreview, true) }
	case modelSelectorBasicID:
		return func(s *State) { renderBasicReasoningBar(&s.ModelSelectors.BasicPreview, true) }
	case modelSelectorCodexID:
		return func(s *State) { renderCodexUltraBar(&s.ModelSelectors.CodexPreview, true) }
	case quotaPoolBadgeID:
		return func(s *State) {
			renderQuotaPoolIndicatorShowcase(&s.QuotaPools.BadgePreview, quotapool.VariantCornerBadge, true)
		}
	case quotaPoolSubmergedID:
		return func(s *State) {
			renderQuotaPoolIndicatorShowcase(&s.QuotaPools.SubmergedPreview, quotapool.VariantSubmergedLogo, true)
		}
	case quotaPoolRailID:
		return func(s *State) { renderQuotaPoolRailDemo(&s.QuotaPools.RailPreview, true) }
	case quotaPoolWorkbenchID:
		return func(s *State) {
			renderQuotaPoolWorkbench(&s.QuotaPools.WorkbenchPreview, 320, 196, true)
		}
	case pathPickerDialogID:
		return func(s *State) {
			renderPathPickerBrowserShowcase(&s.PathPickers.BrowserPreview, true)
		}
	case pathPickerInputID:
		return func(s *State) {
			renderPathPickerInputShowcase(&s.PathPickers.InputPreview, true)
		}
	case helpTipBasicID:
		return func(s *State) {
			renderHelpTipBasicShowcase(&s.HelpTips.BasicPreview, true)
		}
	case helpTipShortcutsID:
		return func(s *State) {
			renderHelpTipShortcutsShowcase(&s.HelpTips.ShortcutsPreview, true)
		}
	case helpTipSectionsID:
		return func(s *State) {
			renderHelpTipSectionsShowcase(&s.HelpTips.SectionsPreview, true)
		}
	case "env-editor":
		return func(s *State) { renderEnvEditor(&s.EnvEditors.Preview) }
	case "table-value-bars":
		return func(s *State) { renderValueBarTable(s.Tables.valueBarsDemo(true, false), true) }
	case "table-columns":
		return func(s *State) { renderTable(s.Tables.columnsDemo(true, false), true) }
	case "table-sortable":
		return func(s *State) { renderTable(s.Tables.demo(true), true) }
	case "selection-toolbar":
		return func(s *State) {
			renderSelectionToolbarPreview(s.SelectionToolbars.demo(0, true, false))
		}
	case pageTransitionID:
		return func(s *State) { renderPageTransition(&s.PageTransitions.Previews[0], true) }
	case compareSliderID:
		return func(s *State) { renderCompareSliderDemo(&s.Compare.SliderPreview, true) }
	case compareLiveID:
		return func(s *State) { renderCompareLiveDemo(&s.Compare.LivePreview, true) }
	case compareWipeID:
		return func(s *State) { renderCompareWipeDemo(&s.Compare.WipePreview, true) }
	case panelRevealID:
		return func(s *State) { renderPanelRevealPreview(&s.PanelReveals.Previews[0]) }
	case textMotionID:
		return func(s *State) { renderTextMotionPreview(&s.TextMotions.Previews[0]) }
	case morphIconID:
		return func(s *State) { renderMorphIconPreview(&s.MorphIcons.Previews[0]) }
	case backdropID:
		return func(s *State) { renderBackdropPreview(&s.Backdrops.Previews[0]) }
	case markdownEditorIDs[0]:
		return func(s *State) { s.renderMarkdownEditorStage(s.MarkdownEditors.form(0, true), true) }
	case markdownEditorIDs[1]:
		return func(s *State) { s.renderMarkdownEditorStage(s.MarkdownEditors.form(1, true), true) }
	case actionClusterIDs[0]:
		return func(s *State) { renderActionClusterPreview(0) }
	case actionClusterIDs[1]:
		return func(s *State) { renderActionClusterPreview(1) }
	case actionClusterIDs[2]:
		return func(s *State) { renderActionClusterPreview(2) }
	case "command-palette":
		return func(s *State) { renderCommandPalette(&s.CommandPalettes.Preview, true) }
	case compactDescriptionsID:
		return func(s *State) { renderCompactDescriptions(&s.CompactDescriptions.Preview) }
	case "taskcard-sent", "taskcard-received":
		return func(s *State) {
			c := ui.Current()
			side := taskcard.Sent
			if id == "taskcard-received" {
				side = taskcard.Received
			}
			root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Disabled(true).DimDisabled(false)
			reading := &taskcard.State{}
			root.Children(func() {
				record := ui.NewMemoFunc(func() *dispatchRecord {
					host := newDispatchHost(c.Locale(), side)
					return &host.Records[0]
				}, nil)
				taskcard.Card(reading, taskcard.Options{
					AttemptFunc:     func() taskcard.Attempt { return record.Get().Envelope },
					ObservationFunc: func() taskcard.Observation { return record.Get().Fact },
					Side:            side, LabelsFunc: func() taskcard.Labels { return taskLabels(c.Locale()) }, ReduceMotion: true,
				})
			})
		}
	case workingStateID:
		return func(s *State) { renderWorkingDefinitions() }
	case workingRoundMetricsID:
		return func(s *State) { renderWorkingRoundMetrics(&s.WorkingBars.RoundPrv, true) }
	case turnChangesID:
		return func(s *State) { renderTurnChanges(&s.TurnChanges.Preview, true) }
	case contextWindowID:
		return func(s *State) { renderContextWindow(&s.ContextWindows.Preview) }
	case sessionStatusID:
		return func(s *State) { renderSessionStatus(&s.SessionStatuses.Preview) }
	case sessionRuntimeBadgesID:
		return func(s *State) { renderSessionRuntimeBadges(&s.SessionRuntimeBadges.Preview) }
	case projectNavigationRowsID:
		return func(s *State) { renderNavRowsPreview(&s.NavRows.Preview, true) }
	case projectNavigationHoverID:
		return func(s *State) {
			renderSessionHoverTriggers(&s.SessionHoverCards.Preview, true)
		}
	case projectNavigationWorkbenchID:
		return func(s *State) {
			renderNavWorkbenchPane(&s.NavWorkbench.Preview, nil, true)
		}
	case projectNavigationSettingsID:
		return func(s *State) {
			renderNavSettingsOverview(&s.NavSettings.Preview, nil, true)
		}
	case sendButtonID:
		return func(s *State) { renderSendButtonPreview() }
	case "tag-input-suggestions":
		return func(s *State) { renderTagInputMode(&s.TagInputs.SuggestionsPreview, true) }
	case "tag-input":
		return func(s *State) { renderTagInput(&s.TagInputs.Preview) }
	case "icon-picker":
		return func(s *State) { s.IconPickers.Preview.render() }
	case colorPickerID:
		return func(s *State) { renderColorPickerPreview(&s.ColorPickers.Preview) }
	case contextPercentID:
		return func(s *State) { renderContextPercent(&s.ContextPercents.Preview, "percent-preview") }
	case holdMenuID:
		return func(s *State) { renderHoldMenu(&s.HoldMenus.Preview) }
	case worktreeMenuID:
		return func(s *State) { renderWorktreeMenu(&s.WorktreeMenus.Preview, true) }
	case descriptiveMenuID:
		return func(s *State) { renderDescriptiveMenu(&s.DescriptiveMenus.Preview) }
	case controlMenuID:
		return func(s *State) { renderControlMenu(&s.ControlMenus.Preview, true) }
	case keybindingsSettingsID:
		return func(s *State) { renderKeybindingsPreview(s.Keybindings.owner(true, false)) }
	case "tool-call":
		return func(s *State) {
			c := ui.Current()
			prefs := &s.toolCall.iconSettings
			for _, entry := range menuSession {
				if entry.Item.Type == "CommandExecution" {
					head := toolReceipt(func() card.ToolCallOptions { return entry.header(c.Locale()) })
					head.NameFunc = func() string { return entry.header(c.Locale()).Name }
					head.StyleFunc = prefs.readCardStyle
					head.IconColorFunc = prefs.iconColor(entry.categoryID())
					renderToolCallTileGroup(prefs, func() { card.ToolCall(nil, head).Key("read") })
					break
				}
			}
		}
	case "tool-call-states":
		return func(s *State) {
			prefs := &s.toolCall.iconSettings
			// The directory tile shows the waiting, allowed and denied cards together.
			c := ui.Current()
			nameWidth := ui.NewMemo(toolCallStatesNameWidth)
			renderToolCallTileGroup(prefs, func() {
				for _, row := range toolCallStateGroups[1].rows {
					o := card.ToolCallOptions{
						StyleFunc: prefs.readCardStyle, NameWidthFunc: nameWidth.Get,
						NameFunc: browserLabel(row.tool), Icon: row.icon(), IconColorFunc: prefs.iconColor(row.category),
						BusyIconAccentFunc: prefs.readBusyAccent, Summary: row.summary, StatusFunc: browserLabel(row.status),
						CompactStatusFunc: func() string { return toolCallCompactStatus(c.Locale(), row.status) },
					}
					applyToolCallOutcome(&o, row.outcome)
					card.ToolCall(nil, o)
				}
			})
		}
	case "tool-call-groups":
		return func(s *State) {
			prefs := &s.toolCall.iconSettings
			o := toolReceipt(func() card.ToolCallOptions {
				head, failure := groupHeader(groupRecording[1:len(groupRecording)-1], true, prefs)
				if failure != "" {
					head.Summary += " · " + failure
				}
				return head
			})
			o.NameFunc = browserLabel("callGroupName")
			o.StyleFunc = prefs.readCardStyle
			card.ToolCall(nil, o)
		}
	case "tool-call-effects":
		return func(s *State) {
			prefs := &s.toolCall.iconSettings
			renderToolCallTileGroup(prefs, func() {
				card.ToolCall(nil, card.ToolCallOptions{StyleFunc: prefs.readCardStyle, NameFunc: browserLabel("callCommand"), Icon: icons.Terminal(), IconColorFunc: prefs.iconColor("command"), BusyIconAccentFunc: prefs.readBusyAccent,
					SummaryFunc: browserLabel("callEffectOutline"), StatusFunc: browserLabel("callEffectIdle"), HideStatusText: true}).Key("outline")
			})
		}
	case "tool-call-icon-colors":
		return func(s *State) {
			prefs := &s.toolCall.iconSettings

			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
				ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					prefs.ensureInit()
					for _, tone := range card.ToolIconTones() {
						ui.Box().Style(style.Width(10), style.Height(10), style.Radius(theme.RadiusPill), style.Background(func() style.Color {
							if prefs.globalEnabled.Get() {
								if col := card.ToolIconTint(tone, prefs.effectiveTint()); col.A != 0 {
									return col
								}
							}
							return style.Palette.TextMuted
						})).AccessHidden(true)
					}
				})
				renderToolCallTileGroup(prefs, func() {
					card.ToolCall(nil, card.ToolCallOptions{StyleFunc: prefs.readCardStyle, NameFunc: browserLabel("callHeadEditName"), Icon: icons.FilePenLine(),
						IconColorFunc: prefs.iconColor("edit"), Summary: "ui/card/tool_call.go", StatusFunc: browserLabel("callDone"), Succeeded: true}).Key("edit")
				})
			})
		}
	case "tool-call-story":
		return func(s *State) {
			prefs := &s.toolCall.iconSettings

			nameWidth := ui.NewMemo(s.toolCall.story.nameWidth.measure)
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
					card.ToolCall(nil, card.ToolCallOptions{
						StyleFunc:      prefs.readCardStyle,
						NameWidthFunc:  nameWidth.Get,
						NameFunc:       browserLabel("callHeadApproachName"),
						Icon:           icons.Sparkles(),
						IconColorFunc:  prefs.iconColor("think"),
						Summary:        "Refining chart variant taxonomy",
						StatusFunc:     browserLabel("callHeadApproachStatus"),
						HideStatusText: true,
					}).Key("story-prev-think")
					card.ToolCall(nil, card.ToolCallOptions{
						StyleFunc:     prefs.readCardStyle,
						NameWidthFunc: nameWidth.Get,
						NameFunc:      browserLabel("callHeadEditName"),
						Icon:          icons.FilePenLine(),
						IconColorFunc: prefs.iconColor("edit"),
						Summary:       "pie_chart.go  +6 \u22128",
						StatusFunc:    browserLabel("callDone"),
						Elapsed:       "0.1 s",
						Succeeded:     true,
					}).Key("story-prev-edit")
				})
			})
		}
	case "tool-call-question-story":
		return func(s *State) {
			prefs := &s.toolCall.iconSettings

			nameWidth := ui.NewMemo(s.toolCall.questionStory.measureNameWidth)
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(5)).Children(func() {
				card.ToolCall(nil, card.ToolCallOptions{
					StyleFunc:      prefs.readCardStyle,
					NameWidthFunc:  nameWidth.Get,
					NameFunc:       browserLabel("callHeadAskName"),
					Icon:           icons.MessageCircle(),
					IconColorFunc:  prefs.iconColor("interaction"),
					SummaryFunc:    browserLabel("callQuestionStoryBlockingTopic"),
					StatusFunc:     browserLabel("callAskOriginal"),
					Succeeded:      true,
					HideStatusText: true,
				}).Key("qstory-prev-ask")
				card.ToolCall(nil, card.ToolCallOptions{
					StyleFunc:      prefs.readCardStyle,
					NameWidthFunc:  nameWidth.Get,
					NameFunc:       browserLabel("callAskReceiptName"),
					Icon:           icons.CornerDownRight(),
					IconColorFunc:  prefs.iconColor("interaction"),
					SummaryFunc:    browserLabel("callQuestionStoryQueueOpt1"),
					StatusFunc:     browserLabel("callAskTurnReceipt", map[string]any{"asked": 1, "answered": 2}),
					Succeeded:      true,
					HideStatusText: true,
				}).Key("qstory-prev-receipt")
			})
		}
	case "spinner-arc":
		return func(s *State) {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Gap(24)).Children(func() {
				for _, size := range []spinner.Size{spinner.Small, spinner.Medium, spinner.Large} {
					spinner.Spinner(spinner.Options{Size: size, Color: style.Palette.Text}).Key(size)
				}
			})
		}
	case "ai-todo-popover":
		return func(s *State) {
			c := ui.Current()
			ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Gap(12)).Children(func() {
				ui.Text(browserLabel("aiTodoPlanLabel")).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) }), style.TextColor(style.Palette.TextMuted))
				options := s.AITodoPreview.options(ui.Untrack(c.Locale))
				options.ItemsFunc = func() []checklist.TodoItem { return s.AITodoPreview.items(c.Locale()) }
				checklist.TodoPopover(&s.AITodoPreview.popup, options)
			})
		}
	case "task-monitor":
		return func(s *State) {
			c := ui.Current()
			ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Gap(10)).Children(func() {
				ui.Text(browserLabel("taskMonitorBarLabel")).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) }), style.TextColor(style.Palette.TextMuted))
				options := s.TaskMonitorPreview.options(ui.Untrack(c.Locale))
				options.TasksFunc = func() []taskmonitor.Task { return s.TaskMonitorPreview.snapshots(c.Locale()) }
				taskmonitor.Popover(&s.TaskMonitorPreview.popover, options)
			})
		}
	case "task-checklist":
		return func(s *State) {
			c := ui.Current()
			checklist.TaskChecklist(checklist.TaskChecklistOptions{TitleFunc: browserLabel("checklistPreviewTitle"), ItemsFunc: func() []checklist.TaskChecklistItem {
				return []checklist.TaskChecklistItem{
					{ID: "first", Title: galleryText(c.Locale(), "checklistTaskcopy"), State: status.StatusDone},
					{ID: "second", Title: galleryText(c.Locale(), "checklistTaskspacing"), State: status.StatusPending},
				}
			}})
		}
	case "status-indicator":
		return func(s *State) {
			status.StatusIndicator(status.StatusIndicatorOptions{State: status.StatusDone, LabelFunc: browserLabel("indicatorPreview")})
		}
	case "foundation":
		return func(s *State) {
			ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
				tok := theme.TokensOf()
				ui.Text(browserLabel("foundationOverviewPreviewTitle")).Style(style.FontSize(22), style.FixedLineHeight(26), style.FontWeight(600))
				ui.Row().Style(style.Gap(8)).Children(func() {
					for i := range 4 {
						ui.Box().Style(style.Width(38), style.Height(26), style.Radius(func() float32 { return tok.Get().Radius.Panel }), style.Background(func() style.Color {
							t := tok.Get()
							return [...]style.Color{t.Text.Primary, t.Text.Secondary, t.Brand.Primary, t.Action.Primary}[i]
						}))
					}
				})
				ui.Text(browserLabel("foundationOverviewPreviewScale")).Style(style.FontSize(12), style.FixedLineHeight(18), style.TextColor(func() style.Color { return tok.Get().Text.Tertiary }))
			})
		}
	case "foundation-color-system":
		return func(s *State) {
			ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
				tok := theme.TokensOf()
				ui.Text("Tokens · WCAG AA").Style(style.FontSize(14), style.FixedLineHeight(20), style.FontWeight(600), style.TextColor(func() style.Color { return tok.Get().Text.Primary }))
				ui.Row().Style(style.Gap(6)).Children(func() {
					for i := range 5 {
						ui.Box().Style(style.Width(28), style.Height(22), style.Radius(func() float32 { return tok.Get().Radius.Small }), style.Background(func() style.Color {
							t := tok.Get()
							return [...]style.Color{t.Brand.Primary, t.Status.Success.Fill, t.Status.Warning.Fill, t.Status.Danger.Fill, t.Status.Info.Fill}[i]
						}))
					}
				})
				ui.Text("Light · Dark · OLED").Style(style.Font(func() string { return tok.Get().Typography.MonoFont }), style.FontSize(11), style.FixedLineHeight(16), style.TextColor(func() style.Color { return tok.Get().Text.Tertiary }))
			})
		}
	case "foundation-scales":
		return func(s *State) {
			ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
				tok := theme.TokensOf()
				scaleLine := func() string {
					tok := tok.Get()
					return fmt.Sprintf("%g / %g / %g / %g / %g / %g",
						tok.Typography.Display, tok.Typography.Title, tok.Typography.Heading, tok.Typography.ReadingSize, tok.Typography.Body, tok.Typography.Caption)
				}
				heightsLine := fmt.Sprintf("%g / %g / %g DIP",
					theme.ControlHeightSmall, theme.ControlHeightMedium, theme.ControlHeightLarge)
				ui.Text(scaleLine).Style(style.Font(func() string { return tok.Get().Typography.MonoFont }), style.FontSize(13), style.FixedLineHeight(18), style.FontWeight(600), style.TextColor(func() style.Color { return tok.Get().Text.Primary }))
				ui.Row().Style(style.Gap(6), style.Align(style.End)).Children(func() {
					for _, h := range []float32{14, 20, 26, 32} {
						ui.Box().Style(style.Width(28), style.Height(h), style.Radius(func() float32 { return tok.Get().Radius.Small }), style.Background(func() style.Color { return tok.Get().Surface.Inset }), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(func() style.Color { return tok.Get().Border.Base }))
					}
				})
				ui.Text(heightsLine).Style(style.Font(func() string { return tok.Get().Typography.MonoFont }), style.FontSize(11), style.FixedLineHeight(16), style.TextColor(func() style.Color { return tok.Get().Text.Tertiary }))
			})
		}
	case "foundation-governance":
		return func(s *State) {
			ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
				tok := theme.TokensOf()
				ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					ui.Box().Style(style.Width(44), style.Height(24), style.Radius(func() float32 { return tok.Get().Radius.Control }), style.Background(func() style.Color { return tok.Get().Action.Primary }))
					ui.Box().Style(style.Width(44), style.Height(24), style.Radius(func() float32 { return tok.Get().Radius.Control }), style.Background(func() style.Color { return tok.Get().Surface.Inset }), style.BorderWidth(theme.BorderWidthStrong), style.BorderColor(func() style.Color { return tok.Get().Focus.Ring }))
					ui.Box().Style(style.Width(44), style.Height(24), style.Radius(func() float32 { return tok.Get().Radius.Control }), style.Background(func() style.Color { return tok.Get().Status.Danger.Surface }), style.BorderWidth(theme.BorderWidthStrong), style.BorderColor(func() style.Color { return tok.Get().Focus.InvalidRing }))
				})
				ui.Text("States · Recipes · Ratchet").Style(style.Font(func() string { return tok.Get().Typography.MonoFont }), style.FontSize(11), style.FixedLineHeight(16), style.TextColor(func() style.Color { return tok.Get().Text.Tertiary }))
			})
		}
	case "table-of-contents":
		return (*State).contentsCard
	case messageAttachmentsID:
		return renderAttachmentCard
	case "notification-center":
		return func(s *State) { s.NotificationCenter[1].renderHeader(nil) }
	case "message-turn-rail":
		return func(s *State) { renderMessageRailCard(&s.cardExamples.turn, false) }
	case "message-chapter-rail":
		return func(s *State) { renderMessageRailCard(&s.cardExamples.chapter, true) }
	case "progress-ring":
		return renderProgressRingCard
	case scrollProgressID:
		return func(s *State) { renderScrollProgressShowcase(&s.ScrollProgress.Preview, true) }
	case statusBarID:
		return func(s *State) { renderStatusBarPreviewCard(&s.StatusBars.Preview) }
	case machineViewID:
		return func(s *State) { renderMachineViewPreviewCard(&s.MachineViews.Preview) }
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
