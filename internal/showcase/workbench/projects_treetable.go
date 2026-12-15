package workbench

import (
	"strings"

	"github.com/mira-lake/mila-ui/ui/treetable"
)

func (s *projectManagerState) filterProjectsByScope(projects []projectRecord, scope, query string) []projectRecord {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]projectRecord, 0, len(projects))
	for _, p := range projects {
		keepUndo, targetHidden := s.keepRowForHideUndo(p.ID)
		keepJustHid := keepUndo && targetHidden
		keepJustRestored := keepUndo && !targetHidden

		switch scope {
		case projectFilterGlobal:
			if p.Scope != projectScopeGlobal || (p.Hidden && !keepJustHid) {
				continue
			}
		case projectFilterSingle:
			if p.Scope != projectScopeSingleNode || (p.Hidden && !keepJustHid) {
				continue
			}
		case projectFilterHidden:
			if !p.Hidden && !keepJustRestored {
				continue
			}
		default:
			if p.Hidden && !keepJustHid && (q == "" || !matchesProjectQuery(p, q)) {
				continue
			}
		}
		if q != "" && !matchesProjectQuery(p, q) {
			continue
		}
		out = append(out, p)
	}
	return out
}

func matchesProjectQuery(p projectRecord, q string) bool {
	if strings.Contains(strings.ToLower(p.Name), q) ||
		strings.Contains(strings.ToLower(p.Prefix), q) ||
		strings.Contains(strings.ToLower(p.RemoteURL), q) ||
		strings.Contains(strings.ToLower(p.PinnedNodeID), q) {
		return true
	}
	return projectNodeMatchesQuery(p, q)
}

func projectNodeMatchesQuery(p projectRecord, q string) bool {
	for _, b := range p.Nodes {
		if !b.Materialized || strings.TrimSpace(b.Path) == "" {
			continue
		}
		if strings.Contains(strings.ToLower(b.NodeID), q) ||
			strings.Contains(strings.ToLower(b.Path), q) {
			return true
		}
	}
	return false
}

func projectSyncSortRank(p projectRecord) int {
	if p.Kind != projectKindGit {
		return 3
	}
	for _, b := range p.Nodes {
		if !b.Materialized || strings.TrimSpace(b.Path) == "" {
			continue
		}
		if b.AheadOfRemote > 0 || b.BehindRemote > 0 || b.DirtyFiles > 0 {
			return 0
		}
	}
	return 1
}

func bindingSyncSortRank(b projectNodeBinding) int {
	if b.AheadOfRemote > 0 || b.BehindRemote > 0 || b.DirtyFiles > 0 {
		return 0
	}
	return 1
}

func (s *projectManagerState) syncTree(projects []projectRecord, locale string) bool {
	scope := s.effectiveFilterScope()
	q := strings.ToLower(strings.TrimSpace(s.Query))
	queryChanged := q != s.cachedQuery
	scopeChanged := scope != s.cachedScope
	localeChanged := locale != s.cachedLocale

	if scopeChanged {
		s.resetActiveHideUndos()
	}

	var keepIDs []string
	for _, p := range projects {
		if keep, _ := s.keepRowForHideUndo(p.ID); keep {
			keepIDs = append(keepIDs, p.ID)
		}
	}

	if s.tree != nil && !queryChanged && !scopeChanged && !localeChanged &&
		stringSlicesEqual(keepIDs, s.cachedKeepUndo) &&
		projectRecordsEqual(projects, s.cachedProjects) {
		return false
	}

	filtered := s.filterProjectsByScope(projects, scope, q)
	rowsMeta := make(map[string]projectTreeRowMeta, len(filtered)*3)
	treeRows := make([]treetable.TreeTableRow, 0, len(filtered))
	autoExpandIDs := make([]string, 0, len(filtered))

	for _, proj := range filtered {
		projRowID := "proj:" + proj.ID
		mat := proj.materializedBindings()
		matCount := len(mat)
		wtCount := proj.totalWorktreeCount()
		scopeRank := 1
		if proj.Scope == projectScopeGlobal {
			scopeRank = 0
		}

		snap := s.rows[projRowID].project
		if snap == nil || !projectRecordEqual(*snap, proj) {
			cp := proj.clone()
			snap = &cp
		}
		rowsMeta[projRowID] = projectTreeRowMeta{
			kind:              projectTreeRowProject,
			project:           snap,
			materializedCount: matCount,
			worktreeCount:     wtCount,
			syncRank:          projectSyncSortRank(proj),
			scopeRank:         scopeRank,
			sortName:          strings.ToLower(proj.Name),
		}

		var children []treetable.TreeTableRow
		if proj.Scope == projectScopeGlobal && matCount > 0 {
			children = make([]treetable.TreeTableRow, 0, matCount)
			for _, b := range mat {
				nodeRowID := "node:" + proj.ID + ":" + b.NodeID
				rowsMeta[nodeRowID] = projectTreeRowMeta{
					kind:              projectTreeRowNode,
					project:           snap,
					binding:           b,
					materializedCount: matCount,
					worktreeCount:     len(b.Worktrees),
					syncRank:          bindingSyncSortRank(b),
					scopeRank:         0,
					sortName:          strings.ToLower(b.NodeID),
				}
				children = append(children, treetable.TreeTableRow{
					ID:    nodeRowID,
					Label: b.NodeID + " · " + b.Path,
				})
			}
			if q != "" && projectNodeMatchesQuery(proj, q) {
				autoExpandIDs = append(autoExpandIDs, projRowID)
			}
		}

		treeRows = append(treeRows, treetable.TreeTableRow{
			ID:       projRowID,
			Label:    proj.Name,
			Children: children,
		})
	}

	if s.tree == nil {
		st, err := treetable.NewTreeTableState(treeRows)
		if err != nil {
			return false
		}
		s.tree = st
	} else {
		if err := s.tree.ReplaceRows(treeRows); err != nil {
			return false
		}
	}

	if queryChanged {
		if q == "" {
			for id := range s.autoExpanded {
				s.tree.SetExpanded(id, false)
			}
			clear(s.autoExpanded)
		} else {
			if s.autoExpanded == nil {
				s.autoExpanded = make(map[string]bool)
			}
			for _, id := range autoExpandIDs {
				if !s.tree.IsExpanded(id) {
					s.tree.SetExpanded(id, true)
					s.autoExpanded[id] = true
				}
			}
		}
	} else if q != "" && len(autoExpandIDs) > 0 {
		for _, id := range autoExpandIDs {
			if s.autoExpanded == nil {
				s.autoExpanded = make(map[string]bool)
			}
			if !s.tree.IsExpanded(id) && !s.autoExpanded[id] {
				s.tree.SetExpanded(id, true)
				s.autoExpanded[id] = true
			}
		}
	}

	s.rows = rowsMeta
	s.cachedProjects = cloneProjectRecords(projects)
	s.cachedQuery = q
	s.cachedScope = scope
	s.cachedLocale = locale
	s.cachedKeepUndo = keepIDs
	return true
}
