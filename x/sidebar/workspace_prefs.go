package sidebar

import "github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"

// Sort modes accepted by [WorkspacePrefs.Sort]. The empty string behaves
// identically to [WorkspaceSortRecent]. [WorkspaceSortManual] preserves the
// caller's slice order verbatim (for example after manual drag-to-reorder).
const (
	// WorkspaceSortRecent orders items by most recent activity (also the default for an empty Sort).
	WorkspaceSortRecent = "recent"
	// WorkspaceSortName orders items alphabetically by label or title.
	WorkspaceSortName = "name"
	// WorkspaceSortStatus orders items by execution status urgency.
	WorkspaceSortStatus = "status"
	// WorkspaceSortManual preserves the caller's slice order verbatim (such as after drag-to-reorder).
	WorkspaceSortManual = "manual"
)

// Status facet identifiers accepted by [WorkspacePrefs.ExcludedStatuses],
// [WorkspacePrefs.IsStatusIncluded], and [WorkspacePrefs.SetStatusIncluded].
const (
	// WorkspaceStatusRunning identifies sessions currently executing work.
	WorkspaceStatusRunning = "running"
	// WorkspaceStatusWaiting identifies sessions waiting for input, approval, or attention.
	WorkspaceStatusWaiting = "waiting"
	// WorkspaceStatusIdle identifies active sessions that are currently idle.
	WorkspaceStatusIdle = "idle"
	// WorkspaceStatusHibernated identifies suspended or hibernated sessions.
	WorkspaceStatusHibernated = "hibernated"
)

// Runtime facet identifiers accepted by [WorkspacePrefs.ExcludedRuntimes],
// [WorkspacePrefs.IsRuntimeIncluded], and [WorkspacePrefs.SetRuntimeIncluded].
const (
	// WorkspaceRuntimeAgent identifies agent runtime sessions.
	WorkspaceRuntimeAgent = "agent"
	// WorkspaceRuntimeCLI identifies CLI runtime sessions.
	WorkspaceRuntimeCLI = "cli"
)

// Unread filter modes accepted by [WorkspacePrefs.UnreadFilter].
const (
	// WorkspaceUnreadAll includes both read and unread sessions.
	WorkspaceUnreadAll = ""
	// WorkspaceUnreadOnly restricts the workspace list to unread sessions.
	WorkspaceUnreadOnly = "unread"
	// WorkspaceReadOnly restricts the workspace list to already-read sessions.
	WorkspaceReadOnly = "read"
)

// Background worker filter modes accepted by [WorkspacePrefs.WorkersFilter].
const (
	// WorkspaceWorkersAll includes sessions regardless of active background worker count.
	WorkspaceWorkersAll = ""
	// WorkspaceWorkersWith restricts the list to sessions with active background workers.
	WorkspaceWorkersWith = "with"
	// WorkspaceWorkersWithout restricts the list to sessions without active background workers.
	WorkspaceWorkersWithout = "without"
)

// WorkspacePrefs stores persistent sort, filter, visibility, display, and
// section collapse preferences for a [WorkspaceSectionBar] and [WorkspaceTree].
// Its zero value selects all statuses, runtimes, and projects, turns default
// display toggles on, uses recent sort, and leaves the section expanded; the
// zero value marshals to "{}".
type WorkspacePrefs struct {
	// Sort selects the active workspace ordering mode (WorkspaceSort* constants; empty defaults to WorkspaceSortRecent).
	Sort string `json:"sort,omitempty"`
	// AttentionOnly restricts the tree to sessions requiring attention or unread review.
	AttentionOnly bool `json:"attention_only,omitempty"`
	// HideHibernated hides hibernated sessions from the workspace tree.
	HideHibernated bool `json:"hide_hibernated,omitempty"`
	// HideEmptyWorktrees omits worktree rows that contain zero visible sessions.
	HideEmptyWorktrees bool `json:"hide_empty_worktrees,omitempty"`
	// ExcludedStatuses lists WorkspaceStatus* facet identifiers hidden by status filtering.
	ExcludedStatuses []string `json:"excluded_statuses,omitempty"`
	// ExcludedRuntimes lists WorkspaceRuntime* facet identifiers hidden by runtime filtering.
	ExcludedRuntimes []string `json:"excluded_runtimes,omitempty"`
	// UnreadFilter selects the unread filter mode (WorkspaceUnread* constants).
	UnreadFilter string `json:"unread_filter,omitempty"`
	// WorkersFilter selects the background-worker filter mode (WorkspaceWorkers* constants).
	WorkersFilter string `json:"workers_filter,omitempty"`
	// HiddenProjects maps project IDs to true when hidden from the workspace view.
	HiddenProjects map[string]bool `json:"hidden_projects,omitempty"`
	// HideWorktrees flattens Git worktree rows so sessions appear directly under projects.
	HideWorktrees bool `json:"hide_worktrees,omitempty"`
	// HideWorktreeGuides hides vertical guide hairlines linking expanded worktrees to sessions.
	HideWorktreeGuides bool `json:"hide_worktree_guides,omitempty"`
	// HideWorktreeNodes hides the fixed-width host node column on worktree rows.
	HideWorktreeNodes bool `json:"hide_worktree_nodes,omitempty"`
	// HideWorkerBadges hides active background worker count badges on rows.
	HideWorkerBadges bool `json:"hide_worker_badges,omitempty"`
	// HideRuntimeTag hides session runtime tags (Agent/CLI).
	HideRuntimeTag bool `json:"hide_runtime_tag,omitempty"`
	// DisableHoverCard disables slow hover preview cards on workspace rows.
	DisableHoverCard bool `json:"disable_hover_card,omitempty"`
	// DisableReveal disables one-shot reveal sweep animations when revealing a row.
	DisableReveal bool `json:"disable_reveal,omitempty"`
	// SectionCollapsed collapses the section body when WorkspaceSectionBarOptions.Collapsible is enabled.
	SectionCollapsed bool `json:"section_collapsed,omitempty"`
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

// ActiveViewFilterCount counts session facets and hide toggles in the view menu.
// The count is independent of project visibility, quick search and AttentionOnly.
// The projects argument is unused and may be nil. See [WorkspacePrefs.HiddenProjectCount].
func (p WorkspacePrefs) ActiveViewFilterCount(projects []WorkspaceProject) int {
	return sidebarcore.Prefs(p).ActiveViewFilterCount()
}

// HasActiveFilters reports whether a session filter or attention mode is active.
// Use HiddenProjectCount to check project visibility separately.
// The projects argument is unused and may be nil. See [WorkspacePrefs.HiddenProjectCount].
func (p WorkspacePrefs) HasActiveFilters(projects []WorkspaceProject) bool {
	return sidebarcore.Prefs(p).HasActiveFilters()
}

// ClearFilters resets AttentionOnly, session facets and hide toggles. It keeps
// project visibility, sort order, display options and section collapse.
func (p *WorkspacePrefs) ClearFilters() {
	(*sidebarcore.Prefs)(p).ClearFilters()
}

// ResetView restores view-menu sort order, display toggles, visibility, hide
// toggles, and filter facets to their zero-value defaults while preserving
// AttentionOnly and SectionCollapsed.
func (p *WorkspacePrefs) ResetView() {
	(*sidebarcore.Prefs)(p).ResetView()
}
