package treetable

import (
	"errors"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/treetablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/tablecolumns"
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

type treeTableKey = treetablecore.Key
type treeTableNode = treetablecore.Node

func readTreeRow(r TreeTableRow) treetablecore.RowInput[TreeTableRow] {
	return treetablecore.RowInput[TreeTableRow]{
		ID:          r.ID,
		Label:       r.Label,
		Children:    r.Children,
		HasChildren: r.HasChildren,
		Disabled:    r.Disabled,
	}
}

func toCoreSort(order ui.SortOrder) treetablecore.SortOrder {
	return treetablecore.SortOrder{Column: order.Column, Descending: order.Descending}
}

func toUILoadState(status treetablecore.LoadState) TreeTableLoadState {
	switch status {
	case treetablecore.LoadUnloaded:
		return TreeTableUnloaded
	case treetablecore.LoadLoading:
		return TreeTableLoading
	case treetablecore.LoadFailed:
		return TreeTableLoadFailed
	default:
		return TreeTableReady
	}
}

// State retains one window's hierarchy, open rows, active row cursor,
// column layout, sort request, and independent cascading checkbox selection.
// ReplaceRows and ReceiveChildren run on the UI thread, as does native input.
// Zero-value and nil receivers are safe for queries and no-ops for mutations.
type State struct {
	tree        treetablecore.Tree
	open        treetablecore.KeySet
	sortVal     ui.SortOrder
	sortSig     *ui.Signal[ui.SortOrder]
	layoutVal   ui.TableLayout
	layoutSig   *ui.Signal[ui.TableLayout]
	cursorVal   treeTableKey
	cursorSig   *ui.Signal[treeTableKey]
	cursorDirty bool

	snapshotSeq uint64
	structSeq   uint64
	structSig   *ui.Signal[uint64]
	structDirty bool
	openSeq     uint64
	openSig     *ui.Signal[uint64]
	openDirty   bool
	checkSeq    uint64
	checkSig    *ui.Signal[uint64]
	checkDirty  bool
	closedSig   *ui.Signal[bool]
	closedDirty bool

	revealChildOf treeTableKey
	revealSeq     uint64
	revealSig     *ui.Signal[uint64]

	preparing bool
}

// NewTreeTableState constructs an initialized State value.
func NewTreeTableState(rows []TreeTableRow) (*State, error) {
	s := &State{}
	if err := s.ReplaceRows(rows); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *State) structSignal() *ui.Signal[uint64] {
	if s.structSig == nil {
		s.structSig = ui.NewSignal(s.structSeq)
	}
	return s.structSig
}

func (s *State) trackStruct() uint64 {
	return s.structSignal().Get()
}

func (s *State) bumpStruct() {
	s.structSeq++
	if s.preparing {
		s.structDirty = true
		return
	}
	if s.structSig != nil {
		s.structSig.Set(s.structSeq)
	}
}

func (s *State) openSignal() *ui.Signal[uint64] {
	if s.openSig == nil {
		s.openSig = ui.NewSignal(s.openSeq)
	}
	return s.openSig
}

func (s *State) trackOpen() uint64 {
	return s.openSignal().Get()
}

func (s *State) bumpOpen() {
	s.openSeq++
	if s.preparing {
		s.openDirty = true
		return
	}
	if s.openSig != nil {
		s.openSig.Set(s.openSeq)
	}
}

func (s *State) checkSignal() *ui.Signal[uint64] {
	if s.checkSig == nil {
		s.checkSig = ui.NewSignal(s.checkSeq)
	}
	return s.checkSig
}

func (s *State) trackChecks() uint64 {
	return s.checkSignal().Get()
}

func (s *State) bumpChecks() {
	s.checkSeq++
	if s.preparing {
		s.checkDirty = true
		return
	}
	if s.checkSig != nil {
		s.checkSig.Set(s.checkSeq)
	}
}

func (s *State) closedSignal() *ui.Signal[bool] {
	if s.closedSig == nil {
		s.closedSig = ui.NewSignal(s.tree.Closed())
	}
	return s.closedSig
}

func (s *State) trackClosed() bool {
	return s.closedSignal().Get()
}

// Sort returns the current sibling sort order and subscribes when read inside a
// reactive tracking scope.
func (s *State) Sort() ui.SortOrder {
	if s == nil {
		return ui.SortOrder{}
	}
	return s.SortSignal().Get()
}

// SetSort updates the sibling sort order. It has no effect on a nil State.
func (s *State) SetSort(order ui.SortOrder) {
	if s == nil {
		return
	}
	s.sortVal = order
	if s.sortSig != nil {
		s.sortSig.Set(order)
	}
}

// SortSignal returns the reactive signal backing the table's sort order.
// It returns nil for a nil State.
func (s *State) SortSignal() *ui.Signal[ui.SortOrder] {
	if s == nil {
		return nil
	}
	if s.sortSig == nil {
		s.sortSig = ui.NewSignal(s.sortVal)
	}
	return s.sortSig
}

// Layout returns a cloned copy of the saved column layout and subscribes when
// read inside a reactive tracking scope.
func (s *State) Layout() ui.TableLayout {
	if s == nil {
		return ui.TableLayout{}
	}
	if s.layoutSig == nil {
		s.layoutSig = ui.NewSignalFunc(tablecolumns.CloneLayout(s.layoutVal), ui.TableLayout.Equal)
	}
	return tablecolumns.CloneLayout(s.layoutSig.Get())
}

// SetLayout updates the saved column layout. It has no effect on a nil State.
func (s *State) SetLayout(layout ui.TableLayout) {
	if s == nil {
		return
	}
	clean := tablecolumns.CloneLayout(layout)
	s.layoutVal = clean
	if s.layoutSig != nil {
		s.layoutSig.Set(tablecolumns.CloneLayout(clean))
	}
}

// LayoutSignal returns the reactive signal backing the table's column layout.
// It returns nil for a nil State.
func (s *State) LayoutSignal() *ui.Signal[ui.TableLayout] {
	if s == nil {
		return nil
	}
	if s.layoutSig == nil {
		s.layoutSig = ui.NewSignalFunc(tablecolumns.CloneLayout(s.layoutVal), ui.TableLayout.Equal)
	}
	return s.layoutSig
}

func (s *State) cursorSignal() *ui.Signal[treeTableKey] {
	if s.cursorSig == nil {
		s.cursorSig = ui.NewSignal(s.cursorVal)
	}
	return s.cursorSig
}

func (s *State) currentKeyPeek() treeTableKey {
	if s.cursorSig != nil {
		return s.cursorSig.Peek()
	}
	return s.cursorVal
}

func (s *State) setCursor(key treeTableKey) {
	s.cursorVal = key
	if !s.preparing && s.cursorSig != nil {
		s.cursorDirty = false
		s.cursorSig.Set(key)
		return
	}
	s.cursorDirty = true
}

func (s *State) revealSignal() *ui.Signal[uint64] {
	if s.revealSig == nil {
		s.revealSig = ui.NewSignal(s.revealSeq).OwnedWrite()
	}
	return s.revealSig
}

// ReplaceRows adopts an authoritative full known snapshot atomically. Stable
// open/check IDs survive; omitted IDs and in-flight loads do not. Call after
// source values used by Compare change, even if hierarchy is unchanged.
func (s *State) ReplaceRows(rows []TreeTableRow) error {
	if s == nil || s.tree.Closed() {
		return ErrTreeTableClosed
	}
	if err := treetablecore.ReplaceRowsFunc(&s.tree, rows, readTreeRow); err != nil {
		if errors.Is(err, treetablecore.ErrClosed) {
			return ErrTreeTableClosed
		}
		return err
	}
	s.snapshotSeq++
	s.pruneAfterSnapshot()
	s.bumpOpen()
	s.bumpChecks()
	s.bumpStruct()
	return nil
}

// IsExpanded reports whether id is marked expanded, even if an ancestor is collapsed.
func (s *State) IsExpanded(id string) bool {
	if s == nil {
		return false
	}
	s.trackOpen()
	n := s.tree.Node(id)
	return n != nil && s.open.Has(treeTableKey{Row: n})
}

func (s *State) isExpandedPeek(id string) bool {
	if s == nil {
		return false
	}
	n := s.tree.Node(id)
	return n != nil && s.open.Has(treeTableKey{Row: n})
}

// Label returns the row's label, or its ID if no label was supplied.
// It returns an empty string for an unknown ID.
func (s *State) Label(id string) string {
	if s == nil {
		return ""
	}
	s.trackStruct()
	return s.tree.Label(id)
}

// HasChildren reports whether id has known children or names a branch whose
// children are still unknown. It returns false for a leaf or an unknown ID.
func (s *State) HasChildren(id string) bool {
	if s == nil {
		return false
	}
	s.trackStruct()
	return s.tree.HasChildren(id)
}

// LoadState returns the row's child-loading status, including refreshes of
// known children. It returns TreeTableReady for an unknown ID.
func (s *State) LoadState(id string) TreeTableLoadState {
	if s == nil {
		return TreeTableReady
	}
	s.trackStruct()
	return toUILoadState(s.tree.LoadState(id))
}

// LoadError returns the current failure message for a row in TreeTableLoadFailed,
// or an empty string if there is no recorded error for id. Starting another
// load clears the message.
func (s *State) LoadError(id string) string {
	if s == nil {
		return ""
	}
	s.trackStruct()
	return s.tree.LoadError(id)
}

// RequestChildren begins or refreshes one branch without discarding old rows.
// Dispatch the returned request through the owning host, then ReceiveChildren.
func (s *State) RequestChildren(id string) (TreeTableRequest, bool) {
	if s == nil {
		return TreeTableRequest{}, false
	}
	req, ok := s.tree.RequestChildren(id)
	if !ok {
		return TreeTableRequest{}, false
	}
	s.bumpStruct()
	return TreeTableRequest{ID: req.ID, Token: req.Token, owner: s}, true
}

// ReceiveChildren adopts one reply on the original UI thread. Failed reads keep
// existing children. Invalid snapshots fail visibly and preserve the old tree.
func (s *State) ReceiveChildren(req TreeTableRequest, rows []TreeTableRow, loadErr error) error {
	if s == nil || req.owner != s {
		return ErrTreeTableStaleRequest
	}
	adopted, err := treetablecore.ReceiveChildrenFunc(&s.tree, s.tree.BindRequest(req.ID, req.Token), rows, loadErr, readTreeRow)
	if errors.Is(err, treetablecore.ErrStaleRequest) {
		return ErrTreeTableStaleRequest
	}
	if adopted {
		s.snapshotSeq++
		s.pruneAfterSnapshot()
		s.bumpOpen()
		s.bumpChecks()
	}
	s.bumpStruct()
	return err
}

func (s *State) pruneAfterSnapshot() {
	var next treetablecore.KeySet
	s.tree.PruneOpen(&s.open, &next, nil, false)
	s.open = next
	if s.revealChildOf.Row != nil && !s.open.Has(s.revealChildOf) {
		s.revealChildOf = treeTableKey{}
	}
	cur := s.currentKeyPeek()
	if cur.Row != nil {
		if cur.Row.ID == "" || s.tree.Node(cur.Row.ID) != cur.Row {
			s.setCursor(treeTableKey{})
		} else if cur.Notice && s.tree.LoadState(cur.Row.ID) == treetablecore.LoadReady {
			s.setCursor(treeTableKey{Row: cur.Row})
		}
	}
}

// CurrentID returns the focused/current native row ID, independent of checkbox
// selection. It returns an empty string when no data row is current (including
// when focus sits on an internal load notice).
func (s *State) CurrentID() string {
	if s == nil {
		return ""
	}
	key := s.cursorSignal().Get()
	if key.Row == nil || key.Notice || key.Row.ID == "" {
		return ""
	}
	return key.Row.ID
}

// SetExpanded changes presentation only; it does not start host I/O.
func (s *State) SetExpanded(id string, open bool) {
	if s == nil || s.tree.Closed() || !s.tree.Branch(id) {
		return
	}
	key := treeTableKey{Row: s.tree.Node(id)}
	if s.open.Has(key) == open {
		return
	}
	if open {
		s.open.Add(key)
		s.bumpOpen()
		s.bumpStruct()
		return
	}
	if s.revealChildOf == key {
		s.revealChildOf = treeTableKey{}
	}
	if cur := s.currentKeyPeek(); cur.Row != nil && cur.Row.ID != "" {
		if cur.Notice && cur.Row.ID == id {
			s.setCursor(key)
		} else if cur.Row.ID != id && s.tree.HasAncestor(cur.Row.ID, id) {
			s.setCursor(key)
		}
	}
	s.open.Remove(key)
	s.bumpOpen()
	s.bumpStruct()
}

func (s *State) markInteractiveExpand(key treeTableKey) {
	if key.Row == nil || key.Notice {
		return
	}
	// Preserve the shallowest/first triggered branch in a recursive expansion
	// batch so deeper descendants do not scroll the triggered parent out of view.
	if s.revealChildOf.Row == nil || key.Row.Depth < s.revealChildOf.Row.Depth {
		s.revealChildOf = key
	}
	s.revealSeq++
	if !s.preparing && s.revealSig != nil {
		s.revealSig.Set(s.revealSeq)
	}
}

func (s *State) clearRevealTarget(key treeTableKey) {
	if s.revealChildOf == key {
		s.revealChildOf = treeTableKey{}
	}
}

// ExpandLoaded opens known branches without fetching unknown descendants.
func (s *State) ExpandLoaded() {
	if s == nil || s.tree.Closed() {
		return
	}
	changed := false
	s.tree.ForEachLoadedBranch(func(id string) {
		key := treeTableKey{Row: s.tree.Node(id)}
		if !s.open.Has(key) {
			s.open.Add(key)
			changed = true
		}
	})
	if changed {
		s.bumpOpen()
		s.bumpStruct()
	}
}

// CollapseAll collapses every branch, including nested branches, and preserves
// checkbox selection. It has no effect after Close.
func (s *State) CollapseAll() {
	if s == nil || s.tree.Closed() {
		return
	}
	if s.open.Len() == 0 {
		s.revealChildOf = treeTableKey{}
		return
	}
	if cur := s.currentKeyPeek(); cur.Row != nil && cur.Row.ID != "" {
		rootID := cur.Row.ID
		for {
			n := s.tree.Node(rootID)
			if n == nil || n.Parent == "" {
				break
			}
			rootID = n.Parent
		}
		if rootNode := s.tree.Node(rootID); rootNode != nil && (cur.Notice || rootNode != cur.Row) {
			s.setCursor(treeTableKey{Row: rootNode})
		}
	}
	s.open.Clear()
	s.revealChildOf = treeTableKey{}
	s.bumpOpen()
	s.bumpStruct()
}

// Close permanently disables row interaction and rejects new child requests.
// ReplaceRows then returns ErrTreeTableClosed and ReceiveChildren returns
// ErrTreeTableStaleRequest. The last rows and checkbox states remain readable.
func (s *State) Close() {
	if s == nil || s.tree.Closed() {
		return
	}
	s.tree.Close()
	s.revealChildOf = treeTableKey{}
	if s.preparing {
		s.closedDirty = true
	} else if s.closedSig != nil {
		s.closedSig.Set(true)
	}
	s.bumpChecks()
	s.bumpStruct()
}

func (s *State) hasPreparedDirty() bool {
	return s != nil && (s.structDirty || s.openDirty || s.checkDirty || s.closedDirty || s.cursorDirty)
}

func (s *State) flushPrepared() {
	if s == nil || s.preparing || !s.hasPreparedDirty() {
		return
	}
	if s.closedDirty {
		s.closedDirty = false
		if s.closedSig != nil {
			s.closedSig.Set(s.tree.Closed())
		}
	}
	if s.checkDirty {
		s.checkDirty = false
		if s.checkSig != nil {
			s.checkSig.Set(s.checkSeq)
		}
	}
	if s.cursorDirty {
		s.cursorDirty = false
		if s.cursorSig != nil {
			s.cursorSig.Set(s.cursorVal)
		}
	}
	if s.openDirty {
		s.openDirty = false
		if s.openSig != nil {
			s.openSig.Set(s.openSeq)
		}
	}
	if s.structDirty {
		s.structDirty = false
		if s.structSig != nil {
			s.structSig.Set(s.structSeq)
		}
	}
}

func (s *State) prepareOrder(sortOrder ui.SortOrder, compare func(column, a, b string) int) {
	coreSort := toCoreSort(sortOrder)
	if !s.tree.OrderDirty(coreSort) {
		return
	}
	s.preparing = true
	defer func() { s.preparing = false }()
	readSort := func() treetablecore.SortOrder {
		if s.sortSig != nil {
			return toCoreSort(s.sortSig.Peek())
		}
		return toCoreSort(s.sortVal)
	}
	readers.Untrack(func() {
		s.tree.PrepareOrder(coreSort, readSort, compare)
	})
}

func (s *State) siblingPlace(key treeTableKey) (pos, size int) {
	if s == nil || key.Row == nil {
		return 0, 0
	}
	var siblings []treeTableKey
	if key.Notice {
		siblings = s.tree.ChildrenOrder(treeTableKey{Row: key.Row})
	} else if key.Row.Parent == "" {
		siblings = s.tree.RootOrder()
	} else if parent := s.tree.Node(key.Row.Parent); parent != nil {
		siblings = s.tree.ChildrenOrder(treeTableKey{Row: parent})
	}
	for i, sib := range siblings {
		if sib == key {
			return i + 1, len(siblings)
		}
	}
	return 0, 0
}

func (s *State) visibleItems(sortOrder ui.SortOrder, compare func(column, a, b string) int, retainCells bool) []treeRowItem {
	s.prepareOrder(sortOrder, compare)
	keys := s.tree.VisibleKeys(&s.open)
	if len(keys) == 0 {
		return nil
	}
	items := make([]treeRowItem, len(keys))
	for i, k := range keys {
		items[i].key = k
		// The virtual list compares the entire item when a key survives.
		// Data cells with live bindings can follow the surviving node.
		if !retainCells || k.Notice {
			items[i].snapshotRev = s.snapshotSeq
		}
	}
	return items
}
