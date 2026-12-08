package sidebar

import "slices"

// Sort modes accepted by [WorkspacePrefs.Sort]. The empty string behaves
// identically to [WorkspaceSortRecent]. [WorkspaceSortManual] preserves the
// caller's slice order verbatim (for example after manual drag-to-reorder).
const (
	WorkspaceSortRecent = "recent"
	WorkspaceSortName   = "name"
	WorkspaceSortStatus = "status"
	WorkspaceSortManual = "manual"
)

// Status facet identifiers accepted by [WorkspacePrefs.ExcludedStatuses],
// [WorkspacePrefs.IsStatusIncluded], and [WorkspacePrefs.SetStatusIncluded].
const (
	WorkspaceStatusRunning    = "running"
	WorkspaceStatusWaiting    = "waiting"
	WorkspaceStatusIdle       = "idle"
	WorkspaceStatusHibernated = "hibernated"
)

// Runtime facet identifiers accepted by [WorkspacePrefs.ExcludedRuntimes],
// [WorkspacePrefs.IsRuntimeIncluded], and [WorkspacePrefs.SetRuntimeIncluded].
const (
	WorkspaceRuntimeAgent = "agent"
	WorkspaceRuntimeCLI   = "cli"
)

// Unread filter modes accepted by [WorkspacePrefs.UnreadFilter].
const (
	WorkspaceUnreadAll  = ""
	WorkspaceUnreadOnly = "unread"
	WorkspaceReadOnly   = "read"
)

// Background worker filter modes accepted by [WorkspacePrefs.WorkersFilter].
const (
	WorkspaceWorkersAll     = ""
	WorkspaceWorkersWith    = "with"
	WorkspaceWorkersWithout = "without"
)

// WorkspacePrefs stores persistent sort, filter, visibility, display, and
// section collapse preferences for a [WorkspaceSectionBar] and [WorkspaceTree].
// Its zero value selects all statuses, runtimes, and projects, turns default
// display toggles on, uses recent sort, and leaves the section expanded; the
// zero value marshals to "{}".
type WorkspacePrefs struct {
	Sort               string          `json:"sort,omitempty"`
	AttentionOnly      bool            `json:"attention_only,omitempty"`
	HideHibernated     bool            `json:"hide_hibernated,omitempty"`
	HideEmptyWorktrees bool            `json:"hide_empty_worktrees,omitempty"`
	ExcludedStatuses   []string        `json:"excluded_statuses,omitempty"`
	ExcludedRuntimes   []string        `json:"excluded_runtimes,omitempty"`
	UnreadFilter       string          `json:"unread_filter,omitempty"`
	WorkersFilter      string          `json:"workers_filter,omitempty"`
	HiddenProjects     map[string]bool `json:"hidden_projects,omitempty"`
	HideWorktrees      bool            `json:"hide_worktrees,omitempty"`
	HideWorktreeGuides bool            `json:"hide_worktree_guides,omitempty"`
	HideWorktreeNodes  bool            `json:"hide_worktree_nodes,omitempty"`
	HideWorkerBadges   bool            `json:"hide_worker_badges,omitempty"`
	HideRuntimeTag     bool            `json:"hide_runtime_tag,omitempty"`
	DisableHoverCard   bool            `json:"disable_hover_card,omitempty"`
	DisableReveal      bool            `json:"disable_reveal,omitempty"`
	SectionCollapsed   bool            `json:"section_collapsed,omitempty"`
}

// Clone returns a deep copy of p with slices and HiddenProjects cloned so
// mutations on the copy never alias p. False entries in HiddenProjects are
// omitted and empty collections normalize to nil.
func (p WorkspacePrefs) Clone() WorkspacePrefs {
	out := p
	if len(p.ExcludedStatuses) > 0 {
		out.ExcludedStatuses = slices.Clone(p.ExcludedStatuses)
	} else {
		out.ExcludedStatuses = nil
	}
	if len(p.ExcludedRuntimes) > 0 {
		out.ExcludedRuntimes = slices.Clone(p.ExcludedRuntimes)
	} else {
		out.ExcludedRuntimes = nil
	}
	if len(p.HiddenProjects) > 0 {
		var hidden map[string]bool
		for id, isHidden := range p.HiddenProjects {
			if !isHidden {
				continue
			}
			if hidden == nil {
				hidden = make(map[string]bool)
			}
			hidden[id] = true
		}
		out.HiddenProjects = hidden
	} else {
		out.HiddenProjects = nil
	}
	return out
}

// EffectiveSort returns the active sort mode, resolving empty or unrecognized
// values to [WorkspaceSortRecent].
func (p WorkspacePrefs) EffectiveSort() string {
	switch p.Sort {
	case WorkspaceSortRecent, WorkspaceSortName, WorkspaceSortStatus, WorkspaceSortManual:
		return p.Sort
	default:
		return WorkspaceSortRecent
	}
}

// SwitchToManualSort sets Sort to [WorkspaceSortManual] so subsequent
// [WorkspaceFilterState.FilterProjects] calls preserve the caller's manual
// session order verbatim. It reports whether Sort changed, allowing callers to
// materialize the currently displayed order before applying a drag-to-reorder
// move and persist the updated preferences.
func (p *WorkspacePrefs) SwitchToManualSort() bool {
	if p == nil || p.Sort == WorkspaceSortManual {
		return false
	}
	p.Sort = WorkspaceSortManual
	return true
}

// ShowWorktrees reports whether Git projects render 3-level worktree rows.
func (p WorkspacePrefs) ShowWorktrees() bool { return !p.HideWorktrees }

// ShowWorktreeGuides reports whether vertical guide lines render beneath
// expanded worktrees.
func (p WorkspacePrefs) ShowWorktreeGuides() bool { return !p.HideWorktreeGuides }

// ShowWorktreeNodes reports whether the muted host/node column renders on
// worktree rows.
func (p WorkspacePrefs) ShowWorktreeNodes() bool { return !p.HideWorktreeNodes }

// ShowWorkerBadges reports whether active background worker count badges render
// on session and worktree rows.
func (p WorkspacePrefs) ShowWorkerBadges() bool { return !p.HideWorkerBadges }

// ShowRuntimeTag reports whether session runtime tags (Agent / CLI) are enabled.
func (p WorkspacePrefs) ShowRuntimeTag() bool { return !p.HideRuntimeTag }

// HoverEnabled reports whether slow session and worktree hover cards are enabled.
func (p WorkspacePrefs) HoverEnabled() bool { return !p.DisableHoverCard }

// RevealHighlight reports whether one-shot reveal sweep highlights are enabled.
func (p WorkspacePrefs) RevealHighlight() bool { return !p.DisableReveal }

// IsStatusIncluded reports whether the given status facet (such as
// [WorkspaceStatusRunning]) is currently included.
func (p WorkspacePrefs) IsStatusIncluded(status string) bool {
	return !slices.Contains(p.ExcludedStatuses, status)
}

// SetStatusIncluded includes or excludes status in ExcludedStatuses, keeping
// ExcludedStatuses deduplicated and canonically sorted, and normalizing an
// empty slice to nil.
func (p *WorkspacePrefs) SetStatusIncluded(status string, included bool) {
	if p == nil || status == "" {
		return
	}
	p.ExcludedStatuses = setExcludedFacet(p.ExcludedStatuses, status, included)
}

// IsRuntimeIncluded reports whether the given runtime facet
// ([WorkspaceRuntimeAgent] or [WorkspaceRuntimeCLI]) is currently included.
func (p WorkspacePrefs) IsRuntimeIncluded(runtime string) bool {
	return !slices.Contains(p.ExcludedRuntimes, runtime)
}

// SetRuntimeIncluded includes or excludes runtime in ExcludedRuntimes, keeping
// ExcludedRuntimes deduplicated and canonically sorted, and normalizing an
// empty slice to nil.
func (p *WorkspacePrefs) SetRuntimeIncluded(runtime string, included bool) {
	if p == nil || runtime == "" {
		return
	}
	p.ExcludedRuntimes = setExcludedFacet(p.ExcludedRuntimes, runtime, included)
}

func setExcludedFacet(existing []string, value string, included bool) []string {
	out := make([]string, 0, len(existing)+1)
	for _, item := range existing {
		if item == "" || (included && item == value) || slices.Contains(out, item) {
			continue
		}
		out = append(out, item)
	}
	if !included && !slices.Contains(out, value) {
		out = append(out, value)
	}
	if len(out) == 0 {
		return nil
	}
	slices.Sort(out)
	return out
}

// IsProjectVisible reports whether projectID is currently visible.
func (p WorkspacePrefs) IsProjectVisible(projectID string) bool {
	return !p.HiddenProjects[projectID]
}

// SetProjectVisible marks projectID visible or hidden in HiddenProjects.
// Marking a project visible removes its entry and normalizes an empty map to nil.
func (p *WorkspacePrefs) SetProjectVisible(projectID string, visible bool) {
	if p == nil || projectID == "" {
		return
	}
	if visible {
		if len(p.HiddenProjects) == 0 {
			p.HiddenProjects = nil
			return
		}
		delete(p.HiddenProjects, projectID)
		p.compactHiddenProjects()
		return
	}
	if p.HiddenProjects == nil {
		p.HiddenProjects = make(map[string]bool)
	}
	p.HiddenProjects[projectID] = true
}

func (p *WorkspacePrefs) compactHiddenProjects() {
	if len(p.HiddenProjects) == 0 {
		p.HiddenProjects = nil
		return
	}
	for id, isHidden := range p.HiddenProjects {
		if !isHidden {
			delete(p.HiddenProjects, id)
		}
	}
	if len(p.HiddenProjects) == 0 {
		p.HiddenProjects = nil
	}
}

func (p WorkspacePrefs) hasAnyHiddenProject() bool {
	for _, isHidden := range p.HiddenProjects {
		if isHidden {
			return true
		}
	}
	return false
}

// HiddenProjectCount returns the number of projects in projects currently
// hidden by HiddenProjects.
func (p WorkspacePrefs) HiddenProjectCount(projects []WorkspaceProject) int {
	if len(p.HiddenProjects) == 0 {
		return 0
	}
	n := 0
	for i := range projects {
		if !p.IsProjectVisible(projects[i].ID) {
			n++
		}
	}
	return n
}

// ShowAllProjects marks every project in projects visible and normalizes an
// empty HiddenProjects map to nil.
func (p *WorkspacePrefs) ShowAllProjects(projects []WorkspaceProject) {
	if p == nil || len(p.HiddenProjects) == 0 {
		return
	}
	for i := range projects {
		delete(p.HiddenProjects, projects[i].ID)
	}
	p.compactHiddenProjects()
}

// PruneHiddenProjects removes HiddenProjects entries whose project ID is no
// longer present in projects, normalizing an empty map to nil.
func (p *WorkspacePrefs) PruneHiddenProjects(projects []WorkspaceProject) {
	if p == nil || len(p.HiddenProjects) == 0 {
		return
	}
	present := make(map[string]struct{}, len(projects))
	for i := range projects {
		present[projects[i].ID] = struct{}{}
	}
	for id, isHidden := range p.HiddenProjects {
		if !isHidden {
			delete(p.HiddenProjects, id)
			continue
		}
		if _, ok := present[id]; !ok {
			delete(p.HiddenProjects, id)
		}
	}
	if len(p.HiddenProjects) == 0 {
		p.HiddenProjects = nil
	}
}

// ActiveFacetCount reports how many of the four filter facet dimensions (run
// status, runtime kind, unread, background workers) are currently narrowed.
func (p WorkspacePrefs) ActiveFacetCount() int {
	n := 0
	if !p.IsStatusIncluded(WorkspaceStatusRunning) ||
		!p.IsStatusIncluded(WorkspaceStatusWaiting) ||
		!p.IsStatusIncluded(WorkspaceStatusIdle) ||
		!p.IsStatusIncluded(WorkspaceStatusHibernated) {
		n++
	}
	if !p.IsRuntimeIncluded(WorkspaceRuntimeAgent) || !p.IsRuntimeIncluded(WorkspaceRuntimeCLI) {
		n++
	}
	if p.UnreadFilter == WorkspaceUnreadOnly || p.UnreadFilter == WorkspaceReadOnly {
		n++
	}
	if p.WorkersFilter == WorkspaceWorkersWith || p.WorkersFilter == WorkspaceWorkersWithout {
		n++
	}
	return n
}

// ActiveViewFilterCount reports the total number of active view-menu filter
// conditions (facet dimensions, hide toggles, and hidden projects), excluding
// quick search and AttentionOnly.
func (p WorkspacePrefs) ActiveViewFilterCount(projects []WorkspaceProject) int {
	n := p.ActiveFacetCount()
	if p.HideHibernated {
		n++
	}
	if p.HideEmptyWorktrees && p.ShowWorktrees() {
		n++
	}
	if p.HiddenProjectCount(projects) > 0 {
		n++
	}
	return n
}

// HasActiveFilters reports whether any persistent filter (AttentionOnly, filter
// facets, hide toggles, or hidden projects among projects) is currently active.
func (p WorkspacePrefs) HasActiveFilters(projects []WorkspaceProject) bool {
	return p.AttentionOnly || p.ActiveViewFilterCount(projects) > 0
}

// ClearFilters resets AttentionOnly, filter facets, hide toggles, and
// HiddenProjects while preserving Sort, display toggles, and SectionCollapsed.
func (p *WorkspacePrefs) ClearFilters() {
	if p == nil {
		return
	}
	p.AttentionOnly = false
	p.HideHibernated = false
	p.HideEmptyWorktrees = false
	p.ExcludedStatuses = nil
	p.ExcludedRuntimes = nil
	p.UnreadFilter = WorkspaceUnreadAll
	p.WorkersFilter = WorkspaceWorkersAll
	p.HiddenProjects = nil
}

// ResetView restores view-menu sort order, display toggles, visibility, hide
// toggles, and filter facets to their zero-value defaults while preserving
// AttentionOnly and SectionCollapsed.
func (p *WorkspacePrefs) ResetView() {
	if p == nil {
		return
	}
	p.Sort = ""
	p.HideHibernated = false
	p.HideEmptyWorktrees = false
	p.ExcludedStatuses = nil
	p.ExcludedRuntimes = nil
	p.UnreadFilter = WorkspaceUnreadAll
	p.WorkersFilter = WorkspaceWorkersAll
	p.HiddenProjects = nil
	p.HideWorktrees = false
	p.HideWorktreeGuides = false
	p.HideWorktreeNodes = false
	p.HideWorkerBadges = false
	p.HideRuntimeTag = false
	p.DisableHoverCard = false
	p.DisableReveal = false
}
