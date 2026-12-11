package reorderlist

import (
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

var reorderStateSeq atomic.Uint64

// State retains one mounted reorderable list's scroll viewport, per-item
// grip handles, previous order for host-driven reorder transitions, and
// in-flight drag gesture across frames. Give every mounted instance its own
// State; its zero value is ready to use.
type State struct {
	id             uint64
	groupSeen      map[string]bool
	scroll         ui.ScrollState
	pressScroll    *ui.ScrollState
	handles        map[string]*ui.Handle
	identity       reordercore.IdentityState
	focus          reordercore.FocusState
	drag           reordercore.DragState
	groupLayout    reordercore.GroupLayout
	poseScratch    []reordercore.RowPose
	movableScratch []bool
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
	if s == nil || !s.focus.RequestFocus(id) {
		return
	}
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
	s.focus.RequestReveal(id)
}

// Dragging reports whether a pointer drag gesture has crossed the movement
// threshold and is actively previewing slot displacement.
func (s *State) Dragging() bool {
	return s != nil && s.drag.Dragging()
}

// ActiveID returns the stable Item.ID currently pressed or lifted via its
// drag handle, or "" when no pointer reorder gesture is active.
func (s *State) ActiveID() string {
	if s == nil {
		return ""
	}
	return s.drag.ActiveID()
}

// TargetIndex returns the zero-based preview slot index while Dragging is
// true, or -1 when idle. Groups includes its non-draggable header slots;
// use GroupMove indices to update host membership.
func (s *State) TargetIndex() int {
	if s == nil {
		return -1
	}
	return s.drag.TargetIndex()
}

// TargetDisallowed reports whether an active pointer drag is currently hovering
// over a candidate slot rejected by CanMove or Group.RejectIncoming.
func (s *State) TargetDisallowed() bool {
	return s != nil && s.drag.TargetDisallowed()
}

// Cancel aborts a press, drag or pending keyboard move without emitting
// OnReorder or OnMove. The list cancels automatically when it becomes hidden,
// leaves the viewport, is disabled, or loses its mounted State.
func (s *State) Cancel() {
	if s == nil {
		return
	}
	s.drag.Cancel()
	s.pressScroll = nil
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
	return reordercore.SyncItems(&s.identity, itemSlice(items), func(present map[string]struct{}, idsValid bool) {
		for id, handle := range s.handles {
			if _, ok := present[id]; !ok || !idsValid {
				pool.Put(*handle)
				delete(s.handles, id)
			}
		}
		s.drag.PruneSettles(present, idsValid)
	})
}

func (s *State) recordIdleOrder(list ui.Element, rows []ui.Element) {
	s.identity.RecordIdleOrder(uiRectToCore(list.Bounds()), len(rows), func(i int) reordercore.Rect {
		return uiRectToCore(rows[i].Bounds())
	})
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
	return reordercore.MoveSlice(items, from, to)
}

func (s *State) retire(pool *handlepool.Pool) {
	for _, handle := range s.handles {
		pool.Put(*handle)
	}
	pool.Put(s.scroll.Handle)
	*s = State{scroll: ui.ScrollState{X: s.scroll.X, Y: s.scroll.Y}}
}

type itemSlice []Item

// Len returns the number of items in the slice.
func (s itemSlice) Len() int { return len(s) }

// ItemMeta returns identity and lock metadata for item i.
func (s itemSlice) ItemMeta(i int) reordercore.ItemMeta {
	return reordercore.ItemMeta{ID: s[i].ID, Disabled: s[i].Disabled}
}

func toCoreMove(m Move) reordercore.Move {
	return reordercore.Move{ID: m.ID, From: m.From, To: m.To}
}

func fromCoreMove(m reordercore.Move) Move {
	return Move{ID: m.ID, From: m.From, To: m.To}
}

func uiRectToCore(r ui.Rect) reordercore.Rect {
	return reordercore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func surfaceKind(s Surface) reordercore.SurfaceKind {
	switch s {
	case SurfaceInset:
		return reordercore.SurfaceInset
	case SurfaceFlush:
		return reordercore.SurfaceFlush
	default:
		return reordercore.SurfaceCards
	}
}
