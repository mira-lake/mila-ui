package sidebarcore

import (
	"sort"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Sort modes accepted by Prefs.Sort. The empty string resolves to SortRecent;
// SortManual preserves caller slice order verbatim.
const (
	SortRecent = "recent"
	SortName   = "name"
	SortStatus = "status"
	SortManual = "manual"
)

// Status facet identifiers accepted by Prefs.ExcludedStatuses.
const (
	StatusRunning    = "running"
	StatusWaiting    = "waiting"
	StatusIdle       = "idle"
	StatusHibernated = "hibernated"
)

// Runtime facet identifiers accepted by Prefs.ExcludedRuntimes.
const (
	RuntimeAgent = "agent"
	RuntimeCLI   = "cli"
)

// Unread filter modes accepted by Prefs.UnreadFilter.
const (
	UnreadAll  = ""
	UnreadOnly = "unread"
	ReadOnly   = "read"
)

// Background worker filter modes accepted by Prefs.WorkersFilter.
const (
	WorkersAll     = ""
	WorkersWith    = "with"
	WorkersWithout = "without"
)

// Prefs stores persistent sort, filter, visibility, display, and section
// collapse preferences for a workspace sidebar. Its zero value selects all
// statuses, runtimes, and projects, turns default display toggles on, uses
// recent sort, leaves the section expanded, and marshals to "{}".
type Prefs struct {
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

// Clone returns a deep copy of p so mutations on the copy never alias p.
// False entries in HiddenProjects are omitted and empty slices or maps
// normalize to nil, releasing any oversized backing arrays.
func (p Prefs) Clone() Prefs {
	out := p
	if len(p.ExcludedStatuses) > 0 {
		out.ExcludedStatuses = kernelbase.StringsClone(p.ExcludedStatuses)
	} else {
		out.ExcludedStatuses = nil
	}
	if len(p.ExcludedRuntimes) > 0 {
		out.ExcludedRuntimes = kernelbase.StringsClone(p.ExcludedRuntimes)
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

// UnreadMode normalizes an UnreadFilter token to UnreadOnly, ReadOnly, or
// UnreadAll.
func UnreadMode(mode string) string {
	switch mode {
	case UnreadOnly, ReadOnly:
		return mode
	default:
		return UnreadAll
	}
}

// WorkersMode normalizes a WorkersFilter token to WorkersWith, WorkersWithout,
// or WorkersAll.
func WorkersMode(mode string) string {
	switch mode {
	case WorkersWith, WorkersWithout:
		return mode
	default:
		return WorkersAll
	}
}

// EffectiveSort returns the active sort mode, resolving empty or unrecognized
// values to SortRecent.
func (p Prefs) EffectiveSort() string {
	switch p.Sort {
	case SortRecent, SortName, SortStatus, SortManual:
		return p.Sort
	default:
		return SortRecent
	}
}

// SwitchToManualSort sets Sort to SortManual and reports whether Sort changed.
func (p *Prefs) SwitchToManualSort() bool {
	if p == nil || p.Sort == SortManual {
		return false
	}
	p.Sort = SortManual
	return true
}

// ShowWorktrees reports whether Git projects render 3-level worktree rows.
func (p Prefs) ShowWorktrees() bool { return !p.HideWorktrees }

// ShowWorktreeGuides reports whether vertical guide lines render beneath
// expanded worktrees.
func (p Prefs) ShowWorktreeGuides() bool { return !p.HideWorktreeGuides }

// ShowWorktreeNodes reports whether the muted host/node column renders on
// worktree rows.
func (p Prefs) ShowWorktreeNodes() bool { return !p.HideWorktreeNodes }

// ShowWorkerBadges reports whether active background worker count badges render
// on session and worktree rows.
func (p Prefs) ShowWorkerBadges() bool { return !p.HideWorkerBadges }

// ShowRuntimeTag reports whether session runtime tags are enabled.
func (p Prefs) ShowRuntimeTag() bool { return !p.HideRuntimeTag }

// HoverEnabled reports whether slow session and worktree hover cards are enabled.
func (p Prefs) HoverEnabled() bool { return !p.DisableHoverCard }

// RevealHighlight reports whether one-shot reveal sweep highlights are enabled.
func (p Prefs) RevealHighlight() bool { return !p.DisableReveal }

// IsStatusIncluded reports whether status is currently included.
func (p Prefs) IsStatusIncluded(status string) bool {
	return !kernelbase.StringsContains(p.ExcludedStatuses, status)
}

// SetStatusIncluded includes or excludes status in ExcludedStatuses, keeping
// the slice deduplicated, canonically sorted, and nil when empty.
func (p *Prefs) SetStatusIncluded(status string, included bool) {
	if p == nil || status == "" {
		return
	}
	p.ExcludedStatuses = setExcludedFacet(p.ExcludedStatuses, status, included)
}

// IsRuntimeIncluded reports whether runtime is currently included.
func (p Prefs) IsRuntimeIncluded(runtime string) bool {
	return !kernelbase.StringsContains(p.ExcludedRuntimes, runtime)
}

// SetRuntimeIncluded includes or excludes runtime in ExcludedRuntimes, keeping
// the slice deduplicated, canonically sorted, and nil when empty.
func (p *Prefs) SetRuntimeIncluded(runtime string, included bool) {
	if p == nil || runtime == "" {
		return
	}
	p.ExcludedRuntimes = setExcludedFacet(p.ExcludedRuntimes, runtime, included)
}

func setExcludedFacet(existing []string, value string, included bool) []string {
	out := make([]string, 0, len(existing)+1)
	for _, item := range existing {
		if item == "" || (included && item == value) || kernelbase.StringsContains(out, item) {
			continue
		}
		out = append(out, item)
	}
	if !included && !kernelbase.StringsContains(out, value) {
		out = append(out, value)
	}
	if len(out) == 0 {
		return nil
	}
	sort.Strings(out)
	return out
}

// IsProjectVisible reports whether projectID is currently visible.
func (p Prefs) IsProjectVisible(projectID string) bool {
	return !p.HiddenProjects[projectID]
}

// SetProjectVisible marks projectID visible or hidden in HiddenProjects.
// Empty IDs are ignored; marking visible removes the entry and normalizes an
// empty map to nil.
func (p *Prefs) SetProjectVisible(projectID string, visible bool) {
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

func (p *Prefs) compactHiddenProjects() {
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

// HasAnyHiddenProject reports whether HiddenProjects contains any non-empty
// hidden project ID.
func (p Prefs) HasAnyHiddenProject() bool {
	for id, isHidden := range p.HiddenProjects {
		if isHidden && id != "" {
			return true
		}
	}
	return false
}

// IsPureAttentionFilter reports whether AttentionOnly is the sole active
// narrowing condition (no search query, facet narrowing, hide toggles, or
// hidden projects).
func (p Prefs) IsPureAttentionFilter(searchQuery string) bool {
	return p.AttentionOnly &&
		strings.TrimSpace(searchQuery) == "" &&
		p.ActiveFacetCount() == 0 &&
		!p.HideHibernated &&
		!p.HideEmptyWorktrees &&
		!p.HasAnyHiddenProject()
}

// HiddenProjectCount returns how many projects reported by projectIDAt are
// currently hidden by HiddenProjects without copying the caller slice.
func (p Prefs) HiddenProjectCount(projectCount int, projectIDAt func(int) string) int {
	if len(p.HiddenProjects) == 0 || projectCount <= 0 || projectIDAt == nil {
		return 0
	}
	n := 0
	for i := range projectCount {
		if !p.IsProjectVisible(projectIDAt(i)) {
			n++
		}
	}
	return n
}

// ShowAllProjects marks every project reported by projectIDAt visible and
// normalizes an empty HiddenProjects map to nil.
func (p *Prefs) ShowAllProjects(projectCount int, projectIDAt func(int) string) {
	if p == nil || len(p.HiddenProjects) == 0 {
		return
	}
	if projectCount > 0 && projectIDAt != nil {
		for i := range projectCount {
			if id := projectIDAt(i); id != "" {
				delete(p.HiddenProjects, id)
			}
		}
	}
	p.compactHiddenProjects()
}

// PruneHiddenProjects removes HiddenProjects entries whose project ID is absent
// from projectIDAt (along with false or empty entries), normalizing an empty
// map to nil.
func (p *Prefs) PruneHiddenProjects(projectCount int, projectIDAt func(int) string) {
	if p == nil || len(p.HiddenProjects) == 0 {
		return
	}
	if projectCount <= 0 || projectIDAt == nil {
		p.HiddenProjects = nil
		return
	}
	present := make(map[string]struct{}, projectCount)
	for i := range projectCount {
		if id := projectIDAt(i); id != "" {
			present[id] = struct{}{}
		}
	}
	for id, isHidden := range p.HiddenProjects {
		if !isHidden || id == "" {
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
func (p Prefs) ActiveFacetCount() int {
	n := 0
	if !p.IsStatusIncluded(StatusRunning) ||
		!p.IsStatusIncluded(StatusWaiting) ||
		!p.IsStatusIncluded(StatusIdle) ||
		!p.IsStatusIncluded(StatusHibernated) {
		n++
	}
	if !p.IsRuntimeIncluded(RuntimeAgent) || !p.IsRuntimeIncluded(RuntimeCLI) {
		n++
	}
	if p.UnreadFilter == UnreadOnly || p.UnreadFilter == ReadOnly {
		n++
	}
	if p.WorkersFilter == WorkersWith || p.WorkersFilter == WorkersWithout {
		n++
	}
	return n
}

// ActiveViewFilterCount reports the total number of active view-menu filter
// conditions (facet dimensions, hide toggles, and hidden projects), excluding
// quick search and AttentionOnly.
func (p Prefs) ActiveViewFilterCount(projectCount int, projectIDAt func(int) string) int {
	n := p.ActiveFacetCount()
	if p.HideHibernated {
		n++
	}
	if p.HideEmptyWorktrees && p.ShowWorktrees() {
		n++
	}
	if p.HiddenProjectCount(projectCount, projectIDAt) > 0 {
		n++
	}
	return n
}

// HasActiveFilters reports whether any persistent filter (AttentionOnly, filter
// facets, hide toggles, or hidden projects) is currently active.
func (p Prefs) HasActiveFilters(projectCount int, projectIDAt func(int) string) bool {
	return p.AttentionOnly || p.ActiveViewFilterCount(projectCount, projectIDAt) > 0
}

// ClearFilters resets AttentionOnly, filter facets, hide toggles, and
// HiddenProjects while preserving Sort, display toggles, and SectionCollapsed.
func (p *Prefs) ClearFilters() {
	if p == nil {
		return
	}
	p.AttentionOnly = false
	p.HideHibernated = false
	p.HideEmptyWorktrees = false
	p.ExcludedStatuses = nil
	p.ExcludedRuntimes = nil
	p.UnreadFilter = UnreadAll
	p.WorkersFilter = WorkersAll
	p.HiddenProjects = nil
}

// ResetView restores view-menu sort order, display toggles, visibility, hide
// toggles, and filter facets to zero-value defaults while preserving
// AttentionOnly and SectionCollapsed.
func (p *Prefs) ResetView() {
	if p == nil {
		return
	}
	p.Sort = ""
	p.HideHibernated = false
	p.HideEmptyWorktrees = false
	p.ExcludedStatuses = nil
	p.ExcludedRuntimes = nil
	p.UnreadFilter = UnreadAll
	p.WorkersFilter = WorkersAll
	p.HiddenProjects = nil
	p.HideWorktrees = false
	p.HideWorktreeGuides = false
	p.HideWorktreeNodes = false
	p.HideWorkerBadges = false
	p.HideRuntimeTag = false
	p.DisableHoverCard = false
	p.DisableReveal = false
}

// DisplayControls selects which optional view-menu display switches and
// visibility toggles are exposed by the section toolbar.
type DisplayControls struct {
	Worktrees       bool
	WorktreeGuides  bool
	WorktreeNodes   bool
	WorkerBadges    bool
	RuntimeTag      bool
	HoverCard       bool
	RevealHighlight bool
}

// DisplayProps counts the enabled visibility properties and how many of them
// are currently visible under prefs.
func (dc DisplayControls) DisplayProps(prefs Prefs) (total, visible int) {
	check := func(enabled, shown bool) {
		if !enabled {
			return
		}
		total++
		if shown {
			visible++
		}
	}
	check(dc.WorktreeGuides, prefs.ShowWorktreeGuides())
	check(dc.WorktreeNodes, prefs.ShowWorktreeNodes())
	check(dc.WorkerBadges, prefs.ShowWorkerBadges())
	check(dc.RuntimeTag, prefs.ShowRuntimeTag())
	check(dc.HoverCard, prefs.HoverEnabled())
	return total, visible
}

// ShowAllDisplayProps enables all visibility properties managed by dc on prefs.
func (dc DisplayControls) ShowAllDisplayProps(prefs *Prefs) {
	if prefs == nil {
		return
	}
	if dc.WorktreeGuides {
		prefs.HideWorktreeGuides = false
	}
	if dc.WorktreeNodes {
		prefs.HideWorktreeNodes = false
	}
	if dc.WorkerBadges {
		prefs.HideWorkerBadges = false
	}
	if dc.RuntimeTag {
		prefs.HideRuntimeTag = false
	}
	if dc.HoverCard {
		prefs.DisableHoverCard = false
	}
}

// IsModified reports whether any display switch or visibility property managed
// by dc differs from its default enabled state.
func (dc DisplayControls) IsModified(prefs Prefs) bool {
	if dc.Worktrees && !prefs.ShowWorktrees() {
		return true
	}
	if dc.RevealHighlight && !prefs.RevealHighlight() {
		return true
	}
	total, visible := dc.DisplayProps(prefs)
	return total > 0 && visible < total
}

// IsViewModified reports whether the view menu differs from factory defaults.
func (dc DisplayControls) IsViewModified(prefs Prefs, activeFilters int) bool {
	return (prefs.Sort == SortName || prefs.Sort == SortStatus) ||
		activeFilters > 0 ||
		dc.IsModified(prefs)
}

// ResetControlledView restores sort order, filter facets, hidden projects, hide
// toggles, and the display controls enabled in dc without changing unmanaged
// display flags, AttentionOnly, or SectionCollapsed.
func (dc DisplayControls) ResetControlledView(prefs *Prefs) {
	if prefs == nil {
		return
	}
	prefs.Sort = ""
	if dc.Worktrees {
		prefs.HideWorktrees = false
	}
	if dc.RevealHighlight {
		prefs.DisableReveal = false
	}
	dc.ShowAllDisplayProps(prefs)
	prefs.HideHibernated = false
	prefs.HideEmptyWorktrees = false
	prefs.ExcludedStatuses = nil
	prefs.ExcludedRuntimes = nil
	prefs.UnreadFilter = UnreadAll
	prefs.WorkersFilter = WorkersAll
	prefs.HiddenProjects = nil
}

// ApplyViewMenuAction applies one view-menu item action ID to prefs. It
// reports whether prefs changed and returns non-empty hostAction for external
// host commands ("act-expand-all", "act-mark-all-read", "act-open-settings").
func ApplyViewMenuAction(prefs *Prefs, id string) (changed bool, hostAction string) {
	if prefs == nil {
		return false, ""
	}
	switch id {
	case "sort-recent":
		if prefs.Sort != "" && prefs.Sort != SortRecent {
			prefs.Sort = ""
			return true, ""
		}
		return false, ""
	case "sort-name":
		if prefs.Sort != SortName {
			prefs.Sort = SortName
			return true, ""
		}
		return false, ""
	case "sort-status":
		if prefs.Sort != SortStatus {
			prefs.Sort = SortStatus
			return true, ""
		}
		return false, ""
	case "f-st-run":
		prefs.SetStatusIncluded(StatusRunning, !prefs.IsStatusIncluded(StatusRunning))
		return true, ""
	case "f-st-wait":
		prefs.SetStatusIncluded(StatusWaiting, !prefs.IsStatusIncluded(StatusWaiting))
		return true, ""
	case "f-st-idle":
		prefs.SetStatusIncluded(StatusIdle, !prefs.IsStatusIncluded(StatusIdle))
		return true, ""
	case "f-st-hib":
		prefs.SetStatusIncluded(StatusHibernated, !prefs.IsStatusIncluded(StatusHibernated))
		return true, ""
	case "f-rt-agent":
		prefs.SetRuntimeIncluded(RuntimeAgent, !prefs.IsRuntimeIncluded(RuntimeAgent))
		return true, ""
	case "f-rt-cli":
		prefs.SetRuntimeIncluded(RuntimeCLI, !prefs.IsRuntimeIncluded(RuntimeCLI))
		return true, ""
	case "f-unread-yes":
		if UnreadMode(prefs.UnreadFilter) == UnreadAll {
			prefs.UnreadFilter = ReadOnly
		} else {
			prefs.UnreadFilter = UnreadAll
		}
		return true, ""
	case "f-unread-no":
		if UnreadMode(prefs.UnreadFilter) == UnreadAll {
			prefs.UnreadFilter = UnreadOnly
		} else {
			prefs.UnreadFilter = UnreadAll
		}
		return true, ""
	case "f-workers-yes":
		if WorkersMode(prefs.WorkersFilter) == WorkersAll {
			prefs.WorkersFilter = WorkersWithout
		} else {
			prefs.WorkersFilter = WorkersAll
		}
		return true, ""
	case "f-workers-no":
		if WorkersMode(prefs.WorkersFilter) == WorkersAll {
			prefs.WorkersFilter = WorkersWith
		} else {
			prefs.WorkersFilter = WorkersAll
		}
		return true, ""
	case "vis-guides":
		prefs.HideWorktreeGuides = !prefs.HideWorktreeGuides
		return true, ""
	case "vis-nodes":
		prefs.HideWorktreeNodes = !prefs.HideWorktreeNodes
		return true, ""
	case "vis-workers":
		prefs.HideWorkerBadges = !prefs.HideWorkerBadges
		return true, ""
	case "vis-runtime":
		prefs.HideRuntimeTag = !prefs.HideRuntimeTag
		return true, ""
	case "vis-hover":
		prefs.DisableHoverCard = !prefs.DisableHoverCard
		return true, ""
	case "sw-worktrees":
		prefs.HideWorktrees = !prefs.HideWorktrees
		return true, ""
	case "sw-hide-hib":
		prefs.HideHibernated = !prefs.HideHibernated
		return true, ""
	case "sw-hide-empty":
		prefs.HideEmptyWorktrees = !prefs.HideEmptyWorktrees
		return true, ""
	case "sw-reveal-highlight":
		prefs.DisableReveal = !prefs.DisableReveal
		return true, ""
	case "act-expand-all", "act-mark-all-read", "act-open-settings":
		return false, id
	default:
		if projID, ok := strings.CutPrefix(id, "proj-vis:"); ok && projID != "" {
			prefs.SetProjectVisible(projID, !prefs.IsProjectVisible(projID))
			return true, ""
		}
		return false, ""
	}
}
