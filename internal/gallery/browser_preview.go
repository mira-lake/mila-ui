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

//go:embed preview-assets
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
	if !e.Legacy && (e.Doc == "docs/components/input.md" || e.Doc == "docs/components/textarea.md") {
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
		for _, sub := range catalogSearch.byGroupSubsections[group] {
			s.renderHiddenCatalogSubsection(c, sub)
		}
	})
}

func (s *State) renderHiddenCatalogSubsection(c *ui.Context, sub catalogSubsection) {
	if !s.hasRetainedCatalogPreview(sub.entries) {
		return
	}
	c.Key(sub.key)
	ui.Column(c).Hidden(true).Children(func() {
		c.Key("cards")
		ui.Row(c).Children(func() { s.renderExcludedCatalogPreviews(c, sub.entries, nil) })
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

// Only small primitives run in directory cards. Complex consumers are rendered
// once as explicit static excerpts; their original body runs on selection only.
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

func (s *State) browserPreview(c *ui.Context, e CatalogEntry) {
	b := &s.Browser
	if !e.LivePreview {
		if b.Images == nil || b.ImageDark != s.Dark {
			b.Images = make(map[int]ui.ImageSource)
			b.ImageDark = s.Dark
		}
		src := b.Images[e.Index]
		if src == nil {
			mode := "light"
			if s.Dark {
				mode = "dark"
			}
			data, err := browserPreviewFiles.ReadFile(fmt.Sprintf("preview-assets/%s-%02d.png", mode, e.Index))
			if err == nil {
				src, err = ui.DecodeImage(data)
				if err == nil {
					b.Images[e.Index] = src
				}
			}
		}
		if src != nil {
			ui.Image(c, src).FillWidth().Height(152)
		} else {
			ui.Text(c, galleryText(c.Locale(), "previewOpenExample")).FontSize(14).TextColor(c.Theme().TextMuted)
		}
		return
	}
	if index := dividerIndex(e.ID); index >= 0 {
		renderDivider(c, index, s.Dividers.demo(index, true, false), true)
		return
	}
	if e.ID == composerShellID {
		renderComposer(c, &s.Composers.Preview, true)
		return
	}
	if e.ID == composerCompletionID {
		renderComposerCompletion(c, &s.Composers.CompletionPreview, true)
		return
	}
	if e.ID == composerAttachmentsID {
		renderComposerAttachments(c, &s.Composers.AttachmentsPreview, true, nil)
		return
	}
	if e.ID == composerToolbarID {
		s.renderComposerToolbar(c, &s.Composers.ToolbarPreview, true)
		return
	}
	if e.ID == composerSettingsID {
		renderComposerSettings(c, &s.Composers.SettingsPreview, true)
		return
	}
	if e.ID == composerOrchestrationID {
		renderComposerOrchestration(c, &s.Composers.OrchestrationPreview, true)
		return
	}
	if e.ID == composerUtilityRailID {
		renderComposerUtilityRail(c, &s.Composers.UtilityRailPreview, true)
		return
	}
	if e.ID == composerConversationID {
		c.Key("conversation-card")
		stage := ui.Column(c).FillWidth().MinWidth(0)
		s.renderComposerConversation(c, &s.Composers.ConversationPreview, stage, 0, true)
		return
	}
	if e.ID == modelSelectorSessionID {
		renderModelSelectorSession(c, &s.ModelSelectors.SessionPreview, true)
		return
	}
	if e.ID == modelSelectorBasicID {
		renderBasicReasoningBar(c, &s.ModelSelectors.BasicPreview, true)
		return
	}
	if e.ID == modelSelectorCodexID {
		renderCodexUltraBar(c, &s.ModelSelectors.CodexPreview, true)
		return
	}
	if e.ID == quotaPoolBadgeID {
		renderQuotaPoolIndicatorShowcase(c, &s.QuotaPools.BadgeModule, quotapool.VariantCornerBadge, true)
		return
	}
	if e.ID == quotaPoolSubmergedID {
		renderQuotaPoolIndicatorShowcase(c, &s.QuotaPools.SubmergedModule, quotapool.VariantSubmergedLogo, true)
		return
	}
	if e.ID == quotaPoolRailID {
		renderQuotaPoolRailDemo(c, &s.QuotaPools.RailPreview, true)
		return
	}
	if e.ID == quotaPoolWorkbenchID {
		renderQuotaPoolWorkbench(c, &s.QuotaPools.WorkbenchPreview, 320, 196, true)
		return
	}
	if e.ID == "env-editor" {
		renderEnvEditor(c, &s.EnvEditors.Preview)
		return
	}
	for index, id := range editableTextIDs {
		if e.ID == id {
			renderEditableText(c, index, &s.EditablePreviews[index])
			return
		}
	}
	if index := skeletonIndex(e.ID); index >= 0 {
		renderSkeleton(c, index, &skeletonDemo{}, true)
		return
	}
	if index := treeTableIndex(e.ID); index >= 0 {
		renderTreeTable(c, index, s.TreeTables.demo(index, true, false), true)
		return
	}
	if e.ID == "table-value-bars" {
		renderValueBarTable(c, s.Tables.valueBarsDemo(true, false), true)
		return
	}
	if e.ID == "table-columns" {
		renderTable(c, s.Tables.columnsDemo(true, false), true)
		return
	}
	if e.ID == "table-sortable" {
		renderTable(c, s.Tables.demo(true), true)
		return
	}
	if e.ID == "selection-toolbar" {
		renderSelectionToolbarPreview(c, s.SelectionToolbars.demo(0, true, false))
		return
	}
	if index := sidebarIndex(e.ID); index >= 0 {
		if index == projectNavigationFormIndex {
			projectNavigationExample(&s.projectNavigation.preview).render(c, true)
			return
		}
		renderSidebarForm(c, index, &s.sidebarExamples().Previews[index], true)
		return
	}
	if index := stepperIndex(e.ID); index >= 0 {
		renderStepper(c, index, &s.Steppers.Previews[index])
		return
	}
	if index := tabsIndex(e.ID); index >= 0 {
		renderTabs(c, index, &s.Tabs.Previews[index], true)
		return
	}
	if index := breadcrumbIndex(e.ID); index >= 0 {
		renderBreadcrumb(c, index, &s.Breadcrumbs.Previews[index])
		return
	}
	if e.ID == pageTransitionID {
		renderPageTransition(c, &s.PageTransitions.Previews[0], true)
		return
	}
	if e.ID == textMotionID {
		renderTextMotionPreview(c, &s.TextMotions.Previews[0])
		return
	}
	if index := floatingPanelIndex(e.ID); index >= 0 {
		renderFloatingPanel(c, index, &s.FloatingPanels.Previews[index], true, s.Appearance)
		return
	}
	if index := segmentedIndex(e.ID); index >= 0 {
		renderSegmented(c, index, &s.Segmented.Previews[index])
		return
	}
	if index := checkboxCardIndex(e.ID); index >= 0 {
		renderCheckboxCards(c, index, &s.CheckboxCards.Previews[index])
		return
	}
	if index := toggleGroupIndex(e.ID); index >= 0 {
		renderToggleGroup(c, index, &s.ToggleGroup.Previews[index])
		return
	}
	if index := radioCardIndex(e.ID); index >= 0 {
		s.renderRadioCards(c, index, &s.RadioCards.Previews[index], false)
		return
	}
	if index := tagIndex(e.ID); index >= 0 {
		renderTag(c, index, &s.Tags.Previews[index], true)
		return
	}
	if index := descriptionsIndex(e.ID); index >= 0 {
		renderDescriptions(c, index)
		return
	}
	if e.ID == "command-palette" {
		renderCommandPalette(c, &s.CommandPalettes.Preview, true)
		return
	}
	if index := metadataIndex(e.ID); index >= 0 {
		renderMetadata(c, index, &s.Metadata.Previews[index])
		return
	}
	if e.ID == compactDescriptionsID {
		renderCompactDescriptions(c, &s.CompactDescriptions.Preview)
		return
	}
	if index := drawerIndex(e.ID); index >= 0 {
		renderDrawer(c, index, &s.Drawers.Previews[index])
		return
	}
	if index := dialogIndex(e.ID); index >= 0 {
		renderDialog(c, index, &s.Dialogs.Previews[index], true)
		return
	}
	if index := spoilerIndex(e.ID); index >= 0 {
		renderSpoiler(c, index, &s.Spoilers.Previews[index], true)
		return
	}
	if index := dropzoneIndex(e.ID); index >= 0 {
		s.renderDropzone(c, dropzoneExample(&s.Dropzones.Previews, index, true, c.Locale()))
		return
	}
	if index := recorderIndex(e.ID); index >= 0 {
		renderRecorder(c, recorderExample(&s.Recorders.Previews, index))
		return
	}
	if index := expandableTextIndex(e.ID); index >= 0 {
		renderExpandableText(c, index)
		return
	}
	if e.ID == "taskcard-sent" || e.ID == "taskcard-received" {
		side := taskcard.Sent
		if e.ID == "taskcard-received" {
			side = taskcard.Received
		}
		root := ui.Column(c).FillWidth().MinWidth(0).Disabled(true).DimDisabled(false)
		host := ui.Local(root, "taskcard-preview", func() dispatchHost { return newDispatchHost(c.Locale(), side) })
		r := &host.Records[0]
		root.Children(func() {
			taskcard.Card(c, &r.Reading[side], taskcard.Options{Attempt: r.Envelope, Observation: r.Fact, Side: side, Labels: taskLabels(c.Locale()), ReduceMotion: true})
		})
		return
	}
	if index := speechBubbleIndex(e.ID); index >= 0 {
		renderSpeechBubble(c, index, true)
		return
	}
	if index := pieChartIndex(e.ID); index >= 0 {
		renderPieChart(c, index, &s.PieCharts.Previews[index], true)
		return
	}
	if index := barChartIndex(e.ID); index >= 0 {
		renderBarChart(c, index, &s.BarCharts.Previews[index], true)
		return
	}
	if index := areaChartIndex(e.ID); index >= 0 {
		renderAreaChart(c, index, &s.AreaCharts.Previews[index], true)
		return
	}
	if index := lineChartIndex(e.ID); index >= 0 {
		renderLineChart(c, index, &s.LineCharts.Previews[index], true)
		return
	}
	if index := sparklineIndex(e.ID); index >= 0 {
		renderSparklinePreview(c, index, &s.Sparklines.Previews[index])
		return
	}
	if index := workingIndex(e.ID); index >= 0 {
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
		return
	}
	if e.ID == workingStateID {
		renderWorkingDefinitions(c)
		return
	}
	if e.ID == contextWindowID {
		renderContextWindow(c, &s.ContextWindows.Preview)
		return
	}
	if e.ID == sessionStatusID {
		renderSessionStatus(c, &s.SessionStatuses.Preview)
		return
	}
	if e.ID == sendButtonID {
		renderSendButtonPreview(c)
		return
	}
	if e.ID == "tag-input-suggestions" {
		renderTagInputMode(c, &s.TagInputs.SuggestionsPreview, true)
		return
	}
	if e.ID == "tag-input" {
		renderTagInput(c, &s.TagInputs.Preview)
		return
	}
	if e.ID == "icon-picker" {
		s.IconPickers.Preview.render(c, s.Appearance)
		return
	}
	if e.ID == colorPickerID {
		renderColorPickerPreview(c, &s.ColorPickers.Preview, s.Appearance)
		return
	}
	if index := hoverCardIndex(e.ID); index >= 0 {
		renderHoverCardPreview(c, index, &s.HoverCards.Previews[index], s.Appearance)
		return
	}
	if index := toolbarIndex(e.ID); index >= 0 {
		renderToolbarPreview(c, index, &s.Toolbars.Previews[index], s.Appearance)
		return
	}
	if index := imageViewerIndex(e.ID); index >= 0 {
		renderImageViewerPreview(c, index, &s.ImageViewers.Previews[index], s.Appearance)
		return
	}
	if e.ID == contextPercentID {
		renderContextPercent(c, &s.ContextPercents.Preview, "percent-preview")
		return
	}
	if index := expandableCardIndex(e.ID); index >= 0 {
		renderExpandableCard(c, index, &s.ExpandableCards.Previews[index])
		return
	}
	if index := usageMeterIndex(e.ID); index >= 0 {
		renderUsageMeter(c, index, &s.UsageMeters.Previews[index])
		return
	}
	if index := calendarIndex(e.ID); index >= 0 {
		renderCalendarForm(c, index, &s.Calendars.Previews[index])
		return
	}
	if index := listIndex(e.ID); index >= 0 {
		renderInformationList(c, index, &s.Lists.Previews[index], true)
		return
	}
	if index := reorderListIndex(e.ID); index >= 0 {
		renderReorderableList(c, index, &s.ReorderLists.Previews[index], true)
		return
	}
	if index := inlineReadoutIndex(e.ID); index >= 0 {
		renderInlineReadout(c, index, &s.InlineReadouts.Previews[index], true, s.Mode == "catalog")
		return
	}
	if index := dateReelIndex(e.ID); index >= 0 {
		renderDateReelForm(c, index, &s.DateReels.Previews[index], true)
		return
	}
	if index := timerIndex(e.ID); index >= 0 {
		renderTimer(c, index, &s.Timers.Previews[index], true, s.Mode == "catalog")
		return
	}
	if index := gaugeIndex(e.ID); index >= 0 {
		renderGauge(c, index, &s.Gauges.Previews[index])
		return
	}
	if index := notificationIndex(e.ID); index >= 0 {
		s.renderNotification(c, index)
		return
	}
	if index := markdownReaderIndex(e.ID); index >= 0 {
		renderMarkdownReader(c, index, s.MarkdownReaders.form(index, true), s.Mode == "catalog")
		return
	}
	if index := inlineEditIndex(e.ID); index >= 0 {
		renderInlineEdit(c, s.InlineEdits.owner(index, true, false, c.Locale()), true)
		return
	}
	if index := annotationIndex(e.ID); index >= 0 {
		renderAnnotation(c, s.Annotations.owner(index, true, false, c.Locale()), true)
		return
	}
	if index := textDiffIndex(e.ID); index >= 0 {
		renderTextDiff(c, s.TextDiffs.owner(index, true, false, c.Locale()), true)
		return
	}
	if index := diffViewerIndex(e.ID); index >= 0 {
		renderDiffViewer(c, index, s.DiffViewers.form(index, true))
		return
	}
	if index := codeEditorIndex(e.ID); index >= 0 {
		renderCodeEditor(c, index, s.CodeEditors.form(index, true))
		return
	}
	if index := codeBlockIndex(e.ID); index >= 0 {
		renderCodeBlock(c, index, s.CodeBlocks.form(index, true))
		return
	}
	if index := fileTreeIndex(e.ID); index >= 0 {
		renderFileTree(c, index, s.FileTrees.form(index, true))
		return
	}
	if index := badgeIndex(e.ID); index >= 0 {
		renderBadge(c, index, &s.Badges.Previews[index], true)
		return
	}
	if index := linkIndex(e.ID); index >= 0 {
		renderLink(c, index, &s.Links.Previews[index])
		return
	}
	if e.ID == holdMenuID {
		renderHoldMenu(c, &s.HoldMenus.Preview)
		return
	}
	if e.ID == descriptiveMenuID {
		renderDescriptiveMenu(c, &s.DescriptiveMenus.Preview)
		return
	}
	if index := menuIndex(e.ID); index >= 0 {
		renderMenu(c, index, &s.Menus.Previews[index])
		return
	}
	for index, id := range identityMenuIDs {
		if e.ID == id {
			renderIdentityMenu(c, index, &s.IdentityMenus.Previews[index])
			return
		}
	}
	if index := sliderIndex(e.ID); index >= 0 {
		renderSlider(c, index, &s.Sliders.Previews[index])
		return
	}
	if index := selectIndex(e.ID); index >= 0 {
		renderSelect(c, index, &s.Selects.Previews[index])
		return
	}
	if index := switchIndex(e.ID); index >= 0 {
		renderSwitch(c, index, &s.Switches.Previews[index], true)
		return
	}
	if index := checkboxIndex(e.ID); index >= 0 {
		s.checkboxPreview(c, index)
		return
	}
	if index := shortcutIndex(e.ID); index >= 0 {
		renderShortcutExample(c, index, s.Shortcuts.owner(index, true, false), true)
		return
	}
	if e.ID == keybindingsSettingsID {
		renderKeybindingsPreview(c, s.Keybindings.owner(true, false))
		return
	}
	prefs := &s.toolCall.iconSettings
	switch e.ID {
	case "tool-call":
		for _, entry := range menuSession {
			if entry.Item.Type == "CommandExecution" {
				head := entry.header(c.Locale())
				head.Style = prefs.selectedCardStyle()
				head.IconColor = entry.iconColor(c.Theme(), prefs)
				renderToolCallTileGroup(c, prefs, func() { card.ToolCall(c.Key("read"), nil, head) })
				break
			}
		}
		return
	case "tool-call-states":
		// The directory tile shows the waiting, allowed and denied cards together.
		nameWidth := toolCallStatesNameWidth(c)
		renderToolCallTileGroup(c, prefs, func() {
			for _, row := range toolCallStateGroups[1].rows {
				row.card(c.Key(row.outcome), nameWidth, prefs)
			}
		})
		return
	case "tool-call-groups":
		o, failureText := groupHeader(c, groupRecording[1:len(groupRecording)-1], true, prefs)
		o.Style = prefs.selectedCardStyle()
		if failureText != "" {
			o.Summary += " · " + failureText
		}
		card.ToolCall(c, nil, o)
		return
	case "tool-call-effects":
		renderToolCallTileGroup(c, prefs, func() {
			card.ToolCall(c.Key("outline"), nil, card.ToolCallOptions{Style: prefs.selectedCardStyle(), Name: galleryText(c.Locale(), "callCommand"), Icon: icons.Terminal(), IconColor: prefs.colorForCategory(c.Theme(), "command"), BusyIconAccent: prefs.busyIconAccentEnabled(),
				Summary: galleryText(c.Locale(), "callEffectOutline"), Status: galleryText(c.Locale(), "callEffectIdle"), HideStatusText: true})
		})
		return
	case "tool-call-icon-colors":
		t := c.Theme()
		ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				for _, tone := range card.ToolIconTones() {
					col := prefs.colorForKind(t, tone)
					if col.A == 0 {
						col = t.TextMuted
					}
					ui.Box(c).Size(10, 10).Radius(5).Background(col).AccessHidden(true)
				}
			})
			renderToolCallTileGroup(c, prefs, func() {
				card.ToolCall(c.Key("edit"), nil, card.ToolCallOptions{Style: prefs.selectedCardStyle(), Name: galleryText(c.Locale(), "callHeadEditName"), Icon: icons.FilePenLine(),
					IconColor: prefs.colorForCategory(t, "edit"), Summary: "ui/card/tool_call.go", Status: galleryText(c.Locale(), "callDone"), Succeeded: true})
			})
		})
		return
	case "tool-call-story":
		t := c.Theme()
		locale := c.Locale()
		cardStyle := prefs.selectedCardStyle()
		nameWidth := s.toolCall.story.nameWidth.measure(c)
		bubbleBg := t.Surface
		bubbleEdge := t.Text.Alpha(.08)
		if !t.Dark {
			bubbleBg = t.Background.Mix(ui.RGB(255, 255, 255), .7)
		}
		ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Justify(ui.End).Children(func() {
				ui.Row(c).MaxWidthPercent(88).Padding(5, 10).Radius(theme.RadiusPanel, theme.RadiusPanel, theme.RadiusMicro, theme.RadiusPanel).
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
					IconColor:      prefs.colorForCategory(t, "think"),
					Summary:        "Refining chart variant taxonomy",
					Status:         galleryText(locale, "callHeadApproachStatus"),
					HideStatusText: true,
				})
				card.ToolCall(c.Key("story-prev-edit"), nil, card.ToolCallOptions{
					Style:     cardStyle,
					NameWidth: nameWidth,
					Name:      galleryText(locale, "callHeadEditName"),
					Icon:      icons.FilePenLine(),
					IconColor: prefs.colorForCategory(t, "edit"),
					Summary:   "pie_chart.go  +6 \u22128",
					Status:    galleryText(locale, "callDone"),
					Elapsed:   "0.1 s",
					Succeeded: true,
				})
			})
		})
		return
	case "tool-call-question-story":
		t := c.Theme()
		locale := c.Locale()
		cardStyle := prefs.selectedCardStyle()
		nameWidth := s.toolCall.questionStory.measureNameWidth(c)
		ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
			card.ToolCall(c.Key("qstory-prev-ask"), nil, card.ToolCallOptions{
				Style:          cardStyle,
				NameWidth:      nameWidth,
				Name:           galleryText(locale, "callHeadAskName"),
				Icon:           icons.MessageCircle(),
				IconColor:      prefs.colorForCategory(t, "interaction"),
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
				IconColor:      prefs.colorForCategory(t, "interaction"),
				Summary:        galleryText(locale, "callQuestionStoryQueueOpt1"),
				Status:         galleryText(locale, "callAskTurnReceipt", map[string]any{"asked": 1, "answered": 2}),
				Succeeded:      true,
				HideStatusText: true,
			})
		})
		return
	}
	if e.ID == "spinner-arc" {
		ui.Row(c).FillWidth().Center().Gap(24).Children(func() {
			for _, size := range []spinner.Size{spinner.Small, spinner.Medium, spinner.Large} {
				c.Key(size)
				spinner.Spinner(c, spinner.Options{Size: size, Color: c.Theme().Text})
			}
		})
		return
	}
	if e.ID == "ai-todo-popover" {
		ui.Column(c).FillWidth().Center().Gap(12).Children(func() {
			ui.Text(c, galleryText(c.Locale(), "aiTodoPlanLabel")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
			checklist.TodoPopover(c, &s.AITodoPreview.popup, s.AITodoPreview.options(c.Locale()))
		})
		return
	}
	if e.ID == "task-monitor" {
		ui.Column(c).FillWidth().Center().Gap(10).Children(func() {
			ui.Text(c, galleryText(c.Locale(), "taskMonitorBarLabel")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
			taskmonitor.Popover(c, &s.TaskMonitorPreview.popover, s.TaskMonitorPreview.options(c.Locale(), s.Appearance))
		})
		return
	}
	if e.ID == "task-checklist" {
		checklist.TaskChecklist(c, checklist.TaskChecklistOptions{Title: galleryText(c.Locale(), "checklistPreviewTitle"), Items: []checklist.TaskChecklistItem{
			{ID: "first", Title: galleryText(c.Locale(), "checklistTaskcopy"), State: status.StatusDone},
			{ID: "second", Title: galleryText(c.Locale(), "checklistTaskspacing"), State: status.StatusPending},
		}})
		return
	}
	if e.ID == "status-indicator" {
		status.StatusIndicator(c, status.StatusIndicatorOptions{State: status.StatusDone, Label: galleryText(c.Locale(), "indicatorPreview")})
		return
	}
	if !e.Legacy && (e.Doc == "docs/components/input.md" || e.Doc == "docs/components/textarea.md") {
		s.inputPreview(c, e)
		return
	}
	if !e.Legacy && e.NavigationModule == "按钮" {
		s.buttonFamilyPreview(c, e.ID)
		return
	}
	ui.Column(c).FillWidth().Gap(4).Children(func() {
		switch e.Index {
		case 0:
			p := theme.PaletteFor(c.Theme())
			ui.Text(c, galleryText(c.Locale(), "foundationOverviewPreviewTitle")).FontSize(22).FixedLineHeight(26).FontWeight(600)
			ui.Row(c).Gap(8).Children(func() {
				for _, color := range []ui.Color{c.Theme().Text, p.Secondary, p.Brand, c.Theme().Accent} {
					ui.Box(c).Size(38, 26).Radius(6).Background(color)
				}
			})
			ui.Text(c, galleryText(c.Locale(), "foundationOverviewPreviewScale")).FontSize(12).FixedLineHeight(18).TextColor(c.Theme().TextMuted)
		case 775:
			tok := theme.TokensFor(c.Theme())
			ui.Text(c, "Tokens · WCAG AA").FontSize(14).FixedLineHeight(20).FontWeight(600).TextColor(tok.Text.Primary)
			ui.Row(c).Gap(6).Children(func() {
				for _, col := range []ui.Color{tok.Brand.Primary, tok.Status.Success.Fill, tok.Status.Warning.Fill, tok.Status.Danger.Fill, tok.Status.Info.Fill} {
					ui.Box(c).Size(28, 22).Radius(theme.RadiusSmall).Background(col)
				}
			})
			ui.Text(c, "Light · Dark · OLED").Font("monospace").FontSize(11).FixedLineHeight(16).TextColor(tok.Text.Tertiary)
		case 776:
			tok := theme.TokensFor(c.Theme())
			ui.Text(c, "32 / 28 / 20 / 16 / 14 / 12").Font("monospace").FontSize(13).FixedLineHeight(18).FontWeight(600).TextColor(tok.Text.Primary)
			ui.Row(c).Gap(6).AlignItems(ui.End).Children(func() {
				for _, h := range []float32{14, 20, 26, 32} {
					ui.Box(c).Size(28, h).Radius(theme.RadiusSmall).Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Base)
				}
			})
			ui.Text(c, "28 / 36 / 44 DIP").Font("monospace").FontSize(11).FixedLineHeight(16).TextColor(tok.Text.Tertiary)
		case 777:
			tok := theme.TokensFor(c.Theme())
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(44, 24).Radius(theme.RadiusControl).Background(tok.Action.Primary)
				ui.Box(c).Size(44, 24).Radius(theme.RadiusControl).Background(tok.Surface.Inset).Border(theme.BorderWidthStrong, tok.Focus.Ring)
				ui.Box(c).Size(44, 24).Radius(theme.RadiusControl).Background(tok.Status.Danger.Surface).Border(theme.BorderWidthStrong, tok.Focus.InvalidRing)
			})
			ui.Text(c, "States · Recipes · Ratchet").Font("monospace").FontSize(11).FixedLineHeight(16).TextColor(tok.Text.Tertiary)
		}
	})
}
