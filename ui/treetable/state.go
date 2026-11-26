package treetable

import (
	"errors"
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
)

// TreeTableRow describes hierarchy and an accessible name, not business cells.
// Children != nil is a complete known child snapshot, including an empty one.
// HasChildren with nil Children is an unloaded branch. IDs are unique tree-wide.
type TreeTableRow struct {
	ID, Label             string
	Children              []TreeTableRow
	HasChildren, Disabled bool
}

// TreeTableLoadState describes child loading for a branch.
type TreeTableLoadState uint8

const (
	TreeTableReady TreeTableLoadState = iota
	TreeTableUnloaded
	TreeTableLoading
	TreeTableLoadFailed
)

// TreeTableRequest identifies a load on this original state. ReceiveChildren
// rejects superseded replies, source replacements and replies after Close.
type TreeTableRequest struct {
	ID    string
	Token uint64
	owner *State
}

var ErrTreeTableStaleRequest = errors.New("tree table: stale child request")
var ErrTreeTableClosed = errors.New("tree table: state is closed")

type treeTableKey struct {
	id     string
	notice bool
}
type treeTableNode struct {
	label    string
	parent   string
	children []string
	// Refreshing a known snapshot can change status without making it unknown.
	unknownChildren bool
	status          TreeTableLoadState
	message         string
	request         uint64
	disabled        bool
	depth           int
}

// State retains one window's hierarchy, open rows, native cursor,
// column layout, sort request and independent cascading checkbox selection.
// ReplaceRows/ReceiveChildren run on the UI thread, as does native input.
type State struct {
	Sort                                ui.SortOrder
	outline                             ui.OutlineState[treeTableKey]
	cursor                              int
	openCount                           int
	nodes                               map[string]*treeTableNode
	roots                               []string
	order                               map[string][]treeTableKey
	rootOrder                           []treeTableKey
	sorted                              ui.SortOrder
	revision, orderedRevision, sequence uint64
	on                                  map[string]bool
	checks                              map[string]ui.CheckState
	eligible                            map[string]int
	eligibleTotal                       int
	all                                 ui.CheckState
	leafIDs, pendingIDs                 []string
	hasDisabled                         bool
	disabledOpen                        []treeTableKey
	closed                              bool
}

// NewTreeTableState constructs an initialized State value.
func NewTreeTableState(rows []TreeTableRow) (*State, error) {
	s := &State{cursor: -1}
	if err := s.ReplaceRows(rows); err != nil {
		return nil, err
	}
	return s, nil
}

func indexTreeRows(rows []TreeTableRow, parent string, disabled bool, nodes map[string]*treeTableNode) ([]string, error) {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.ID == "" {
			return nil, errors.New("tree table: empty row ID")
		}
		if _, exists := nodes[row.ID]; exists {
			return nil, fmt.Errorf("tree table: duplicate row ID %q", row.ID)
		}
		n := &treeTableNode{label: row.Label, parent: parent, disabled: disabled || row.Disabled}
		if ancestor := nodes[parent]; ancestor != nil {
			n.depth = ancestor.depth + 1
		}
		if n.label == "" {
			n.label = row.ID
		}
		if row.HasChildren && row.Children == nil {
			n.unknownChildren = true
			n.status = TreeTableUnloaded
		}
		nodes[row.ID] = n
		children, err := indexTreeRows(row.Children, row.ID, n.disabled, nodes)
		if err != nil {
			return nil, err
		}
		n.children = children
		ids = append(ids, row.ID)
	}
	return ids, nil
}

// ReplaceRows adopts an authoritative full known snapshot atomically. Stable
// open/check IDs survive; omitted IDs and in-flight loads do not. Call after
// source values used by Compare change, even if hierarchy is unchanged.
func (s *State) ReplaceRows(rows []TreeTableRow) error {
	if s.closed {
		return ErrTreeTableClosed
	}
	nodes := make(map[string]*treeTableNode)
	roots, err := indexTreeRows(rows, "", false, nodes)
	if err != nil {
		return err
	}
	previousChecks := s.checks
	s.nodes, s.roots = nodes, roots
	s.on = make(map[string]bool, len(nodes))
	for id := range nodes {
		if previousChecks[id] == ui.CheckOn {
			s.on[id] = true
		}
	}
	s.snapshotChanged()
	return nil
}

func (s *State) branch(id string) bool {
	n := s.nodes[id]
	return n != nil && (len(n.children) > 0 || n.status != TreeTableReady)
}

// IsExpanded reports whether id is marked expanded, even if an ancestor is collapsed.
func (s *State) IsExpanded(id string) bool { return s.outline.Open.Has(treeTableKey{id: id}) }

// Label returns the row's label, or its ID if no label was supplied.
// It returns an empty string for an unknown ID.
func (s *State) Label(id string) string {
	if n := s.nodes[id]; n != nil {
		return n.label
	}
	return ""
}

// HasChildren reports whether id has known children or names a branch whose
// children are still unknown. It returns false for a leaf or an unknown ID.
func (s *State) HasChildren(id string) bool { return s.branch(id) }

// LoadState returns the row's child-loading status, including refreshes of
// known children. It returns TreeTableReady for an unknown ID.
func (s *State) LoadState(id string) TreeTableLoadState {
	if n := s.nodes[id]; n != nil {
		return n.status
	}
	return TreeTableReady
}

// LoadError returns the row's child-load error message, or an empty string
// if there is no recorded error for id. Starting another load clears the message.
func (s *State) LoadError(id string) string {
	if n := s.nodes[id]; n != nil {
		return n.message
	}
	return ""
}

// CheckState returns the row's checkbox state. A branch with known children
// reflects its eligible children's checks. A branch with unknown children
// keeps its own check. It returns ui.CheckOff for an unknown ID.
func (s *State) CheckState(id string) ui.CheckState { return s.checks[id] }

// AllCheckState returns the aggregate checkbox state of enabled leaves and
// enabled branches with unknown children. It returns ui.CheckMixed for a
// partial selection and ui.CheckOff if none are checked.
func (s *State) AllCheckState() ui.CheckState { return s.all }

// CheckedLeafIDs returns only known terminal rows, never ancestor rollups.
// PendingBranchIDs identifies checked branches with unknown child results.
// Do not infer a total count or spend from unknown descendants.
func (s *State) CheckedLeafIDs() []string { return slices.Clone(s.leafIDs) }

// CheckedLeafCount counts checked, enabled leaves, including those in collapsed
// branches. PendingBranchCount counts checked branches with unknown children.
func (s *State) CheckedLeafCount() int { return len(s.leafIDs) }

// PendingBranchCount counts checked, enabled branches whose children are still
// unknown, whether or not a load is in progress.
func (s *State) PendingBranchCount() int { return len(s.pendingIDs) }

// PendingBranchIDs returns a copy of the IDs of checked, enabled branches
// whose children are still unknown.
func (s *State) PendingBranchIDs() []string { return slices.Clone(s.pendingIDs) }

func (s *State) setSubtree(id string, on bool) bool {
	n := s.nodes[id]
	if n == nil || n.disabled {
		return false
	}
	changed := s.on[id] != on
	if changed {
		s.on[id] = on
	}
	// Descendants may have been toggled independently of this row.
	for _, kid := range n.children {
		if s.setSubtree(kid, on) {
			changed = true
		}
	}
	return changed
}

// SetChecked checks or unchecks selectable rows in the subtree rooted at id,
// skipping disabled rows and their descendants. When a checked branch receives
// children, its selectable descendants inherit the check. Calls for unknown
// IDs or after Close have no effect.
func (s *State) SetChecked(id string, on bool) {
	if !s.closed && s.setSubtree(id, on) {
		s.recheck()
	}
}

// SetAllChecked checks or unchecks every selectable row, including descendants
// of collapsed branches and branches with unknown children. It has no effect
// after Close.
func (s *State) SetAllChecked(on bool) {
	if s.closed {
		return
	}
	changed := false
	for _, id := range s.roots {
		if s.setSubtree(id, on) {
			changed = true
		}
	}
	if changed {
		s.recheck()
	}
}

func combineTreeChecks(states []ui.CheckState) ui.CheckState {
	if len(states) == 0 {
		return ui.CheckOff
	}
	all, any := true, false
	for _, st := range states {
		all = all && st == ui.CheckOn
		any = any || st != ui.CheckOff
	}
	if all {
		return ui.CheckOn
	}
	if any {
		return ui.CheckMixed
	}
	return ui.CheckOff
}
func (s *State) recheck() {
	s.checks = make(map[string]ui.CheckState, len(s.nodes))
	s.eligible = make(map[string]int, len(s.nodes))
	clear(s.leafIDs)
	s.leafIDs = s.leafIDs[:0]
	clear(s.pendingIDs)
	s.pendingIDs = s.pendingIDs[:0]
	s.eligibleTotal = 0
	s.hasDisabled = false
	var walk func(string) ui.CheckState
	walk = func(id string) ui.CheckState {
		n := s.nodes[id]
		if n.disabled {
			s.hasDisabled = true
		}
		states := make([]ui.CheckState, 0, len(n.children)+1)
		eligible := 0
		for _, kid := range n.children {
			st := walk(kid)
			if s.eligible[kid] > 0 {
				states = append(states, st)
				eligible += s.eligible[kid]
			}
		}
		own := ui.CheckOff
		if s.on[id] {
			own = ui.CheckOn
		}
		if n.unknownChildren || len(n.children) == 0 {
			states = append(states, own)
			eligible++
		}
		st := combineTreeChecks(states)
		if n.disabled {
			eligible = 0
		}
		s.checks[id], s.eligible[id] = st, eligible
		if st == ui.CheckOn && eligible > 0 {
			if n.unknownChildren {
				s.pendingIDs = append(s.pendingIDs, id)
			}
			if !s.branch(id) {
				s.leafIDs = append(s.leafIDs, id)
			}
		}
		return st
	}
	states := make([]ui.CheckState, 0, len(s.roots))
	for _, id := range s.roots {
		st := walk(id)
		if s.eligible[id] > 0 {
			states = append(states, st)
			s.eligibleTotal += s.eligible[id]
		}
	}
	s.all = combineTreeChecks(states)
}

// CanSelect reports whether the subtree rooted at id contains an enabled leaf
// or an enabled branch with unknown children. It returns false after Close.
func (s *State) CanSelect(id string) bool { return !s.closed && s.eligible[id] > 0 }

// HasSelectableRows reports whether any row in the tree can be checked,
// including rows under collapsed branches. It returns false after Close.
func (s *State) HasSelectableRows() bool { return !s.closed && s.eligibleTotal > 0 }

// RequestChildren begins or refreshes one branch without discarding old rows.
// Dispatch the returned request through the owning host, then ReceiveChildren.
func (s *State) RequestChildren(id string) (TreeTableRequest, bool) {
	n := s.nodes[id]
	if s.closed || n == nil || n.status == TreeTableLoading || !s.branch(id) {
		return TreeTableRequest{}, false
	}
	s.sequence++
	n.request = s.sequence
	n.status = TreeTableLoading
	n.message = ""
	s.revision++
	return TreeTableRequest{ID: id, Token: n.request, owner: s}, true
}

// ReceiveChildren adopts one reply on the original UI thread. Failed reads keep
// existing children. Invalid snapshots fail visibly and preserve the old tree.
func (s *State) ReceiveChildren(req TreeTableRequest, rows []TreeTableRow, loadErr error) error {
	n := s.nodes[req.ID]
	if s.closed || req.owner != s || req.Token == 0 || n == nil || n.request != req.Token || n.status != TreeTableLoading {
		return ErrTreeTableStaleRequest
	}
	if loadErr != nil {
		n.status = TreeTableLoadFailed
		n.message = loadErr.Error()
		s.revision++
		return nil
	}
	inherited := s.CheckState(req.ID) == ui.CheckOn
	// Keep other branches and validate the entire replacement before committing.
	next := make(map[string]*treeTableNode, len(s.nodes))
	for id, node := range s.nodes {
		next[id] = node
	}
	var remove func(string)
	remove = func(id string) {
		node := next[id]
		for _, kid := range node.children {
			remove(kid)
		}
		delete(next, id)
	}
	for _, kid := range n.children {
		remove(kid)
	}
	ids, err := indexTreeRows(rows, req.ID, n.disabled, next)
	if err != nil {
		n.status = TreeTableLoadFailed
		n.message = err.Error()
		s.revision++
		return err
	}
	for id, node := range next {
		if s.nodes[id] != node {
			s.on[id] = s.checks[id] == ui.CheckOn
		}
	}
	s.nodes = next
	n.children = ids
	n.unknownChildren = false
	n.status = TreeTableReady
	n.message = ""
	n.request = 0
	s.on[req.ID] = inherited
	if inherited {
		s.setSubtree(req.ID, true)
	}
	for id := range s.on {
		if next[id] == nil {
			delete(s.on, id)
		}
	}
	s.snapshotChanged()
	return nil
}

func (s *State) snapshotChanged() {
	if key, ok := s.currentKey(); ok && s.nodes[key.id] == nil {
		s.cursor = -1
	}
	for key := range s.outline.Open.All() {
		if !s.branch(key.id) {
			s.outline.Open.Remove(key)
		}
	}
	s.revision++
	s.recheck()
}

func (s *State) currentKey() (treeTableKey, bool) {
	if s.cursor < 0 || s.cursor >= s.outline.Rows() {
		return treeTableKey{}, false
	}
	return s.outline.Item(s.cursor), true
}

// CurrentID is the focused/current native row, independent of checkbox selection.
func (s *State) CurrentID() string {
	key, ok := s.currentKey()
	if !ok || key.notice || s.nodes[key.id] == nil {
		return ""
	}
	return key.id
}

// SetExpanded changes presentation only; it does not start host I/O.
func (s *State) SetExpanded(id string, open bool) {
	if s.closed || !s.branch(id) {
		return
	}
	key := treeTableKey{id: id}
	if s.outline.Open.Has(key) == open {
		return
	}
	// A batch of programmatic changes can leave the open count unchanged.
	s.openCount = -1
	if open {
		s.outline.Open.Add(key)
		return
	}
	if current, ok := s.currentKey(); ok {
		for parent := current.id; parent != ""; {
			if parent == id {
				for i := range s.outline.Rows() {
					if s.outline.Item(i) == key {
						s.cursor = i
						break
					}
				}
				break
			}
			n := s.nodes[parent]
			if n == nil {
				break
			}
			parent = n.parent
		}
	}
	s.outline.Open.Remove(key)
}

// ExpandLoaded opens known branches without fetching unknown descendants.
func (s *State) ExpandLoaded() {
	if s.closed {
		return
	}
	for id, n := range s.nodes {
		if len(n.children) > 0 {
			s.outline.Open.Add(treeTableKey{id: id})
		}
	}
}

// CollapseAll collapses every branch, including nested branches, and preserves
// checkbox selection. It has no effect after Close.
func (s *State) CollapseAll() {
	if s.closed {
		return
	}
	for _, id := range s.roots {
		s.SetExpanded(id, false)
	}
	s.outline.Open.Clear()
}

// Close permanently disables row interaction and rejects new child requests.
// ReplaceRows then returns ErrTreeTableClosed and ReceiveChildren returns
// ErrTreeTableStaleRequest. The last rows and checkbox states remain readable.
func (s *State) Close() { s.closed = true; clearTreeExpansionHook(&s.outline) }

func (s *State) prepareRows(compare func(column, a, b string) int) int {
	orderChanged := s.order == nil || s.orderedRevision != s.revision || s.sorted != s.Sort
	openCount := s.outline.Open.Len()
	if !orderChanged && s.openCount == openCount {
		return -1
	}
	if orderChanged {
		s.prepareOrder(compare)
	}
	s.openCount = s.outline.Open.Len()
	if key, ok := s.currentKey(); ok {
		// Native list selection searches near the old index. Resolve the key
		// against the new visible rows so a large move keeps the same row.
		target := key
		if key.notice && s.LoadState(key.id) == TreeTableReady {
			target.notice = false
		}
		next := s.visibleIndex(target)
		if target != key && next == s.cursor {
			// Native reconciliation still remembers the notice at this index.
			// Restore the replacement cursor once List has reconciled its keys.
			s.cursor = -1
			return next
		}
		s.cursor = next
	}
	return -1
}

const maxPrepareOrderAttempts = 4

func (s *State) prepareOrder(compare func(column, a, b string) int) {
	buildOrder := func(allowCompare bool) (bool, []treeTableKey, map[string][]treeTableKey, ui.SortOrder, uint64) {
		rev := s.revision
		sortOrder := s.Sort
		roots := s.roots
		nodes := s.nodes
		stale := func() bool {
			return s.revision != rev || s.Sort != sortOrder || s.closed
		}
		useCompare := allowCompare && compare != nil && sortOrder.Column != "" && !s.closed
		order := func(ids []string) ([]treeTableKey, bool) {
			keys := make([]treeTableKey, len(ids))
			for i, id := range ids {
				keys[i] = treeTableKey{id: id}
			}
			if useCompare && len(keys) > 1 {
				slices.SortStableFunc(keys, func(a, b treeTableKey) int {
					if stale() {
						return 0
					}
					n := compare(sortOrder.Column, a.id, b.id)
					if stale() {
						return 0
					}
					if sortOrder.Descending {
						if n < 0 {
							return 1
						}
						if n > 0 {
							return -1
						}
					}
					return n
				})
			}
			return keys, !allowCompare || !stale()
		}
		rootOrder, ok := order(roots)
		if !ok {
			return false, nil, nil, ui.SortOrder{}, 0
		}
		childOrder := make(map[string][]treeTableKey, len(nodes))
		for id, n := range nodes {
			if allowCompare && stale() {
				return false, nil, nil, ui.SortOrder{}, 0
			}
			keys, ok := order(n.children)
			if !ok {
				return false, nil, nil, ui.SortOrder{}, 0
			}
			if n.status != TreeTableReady {
				keys = append(keys, treeTableKey{id: id, notice: true})
			}
			childOrder[id] = keys
		}
		if allowCompare && stale() {
			return false, nil, nil, ui.SortOrder{}, 0
		}
		return true, rootOrder, childOrder, sortOrder, rev
	}

	for range maxPrepareOrderAttempts {
		if ok, rootOrder, childOrder, sortOrder, rev := buildOrder(true); ok {
			s.rootOrder, s.order = rootOrder, childOrder
			s.sorted, s.orderedRevision = sortOrder, rev
			return
		}
	}
	// A comparator that mutates the tree on every pass cannot settle a sorted
	// order. Publish an unsorted order from the latest snapshot so keys and
	// nodes remain consistent without risking unbounded reentrancy.
	_, rootOrder, childOrder, sortOrder, rev := buildOrder(false)
	s.rootOrder, s.order = rootOrder, childOrder
	s.sorted, s.orderedRevision = sortOrder, rev
}

func (s *State) visibleIndex(target treeTableKey) int {
	index := 0
	var find func([]treeTableKey) bool
	find = func(keys []treeTableKey) bool {
		for _, key := range keys {
			if key == target {
				return true
			}
			index++
			if s.outline.Open.Has(key) && find(s.children(key)) {
				return true
			}
		}
		return false
	}
	if find(s.rootOrder) {
		return index
	}
	return -1
}
func (s *State) children(key treeTableKey) []treeTableKey {
	if key.notice {
		return nil
	}
	keys := s.order[key.id]
	if len(keys) == 0 {
		return nil
	}
	return keys
}
