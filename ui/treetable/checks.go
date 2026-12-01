package treetable

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// CheckState returns the row's checkbox state. A branch with known children
// reflects its eligible children's checks. A branch with unknown children
// keeps its own check. It returns ui.CheckOff for an unknown ID.
func (s *State) CheckState(id string) ui.CheckState {
	if s == nil {
		return ui.CheckOff
	}
	if n := s.nodes[id]; n != nil {
		return n.check
	}
	return ui.CheckOff
}

// AllCheckState returns the aggregate checkbox state of enabled leaves and
// enabled branches with unknown children. It returns ui.CheckMixed for a
// partial selection and ui.CheckOff if none are checked.
func (s *State) AllCheckState() ui.CheckState {
	if s == nil {
		return ui.CheckOff
	}
	return aggregateCheck(len(s.leafIDs)+len(s.pendingIDs), s.eligibleTotal)
}

// CheckedLeafIDs returns a copy of the checked, enabled leaf IDs in snapshot
// order, including leaves in collapsed branches.
func (s *State) CheckedLeafIDs() []string {
	if s == nil {
		return nil
	}
	return slices.Clone(s.leafIDs)
}

// CheckedLeafCount counts checked, enabled leaves, including those in collapsed branches.
func (s *State) CheckedLeafCount() int {
	if s == nil {
		return 0
	}
	return len(s.leafIDs)
}

// PendingBranchCount counts checked, enabled branches whose children are still
// unknown, whether or not a load is in progress.
func (s *State) PendingBranchCount() int {
	if s == nil {
		return 0
	}
	return len(s.pendingIDs)
}

// PendingBranchIDs returns a copy of the IDs of checked, enabled branches
// whose children are still unknown, in snapshot order.
func (s *State) PendingBranchIDs() []string {
	if s == nil {
		return nil
	}
	return slices.Clone(s.pendingIDs)
}

// CanSelect reports whether the subtree rooted at id contains an enabled leaf
// or an enabled branch with unknown children. It returns false after Close.
func (s *State) CanSelect(id string) bool {
	if s == nil {
		return false
	}
	n := s.nodes[id]
	return !s.closed && n != nil && n.eligible > 0
}

// HasSelectableRows reports whether any row in the tree can be checked,
// including rows under collapsed branches. It returns false after Close.
func (s *State) HasSelectableRows() bool {
	if s == nil {
		return false
	}
	return !s.closed && s.eligibleTotal > 0
}

// SetChecked checks or unchecks selectable rows in the subtree rooted at id,
// skipping disabled rows and their descendants. When a checked branch receives
// children, its selectable descendants inherit the check. Calls for unknown
// IDs or after Close have no effect.
func (s *State) SetChecked(id string, on bool) {
	if s == nil {
		return
	}
	if !s.closed && s.setSubtree(id, checkValue(on)) {
		s.recheck()
	}
}

// SetAllChecked checks or unchecks every selectable row, including descendants
// of collapsed branches and branches with unknown children. It has no effect
// after Close.
func (s *State) SetAllChecked(on bool) {
	if s == nil {
		return
	}
	value := checkValue(on)
	if !s.HasSelectableRows() || s.AllCheckState() == value {
		return
	}
	for _, id := range s.roots {
		s.setSubtree(id, value)
	}
	s.recheck()
}

func checkValue(on bool) ui.CheckState {
	if on {
		return ui.CheckOn
	}
	return ui.CheckOff
}

func (s *State) setSubtree(id string, value ui.CheckState) bool {
	n := s.nodes[id]
	if n == nil || n.eligible == 0 || n.check == value {
		return false
	}
	n.check = value
	for _, kid := range n.children {
		s.setSubtree(kid, value)
	}
	return true
}

// Eligibility depends only on the adopted hierarchy and its disabled rows.
func (s *State) resetChecks() {
	s.eligibleTotal = 0
	s.hasDisabled = false
	for _, id := range s.roots {
		s.eligibleTotal += s.countEligible(id)
	}
	s.recheck()
	s.trimCheckIDs()
}

func (s *State) countEligible(id string) int {
	n := s.nodes[id]
	switch {
	case n.disabled:
		s.hasDisabled = true
		n.eligible = 0
	case len(n.children) == 0:
		n.eligible = 1
	default:
		n.eligible = 0
		for _, kid := range n.children {
			n.eligible += s.countEligible(kid)
		}
	}
	return n.eligible
}

func aggregateCheck(checked, eligible int) ui.CheckState {
	switch {
	case checked == 0:
		return ui.CheckOff
	case checked == eligible:
		return ui.CheckOn
	default:
		return ui.CheckMixed
	}
}

func (s *State) recheck() {
	clear(s.leafIDs)
	s.leafIDs = s.leafIDs[:0]
	clear(s.pendingIDs)
	s.pendingIDs = s.pendingIDs[:0]
	for _, id := range s.roots {
		s.collectChecks(id)
	}
}

func (s *State) collectChecks(id string) int {
	n := s.nodes[id]
	if len(n.children) != 0 {
		checked := 0
		for _, kid := range n.children {
			checked += s.collectChecks(kid)
		}
		n.check = aggregateCheck(checked, n.eligible)
		return checked
	}
	if n.disabled || n.check != ui.CheckOn {
		return 0
	}
	if n.unknownChildren {
		s.pendingIDs = append(s.pendingIDs, id)
	} else {
		s.leafIDs = append(s.leafIDs, id)
	}
	return 1
}

// Reuse selection storage between clicks. Bound its spare capacity when the
// snapshot changes or the window closes, even after many small reductions.
func (s *State) trimCheckIDs() {
	if cap(s.leafIDs) > 2*len(s.leafIDs) {
		s.leafIDs = slices.Clone(s.leafIDs)
	}
	if cap(s.pendingIDs) > 2*len(s.pendingIDs) {
		s.pendingIDs = slices.Clone(s.pendingIDs)
	}
}
