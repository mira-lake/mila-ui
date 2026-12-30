package pathpicker

import (
	"slices"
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
	if refresh && load != nil {
		s.cache.ResetFavoriteOrder()
	}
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
		d := s.dialogDraft
		if res.RequestID != 0 && res.RequestID == d.dir.ActiveLoadReq {
			ok, _, _, _ := d.applyLocalDirectoryResult(res, false, pathcore.StyleAuto, nil, pathcore.EntryIndex{})
			return ok
		}
		if res.RequestID == 0 {
			dTarget := d.dir.RequestedDir
			if dTarget == "" {
				dTarget = d.currentDir
			}
			if dTarget != "" {
				dStyle := pathcore.ResolveStyle(d.style, res.Path, d.currentDir)
				dNorm := pathcore.Normalize(res.Path, dStyle)
				if dNorm != "" && pathcore.EqualPath(dNorm, dTarget, dStyle) {
					// Capture in-flight request ownership before applying to draft so
					// preloaded same-directory updates can safely synchronize both surfaces
					// without overriding an active request on either side.
					noInFlight := d.dir.ActiveLoadReq == 0 && s.dir.ActiveLoadReq == 0
					ok, style, entries, idx := d.applyLocalDirectoryResult(res, false, pathcore.StyleAuto, nil, pathcore.EntryIndex{})
					if ok && noInFlight {
						pTarget := s.dir.RequestedDir
						if pTarget == "" {
							pTarget = s.currentDir
						}
						if pTarget != "" {
							pStyle := pathcore.ResolveStyle(s.style, res.Path, s.currentDir)
							pNorm := pathcore.Normalize(res.Path, pStyle)
							if pNorm != "" && pathcore.EqualPath(pNorm, pTarget, pStyle) {
								s.applyLocalDirectoryResult(res, d.dir.Status == pathcore.LoadReady, style, entries, idx)
							}
						}
					}
					return ok
				}
			}
		}
	}

	ok, _, _, _ := s.applyLocalDirectoryResult(res, false, pathcore.StyleAuto, nil, pathcore.EntryIndex{})
	return ok
}

func (s *State) applyLocalDirectoryResult(
	res DirectoryResult,
	preReady bool,
	preStyle pathcore.Style,
	preEntries []Entry,
	preIndex pathcore.EntryIndex,
) (bool, pathcore.Style, []Entry, pathcore.EntryIndex) {
	outcome := s.dir.ApplyResult(pathcore.DirectoryResultInput{
		RequestID:    res.RequestID,
		Path:         res.Path,
		Status:       res.Status.toCore(),
		ErrorMessage: res.ErrorMessage,
	}, s.currentDir, s.style)
	if !outcome.Accepted {
		return false, pathcore.StyleAuto, nil, pathcore.EntryIndex{}
	}
	defer s.changed()
	if s.dir.ActiveLoadReq == 0 {
		s.stopRead()
	}
	if outcome.KeepRetained {
		return true, outcome.Style, nil, pathcore.EntryIndex{}
	}
	s.refreshLoader = nil

	if outcome.NormPath != "" && s.currentDir == "" {
		if s.mounted == nil {
			s.initialPath = res.Path
		}
		s.currentDir = outcome.NormPath
		if !s.inlineMode && s.inputText == "" {
			s.inputText = pathcore.WithTrailingSep(outcome.NormPath, outcome.Style)
			s.lastInputText = s.inputText
		}
	}
	s.style = outcome.Style

	// Preserve host spelling until the mount supplies an explicit path style.
	if s.mounted == nil && s.initialPath != "" && res.RequestID == 0 {
		s.setEntries(nil, outcome.Style)
		s.preloadPath = res.Path
		if outcome.Status == pathcore.LoadReady {
			s.entries = slices.Clone(res.Entries)
		}
		return true, outcome.Style, nil, pathcore.EntryIndex{}
	}
	if outcome.Status == pathcore.LoadReady {
		if preReady && preStyle == outcome.Style {
			if !s.reuseListing(preEntries, outcome.Style) {
				s.useEntries(preEntries, preIndex)
			}
		} else {
			s.indexDirectory(slices.Clone(res.Entries), outcome.Style)
		}
		return true, outcome.Style, s.entries, s.cache.Index()
	}
	s.setEntries(nil, outcome.Style)
	s.activeRowPath = ""
	s.activeRowKey = ""
	s.activeListing = nil
	s.activeRowManual = false
	return true, outcome.Style, nil, pathcore.EntryIndex{}
}

func (s *State) finishPreload(style pathcore.Style) {
	if s.preloadPath != "" {
		s.dir.LoadedDir = pathcore.Normalize(s.preloadPath, style)
		s.indexDirectory(s.entries, style)
	}
}

func (s *State) indexDirectory(entries []Entry, style pathcore.Style) {
	for i, e := range entries {
		entries[i].Path = pathcore.NormalizeEntryPath(s.dir.LoadedDir, e.Name, e.Path, style)
	}
	if !s.reuseListing(entries, style) {
		s.setEntries(entries, style)
	}
}

// A host echo of the star change needs no new index or list rows.
func (s *State) reuseListing(entries []Entry, style pathcore.Style) bool {
	if s.listing == nil || s.cache.EntryStyle() != style || !slices.EqualFunc(s.entries, entries, func(a, b Entry) bool {
		a.Favorite = b.Favorite
		return a == b
	}) {
		return false
	}
	s.entries = entries
	s.listing.entries = entries
	return true
}
