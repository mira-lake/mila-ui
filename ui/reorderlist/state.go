package reorderlist

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
)

// State retains one mounted reorderable list's scroll viewport, previous order
// for host-driven reorder transitions, focus/reveal requests, and in-flight
// drag gesture across frames. Give every mounted instance its own State; its
// zero value is ready to use. All methods are nil-safe and reactive getters
// subscribe inside MyGo reactive scopes.
type State struct {
	rev            *ui.Signal[uint64]
	dragRev        *ui.Signal[uint64]
	groupSeen      map[string]bool
	scroll         *ui.ScrollState
	pressScroll    *ui.ScrollState
	identity       reordercore.IdentityState
	focus          reordercore.FocusState
	revealSeq      uint64
	drag           reordercore.DragState
	groupLayout    reordercore.GroupLayout
	poseScratch    []reordercore.RowPose
	movableScratch []bool

	// onCancel is hooked by the currently mounted controller so direct host
	// State.Cancel() immediately halts timers and resets active poses.
	owner    *listController
	onCancel func()
}

func (s *State) ensureSignals() {
	if s == nil {
		return
	}
	if s.rev == nil {
		s.rev = ui.NewSignal[uint64](0).OwnedWrite()
	}
	if s.dragRev == nil {
		s.dragRev = ui.NewSignal[uint64](0).OwnedWrite()
	}
}

func (s *State) ensureScroll() *ui.ScrollState {
	if s == nil {
		return ui.NewScrollState()
	}
	if s.scroll == nil {
		s.scroll = ui.NewScrollState()
	}
	return s.scroll
}

func (s *State) bump() {
	if s == nil {
		return
	}
	s.ensureSignals()
	s.rev.Set(s.rev.Peek() + 1)
}

func (s *State) bumpDrag() {
	if s == nil {
		return
	}
	s.ensureSignals()
	s.dragRev.Set(s.dragRev.Peek() + 1)
}

func (s *State) trackDrag() {
	if s == nil {
		return
	}
	s.ensureSignals()
	_ = s.dragRev.Get()
}

// FocusHandle requests keyboard focus on the grip handle of the item with the
// given stable ID once that item is present, enabled, and movable.
func (s *State) FocusHandle(id string) {
	if s == nil || !s.focus.RequestFocus(id) {
		return
	}
	if s.owner != nil {
		s.owner.pendingFocusIsRestore = false
		s.owner.invalidatePendingFocusRetry()
	}
	s.bump()
}

// Reveal brings the item with the given stable ID into view after the next
// layout of a bounded list (Options.Height > 0 or Options.MaxHeight > 0) or an
// enclosing scroll viewport. Reveal changes neither keyboard focus nor item
// order; an empty or missing ID clears any pending request.
func (s *State) Reveal(id string) {
	if s == nil {
		return
	}
	s.revealSeq++
	if s.owner != nil {
		s.owner.stopRevealLoop()
	}
	s.focus.RequestReveal(id)
	s.bump()
}

// Dragging reports whether a pointer drag gesture has crossed the movement
// threshold and is actively previewing slot displacement.
func (s *State) Dragging() bool {
	if s == nil {
		return false
	}
	s.trackDrag()
	return s.drag.Dragging()
}

// ActiveID returns the stable Item.ID currently pressed or lifted via its
// drag handle, or "" when no pointer reorder gesture is active.
func (s *State) ActiveID() string {
	if s == nil {
		return ""
	}
	s.trackDrag()
	return s.drag.ActiveID()
}

// TargetIndex returns the zero-based preview slot index while Dragging is
// true, or -1 when idle. Groups includes its non-draggable header slots;
// use GroupMove indices to update host membership.
func (s *State) TargetIndex() int {
	if s == nil {
		return -1
	}
	s.trackDrag()
	return s.drag.TargetIndex()
}

// TargetDisallowed reports whether an active pointer drag is currently hovering
// over a candidate slot rejected by CanMove or Group.RejectIncoming.
func (s *State) TargetDisallowed() bool {
	if s == nil {
		return false
	}
	s.trackDrag()
	return s.drag.TargetDisallowed()
}

// Cancel aborts a press, drag or pending keyboard move without emitting
// OnReorder or OnMove. The list cancels automatically when it becomes hidden,
// leaves the viewport, is disabled, or loses its mounted State.
func (s *State) Cancel() {
	if s == nil {
		return
	}
	hadActive := s.drag.PressID != "" || s.drag.Commit != nil || s.pressScroll != nil
	s.drag.Cancel()
	s.pressScroll = nil
	if hadActive {
		if s.onCancel != nil {
			s.onCancel()
		}
		s.bumpDrag()
		s.bump()
	}
}

func (s *State) syncItems(items []Item) bool {
	return reordercore.SyncItems(&s.identity, itemSlice(items), func(present map[string]struct{}, idsValid bool) {
		s.drag.PruneSettles(present, idsValid)
	})
}

func (s *State) recordIdleOrder(listBounds reordercore.Rect, count int, rowBounds func(int) reordercore.Rect) {
	s.identity.RecordIdleOrder(listBounds, count, rowBounds)
}

// Move describes a user-requested order change for a single original item.
// ID is the moved entry's stable Item.ID; From and To are zero-based indices
// in the slice passed to List for that frame, guaranteed in bounds with
// From != To.
type Move struct {
	// ID is the stable Item.ID of the moved entry.
	ID string
	// From is the zero-based source index in the frame's item slice.
	From int
	// To is the zero-based destination index in the frame's item slice.
	To int
}

// MoveSlice returns a shallow copy of items with the element at from removed
// and inserted at to. Out-of-range or equal indices return a shallow copy
// unchanged so callers can apply Move values directly.
func MoveSlice[T any](items []T, from, to int) []T {
	return reordercore.MoveSlice(items, from, to)
}

func (s *State) retire() {
	if s == nil {
		return
	}
	scroll := s.scroll
	rev := s.rev
	dragRev := s.dragRev
	*s = State{
		rev:     rev,
		dragRev: dragRev,
		scroll:  scroll,
	}
	if dragRev != nil {
		dragRev.Set(dragRev.Peek() + 1)
	}
	if rev != nil {
		rev.Set(rev.Peek() + 1)
	}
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

func surfaceKind(sf Surface) reordercore.SurfaceKind {
	switch sf {
	case SurfaceInset:
		return reordercore.SurfaceInset
	case SurfaceFlush:
		return reordercore.SurfaceFlush
	default:
		return reordercore.SurfaceCards
	}
}
