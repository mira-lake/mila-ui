package sidebar

type workspaceSiblingList struct {
	kind      workspaceDragKind
	projects  []WorkspaceProject
	worktrees []WorkspaceWorktree
	sessions  []WorkspaceSession
}

func (l workspaceSiblingList) len() int {
	switch l.kind {
	case workspaceDragProject:
		return len(l.projects)
	case workspaceDragWorktree:
		return len(l.worktrees)
	case workspaceDragSession:
		return len(l.sessions)
	default:
		return 0
	}
}

func (l workspaceSiblingList) idAt(i int) string {
	switch l.kind {
	case workspaceDragProject:
		return l.projects[i].ID
	case workspaceDragWorktree:
		return l.worktrees[i].ID
	case workspaceDragSession:
		return l.sessions[i].ID
	default:
		return ""
	}
}

func (l workspaceSiblingList) eligibleAt(i int) bool {
	switch l.kind {
	case workspaceDragProject:
		return !l.projects[i].Disabled
	case workspaceDragWorktree:
		return !l.worktrees[i].Disabled
	case workspaceDragSession:
		return workspaceSessionInteractive(false, &l.sessions[i])
	default:
		return false
	}
}

// workspaceResolveSiblingList locates the exact unique, enabled, and open
// container for scope. Ambiguous empty or duplicate container IDs fail cleanly
// so drags never target an unaddressable host callback.
func workspaceResolveSiblingList(
	projects []WorkspaceProject,
	treeDisabled, showWorktrees bool,
	scope workspaceDragScope,
) (workspaceSiblingList, bool) {
	if treeDisabled {
		return workspaceSiblingList{}, false
	}
	switch scope.kind {
	case workspaceDragProject:
		if len(projects) <= 1 {
			return workspaceSiblingList{}, false
		}
		return workspaceSiblingList{kind: workspaceDragProject, projects: projects}, true

	case workspaceDragWorktree:
		if !showWorktrees || scope.projectID == "" {
			return workspaceSiblingList{}, false
		}
		var proj *WorkspaceProject
		for pi := range projects {
			if projects[pi].ID == scope.projectID {
				if proj != nil {
					return workspaceSiblingList{}, false // duplicate project ID
				}
				proj = &projects[pi]
			}
		}
		if proj == nil || proj.Disabled || !*workspaceProjectOpen(proj) || len(proj.Worktrees) <= 1 {
			return workspaceSiblingList{}, false
		}
		return workspaceSiblingList{kind: workspaceDragWorktree, worktrees: proj.Worktrees}, true

	case workspaceDragSession:
		if scope.projectID == "" {
			return workspaceSiblingList{}, false
		}
		var proj *WorkspaceProject
		for pi := range projects {
			if projects[pi].ID == scope.projectID {
				if proj != nil {
					return workspaceSiblingList{}, false // duplicate project ID
				}
				proj = &projects[pi]
			}
		}
		if proj == nil || proj.Disabled || !*workspaceProjectOpen(proj) {
			return workspaceSiblingList{}, false
		}
		if !scope.hasWorktree {
			if len(proj.Worktrees) > 0 || len(proj.Sessions) <= 1 {
				return workspaceSiblingList{}, false
			}
			return workspaceSiblingList{kind: workspaceDragSession, sessions: proj.Sessions}, true
		}
		if scope.worktreeID == "" {
			// A worktree with an empty ID cannot be addressed safely because
			// OnReorderSession reserves "" for direct project sessions.
			return workspaceSiblingList{}, false
		}
		var wt *WorkspaceWorktree
		for wi := range proj.Worktrees {
			if proj.Worktrees[wi].ID == scope.worktreeID {
				if wt != nil {
					return workspaceSiblingList{}, false // duplicate worktree ID
				}
				wt = &proj.Worktrees[wi]
			}
		}
		if wt == nil || wt.Disabled || len(wt.Sessions) <= 1 {
			return workspaceSiblingList{}, false
		}
		if showWorktrees && !*workspaceWorktreeOpen(wt) {
			return workspaceSiblingList{}, false
		}
		return workspaceSiblingList{kind: workspaceDragSession, sessions: wt.Sessions}, true
	}
	return workspaceSiblingList{}, false
}

// workspaceCaptureSiblingSnapshot fills dst with the current sibling IDs for
// scope on press-start, reusing dst's backing capacity.
func workspaceCaptureSiblingSnapshot(
	dst []string,
	projects []WorkspaceProject,
	treeDisabled, showWorktrees bool,
	scope workspaceDragScope,
	itemID string,
) (snapshot []string, curIdx int, eligible bool) {
	if itemID == "" {
		return dst[:0], -1, false
	}
	list, ok := workspaceResolveSiblingList(projects, treeDisabled, showWorktrees, scope)
	if !ok {
		return dst[:0], -1, false
	}
	n := list.len()
	if cap(dst) < n {
		dst = make([]string, n)
	} else {
		dst = dst[:n]
	}
	curIdx = -1
	matches := 0
	for i := 0; i < n; i++ {
		id := list.idAt(i)
		dst[i] = id
		if id == itemID {
			matches++
			curIdx = i
			eligible = list.eligibleAt(i)
		}
	}
	if matches != 1 {
		return dst[:0], -1, false
	}
	return dst, curIdx, eligible
}

// workspaceVerifySiblings checks in place (zero allocations) that scope is
// still open/unambiguous, sibling IDs match expected element-for-element, and
// itemID remains uniquely present and eligible.
func workspaceVerifySiblings(
	projects []WorkspaceProject,
	treeDisabled, showWorktrees bool,
	scope workspaceDragScope,
	itemID string,
	expected []string,
) (curIdx int, eligible bool) {
	if itemID == "" || len(expected) <= 1 {
		return -1, false
	}
	list, ok := workspaceResolveSiblingList(projects, treeDisabled, showWorktrees, scope)
	if !ok || list.len() != len(expected) {
		return -1, false
	}
	curIdx = -1
	matches := 0
	for i := range expected {
		id := list.idAt(i)
		if id != expected[i] {
			return -1, false
		}
		if id == itemID {
			matches++
			curIdx = i
			eligible = list.eligibleAt(i)
		}
	}
	if matches != 1 {
		return -1, false
	}
	return curIdx, eligible
}

type workspacePostCommitOutcome uint8

const (
	workspacePostCommitMismatch workspacePostCommitOutcome = iota
	workspacePostCommitDeclined
	workspacePostCommitAccepted
)

func workspaceExpectedMovedID(snapshot []string, from, to, idx int) string {
	if from < to {
		switch {
		case idx < from || idx > to:
			return snapshot[idx]
		case idx == to:
			return snapshot[from]
		default:
			return snapshot[idx+1]
		}
	}
	switch {
	case idx < to || idx > from:
		return snapshot[idx]
	case idx == to:
		return snapshot[from]
	default:
		return snapshot[idx-1]
	}
}

func workspaceMatchPostCommitSiblings(
	projects []WorkspaceProject,
	treeDisabled, showWorktrees bool,
	scope workspaceDragScope,
	snapshot []string,
	from, to int,
) workspacePostCommitOutcome {
	if len(snapshot) <= 1 || from < 0 || from >= len(snapshot) || to < 0 || to >= len(snapshot) || from == to {
		return workspacePostCommitMismatch
	}
	list, ok := workspaceResolveSiblingList(projects, treeDisabled, showWorktrees, scope)
	if !ok || list.len() != len(snapshot) {
		return workspacePostCommitMismatch
	}
	sameOriginal := true
	sameMoved := true
	for i := range snapshot {
		id := list.idAt(i)
		if sameOriginal && id != snapshot[i] {
			sameOriginal = false
		}
		if sameMoved && id != workspaceExpectedMovedID(snapshot, from, to, i) {
			sameMoved = false
		}
		if !sameOriginal && !sameMoved {
			return workspacePostCommitMismatch
		}
	}
	if sameOriginal {
		return workspacePostCommitDeclined
	}
	if sameMoved {
		return workspacePostCommitAccepted
	}
	return workspacePostCommitMismatch
}
