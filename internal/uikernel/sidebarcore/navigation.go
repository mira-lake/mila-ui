package sidebarcore

import "strings"

// NavMove identifies a keyboard tree navigation command in virtualized mode.
type NavMove uint8

// NavMove values.
const (
	NavNone NavMove = iota
	NavNext
	NavPrev
	NavFirst
	NavLast
	NavForth
	NavBack
)

// Reveal identifies a worktree or session with an optional project scope.
type Reveal struct {
	ProjectID, ID string
}

func (r Reveal) inProject(id string) bool {
	return r.ID != "" && (r.ProjectID == "" || r.ProjectID == id)
}

// RevealTarget locates a worktree or non-exiting session in tree,
// expands any collapsed ancestor containers via tree.SetProjectOpen /
// SetWorktreeOpen, and reports whether the target was found and whether it is
// enabled for a reveal highlight sweep.
func RevealTarget(tree MutableTree, showWorktrees bool, target Reveal) (found, canSweep bool) {
	if tree == nil || target.ID == "" {
		return false, false
	}
	revealID := target.ID
	pCount := tree.ProjectCount()
	for pi := range pCount {
		proj := tree.ProjectMeta(pi)
		if !target.inProject(proj.ID) {
			continue
		}
		if showWorktrees && proj.WorktreeCount > 0 {
			for wi := range proj.WorktreeCount {
				wt := tree.WorktreeMeta(pi, wi)
				if wt.ID == revealID {
					tree.SetProjectOpen(pi, true)
					return true, !proj.Disabled && !wt.Disabled
				}
				for si := range wt.SessionCount {
					sess := tree.SessionMeta(pi, wi, si)
					if sess.ID == revealID {
						if sess.Exiting {
							return false, false
						}
						tree.SetProjectOpen(pi, true)
						tree.SetWorktreeOpen(pi, wi, true)
						return true, !proj.Disabled && !wt.Disabled && !sess.Disabled
					}
				}
			}
			continue
		}
		if proj.WorktreeCount > 0 {
			for wi := range proj.WorktreeCount {
				wt := tree.WorktreeMeta(pi, wi)
				for si := range wt.SessionCount {
					sess := tree.SessionMeta(pi, wi, si)
					if sess.ID == revealID {
						if sess.Exiting {
							return false, false
						}
						tree.SetProjectOpen(pi, true)
						return true, !proj.Disabled && !wt.Disabled && !sess.Disabled
					}
				}
			}
			continue
		}
		for si := range proj.SessionCount {
			sess := tree.SessionMeta(pi, -1, si)
			if sess.ID == revealID {
				if sess.Exiting {
					return false, false
				}
				tree.SetProjectOpen(pi, true)
				return true, !proj.Disabled && !sess.Disabled
			}
		}
	}
	return false, false
}

// WorktreeSummary counts non-exiting running/interrupting sessions and total
// active background workers for worktree wi under project pi.
func WorktreeSummary(tree Tree, pi, wi int) (running, workers int) {
	if tree == nil || pi < 0 || pi >= tree.ProjectCount() || wi < 0 || wi >= tree.WorktreeCount(pi) {
		return 0, 0
	}
	sCount := tree.SessionCount(pi, wi)
	for si := range sCount {
		s := tree.SessionMeta(pi, wi, si)
		if s.Exiting {
			continue
		}
		if s.Tone == ToneRunning || s.Tone == ToneInterrupting {
			running++
		}
		if s.ActiveWorkers > 0 {
			workers += s.ActiveWorkers
		}
	}
	return running, workers
}

// WorktreeHasUnread reports whether worktree wi under project pi contains any
// non-exiting session with unread replies.
func WorktreeHasUnread(tree Tree, pi, wi int) bool {
	if tree == nil || pi < 0 || pi >= tree.ProjectCount() || wi < 0 || wi >= tree.WorktreeCount(pi) {
		return false
	}
	sCount := tree.SessionCount(pi, wi)
	for si := range sCount {
		s := tree.SessionMeta(pi, wi, si)
		if !s.Exiting && s.Tone.HasUnread(s.Unread) {
			return true
		}
	}
	return false
}

// ProjectHasUnread reports whether project pi contains any non-exiting session
// with unread replies along the tree's rendered child hierarchy (worktree
// sessions when WorktreeCount > 0, otherwise direct project sessions).
func ProjectHasUnread(tree Tree, pi int) bool {
	if tree == nil || pi < 0 || pi >= tree.ProjectCount() {
		return false
	}
	proj := tree.ProjectMeta(pi)
	if proj.WorktreeCount > 0 {
		for wi := range proj.WorktreeCount {
			if WorktreeHasUnread(tree, pi, wi) {
				return true
			}
		}
		return false
	}
	for si := range proj.SessionCount {
		s := tree.SessionMeta(pi, -1, si)
		if !s.Exiting && s.Tone.HasUnread(s.Unread) {
			return true
		}
	}
	return false
}

// WorktreeContainsSelected reports whether worktree wi under project pi holds
// a non-exiting session matching selectedID (returning false when selectedID
// is empty or matches the worktree itself).
func WorktreeContainsSelected(tree Tree, pi, wi int, selectedID string) bool {
	if tree == nil || selectedID == "" || pi < 0 || pi >= tree.ProjectCount() || wi < 0 || wi >= tree.WorktreeCount(pi) {
		return false
	}
	wt := tree.WorktreeMeta(pi, wi)
	if wt.ID == selectedID {
		return false
	}
	for si := range wt.SessionCount {
		s := tree.SessionMeta(pi, wi, si)
		if s.ID == selectedID && !s.Exiting {
			return true
		}
	}
	return false
}

// ProjectHasWorktreeNodes reports whether any worktree under project pi
// provides a non-blank host/node label while worktree node columns are enabled.
func ProjectHasWorktreeNodes(tree Tree, pi int, showWorktrees, hideWorktreeNodes bool) bool {
	if tree == nil || !showWorktrees || hideWorktreeNodes || pi < 0 || pi >= tree.ProjectCount() {
		return false
	}
	wCount := tree.WorktreeCount(pi)
	for wi := range wCount {
		if strings.TrimSpace(tree.WorktreeMeta(pi, wi).Node) != "" {
			return true
		}
	}
	return false
}

// FirstNavigableSession returns the first interactive session NodeID under
// (pi, wi), or (zero, false) when parentDisabled or none is interactive.
func FirstNavigableSession(tree Tree, pi, wi int, projectID, worktreeID string, hasWorktree, parentDisabled bool) (NodeID, bool) {
	if tree == nil || parentDisabled {
		return NodeID{}, false
	}
	n := tree.SessionCount(pi, wi)
	for si := range n {
		s := tree.SessionMeta(pi, wi, si)
		if s.Interactive(false) {
			return SessionNodeID(projectID, worktreeID, hasWorktree, s.ID), true
		}
	}
	return NodeID{}, false
}

// LastNavigableSession returns the last interactive session NodeID under
// (pi, wi), or (zero, false) when parentDisabled or none is interactive.
func LastNavigableSession(tree Tree, pi, wi int, projectID, worktreeID string, hasWorktree, parentDisabled bool) (NodeID, bool) {
	if tree == nil || parentDisabled {
		return NodeID{}, false
	}
	n := tree.SessionCount(pi, wi)
	for si := n - 1; si >= 0; si-- {
		s := tree.SessionMeta(pi, wi, si)
		if s.Interactive(false) {
			return SessionNodeID(projectID, worktreeID, hasWorktree, s.ID), true
		}
	}
	return NodeID{}, false
}

// FirstNavigableKey returns the first enabled project row in tree.
func FirstNavigableKey(tree Tree, treeDisabled bool) (NodeID, bool) {
	if tree == nil || treeDisabled {
		return NodeID{}, false
	}
	pCount := tree.ProjectCount()
	for pi := range pCount {
		proj := tree.ProjectMeta(pi)
		if !proj.Disabled {
			return ProjectNodeID(proj.ID), true
		}
	}
	return NodeID{}, false
}

// LastNavigableKey returns the last visible enabled row in tree.
func LastNavigableKey(tree Tree, treeDisabled, showWorktrees bool) (NodeID, bool) {
	if tree == nil || treeDisabled {
		return NodeID{}, false
	}
	for pi := tree.ProjectCount() - 1; pi >= 0; pi-- {
		proj := tree.ProjectMeta(pi)
		if proj.Disabled {
			continue
		}
		if proj.Open {
			if showWorktrees && proj.WorktreeCount > 0 {
				for wi := proj.WorktreeCount - 1; wi >= 0; wi-- {
					wt := tree.WorktreeMeta(pi, wi)
					if wt.Disabled {
						continue
					}
					if wt.SessionCount > 0 && wt.Open {
						if k, ok := LastNavigableSession(tree, pi, wi, proj.ID, wt.ID, true, false); ok {
							return k, true
						}
					}
					return WorktreeNodeID(proj.ID, wt.ID), true
				}
			} else if proj.WorktreeCount > 0 {
				for wi := proj.WorktreeCount - 1; wi >= 0; wi-- {
					wt := tree.WorktreeMeta(pi, wi)
					if k, ok := LastNavigableSession(tree, pi, wi, proj.ID, wt.ID, true, wt.Disabled); ok {
						return k, true
					}
				}
			} else if k, ok := LastNavigableSession(tree, pi, -1, proj.ID, "", false, false); ok {
				return k, true
			}
		}
		return ProjectNodeID(proj.ID), true
	}
	return NodeID{}, false
}

// ApplyVirtualNavMove applies one keyboard navigation move (Next, Prev, First,
// Last, Forth, or Back) against tree, updating disclosure flags via
// MutableTree when Forth expands or Back collapses a branch.
func ApplyVirtualNavMove(
	tree MutableTree,
	treeDisabled, showWorktrees bool,
	currentKey NodeID,
	move NavMove,
) (targetKey NodeID, moved, toggled bool) {
	if tree == nil || treeDisabled || move == NavNone {
		return currentKey, false, false
	}
	pCount := tree.ProjectCount()
	switch move {
	case NavFirst:
		if k, ok := FirstNavigableKey(tree, treeDisabled); ok {
			return k, k != currentKey, false
		}
		return currentKey, false, false

	case NavLast:
		if k, ok := LastNavigableKey(tree, treeDisabled, showWorktrees); ok {
			return k, k != currentKey, false
		}
		return currentKey, false, false

	case NavNext, NavPrev:
		if !currentKey.Valid() {
			if move == NavNext {
				if k, ok := FirstNavigableKey(tree, treeDisabled); ok {
					return k, true, false
				}
			} else if k, ok := LastNavigableKey(tree, treeDisabled, showWorktrees); ok {
				return k, true, false
			}
			return currentKey, false, false
		}
		foundCurrent := false
		var prevNav NodeID
		visit := func(key NodeID) (done bool, result NodeID) {
			if foundCurrent {
				return true, key
			}
			if key == currentKey {
				if move == NavPrev {
					if prevNav.Valid() {
						return true, prevNav
					}
					return true, currentKey
				}
				foundCurrent = true
				return false, NodeID{}
			}
			prevNav = key
			return false, NodeID{}
		}
		for pi := range pCount {
			proj := tree.ProjectMeta(pi)
			if proj.Disabled {
				continue
			}
			if done, res := visit(ProjectNodeID(proj.ID)); done {
				return res, res != currentKey, false
			}
			if !proj.Open {
				continue
			}
			if showWorktrees && proj.WorktreeCount > 0 {
				for wi := range proj.WorktreeCount {
					wt := tree.WorktreeMeta(pi, wi)
					if wt.Disabled {
						continue
					}
					if done, res := visit(WorktreeNodeID(proj.ID, wt.ID)); done {
						return res, res != currentKey, false
					}
					if wt.SessionCount == 0 || !wt.Open {
						continue
					}
					for si := range wt.SessionCount {
						s := tree.SessionMeta(pi, wi, si)
						if !s.Interactive(false) {
							continue
						}
						if done, res := visit(SessionNodeID(proj.ID, wt.ID, true, s.ID)); done {
							return res, res != currentKey, false
						}
					}
				}
				continue
			}
			if proj.WorktreeCount > 0 {
				for wi := range proj.WorktreeCount {
					wt := tree.WorktreeMeta(pi, wi)
					if wt.Disabled {
						continue
					}
					for si := range wt.SessionCount {
						s := tree.SessionMeta(pi, wi, si)
						if !s.Interactive(false) {
							continue
						}
						if done, res := visit(SessionNodeID(proj.ID, wt.ID, true, s.ID)); done {
							return res, res != currentKey, false
						}
					}
				}
				continue
			}
			for si := range proj.SessionCount {
				s := tree.SessionMeta(pi, -1, si)
				if !s.Interactive(false) {
					continue
				}
				if done, res := visit(SessionNodeID(proj.ID, "", false, s.ID)); done {
					return res, res != currentKey, false
				}
			}
		}
		return currentKey, false, false

	case NavForth:
		for pi := range pCount {
			proj := tree.ProjectMeta(pi)
			if proj.Disabled {
				continue
			}
			pKey := ProjectNodeID(proj.ID)
			if currentKey == pKey {
				if !proj.Open {
					tree.SetProjectOpen(pi, true)
					return currentKey, false, true
				}
				if showWorktrees && proj.WorktreeCount > 0 {
					for wi := range proj.WorktreeCount {
						wt := tree.WorktreeMeta(pi, wi)
						if !wt.Disabled {
							return WorktreeNodeID(proj.ID, wt.ID), true, false
						}
					}
					return currentKey, false, false
				}
				if proj.WorktreeCount > 0 {
					for wi := range proj.WorktreeCount {
						wt := tree.WorktreeMeta(pi, wi)
						if k, ok := FirstNavigableSession(tree, pi, wi, proj.ID, wt.ID, true, wt.Disabled); ok {
							return k, true, false
						}
					}
					return currentKey, false, false
				}
				if k, ok := FirstNavigableSession(tree, pi, -1, proj.ID, "", false, false); ok {
					return k, true, false
				}
				return currentKey, false, false
			}
			if !proj.Open || !showWorktrees || proj.WorktreeCount == 0 || currentKey.ProjectID != proj.ID {
				continue
			}
			for wi := range proj.WorktreeCount {
				wt := tree.WorktreeMeta(pi, wi)
				if wt.Disabled || wt.SessionCount == 0 {
					continue
				}
				if currentKey == WorktreeNodeID(proj.ID, wt.ID) {
					if !wt.Open {
						tree.SetWorktreeOpen(pi, wi, true)
						return currentKey, false, true
					}
					if k, ok := FirstNavigableSession(tree, pi, wi, proj.ID, wt.ID, true, false); ok {
						return k, true, false
					}
					return currentKey, false, false
				}
			}
		}
		return currentKey, false, false

	case NavBack:
		for pi := range pCount {
			proj := tree.ProjectMeta(pi)
			if proj.Disabled {
				continue
			}
			pKey := ProjectNodeID(proj.ID)
			if currentKey == pKey {
				if proj.Open {
					tree.SetProjectOpen(pi, false)
					return currentKey, false, true
				}
				return currentKey, false, false
			}
			if !proj.Open || currentKey.ProjectID != proj.ID {
				continue
			}
			if showWorktrees && proj.WorktreeCount > 0 {
				for wi := range proj.WorktreeCount {
					wt := tree.WorktreeMeta(pi, wi)
					if wt.Disabled {
						continue
					}
					wKey := WorktreeNodeID(proj.ID, wt.ID)
					if currentKey == wKey {
						if wt.SessionCount > 0 && wt.Open {
							tree.SetWorktreeOpen(pi, wi, false)
							return currentKey, false, true
						}
						return pKey, true, false
					}
					if wt.SessionCount == 0 || !wt.Open {
						continue
					}
					if !currentKey.HasWorktree || currentKey.WorktreeID != wt.ID {
						continue
					}
					for si := range wt.SessionCount {
						s := tree.SessionMeta(pi, wi, si)
						if s.Interactive(false) && currentKey.ItemID == s.ID {
							return wKey, true, false
						}
					}
				}
				continue
			}
			if proj.WorktreeCount > 0 {
				for wi := range proj.WorktreeCount {
					wt := tree.WorktreeMeta(pi, wi)
					if wt.Disabled || !currentKey.HasWorktree || currentKey.WorktreeID != wt.ID {
						continue
					}
					for si := range wt.SessionCount {
						s := tree.SessionMeta(pi, wi, si)
						if s.Interactive(false) && currentKey.ItemID == s.ID {
							return pKey, true, false
						}
					}
				}
				continue
			}
			if !currentKey.HasWorktree {
				for si := range proj.SessionCount {
					s := tree.SessionMeta(pi, -1, si)
					if s.Interactive(false) && currentKey.ItemID == s.ID {
						return pKey, true, false
					}
				}
			}
		}
		return currentKey, false, false
	}
	return currentKey, false, false
}

// ProjectContainsNode reports whether project pi contains descendant node id.
func ProjectContainsNode(tree Tree, pi int, id NodeID) bool {
	if tree == nil || pi < 0 || pi >= tree.ProjectCount() {
		return false
	}
	proj := tree.ProjectMeta(pi)
	if id.ProjectID != proj.ID {
		return false
	}
	switch id.Kind {
	case NodeWorktree:
		for wi := range proj.WorktreeCount {
			if tree.WorktreeMeta(pi, wi).ID == id.WorktreeID {
				return true
			}
		}
		return false
	case NodeSession:
		if id.HasWorktree {
			for wi := range proj.WorktreeCount {
				wt := tree.WorktreeMeta(pi, wi)
				if wt.ID != id.WorktreeID {
					continue
				}
				for si := range wt.SessionCount {
					if tree.SessionMeta(pi, wi, si).ID == id.ItemID {
						return true
					}
				}
			}
			return false
		}
		for si := range proj.SessionCount {
			if tree.SessionMeta(pi, -1, si).ID == id.ItemID {
				return true
			}
		}
	}
	return false
}

// WorktreeContainsSessionNode reports whether worktree wi under project pi
// contains session node id.
func WorktreeContainsSessionNode(tree Tree, pi, wi int, projID string, id NodeID) bool {
	if tree == nil || id.Kind != NodeSession || !id.HasWorktree || id.ProjectID != projID {
		return false
	}
	if pi < 0 || pi >= tree.ProjectCount() || wi < 0 || wi >= tree.WorktreeCount(pi) {
		return false
	}
	wt := tree.WorktreeMeta(pi, wi)
	if id.WorktreeID != wt.ID {
		return false
	}
	for si := range wt.SessionCount {
		if tree.SessionMeta(pi, wi, si).ID == id.ItemID {
			return true
		}
	}
	return false
}

// ResolveFocusKey verifies that focusKey still identifies a visible, navigable
// row. If it disappeared (collapsed ancestor, deleted, disabled, exiting, or
// switched out of ShowWorktrees), it picks a deterministic surviving navigable
// fallback: the collapsed ancestor first, then an exposed worktree's first
// session, then the nearest navigable row at or after lastRowIdx, else before
// lastRowIdx.
func ResolveFocusKey(
	tree Tree,
	treeDisabled, showWorktrees bool,
	focusKey NodeID,
	lastRowIdx int,
) (resolvedKey NodeID, ok bool) {
	if tree == nil || treeDisabled || !focusKey.Valid() {
		return NodeID{}, false
	}
	rowIdx := 0
	var firstAtOrAfter NodeID
	var lastBefore NodeID
	recordNav := func(key NodeID, idx int) bool {
		if key == focusKey {
			return true
		}
		if idx >= lastRowIdx {
			if !firstAtOrAfter.Valid() {
				firstAtOrAfter = key
			}
		} else {
			lastBefore = key
		}
		return false
	}

	pCount := tree.ProjectCount()
	for pi := range pCount {
		proj := tree.ProjectMeta(pi)
		projDisabled := treeDisabled || proj.Disabled
		if !projDisabled {
			if recordNav(ProjectNodeID(proj.ID), rowIdx) {
				return focusKey, true
			}
		}
		rowIdx++
		if !proj.Open {
			continue
		}
		if showWorktrees && proj.WorktreeCount > 0 {
			for wi := range proj.WorktreeCount {
				wt := tree.WorktreeMeta(pi, wi)
				wtDisabled := projDisabled || wt.Disabled
				if !wtDisabled {
					if recordNav(WorktreeNodeID(proj.ID, wt.ID), rowIdx) {
						return focusKey, true
					}
				}
				rowIdx++
				if wt.SessionCount == 0 || !wt.Open {
					continue
				}
				if !wtDisabled {
					for si := range wt.SessionCount {
						s := tree.SessionMeta(pi, wi, si)
						if s.Interactive(false) {
							if recordNav(SessionNodeID(proj.ID, wt.ID, true, s.ID), rowIdx+si) {
								return focusKey, true
							}
						}
					}
				}
				rowIdx += wt.SessionCount
			}
			continue
		}
		if proj.WorktreeCount > 0 {
			for wi := range proj.WorktreeCount {
				wt := tree.WorktreeMeta(pi, wi)
				wtDisabled := projDisabled || wt.Disabled
				if !wtDisabled {
					for si := range wt.SessionCount {
						s := tree.SessionMeta(pi, wi, si)
						if s.Interactive(false) {
							if recordNav(SessionNodeID(proj.ID, wt.ID, true, s.ID), rowIdx+si) {
								return focusKey, true
							}
						}
					}
				}
				rowIdx += wt.SessionCount
			}
			continue
		}
		if !projDisabled {
			for si := range proj.SessionCount {
				s := tree.SessionMeta(pi, -1, si)
				if s.Interactive(false) {
					if recordNav(SessionNodeID(proj.ID, "", false, s.ID), rowIdx+si) {
						return focusKey, true
					}
				}
			}
		}
		rowIdx += proj.SessionCount
	}

	// Focus target is no longer visible & navigable; check collapsed ancestors first.
	for pi := range pCount {
		proj := tree.ProjectMeta(pi)
		projDisabled := treeDisabled || proj.Disabled
		if !proj.Open {
			if !projDisabled && ProjectContainsNode(tree, pi, focusKey) {
				return ProjectNodeID(proj.ID), true
			}
			continue
		}
		if showWorktrees && proj.WorktreeCount > 0 {
			for wi := range proj.WorktreeCount {
				wt := tree.WorktreeMeta(pi, wi)
				wtDisabled := projDisabled || wt.Disabled
				if wt.SessionCount > 0 && !wt.Open {
					if !wtDisabled && WorktreeContainsSessionNode(tree, pi, wi, proj.ID, focusKey) {
						return WorktreeNodeID(proj.ID, wt.ID), true
					}
				}
			}
			continue
		}
		if !showWorktrees && focusKey.Kind == NodeWorktree && focusKey.ProjectID == proj.ID && proj.WorktreeCount > 0 {
			for wi := range proj.WorktreeCount {
				wt := tree.WorktreeMeta(pi, wi)
				if wt.ID == focusKey.WorktreeID {
					wtDisabled := projDisabled || wt.Disabled
					if k, found := FirstNavigableSession(tree, pi, wi, proj.ID, wt.ID, true, wtDisabled); found {
						return k, true
					}
					if !projDisabled {
						return ProjectNodeID(proj.ID), true
					}
				}
			}
		}
	}

	if firstAtOrAfter.Valid() {
		return firstAtOrAfter, true
	}
	if lastBefore.Valid() {
		return lastBefore, true
	}
	return NodeID{}, false
}
