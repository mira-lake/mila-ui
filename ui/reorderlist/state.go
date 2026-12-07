package reorderlist

import (
	"slices"
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

var reorderStateSeq atomic.Uint64

// State retains one mounted reorderable list's scroll viewport, per-item
// grip handles, previous order for host-driven reorder transitions, and
// in-flight drag gesture across frames. Give every mounted instance its own
// State; its zero value is ready to use.
type State struct {
	id              uint64
	groupSeen       map[string]bool
	scroll          ui.ScrollState
	handles         map[string]*ui.Handle
	itemIDs         []string
	idsValid        bool
	lastIDs         []string
	pendingFocusID  string
	keyboardFocusID string
	revealID        string
	drag            dragState
}

func (s *State) keyID() string {
	if s.id == 0 {
		s.id = reorderStateSeq.Add(1)
	}
	return strconv.FormatUint(s.id, 10)
}

// FocusHandle requests keyboard focus on the grip handle of the item with the
// given stable ID on the current or next build in which that item is enabled.
func (s *State) FocusHandle(c *ui.Context, id string) {
	if s == nil || id == "" {
		return
	}
	s.pendingFocusID = id
	if c != nil {
		c.Invalidate()
	}
}

// Reveal brings the item with the given stable ID into view after the next
// layout of a bounded list (Options.Height > 0 or Options.MaxHeight > 0).
// It can also scroll enclosing viewports. Reveal changes neither keyboard
// focus nor item order; an empty or missing ID clears any pending request.
func (s *State) Reveal(id string) {
	if s == nil {
		return
	}
	s.revealID = id
}

// Dragging reports whether a pointer drag gesture has crossed the movement
// threshold and is actively previewing slot displacement.
func (s *State) Dragging() bool {
	return s != nil && s.drag.lifted && !s.drag.canceled
}

// ActiveID returns the stable Item.ID currently pressed or lifted via its
// drag handle, or "" when no pointer reorder gesture is active.
func (s *State) ActiveID() string {
	if s == nil || s.drag.canceled {
		return ""
	}
	return s.drag.pressID
}

// TargetIndex returns the zero-based preview slot index while Dragging is
// true, or -1 when idle. Groups includes its non-draggable header slots;
// use GroupMove indices to update host membership.
func (s *State) TargetIndex() int {
	if !s.Dragging() {
		return -1
	}
	return s.drag.toIndex
}

// TargetDisallowed reports whether an active pointer drag is currently hovering
// over a candidate slot rejected by CanMove or Group.RejectIncoming.
func (s *State) TargetDisallowed() bool {
	return s.Dragging() && s.drag.disallowedTarget
}

// Cancel aborts a press, drag or pending keyboard move without emitting
// OnReorder or OnMove. The list cancels automatically when it becomes hidden,
// leaves the viewport, is disabled, or loses its mounted State.
func (s *State) Cancel() {
	if s == nil {
		return
	}
	if s.drag.pressID != "" {
		s.drag.cancelActive()
	}
	s.drag.commit = nil
}

func (s *State) handleFor(pool *handlepool.Pool, id string) *ui.Handle {
	if s.handles == nil {
		s.handles = make(map[string]*ui.Handle)
	}
	h, ok := s.handles[id]
	if !ok {
		handle := pool.Take()
		h = &handle
		s.handles[id] = h
	}
	return h
}

func (s *State) syncItems(pool *handlepool.Pool, items []Item) bool {
	if equalIDs(s.itemIDs, items) {
		return s.idsValid
	}
	s.itemIDs = snapshotIDs(items)
	present := make(map[string]struct{}, len(items))
	for _, id := range s.itemIDs {
		present[id] = struct{}{}
	}
	_, emptyID := present[""]
	s.idsValid = !emptyID && len(present) == len(items)
	for id, handle := range s.handles {
		if _, ok := present[id]; !ok || !s.idsValid {
			pool.Put(*handle)
			delete(s.handles, id)
		}
	}
	for id := range s.drag.settles {
		if _, ok := present[id]; !ok || !s.idsValid {
			delete(s.drag.settles, id)
		}
	}
	if len(s.drag.settles) == 0 {
		s.drag.settleDeclined = false
	}
	return s.idsValid
}

func (s *State) recordIdleOrder(list ui.Element, rows []ui.Element) {
	if slices.Equal(s.lastIDs, s.itemIDs) || list.Bounds().W <= 0 {
		return
	}
	for _, el := range rows {
		if el.Bounds().H <= 0 {
			return
		}
	}
	// syncItems replaces this snapshot when the host changes the order.
	s.lastIDs = s.itemIDs
}

func (s *State) clearIdleGeometry() {
	s.lastIDs = nil
}

// Move describes a user-requested order change for a single original item.
// ID is the moved entry's stable Item.ID; From and To are zero-based indices
// in the slice passed to List for that frame, guaranteed in bounds with
// From != To.
type Move struct {
	ID   string
	From int
	To   int
}

// MoveSlice returns a shallow copy of items with the element at from removed
// and inserted at to. Out-of-range or equal indices return a shallow copy
// unchanged so callers can apply Move values directly.
func MoveSlice[T any](items []T, from, to int) []T {
	out := slices.Clone(items)
	if from < 0 || from >= len(out) || to < 0 || to >= len(out) || from == to {
		return out
	}
	moved := out[from]
	if from < to {
		copy(out[from:to], out[from+1:to+1])
	} else {
		copy(out[to+1:from+1], out[to:from])
	}
	out[to] = moved
	return out
}

type layoutMemory struct {
	measured bool
	narrow   bool
}

func (s *State) retire(pool *handlepool.Pool) {
	for _, handle := range s.handles {
		pool.Put(*handle)
	}
	pool.Put(s.scroll.Handle)
	*s = State{scroll: ui.ScrollState{X: s.scroll.X, Y: s.scroll.Y}}
}
