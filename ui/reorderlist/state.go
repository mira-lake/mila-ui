package reorderlist

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

// State retains one mounted reorderable list's scroll viewport, per-item
// grip handles, rolling ordinal history, previous idle geometry for host-driven
// reorder transitions, and in-flight drag gesture across frames. Give every
// mounted instance its own State; its zero value is ready to use.
type State struct {
	scroll         ui.ScrollState
	handles        map[string]*ui.Handle
	prevPositions  map[string]int
	prunedIDs      []string
	lastIDs        []string
	lastVisualYs   map[string]float32
	lastHeights    map[string]float32
	pendingFocusID string
	revealID       string
	drag           dragState
}

// FocusHandle requests keyboard focus on the grip handle of the item with the
// given stable ID on the current or next build in which that item is enabled.
func (s *State) FocusHandle(c *ui.Context, id string) {
	if s == nil || id == "" {
		return
	}
	s.pendingFocusID = id
	if c != nil {
		s.handleFor(id).Focus(c)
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

// Cancel aborts any active press or lifted pointer drag without emitting
// OnReorder or OnMove. Call Cancel before hiding a still-mounted parent panel;
// native Hidden preserves the subtree rather than unmounting it.
func (s *State) Cancel() {
	if s == nil {
		return
	}
	if s.drag.pressID != "" {
		s.drag.canceled = true
		s.drag.lifted = false
		s.drag.disallowedTarget = false
		s.drag.disallowedSlot = -1
		s.drag.fromSurface = false
	}
	s.drag.awaitCommitID = ""
	s.drag.awaitSlots = nil
	s.drag.awaitVisualYs = nil
	s.drag.awaitVelocity = 0
	s.drag.lastAutoScroll = time.Time{}
}

func (s *State) handleFor(id string) *ui.Handle {
	if s.handles == nil {
		s.handles = make(map[string]*ui.Handle)
	}
	h, ok := s.handles[id]
	if !ok {
		h = &ui.Handle{}
		s.handles[id] = h
	}
	return h
}

func (s *State) pruneItems(items []Item) {
	if len(s.handles) == 0 && len(s.prevPositions) == 0 && len(s.drag.settles) == 0 {
		s.syncIDSlice(&s.prunedIDs, items)
		return
	}
	if equalIDs(s.prunedIDs, items) {
		return
	}
	s.syncIDSlice(&s.prunedIDs, items)
	if len(items) <= 24 {
		for id := range s.handles {
			if itemIndexByID(items, id) < 0 {
				delete(s.handles, id)
			}
		}
		for id := range s.prevPositions {
			if itemIndexByID(items, id) < 0 {
				delete(s.prevPositions, id)
			}
		}
		for id := range s.drag.settles {
			if itemIndexByID(items, id) < 0 {
				delete(s.drag.settles, id)
			}
		}
	} else {
		keep := make(map[string]struct{}, len(items))
		for _, it := range items {
			if it.ID != "" {
				keep[it.ID] = struct{}{}
			}
		}
		for id := range s.handles {
			if _, ok := keep[id]; !ok {
				delete(s.handles, id)
			}
		}
		for id := range s.prevPositions {
			if _, ok := keep[id]; !ok {
				delete(s.prevPositions, id)
			}
		}
		for id := range s.drag.settles {
			if _, ok := keep[id]; !ok {
				delete(s.drag.settles, id)
			}
		}
	}
	if len(s.drag.settles) == 0 {
		s.drag.settleDeclined = false
	}
}

func (s *State) syncIDSlice(dst *[]string, items []Item) {
	if cap(*dst) < len(items) {
		*dst = make([]string, len(items))
	} else {
		*dst = (*dst)[:len(items)]
	}
	for i := range items {
		(*dst)[i] = items[i].ID
	}
}

func (s *State) recordIdleGeometry(list ui.Element, rows []ui.Element, items []Item) {
	lb := list.Bounds()
	if lb.W <= 0 || len(rows) != len(items) || len(items) == 0 {
		return
	}
	if s.lastVisualYs == nil {
		s.lastVisualYs = make(map[string]float32, len(items))
		s.lastHeights = make(map[string]float32, len(items))
	} else {
		clear(s.lastVisualYs)
		clear(s.lastHeights)
	}
	for i, el := range rows {
		b := el.Bounds()
		if b.H <= 0 || items[i].ID == "" {
			return
		}
		s.lastVisualYs[items[i].ID] = b.Y - lb.Y
		s.lastHeights[items[i].ID] = b.H
	}
	s.syncIDSlice(&s.lastIDs, items)
}

func (s *State) clearIdleGeometry() {
	s.lastIDs = nil
	clear(s.lastVisualYs)
	clear(s.lastHeights)
}

func (s *State) recordPosition(id string, pos int) (prev int) {
	if s.prevPositions == nil {
		s.prevPositions = make(map[string]int)
	}
	prev = s.prevPositions[id]
	s.prevPositions[id] = pos
	return prev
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

type mountGuard struct {
	state    *State
	measured bool
	narrow   bool
}

// Close clears transient gesture state when a mounted List leaves the tree.
func (g *mountGuard) Close() error {
	if g != nil && g.state != nil {
		g.state.drag.resetAll()
		g.state.clearIdleGeometry()
		g.state.prunedIDs = nil
		g.state.pendingFocusID = ""
		g.state.revealID = ""
	}
	return nil
}
