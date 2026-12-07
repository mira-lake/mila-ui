package treetable

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"weak"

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
	row    *treeTableNode
	notice bool
}

// String formats the row ID and notice role as a short, deterministic key
// for native automation and inspection without struct punctuation.
func (k treeTableKey) String() string {
	if k.row == nil || k.row.id == "" {
		return ""
	}
	if k.notice {
		return "notice:" + k.row.id
	}
	return "row:" + k.row.id
}

type treeTableNode struct {
	id, label string
	parent    string
	children  []string
	// Refreshing a known snapshot can change status without making it unknown.
	unknownChildren bool
	status          TreeTableLoadState
	message         string
	request         uint64
	eligible        int
	check           ui.CheckState
	disabled        bool
	labelDetached   bool
	depth           int
}

// State retains one window's hierarchy, open rows, native cursor,
// column layout, sort request and independent cascading checkbox selection.
// ReplaceRows/ReceiveChildren run on the UI thread, as does native input.
type State struct {
	Sort                                ui.SortOrder
	outline                             *ui.OutlineState[treeTableKey]
	pendingCursor                       treeTableKey
	previousOutline                     weak.Pointer[ui.OutlineState[treeTableKey]]
	cursor                              int
	openCount                           int
	nodes                               map[string]*treeTableNode
	nodesPeak                           int
	roots                               []string
	order                               treeTableOrder
	rootOrder                           []treeTableKey
	sorted                              ui.SortOrder
	revision, orderedRevision, sequence uint64
	eligibleTotal                       int
	selectableInit                      bool
	lastSelectable                      bool
	leafIDs, pendingIDs                 []string
	hasDisabled                         bool
	lockAll                             bool
	lockedOpen                          ui.Selection[treeTableKey]
	knownOpen                           map[treeTableKey]struct{}
	revealChildOf                       treeTableKey
	subtleScope                         subtleTreeScope
	closed                              bool
}

// NewTreeTableState constructs an initialized State value.
func NewTreeTableState(rows []TreeTableRow) (*State, error) {
	s := &State{cursor: -1}
	if err := s.ReplaceRows(rows); err != nil {
		return nil, err
	}
	s.outline = &ui.OutlineState[treeTableKey]{Generation: 1}
	return s, nil
}

func (s *State) indexTreeRows(rows []TreeTableRow, parent *treeTableNode, inheritCheck bool, nodes map[string]*treeTableNode, reserved func(string) bool) ([]string, error) {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.ID == "" {
			return nil, errors.New("tree table: empty row ID")
		}
		if nodes[row.ID] != nil || (reserved != nil && reserved(row.ID)) {
			return nil, fmt.Errorf("tree table: duplicate row ID %q", row.ID)
		}
		n := &treeTableNode{id: row.ID, label: row.Label, disabled: row.Disabled}
		if parent != nil {
			n.parent = parent.id
			n.disabled = n.disabled || parent.disabled
			n.depth = parent.depth + 1
		}
		if n.label == "" {
			n.label = row.ID
		}
		if row.HasChildren && row.Children == nil {
			n.unknownChildren = true
			n.status = TreeTableUnloaded
		}
		nodes[row.ID] = n
		if len(row.Children) > 0 {
			children, err := s.indexTreeRows(row.Children, n, inheritCheck, nodes, reserved)
			if err != nil {
				return nil, err
			}
			n.children = children
		} else {
			// The old snapshot remains readable until the new index is valid.
			inherited := inheritCheck && !n.disabled
			wasChecked := s.CheckState(row.ID) == ui.CheckOn
			n.check = checkValue(inherited || wasChecked)
		}
		ids = append(ids, row.ID)
	}
	return ids, nil
}

// ReplaceRows adopts an authoritative full known snapshot atomically. Stable
// open/check IDs survive; omitted IDs and in-flight loads do not. Call after
// source values used by Compare change, even if hierarchy is unchanged.
func (s *State) ReplaceRows(rows []TreeTableRow) error {
	if s == nil || s.closed {
		return ErrTreeTableClosed
	}
	nodes := make(map[string]*treeTableNode, len(rows))
	roots, err := s.indexTreeRows(rows, nil, false, nodes, nil)
	if err != nil {
		return err
	}
	s.roots = roots
	s.replaceIndex(nodes)
	s.finishSnapshot()
	return nil
}

func (s *State) branch(id string) bool {
	n := s.nodes[id]
	return n != nil && (len(n.children) > 0 || n.status != TreeTableReady)
}

// IsExpanded reports whether id is marked expanded, even if an ancestor is collapsed.
func (s *State) IsExpanded(id string) bool {
	if s == nil {
		return false
	}
	outline := s.activeOutline()
	return outline != nil && outline.Open.Has(treeTableKey{row: s.nodes[id]})
}

// Label returns the row's label, or its ID if no label was supplied.
// It returns an empty string for an unknown ID.
func (s *State) Label(id string) string {
	if s == nil {
		return ""
	}
	if n := s.nodes[id]; n != nil {
		return n.label
	}
	return ""
}

// HasChildren reports whether id has known children or names a branch whose
// children are still unknown. It returns false for a leaf or an unknown ID.
func (s *State) HasChildren(id string) bool {
	if s == nil {
		return false
	}
	return s.branch(id)
}

// LoadState returns the row's child-loading status, including refreshes of
// known children. It returns TreeTableReady for an unknown ID.
func (s *State) LoadState(id string) TreeTableLoadState {
	if s == nil {
		return TreeTableReady
	}
	if n := s.nodes[id]; n != nil {
		return n.status
	}
	return TreeTableReady
}

// LoadError returns the current failure message for a row in TreeTableError,
// or an empty string if there is no recorded error for id. Starting another
// load clears the message.
func (s *State) LoadError(id string) string {
	if s == nil {
		return ""
	}
	if n := s.nodes[id]; n != nil {
		return n.message
	}
	return ""
}

// RequestChildren begins or refreshes one branch without discarding old rows.
// Dispatch the returned request through the owning host, then ReceiveChildren.
func (s *State) RequestChildren(id string) (TreeTableRequest, bool) {
	if s == nil {
		return TreeTableRequest{}, false
	}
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
	if s == nil {
		return ErrTreeTableStaleRequest
	}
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
	inherited := n.check == ui.CheckOn
	ids, err := s.replaceChildIndex(n, rows, inherited)
	if err != nil {
		n.status = TreeTableLoadFailed
		n.message = err.Error()
		s.revision++
		return err
	}
	n.children = ids
	n.unknownChildren = false
	n.status = TreeTableReady
	n.message = ""
	n.request = 0
	n.check = checkValue(inherited)
	s.finishSnapshot()
	return nil
}

// Stage a reply before changing any live key or node. For large branches
// index the surviving rows directly in the new map.
func (s *State) replaceChildIndex(parent *treeTableNode, rows []TreeTableRow, inheritCheck bool) ([]string, error) {
	oldCount := s.countRows(parent.children)
	retained := len(s.nodes) - oldCount
	half := len(s.nodes) / 2
	rebuild := max(oldCount, len(rows)) > half
	var oldSubtree, next map[string]*treeTableNode
	var reserved func(string) bool
	if rebuild {
		next = make(map[string]*treeTableNode, retained+len(rows))
		s.copyRows(next, s.roots, parent)
	} else {
		next = make(map[string]*treeTableNode, len(rows))
		if oldCount != 0 {
			oldSubtree = make(map[string]*treeTableNode, oldCount)
			s.copyRows(oldSubtree, parent.children, nil)
		}
		reserved = func(id string) bool { return s.nodes[id] != nil && oldSubtree[id] == nil }
	}
	ids, err := s.indexTreeRows(rows, parent, inheritCheck, next, reserved)
	if err != nil {
		return nil, err
	}
	// Nested replies can be large even with one immediate child. Rebuilding
	// also releases spare buckets after a series of small removals.
	if !rebuild && (len(next) > half || s.nodesPeak > 2*(retained+len(next))) {
		s.copyRows(next, s.roots, parent)
		rebuild = true
	}
	if rebuild {
		s.replaceIndex(next)
	} else {
		// Equal IDs in the two snapshots may use different string storage.
		// Remove the old keys before installing the validated snapshot's IDs.
		for id := range oldSubtree {
			delete(s.nodes, id)
		}
		reuseTreeNodes(oldSubtree, next)
		maps.Copy(s.nodes, next)
		s.nodesPeak = max(s.nodesPeak, len(s.nodes))
	}
	return ids, nil
}

func (s *State) copyRows(dst map[string]*treeTableNode, ids []string, skipChildrenOf *treeTableNode) {
	for _, id := range ids {
		n := s.nodes[id]
		dst[n.id] = n
		if n != skipChildrenOf {
			s.copyRows(dst, n.children, skipChildrenOf)
		}
	}
}

func (s *State) countRows(ids []string) int {
	count := len(ids)
	for _, id := range ids {
		count += s.countRows(s.nodes[id].children)
	}
	return count
}

// Native keys and deferred input refer to nodes. After validation, preserve
// surviving identities and release all fields of removed rows.
func reuseTreeNodes(previous, next map[string]*treeTableNode) {
	for id, old := range previous {
		switch n := next[id]; {
		case n == nil:
			*old = treeTableNode{}
		case n != old:
			*old = *n
			next[n.id] = old
		}
	}
}

func (s *State) replaceIndex(next map[string]*treeTableNode) {
	if s.outline != nil {
		reuseTreeNodes(s.nodes, next)
	}
	s.nodes = next
	s.nodesPeak = len(next)
}

func (s *State) finishSnapshot() {
	s.retireOutline()
	s.revision++
	s.resetChecks()
}

func (s *State) activeOutline() *ui.OutlineState[treeTableKey] {
	if previous := s.previousOutline.Value(); previous != nil {
		return previous
	}
	return s.outline
}

// A window can still be displaying the previous frame when a snapshot arrives.
// Let that window finish handling input, while a model retained on its own
// keeps only the current disclosures, column layout and cursor.
func (s *State) retireOutline() {
	old := s.activeOutline()
	if old == nil {
		return
	}
	key, ok := s.currentKey()
	if !ok {
		s.cursor = -1
		key = treeTableKey{}
	}
	s.pendingCursor = key
	if s.closed {
		clearTreeExpansionHook(old)
	}
	if old.Rows() > 0 {
		s.previousOutline = weak.Make(old)
	}
	var open ui.Selection[treeTableKey]
	s.lockedOpen = ui.Selection[treeTableKey]{}
	for key := range old.Open.All() {
		if s.branch(key.row.id) {
			open.Add(key)
			if s.lockAll || key.row.disabled {
				s.lockedOpen.Add(key)
			}
		}
	}
	if !reportsTreeExpansion {
		s.syncKnownOpen(open)
	}
	if s.revealChildOf.row != nil && !open.Has(s.revealChildOf) {
		s.revealChildOf = treeTableKey{}
	}
	old.Open = open
	s.outline = &ui.OutlineState[treeTableKey]{
		Open:       open,
		List:       ui.ListState{Columns: old.List.Columns},
		Generation: old.Generation,
	}
}

// Locking a whole table also protects ordinary branches against native
// input that started before the table was disabled.
func (s *State) lockDisclosures(outline *ui.OutlineState[treeTableKey], all bool) {
	if s.lockAll == all {
		return
	}
	s.lockAll = all
	if all {
		for key := range outline.Open.All() {
			s.lockedOpen.Add(key)
		}
		return
	}
	for key := range s.lockedOpen.All() {
		if !key.row.disabled {
			s.lockedOpen.Remove(key)
		}
	}
}

func (s *State) currentKey() (treeTableKey, bool) {
	key := s.pendingCursor
	if outline := s.activeOutline(); outline != nil && outline.Rows() > 0 {
		if s.cursor < 0 || s.cursor >= outline.Rows() {
			return treeTableKey{}, false
		}
		key = outline.Item(s.cursor)
	}
	return key, key.row != nil && key.row.id != ""
}

// CurrentID is the focused/current native row, independent of checkbox selection.
func (s *State) CurrentID() string {
	if s == nil {
		return ""
	}
	key, ok := s.currentKey()
	if !ok || key.notice {
		return ""
	}
	return key.row.id
}

// SetExpanded changes presentation only; it does not start host I/O.
func (s *State) SetExpanded(id string, open bool) {
	if s == nil || s.closed || !s.branch(id) {
		return
	}
	key := treeTableKey{row: s.nodes[id]}
	// Disabled disclosures follow host changes even when the outline
	// processes native input in the same build.
	if s.lockAll || key.row.disabled {
		if open {
			s.lockedOpen.Add(key)
		} else {
			s.lockedOpen.Remove(key)
		}
	}
	if s.IsExpanded(id) == open {
		return
	}
	// A batch of programmatic changes can leave the open count unchanged.
	s.openCount = -1
	if s.outline == nil {
		s.outline = &ui.OutlineState[treeTableKey]{Generation: 1}
	}
	outline := s.activeOutline()
	if open {
		outline.Open.Add(key)
		s.addKnownOpen(key)
		s.outline.Open = outline.Open
		return
	}
	if s.revealChildOf == key {
		s.revealChildOf = treeTableKey{}
	}
	if current, ok := s.currentKey(); ok {
		for parent := current.row.id; parent != ""; {
			if parent == id {
				s.pendingCursor = key
				for i := range outline.Rows() {
					if outline.Item(i) == key {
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
	outline.Open.Remove(key)
	if !reportsTreeExpansion {
		delete(s.knownOpen, key)
	}
	s.outline.Open = outline.Open
}

func (s *State) addKnownOpen(key treeTableKey) {
	if reportsTreeExpansion {
		return
	}
	if s.knownOpen == nil {
		s.knownOpen = make(map[treeTableKey]struct{})
	}
	s.knownOpen[key] = struct{}{}
}

func (s *State) markInteractiveExpand(key treeTableKey) {
	if key.row == nil || key.notice {
		return
	}
	s.addKnownOpen(key)
	// Preserve the shallowest/first triggered branch in a recursive expansion
	// batch so deeper descendants do not scroll the triggered parent out of view.
	if s.revealChildOf.row == nil || key.row.depth < s.revealChildOf.row.depth {
		s.revealChildOf = key
	}
}

func (s *State) firstNewlyExpanded(open ui.Selection[treeTableKey]) treeTableKey {
	if reportsTreeExpansion {
		return treeTableKey{}
	}
	for key := range open.All() {
		if _, known := s.knownOpen[key]; !known && key.row != nil && !key.notice && !key.row.disabled {
			return s.findExpanded(s.rootOrder, open)
		}
	}
	return treeTableKey{}
}

func (s *State) findExpanded(keys []treeTableKey, open ui.Selection[treeTableKey]) treeTableKey {
	for _, key := range keys {
		if key.row == nil || key.notice || key.row.disabled || !open.Has(key) {
			continue
		}
		if _, known := s.knownOpen[key]; !known {
			return key
		}
		if found := s.findExpanded(s.order.children(key), open); found.row != nil {
			return found
		}
	}
	return treeTableKey{}
}

func (s *State) syncKnownOpen(open ui.Selection[treeTableKey]) {
	if reportsTreeExpansion {
		return
	}
	if open.Len() == 0 {
		if len(s.knownOpen) > 0 {
			clear(s.knownOpen)
		}
		return
	}
	for key := range s.knownOpen {
		if !open.Has(key) {
			delete(s.knownOpen, key)
		}
	}
	if s.knownOpen == nil {
		s.knownOpen = make(map[treeTableKey]struct{}, open.Len())
	}
	for key := range open.All() {
		if _, ok := s.knownOpen[key]; !ok {
			s.knownOpen[key] = struct{}{}
		}
	}
}

// ExpandLoaded opens known branches without fetching unknown descendants.
func (s *State) ExpandLoaded() {
	if s == nil || s.closed {
		return
	}
	for _, n := range s.nodes {
		if len(n.children) > 0 {
			s.SetExpanded(n.id, true)
		}
	}
}

// CollapseAll collapses every branch, including nested branches, and preserves
// checkbox selection. It has no effect after Close.
func (s *State) CollapseAll() {
	if s == nil || s.closed || s.outline == nil {
		return
	}
	for _, id := range s.roots {
		s.SetExpanded(id, false)
	}
	outline := s.activeOutline()
	outline.Open.Clear()
	s.lockedOpen.Clear()
	clear(s.knownOpen)
	s.revealChildOf = treeTableKey{}
	s.outline.Open = outline.Open
}

// Close permanently disables row interaction and rejects new child requests.
// ReplaceRows then returns ErrTreeTableClosed and ReceiveChildren returns
// ErrTreeTableStaleRequest. The last rows and checkbox states remain readable.
func (s *State) Close() {
	if s == nil || s.closed {
		return
	}
	s.closed = true
	s.lockAll = true
	s.revealChildOf = treeTableKey{}
	s.retireOutline()
	s.trimCheckIDs()
}

func (s *State) prepareRows(compare func(column, a, b string) int) int {
	if s.outline == nil {
		s.outline = &ui.OutlineState[treeTableKey]{Generation: 1}
	}
	orderChanged := s.order == nil || s.orderedRevision != s.revision || s.sorted != s.Sort
	openCount := s.activeOutline().Open.Len()
	if !orderChanged && s.openCount == openCount {
		return -1
	}
	if orderChanged {
		s.prepareOrder(compare)
	}
	s.openCount = s.activeOutline().Open.Len()
	if key, ok := s.currentKey(); ok {
		// Native list selection searches near the old index. Resolve the key
		// against the new visible rows so a large move keeps the same row.
		target := key
		if key.notice && s.LoadState(key.row.id) == TreeTableReady {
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
	buildOrder := func(allowCompare bool) (bool, []treeTableKey, treeTableOrder, ui.SortOrder, uint64) {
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
				keys[i] = treeTableKey{row: nodes[id]}
			}
			if useCompare && len(keys) > 1 {
				slices.SortStableFunc(keys, func(a, b treeTableKey) int {
					if stale() {
						return 0
					}
					n := compare(sortOrder.Column, a.row.id, b.row.id)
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
		childOrder := make(treeTableOrder)
		for _, n := range nodes {
			if allowCompare && stale() {
				return false, nil, nil, ui.SortOrder{}, 0
			}
			if len(n.children) == 0 && n.status == TreeTableReady {
				continue
			}
			keys, ok := order(n.children)
			if !ok {
				return false, nil, nil, ui.SortOrder{}, 0
			}
			if n.status != TreeTableReady {
				keys = append(keys, treeTableKey{row: n, notice: true})
			}
			childOrder[n] = keys
		}
		if allowCompare && stale() {
			return false, nil, nil, ui.SortOrder{}, 0
		}
		return true, rootOrder, childOrder, sortOrder, rev
	}

	for range maxPrepareOrderAttempts {
		if ok, rootOrder, childOrder, sortOrder, rev := buildOrder(true); ok {
			s.publishOrder(rootOrder, childOrder, sortOrder, rev)
			return
		}
	}
	// A comparator that mutates the tree on every pass cannot settle a sorted
	// order. Publish an unsorted order from the latest snapshot so keys and
	// nodes remain consistent without risking unbounded reentrancy.
	_, rootOrder, childOrder, sortOrder, rev := buildOrder(false)
	s.publishOrder(rootOrder, childOrder, sortOrder, rev)
}

func (s *State) publishOrder(rootOrder []treeTableKey, childOrder treeTableOrder, sortOrder ui.SortOrder, rev uint64) {
	if s.order != nil && (!slices.Equal(s.rootOrder, rootOrder) ||
		!maps.EqualFunc(s.order, childOrder, slices.Equal[[]treeTableKey])) {
		s.outline.Generation = max(1, s.outline.Generation+1)
	}
	s.rootOrder, s.order = rootOrder, childOrder
	s.sorted, s.orderedRevision = sortOrder, rev
}

func (s *State) visibleIndex(target treeTableKey) int {
	index := 0
	outline := s.activeOutline()
	var find func([]treeTableKey) bool
	find = func(keys []treeTableKey) bool {
		for _, key := range keys {
			if key == target {
				return true
			}
			index++
			if outline.Open.Has(key) && find(s.order.children(key)) {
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

type treeTableOrder map[*treeTableNode][]treeTableKey

func (order treeTableOrder) children(key treeTableKey) []treeTableKey {
	if key.notice {
		return nil
	}
	return order[key.row]
}
