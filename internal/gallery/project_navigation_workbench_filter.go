package gallery

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
)

func (d *navWorkbenchDemo) sortLabel(locale string) string {
	switch d.SortMode {
	case "name":
		return navWorkbenchCopy(locale, "SortName")
	case "status":
		return navWorkbenchCopy(locale, "SortStatus")
	default:
		return navWorkbenchCopy(locale, "SortRecent")
	}
}

func (d *navWorkbenchDemo) projectVisiblePtr(projectID string) *bool {
	if d.ProjectVisible == nil {
		d.ProjectVisible = make(map[string]*bool)
	}
	ptr := d.ProjectVisible[projectID]
	if ptr == nil {
		v := true
		ptr = &v
		d.ProjectVisible[projectID] = ptr
	}
	return ptr
}

func (d *navWorkbenchDemo) isProjectVisible(projectID string) bool {
	if d.ProjectVisible == nil {
		return true
	}
	if ptr := d.ProjectVisible[projectID]; ptr != nil {
		return *ptr
	}
	return true
}

func (d *navWorkbenchDemo) hiddenProjectCount() int {
	n := 0
	for i := range d.Projects {
		if !d.isProjectVisible(d.Projects[i].ID) {
			n++
		}
	}
	return n
}

func (d *navWorkbenchDemo) showAllProjects() {
	for i := range d.Projects {
		*d.projectVisiblePtr(d.Projects[i].ID) = true
	}
}

func (d *navWorkbenchDemo) visibleDisplayPropCount() int {
	n := 0
	for _, on := range []bool{d.ShowWorktreeGuides, d.ShowWorktreeNodes, d.ShowWorkerBadges, d.ShowRuntimeTag, d.HoverEnabled} {
		if on {
			n++
		}
	}
	return n
}

func (d *navWorkbenchDemo) showAllDisplayProps() {
	d.ShowWorktreeGuides = true
	d.ShowWorktreeNodes = true
	d.ShowWorkerBadges = true
	d.ShowRuntimeTag = true
	d.HoverEnabled = true
}

func (d *navWorkbenchDemo) activeFacetCount() int {
	n := 0
	if !d.FilterStatRunning || !d.FilterStatWaiting || !d.FilterStatIdle || !d.FilterStatHibernated {
		n++
	}
	if !d.FilterTypeAgent || !d.FilterTypeCLI {
		n++
	}
	if !d.FilterUnreadYes || !d.FilterUnreadNo {
		n++
	}
	if !d.FilterWorkersYes || !d.FilterWorkersNo {
		n++
	}
	return n
}

func (d *navWorkbenchDemo) activeViewFilterCount() int {
	n := d.activeFacetCount()
	if d.HideHibernated {
		n++
	}
	if d.HideEmptyWorktrees && d.ShowWorktrees {
		n++
	}
	if d.hiddenProjectCount() > 0 {
		n++
	}
	return n
}

func (d *navWorkbenchDemo) isViewMenuModified() bool {
	return (d.SortMode != "" && d.SortMode != "recent") ||
		d.activeViewFilterCount() > 0 ||
		!d.ShowWorktrees || d.visibleDisplayPropCount() < 5
}

func (d *navWorkbenchDemo) resetViewMenu(locale string) {
	d.SortMode = "recent"
	d.ShowWorktrees = true
	d.showAllDisplayProps()
	d.applyDefaultFilters()
	d.LastEvent = navWorkbenchCopy(locale, "EventViewReset")
}

func (d *navWorkbenchDemo) clearFilters() {
	d.SearchQuery = ""
	d.SearchOpen = false
	d.applyDefaultFilters()
}

func (d *navWorkbenchDemo) expandAllWorktrees(locale string) {
	for pi := range d.Projects {
		d.Projects[pi].Expanded = true
		for wi := range d.Projects[pi].Worktrees {
			d.Projects[pi].Worktrees[wi].Expanded = true
		}
	}
	for _, ptr := range d.FilterOpenOverrides {
		if ptr != nil {
			*ptr = true
		}
	}
	d.LastEvent = navWorkbenchCopy(locale, "EventExpandedAll")
}

func (d *navWorkbenchDemo) hasUnreadSessions() bool {
	for pi := range d.Projects {
		for _, s := range d.Projects[pi].Sessions {
			if status.SessionHasUnread(s.Status.Tone, s.Status.Unread) {
				return true
			}
		}
		for wi := range d.Projects[pi].Worktrees {
			for _, s := range d.Projects[pi].Worktrees[wi].Sessions {
				if status.SessionHasUnread(s.Status.Tone, s.Status.Unread) {
					return true
				}
			}
		}
	}
	return false
}

func (d *navWorkbenchDemo) markAllSessionsRead(locale string) {
	for pi := range d.Projects {
		for si := range d.Projects[pi].Sessions {
			d.Projects[pi].Sessions[si].Status.Unread = false
		}
		for wi := range d.Projects[pi].Worktrees {
			for si := range d.Projects[pi].Worktrees[wi].Sessions {
				d.Projects[pi].Worktrees[wi].Sessions[si].Status.Unread = false
			}
		}
	}
	d.LastEvent = navWorkbenchCopy(locale, "EventMarkedAllRead")
}

func (d *navWorkbenchDemo) findWorktreeByID(wtID string) *sidebar.WorkspaceWorktree {
	for pi := range d.Projects {
		for wi := range d.Projects[pi].Worktrees {
			if d.Projects[pi].Worktrees[wi].ID == wtID {
				return &d.Projects[pi].Worktrees[wi]
			}
		}
	}
	return nil
}

func (d *navWorkbenchDemo) canSafelyRemoveWorktree(wt *sidebar.WorkspaceWorktree, meta *navWorkbenchWorktreeMeta) bool {
	if wt == nil || wt.Primary {
		return false
	}
	if meta != nil && (meta.Locked || meta.DirtyFiles > 0 || meta.UnmergedCommits > 0) {
		return false
	}
	return workbenchWorktreeRunningCount(*wt) == 0
}

func (d *navWorkbenchDemo) filterSignature(query string) string {
	return fmt.Sprintf("%s|%t%t%t%t|%t%t|%t%t|%t%t",
		query,
		d.FilterStatRunning, d.FilterStatWaiting, d.FilterStatIdle, d.FilterStatHibernated,
		d.FilterTypeAgent, d.FilterTypeCLI,
		d.FilterUnreadYes, d.FilterUnreadNo,
		d.FilterWorkersYes, d.FilterWorkersNo,
	)
}

func (d *navWorkbenchDemo) filterOpenPtr(key string) *bool {
	if d.FilterOpenOverrides == nil {
		d.FilterOpenOverrides = make(map[string]*bool)
	}
	ptr := d.FilterOpenOverrides[key]
	if ptr == nil {
		v := true
		ptr = &v
		d.FilterOpenOverrides[key] = ptr
	}
	return ptr
}

func (d *navWorkbenchDemo) sessionMatches(sess sidebar.WorkspaceSession, projLabel, branch, query string) bool {
	if query != "" {
		hit := strings.Contains(strings.ToLower(sess.Title), query) ||
			strings.Contains(strings.ToLower(branch), query) ||
			strings.Contains(strings.ToLower(projLabel), query)
		if !hit {
			return false
		}
	}
	if d.HideHibernated && sess.Status.Tone == status.SessionHibernated {
		return false
	}
	switch sess.Status.Tone {
	case status.SessionRunning:
		if !d.FilterStatRunning {
			return false
		}
	case status.SessionWaiting, status.SessionInterrupting:
		if !d.FilterStatWaiting {
			return false
		}
	case status.SessionIdle, status.SessionUnread:
		if !d.FilterStatIdle {
			return false
		}
	case status.SessionHibernated:
		if !d.FilterStatHibernated {
			return false
		}
	default:
		if !d.FilterStatRunning && !d.FilterStatWaiting && !d.FilterStatIdle && !d.FilterStatHibernated {
			return false
		}
	}
	if sess.Runtime == status.RuntimeCLI {
		if !d.FilterTypeCLI {
			return false
		}
	} else if !d.FilterTypeAgent {
		return false
	}
	unread := status.SessionHasUnread(sess.Status.Tone, sess.Status.Unread)
	if unread && !d.FilterUnreadYes {
		return false
	}
	if !unread && !d.FilterUnreadNo {
		return false
	}
	hasWorkers := sess.ActiveWorkers > 0
	if hasWorkers && !d.FilterWorkersYes {
		return false
	}
	if !hasWorkers && !d.FilterWorkersNo {
		return false
	}
	return true
}

func workbenchSessionToneRank(tone status.SessionTone, unread bool) int {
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

func sortWorkbenchSessions(sessions []sidebar.WorkspaceSession, mode string) []sidebar.WorkspaceSession {
	if mode == "" || mode == "recent" || len(sessions) <= 1 {
		return sessions
	}
	out := slices.Clone(sessions)
	slices.SortStableFunc(out, func(a, b sidebar.WorkspaceSession) int {
		switch mode {
		case "name":
			return cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
		case "status":
			ra := workbenchSessionToneRank(a.Status.Tone, a.Status.Unread)
			rb := workbenchSessionToneRank(b.Status.Tone, b.Status.Unread)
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

// visibleProjects projects d.Projects through active search, filter, visibility,
// and sort criteria. Unfiltered rows bind directly back to authoritative
// Expanded flags; search/facet matches bind to persistent FilterOpenOverrides
// so collapsing a matched group persists while the filter is active and
// restores the original unfiltered state when cleared.
func (d *navWorkbenchDemo) visibleProjects() ([]sidebar.WorkspaceProject, bool) {
	query := strings.ToLower(strings.TrimSpace(d.SearchQuery))
	revealMatches := query != "" || d.activeFacetCount() > 0
	if revealMatches {
		if sig := d.filterSignature(query); sig != d.lastFilterSig {
			clear(d.FilterOpenOverrides)
			d.lastFilterSig = sig
		}
	} else if d.lastFilterSig != "" {
		clear(d.FilterOpenOverrides)
		d.lastFilterSig = ""
	}
	sessionFilter := revealMatches || d.HideHibernated
	hideEmpty := d.HideEmptyWorktrees && d.ShowWorktrees
	projectHidden := d.hiddenProjectCount() > 0
	filtering := sessionFilter || hideEmpty || projectHidden
	if !filtering && (d.SortMode == "" || d.SortMode == "recent") {
		return d.Projects, false
	}
	out := make([]sidebar.WorkspaceProject, 0, len(d.Projects))
	for pi := range d.Projects {
		origP := &d.Projects[pi]
		if !d.isProjectVisible(origP.ID) {
			continue
		}
		proj := *origP
		proj.Open = &origP.Expanded
		if len(origP.Worktrees) > 0 {
			proj.Worktrees = nil
			for wi := range origP.Worktrees {
				origW := &origP.Worktrees[wi]
				if hideEmpty && len(origW.Sessions) == 0 {
					continue
				}
				wt := *origW
				wt.Open = &origW.Expanded
				wtBranchMatch := query != "" && d.activeFacetCount() == 0 && !d.HideHibernated &&
					strings.Contains(strings.ToLower(origW.Branch), query)
				var matched []sidebar.WorkspaceSession
				for _, s := range origW.Sessions {
					if !sessionFilter || wtBranchMatch || d.sessionMatches(s, origP.Label, origW.Branch, query) {
						matched = append(matched, s)
					}
				}
				if hideEmpty && len(matched) == 0 {
					continue
				}
				if !revealMatches || wtBranchMatch || len(matched) > 0 {
					wt.Sessions = sortWorkbenchSessions(matched, d.SortMode)
					if revealMatches && len(wt.Sessions) > 0 {
						wt.Open = d.filterOpenPtr("w:" + origW.ID)
					}
					proj.Worktrees = append(proj.Worktrees, wt)
				}
			}
			if !filtering || len(proj.Worktrees) > 0 {
				if revealMatches {
					proj.Open = d.filterOpenPtr("p:" + origP.ID)
				}
				out = append(out, proj)
			}
			continue
		}
		var matched []sidebar.WorkspaceSession
		for _, s := range origP.Sessions {
			if !sessionFilter || d.sessionMatches(s, origP.Label, "", query) {
				matched = append(matched, s)
			}
		}
		if !sessionFilter || len(matched) > 0 {
			proj.Sessions = sortWorkbenchSessions(matched, d.SortMode)
			if revealMatches {
				proj.Open = d.filterOpenPtr("p:" + origP.ID)
			}
			out = append(out, proj)
		}
	}
	return out, filtering
}

func workbenchWorktreeRunningCount(wt sidebar.WorkspaceWorktree) int {
	n := 0
	for _, s := range wt.Sessions {
		if !s.Exiting && (s.Status.Tone == status.SessionRunning || s.Status.Tone == status.SessionInterrupting) {
			n++
		}
	}
	return n
}
