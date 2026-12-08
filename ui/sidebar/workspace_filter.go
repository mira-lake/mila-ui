package sidebar

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/mira-lake/mila-ui/ui/status"
)

// WorkspaceFilterState retains ephemeral runtime UI state (inline quick search,
// view menu open state, and temporary disclosure overrides during active
// filtering) for one [WorkspaceTree]. Persistent sort, filter, visibility,
// display, and collapse preferences belong in [WorkspacePrefs].
type WorkspaceFilterState struct {
	SearchOpen          bool
	SearchQuery         string
	ViewMenuOpen        bool
	FilterOpenOverrides map[string]*bool

	fallbackPrefs WorkspacePrefs
	lastFilterSig string
}

func (s *WorkspaceFilterState) clearOverrides() {
	if s == nil {
		return
	}
	clear(s.FilterOpenOverrides)
	s.lastFilterSig = ""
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
	for _, ptr := range s.FilterOpenOverrides {
		if ptr != nil {
			*ptr = true
		}
	}
}

// SessionNeedsAttention reports whether a non-exiting session currently needs
// user review (error, waiting/interrupting approval, or unread completion).
func SessionNeedsAttention(sess WorkspaceSession) bool {
	if sess.Exiting {
		return false
	}
	switch sess.Status.Tone {
	case status.SessionError, status.SessionWaiting, status.SessionInterrupting:
		return true
	}
	return status.SessionHasUnread(sess.Status.Tone, sess.Status.Unread)
}

// AttentionCount counts non-exiting sessions across projects that currently
// satisfy [SessionNeedsAttention].
func AttentionCount(projects []WorkspaceProject) int {
	n := 0
	for pi := range projects {
		for _, sess := range projects[pi].Sessions {
			if SessionNeedsAttention(sess) {
				n++
			}
		}
		for wi := range projects[pi].Worktrees {
			for _, sess := range projects[pi].Worktrees[wi].Sessions {
				if SessionNeedsAttention(sess) {
					n++
				}
			}
		}
	}
	return n
}

// HasUnreadSessions reports whether any non-exiting session in projects has
// unread activity.
func HasUnreadSessions(projects []WorkspaceProject) bool {
	for pi := range projects {
		for _, sess := range projects[pi].Sessions {
			if !sess.Exiting && status.SessionHasUnread(sess.Status.Tone, sess.Status.Unread) {
				return true
			}
		}
		for wi := range projects[pi].Worktrees {
			for _, sess := range projects[pi].Worktrees[wi].Sessions {
				if !sess.Exiting && status.SessionHasUnread(sess.Status.Tone, sess.Status.Unread) {
					return true
				}
			}
		}
	}
	return false
}

func workspaceUnreadMode(mode string) string {
	switch mode {
	case WorkspaceUnreadOnly, WorkspaceReadOnly:
		return mode
	default:
		return WorkspaceUnreadAll
	}
}

func workspaceWorkersMode(mode string) string {
	switch mode {
	case WorkspaceWorkersWith, WorkspaceWorkersWithout:
		return mode
	default:
		return WorkspaceWorkersAll
	}
}

func workspaceFilterSignature(query string, prefs WorkspacePrefs) string {
	return fmt.Sprintf("%s|%t|%t%t%t%t|%t%t|%s|%s",
		query, prefs.AttentionOnly,
		prefs.IsStatusIncluded(WorkspaceStatusRunning),
		prefs.IsStatusIncluded(WorkspaceStatusWaiting),
		prefs.IsStatusIncluded(WorkspaceStatusIdle),
		prefs.IsStatusIncluded(WorkspaceStatusHibernated),
		prefs.IsRuntimeIncluded(WorkspaceRuntimeAgent),
		prefs.IsRuntimeIncluded(WorkspaceRuntimeCLI),
		workspaceUnreadMode(prefs.UnreadFilter),
		workspaceWorkersMode(prefs.WorkersFilter),
	)
}

func (s *WorkspaceFilterState) filterOpenPtr(key string) *bool {
	if s.FilterOpenOverrides == nil {
		s.FilterOpenOverrides = make(map[string]*bool)
	}
	ptr := s.FilterOpenOverrides[key]
	if ptr == nil {
		v := true
		ptr = &v
		s.FilterOpenOverrides[key] = ptr
	}
	return ptr
}

func workspaceSessionMatches(prefs WorkspacePrefs, sess WorkspaceSession, projLabel, branch, query string) bool {
	if prefs.AttentionOnly && !SessionNeedsAttention(sess) {
		return false
	}
	if query != "" {
		hit := strings.Contains(strings.ToLower(sess.Title), query) ||
			strings.Contains(strings.ToLower(branch), query) ||
			strings.Contains(strings.ToLower(projLabel), query)
		if !hit {
			return false
		}
	}
	if prefs.HideHibernated && sess.Status.Tone == status.SessionHibernated {
		return false
	}
	switch sess.Status.Tone {
	case status.SessionRunning, status.SessionAgents:
		if !prefs.IsStatusIncluded(WorkspaceStatusRunning) {
			return false
		}
	case status.SessionWaiting, status.SessionInterrupting, status.SessionError:
		if !prefs.IsStatusIncluded(WorkspaceStatusWaiting) {
			return false
		}
	case status.SessionIdle, status.SessionUnread:
		if !prefs.IsStatusIncluded(WorkspaceStatusIdle) {
			return false
		}
	case status.SessionHibernated:
		if !prefs.IsStatusIncluded(WorkspaceStatusHibernated) {
			return false
		}
	default:
		// Uncategorized tones (such as SessionOffline, SessionUnknown, or zero
		// value) pass only while all four status groups remain enabled.
		if !(prefs.IsStatusIncluded(WorkspaceStatusRunning) &&
			prefs.IsStatusIncluded(WorkspaceStatusWaiting) &&
			prefs.IsStatusIncluded(WorkspaceStatusIdle) &&
			prefs.IsStatusIncluded(WorkspaceStatusHibernated)) {
			return false
		}
	}
	if sess.Runtime == status.RuntimeCLI {
		if !prefs.IsRuntimeIncluded(WorkspaceRuntimeCLI) {
			return false
		}
	} else if !prefs.IsRuntimeIncluded(WorkspaceRuntimeAgent) {
		return false
	}
	unread := status.SessionHasUnread(sess.Status.Tone, sess.Status.Unread)
	switch prefs.UnreadFilter {
	case WorkspaceUnreadOnly:
		if !unread {
			return false
		}
	case WorkspaceReadOnly:
		if unread {
			return false
		}
	}
	hasWorkers := sess.ActiveWorkers > 0
	switch prefs.WorkersFilter {
	case WorkspaceWorkersWith:
		if !hasWorkers {
			return false
		}
	case WorkspaceWorkersWithout:
		if hasWorkers {
			return false
		}
	}
	return true
}

func workspaceSessionToneRank(tone status.SessionTone, unread bool) int {
	switch tone {
	case status.SessionError:
		return 0
	case status.SessionWaiting, status.SessionInterrupting:
		return 1
	case status.SessionRunning:
		return 2
	case status.SessionAgents:
		return 3
	case status.SessionUnread:
		return 4
	case status.SessionIdle:
		if unread {
			return 4
		}
		return 5
	case status.SessionHibernated:
		return 6
	default:
		return 7
	}
}

func sortWorkspaceSessions(sessions []WorkspaceSession, mode string) []WorkspaceSession {
	if mode == "" || mode == WorkspaceSortRecent || mode == WorkspaceSortManual || len(sessions) <= 1 {
		return sessions
	}
	out := slices.Clone(sessions)
	slices.SortStableFunc(out, func(a, b WorkspaceSession) int {
		switch mode {
		case WorkspaceSortName:
			return cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
		case WorkspaceSortStatus:
			ra := workspaceSessionToneRank(a.Status.Tone, a.Status.Unread)
			rb := workspaceSessionToneRank(b.Status.Tone, b.Status.Unread)
			if ra != rb {
				return cmp.Compare(ra, rb)
			}
			return cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
		default:
			return 0
		}
	})
	return out
}

// FilterProjects projects projects through active search, attention mode,
// facet filters, visibility rules, and sort order from prefs. Unfiltered rows
// bind back directly to the caller's authoritative Expanded/Open flags; active
// search, attention, or facet matches bind to FilterOpenOverrides so manually
// collapsing a matched group persists while the filter is active and restores
// the original fold state once cleared.
func (s *WorkspaceFilterState) FilterProjects(projects []WorkspaceProject, prefs WorkspacePrefs) ([]WorkspaceProject, bool) {
	if s == nil {
		return projects, false
	}
	query := strings.ToLower(strings.TrimSpace(s.SearchQuery))
	facetCount := prefs.ActiveFacetCount()
	revealMatches := query != "" || prefs.AttentionOnly || facetCount > 0
	if revealMatches {
		if sig := workspaceFilterSignature(query, prefs); sig != s.lastFilterSig {
			clear(s.FilterOpenOverrides)
			s.lastFilterSig = sig
		}
	} else if s.lastFilterSig != "" {
		clear(s.FilterOpenOverrides)
		s.lastFilterSig = ""
	}

	sessionFilter := revealMatches || prefs.HideHibernated
	hideEmpty := prefs.HideEmptyWorktrees && prefs.ShowWorktrees()
	projectHidden := prefs.HiddenProjectCount(projects) > 0
	filtering := sessionFilter || hideEmpty || projectHidden
	effectiveSort := prefs.EffectiveSort()
	isSliceOrder := effectiveSort == WorkspaceSortRecent || effectiveSort == WorkspaceSortManual
	if prefs.AttentionOnly && isSliceOrder {
		effectiveSort = WorkspaceSortStatus
		isSliceOrder = false
	}
	if !filtering && isSliceOrder {
		return projects, false
	}

	out := make([]WorkspaceProject, 0, len(projects))
	for pi := range projects {
		origP := &projects[pi]
		if !prefs.IsProjectVisible(origP.ID) {
			continue
		}
		proj := *origP
		proj.Open = workspaceProjectOpen(origP)
		if len(origP.Worktrees) > 0 {
			proj.Worktrees = nil
			for wi := range origP.Worktrees {
				origW := &origP.Worktrees[wi]
				if hideEmpty && len(origW.Sessions) == 0 {
					continue
				}
				wt := *origW
				wt.Open = workspaceWorktreeOpen(origW)
				wtBranchMatch := query != "" && !prefs.AttentionOnly && facetCount == 0 && !prefs.HideHibernated &&
					strings.Contains(strings.ToLower(origW.Branch), query)
				var matched []WorkspaceSession
				for _, sess := range origW.Sessions {
					if !sessionFilter || wtBranchMatch || workspaceSessionMatches(prefs, sess, origP.Label, origW.Branch, query) {
						matched = append(matched, sess)
					}
				}
				if hideEmpty && len(matched) == 0 {
					continue
				}
				if !revealMatches || wtBranchMatch || len(matched) > 0 {
					wt.Sessions = sortWorkspaceSessions(matched, effectiveSort)
					if revealMatches && len(wt.Sessions) > 0 {
						wt.Open = s.filterOpenPtr("w:" + origW.ID)
					}
					proj.Worktrees = append(proj.Worktrees, wt)
				}
			}
			if !filtering || len(proj.Worktrees) > 0 {
				if revealMatches {
					proj.Open = s.filterOpenPtr("p:" + origP.ID)
				}
				out = append(out, proj)
			}
			continue
		}
		var matched []WorkspaceSession
		for _, sess := range origP.Sessions {
			if !sessionFilter || workspaceSessionMatches(prefs, sess, origP.Label, "", query) {
				matched = append(matched, sess)
			}
		}
		if !sessionFilter || len(matched) > 0 {
			proj.Sessions = sortWorkspaceSessions(matched, effectiveSort)
			if revealMatches {
				proj.Open = s.filterOpenPtr("p:" + origP.ID)
			}
			out = append(out, proj)
		}
	}
	return out, filtering
}
