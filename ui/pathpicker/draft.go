package pathpicker

import (
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

// OpenDialog opens the attached browse dialog (for PathInput or managed dialog
// usage) and focuses the omnibar on mount.
func (s *State) OpenDialog() {
	if s == nil || s.closed {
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

func (s *State) ensureDialogDraft(currentValue string, style pathcore.Style) *State {
	if s.dialogDraft == nil {
		s.dialogDraft = &State{}
	}
	d := s.dialogDraft
	if !s.dialogSeeded {
		s.dialogSeeded = true
		d.retire()
		d.dir.Reset()
		d.entries = nil
		d.ranked = nil
		d.rowKeys = nil
		d.rowIndex = nil
		d.rankedVer = 0
		d.cache.Reset()
		d.inlineMode = false
		d.style = style
		d.showHidden = s.showHidden

		d.relativeBaseDir = ""

		startDir := s.currentDir
		draftInput := ""
		if strings.TrimSpace(currentValue) != "" {
			parts := pathcore.SplitInput(currentValue, s.currentDir, style)
			if parts.Dir != "" {
				startDir = parts.Dir
			}
			if parts.HasTrailingSep || parts.Query == "" {
				draftInput = pathcore.WithTrailingSep(startDir, style)
			} else {
				draftInput = parts.FullTarget
			}
		} else if startDir != "" {
			draftInput = pathcore.WithTrailingSep(startDir, style)
		}

		d.currentDir = startDir
		d.inputText = draftInput
		d.lastInputText = draftInput
		d.activeRowPath = ""
		d.activeRowManual = false

		// Reuse ready directory snapshot immediately when it matches the dialog's
		// starting directory so opening the dialog never flickers.
		if d.dir.SeedFrom(s.dir, startDir, style, d.showHidden) {
			d.useEntries(s.entries, s.cache.Index())
		} else {
			d.setEntries(nil, style)
		}
	}
	return d
}
