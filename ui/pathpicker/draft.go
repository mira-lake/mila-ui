package pathpicker

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

// OpenDialog opens the attached browse dialog (for PathInput or managed dialog
// usage) and focuses the omnibar on mount. It ignores calls on a nil or closed
// State or while a folder creation request is pending.
func (s *State) OpenDialog() {
	if s == nil || !s.canActivate() {
		return
	}
	defer s.changed()
	s.dialogGen++
	s.dialogOpen = true

	s.dialogSeeded = false
	if s.dialogDraft != nil {
		s.dialogDraft.retire()
		s.dialogDraft = nil
	}
	s.popupOpen = false

	s.helpOpen = false
}

// CloseDialog closes the attached browse dialog and invalidates transient creation drafts.
func (s *State) CloseDialog() {
	if s == nil || s.closed {
		return
	}
	defer s.changed()
	s.dialogGen++
	s.dialogOpen = false

	s.dialogSeeded = false
	s.helpOpen = false
	s.invalidateCreate(true)
	if s.dialogDraft != nil {
		s.dialogDraft.retire()
		s.dialogDraft = nil
	}
}

func (s *State) ensureDialogDraft(parts pathcore.InputParts, style pathcore.Style, preloaded bool) *State {
	if s.dialogDraft == nil {
		s.dialogDraft = &State{}
	}
	d := s.dialogDraft
	if !s.dialogSeeded {
		s.dialogSeeded = true
		d.retire()
		d.dir.Reset()
		d.entries = nil
		d.listing = nil
		d.rankedVer = 0
		d.cache.Reset()
		d.inlineMode = false
		d.style = style
		d.showHidden = s.showHidden

		startDir := parts.Dir
		if startDir == "" {
			startDir = s.currentDir
		}
		draftInput := parts.FullTarget
		if parts.HasTrailingSep || parts.Query == "" {
			draftInput = pathcore.WithTrailingSep(startDir, style)
		}

		d.currentDir = startDir
		d.relativeBaseDir = relativeBaseFor(draftInput, style)
		d.inputText = draftInput
		d.lastInputText = draftInput
		d.activeRowPath = ""
		d.activeRowKey = ""
		d.activeListing = nil
		d.activeRowManual = false

		// Reuse ready directory snapshot immediately when it matches the dialog's
		// starting directory so opening the dialog never flickers.
		d.seedDirectory(startDir, style, s.snapshot())
		// Without a loader the draft cannot rediscover a known failure.
		if preloaded && s.dir.Status != pathcore.LoadReady && pathcore.EqualPath(s.dir.LoadedDir, startDir, style) {
			d.dir = s.dir
			d.dir.InvalidateLoad()
		}
	}
	return d
}
