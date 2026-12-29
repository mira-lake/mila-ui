package pathpicker

import (
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

func (s *State) invalidateCreate(closeRow bool) {
	s.create.Invalidate(closeRow)
	s.createInputText = ""
	s.createProblem = pathcore.NameOK
	if closeRow {
		s.cache.InvalidateCreateValidation()
	}
}

// BeginCreateFolder opens the inline folder-creation row inside the active
// directory, invalidating any earlier in-flight creation request.
func (s *State) BeginCreateFolder(initialName string) {
	if s == nil || s.closed {
		return
	}
	s.createGen++
	s.create.BeginDraft(initialName, s.style)
	s.createProblem = pathcore.NameOK

	s.changed()
}

// CancelCreateFolder closes the inline folder-creation row and invalidates any
// in-flight creation request without committing.
func (s *State) CancelCreateFolder() {
	if s == nil || s.closed {
		return
	}
	s.invalidateCreate(true)
	s.changed()
}

func creationName(name string, style pathcore.Style) string {
	return pathcore.CreationName(name, style)
}

func (s *State) submitCreate(parentDir, name, targetDir string, style pathcore.Style, create func(CreateRequest)) {
	s.createProblem = pathcore.NameOK
	s.createInputText = s.inputText
	reqID := requestSeq.Add(1)
	plan := s.create.BeginRequest(reqID, parentDir, name, targetDir, style)
	if create != nil {
		create(CreateRequest{Inline: s.inlineMode,
			RequestID:  reqID,
			ParentPath: plan.ParentPath,
			Name:       plan.Name,
			FullPath:   plan.FullPath,
		})
	}
}

// ApplyCreateResult delivers a host folder creation response to State. Call it
// only on the original UI thread (for example inside Window.Update after a
// background goroutine completes I/O).
//
// Responses whose RequestID does not match the active creation token, or that
// no longer match the active directory, are ignored. On success, the inline
// draft closes. Creating a missing current directory marks that directory ready
// and clears row selection. Creating a child folder inside an already loaded
// parent listing merges the created entry into that listing: when the input
// text still matches the text captured at submission (or no request was
// pending), State requests selecting the new entry and clears any filter query
// in standalone browser or dialog mode; when the input text differs, the
// current input, filter, and selection are preserved and only the created entry
// is merged.
func (s *State) ApplyCreateResult(res CreateResult) bool {
	if s == nil || s.closed {
		return false
	}
	if s.dialogDraft != nil && s.dialogOpen {
		if (res.RequestID != 0 && res.RequestID == s.dialogDraft.create.ActiveReq) ||
			(res.RequestID == 0 && (s.dialogDraft.create.Open || s.dialogDraft.create.Pending)) {
			return s.dialogDraft.applyCreateResult(res, s)
		}
	}

	return s.applyCreateResult(res, nil)
}

func (s *State) applyCreateResult(res CreateResult, owner *State) bool {
	wasPending := s.create.Pending
	createInput := s.createInputText
	var entryName, entryPath string
	if res.Entry != nil {
		entryName = res.Entry.Name
		entryPath = res.Entry.Path
	}
	outcome := s.create.ApplyResult(pathcore.CreateResultInput{
		RequestID:    res.RequestID,
		ParentPath:   res.ParentPath,
		CreatedPath:  res.CreatedPath,
		EntryName:    entryName,
		EntryPath:    entryPath,
		ErrorMessage: res.ErrorMessage,
	}, &s.dir, s.currentDir, s.style)

	if outcome.Kind == pathcore.CreateIgnored {
		return false
	}
	s.createInputText = ""
	s.createProblem = pathcore.NameOK
	defer s.changed()
	if outcome.Kind == pathcore.CreateError {
		return true
	}
	// A successful creation also resolves a missing-directory result in the
	// bound field, even if the user later cancels the browse dialog.
	if owner != nil && owner.dir.Status == pathcore.LoadNotFound && pathcore.EqualPath(owner.dir.LoadedDir, outcome.CreatedPath, outcome.Style) {
		owner.markCreatedDirectory(outcome.CreatedPath, outcome.Style)
		owner.changed()
	}
	switch outcome.Kind {
	case pathcore.CreateBecameCurrentDir:
		s.markCreatedDirectory(outcome.CreatedPath, outcome.Style)
		s.activeRowPath = ""
		s.activeRowKey = ""
		s.activeListing = nil
		s.activeRowManual = false
		if !s.inlineMode {
			unchanged := !wasPending || s.inputText == createInput
			splitBase := s.currentDir
			if strings.TrimSpace(s.inputText) != "" && !pathcore.IsAbsolute(s.inputText, outcome.Style) && s.relativeBaseDir != "" {
				splitBase = s.relativeBaseDir
			}
			parts := pathcore.SplitInput(s.inputText, splitBase, outcome.Style)
			if unchanged && parts.Query == "" {
				next := pathcore.WithTrailingSep(outcome.CreatedPath, outcome.Style)
				s.relativeBaseDir = relativeBaseFor(next, outcome.Style)
				s.inputText = next
				s.lastInputText = next
				s.setCaretToEnd(next)
			}
		}
		return true
	case pathcore.CreateInsertInLoadedDir:
		var entry Entry
		if res.Entry != nil {
			entry = *res.Entry
		} else {
			entry = Entry{Name: outcome.EntryName, Path: outcome.CreatedPath, IsDir: true}
		}
		if entry.Name == "" {
			entry.Name = outcome.EntryName
		}
		if entry.Path == "" {
			entry.Path = outcome.CreatedPath
		} else {
			entry.Path = pathcore.Normalize(entry.Path, outcome.Style)
		}
		entry.IsDir = true

		editedWhilePending := wasPending && s.inputText != createInput
		if !editedWhilePending {
			if entry.Hidden || pathcore.IsHiddenName(entry.Name) {
				s.createdHiddenPath = entry.Path
			}
			s.activeRowPath = entry.Path
			s.activeRowKey = ""
			s.activeListing = nil
			s.activeRowManual = true
			s.scrollToActive = true
			// Clear any filter query that pointed at the newly created directory name.
			if !s.inlineMode && s.currentDir != "" {
				next := pathcore.WithTrailingSep(s.currentDir, outcome.Style)
				s.relativeBaseDir = relativeBaseFor(next, outcome.Style)
				s.inputText = next
				s.lastInputText = next
				s.setCaretToEnd(next)
			}
		}
		// A first read has no listing to merge into. Let the field request
		// a fresh one instead of accepting a snapshot from before creation.
		if owner != nil && !owner.dir.RetainedListing && owner.dir.InFlightCovers(outcome.ParentPath, outcome.Style, false) {
			owner.invalidateLoad()
			owner.changed()
		}
		if owner != nil && (owner.dir.Status == pathcore.LoadReady || owner.dir.RetainedListing) && pathcore.EqualPath(owner.dir.LoadedDir, outcome.ParentPath, outcome.Style) {
			owner.mergeCreatedEntry(entry, outcome.Style)
			owner.changed()
		}
		if !s.closed {
			s.mergeCreatedEntry(entry, outcome.Style)
		}
		return true
	default:
		return true
	}
}

// Retire any read started before creation so it cannot restore a stale error.
func (s *State) markCreatedDirectory(path string, style pathcore.Style) {
	s.refreshLoader = nil
	s.stopRead()
	s.dir.MarkCreatedDir(path, s.showHidden)
	s.setEntries(nil, style)
}

// A creation changes the listing even if the user later cancels the selection.
// Preserve unrelated rows and supersede any refresh that predates the change.
func (s *State) mergeCreatedEntry(entry Entry, style pathcore.Style) {
	var refresh func(LoadRequest)
	var includeHidden bool
	if s.dir.RetainedListing {
		// The pending read may have captured the parent before creation.
		refresh = s.refreshLoader
		includeHidden = s.dir.RequestedIncludeHidden || s.showHidden
		s.invalidateLoad()
		s.dir.Status = pathcore.LoadReady
	}
	s.finishPreload(style)
	updated := make([]Entry, len(s.entries), len(s.entries)+1)
	copy(updated, s.entries)
	if idx := pathcore.FindEqualPathIndex(len(updated), func(i int) string { return updated[i].Path }, entry.Path, style); idx >= 0 {
		updated[idx] = entry
	} else {
		updated = append(updated, entry)
	}
	s.setEntries(updated, style)

	if refresh != nil {
		// Refresh siblings from a newer read while the merged listing is visible.
		s.startDirectoryRequest(s.dir.LoadedDir, style, includeHidden, true, true, refresh)
	}
}
