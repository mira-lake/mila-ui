package sidebar

import "github.com/egoist/mygo/ui"
import "github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"

// workspaceTreeAdapter provides zero-copy, zero-allocation access to a host's
// []WorkspaceProject slice for sidebarcore algorithms.
type workspaceTreeAdapter []WorkspaceProject

// ProjectCount returns the number of projects in the slice.
func (a workspaceTreeAdapter) ProjectCount() int { return len(a) }

// ProjectMeta projects project pi without copying its child slices.
func (a workspaceTreeAdapter) ProjectMeta(pi int) sidebarcore.ProjectMeta {
	p := &a[pi]
	return sidebarcore.ProjectMeta{
		ID:            p.ID,
		Label:         p.Label,
		Open:          *workspaceProjectOpen(p),
		Disabled:      p.Disabled,
		WorktreeCount: len(p.Worktrees),
		SessionCount:  len(p.Sessions),
	}
}

// WorktreeCount returns the number of worktrees under project pi.
func (a workspaceTreeAdapter) WorktreeCount(pi int) int { return len(a[pi].Worktrees) }

// WorktreeMeta projects worktree wi under project pi without copying sessions.
func (a workspaceTreeAdapter) WorktreeMeta(pi, wi int) sidebarcore.WorktreeMeta {
	w := &a[pi].Worktrees[wi]
	return sidebarcore.WorktreeMeta{
		ID:           w.ID,
		Branch:       w.Branch,
		Node:         w.Node,
		Open:         *workspaceWorktreeOpen(w),
		Disabled:     w.Disabled,
		SessionCount: len(w.Sessions),
	}
}

// SessionCount returns the number of sessions under worktree wi (or directly
// under project pi when wi < 0).
func (a workspaceTreeAdapter) SessionCount(pi, wi int) int {
	if wi >= 0 {
		return len(a[pi].Worktrees[wi].Sessions)
	}
	return len(a[pi].Sessions)
}

func workspaceSessionMeta(s *WorkspaceSession) sidebarcore.SessionMeta {
	return sidebarcore.SessionMeta{
		ID:            s.ID,
		Title:         s.Title,
		Tone:          sidebarcore.SessionTone(s.Status.Tone),
		Runtime:       sidebarcore.SessionRuntime(s.Runtime),
		Unread:        s.Status.Unread,
		ActiveWorkers: s.ActiveWorkers,
		Disabled:      s.Disabled,
		Exiting:       s.Exiting,
	}
}

// SessionMeta projects session si under (pi, wi).
func (a workspaceTreeAdapter) SessionMeta(pi, wi, si int) sidebarcore.SessionMeta {
	if wi >= 0 {
		return workspaceSessionMeta(&a[pi].Worktrees[wi].Sessions[si])
	}
	return workspaceSessionMeta(&a[pi].Sessions[si])
}

// SetProjectOpen updates the disclosure flag for project pi.
func (a workspaceTreeAdapter) SetProjectOpen(pi int, open bool) {
	*workspaceProjectOpen(&a[pi]) = open
}

// SetWorktreeOpen updates the disclosure flag for worktree wi under project pi.
func (a workspaceTreeAdapter) SetWorktreeOpen(pi, wi int, open bool) {
	*workspaceWorktreeOpen(&a[pi].Worktrees[wi]) = open
}

// WorkspaceFilterState retains ephemeral runtime UI state (inline quick search,
// view menu open state, and temporary disclosure overrides during active
// filtering) for one [WorkspaceTree]. Persistent sort, filter, visibility,
// display, and collapse preferences belong in [WorkspacePrefs].
type WorkspaceFilterState struct {
	// SearchOpen reports whether the inline quick-search input row is currently expanded.
	SearchOpen bool
	// SearchQuery holds the active case-insensitive search substring; call Invalidate after direct edits.
	SearchQuery string
	// ViewMenuOpen reports whether the view/filter dropdown menu is open.
	ViewMenuOpen bool
	// FilterOpenOverrides stores temporary project and worktree disclosure flags while filtering is active.
	FilterOpenOverrides map[string]*bool

	revision      *ui.Signal[uint64]
	fallbackPrefs WorkspacePrefs
	lastFilterSig sidebarcore.FilterSignature
	treeAdapter   workspaceTreeAdapter
	searchKey     func(ui.KeyEvent) bool
	searchKeyID   uint64
}

// Invalidate publishes direct edits to the search, menu or preference fields.
func (s *WorkspaceFilterState) Invalidate() {
	if s != nil {
		bumpRev(s.revision)
	}
}

// Track subscribes a projection to edits from the toolbar and footer.
func (s *WorkspaceFilterState) Track() {
	if s == nil {
		return
	}
	if s.revision == nil {
		s.revision = ui.NewSignal[uint64](0).OwnedWrite()
	}
	s.revision.Get()
}

func (s *WorkspaceFilterState) clearOverrides() {
	if s == nil {
		return
	}
	clear(s.FilterOpenOverrides)
	s.lastFilterSig = sidebarcore.FilterSignature{}
}

// ClearSearch closes inline quick search, clears SearchQuery, and discards
// temporary filter disclosure overrides.
func (s *WorkspaceFilterState) ClearSearch() {
	if s == nil {
		return
	}
	s.SearchQuery = ""
	s.SearchOpen = false
	s.clearOverrides()
	s.Invalidate()
}

// Reset clears inline search, closes the view menu, discards temporary
// disclosure overrides, and resets the internal fallback preferences copy.
func (s *WorkspaceFilterState) Reset() {
	if s == nil {
		return
	}
	s.ViewMenuOpen = false
	s.fallbackPrefs = WorkspacePrefs{}
	s.ClearSearch()
}

// ExpandAllOverrides sets all active temporary filter disclosure overrides to
// open so a host "Expand all" action works identically while filtering.
func (s *WorkspaceFilterState) ExpandAllOverrides() {
	if s == nil {
		return
	}
	sidebarcore.ExpandAllOverrides(s.FilterOpenOverrides)
	s.Invalidate()
}

// RevealSession expands a session's parents and removes only filters that
// would keep this session out of the visible list. It reports whether prefs
// changed. The caller still owns selection and scrolling.
func (s *WorkspaceFilterState) RevealSession(prefs *WorkspacePrefs, p *WorkspaceProject, wt *WorkspaceWorktree, sess WorkspaceSession) bool {
	if p == nil || prefs == nil {
		return false
	}
	meta := workspaceSessionMeta(&sess)
	changed := (*sidebarcore.Prefs)(prefs).IncludeSession(p.ID, meta)
	*workspaceProjectOpen(p) = true
	var id, branch string
	if wt != nil {
		id, branch = wt.ID, wt.Branch
		*workspaceWorktreeOpen(wt) = true
	}
	if s != nil {
		if s.SearchQuery != "" && !sidebarcore.SessionMatches(sidebarcore.Prefs(*prefs), meta, p.Label, branch, sidebarcore.NormalizeQuery(s.SearchQuery)) {
			s.ClearSearch()
			return changed
		}
		sidebarcore.ExpandParents(s.FilterOpenOverrides, p.ID, id)
		s.Invalidate()
	}
	return changed
}

// SessionNeedsAttention reports whether a non-exiting session currently needs
// user review (error, waiting/interrupting approval, or unread completion).
func SessionNeedsAttention(sess WorkspaceSession) bool {
	return sidebarcore.SessionTone(sess.Status.Tone).NeedsAttention(sess.Exiting, sess.Status.Unread)
}

// AttentionCount counts non-exiting sessions across projects that currently
// satisfy [SessionNeedsAttention].
func AttentionCount(projects []WorkspaceProject) int {
	n := 0
	for i := range projects {
		p := &projects[i]
		if len(p.Worktrees) > 0 {
			for j := range p.Worktrees {
				w := &p.Worktrees[j]
				for k := range w.Sessions {
					if SessionNeedsAttention(w.Sessions[k]) {
						n++
					}
				}
			}
			continue
		}
		for j := range p.Sessions {
			if SessionNeedsAttention(p.Sessions[j]) {
				n++
			}
		}
	}
	return n
}

// HasUnreadSessions reports whether any non-exiting session in projects has
// unread activity.
func HasUnreadSessions(projects []WorkspaceProject) bool {
	for i := range projects {
		p := &projects[i]
		if len(p.Worktrees) > 0 {
			for j := range p.Worktrees {
				w := &p.Worktrees[j]
				for k := range w.Sessions {
					s := &w.Sessions[k]
					if !s.Exiting && sidebarcore.SessionTone(s.Status.Tone).HasUnread(s.Status.Unread) {
						return true
					}
				}
			}
			continue
		}
		for j := range p.Sessions {
			s := &p.Sessions[j]
			if !s.Exiting && sidebarcore.SessionTone(s.Status.Tone).HasUnread(s.Status.Unread) {
				return true
			}
		}
	}
	return false
}

// FilterProjects projects projects through active search, attention mode,
// facet filters, visibility rules, and sort order from prefs. Unfiltered rows
// bind back directly to the caller's authoritative Expanded/Open flags; active
// search, attention, or facet matches bind to FilterOpenOverrides so manually
// collapsing a matched group persists while the filter is active and restores
// the original fold state once cleared. Always use the returned list, even
// when the filtering flag is false (for example, sorting alone). A nil
// receiver returns the input unchanged and ignores preferences.
func (s *WorkspaceFilterState) FilterProjects(projects []WorkspaceProject, prefs WorkspacePrefs) ([]WorkspaceProject, bool) {
	if s == nil {
		return projects, false
	}
	s.treeAdapter = workspaceTreeAdapter(projects)
	filtered, dec := sidebarcore.FilterTree(
		&s.treeAdapter,
		s.SearchQuery,
		sidebarcore.Prefs(prefs),
		&s.FilterOpenOverrides,
		&s.lastFilterSig,
	)
	s.treeAdapter = nil
	if dec.PassThrough {
		return projects, false
	}

	out := make([]WorkspaceProject, 0, len(filtered))
	for _, fp := range filtered {
		origP := &projects[fp.Index]
		proj := *origP
		if fp.OpenOverride != nil {
			proj.Open = fp.OpenOverride
		} else {
			proj.Open = workspaceProjectOpen(origP)
		}
		if len(origP.Worktrees) > 0 {
			if len(fp.Worktrees) > 0 {
				proj.Worktrees = make([]WorkspaceWorktree, 0, len(fp.Worktrees))
				for _, fw := range fp.Worktrees {
					origW := &origP.Worktrees[fw.Index]
					wt := *origW
					if fw.OpenOverride != nil {
						wt.Open = fw.OpenOverride
					} else {
						wt.Open = workspaceWorktreeOpen(origW)
					}
					if len(fw.SessionIndices) > 0 {
						wt.Sessions = make([]WorkspaceSession, len(fw.SessionIndices))
						for i, si := range fw.SessionIndices {
							wt.Sessions[i] = origW.Sessions[si]
						}
					} else {
						wt.Sessions = nil
					}
					proj.Worktrees = append(proj.Worktrees, wt)
				}
			} else {
				proj.Worktrees = nil
			}
			out = append(out, proj)
			continue
		}
		if len(fp.SessionIndices) > 0 {
			proj.Sessions = make([]WorkspaceSession, len(fp.SessionIndices))
			for i, si := range fp.SessionIndices {
				proj.Sessions[i] = origP.Sessions[si]
			}
		} else {
			proj.Sessions = nil
		}
		out = append(out, proj)
	}
	return out, dec.Filtering
}
