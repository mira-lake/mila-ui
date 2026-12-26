package treetable

import (
	"errors"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/treetablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/tablecolumns"
)

// TreeTableRow describes hierarchy and an accessible name, not business cells.
// Children != nil is a complete known child snapshot, including an empty one.
// HasChildren with nil Children is an unloaded branch. IDs are unique tree-wide.
type TreeTableRow struct {
	// ID uniquely identifies this row across the entire tree table.
	ID string
	// Label provides the accessible name of the row.
	Label string
	// Children holds the complete known child snapshot; nil with HasChildren marks an unloaded branch.
	Children []TreeTableRow
	// HasChildren marks the row as a branch that can expand even before Children is loaded.
	HasChildren bool
	// Disabled prevents interactive selection and activation on this row.
	Disabled bool
}

// TreeTableLoadState describes child loading for a branch.
type TreeTableLoadState uint8

const (
	// TreeTableReady indicates known children or a leaf with no pending load.
	TreeTableReady TreeTableLoadState = iota
	// TreeTableUnloaded indicates a branch whose children have not been fetched yet.
	TreeTableUnloaded
	// TreeTableLoading indicates a branch with an in-flight child request.
	TreeTableLoading
	// TreeTableLoadFailed indicates the latest child load failed.
	TreeTableLoadFailed
)

// TreeTableRequest identifies a load on this original state. ReceiveChildren
// rejects superseded replies, source replacements and replies after Close.
type TreeTableRequest struct {
	// ID is the target branch row identifier whose children are requested.
	ID string
	// Token identifies this load attempt so ReceiveChildren can reject stale replies.
	Token uint64
	owner *State
}

// ErrTreeTableStaleRequest is returned when a child reply is superseded,
// mismatched, or arrives after Close.
var ErrTreeTableStaleRequest = errors.New("tree table: stale child request")

// ErrTreeTableClosed is returned when mutating a nil or closed State.
var ErrTreeTableClosed = errors.New("tree table: state is closed")

type treeRowSource []TreeTableRow

// Len returns the number of rows in the slice.
func (s treeRowSource) Len() int { return len(s) }

// At returns the row metadata and child source at index i.
func (s treeRowSource) At(i int) (treetablecore.RowMeta, treetablecore.RowSource) {
	r := s[i]
	meta := treetablecore.RowMeta{
		ID:          r.ID,
		Label:       r.Label,
		HasChildren: r.HasChildren,
		Disabled:    r.Disabled,
	}
	if r.Children == nil {
		return meta, nil
	}
	return meta, treeRowSource(r.Children)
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
// A nil receiver is safe for queries and returns no-ops or errors on mutations;
// a zero-value State starts as an empty usable tree; a closed State permanently
// rejects mutations while keeping the last rows and checkbox states readable.
type State struct {
	tree        treetablecore.Tree
	open        treetablecore.KeySet
	sortVal     ui.SortOrder
	sortSig     *ui.Signal[ui.SortOrder]
	layoutVal   ui.TableLayout
	layoutSig   *ui.Signal[ui.TableLayout]
	cursorVal   string
	cursorSig   *ui.Signal[string]
	cursorDirty bool

	snapshotSeq    uint64
	indentStampSeq uint64
	structSeq      uint64
	structSig      *ui.Signal[uint64]
	structDirty    bool
	openSeq        uint64
	openSig        *ui.Signal[uint64]
	openDirty      bool
	checkSeq       uint64
	checkSig       *ui.Signal[uint64]
	checkDirty     bool
	closedSig      *ui.Signal[bool]
	closedDirty    bool

	revealChildOf string
	revealSeq     uint64
	revealSig     *ui.Signal[uint64]

	vis                  treetablecore.VisibleProjection
	visSort              treetablecore.SortOrder
	visOrderGen          uint64
	visFullRebuild       bool
	visPendingOrderCount int
	visPending           [4]string
	visPendingLen        int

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

// Sort returns the current sibling sort order and subscribes when read inside a
// reactive tracking scope.
func (s *State) Sort() ui.SortOrder {
	if s == nil {
		return ui.SortOrder{}
	}
	return s.SortSignal().Get()
}

// SetSort updates the sibling sort order. It has no effect on a nil or closed State.
func (s *State) SetSort(order ui.SortOrder) {
	if s == nil || s.tree.Closed() {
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
	return tablecolumns.CloneLayout(s.LayoutSignal().Get())
}

// SetLayout updates the saved column layout. It has no effect on a nil or closed State.
func (s *State) SetLayout(layout ui.TableLayout) {
	if s == nil || s.tree.Closed() {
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

func (s *State) cursorSignal() *ui.Signal[string] {
	if s.cursorSig == nil {
		s.cursorSig = ui.NewSignal(s.cursorVal)
	}
	return s.cursorSig
}

func (s *State) currentKeyPeek() string {
	if s.cursorDirty || s.cursorSig == nil {
		return s.cursorVal
	}
	return s.cursorSig.Peek()
}

func (s *State) setCursor(key string) {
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
// open/check IDs survive; omitted IDs and in-flight loads do not. Enabled
// children newly appearing under a branch that was checked before the snapshot
// inherit that checked state (including checked unloaded branches), matching
// ReceiveChildren, while surviving enabled rows retain their existing check
// state. Call after source values used by Compare change, even if hierarchy is
// unchanged.
func (s *State) ReplaceRows(rows []TreeTableRow) error {
	if s == nil || s.tree.Closed() {
		return ErrTreeTableClosed
	}
	var src treetablecore.RowSource
	if rows != nil {
		src = treeRowSource(rows)
	}
	if err := s.tree.ReplaceRows(src); err != nil {
		if errors.Is(err, treetablecore.ErrClosed) {
			return ErrTreeTableClosed
		}
		return err
	}
	s.snapshotSeq++
	s.markVisFullRebuild()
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
	return s.isExpandedPeek(id)
}

func (s *State) isExpandedPeek(id string) bool {
	if s == nil || id == "" {
		return false
	}
	return s.tree.Node(id) != nil && s.open.Has(treetablecore.RowKey(id))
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
	hadNotice := s.tree.LoadState(id) != treetablecore.LoadReady
	req, ok := s.tree.RequestChildren(id)
	if !ok {
		return TreeTableRequest{}, false
	}
	if !hadNotice {
		s.markVisBranch(id, true)
	}
	s.bumpStruct()
	return TreeTableRequest{ID: req.ID, Token: req.Token, owner: s}, true
}

// ReceiveChildren adopts one reply on the original UI thread. Failed reads keep
// existing children. Invalid snapshots fail visibly and preserve the old tree.
// Enabled children newly appearing under a branch that was checked before the
// reply inherit that checked state, matching ReplaceRows.
func (s *State) ReceiveChildren(req TreeTableRequest, rows []TreeTableRow, loadErr error) error {
	if s == nil || req.owner != s {
		return ErrTreeTableStaleRequest
	}
	var src treetablecore.RowSource
	if rows != nil {
		src = treeRowSource(rows)
	}
	adopted, err := s.tree.ReceiveChildren(s.tree.BindRequest(req.ID, req.Token), src, loadErr)
	if errors.Is(err, treetablecore.ErrStaleRequest) {
		return ErrTreeTableStaleRequest
	}
	if adopted {
		s.snapshotSeq++
		if s.tree.OrderAllDirty() {
			s.markVisFullRebuild()
		} else {
			s.markVisBranch(req.ID, true)
		}
		s.pruneAfterSnapshot()
		s.bumpOpen()
		s.bumpChecks()
	}
	s.bumpStruct()
	return err
}

func (s *State) markVisFullRebuild() {
	s.visFullRebuild = true
	s.visPendingLen = 0
	s.visPendingOrderCount = 0
}

func (s *State) markVisBranch(id string, orderChanged bool) {
	if s.visFullRebuild || id == "" {
		return
	}
	if orderChanged {
		s.visPendingOrderCount++
		if s.visPendingOrderCount > 1 {
			s.markVisFullRebuild()
			return
		}
	}
	for i := range s.visPendingLen {
		if s.visPending[i] == id {
			if s.visPendingOrderCount > 0 && s.visPendingLen > 1 {
				s.markVisFullRebuild()
			}
			return
		}
	}
	if s.visPendingOrderCount > 0 && s.visPendingLen > 0 {
		s.markVisFullRebuild()
		return
	}
	if s.visPendingLen >= len(s.visPending) {
		s.markVisFullRebuild()
		return
	}
	s.visPending[s.visPendingLen] = strings.Clone(id)
	s.visPendingLen++
}

func (s *State) visibleKeyFor(key string) string {
	if s == nil || key == "" {
		return ""
	}
	id := treetablecore.KeyRowID(key)
	if id == "" {
		return ""
	}
	n := s.tree.Node(id)
	if n == nil {
		return ""
	}
	var collapsedAncestor string
	for p := n.Parent; p != ""; {
		pn := s.tree.Node(p)
		if pn == nil {
			return ""
		}
		if !s.open.Has(treetablecore.RowKey(p)) {
			collapsedAncestor = p
		}
		p = pn.Parent
	}
	if collapsedAncestor != "" {
		return treetablecore.RowKey(collapsedAncestor)
	}
	rowKey := treetablecore.RowKey(id)
	if treetablecore.IsNoticeKey(key) {
		if s.tree.LoadState(id) == treetablecore.LoadReady || !s.open.Has(rowKey) {
			return rowKey
		}
		return key
	}
	return rowKey
}

func (s *State) reconcileCursor() {
	cur := s.currentKeyPeek()
	if cur == "" {
		return
	}
	if next := s.visibleKeyFor(cur); next != cur {
		s.setCursor(next)
	}
}

func (s *State) visibleRowID(key string) string {
	if key == "" || treetablecore.IsNoticeKey(key) {
		return ""
	}
	if s.visibleKeyFor(key) != key {
		return ""
	}
	return treetablecore.KeyRowID(key)
}

func (s *State) pruneAfterSnapshot() {
	var next treetablecore.KeySet
	s.tree.PruneOpen(&s.open, &next, nil, false)
	s.open = next
	if s.revealChildOf != "" && !s.open.Has(s.revealChildOf) {
		s.revealChildOf = ""
	}
	s.reconcileCursor()
}

// CurrentID returns the focused/current native row ID, independent of checkbox
// selection. It returns an empty string when no visible data row is current
// (including when focus sits on an internal load notice).
func (s *State) CurrentID() string {
	if s == nil {
		return ""
	}
	return s.visibleRowID(s.cursorSignal().Get())
}

func (s *State) currentIDPeek() string {
	if s == nil {
		return ""
	}
	return s.visibleRowID(s.currentKeyPeek())
}

// SetExpanded changes presentation only; it does not start host I/O.
func (s *State) SetExpanded(id string, open bool) {
	if s == nil || s.tree.Closed() || !s.tree.Branch(id) {
		return
	}
	key := treetablecore.RowKey(id)
	if s.open.Has(key) == open {
		return
	}
	if open {
		s.open.Add(key)
		s.markVisBranch(id, false)
		s.bumpOpen()
		return
	}
	if s.revealChildOf == key {
		s.revealChildOf = ""
	}
	s.open.Remove(key)
	s.reconcileCursor()
	s.markVisBranch(id, false)
	s.bumpOpen()
}

func (s *State) markInteractiveExpand(key string) {
	if key == "" || treetablecore.IsNoticeKey(key) {
		return
	}
	n := s.tree.Node(treetablecore.KeyRowID(key))
	if n == nil {
		return
	}
	// Preserve the shallowest/first triggered branch in a recursive expansion
	// batch so deeper descendants do not scroll the triggered parent out of view.
	prevNode := s.tree.Node(treetablecore.KeyRowID(s.revealChildOf))
	if prevNode == nil || n.Depth < prevNode.Depth {
		s.revealChildOf = key
	}
	s.revealSeq++
	if !s.preparing && s.revealSig != nil {
		s.revealSig.Set(s.revealSeq)
	}
}

func (s *State) clearRevealTarget(key string) {
	if s.revealChildOf == key {
		s.revealChildOf = ""
	}
}

// ExpandLoaded opens known branches without fetching unknown descendants.
func (s *State) ExpandLoaded() {
	if s == nil || s.tree.Closed() {
		return
	}
	changed := false
	s.tree.ForEachLoadedBranch(func(id string) {
		key := treetablecore.RowKey(id)
		if !s.open.Has(key) {
			s.open.Add(key)
			changed = true
		}
	})
	if changed {
		s.markVisFullRebuild()
		s.bumpOpen()
	}
}

// CollapseAll collapses every branch, including nested branches, and preserves
// checkbox selection. It has no effect after Close.
func (s *State) CollapseAll() {
	if s == nil || s.tree.Closed() {
		return
	}
	hadOpen := s.open.Len() > 0
	s.open.Clear()
	s.revealChildOf = ""
	s.reconcileCursor()
	if !hadOpen {
		return
	}
	s.markVisFullRebuild()
	s.bumpOpen()
}

// Close permanently disposes the tree table state, disabling row interaction
// and rejecting new child requests; a closed State cannot be reused.
// ReplaceRows then returns ErrTreeTableClosed and ReceiveChildren returns
// ErrTreeTableStaleRequest. The last rows and checkbox states remain readable.
// Safe on a nil receiver and idempotent.
func (s *State) Close() {
	if s == nil || s.tree.Closed() {
		return
	}
	s.tree.Close()
	s.revealChildOf = ""
	s.vis.Reset()
	s.markVisFullRebuild()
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

func (s *State) prepareOrder(sortOrder ui.SortOrder, compare func(column, a, b string) int) bool {
	coreSort := toCoreSort(sortOrder)
	if !s.tree.OrderDirty(coreSort) {
		return false
	}
	s.preparing = true
	defer func() { s.preparing = false }()
	readSort := func() treetablecore.SortOrder {
		if s.sortSig != nil {
			return toCoreSort(s.sortSig.Peek())
		}
		return toCoreSort(s.sortVal)
	}
	var changed bool
	readers.Untrack(func() {
		changed = s.tree.PrepareOrder(coreSort, readSort, compare)
	})
	return changed
}

func (s *State) siblingPlace(key string) (pos, size int) {
	if s == nil {
		return 0, 0
	}
	return s.tree.SiblingPlace(key)
}

func (s *State) visibleKeys(sortOrder ui.SortOrder, compare func(column, a, b string) int) ([]string, bool) {
	coreSort := toCoreSort(sortOrder)
	orderWasDirty := s.tree.OrderDirty(coreSort)
	orderChanged := s.prepareOrder(sortOrder, compare)
	gen := s.tree.Generation()
	needRebuild := !s.vis.Valid() || s.visFullRebuild ||
		(orderWasDirty && orderChanged && !s.tree.LastOrderIncremental()) ||
		(s.visOrderGen != gen && !s.tree.LastOrderIncremental())
	if needRebuild {
		items := s.vis.Rebuild(&s.tree, &s.open)
		s.visFullRebuild = false
		s.visPendingLen = 0
		s.visPendingOrderCount = 0
		s.visSort = coreSort
		s.visOrderGen = gen
		return items, true
	}
	s.visSort = coreSort
	s.visOrderGen = gen
	if s.visPendingLen > 0 {
		changed := false
		items := s.vis.Keys()
		for i := range s.visPendingLen {
			var ch bool
			items, ch = s.vis.ApplyBranch(&s.tree, &s.open, s.visPending[i])
			if ch {
				changed = true
			}
		}
		s.visPendingLen = 0
		s.visPendingOrderCount = 0
		return items, changed
	}
	return s.vis.Keys(), false
}

func (s *State) snapshotPrefix() string {
	return "vs:" + strconv.FormatUint(s.snapshotSeq, 36) + "\x00"
}

func (s *State) nextIndentPrefix() string {
	s.indentStampSeq++
	return "vi:" + strconv.FormatUint(s.indentStampSeq, 36) + "\x00"
}

func (s *State) stampVisibleKeys(prefix string, keys func(yield func(treetablecore.Key) bool), needsCopy bool) ([]string, bool) {
	if s == nil || !s.vis.Valid() || prefix == "" || keys == nil {
		return nil, false
	}
	return s.vis.StampKeys(&s.tree, prefix, keys, needsCopy)
}

func (s *State) visibleIndex(key string) int {
	if s == nil || key == "" {
		return -1
	}
	if s.vis.Valid() && !s.visFullRebuild && s.visPendingLen == 0 && !s.tree.OrderDirty(s.visSort) {
		return s.vis.IndexOf(&s.tree, key)
	}
	return s.tree.VisibleIndex(key, &s.open)
}
