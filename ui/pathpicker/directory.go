package pathpicker

import (
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

func (s *State) invalidateLoad() {
	s.activeLoadReq = 0
	s.requestedDir = ""
	s.requestedIncludeHidden = false
	s.retainedListing = false
	s.refreshLoader = nil
}

// Refresh re-requests the current directory from load.
func (s *State) Refresh(load func(LoadRequest)) {
	if s == nil || s.currentDir == "" {
		return
	}
	style := pathcore.ResolveStyle(s.style, s.currentDir)
	s.requestDirectory(s.currentDir, style, s.showHidden, true, load)
}

func (s *State) requestDirectory(dir string, style pathcore.Style, includeHidden, refresh bool, load func(LoadRequest)) {
	s.startDirectoryRequest(dir, style, includeHidden, refresh, false, load)
}

func (s *State) startDirectoryRequest(dir string, style pathcore.Style, includeHidden, refresh, keepReady bool, load func(LoadRequest)) {
	norm := pathcore.Normalize(dir, style)
	if norm == "" {
		return
	}
	sameListing := pathcore.EqualPath(s.loadedDir, norm, style)
	s.retainedListing = sameListing && (s.status == LoadReady || s.retainedListing)
	reqID := requestSeq.Add(1)
	s.activeLoadReq = reqID
	s.requestedDir = norm
	s.requestedIncludeHidden = includeHidden
	s.refreshLoader = nil
	if refresh && s.retainedListing {
		s.refreshLoader = load
	}
	if !keepReady {
		s.status = LoadLoading
	}
	s.errorMessage = ""
	if !sameListing {
		s.loadedDir = ""
		s.loadedIncludeHidden = false
		s.setEntries(nil, style)
	}
	if load != nil {
		load(LoadRequest{
			RequestID:     reqID,
			Path:          norm,
			IncludeHidden: includeHidden,
			Refresh:       refresh,
		})
	}
}

// ApplyDirectoryResult delivers a host directory response to State. Call it
// only on the original UI thread (for example inside Window.Update after a
// background goroutine completes I/O).
//
// Non-zero RequestID replies must match the currently active in-flight load
// token and target directory; once a terminal status is delivered or [State.Close]
// is called, that token is consumed so duplicate or late packets are rejected.
// A matching reply may omit Path to use the requested directory.
// Replies with RequestID == 0 remain supported for explicit host pre-loading.
func (s *State) ApplyDirectoryResult(res DirectoryResult) bool {
	if s == nil {
		return false
	}
	// Route replies belonging to PathInput's attached modal dialog draft.
	if s.dialogDraft != nil && s.dialogOpen {
		if res.RequestID != 0 && res.RequestID == s.dialogDraft.activeLoadReq {
			return s.dialogDraft.ApplyDirectoryResult(res)
		}
		if res.RequestID == 0 && s.dialogDraft.requestedDir != "" {
			dStyle := pathcore.ResolveStyle(s.dialogDraft.style, res.Path, s.dialogDraft.currentDir)
			dNorm := pathcore.Normalize(res.Path, dStyle)
			if dNorm != "" && pathcore.EqualPath(dNorm, s.dialogDraft.requestedDir, dStyle) {
				return s.dialogDraft.ApplyDirectoryResult(res)
			}
		}
	}

	if res.RequestID != 0 && res.RequestID != s.activeLoadReq {
		return false
	}
	style := pathcore.ResolveStyle(s.style, res.Path, s.currentDir)
	normPath := pathcore.Normalize(res.Path, style)
	if res.RequestID != 0 && normPath == "" {
		normPath = s.requestedDir
	}
	if s.requestedDir != "" && normPath != "" && !pathcore.EqualPath(normPath, s.requestedDir, style) {
		return false
	}

	status := res.Status
	if status == LoadIdle {
		status = LoadReady
	}
	if status == LoadLoading && s.retainedListing && pathcore.EqualPath(normPath, s.loadedDir, style) {
		return true
	}
	s.retainedListing = false
	s.refreshLoader = nil

	if normPath != "" {
		s.loadedDir = normPath
		if s.currentDir == "" {
			s.currentDir = normPath
			if !s.inlineMode && s.inputText == "" {
				s.inputText = pathcore.WithTrailingSep(normPath, style)
				s.lastInputText = s.inputText
			}
		}
	}
	s.style = style
	s.loadedIncludeHidden = res.RequestID == 0 || s.requestedIncludeHidden
	if status != LoadLoading {
		s.activeLoadReq = 0
	}

	s.status = status
	s.errorMessage = strings.TrimSpace(res.ErrorMessage)

	if status == LoadReady {
		cloned := make([]Entry, len(res.Entries))
		for i, e := range res.Entries {
			if e.Path == "" && normPath != "" && e.Name != "" {
				e.Path = pathcore.Join(normPath, e.Name, style)
			} else if e.Path != "" {
				e.Path = pathcore.Normalize(e.Path, style)
			}
			cloned[i] = e
		}
		s.setEntries(cloned, style)
	} else {
		s.setEntries(nil, style)
		s.activeRowPath = ""
		s.activeRowManual = false
	}
	return true
}
