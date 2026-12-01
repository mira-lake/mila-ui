package pathpicker

import (
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

func (s *State) invalidateCreate(closeRow bool) {
	s.activeCreateReq = 0
	s.createParentDir = ""
	s.createTargetDir = ""
	s.createPending = false
	if closeRow {
		s.createValidation = nameValidation{}
		s.creatingOpen = false
		s.createDraft = ""
		s.createError = ""
		s.createCompEnter = noEnter
	}
}

// BeginCreateFolder opens the inline folder-creation row inside the active
// directory, invalidating any earlier in-flight creation request.
func (s *State) BeginCreateFolder(initialName string) {
	if s == nil {
		return
	}
	s.invalidateCreate(false)
	s.creatingOpen = true
	s.createDraft = creationName(initialName, s.style)
	s.createError = ""
	s.createAutoFocus = true
}

// CancelCreateFolder closes the inline folder-creation row and invalidates any
// in-flight creation request without committing.
func (s *State) CancelCreateFolder() {
	if s == nil {
		return
	}
	s.invalidateCreate(true)
}

func creationName(name string, style pathcore.Style) string {
	if style == pathcore.StyleWindows {
		return strings.TrimSpace(name)
	}
	return name
}

func (s *State) submitCreate(parentDir, name, targetDir string, style pathcore.Style, create func(CreateRequest)) {
	var fullPath string
	if targetDir != "" {
		fullPath = pathcore.Normalize(targetDir, style)
		s.createTargetDir = fullPath
	} else {
		name = creationName(name, style)
		fullPath = pathcore.Join(parentDir, name, style)
		s.createTargetDir = ""
	}
	reqID := requestSeq.Add(1)
	s.activeCreateReq = reqID
	s.createParentDir = pathcore.Normalize(parentDir, style)
	s.createPending = true
	s.createError = ""
	if create != nil {
		create(CreateRequest{
			RequestID:  reqID,
			ParentPath: parentDir,
			Name:       name,
			FullPath:   fullPath,
		})
	}
}

// ApplyCreateResult delivers a host folder creation response to State. Call it
// only on the original UI thread (for example inside Window.Update after a
// background goroutine completes I/O).
//
// Responses whose RequestID does not match the active creation token, or whose
// parent directory no longer matches the active directory, are ignored. On
// success, the inline draft closes and the new folder becomes immediately
// visible and highlighted.
func (s *State) ApplyCreateResult(res CreateResult) bool {
	if s == nil {
		return false
	}
	if s.dialogDraft != nil && s.dialogOpen {
		if (res.RequestID != 0 && res.RequestID == s.dialogDraft.activeCreateReq) ||
			(res.RequestID == 0 && (s.dialogDraft.creatingOpen || s.dialogDraft.createPending)) {
			return s.dialogDraft.ApplyCreateResult(res)
		}
	}

	style := pathcore.ResolveStyle(s.style, res.CreatedPath, res.ParentPath, s.currentDir)
	createdPath := pathcore.Normalize(res.CreatedPath, style)
	parentPath := pathcore.Normalize(res.ParentPath, style)
	if parentPath == "" && createdPath != "" {
		parentPath, _ = pathcore.Parent(createdPath, style)
	}

	if res.RequestID != 0 {
		if s.activeCreateReq == 0 || res.RequestID != s.activeCreateReq {
			return false
		}
		if s.createParentDir != "" && parentPath != "" && !pathcore.EqualPath(parentPath, s.createParentDir, style) {
			return false
		}
		matchesCurrent := s.currentDir == "" ||
			pathcore.EqualPath(s.currentDir, s.createParentDir, style) ||
			(s.createTargetDir != "" && pathcore.EqualPath(s.currentDir, s.createTargetDir, style))
		if s.createParentDir != "" && !matchesCurrent {
			return false
		}
	} else {
		matchesCurrent := s.currentDir == "" ||
			pathcore.EqualPath(parentPath, s.currentDir, style) ||
			(createdPath != "" &&
				((s.createTargetDir != "" && pathcore.EqualPath(createdPath, s.createTargetDir, style)) || s.status == LoadNotFound) &&
				pathcore.EqualPath(createdPath, s.currentDir, style))
		if parentPath != "" && !matchesCurrent {
			return false
		}
	}

	targetDir := s.createTargetDir
	s.createPending = false
	s.activeCreateReq = 0
	s.createParentDir = ""
	s.createTargetDir = ""

	if msg := strings.TrimSpace(res.ErrorMessage); msg != "" {
		s.createError = msg
		return true
	}

	name := pathcore.BaseName(createdPath, style)
	if res.Entry != nil && res.Entry.Name != "" {
		name = res.Entry.Name
		if createdPath == "" && parentPath != "" {
			createdPath = pathcore.Join(parentPath, name, style)
		}
	}

	s.creatingOpen = false
	s.createDraft = ""
	s.createError = ""

	if createdPath != "" && (s.status == LoadNotFound || (targetDir != "" && s.status == LoadLoading)) &&
		(targetDir == "" || pathcore.EqualPath(createdPath, targetDir, style)) &&
		pathcore.EqualPath(createdPath, s.currentDir, style) {
		// Invalidate any overlapping load started for this missing directory
		// before creation completed so a stale LoadNotFound cannot overwrite
		// the newly created directory.
		s.invalidateLoad()
		s.loadedDir = createdPath
		s.loadedIncludeHidden = s.showHidden
		s.status = LoadReady
		s.errorMessage = ""
		s.setEntries(nil, style)
		s.activeRowPath = ""
		s.activeRowManual = false
		s.relativeBaseDir = ""
		s.inputText = pathcore.WithTrailingSep(createdPath, style)
		s.lastInputText = s.inputText
		s.setCaretToEnd(s.inputText)
		return true
	}

	retainedParent := s.retainedListing &&
		pathcore.EqualPath(parentPath, s.requestedDir, style)
	if createdPath != "" && pathcore.EqualPath(parentPath, s.loadedDir, style) && (s.status == LoadReady || retainedParent) {
		var refresh func(LoadRequest)
		var includeHidden bool
		if retainedParent {
			// The pending read may have captured the parent before creation.
			refresh = s.refreshLoader
			includeHidden = s.requestedIncludeHidden || s.showHidden
			s.invalidateLoad()
			s.status = LoadReady
		}
		var entry Entry
		if res.Entry != nil {
			entry = *res.Entry
		} else {
			entry = Entry{Name: name, Path: createdPath, IsDir: true}
		}
		if entry.Name == "" {
			entry.Name = name
		}
		if entry.Path == "" {
			entry.Path = createdPath
		} else {
			entry.Path = pathcore.Normalize(entry.Path, style)
		}
		entry.IsDir = true

		updated := make([]Entry, len(s.entries), len(s.entries)+1)
		copy(updated, s.entries)
		replaced := false
		for i := range updated {
			if pathcore.EqualPath(updated[i].Path, entry.Path, style) {
				updated[i] = entry
				replaced = true
				break
			}
		}
		if !replaced {
			updated = append(updated, entry)
		}
		s.setEntries(updated, style)

		s.activeRowPath = entry.Path
		s.activeRowManual = true
		s.scrollToActive = true
		s.relativeBaseDir = ""
		// Clear any filter query that pointed at the newly created directory name.
		if s.currentDir != "" {
			s.inputText = pathcore.WithTrailingSep(s.currentDir, style)
			s.lastInputText = s.inputText
			s.setCaretToEnd(s.inputText)
		}
		if refresh != nil {
			// Refresh siblings from a newer read while the merged listing is visible.
			s.startDirectoryRequest(parentPath, style, includeHidden, true, true, refresh)
		}
	}
	return true
}
