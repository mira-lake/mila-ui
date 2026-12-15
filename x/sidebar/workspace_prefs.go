package sidebar

import "github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"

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
	return WorkspacePrefs(sidebarcore.Prefs(p).Clone())
}

// EffectiveSort returns the active sort mode, resolving empty or unrecognized
// values to [WorkspaceSortRecent].
func (p WorkspacePrefs) EffectiveSort() string {
	return sidebarcore.Prefs(p).EffectiveSort()
}

// SwitchToManualSort sets Sort to [WorkspaceSortManual] so subsequent
// [WorkspaceFilterState.FilterProjects] calls preserve the caller's manual
// session order verbatim. It reports whether Sort changed, allowing callers to
// materialize the currently displayed order before applying a drag-to-reorder
// move and persist the updated preferences.
func (p *WorkspacePrefs) SwitchToManualSort() bool {
	return (*sidebarcore.Prefs)(p).SwitchToManualSort()
}

// ShowWorktrees reports whether Git projects render 3-level worktree rows.
func (p WorkspacePrefs) ShowWorktrees() bool { return sidebarcore.Prefs(p).ShowWorktrees() }

// ShowWorktreeGuides reports whether vertical guide lines render beneath
// expanded worktrees.
func (p WorkspacePrefs) ShowWorktreeGuides() bool { return sidebarcore.Prefs(p).ShowWorktreeGuides() }

// ShowWorktreeNodes reports whether the muted host/node column renders on
// worktree rows.
func (p WorkspacePrefs) ShowWorktreeNodes() bool { return sidebarcore.Prefs(p).ShowWorktreeNodes() }

// ShowWorkerBadges reports whether active background worker count badges render
// on session and worktree rows.
func (p WorkspacePrefs) ShowWorkerBadges() bool { return sidebarcore.Prefs(p).ShowWorkerBadges() }

// ShowRuntimeTag reports whether session runtime tags (Agent / CLI) are enabled.
func (p WorkspacePrefs) ShowRuntimeTag() bool { return sidebarcore.Prefs(p).ShowRuntimeTag() }

// HoverEnabled reports whether slow session and worktree hover cards are enabled.
func (p WorkspacePrefs) HoverEnabled() bool { return sidebarcore.Prefs(p).HoverEnabled() }

// RevealHighlight reports whether one-shot reveal sweep highlights are enabled.
func (p WorkspacePrefs) RevealHighlight() bool { return sidebarcore.Prefs(p).RevealHighlight() }

// IsStatusIncluded reports whether the given status facet (such as
// [WorkspaceStatusRunning]) is currently included.
func (p WorkspacePrefs) IsStatusIncluded(status string) bool {
	return sidebarcore.Prefs(p).IsStatusIncluded(status)
}

// SetStatusIncluded includes or excludes status in ExcludedStatuses, keeping
// ExcludedStatuses deduplicated and canonically sorted, and normalizing an
// empty slice to nil.
func (p *WorkspacePrefs) SetStatusIncluded(status string, included bool) {
	(*sidebarcore.Prefs)(p).SetStatusIncluded(status, included)
}

// IsRuntimeIncluded reports whether the given runtime facet
// ([WorkspaceRuntimeAgent] or [WorkspaceRuntimeCLI]) is currently included.
func (p WorkspacePrefs) IsRuntimeIncluded(runtime string) bool {
	return sidebarcore.Prefs(p).IsRuntimeIncluded(runtime)
}

// SetRuntimeIncluded includes or excludes runtime in ExcludedRuntimes, keeping
// ExcludedRuntimes deduplicated and canonically sorted, and normalizing an
// empty slice to nil.
func (p *WorkspacePrefs) SetRuntimeIncluded(runtime string, included bool) {
	(*sidebarcore.Prefs)(p).SetRuntimeIncluded(runtime, included)
}

// IsProjectVisible reports whether projectID is currently visible.
func (p WorkspacePrefs) IsProjectVisible(projectID string) bool {
	return sidebarcore.Prefs(p).IsProjectVisible(projectID)
}

// SetProjectVisible marks projectID visible or hidden in HiddenProjects.
// Marking a project visible removes its entry and normalizes an empty map to nil.
func (p *WorkspacePrefs) SetProjectVisible(projectID string, visible bool) {
	(*sidebarcore.Prefs)(p).SetProjectVisible(projectID, visible)
}

// HiddenProjectCount returns the number of projects in projects currently
// hidden by HiddenProjects.
func (p WorkspacePrefs) HiddenProjectCount(projects []WorkspaceProject) int {
	return sidebarcore.Prefs(p).HiddenProjectCount(len(projects), func(i int) string { return projects[i].ID })
}

// ShowAllProjects marks every project in projects visible and normalizes an
// empty HiddenProjects map to nil.
func (p *WorkspacePrefs) ShowAllProjects(projects []WorkspaceProject) {
	(*sidebarcore.Prefs)(p).ShowAllProjects(len(projects), func(i int) string { return projects[i].ID })
}

// PruneHiddenProjects removes HiddenProjects entries whose project ID is no
// longer present in projects, normalizing an empty map to nil.
func (p *WorkspacePrefs) PruneHiddenProjects(projects []WorkspaceProject) {
	(*sidebarcore.Prefs)(p).PruneHiddenProjects(len(projects), func(i int) string { return projects[i].ID })
}

// ActiveFacetCount reports how many of the four filter facet dimensions (run
// status, runtime kind, unread, background workers) are currently narrowed.
func (p WorkspacePrefs) ActiveFacetCount() int {
	return sidebarcore.Prefs(p).ActiveFacetCount()
}

// ActiveViewFilterCount reports the total number of active view-menu filter
// conditions (facet dimensions, hide toggles, and hidden projects), excluding
// quick search and AttentionOnly.
func (p WorkspacePrefs) ActiveViewFilterCount(projects []WorkspaceProject) int {
	return sidebarcore.Prefs(p).ActiveViewFilterCount(len(projects), func(i int) string { return projects[i].ID })
}

// HasActiveFilters reports whether any persistent filter (AttentionOnly, filter
// facets, hide toggles, or hidden projects among projects) is currently active.
func (p WorkspacePrefs) HasActiveFilters(projects []WorkspaceProject) bool {
	return sidebarcore.Prefs(p).HasActiveFilters(len(projects), func(i int) string { return projects[i].ID })
}

// ClearFilters resets AttentionOnly, filter facets, hide toggles, and
// HiddenProjects while preserving Sort, display toggles, and SectionCollapsed.
func (p *WorkspacePrefs) ClearFilters() {
	(*sidebarcore.Prefs)(p).ClearFilters()
}

// ResetView restores view-menu sort order, display toggles, visibility, hide
// toggles, and filter facets to their zero-value defaults while preserving
// AttentionOnly and SectionCollapsed.
func (p *WorkspacePrefs) ResetView() {
	(*sidebarcore.Prefs)(p).ResetView()
}
