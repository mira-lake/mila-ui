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
	owner *TreeTableState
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

// TreeTableState retains one window's hierarchy, open rows, native cursor,
// column layout, sort request and independent cascading checkbox selection.
// ReplaceRows/ReceiveChildren run on the UI thread, as does native input.
type TreeTableState struct {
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
	closed                              bool
}

// NewTreeTableState constructs an initialized TreeTableState value.
func NewTreeTableState(rows []TreeTableRow) (*TreeTableState, error) {
	s := &TreeTableState{cursor: -1}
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
func (s *TreeTableState) ReplaceRows(rows []TreeTableRow) error {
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

func (s *TreeTableState) branch(id string) bool {
	n := s.nodes[id]
	return n != nil && (len(n.children) > 0 || n.status != TreeTableReady)
}

// IsExpanded performs the IsExpanded operation on this treetable state.
func (s *TreeTableState) IsExpanded(id string) bool { return s.outline.Open.Has(treeTableKey{id: id}) }

// Label performs the Label operation on this treetable state.
func (s *TreeTableState) Label(id string) string {
	if n := s.nodes[id]; n != nil {
		return n.label
	}
	return ""
}

// HasChildren performs the HasChildren operation on this treetable state.
func (s *TreeTableState) HasChildren(id string) bool { return s.branch(id) }

// LoadState performs the LoadState operation on this treetable state.
func (s *TreeTableState) LoadState(id string) TreeTableLoadState {
	if n := s.nodes[id]; n != nil {
		return n.status
	}
	return TreeTableReady
}

// LoadError performs the LoadError operation on this treetable state.
func (s *TreeTableState) LoadError(id string) string {
	if n := s.nodes[id]; n != nil {
		return n.message
	}
	return ""
}

// CheckState performs the CheckState operation on this treetable state.
func (s *TreeTableState) CheckState(id string) ui.CheckState { return s.checks[id] }

// AllCheckState performs the AllCheckState operation on this treetable state.
func (s *TreeTableState) AllCheckState() ui.CheckState { return s.all }

// CheckedLeafIDs returns only known terminal rows, never ancestor rollups.
// PendingBranchIDs identifies checked branches with unknown child results.
// Do not infer a total count or spend from unknown descendants.
func (s *TreeTableState) CheckedLeafIDs() []string { return slices.Clone(s.leafIDs) }

// CheckedLeafCount performs the CheckedLeafCount operation on this treetable state.
func (s *TreeTableState) CheckedLeafCount() int { return len(s.leafIDs) }

// PendingBranchCount performs the PendingBranchCount operation on this treetable state.
func (s *TreeTableState) PendingBranchCount() int { return len(s.pendingIDs) }

// PendingBranchIDs performs the PendingBranchIDs operation on this treetable state.
func (s *TreeTableState) PendingBranchIDs() []string { return slices.Clone(s.pendingIDs) }

func (s *TreeTableState) setSubtree(id string, on bool) {
	n := s.nodes[id]
	if n == nil || n.disabled {
		return
	}
	s.on[id] = on
	for _, kid := range n.children {
		s.setSubtree(kid, on)
	}
}

// SetChecked performs the SetChecked operation on this treetable state.
func (s *TreeTableState) SetChecked(id string, on bool) {
	if s.closed {
		return
	}
	s.setSubtree(id, on)
	s.recheck()
}

// SetAllChecked performs the SetAllChecked operation on this treetable state.
func (s *TreeTableState) SetAllChecked(on bool) {
	if s.closed {
		return
	}
	for _, id := range s.roots {
		s.setSubtree(id, on)
	}
	s.recheck()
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
func (s *TreeTableState) recheck() {
	s.checks = make(map[string]ui.CheckState, len(s.nodes))
	s.eligible = make(map[string]int, len(s.nodes))
	clear(s.leafIDs)
	s.leafIDs = s.leafIDs[:0]
	clear(s.pendingIDs)
	s.pendingIDs = s.pendingIDs[:0]
	s.eligibleTotal = 0
	var walk func(string) ui.CheckState
	walk = func(id string) ui.CheckState {
		n := s.nodes[id]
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

// CanSelect performs the CanSelect operation on this treetable state.
func (s *TreeTableState) CanSelect(id string) bool { return !s.closed && s.eligible[id] > 0 }

// HasSelectableRows performs the HasSelectableRows operation on this treetable state.
func (s *TreeTableState) HasSelectableRows() bool { return !s.closed && s.eligibleTotal > 0 }

// RequestChildren begins or refreshes one branch without discarding old rows.
// Dispatch the returned request through the owning host, then ReceiveChildren.
func (s *TreeTableState) RequestChildren(id string) (TreeTableRequest, bool) {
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
func (s *TreeTableState) ReceiveChildren(req TreeTableRequest, rows []TreeTableRow, loadErr error) error {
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

func (s *TreeTableState) snapshotChanged() {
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

func (s *TreeTableState) currentKey() (treeTableKey, bool) {
	if s.cursor < 0 || s.cursor >= s.outline.Rows() {
		return treeTableKey{}, false
	}
	return s.outline.Item(s.cursor), true
}

// CurrentID is the focused/current native row, independent of checkbox selection.
func (s *TreeTableState) CurrentID() string {
	key, ok := s.currentKey()
	if !ok || key.notice || s.nodes[key.id] == nil {
		return ""
	}
	return key.id
}

// SetExpanded changes presentation only; it does not start host I/O.
func (s *TreeTableState) SetExpanded(id string, open bool) {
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
func (s *TreeTableState) ExpandLoaded() {
	if s.closed {
		return
	}
	for id, n := range s.nodes {
		if len(n.children) > 0 {
			s.outline.Open.Add(treeTableKey{id: id})
		}
	}
}

// CollapseAll performs the CollapseAll operation on this treetable state.
func (s *TreeTableState) CollapseAll() {
	if s.closed {
		return
	}
	for _, id := range s.roots {
		s.SetExpanded(id, false)
	}
	s.outline.Open.Clear()
}

// Close performs the Close operation on this treetable state.
func (s *TreeTableState) Close() { s.closed = true; clearTreeExpansionHook(&s.outline) }

func (s *TreeTableState) prepareRows(compare func(column, a, b string) int) int {
	orderChanged := s.order == nil || s.orderedRevision != s.revision || s.sorted != s.Sort
	openCount := s.outline.Open.Len()
	if !orderChanged && s.openCount == openCount {
		return -1
	}
	if orderChanged {
		s.prepareOrder(compare)
	}
	s.openCount = openCount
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

func (s *TreeTableState) prepareOrder(compare func(column, a, b string) int) {
	s.order = make(map[string][]treeTableKey, len(s.nodes))
	order := func(ids []string) []treeTableKey {
		keys := make([]treeTableKey, len(ids))
		for i, id := range ids {
			keys[i] = treeTableKey{id: id}
		}
		if compare != nil && s.Sort.Column != "" {
			slices.SortStableFunc(keys, func(a, b treeTableKey) int {
				n := compare(s.Sort.Column, a.id, b.id)
				if s.Sort.Descending {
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
		return keys
	}
	s.rootOrder = order(s.roots)
	for id, n := range s.nodes {
		keys := order(n.children)
		if n.status != TreeTableReady {
			keys = append(keys, treeTableKey{id: id, notice: true})
		}
		s.order[id] = keys
	}
	s.sorted, s.orderedRevision = s.Sort, s.revision
}

func (s *TreeTableState) visibleIndex(target treeTableKey) int {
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
func (s *TreeTableState) children(key treeTableKey) []treeTableKey {
	if key.notice {
		return nil
	}
	keys := s.order[key.id]
	if len(keys) == 0 {
		return nil
	}
	return keys
}
