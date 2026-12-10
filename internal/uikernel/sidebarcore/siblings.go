package sidebarcore

// DragScope identifies the unique sibling container being reordered (all
// projects, worktrees under one project, or sessions under one container).
type DragScope struct {
	Kind        NodeKind
	ProjectID   string
	WorktreeID  string
	HasWorktree bool
}

// MatchesSibling reports whether an entry with the given container attributes
// is a direct sibling inside s.
func (s DragScope) MatchesSibling(kind NodeKind, projectID, worktreeID string, hasWorktree bool) bool {
	if kind != s.Kind {
		return false
	}
	switch s.Kind {
	case NodeProject:
		return true
	case NodeWorktree:
		return projectID == s.ProjectID && hasWorktree
	case NodeSession:
		return projectID == s.ProjectID && hasWorktree == s.HasWorktree && worktreeID == s.WorktreeID
	default:
		return false
	}
}

// VirtualUnitID maps a mounted virtual row to the draggable unit NodeID it
// belongs to inside s, reporting false when the row is outside s.
func (s DragScope) VirtualUnitID(kind NodeKind, nodeID NodeID, projectID, worktreeID string, hasWorktree bool) (NodeID, bool) {
	switch s.Kind {
	case NodeProject:
		if projectID == "" {
			return NodeID{}, false
		}
		return ProjectNodeID(projectID), true
	case NodeWorktree:
		if projectID != s.ProjectID || !hasWorktree || worktreeID == "" {
			return NodeID{}, false
		}
		return WorktreeNodeID(projectID, worktreeID), true
	case NodeSession:
		if kind == NodeSession && projectID == s.ProjectID && hasWorktree == s.HasWorktree && worktreeID == s.WorktreeID {
			return nodeID, true
		}
		return NodeID{}, false
	default:
		return NodeID{}, false
	}
}

// SlotIndex returns the sibling slot index of a row inside s, or -1 if the row
// does not belong to s.
func (s DragScope) SlotIndex(kind NodeKind, projectID, worktreeID string, hasWorktree bool, projectIdx, worktreeIdx, sessionIdx int) int {
	switch s.Kind {
	case NodeProject:
		return projectIdx
	case NodeWorktree:
		if projectID == s.ProjectID && hasWorktree {
			return worktreeIdx
		}
		return -1
	case NodeSession:
		if kind == NodeSession && projectID == s.ProjectID && hasWorktree == s.HasWorktree && worktreeID == s.WorktreeID {
			return sessionIdx
		}
		return -1
	default:
		return -1
	}
}

// ContainsNode reports whether candidate belongs to the lifted unit within s.
func (s DragScope) ContainsNode(lifted, candidate NodeID) bool {
	switch s.Kind {
	case NodeProject:
		return candidate.ProjectID == lifted.ProjectID
	case NodeWorktree:
		return candidate.ProjectID == s.ProjectID && candidate.HasWorktree && candidate.WorktreeID == lifted.WorktreeID
	case NodeSession:
		return candidate == lifted
	default:
		return false
	}
}

// SiblingContainer identifies one resolved, unambiguous sibling sequence inside
// a Tree without allocating or copying host slices.
type SiblingContainer struct {
	Kind        NodeKind
	ProjectIdx  int
	WorktreeIdx int
	Count       int
}

// SiblingID returns the ID of sibling i within c, or "" if out of range.
func SiblingID[T Tree](tree T, c SiblingContainer, i int) string {
	if i < 0 || i >= c.Count {
		return ""
	}
	switch c.Kind {
	case NodeProject:
		return tree.ProjectMeta(i).ID
	case NodeWorktree:
		return tree.WorktreeMeta(c.ProjectIdx, i).ID
	case NodeSession:
		return tree.SessionMeta(c.ProjectIdx, c.WorktreeIdx, i).ID
	default:
		return ""
	}
}

// SiblingEligible reports whether sibling i within c is eligible for drag
// interaction.
func SiblingEligible[T Tree](tree T, c SiblingContainer, i int) bool {
	if i < 0 || i >= c.Count {
		return false
	}
	switch c.Kind {
	case NodeProject:
		return !tree.ProjectMeta(i).Disabled
	case NodeWorktree:
		return !tree.WorktreeMeta(c.ProjectIdx, i).Disabled
	case NodeSession:
		return tree.SessionMeta(c.ProjectIdx, c.WorktreeIdx, i).Interactive(false)
	default:
		return false
	}
}

// ResolveSiblingContainer locates the exact unique, enabled, and open
// container for scope. Ambiguous empty or duplicate container IDs fail cleanly
// so drags never target an unaddressable callback.
func ResolveSiblingContainer[T Tree](
	tree T,
	treeDisabled, showWorktrees bool,
	scope DragScope,
) (SiblingContainer, bool) {
	if treeDisabled {
		return SiblingContainer{}, false
	}
	pCount := tree.ProjectCount()
	switch scope.Kind {
	case NodeProject:
		if pCount <= 1 {
			return SiblingContainer{}, false
		}
		return SiblingContainer{
			Kind:        NodeProject,
			ProjectIdx:  -1,
			WorktreeIdx: -1,
			Count:       pCount,
		}, true

	case NodeWorktree:
		if !showWorktrees || scope.ProjectID == "" {
			return SiblingContainer{}, false
		}
		projIdx := -1
		var proj ProjectMeta
		for pi := range pCount {
			pm := tree.ProjectMeta(pi)
			if pm.ID == scope.ProjectID {
				if projIdx >= 0 {
					return SiblingContainer{}, false // duplicate project ID
				}
				projIdx = pi
				proj = pm
			}
		}
		if projIdx < 0 || proj.Disabled || !proj.Open || proj.WorktreeCount <= 1 {
			return SiblingContainer{}, false
		}
		return SiblingContainer{
			Kind:        NodeWorktree,
			ProjectIdx:  projIdx,
			WorktreeIdx: -1,
			Count:       proj.WorktreeCount,
		}, true

	case NodeSession:
		if scope.ProjectID == "" {
			return SiblingContainer{}, false
		}
		projIdx := -1
		var proj ProjectMeta
		for pi := range pCount {
			pm := tree.ProjectMeta(pi)
			if pm.ID == scope.ProjectID {
				if projIdx >= 0 {
					return SiblingContainer{}, false // duplicate project ID
				}
				projIdx = pi
				proj = pm
			}
		}
		if projIdx < 0 || proj.Disabled || !proj.Open {
			return SiblingContainer{}, false
		}
		if !scope.HasWorktree {
			if proj.WorktreeCount > 0 || proj.SessionCount <= 1 {
				return SiblingContainer{}, false
			}
			return SiblingContainer{
				Kind:        NodeSession,
				ProjectIdx:  projIdx,
				WorktreeIdx: -1,
				Count:       proj.SessionCount,
			}, true
		}
		if scope.WorktreeID == "" {
			// A worktree with an empty ID cannot be addressed safely because
			// session reorder callbacks reserve "" for direct project sessions.
			return SiblingContainer{}, false
		}
		wtIdx := -1
		var wt WorktreeMeta
		for wi := range proj.WorktreeCount {
			wm := tree.WorktreeMeta(projIdx, wi)
			if wm.ID == scope.WorktreeID {
				if wtIdx >= 0 {
					return SiblingContainer{}, false // duplicate worktree ID
				}
				wtIdx = wi
				wt = wm
			}
		}
		if wtIdx < 0 || wt.Disabled || wt.SessionCount <= 1 {
			return SiblingContainer{}, false
		}
		if showWorktrees && !wt.Open {
			return SiblingContainer{}, false
		}
		return SiblingContainer{
			Kind:        NodeSession,
			ProjectIdx:  projIdx,
			WorktreeIdx: wtIdx,
			Count:       wt.SessionCount,
		}, true
	}
	return SiblingContainer{}, false
}

// CaptureSiblingSnapshot fills dst with the current sibling IDs for scope on
// press-start, reusing dst's backing capacity when sufficient. It rejects empty
// or duplicate itemIDs.
func CaptureSiblingSnapshot[T Tree](
	dst []string,
	tree T,
	treeDisabled, showWorktrees bool,
	scope DragScope,
	itemID string,
) (snapshot []string, curIdx int, eligible bool) {
	if itemID == "" {
		return dst[:0], -1, false
	}
	c, ok := ResolveSiblingContainer(tree, treeDisabled, showWorktrees, scope)
	if !ok {
		return dst[:0], -1, false
	}
	n := c.Count
	if cap(dst) < n {
		dst = make([]string, n)
	} else {
		dst = dst[:n]
	}
	curIdx = -1
	matches := 0
	for i := range n {
		id := SiblingID(tree, c, i)
		dst[i] = id
		if id == itemID {
			matches++
			curIdx = i
			eligible = SiblingEligible(tree, c, i)
		}
	}
	if matches != 1 {
		return dst[:0], -1, false
	}
	return dst, curIdx, eligible
}

// VerifySiblings checks in place (zero allocations) that scope is still open
// and unambiguous, sibling IDs match expected element-for-element, and itemID
// remains uniquely present and eligible.
func VerifySiblings[T Tree](
	tree T,
	treeDisabled, showWorktrees bool,
	scope DragScope,
	itemID string,
	expected []string,
) (curIdx int, eligible bool) {
	if itemID == "" || len(expected) <= 1 {
		return -1, false
	}
	c, ok := ResolveSiblingContainer(tree, treeDisabled, showWorktrees, scope)
	if !ok || c.Count != len(expected) {
		return -1, false
	}
	curIdx = -1
	matches := 0
	for i := range expected {
		id := SiblingID(tree, c, i)
		if id != expected[i] {
			return -1, false
		}
		if id == itemID {
			matches++
			curIdx = i
			eligible = SiblingEligible(tree, c, i)
		}
	}
	if matches != 1 {
		return -1, false
	}
	return curIdx, eligible
}

// PostCommitOutcome classifies how host sibling data reconciled after a
// reorder callback fired.
type PostCommitOutcome uint8

// PostCommitOutcome values.
const (
	PostCommitMismatch PostCommitOutcome = iota
	PostCommitDeclined
	PostCommitAccepted
)

// ExpectedMovedID returns the ID expected at position idx after moving the
// element at from to to within snapshot. Out-of-bounds indices return "".
func ExpectedMovedID(snapshot []string, from, to, idx int) string {
	n := len(snapshot)
	if from < 0 || from >= n || to < 0 || to >= n || idx < 0 || idx >= n {
		return ""
	}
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

// MatchPostCommitSiblings compares the current sibling IDs in tree against
// snapshot and the expected moved order (zero allocations).
func MatchPostCommitSiblings[T Tree](
	tree T,
	treeDisabled, showWorktrees bool,
	scope DragScope,
	snapshot []string,
	from, to int,
) PostCommitOutcome {
	if len(snapshot) <= 1 || from < 0 || from >= len(snapshot) || to < 0 || to >= len(snapshot) || from == to {
		return PostCommitMismatch
	}
	c, ok := ResolveSiblingContainer(tree, treeDisabled, showWorktrees, scope)
	if !ok || c.Count != len(snapshot) {
		return PostCommitMismatch
	}
	sameOriginal := true
	sameMoved := true
	for i := range snapshot {
		id := SiblingID(tree, c, i)
		if sameOriginal && id != snapshot[i] {
			sameOriginal = false
		}
		if sameMoved && id != ExpectedMovedID(snapshot, from, to, i) {
			sameMoved = false
		}
		if !sameOriginal && !sameMoved {
			return PostCommitMismatch
		}
	}
	if sameOriginal {
		return PostCommitDeclined
	}
	if sameMoved {
		return PostCommitAccepted
	}
	return PostCommitMismatch
}
