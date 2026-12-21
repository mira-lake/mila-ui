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
	s.NoticeFamily.Stack.DismissAll()
	s.WorkingBars.close()
	s.LineCharts.stop()
	s.Calendars = calendarFamily{}
	s.DateReels = dateReelFamily{}
	s.closeImageViewers()
	s.Dropzones.close()
	s.Composers.close()
	s.ModelSelectors.close()
	s.QuotaPools.close()
	s.PathPickers.close()
	s.Recorders.stopMicrophones()
	s.Switches.close()
	s.NavWorkbench.close()
	s.NavSettings.close()
	if s.workbench != nil {
		s.workbench.Close()
		s.workbench = nil
	}
	s.closeHoverAndOverlayStates()
	s.closeShortcutStates()
	s.toolCallModule = nil
	s.ContextWindows.Module = nil
	clear(s.Selects.Modules[:])
	clear(s.Sliders.Modules[:])
	clear(s.Tabs.Modules[:])
	clear(s.Menus.Modules[:])
	clear(s.Layouts.ModuleSplits[:])
	s.Browser.Documents = nil
	s.Browser.ModuleDocuments = nil
	s.Browser.detailBody = ui.Element{}
	s.Browser.detailRetained = false
	s.Browser.detailRetainedPage = 0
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
	s.Browser.Images = nil
	s.Browser.History = nil
	s.Browser.navNodes = nil
	s.Browser.VisitedCatalogCards = nil
	s.Browser.InteractedCatalogCards = nil
	s.Browser.CatalogCardHandles = nil
	s.Browser.CatalogRowHeights = nil
	s.Browser.CatalogMountedRows = nil
	s.Browser.catalogPlan = catalogLayoutPlan{}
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
}

func (s *State) closeShortcutStates() {
	for i := range s.Shortcuts.Forms {
		for _, d := range []*shortcutDemo{
			&s.Shortcuts.Forms[i],
			&s.Shortcuts.Modules[i],
			&s.Shortcuts.Previews[i],
		} {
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
