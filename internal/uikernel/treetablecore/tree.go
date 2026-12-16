// Package treetablecore provides a headless hierarchical tree table model with
// cascading three-state selection, lazy branch loading, sibling sorting,
// disclosure helpers, and snapshot filtering.
package treetablecore

import (
	"errors"
	"iter"
	"strconv"
	"strings"
)

// CheckState represents the tri-state checkbox value of a row or aggregate.
type CheckState uint8

const (
	// CheckOff indicates no eligible rows in the subtree are checked.
	CheckOff CheckState = iota
	// CheckOn indicates every eligible row in the subtree is checked.
	CheckOn
	// CheckMixed indicates a partial selection within the subtree.
	CheckMixed
)

// LoadState describes child loading status for a branch row.
type LoadState uint8

const (
	// LoadReady indicates known children or a leaf with no pending read.
	LoadReady LoadState = iota
	// LoadUnloaded indicates a branch whose children have not been fetched yet.
	LoadUnloaded
	// LoadLoading indicates a branch with an in-flight child request.
	LoadLoading
	// LoadFailed indicates the latest child request failed.
	LoadFailed
)

// SortOrder describes the active sibling sort column and direction.
type SortOrder struct {
	Column     string
	Descending bool
}

// row describes one node in a tree table snapshot.
// Children != nil is a complete known child snapshot, including an empty one.
// HasChildren with nil Children is an unloaded branch. IDs are unique tree-wide.
type row struct {
	ID, Label             string
	Children              []row
	HasChildren, Disabled bool
}

// RowMeta describes one caller-supplied row during snapshot indexing without
// requiring an intermediate copy of the row tree.
type RowMeta struct {
	ID, Label             string
	HasChildren, Disabled bool
}

// RowSource provides zero-copy indexed access to a caller's row slice.
// A nil child RowSource indicates unknown children (or a leaf); a non-nil
// RowSource with Len() == 0 indicates a known empty child list.
type RowSource interface {
	Len() int
	At(i int) (RowMeta, RowSource)
}

// rowSlice adapts a []row slice to RowSource.
type rowSlice []row

// Len returns the number of rows in s.
func (s rowSlice) Len() int { return len(s) }

// At returns row i's metadata and child source, or nil when Children is nil.
func (s rowSlice) At(i int) (RowMeta, RowSource) {
	r := s[i]
	meta := RowMeta{
		ID:          r.ID,
		Label:       r.Label,
		HasChildren: r.HasChildren,
		Disabled:    r.Disabled,
	}
	if r.Children == nil {
		return meta, nil
	}
	return meta, rowSlice(r.Children)
}

// Request identifies an in-flight child load on a specific Tree instance.
type Request struct {
	ID    string
	Token uint64
	owner *Tree
}

// ErrStaleRequest is returned when a child reply is superseded, mismatched, or arrives after Close.
var ErrStaleRequest = errors.New("tree table: stale child request")

// ErrClosed is returned when mutating a nil or closed Tree.
var ErrClosed = errors.New("tree table: state is closed")

// Node retains one indexed row's hierarchy, load status, and checkbox state.
// Surviving nodes preserve pointer identity across snapshot updates while
// removed nodes are zeroed so superseded backing storage can be reclaimed.
type Node struct {
	ID, Label string
	Parent    string
	Children  []string
	Message   string
	Request   uint64
	Eligible  int
	Depth     int
	// siblingPos caches the 1-based position in the latest published sibling
	// order (0 before publication).
	siblingPos int
	// UnknownChildren distinguishes unloaded branches from loaded branches
	// undergoing a refresh whose existing children remain known.
	UnknownChildren bool
	// KnownEmptyChildren records that the caller supplied an explicit empty
	// non-nil Children slice or completed a child load with zero rows.
	KnownEmptyChildren bool
	// ExplicitBranch preserves HasChildren=true on a known-empty branch when
	// projecting an unfiltered snapshot.
	ExplicitBranch bool
	Status         LoadState
	Check          CheckState
	Disabled       bool
	LabelDetached  bool
}

// DisplayLabel detaches and returns the node's label on first display so
// retained host text cannot pin backing storage from superseded snapshots.
func (n *Node) DisplayLabel() string {
	if n == nil {
		return ""
	}
	if !n.LabelDetached {
		n.Label = strings.Clone(n.Label)
		n.LabelDetached = true
	}
	return n.Label
}

const (
	rowKeyPrefix    = "row:"
	noticeKeyPrefix = "notice:"
)

// Key identifies either a data row ("row:" + id) or a branch's trailing
// load-status notice ("notice:" + id). Empty string represents no key.
type Key = string

// RowKey encodes the concrete string key for a data row. An empty id returns "".
func RowKey(id string) Key {
	if id == "" {
		return ""
	}
	return rowKeyPrefix + id
}

// NoticeKey encodes the concrete string key for a branch's trailing load-status
// notice. An empty id returns "".
func NoticeKey(id string) Key {
	if id == "" {
		return ""
	}
	return noticeKeyPrefix + id
}

// IsNoticeKey reports whether k identifies a branch load-status notice.
func IsNoticeKey(k Key) bool {
	return strings.HasPrefix(k, noticeKeyPrefix)
}

// KeyRowID extracts the row ID encoded by k, or "" if k is empty or malformed.
func KeyRowID(k Key) string {
	if id, ok := strings.CutPrefix(k, rowKeyPrefix); ok {
		return id
	}
	if id, ok := strings.CutPrefix(k, noticeKeyPrefix); ok {
		return id
	}
	return ""
}

// Set represents a disclosure key set maintained by a host outline or headless state.
type Set interface {
	Has(Key) bool
	Len() int
	All() iter.Seq[Key]
	Add(Key)
	Remove(Key)
	Clear()
}

// KeySet is a pure-Go Set implementation for headless expansion tracking.
type KeySet struct {
	items map[Key]struct{}
}

// Has reports whether key is present in the set.
func (s *KeySet) Has(key Key) bool {
	if s == nil {
		return false
	}
	_, ok := s.items[key]
	return ok
}

// Len returns the number of keys currently in the set.
func (s *KeySet) Len() int {
	if s == nil {
		return 0
	}
	return len(s.items)
}

// All iterates over all keys currently in the set.
func (s *KeySet) All() iter.Seq[Key] {
	return func(yield func(Key) bool) {
		if s == nil {
			return
		}
		for key := range s.items {
			if !yield(key) {
				return
			}
		}
	}
}

// Add inserts key into the set.
func (s *KeySet) Add(key Key) {
	if s == nil {
		return
	}
	if s.items == nil {
		s.items = make(map[Key]struct{})
	}
	s.items[key] = struct{}{}
}

// Remove deletes key from the set.
func (s *KeySet) Remove(key Key) {
	if s == nil || s.items == nil {
		return
	}
	delete(s.items, key)
}

// Clear removes every key from the set.
func (s *KeySet) Clear() {
	if s == nil || s.items == nil {
		return
	}
	clear(s.items)
}

// Tree retains a hierarchical tree table snapshot, lazy child-loading requests,
// cascading three-state selection, and ordered sibling projection.
type Tree struct {
	nodes           map[string]*Node
	nodesPeak       int
	roots           []string
	order           nodeOrder
	rootOrder       []Key
	sorted          SortOrder
	revision        uint64
	orderedRevision uint64
	generation      uint64
	sequence        uint64
	eligibleTotal   int
	leafIDs         []string
	pendingIDs      []string
	closed          bool
}

// newTree constructs a Tree indexed from rows.
func newTree(rows []row) (*Tree, error) {
	t := &Tree{generation: 1}
	if err := t.ReplaceRows(rowSlice(rows)); err != nil {
		return nil, err
	}
	return t, nil
}

// ReplaceRows adopts a full snapshot atomically from src. Surviving check
// states are preserved; omitted IDs and in-flight loads are discarded.
func (t *Tree) ReplaceRows(src RowSource) error {
	if t == nil || t.closed {
		return ErrClosed
	}
	n := 0
	if src != nil {
		n = src.Len()
	}
	nodes := make(map[string]*Node, n)
	roots, err := indexRows(t, src, nil, false, nodes, nil)
	if err != nil {
		return err
	}
	t.roots = roots
	t.replaceIndex(nodes)
	t.finishSnapshot()
	return nil
}

func indexRows(t *Tree, src RowSource, parent *Node, inheritCheck bool, nodes map[string]*Node, reserved func(string) bool) ([]string, error) {
	if src == nil {
		return nil, nil
	}
	count := src.Len()
	if count == 0 {
		return nil, nil
	}
	ids := make([]string, 0, count)
	for i := range count {
		row, childSrc := src.At(i)
		if row.ID == "" {
			return nil, errors.New("tree table: empty row ID")
		}
		if nodes[row.ID] != nil || (reserved != nil && reserved(row.ID)) {
			return nil, errors.New("tree table: duplicate row ID " + strconv.Quote(row.ID))
		}
		n := &Node{ID: row.ID, Label: row.Label, Disabled: row.Disabled}
		if parent != nil {
			n.Parent = parent.ID
			n.Disabled = n.Disabled || parent.Disabled
			n.Depth = parent.Depth + 1
		}
		if n.Label == "" {
			n.Label = row.ID
		}
		if row.HasChildren && childSrc == nil {
			n.UnknownChildren = true
			n.Status = LoadUnloaded
		} else if childSrc != nil && childSrc.Len() == 0 {
			n.KnownEmptyChildren = true
			n.ExplicitBranch = row.HasChildren
		}
		nodes[row.ID] = n
		if childSrc != nil && childSrc.Len() > 0 {
			children, err := indexRows(t, childSrc, n, inheritCheck, nodes, reserved)
			if err != nil {
				return nil, err
			}
			n.Children = children
		} else {
			// The old snapshot remains readable until the new index is valid.
			inherited := inheritCheck && !n.Disabled
			wasChecked := t.CheckState(row.ID) == CheckOn
			n.Check = checkValue(inherited || wasChecked)
		}
		ids = append(ids, row.ID)
	}
	return ids, nil
}

// Node returns the indexed node for id, or nil if absent.
func (t *Tree) Node(id string) *Node {
	if t == nil {
		return nil
	}
	return t.nodes[id]
}

// Closed reports whether Close has permanently disabled mutations.
func (t *Tree) Closed() bool {
	return t == nil || t.closed
}

// Generation returns the monotonic sibling-order generation counter (starting at 1).
func (t *Tree) Generation() uint64 {
	if t == nil {
		return 0
	}
	if t.generation == 0 {
		return 1
	}
	return t.generation
}

// Branch reports whether id has known children or a non-ready load status.
func (t *Tree) Branch(id string) bool {
	if t == nil {
		return false
	}
	n := t.nodes[id]
	return n != nil && (len(n.Children) > 0 || n.Status != LoadReady)
}

// Label returns the row's label (defaulting to its ID), or empty if absent.
func (t *Tree) Label(id string) string {
	if t == nil {
		return ""
	}
	if n := t.nodes[id]; n != nil {
		return n.Label
	}
	return ""
}

// HasChildren reports whether id is a branch with known or unloaded children.
func (t *Tree) HasChildren(id string) bool {
	return t.Branch(id)
}

// LoadState returns the row's child-loading status, or LoadReady for unknown IDs.
func (t *Tree) LoadState(id string) LoadState {
	if t == nil {
		return LoadReady
	}
	if n := t.nodes[id]; n != nil {
		return n.Status
	}
	return LoadReady
}

// LoadError returns the current load failure message for id, or empty if none.
func (t *Tree) LoadError(id string) string {
	if t == nil {
		return ""
	}
	if n := t.nodes[id]; n != nil {
		return n.Message
	}
	return ""
}

// HasAncestor reports whether id equals ancestorID or descends from it.
func (t *Tree) HasAncestor(id, ancestorID string) bool {
	if t == nil || id == "" || ancestorID == "" {
		return false
	}
	for cur := id; cur != ""; {
		if cur == ancestorID {
			return true
		}
		n := t.nodes[cur]
		if n == nil {
			return false
		}
		cur = n.Parent
	}
	return false
}

// ForEachLoadedBranch invokes fn for every indexed row with known children.
func (t *Tree) ForEachLoadedBranch(fn func(id string)) {
	if t == nil || t.closed || fn == nil {
		return
	}
	for _, n := range t.nodes {
		if len(n.Children) > 0 {
			fn(n.ID)
		}
	}
}

// RequestChildren starts or refreshes child loading for one branch without
// discarding existing children.
func (t *Tree) RequestChildren(id string) (Request, bool) {
	if t == nil {
		return Request{}, false
	}
	n := t.nodes[id]
	if t.closed || n == nil || n.Status == LoadLoading || !t.Branch(id) {
		return Request{}, false
	}
	t.sequence++
	n.Request = t.sequence
	n.Status = LoadLoading
	n.Message = ""
	t.revision++
	return Request{ID: id, Token: n.Request, owner: t}, true
}

// BindRequest binds an externally verified request ID and token to t.
func (t *Tree) BindRequest(id string, token uint64) Request {
	return Request{ID: id, Token: token, owner: t}
}

// ReceiveChildren adopts a child-load reply from src and reports whether the
// live hierarchy snapshot was updated (true on successful adoption, false on
// stale request, load error, or validation failure).
func (t *Tree) ReceiveChildren(req Request, src RowSource, loadErr error) (bool, error) {
	if t == nil {
		return false, ErrStaleRequest
	}
	n := t.nodes[req.ID]
	if t.closed || req.owner != t || req.Token == 0 || n == nil || n.Request != req.Token || n.Status != LoadLoading {
		return false, ErrStaleRequest
	}
	if loadErr != nil {
		n.Status = LoadFailed
		n.Message = loadErr.Error()
		t.revision++
		return false, nil
	}
	inherited := n.Check == CheckOn
	ids, err := replaceChildIndex(t, n, src, inherited)
	if err != nil {
		n.Status = LoadFailed
		n.Message = err.Error()
		t.revision++
		return false, err
	}
	n.Children = ids
	n.UnknownChildren = false
	n.KnownEmptyChildren = len(ids) == 0
	n.ExplicitBranch = false
	n.Status = LoadReady
	n.Message = ""
	n.Request = 0
	n.Check = checkValue(inherited)
	t.finishSnapshot()
	return true, nil
}

// Stage a reply before mutating any live node. For large branches index
// the surviving rows directly into a fresh map.
func replaceChildIndex(t *Tree, parent *Node, src RowSource, inheritCheck bool) ([]string, error) {
	incoming := 0
	if src != nil {
		incoming = src.Len()
	}
	oldCount := t.countRows(parent.Children)
	retained := len(t.nodes) - oldCount
	half := len(t.nodes) / 2
	rebuild := max(oldCount, incoming) > half
	var oldSubtree, next map[string]*Node
	var reserved func(string) bool
	if rebuild {
		next = make(map[string]*Node, retained+incoming)
		t.copyRows(next, t.roots, parent)
	} else {
		next = make(map[string]*Node, incoming)
		if oldCount != 0 {
			oldSubtree = make(map[string]*Node, oldCount)
			t.copyRows(oldSubtree, parent.Children, nil)
		}
		reserved = func(id string) bool { return t.nodes[id] != nil && oldSubtree[id] == nil }
	}
	ids, err := indexRows(t, src, parent, inheritCheck, next, reserved)
	if err != nil {
		return nil, err
	}
	// Nested replies can be large even with one immediate child. Rebuilding also
	// releases spare map buckets after a series of small removals.
	if !rebuild && (len(next) > half || t.nodesPeak > 2*(retained+len(next))) {
		t.copyRows(next, t.roots, parent)
		rebuild = true
	}
	if rebuild {
		t.replaceIndex(next)
	} else {
		// Equal IDs across snapshots can share different string backing storage.
		// Remove old keys before installing the validated snapshot's IDs.
		for id := range oldSubtree {
			delete(t.nodes, id)
		}
		reuseNodes(oldSubtree, next)
		for id, n := range next {
			t.nodes[id] = n
		}
		t.nodesPeak = max(t.nodesPeak, len(t.nodes))
	}
	return ids, nil
}

func (t *Tree) copyRows(dst map[string]*Node, ids []string, skipChildrenOf *Node) {
	for _, id := range ids {
		n := t.nodes[id]
		dst[n.ID] = n
		if n != skipChildrenOf {
			t.copyRows(dst, n.Children, skipChildrenOf)
		}
	}
}

func (t *Tree) countRows(ids []string) int {
	count := len(ids)
	for _, id := range ids {
		count += t.countRows(t.nodes[id].Children)
	}
	return count
}

// Preserve surviving node addresses after validation and zero removed nodes so
// no stale strings survive across snapshots.
func reuseNodes(previous, next map[string]*Node) {
	for id, old := range previous {
		switch n := next[id]; {
		case n == nil:
			*old = Node{}
		case n != old:
			pos := old.siblingPos
			*old = *n
			old.siblingPos = pos
			next[n.ID] = old
		}
	}
}

func (t *Tree) replaceIndex(next map[string]*Node) {
	if len(t.nodes) > 0 {
		reuseNodes(t.nodes, next)
	}
	t.nodes = next
	t.nodesPeak = len(next)
}

func (t *Tree) finishSnapshot() {
	t.revision++
	t.resetChecks()
}

// Close permanently disables mutations while keeping the last snapshot and
// checkbox selections readable.
func (t *Tree) Close() {
	if t == nil || t.closed {
		return
	}
	t.closed = true
	t.trimCheckIDs()
}
