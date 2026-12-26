package treetablecore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

// CheckState returns the row's checkbox state. A branch with known children
// reflects its eligible children's checks; a branch with unknown children keeps
// its own check. Unknown IDs return CheckOff.
func (t *Tree) CheckState(id string) CheckState {
	if t == nil {
		return CheckOff
	}
	if n := t.nodes[id]; n != nil {
		return n.Check
	}
	return CheckOff
}

// AllCheckState returns the aggregate checkbox state across all enabled leaves
// and enabled branches with unknown children.
func (t *Tree) AllCheckState() CheckState {
	if t == nil {
		return CheckOff
	}
	return AggregateCheck(t.checkedLeafCount+t.pendingBranchCount, t.eligibleTotal)
}

// CheckedLeafIDs returns a copy of checked, enabled leaf IDs in snapshot order,
// including leaves inside collapsed branches.
func (t *Tree) CheckedLeafIDs() []string {
	if t == nil {
		return nil
	}
	t.ensureCheckIDs()
	return kernelbase.StringsClone(t.leafIDs)
}

// CheckedLeafCount counts checked, enabled leaves, including collapsed ones.
func (t *Tree) CheckedLeafCount() int {
	if t == nil {
		return 0
	}
	return t.checkedLeafCount
}

// PendingBranchCount counts checked, enabled branches whose children are still unknown.
func (t *Tree) PendingBranchCount() int {
	if t == nil {
		return 0
	}
	return t.pendingBranchCount
}

// PendingBranchIDs returns a copy of checked, enabled branches whose children
// are still unknown, in snapshot order.
func (t *Tree) PendingBranchIDs() []string {
	if t == nil {
		return nil
	}
	t.ensureCheckIDs()
	return kernelbase.StringsClone(t.pendingIDs)
}

// CanSelect reports whether the subtree rooted at id contains at least one
// selectable leaf or branch with unknown children. Returns false after Close.
func (t *Tree) CanSelect(id string) bool {
	if t == nil {
		return false
	}
	n := t.nodes[id]
	return !t.closed && n != nil && n.Eligible > 0
}

// HasSelectableRows reports whether any row in the tree can be checked.
// Returns false after Close.
func (t *Tree) HasSelectableRows() bool {
	if t == nil {
		return false
	}
	return !t.closed && t.eligibleTotal > 0
}

// SetChecked checks or unchecks selectable rows in the subtree rooted at id,
// skipping disabled rows and their descendants. Returns true when any check
// state changed.
func (t *Tree) SetChecked(id string, on bool) bool {
	if t == nil || t.closed {
		return false
	}
	dL, dP, changed := t.setSubtree(id, checkValue(on))
	if !changed {
		return false
	}
	t.applyCheckDeltaToAncestors(t.nodes[id].Parent, dL, dP)
	t.checkedLeafCount += dL
	t.pendingBranchCount += dP
	t.checkIDsDirty = true
	return true
}

// SetAllChecked checks or unchecks every selectable row in the tree.
// Returns true when any check state changed.
func (t *Tree) SetAllChecked(on bool) bool {
	if t == nil {
		return false
	}
	value := checkValue(on)
	if !t.HasSelectableRows() || t.AllCheckState() == value {
		return false
	}
	for _, id := range t.roots {
		dL, dP, _ := t.setSubtree(id, value)
		t.checkedLeafCount += dL
		t.pendingBranchCount += dP
	}
	t.checkIDsDirty = true
	return true
}

func checkValue(on bool) CheckState {
	if on {
		return CheckOn
	}
	return CheckOff
}

func (t *Tree) setSubtree(id string, value CheckState) (dL, dP int, changed bool) {
	n := t.nodes[id]
	if n == nil || n.Eligible == 0 || n.Check == value {
		return 0, 0, false
	}
	oldL, oldP := n.checkedLeaves, n.checkedPending
	n.Check = value
	for _, kid := range n.Children {
		t.setSubtree(kid, value)
	}
	if value == CheckOn {
		n.checkedLeaves, n.checkedPending = n.eligibleLeaves, n.eligiblePending
	} else {
		n.checkedLeaves, n.checkedPending = 0, 0
	}
	return n.checkedLeaves - oldL, n.checkedPending - oldP, true
}

func (t *Tree) applyCheckDeltaToAncestors(parentID string, dL, dP int) {
	for p := parentID; p != ""; {
		pn := t.nodes[p]
		if pn == nil {
			break
		}
		if !pn.Disabled {
			pn.checkedLeaves += dL
			pn.checkedPending += dP
			pn.Check = AggregateCheck(pn.checkedLeaves+pn.checkedPending, pn.Eligible)
		}
		p = pn.Parent
	}
}

// Eligibility depends only on the adopted hierarchy and its disabled rows.
func (t *Tree) resetChecks() {
	t.eligibleTotal = 0
	t.checkedLeafCount = 0
	t.pendingBranchCount = 0
	for _, id := range t.roots {
		t.recomputeSubtreeChecks(id)
		n := t.nodes[id]
		t.eligibleTotal += n.Eligible
		t.checkedLeafCount += n.checkedLeaves
		t.pendingBranchCount += n.checkedPending
	}
	t.clearCachedCheckIDs()
}

func (t *Tree) updateBranchChecks(n *Node) {
	oldEL, oldEP := n.eligibleLeaves, n.eligiblePending
	oldCL, oldCP := n.checkedLeaves, n.checkedPending
	t.recomputeSubtreeChecks(n.ID)
	dEL := n.eligibleLeaves - oldEL
	dEP := n.eligiblePending - oldEP
	dCL := n.checkedLeaves - oldCL
	dCP := n.checkedPending - oldCP
	if dEL != 0 || dEP != 0 || dCL != 0 || dCP != 0 {
		for p := n.Parent; p != ""; {
			pn := t.nodes[p]
			if pn == nil {
				break
			}
			if !pn.Disabled {
				pn.eligibleLeaves += dEL
				pn.eligiblePending += dEP
				pn.Eligible = pn.eligibleLeaves + pn.eligiblePending
				pn.checkedLeaves += dCL
				pn.checkedPending += dCP
				pn.Check = AggregateCheck(pn.checkedLeaves+pn.checkedPending, pn.Eligible)
			}
			p = pn.Parent
		}
		t.eligibleTotal += dEL + dEP
		t.checkedLeafCount += dCL
		t.pendingBranchCount += dCP
	}
	t.clearCachedCheckIDs()
}

func (t *Tree) recomputeSubtreeChecks(id string) {
	n := t.nodes[id]
	if len(n.Children) == 0 {
		if n.Disabled {
			n.Eligible, n.eligibleLeaves, n.eligiblePending = 0, 0, 0
			n.checkedLeaves, n.checkedPending = 0, 0
			return
		}
		n.Eligible = 1
		if n.UnknownChildren {
			n.eligibleLeaves, n.eligiblePending = 0, 1
			if n.Check == CheckOn {
				n.checkedLeaves, n.checkedPending = 0, 1
			} else {
				n.checkedLeaves, n.checkedPending = 0, 0
			}
		} else {
			n.eligibleLeaves, n.eligiblePending = 1, 0
			if n.Check == CheckOn {
				n.checkedLeaves, n.checkedPending = 1, 0
			} else {
				n.checkedLeaves, n.checkedPending = 0, 0
			}
		}
		return
	}
	var eL, eP, cL, cP int
	for _, kid := range n.Children {
		t.recomputeSubtreeChecks(kid)
		kn := t.nodes[kid]
		eL += kn.eligibleLeaves
		eP += kn.eligiblePending
		cL += kn.checkedLeaves
		cP += kn.checkedPending
	}
	if n.Disabled {
		n.Eligible, n.eligibleLeaves, n.eligiblePending = 0, 0, 0
		n.checkedLeaves, n.checkedPending = 0, 0
		n.Check = CheckOff
		return
	}
	n.eligibleLeaves, n.eligiblePending = eL, eP
	n.Eligible = eL + eP
	n.checkedLeaves, n.checkedPending = cL, cP
	n.Check = AggregateCheck(cL+cP, n.Eligible)
}

// AggregateCheck maps a checked count and eligible total to CheckOff, CheckOn, or CheckMixed.
func AggregateCheck(checked, eligible int) CheckState {
	switch {
	case checked == 0:
		return CheckOff
	case checked == eligible:
		return CheckOn
	default:
		return CheckMixed
	}
}

func (t *Tree) clearCachedCheckIDs() {
	if len(t.leafIDs) > 0 {
		clear(t.leafIDs)
		t.leafIDs = t.leafIDs[:0]
	}
	if len(t.pendingIDs) > 0 {
		clear(t.pendingIDs)
		t.pendingIDs = t.pendingIDs[:0]
	}
	t.checkIDsDirty = true
	t.trimCheckIDs()
}

func (t *Tree) ensureCheckIDs() {
	if !t.checkIDsDirty {
		return
	}
	clear(t.leafIDs)
	t.leafIDs = t.leafIDs[:0]
	clear(t.pendingIDs)
	t.pendingIDs = t.pendingIDs[:0]
	if t.checkedLeafCount > 0 || t.pendingBranchCount > 0 {
		for _, id := range t.roots {
			t.collectCheckedIDs(id)
		}
	}
	t.checkIDsDirty = false
}

func (t *Tree) collectCheckedIDs(id string) {
	n := t.nodes[id]
	if n == nil || (n.checkedLeaves == 0 && n.checkedPending == 0) {
		return
	}
	if len(n.Children) != 0 {
		for _, kid := range n.Children {
			t.collectCheckedIDs(kid)
		}
		return
	}
	if n.UnknownChildren {
		t.pendingIDs = append(t.pendingIDs, id)
	} else {
		t.leafIDs = append(t.leafIDs, id)
	}
}

// Reuse selection storage between toggles, bounding spare capacity on snapshot
// replacement or close.
func (t *Tree) trimCheckIDs() {
	leafTarget := max(len(t.leafIDs), t.checkedLeafCount)
	if cap(t.leafIDs) > 2*leafTarget {
		if len(t.leafIDs) == 0 {
			t.leafIDs = nil
		} else {
			t.leafIDs = kernelbase.StringsClone(t.leafIDs)
		}
	}
	pendingTarget := max(len(t.pendingIDs), t.pendingBranchCount)
	if cap(t.pendingIDs) > 2*pendingTarget {
		if len(t.pendingIDs) == 0 {
			t.pendingIDs = nil
		} else {
			t.pendingIDs = kernelbase.StringsClone(t.pendingIDs)
		}
	}
}
