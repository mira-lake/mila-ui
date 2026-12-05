package sidebar

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/mira-lake/mila-ui/ui/status"
)

// Sort modes accepted by [WorkspaceFilterState.Sort]. The zero string behaves
// identically to [WorkspaceSortRecent].
const (
	WorkspaceSortRecent = "recent"
	WorkspaceSortName   = "name"
	WorkspaceSortStatus = "status"
)

// WorkspaceFilterState retains search, priority/attention filtering, view menu
// facets, project visibility, and temporary disclosure overrides for one
// [WorkspaceTree]. Its zero value is ready to use with all facets enabled; call
// [WorkspaceFilterState.EnsureInit] before directly mutating individual Filter*
// facet flags on a freshly constructed value.
type WorkspaceFilterState struct {
	SearchOpen    bool
	SearchQuery   string
	AttentionOnly bool
	ViewMenuOpen  bool
	Sort          string

	HideHibernated     bool
	HideEmptyWorktrees bool

	FilterRunning    bool
	FilterWaiting    bool
	FilterIdle       bool
	FilterHibernated bool
	FilterAgent      bool
	FilterCLI        bool
	FilterUnreadYes  bool
	FilterUnreadNo   bool
	FilterWorkersYes bool
	FilterWorkersNo  bool

	ProjectVisible      map[string]*bool
	FilterOpenOverrides map[string]*bool

	facetsReady   bool
	lastFilterSig string
}

// EnsureInit initializes all facet checkboxes to included on a zero-value
// [WorkspaceFilterState] and allocates internal visibility maps as needed.
func (s *WorkspaceFilterState) EnsureInit() {
	if s == nil {
		return
	}
	if !s.facetsReady {
		s.FilterRunning = true
		s.FilterWaiting = true
		s.FilterIdle = true
		s.FilterHibernated = true
		s.FilterAgent = true
		s.FilterCLI = true
		s.FilterUnreadYes = true
		s.FilterUnreadNo = true
		s.FilterWorkersYes = true
		s.FilterWorkersNo = true
		s.facetsReady = true
	}
	if s.ProjectVisible == nil {
		s.ProjectVisible = make(map[string]*bool)
	}
	if s.FilterOpenOverrides == nil {
		s.FilterOpenOverrides = make(map[string]*bool)
	}
}

// ResetFacets restores all filter facets, hide toggles, and hidden projects to
// their default unfiltered values while leaving SearchOpen and AttentionOnly
// unchanged.
func (s *WorkspaceFilterState) ResetFacets() {
	if s == nil {
		return
	}
	s.facetsReady = false
	s.EnsureInit()
	s.HideHibernated = false
	s.HideEmptyWorktrees = false
	clear(s.ProjectVisible)
	clear(s.FilterOpenOverrides)
	s.lastFilterSig = ""
}

// ClearFilters closes quick search, turns off AttentionOnly, and resets all
// view filter facets and hidden projects.
func (s *WorkspaceFilterState) ClearFilters() {
	if s == nil {
		return
	}
	s.SearchQuery = ""
	s.SearchOpen = false
	s.AttentionOnly = false
	s.ResetFacets()
}

// Reset restores the entire filter state (including sort order, view menu open
// state, search, attention mode, and project visibility) to its initial default.
func (s *WorkspaceFilterState) Reset() {
	if s == nil {
		return
	}
	s.Sort = WorkspaceSortRecent
	s.ViewMenuOpen = false
	clear(s.ProjectVisible)
	s.ClearFilters()
}

// ProjectVisiblePtr returns the retained visibility pointer for projectID,
// defaulting to true on first access. Callers should pass a non-nil receiver;
// a nil receiver returns a detached pointer initialized to true.
func (s *WorkspaceFilterState) ProjectVisiblePtr(projectID string) *bool {
	if s == nil {
		v := true
		return &v
	}
	s.EnsureInit()
	ptr := s.ProjectVisible[projectID]
	if ptr == nil {
		v := true
		ptr = &v
		s.ProjectVisible[projectID] = ptr
	}
	return ptr
}

// PruneProjectVisibility removes retained visibility entries whose project ID
// is no longer present in projects, preventing unbounded map growth when
// project snapshots change over time.
func (s *WorkspaceFilterState) PruneProjectVisibility(projects []WorkspaceProject) {
	if s == nil || len(s.ProjectVisible) == 0 {
		return
	}
	present := make(map[string]struct{}, len(projects))
	for i := range projects {
		present[projects[i].ID] = struct{}{}
	}
	for id := range s.ProjectVisible {
		if _, ok := present[id]; !ok {
			delete(s.ProjectVisible, id)
		}
	}
}

func (s *WorkspaceFilterState) hasAnyHiddenProject() bool {
	if s == nil {
		return false
	}
	for _, ptr := range s.ProjectVisible {
		if ptr != nil && !*ptr {
			return true
		}
	}
	return false
}

// IsProjectVisible reports whether projectID is currently visible.
func (s *WorkspaceFilterState) IsProjectVisible(projectID string) bool {
	if s == nil || s.ProjectVisible == nil {
		return true
	}
	if ptr := s.ProjectVisible[projectID]; ptr != nil {
		return *ptr
	}
	return true
}

// HiddenProjectCount returns the number of projects in projects currently
// hidden by ProjectVisible.
func (s *WorkspaceFilterState) HiddenProjectCount(projects []WorkspaceProject) int {
	if s == nil || len(s.ProjectVisible) == 0 {
		return 0
	}
	n := 0
	for i := range projects {
		if !s.IsProjectVisible(projects[i].ID) {
			n++
		}
	}
	return n
}

// ShowAllProjects marks every project in projects visible.
func (s *WorkspaceFilterState) ShowAllProjects(projects []WorkspaceProject) {
	if s == nil {
		return
	}
	for i := range projects {
		*s.ProjectVisiblePtr(projects[i].ID) = true
	}
}

// ActiveFacetCount reports how many of the four filter facet dimensions (run
// status, runtime kind, unread, background workers) are currently narrowed.
func (s *WorkspaceFilterState) ActiveFacetCount() int {
	if s == nil {
		return 0
	}
	s.EnsureInit()
	n := 0
	if !s.FilterRunning || !s.FilterWaiting || !s.FilterIdle || !s.FilterHibernated {
		n++
	}
	if !s.FilterAgent || !s.FilterCLI {
		n++
	}
	if !s.FilterUnreadYes || !s.FilterUnreadNo {
		n++
	}
	if !s.FilterWorkersYes || !s.FilterWorkersNo {
		n++
	}
	return n
}

// ActiveViewFilterCount reports the total number of active view-menu filter
// conditions (facet dimensions, hide toggles, and hidden projects), excluding
// quick search and AttentionOnly.
func (s *WorkspaceFilterState) ActiveViewFilterCount(projects []WorkspaceProject, showWorktrees bool) int {
	if s == nil {
		return 0
	}
	n := s.ActiveFacetCount()
	if s.HideHibernated {
		n++
	}
	if s.HideEmptyWorktrees && showWorktrees {
		n++
	}
	if s.HiddenProjectCount(projects) > 0 {
		n++
	}
	return n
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

func (s *WorkspaceFilterState) filterSignature(query string) string {
	return fmt.Sprintf("%s|%t|%t%t%t%t|%t%t|%t%t|%t%t",
		query, s.AttentionOnly,
		s.FilterRunning, s.FilterWaiting, s.FilterIdle, s.FilterHibernated,
		s.FilterAgent, s.FilterCLI,
		s.FilterUnreadYes, s.FilterUnreadNo,
		s.FilterWorkersYes, s.FilterWorkersNo,
	)
}

func (s *WorkspaceFilterState) filterOpenPtr(key string) *bool {
	s.EnsureInit()
	ptr := s.FilterOpenOverrides[key]
	if ptr == nil {
		v := true
		ptr = &v
		s.FilterOpenOverrides[key] = ptr
	}
	return ptr
}

func (s *WorkspaceFilterState) sessionMatches(sess WorkspaceSession, projLabel, branch, query string) bool {
	if s.AttentionOnly && !SessionNeedsAttention(sess) {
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
	if s.HideHibernated && sess.Status.Tone == status.SessionHibernated {
		return false
	}
	switch sess.Status.Tone {
	case status.SessionRunning, status.SessionAgents:
		if !s.FilterRunning {
			return false
		}
	case status.SessionWaiting, status.SessionInterrupting, status.SessionError:
		if !s.FilterWaiting {
			return false
		}
	case status.SessionIdle, status.SessionUnread:
		if !s.FilterIdle {
			return false
		}
	case status.SessionHibernated:
		if !s.FilterHibernated {
			return false
		}
	default:
		// Uncategorized tones (such as SessionOffline, SessionUnknown, or zero
		// value) pass only while all four status groups remain enabled.
		if !(s.FilterRunning && s.FilterWaiting && s.FilterIdle && s.FilterHibernated) {
			return false
		}
	}
	if sess.Runtime == status.RuntimeCLI {
		if !s.FilterCLI {
			return false
		}
	} else if !s.FilterAgent {
		return false
	}
	unread := status.SessionHasUnread(sess.Status.Tone, sess.Status.Unread)
	if unread && !s.FilterUnreadYes {
		return false
	}
	if !unread && !s.FilterUnreadNo {
		return false
	}
	hasWorkers := sess.ActiveWorkers > 0
	if hasWorkers && !s.FilterWorkersYes {
		return false
	}
	if !hasWorkers && !s.FilterWorkersNo {
		return false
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
	if mode == "" || mode == WorkspaceSortRecent || len(sessions) <= 1 {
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
// facet filters, visibility rules, and sort order. Unfiltered rows bind back
// directly to the caller's authoritative Expanded flags; active search,
// attention, or facet matches bind to persistent FilterOpenOverrides so
// manually collapsing a matched group persists while the filter is active and
// restores the original fold state once cleared.
func (s *WorkspaceFilterState) FilterProjects(projects []WorkspaceProject, showWorktrees bool) ([]WorkspaceProject, bool) {
	if s == nil {
		return projects, false
	}
	s.EnsureInit()
	query := strings.ToLower(strings.TrimSpace(s.SearchQuery))
	revealMatches := query != "" || s.AttentionOnly || s.ActiveFacetCount() > 0
	if revealMatches {
		if sig := s.filterSignature(query); sig != s.lastFilterSig {
			clear(s.FilterOpenOverrides)
			s.lastFilterSig = sig
		}
	} else if s.lastFilterSig != "" {
		clear(s.FilterOpenOverrides)
		s.lastFilterSig = ""
	}

	sessionFilter := revealMatches || s.HideHibernated
	hideEmpty := s.HideEmptyWorktrees && showWorktrees
	projectHidden := s.HiddenProjectCount(projects) > 0
	filtering := sessionFilter || hideEmpty || projectHidden
	effectiveSort := s.Sort
	if s.AttentionOnly && (effectiveSort == "" || effectiveSort == WorkspaceSortRecent) {
		effectiveSort = WorkspaceSortStatus
	}
	if !filtering && (effectiveSort == "" || effectiveSort == WorkspaceSortRecent) {
		return projects, false
	}

	out := make([]WorkspaceProject, 0, len(projects))
	for pi := range projects {
		origP := &projects[pi]
		if !s.IsProjectVisible(origP.ID) {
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
				wtBranchMatch := query != "" && !s.AttentionOnly && s.ActiveFacetCount() == 0 && !s.HideHibernated &&
					strings.Contains(strings.ToLower(origW.Branch), query)
				var matched []WorkspaceSession
				for _, sess := range origW.Sessions {
					if !sessionFilter || wtBranchMatch || s.sessionMatches(sess, origP.Label, origW.Branch, query) {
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
			if !sessionFilter || s.sessionMatches(sess, origP.Label, "", query) {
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
