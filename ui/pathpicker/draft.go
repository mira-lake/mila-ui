package pathpicker

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

// OpenDialog opens the attached browse dialog (for PathInput or managed dialog
// usage) and focuses the omnibar on mount.
func (s *State) OpenDialog() {
	if s == nil {
		return
	}
	s.dialogOpen = true
	s.dialogAutoFocus = true
	s.dialogSeeded = false
	s.popupOpen = false
	s.popupWasOpen = false
	s.helpOpen = false
	s.keyboardHelpOpen = false
}

// CloseDialog closes the attached browse dialog and invalidates transient creation drafts.
func (s *State) CloseDialog() {
	if s == nil {
		return
	}
	s.dialogOpen = false
	s.dialogWasOpen = false
	s.dialogSeeded = false
	s.helpOpen = false
	s.keyboardHelpOpen = false
	s.invalidateCreate(true)
	if s.dialogDraft != nil {
		s.dialogDraft.Close()
	}
}

func (s *State) ensureDialogDraft(currentValue string, style pathcore.Style) *State {
	if s.dialogDraft == nil {
		s.dialogDraft = &State{parent: s}
	}
	d := s.dialogDraft
	if !s.dialogSeeded {
		s.dialogSeeded = true
		d.Close()
		d.parent = s
		d.inlineMode = false
		d.style = style
		d.showHidden = s.showHidden
		d.dialogAutoFocus = true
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
		d.listScroll = ui.ScrollState{Handle: d.listScroll.Handle}

		// Reuse ready directory snapshot immediately when it matches the dialog's
		// starting directory so opening the dialog never flickers.
		if startDir != "" && s.status == LoadReady && pathcore.EqualPath(s.loadedDir, startDir, style) &&
			(!d.showHidden || s.loadedIncludeHidden) {
			d.loadedDir = s.loadedDir
			d.loadedIncludeHidden = s.loadedIncludeHidden
			d.requestedDir = s.loadedDir
			d.requestedIncludeHidden = s.loadedIncludeHidden
			d.status = LoadReady
			d.errorMessage = ""
			d.useEntries(s.entrySnapshot)
		} else {
			d.loadedDir = ""
			d.loadedIncludeHidden = false
			d.requestedDir = ""
			d.requestedIncludeHidden = false
			d.status = LoadIdle
			d.errorMessage = ""
			d.setEntries(nil, style)
		}
	}
	return d
}

// The attached dialog browses its own state and writes to the form on confirm.
func (s *State) renderBrowseDialog(c *ui.Context, anchor ui.Element, value string, o InputOptions, style pathcore.Style, confirm func(ConfirmEvent)) {
	if !s.dialogOpen {
		if s.dialogSeeded {
			s.dialogSeeded = false
			s.dialogDraft.Close()
		}
		return
	}
	if overlay.WatchAnchor(c, anchor, &s.dialogOpen, s.dismissTransient) == nil {
		return
	}
	draft := s.ensureDialogDraft(value, style)
	opts := DialogOptions{Options: o.Options}
	if o.DialogTitle != "" {
		opts.Title = o.DialogTitle
	}
	opts.OnCancel = func() {
		s.dialogSeeded = false
		draft.Close()
		if o.OnCancel != nil {
			o.OnCancel()
		}
	}
	opts.OnConfirm = func(ev ConfirmEvent) {
		s.dialogSeeded = false
		draft.Close()
		s.showHidden = draft.showHidden
		if ev.IsDir {
			s.currentDir = ev.Path
		} else if parent, ok := pathcore.Parent(ev.Path, style); ok {
			s.currentDir = parent
		}
		s.popupOpen = false
		s.popupWasOpen = false
		s.popupDismissed = true
		s.dismissedText = ev.Path
		confirm(ev)
	}
	c.Key("browse-dialog")
	PathPickerDialog(c, &s.dialogOpen, draft, opts)
}
