package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

// ConfigureHost binds asynchronous UI callbacks to the owning window once.
func (s *State) ConfigureHost(update func(func())) {
	if s.closed || s.update != nil {
		return
	}
	s.update = update
}

// publish checks closure on the owning UI thread after the queued boundary.
func (s *State) publish(fn func()) {
	s.publishOrDiscard(fn, nil)
}

// publishOrDiscard runs fn on the owning UI thread when the gallery is still open,
// or runs discard on the owning UI thread when the gallery closed first.
// When no host updater is bound, it returns without invoking either callback.
func (s *State) publishOrDiscard(fn func(), discard func()) {
	if s.update == nil {
		return
	}
	s.update(func() {
		if s.closed {
			if discard != nil {
				discard()
			}
			return
		}
		fn()
	})
}

func releaseSelection(sel HostFileSelection) {
	releaseSelectionWith(sel, nil, func(bmp *ui.Bitmap) { bmp.ReleasePixels() })
}

func releaseRejectedThumbnails(candidates []dropzone.Candidate, accepted []dropzone.Item) {
	releaseSelectionWith(HostFileSelection{Candidates: candidates}, accepted, func(bmp *ui.Bitmap) { bmp.ReleasePixels() })
}

func releaseSelectionWith(sel HostFileSelection, accepted []dropzone.Item, release func(*ui.Bitmap)) {
	if len(sel.Candidates) == 0 {
		return
	}
	var keepFirst *ui.Bitmap
	var keep map[*ui.Bitmap]struct{}
	for _, item := range accepted {
		bmp := item.Thumbnail
		if bmp == nil {
			continue
		}
		if keepFirst == nil {
			keepFirst = bmp
			continue
		}
		if bmp == keepFirst {
			continue
		}
		if keep == nil {
			keep = make(map[*ui.Bitmap]struct{}, len(accepted))
			keep[keepFirst] = struct{}{}
		}
		keep[bmp] = struct{}{}
	}
	var first *ui.Bitmap
	var seen map[*ui.Bitmap]struct{}
	for _, candidate := range sel.Candidates {
		bmp := candidate.Thumbnail
		if bmp == nil || bmp == keepFirst {
			continue
		}
		if keep != nil {
			if _, kept := keep[bmp]; kept {
				continue
			}
		}
		if first == nil {
			first = bmp
			release(bmp)
			continue
		}
		if bmp == first {
			continue
		}
		if seen == nil {
			seen = make(map[*ui.Bitmap]struct{}, len(sel.Candidates))
			seen[first] = struct{}{}
		}
		if _, dup := seen[bmp]; dup {
			continue
		}
		seen[bmp] = struct{}{}
		release(bmp)
	}
}

func (s *State) closeImageViewers() {
	s.ImageViewers.close()
	s.MessageImages.close()
}

// Close permanently disposes this gallery's constructed consumers.
func (s *State) Close() {
	if s.closed {
		return
	}
	s.closed = true
	if s.storyVisible != nil {
		s.storyVisible.Set(false)
	}
	if s.Browser.Palette.Open != nil && s.Browser.Palette.Open.Peek() {
		s.Browser.Palette.Open.Set(false)
	}
	if s.Browser.componentsMenu != nil && s.Browser.componentsMenu.Peek() {
		s.Browser.componentsMenu.Set(false)
	}
	s.Browser.AppearanceDrawerOpen = false
	if s.window != nil {
		s.window.drawer.Set(false)
	}
	s.NoticeFamily.Stack.DismissAll()
	s.WorkingBars.close()
	s.LineCharts.stop()
	s.Calendars = calendarFamily{}
	s.DateReels = dateReelFamily{}
	s.closeImageViewers()
	s.closeMessageImageResources()
	s.Dropzones.close()
	s.Composers.close()
	s.closeComposerAuxiliaryStates()
	s.ModelSelectors.close()
	s.QuotaPools.close()
	s.PathPickers.close()
	s.Recorders.stopMicrophones()
	s.Switches.close()
	s.NavWorkbench.close()
	s.NavSettings.close()
	s.closeButtonAndNavigationStates()
	s.closeHoverAndOverlayStates()
	s.closeShortcutStates()
	closeToolCallDemo(&s.toolCall)
	if s.toolCallModule != nil {
		closeToolCallDemo(s.toolCallModule)
		s.toolCallModule = nil
	}
	s.ContextWindows.Module = nil
	clear(s.Selects.Modules[:])
	clear(s.Sliders.Modules[:])
	clear(s.Tabs.Modules[:])
	clear(s.Menus.Modules[:])
	clear(s.Layouts.ModuleSplits[:])
	s.closeDocumentAndMarkdownStates()
	s.Browser.Documents = nil
	s.Browser.ModuleDocuments = nil
	if s.Browser.forAIDoc != nil && s.Browser.forAIDoc.agentGuideReader != nil {
		s.Browser.forAIDoc.agentGuideReader.Reset()
	}
	s.Browser.forAIDoc = nil
	if s.Browser.homeCodeEditor != nil {
		s.Browser.homeCodeEditor.close()
		s.Browser.homeCodeEditor = nil
	}
	s.Browser.paletteQuery = ""
	s.Browser.paletteScope = ""
	s.Browser.detailBody = ui.Element{}
	s.Browser.detailRetained = false
	s.Browser.detailRetainedCode = ""
	s.Browser.Expanded = nil
	s.Browser.SearchExpanded = nil
	s.Browser.deferredCode = nil
	s.Browser.paletteItems = nil
	s.settingsPrimitives.previewApp = nil
	s.moduleSettingsPrimitives.previewApp = nil
	s.appearanceSettings = appearance.SettingsState{}
	s.moduleAppearanceSettings = appearance.SettingsState{}
	s.drawerAppearanceSettings = appearance.SettingsState{}
	s.RadioCards.Forms[6].ThemePicker = appearance.ThemePickerState{}
	s.RadioCards.Modules[6].ThemePicker = appearance.ThemePickerState{}
	s.RadioCards.Previews[6].ThemePicker = appearance.ThemePickerState{}
	s.designFoundation.close()
	clear(s.messageNavs[:])
	clear(s.moduleMessageNavs[:])
	s.tableOfContents = nil
	s.moduleTableOfContents = nil
	clear(s.taskCards[:])
	clear(s.moduleTaskCards[:])
	clear(s.Approvals[:])
	s.TreeTables.close()
	s.Timers = timerFamily{}
	s.CodeEditors.close()
	s.MarkdownEditors.close()
	for i := range s.ThreadInfoGits {
		s.ThreadInfoGits[i].State.Reset()
	}
	for i := range s.ThreadInfoArtifacts {
		s.ThreadInfoArtifacts[i].State.Reset()
	}
	for i := range s.ThreadInfoFiles {
		s.ThreadInfoFiles[i].close()
	}
	for i := range s.ThreadInfoCollaborations {
		s.ThreadInfoCollaborations[i].close()
	}
	s.SearchResults.close()
	s.Scroll = nil
	s.Browser.Images = nil
	s.Browser.History = nil
	s.Browser.navNodes = nil
	s.Browser.VisitedCatalogCards = nil
	s.Browser.InteractedCatalogCards = nil
	s.Browser.CatalogCardHandles = nil
	s.Browser.CatalogRowHeights = nil
	s.Browser.CatalogMountedRows = nil
	s.Browser.catalogPlan = catalogLayoutPlan{}
	s.Browser.catalogPlanKey = catalogPlanCacheKey{}
	s.Browser.catalogTileScratch = nil
	s.Browser.CatalogTitleOverflow = nil
	s.Browser.CatalogFilterReady = false
	s.Browser.CatalogFilter = catalogProjection{}
	s.Browser.unscopedFilter = nil
	s.Browser.catalogFilterLocale = ""
}

func (s *State) closeHoverAndOverlayStates() {
	for i := range s.HoverCards.Forms {
		s.HoverCards.Forms[i].Scope.Dismiss()
		s.HoverCards.Modules[i].Scope.Dismiss()
		s.HoverCards.Previews[i].Scope.Dismiss()
	}
	s.HelpTips.BasicForm.HoverScope.Dismiss()
	s.HelpTips.BasicModule.HoverScope.Dismiss()
	s.HelpTips.BasicPreview.HoverScope.Dismiss()
	s.HelpTips.SectionsForm.HoverScope.Dismiss()
	s.HelpTips.SectionsModule.HoverScope.Dismiss()
	s.HelpTips.SectionsPreview.HoverScope.Dismiss()
	for _, d := range []*sessionHoverCardsDemo{
		&s.SessionHoverCards.Form,
		&s.SessionHoverCards.Module,
		&s.SessionHoverCards.Preview,
	} {
		d.Scope.Dismiss()
		d.FieldOrder.Cancel()
	}
	for i := range s.FloatingPanels.Forms {
		for _, d := range []*floatingPanelDemo{
			&s.FloatingPanels.Forms[i],
			&s.FloatingPanels.Modules[i],
			&s.FloatingPanels.Previews[i],
		} {
			d.stopSuggestion()
			d.RenameState.Dismiss()
			d.NoteState.Dismiss()
			d.FormState.Dismiss()
		}
	}
	for _, d := range []*commandPaletteDemo{
		&s.CommandPalettes.Form,
		&s.CommandPalettes.Module,
		&s.CommandPalettes.Preview,
	} {
		if d.Palette.Open != nil && d.Palette.Open.Peek() {
			d.Palette.Open.Set(false)
		}
	}
	for _, d := range []*todoDemo{&s.AITodo, &s.AITodoModule, &s.AITodoPreview} {
		d.popup.Dismiss()
		d.target.Dismiss()
		d.monitor.Dismiss()
	}
	for _, d := range []*taskMonitorDemo{&s.TaskMonitor, &s.TaskMonitorModule, &s.TaskMonitorPreview} {
		if d.tasks != nil {
			d.popover.Dismiss()
			d.panel.Dismiss()
		}
	}
	for _, d := range []*colorPickerDemo{&s.ColorPickers.Form, &s.ColorPickers.Module, &s.ColorPickers.Preview} {
		if d.Color != nil {
			d.State.Dismiss()
		}
	}
	for _, d := range []*iconPickerExample{&s.IconPickers.Form, &s.IconPickers.Module, &s.IconPickers.Preview} {
		if d.Value != nil {
			d.State.Dismiss()
		}
	}
	for i := range s.Toolbars.Forms {
		for _, d := range []*toolbarDemo{&s.Toolbars.Forms[i], &s.Toolbars.Modules[i], &s.Toolbars.Previews[i]} {
			if d.Bar != nil {
				d.Bar.Dismiss()
			}
		}
	}
	for i := range s.Filters.Forms {
		if s.Filters.Forms[i].Revision != nil {
			s.Filters.Forms[i].Editor.Dismiss()
		}
		if s.Filters.Modules[i].Revision != nil {
			s.Filters.Modules[i].Editor.Dismiss()
		}
		if s.Filters.Previews[i].Revision != nil {
			s.Filters.Previews[i].Editor.Dismiss()
		}
	}
	for _, arr := range []*[6]*inlineEditDemo{&s.InlineEdits.Forms, &s.InlineEdits.Modules, &s.InlineEdits.Previews} {
		for i, d := range arr {
			if d != nil {
				d.Edit.Stop()
				if d.Pending != nil {
					d.Pending.Set(nil)
				}
				arr[i] = nil
			}
		}
	}
	for i := range s.ReorderLists.Forms {
		if s.ReorderLists.Forms[i].Ready {
			s.ReorderLists.Forms[i].State.Cancel()
		}
		if s.ReorderLists.Modules[i].Ready {
			s.ReorderLists.Modules[i].State.Cancel()
		}
		if s.ReorderLists.Previews[i].Ready {
			s.ReorderLists.Previews[i].State.Cancel()
		}
	}
}

func (s *State) closeButtonAndNavigationStates() {
	for _, group := range []map[string]*buttonExample{
		s.ButtonFamily.Examples,
		s.ButtonFamily.Modules,
		s.ButtonFamily.Previews,
	} {
		for _, d := range group {
			if d != nil {
				d.resetUndo()
			}
		}
		clear(group)
	}
	for _, d := range []*projectNavigationForm{
		s.projectNavigation.detail,
		s.projectNavigation.module,
		s.projectNavigation.preview,
	} {
		if d == nil {
			continue
		}
		for _, st := range d.Archives {
			st.Reset()
		}
		for _, m := range d.RowMenus {
			m.Dismiss()
		}
	}
	s.projectNavigation = projectNavigationExamples{}
}

func (s *State) closeComposerAuxiliaryStates() {
	for _, d := range []*composerOrchestrationDemo{
		&s.Composers.OrchestrationForm,
		&s.Composers.OrchestrationModule,
		&s.Composers.OrchestrationPreview,
	} {
		d.Reorder.Cancel()
	}
	for _, d := range []*composerUtilityRailDemo{
		&s.Composers.UtilityRailForm,
		&s.Composers.UtilityRailModule,
		&s.Composers.UtilityRailPreview,
	} {
		d.Reorder.Cancel()
	}
	for _, d := range []*composerConversationDemo{
		&s.Composers.ConversationForm,
		&s.Composers.ConversationModule,
		&s.Composers.ConversationPreview,
	} {
		d.tray.Reorder.Cancel()
		if d.settingsOpen != nil && d.settingsOpen.Peek() {
			d.settingsOpen.Set(false)
		}
	}
}

func (s *State) closeMessageImageResources() {
	for _, d := range []*messageImagesDemo{&s.MessageImages.Form, &s.MessageImages.Module} {
		if d.Window == "" {
			continue
		}
		d.ReplyReader.Reset()
		if d.Messages == nil {
			continue
		}
		msgs := d.Messages.Peek()
		if msgs == nil {
			continue
		}
		for _, m := range *msgs {
			if m == nil || m.Images == nil {
				continue
			}
			imgs := m.Images.Peek()
			if imgs == nil {
				continue
			}
			for _, im := range *imgs {
				if im != nil {
					im.Trigger.Release()
				}
			}
		}
	}
}

func (s *State) closeDocumentAndMarkdownStates() {
	for _, d := range s.Browser.Documents {
		if d != nil && d.agentGuideReader != nil {
			d.agentGuideReader.Reset()
		}
	}
	for _, d := range s.Browser.ModuleDocuments {
		if d != nil && d.agentGuideReader != nil {
			d.agentGuideReader.Reset()
		}
	}
	for _, d := range []*contentsDemo{s.tableOfContents, s.moduleTableOfContents} {
		if d != nil {
			d.reader.Reset()
			d.nav.Reset()
		}
	}
	for _, arr := range []*[18]*markdownReaderDemo{
		&s.MarkdownReaders.Forms,
		&s.MarkdownReaders.Modules,
		&s.MarkdownReaders.Previews,
	} {
		for i, d := range arr {
			if d == nil {
				continue
			}
			d.Reader.Reset()
			for j := range d.TableReaders {
				d.TableReaders[j].Reset()
			}
			for j := range d.Messages {
				d.Messages[j].Reset()
			}
			for j := range d.ThreadReplies {
				d.ThreadReplies[j].Reset()
			}
			d.ThreadRail.Reset()
			arr[i] = nil
		}
	}
}

func resetSessionRowState(r *sessionRowState) {
	if r == nil {
		return
	}
	if r.reader != nil {
		r.reader.Reset()
		r.reader = nil
	}
	r.blocks = nil
	r.open = nil
}

func closeToolCallFileDrawer(f *toolCallFileDrawer) {
	if f == nil {
		return
	}
	if f.open != nil && f.open.Peek() {
		f.open.Set(false)
	}
	*f = toolCallFileDrawer{}
}

func closeToolCallDemo(d *toolCallDemo) {
	if d == nil {
		return
	}
	for _, r := range d.replay {
		resetSessionRowState(r)
	}
	for i := range d.history {
		resetSessionRowState(&d.history[i])
	}
	resetSessionRowState(&d.initial.reader)
	for _, ev := range d.events {
		if ev != nil {
			resetSessionRowState(&ev.reader)
			if ev.result != nil {
				resetSessionRowState(&ev.result.reader)
			}
		}
	}
	resetSessionRowState(&d.commandOutput.row)
	resetSessionRowState(&d.commandApproval.request)
	resetSessionRowState(&d.commandApproval.execution)
	for _, att := range d.secretRequest.attempts {
		if att != nil {
			resetSessionRowState(&att.execution)
		}
	}
	resetSessionRowState(&d.summary.row)
	for _, r := range d.group.rows {
		resetSessionRowState(r)
	}
	for _, r := range d.group.files.rows {
		resetSessionRowState(r)
	}
	for _, r := range d.story.rows {
		resetSessionRowState(r)
	}
	for _, g := range d.groups {
		g.Dismiss()
	}
	d.group.group.Dismiss()
	d.group.files.group.Dismiss()
	for _, g := range d.story.groups {
		g.Dismiss()
	}
	d.questionStory.prepGroup.Dismiss()
	d.questionStory.verifyGroup.Dismiss()
	d.questionStory.finishGroup.Dismiss()
	d.questionStory.turn2Group.Dismiss()
	d.iconSettings.previewGroup.Dismiss()
	closeToolCallFileDrawer(&d.fileDrawer)
	closeToolCallFileDrawer(&d.group.fileDrawer)
	closeToolCallFileDrawer(&d.story.fileDrawer)
	closeToolCallFileDrawer(&d.iconSettings.fileDrawer)
	storyElapsed := d.story.elapsed
	qStoryElapsed := d.questionStory.elapsed
	*d = toolCallDemo{}
	d.story.elapsed = storyElapsed
	d.questionStory.elapsed = qStoryElapsed
}

func (s *State) closeShortcutStates() {
	for i := range s.Shortcuts.Forms {
		for _, d := range []*shortcutDemo{
			&s.Shortcuts.Forms[i],
			&s.Shortcuts.Modules[i],
			&s.Shortcuts.Previews[i],
		} {
			if !d.initialized {
				continue
			}
			d.PrimaryState.Reset()
			for j := range d.Rows {
				d.Rows[j].State.Reset()
			}
		}
	}
	for _, slot := range []**keybindingsDemo{
		&s.Keybindings.Form,
		&s.Keybindings.Module,
		&s.Keybindings.Preview,
	} {
		if d := *slot; d != nil {
			d.Panel.Reset()
			*slot = nil
		}
	}
}
