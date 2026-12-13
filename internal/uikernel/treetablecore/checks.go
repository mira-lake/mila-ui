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
	return AggregateCheck(len(t.leafIDs)+len(t.pendingIDs), t.eligibleTotal)
}

// CheckedLeafIDs returns a copy of checked, enabled leaf IDs in snapshot order,
// including leaves inside collapsed branches.
func (t *Tree) CheckedLeafIDs() []string {
	if t == nil {
		return nil
	}
	return kernelbase.StringsClone(t.leafIDs)
}

// CheckedLeafCount counts checked, enabled leaves, including collapsed ones.
func (t *Tree) CheckedLeafCount() int {
	if t == nil {
		return 0
	}
	return len(t.leafIDs)
}

// PendingBranchCount counts checked, enabled branches whose children are still unknown.
func (t *Tree) PendingBranchCount() int {
	if t == nil {
		return 0
	}
	return len(t.pendingIDs)
}

// PendingBranchIDs returns a copy of checked, enabled branches whose children
// are still unknown, in snapshot order.
func (t *Tree) PendingBranchIDs() []string {
	if t == nil {
		return nil
	}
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
	if !t.setSubtree(id, checkValue(on)) {
		return false
	}
	t.recheck()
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
		t.setSubtree(id, value)
	}
	t.recheck()
	return true
}

func checkValue(on bool) CheckState {
	if on {
		return CheckOn
	}
	return CheckOff
}

func (t *Tree) setSubtree(id string, value CheckState) bool {
	n := t.nodes[id]
	if n == nil || n.Eligible == 0 || n.Check == value {
		return false
	}
	n.Check = value
	for _, kid := range n.Children {
		t.setSubtree(kid, value)
	}
	return true
}

// Eligibility depends only on the adopted hierarchy and its disabled rows.
func (t *Tree) resetChecks() {
	t.eligibleTotal = 0
	for _, id := range t.roots {
		t.eligibleTotal += t.countEligible(id)
	}
	t.recheck()
	t.trimCheckIDs()
}

func (t *Tree) countEligible(id string) int {
	n := t.nodes[id]
	switch {
	case n.Disabled:
		n.Eligible = 0
	case len(n.Children) == 0:
		n.Eligible = 1
	default:
		n.Eligible = 0
		for _, kid := range n.Children {
			n.Eligible += t.countEligible(kid)
		}
	}
	return n.Eligible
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

func (t *Tree) recheck() {
	clear(t.leafIDs)
	t.leafIDs = t.leafIDs[:0]
	clear(t.pendingIDs)
	t.pendingIDs = t.pendingIDs[:0]
	for _, id := range t.roots {
		t.collectChecks(id)
	}
}

func (t *Tree) collectChecks(id string) int {
	n := t.nodes[id]
	if len(n.Children) != 0 {
		checked := 0
		for _, kid := range n.Children {
			checked += t.collectChecks(kid)
		}
		n.Check = AggregateCheck(checked, n.Eligible)
		return checked
	}
	if n.Disabled || n.Check != CheckOn {
		return 0
	}
	if n.UnknownChildren {
		t.pendingIDs = append(t.pendingIDs, id)
	} else {
		t.leafIDs = append(t.leafIDs, id)
	}
	return 1
}

// Reuse selection storage between toggles, bounding spare capacity on snapshot
// replacement or close.
func (t *Tree) trimCheckIDs() {
	if cap(t.leafIDs) > 2*len(t.leafIDs) {
		t.leafIDs = kernelbase.StringsClone(t.leafIDs)
	}
	if cap(t.pendingIDs) > 2*len(t.pendingIDs) {
		t.pendingIDs = kernelbase.StringsClone(t.pendingIDs)
	}
}
