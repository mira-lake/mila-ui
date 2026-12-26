package treetable

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/treetablecore"
)

func toUICheck(state treetablecore.CheckState) ui.CheckState {
	switch state {
	case treetablecore.CheckOn:
		return ui.CheckOn
	case treetablecore.CheckMixed:
		return ui.CheckMixed
	default:
		return ui.CheckOff
	}
}

// CheckState returns the row's checkbox state. A branch with known children
// reflects its eligible children's checks. A branch with unknown children
// keeps its own check. It returns ui.CheckOff for an unknown ID.
func (s *State) CheckState(id string) ui.CheckState {
	if s == nil {
		return ui.CheckOff
	}
	s.trackChecks()
	return toUICheck(s.tree.CheckState(id))
}

// AllCheckState returns the aggregate checkbox state of enabled leaves and
// enabled branches with unknown children. It returns ui.CheckMixed for a
// partial selection and ui.CheckOff if none are checked.
func (s *State) AllCheckState() ui.CheckState {
	if s == nil {
		return ui.CheckOff
	}
	s.trackChecks()
	return toUICheck(s.tree.AllCheckState())
}

// CheckedLeafIDs returns a copy of the checked, enabled leaf IDs in snapshot
// order, including leaves in collapsed branches.
func (s *State) CheckedLeafIDs() []string {
	if s == nil {
		return nil
	}
	s.trackChecks()
	return s.tree.CheckedLeafIDs()
}

// CheckedLeafCount counts checked, enabled leaves, including those in collapsed branches.
func (s *State) CheckedLeafCount() int {
	if s == nil {
		return 0
	}
	s.trackChecks()
	return s.tree.CheckedLeafCount()
}

// PendingBranchCount counts checked, enabled branches whose children are still
// unknown, whether or not a load is in progress.
func (s *State) PendingBranchCount() int {
	if s == nil {
		return 0
	}
	s.trackChecks()
	return s.tree.PendingBranchCount()
}

// PendingBranchIDs returns a copy of the IDs of checked, enabled branches
// whose children are still unknown, in snapshot order.
func (s *State) PendingBranchIDs() []string {
	if s == nil {
		return nil
	}
	s.trackChecks()
	return s.tree.PendingBranchIDs()
}

// CanSelect reports whether the subtree rooted at id contains an enabled leaf
// or an enabled branch with unknown children. It returns false after Close.
func (s *State) CanSelect(id string) bool {
	if s == nil {
		return false
	}
	s.trackChecks()
	return s.tree.CanSelect(id)
}

// HasSelectableRows reports whether any row in the tree can be checked,
// including rows under collapsed branches. It returns false after Close.
func (s *State) HasSelectableRows() bool {
	if s == nil {
		return false
	}
	s.trackChecks()
	return s.tree.HasSelectableRows()
}

// SetChecked checks or unchecks selectable rows in the subtree rooted at id,
// skipping disabled rows and their descendants. When a checked branch receives
// children, its selectable descendants inherit the check. Calls for unknown
// IDs or after Close have no effect.
func (s *State) SetChecked(id string, on bool) {
	if s == nil {
		return
	}
	if s.tree.SetChecked(id, on) {
		s.bumpChecks()
	}
}

// SetAllChecked checks or unchecks every selectable row, including descendants
// of collapsed branches and branches with unknown children. It has no effect
// after Close.
func (s *State) SetAllChecked(on bool) {
	s.setAllChecked(on)
}

func (s *State) setAllChecked(on bool) bool {
	if s == nil {
		return false
	}
	if s.tree.SetAllChecked(on) {
		s.bumpChecks()
		return true
	}
	return false
}
