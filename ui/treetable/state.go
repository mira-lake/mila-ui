package treetable

import (
	"errors"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/treetablecore"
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

// State retains one window's hierarchy, open rows, native cursor,
// column layout, sort request and independent cascading checkbox selection.
// ReplaceRows/ReceiveChildren run on the UI thread, as does native input.
type State struct {
	Sort            ui.SortOrder
	tree            treetablecore.Tree
	outline         *ui.OutlineState[treeTableKey]
	pendingCursor   treeTableKey
	previousOutline weak.Pointer[ui.OutlineState[treeTableKey]]
	cursor          int
	openCount       int
	selectableInit  bool
	lastSelectable  bool
	lockAll         bool
	lockedOpen      ui.Selection[treeTableKey]
	knownOpen       map[treeTableKey]struct{}
	revealChildOf   treeTableKey
	subtleScope     subtleTreeScope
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
	s.retireOutline()
	return nil
}

// IsExpanded reports whether id is marked expanded, even if an ancestor is collapsed.
func (s *State) IsExpanded(id string) bool {
	if s == nil {
		return false
	}
	outline := s.activeOutline()
	return outline != nil && outline.Open.Has(treeTableKey{Row: s.tree.Node(id)})
}

// Label returns the row's label, or its ID if no label was supplied.
// It returns an empty string for an unknown ID.
func (s *State) Label(id string) string {
	if s == nil {
		return ""
	}
	return s.tree.Label(id)
}

// HasChildren reports whether id has known children or names a branch whose
// children are still unknown. It returns false for a leaf or an unknown ID.
func (s *State) HasChildren(id string) bool {
	if s == nil {
		return false
	}
	return s.tree.HasChildren(id)
}

// LoadState returns the row's child-loading status, including refreshes of
// known children. It returns TreeTableReady for an unknown ID.
func (s *State) LoadState(id string) TreeTableLoadState {
	if s == nil {
		return TreeTableReady
	}
	return toUILoadState(s.tree.LoadState(id))
}

// LoadError returns the current failure message for a row in TreeTableError,
// or an empty string if there is no recorded error for id. Starting another
// load clears the message.
func (s *State) LoadError(id string) string {
	if s == nil {
		return ""
	}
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
		s.retireOutline()
	}
	return err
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
	if s.tree.Closed() {
		clearTreeExpansionHook(old)
	}
	if old.Rows() > 0 {
		s.previousOutline = weak.Make(old)
	}
	var open ui.Selection[treeTableKey]
	s.lockedOpen = ui.Selection[treeTableKey]{}
	s.tree.PruneOpen(&old.Open, &open, &s.lockedOpen, s.lockAll)
	if !reportsTreeExpansion {
		s.knownOpen = treetablecore.SyncKnownOpen(&open, s.knownOpen)
	}
	if s.revealChildOf.Row != nil && !open.Has(s.revealChildOf) {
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
		if !key.Row.Disabled {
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
	return key, key.Row != nil && key.Row.ID != ""
}

// CurrentID is the focused/current native row, independent of checkbox selection.
func (s *State) CurrentID() string {
	if s == nil {
		return ""
	}
	key, ok := s.currentKey()
	if !ok || key.Notice {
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
	// Disabled disclosures follow host changes even when the outline
	// processes native input in the same build.
	if s.lockAll || key.Row.Disabled {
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
	if current, ok := s.currentKey(); ok && s.tree.HasAncestor(current.Row.ID, id) {
		s.pendingCursor = key
		for i := range outline.Rows() {
			if outline.Item(i) == key {
				s.cursor = i
				break
			}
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
	if key.Row == nil || key.Notice {
		return
	}
	s.addKnownOpen(key)
	// Preserve the shallowest/first triggered branch in a recursive expansion
	// batch so deeper descendants do not scroll the triggered parent out of view.
	if s.revealChildOf.Row == nil || key.Row.Depth < s.revealChildOf.Row.Depth {
		s.revealChildOf = key
	}
}

// ExpandLoaded opens known branches without fetching unknown descendants.
func (s *State) ExpandLoaded() {
	if s == nil || s.tree.Closed() {
		return
	}
	s.tree.ForEachLoadedBranch(func(id string) {
		s.SetExpanded(id, true)
	})
}

// CollapseAll collapses every branch, including nested branches, and preserves
// checkbox selection. It has no effect after Close.
func (s *State) CollapseAll() {
	if s == nil || s.tree.Closed() || s.outline == nil {
		return
	}
	for _, id := range s.tree.Roots() {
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
	if s == nil || s.tree.Closed() {
		return
	}
	s.tree.Close()
	s.lockAll = true
	s.revealChildOf = treeTableKey{}
	s.retireOutline()
}

func (s *State) prepareRows(compare func(column, a, b string) int) int {
	if s.outline == nil {
		s.outline = &ui.OutlineState[treeTableKey]{Generation: 1}
	}
	orderChanged := s.tree.OrderDirty(toCoreSort(s.Sort))
	openCount := s.activeOutline().Open.Len()
	if !orderChanged && s.openCount == openCount {
		return -1
	}
	if orderChanged {
		if s.tree.PrepareOrder(toCoreSort(s.Sort), func() treetablecore.SortOrder { return toCoreSort(s.Sort) }, compare) {
			s.outline.Generation = max(1, s.outline.Generation+1)
		}
	}
	outline := s.activeOutline()
	s.openCount = outline.Open.Len()
	if key, ok := s.currentKey(); ok {
		// Native list selection searches near the old index. Resolve the key
		// against the new visible rows so a large move keeps the same row.
		target := key
		if key.Notice && s.LoadState(key.Row.ID) == TreeTableReady {
			target.Notice = false
		}
		next := s.tree.VisibleIndex(target, &outline.Open)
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
