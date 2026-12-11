package reordercore

import "slices"

// IdentityState tracks the active item ID snapshot, ID uniqueness validation,
// and last resting order used to detect host-driven FLIP permutations.
type IdentityState struct {
	ItemIDs  []string
	IDsValid bool
	LastIDs  []string
}

// SyncItems refreshes the item ID snapshot in s when items changes, validates
// that all IDs are non-empty and unique, and invokes pruneStale with the
// current ID membership set and validity flag whenever the snapshot changed.
func SyncItems[L ItemList](s *IdentityState, items L, pruneStale func(present map[string]struct{}, idsValid bool)) bool {
	if s == nil {
		return false
	}
	if EqualIDs(s.ItemIDs, items) {
		return s.IDsValid
	}
	s.ItemIDs = SnapshotIDs(items)
	present := make(map[string]struct{}, len(s.ItemIDs))
	for _, id := range s.ItemIDs {
		present[id] = struct{}{}
	}
	_, emptyID := present[""]
	s.IDsValid = !emptyID && len(present) == len(s.ItemIDs)
	if pruneStale != nil {
		pruneStale(present, s.IDsValid)
	}
	return s.IDsValid
}

// RecordIdleOrder captures the current item ID snapshot as the resting order
// once the list and every row have positive finite measured bounds.
func (s *IdentityState) RecordIdleOrder(listBounds Rect, rowCount int, rowBounds func(int) Rect) {
	if s == nil || slices.Equal(s.LastIDs, s.ItemIDs) || !isFiniteRect(listBounds) || listBounds.W <= 0 {
		return
	}
	if rowCount != len(s.ItemIDs) || (rowCount > 0 && rowBounds == nil) {
		return
	}
	for i := range rowCount {
		b := rowBounds(i)
		if !isFiniteRect(b) || b.H <= 0 {
			return
		}
	}
	// SyncItems replaces s.ItemIDs whenever the host changes the order.
	s.LastIDs = s.ItemIDs
}

// ClearIdleGeometry discards the last resting order snapshot so the next build
// does not synthesize a stale host-driven permutation transition.
func (s *IdentityState) ClearIdleGeometry() {
	if s == nil {
		return
	}
	s.LastIDs = nil
}

// SnapshotIDs returns a newly allocated slice of item IDs from items.
func SnapshotIDs[L ItemList](items L) []string {
	n := items.Len()
	ids := make([]string, n)
	for i := range n {
		ids[i] = items.ItemMeta(i).ID
	}
	return ids
}

// EqualIDs reports whether ids matches items' IDs element-for-element.
func EqualIDs[L ItemList](ids []string, items L) bool {
	n := items.Len()
	if len(ids) != n {
		return false
	}
	for i := range n {
		if ids[i] != items.ItemMeta(i).ID {
			return false
		}
	}
	return true
}

// SameIDSet reports whether ids and items contain the exact same non-empty set
// of unique IDs in any order. Callers must ensure both sequences have unique
// IDs (as guaranteed when IDsValid is true).
func SameIDSet[L ItemList](ids []string, items L) bool {
	n := items.Len()
	if len(ids) != n || n == 0 {
		return false
	}
	if n <= 24 {
		for _, id := range ids {
			if ItemIndexByID(items, id) < 0 {
				return false
			}
		}
		return true
	}
	have := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		have[id] = struct{}{}
	}
	for i := range n {
		if _, ok := have[items.ItemMeta(i).ID]; !ok {
			return false
		}
	}
	return true
}

// ItemIndexByID returns the first index in items whose ID equals id, or -1
// when id is empty or absent.
func ItemIndexByID[L ItemList](items L, id string) int {
	if id == "" {
		return -1
	}
	n := items.Len()
	for i := range n {
		if items.ItemMeta(i).ID == id {
			return i
		}
	}
	return -1
}

// PrepareMovable computes per-row movability flags into dst (reusing capacity
// when available) by combining each item's Disabled flag, optional precomputed
// eligibility slice, and optional canStart policy predicate. When both
// eligible and canStart are nil, it returns nil and true so callers skip
// per-row lookups.
func PrepareMovable[L ItemList](dst []bool, items L, eligible []bool, canStart func(int) bool) (movable []bool, anyMovable bool) {
	if eligible == nil && canStart == nil {
		return nil, true
	}
	n := items.Len()
	if n == 0 {
		return nil, false
	}
	if eligible != nil && len(eligible) == n {
		movable = eligible
	} else {
		if cap(dst) < n {
			movable = make([]bool, n)
		} else {
			movable = dst[:n]
			clear(movable)
		}
	}
	for i := range n {
		item := items.ItemMeta(i)
		ok := !item.Disabled && (eligible == nil || (i < len(eligible) && eligible[i]))
		if ok && canStart != nil {
			ok = canStart(i)
		}
		movable[i] = ok
		if ok {
			anyMovable = true
		}
	}
	return movable, anyMovable
}

// HasAnyAllowedSlot reports whether an item at index from has at least one
// legal destination slot within count rows under allow.
func HasAnyAllowedSlot(from, count int, allow func(from, to int) bool) bool {
	if from < 0 || from >= count {
		return false
	}
	if allow == nil {
		return count > 1
	}
	for to := range count {
		if to != from && allow(from, to) {
			return true
		}
	}
	return false
}

// ResolveKeyboardTarget selects the destination slot index for a keyboard
// reorder command starting from index from within count rows, skipping any
// slot rejected by allow. It returns -1 when no legal destination exists.
func ResolveKeyboardTarget(from, count int, dir KeyMoveDir, allow func(from, to int) bool) int {
	if from < 0 || from >= count || dir == KeyMoveNone {
		return -1
	}
	ok := func(to int) bool {
		return to >= 0 && to < count && to != from && (allow == nil || allow(from, to))
	}
	switch dir {
	case KeyMoveUp:
		for to := from - 1; to >= 0; to-- {
			if ok(to) {
				return to
			}
		}
	case KeyMoveDown:
		for to := from + 1; to < count; to++ {
			if ok(to) {
				return to
			}
		}
	case KeyMoveHome:
		for to := 0; to < from; to++ {
			if ok(to) {
				return to
			}
		}
	case KeyMoveEnd:
		for to := count - 1; to > from; to-- {
			if ok(to) {
				return to
			}
		}
	}
	return -1
}

// FocusState tracks pending focus requests, keyboard-initiated focus rings,
// and scroll-reveal requests across frames.
type FocusState struct {
	PendingFocusID  string
	KeyboardFocusID string
	RevealID        string
}

// RequestFocus records a deferred focus request for id when id is non-empty.
func (f *FocusState) RequestFocus(id string) bool {
	if f == nil || id == "" {
		return false
	}
	f.PendingFocusID = id
	return true
}

// RequestReveal records a deferred scroll-into-view request for id. An empty id
// clears any pending reveal request.
func (f *FocusState) RequestReveal(id string) {
	if f == nil {
		return
	}
	f.RevealID = id
}

// ConsumePendingFocus resolves PendingFocusID in f against items when the item
// is present, enabled, and movable. It returns the ID to focus and clears
// PendingFocusID when satisfied.
func ConsumePendingFocus[L ItemList](f *FocusState, items L, canReorder bool, movableAt func(int) bool) (string, bool) {
	if f == nil || f.PendingFocusID == "" {
		return "", false
	}
	idx := ItemIndexByID(items, f.PendingFocusID)
	if idx < 0 || !canReorder || items.ItemMeta(idx).Disabled || (movableAt != nil && !movableAt(idx)) {
		return "", false
	}
	id := f.PendingFocusID
	f.PendingFocusID = ""
	return id, true
}

// ReconcileKeyboardFocus retains KeyboardFocusID only while the list remains
// reorderable and either focus was just requested, a keyboard commit is in
// flight for that item, or its grip handle currently holds focus.
func (f *FocusState) ReconcileKeyboardFocus(available, idsValid, canReorder bool, justFocusedID string, keyboardCommitID string, handleFocused func(id string) bool) {
	if f == nil || f.KeyboardFocusID == "" {
		return
	}
	if !available || !idsValid || !canReorder {
		f.KeyboardFocusID = ""
		return
	}
	keep := justFocusedID == f.KeyboardFocusID ||
		f.PendingFocusID == f.KeyboardFocusID ||
		(keyboardCommitID != "" && keyboardCommitID == f.KeyboardFocusID)
	if !keep && (handleFocused == nil || !handleFocused(f.KeyboardFocusID)) {
		f.KeyboardFocusID = ""
	}
}

// ConsumeReveal resolves and clears RevealID in f, returning the target row
// index when a scroll target is active and the item is present.
func ConsumeReveal[L ItemList](f *FocusState, items L, hasScroll bool) (int, bool) {
	if f == nil || f.RevealID == "" {
		return -1, false
	}
	idx := ItemIndexByID(items, f.RevealID)
	f.RevealID = ""
	if !hasScroll || idx < 0 {
		return -1, false
	}
	return idx, true
}
