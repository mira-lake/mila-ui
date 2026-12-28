package pathpicker

import (
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

// Listings and their indexes are immutable. A snapshot can seed a draft,
// confirm a preloaded file or restore a canceled navigation, without
// transferring an in-flight request.
type directorySnapshot struct {
	dir     pathcore.DirectoryTracker
	entries []Entry
	index   pathcore.EntryIndex
}

func (s *State) snapshot() directorySnapshot {
	return directorySnapshot{s.dir, s.entries, s.cache.Index()}
}

func (s *State) seedDirectory(path string, style pathcore.Style, from directorySnapshot) {
	s.discardOtherDirectory(path, style)
	if s.dir.Status == pathcore.LoadIdle && s.dir.SeedFrom(from.dir, path, style, s.showHidden) {
		s.useEntries(from.entries, from.index)
	}
}

func (s *State) invalidateLoad() {
	s.stopRead()
	s.dir.InvalidateLoad()
	s.refreshLoader = nil
}

// Refresh re-requests the current directory from load.
func (s *State) Refresh(load func(LoadRequest)) {
	if s == nil || s.closed || load == nil || s.currentDir == "" {
		return
	}
	style := pathcore.ResolveStyle(s.style, s.currentDir)
	splitBase := s.currentDir
	if strings.TrimSpace(s.inputText) != "" && !pathcore.IsAbsolute(s.inputText, style) && s.relativeBaseDir != "" {
		splitBase = s.relativeBaseDir
	}
	parts := pathcore.SplitInput(s.inputText, splitBase, style)
	includeHidden := pathcore.ShouldRevealHidden(s.showHidden, parts.Query)
	defer s.changed()
	s.requestDirectory(s.currentDir, style, includeHidden, true, load)
}

func (s *State) requestDirectory(dir string, style pathcore.Style, includeHidden, refresh bool, load func(LoadRequest)) {
	s.startDirectoryRequest(dir, style, includeHidden, refresh, false, load)
}

func (s *State) startDirectoryRequest(dir string, style pathcore.Style, includeHidden, refresh, keepReady bool, load func(LoadRequest)) {
	if load == nil {
		return
	}
	reqID := requestSeq.Add(1)
	norm, sameListing, retained, ok := s.dir.BeginRequest(reqID, dir, style, includeHidden, keepReady)
	if !ok {
		return
	}
	s.stopRead()
	s.refreshLoader = nil
	if refresh && retained {
		s.refreshLoader = load
	}
	if !sameListing {
		s.setEntries(nil, style)
	}
	s.done = make(chan struct{})
	load(LoadRequest{Inline: s.inlineMode, Done: s.done,
		RequestID:     reqID,
		Path:          norm,
		IncludeHidden: includeHidden,
		Refresh:       refresh,
	})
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
	if s == nil || s.closed {
		return false
	}
	// Route replies belonging to PathInput's attached modal dialog draft.
	if s.dialogDraft != nil && s.dialogOpen {
		if res.RequestID != 0 && res.RequestID == s.dialogDraft.dir.ActiveLoadReq {
			return s.dialogDraft.ApplyDirectoryResult(res)
		}
		if res.RequestID == 0 {
			target := s.dialogDraft.dir.RequestedDir
			if target == "" {
				target = s.dialogDraft.currentDir
			}
			if target != "" {
				dStyle := pathcore.ResolveStyle(s.dialogDraft.style, res.Path, s.dialogDraft.currentDir)
				dNorm := pathcore.Normalize(res.Path, dStyle)
				if dNorm != "" && pathcore.EqualPath(dNorm, target, dStyle) {
					return s.dialogDraft.ApplyDirectoryResult(res)
				}
			}
		}
	}

	outcome := s.dir.ApplyResult(pathcore.DirectoryResultInput{
		RequestID:    res.RequestID,
		Path:         res.Path,
		Status:       res.Status.toCore(),
		ErrorMessage: res.ErrorMessage,
	}, s.currentDir, s.style)
	if !outcome.Accepted {
		return false
	}
	defer s.changed()
	if s.dir.ActiveLoadReq == 0 {
		s.stopRead()
	}
	if outcome.KeepRetained {
		return true
	}
	s.refreshLoader = nil

	if outcome.NormPath != "" && s.currentDir == "" {
		s.currentDir = outcome.NormPath
		if !s.inlineMode && s.inputText == "" {
			s.inputText = pathcore.WithTrailingSep(outcome.NormPath, outcome.Style)
			s.lastInputText = s.inputText
		}
	}
	s.style = outcome.Style

	if outcome.Status == pathcore.LoadReady {
		var normalized []Entry
		if len(res.Entries) > 0 {
			normalized = make([]Entry, len(res.Entries))
			for i, e := range res.Entries {
				e.Path = pathcore.NormalizeEntryPath(outcome.NormPath, e.Name, e.Path, outcome.Style)
				normalized[i] = e
			}
		}
		s.setEntries(normalized, outcome.Style)
	} else {
		s.setEntries(nil, outcome.Style)
		s.activeRowPath = ""
		s.activeRowKey = ""
		s.activeListing = nil
		s.activeRowManual = false
	}
	return true
}
