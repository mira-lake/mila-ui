package composer

import (
	"math"
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

const orchDragThreshold float32 = 5

type orchSlotRect struct {
	id    string
	index int // Position in the full queue, including hidden batches.
	x, w  float32
}

type orchDropKind uint8

const (
	orchOutside orchDropKind = iota
	orchStay
	orchMove
	orchMerge
)

// slot addresses the visible track. boundary is the insertion point in the
// full queue before the source is removed, as required by ReorderBlock.
type orchDrop struct {
	kind           orchDropKind
	slot, boundary int
	reject         string
}

type orchDragState struct {
	changes *ui.Signal[int]
	pressID string
	source  int
	lifted  bool
	slots   []orchSlotRect
	drop    orchDrop
}

func (d *orchDragState) resetActive() {
	*d = orchDragState{changes: d.changes}
}

func orchInsertionX(slots []orchSlotRect, index int, rtl bool) float32 {
	start := func(slot orchSlotRect) float32 {
		if rtl {
			return slot.x + slot.w
		}
		return slot.x
	}
	end := func(slot orchSlotRect) float32 {
		if rtl {
			return slot.x
		}
		return slot.x + slot.w
	}
	direction := float32(1)
	if rtl {
		direction = -1
	}
	switch {
	case index == 0:
		return start(slots[0]) - 3*direction
	case index == len(slots):
		return end(slots[index-1]) + 2*direction
	default:
		return (end(slots[index-1]) + start(slots[index])) / 2
	}
}

func stepOrchDrag(state *State, o resolvedOptions, viewport, track ui.Element, pills []ui.Element, blocks []composercore.TurnBlock, reduced ui.Reader[bool], rtl ui.Reader[bool]) {
	if !track.Valid() || o.disabled || o.readOnly || len(pills) < 2 {
		return
	}
	c := ui.Current()
	d := &state.orch.orchDrag
	gate := composerface.ObserveElementGate(track, false)
	changes := d.changes
	queue := state.queueChanges
	revision := queue.Peek()
	current := func() bool {
		return d.changes == changes && state.queueChanges == queue && queue.Peek() == revision
	}
	notify := func() { changes.Set(changes.Peek() + 1) }
	var releaseEnabled bool
	cancel := func() {
		releaseEnabled = false
		if d.changes == changes && d.pressID != "" {
			d.resetActive()
			notify()
		}
	}
	ui.OnCleanup(func() {
		releaseEnabled = false
		if d.changes == changes {
			d.resetActive()
		}
	})
	// Another button may steal capture without delivering a cancel
	// event to the original pill. Retire on the outside press itself.
	track.OnPressOutside(cancel)
	track.OnShortcut(0, ui.KeyEscape, cancel)
	mount.ObserveInput(viewport, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button != 0 {
				cancel()
			} else {
				releaseEnabled = false
			}
		case ui.InputPointerUp:
			if ev.Button == 0 && !ev.Canceled {
				releaseEnabled = true
			}
		}
	})
	ui.Watch(func() bool { return gate.Unavailable.Get() || !c.WindowActive().Get() }, func(off, _ bool) {
		if off {
			cancel()
		}
	})
	var pointer ui.Point
	var start float32
	shift := ui.NewSignal(float32(0))
	update := func(x float32, force bool) {
		shift.Set(x - start)
		drop := d.hit(&state.orch.orchestration, viewport, track, pointer, rtl.Peek())
		if force || drop != d.drop {
			d.drop = drop
			notify()
		}
	}
	// Scrolling can move a different slot under a stationary pointer.
	ui.Watch(state.orch.orchScroll.X, func(_, _ float32) {
		if !d.lifted || !current() {
			return
		}
		x, _, ok := track.WindowToLocal(pointer.X, pointer.Y)
		if !ok {
			cancel()
			return
		}
		update(x, false)
	})
	ui.Effect(func() { changes.Get(); track.Repaint() })
	track.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !d.lifted || !viewport.Valid() || !track.Valid() {
			return
		}
		tok := composerTokens(p)
		switch d.drop.kind {
		case orchMove:
			line := r.X + orchInsertionX(d.slots, d.drop.slot, rtl.Peek())
			view := viewport.Shown()
			left := r.X + viewport.LayoutBounds().X + view.X - track.LayoutBounds().X
			line = min(max(line, left+1), left+view.W-1)
			p.Fill(ui.Rect{X: line - 1, Y: r.Y + 1, W: 2, H: r.H - 2}, tok.Action.InlineText, 1)
		case orchMerge:
			slot := d.slots[d.drop.slot]
			edge := tok.Action.InlineText
			if d.drop.reject != "" {
				edge = tok.Status.Danger.Mark
			}
			p.Border(ui.Rect{X: r.X + slot.x, Y: r.Y + (r.H-orchPillHeight)/2, W: slot.w, H: orchPillHeight}, edge, 2, tok.Radius.Control)
		}
	})
	for i, pill := range pills {
		if !orchAccess(state, blocks[i]).canReorder() {
			continue
		}
		id := blocks[i].ID
		pill.Style(s.Dynamic(func() s.Attr {
			changes.Get()
			if !d.lifted || d.pressID != id {
				return s.Attr{}
			}
			// Keep the pointer and its capture together, beneath the fixed
			// neighbors so their labels and drop indicators stay legible.
			pose := s.Transform{X: shift.Get()}
			if !reduced.Get() {
				pose.Scale = .98
			}
			return s.Of(s.Pose(pose), s.ZIndex(-1), s.Opacity(.32))
		}))
		pill.OnFocusLeave(func() {
			if d.pressID == id {
				cancel()
			}
		})
		mount.ObservePress(pill, func(down bool) {
			if !down && d.pressID == id && !releaseEnabled {
				cancel()
			}
		})
		pill.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerCancel || ev.Button != 0 || !c.WindowActive().Peek() {
				cancel()
				return
			}
			if ev.Kind == ui.PointerPress {
				if gate.InputBlocked() || !current() {
					cancel()
					return
				}
				x, _, ok := track.WindowToLocal(ev.Window.X, ev.Window.Y)
				if !ok {
					cancel()
					return
				}
				cancel()
				start = x
				d.pressID = id
				d.source = i
				return
			}
			if d.pressID != id {
				return
			}
			if ev.Kind == ui.PointerRelease {
				if !releaseEnabled || gate.InputBlocked() || !current() || !d.lifted || !c.WindowActive().Peek() {
					cancel()
					return
				}
				drag := *d
				drag.drop = d.hit(&state.orch.orchestration, viewport, track, ev.Window, rtl.Peek())
				cancel()
				drag.commit(state, o.Orchestration)
				return
			}
			if ev.Kind != ui.PointerMove {
				return
			}
			if gate.Blocked() || !current() {
				cancel()
				return
			}
			x, _, ok := track.WindowToLocal(ev.Window.X, ev.Window.Y)
			if !ok {
				cancel()
				return
			}
			wasLifted := d.lifted
			if !wasLifted {
				if math.Abs(float64(x-start)) < float64(orchDragThreshold) {
					return
				}
				d.slots = captureOrchSlots(track, pills, blocks, state.orch.orchestration.Blocks)
				if d.slots == nil {
					cancel()
					return
				}
				d.lifted = true
				state.orch.orchMoreOpen = false
			}
			pointer = ev.Window
			update(x, !wasLifted)
		})
	}
}

// captureOrchSlots samples all drop targets in the track's pointer coordinate space.
func captureOrchSlots(track ui.Element, pills []ui.Element, blocks, all []composercore.TurnBlock) []orchSlotRect {
	slots := make([]orchSlotRect, len(pills))
	pos := 0
	for i, pill := range pills {
		b := pill.LayoutBounds()
		left, y := pill.LocalToWindow(0, b.H/2)
		right, rightY := pill.LocalToWindow(b.W, b.H/2)
		x1, _, ok1 := track.WindowToLocal(left, y)
		x2, _, ok2 := track.WindowToLocal(right, rightY)
		if !ok1 || !ok2 || !(x2 > x1) {
			return nil
		}
		for pos < len(all) && all[pos].ID != blocks[i].ID {
			pos++
		}
		if pos == len(all) {
			return nil
		}
		slots[i] = orchSlotRect{id: blocks[i].ID, index: pos, x: x1, w: x2 - x1}
		pos++
	}
	return slots
}

// hit uses the original slots, never the moving source's current bounds.
// Both pointer feedback and release use the same clipped viewport and rules.
func (d *orchDragState) hit(q *composercore.OrchestrationQueue, viewport, track ui.Element, at ui.Point, rtl bool) orchDrop {
	// Shown is local to the scroll view and includes its ancestors' clips.
	vx, vy, ok := viewport.WindowToLocal(at.X, at.Y)
	if !ok || !viewport.Shown().Contains(ui.Point{X: vx, Y: vy}) {
		return orchDrop{}
	}
	x, _, ok := track.WindowToLocal(at.X, at.Y)
	if !ok {
		return orchDrop{}
	}
	i := sort.Search(len(d.slots), func(i int) bool {
		slot := d.slots[i]
		if rtl {
			return x >= slot.x
		}
		return x <= slot.x+slot.w
	})
	if i < len(d.slots) {
		slot := d.slots[i]
		margin := slot.w * .18
		if i != d.source && x >= slot.x+margin && x <= slot.x+slot.w-margin {
			if d.drop.kind == orchMerge && d.drop.slot == i {
				return d.drop
			}
			_, reason := q.CanMerge(d.pressID, slot.id)
			return orchDrop{kind: orchMerge, slot: i, reject: reason}
		}
		mid := slot.x + slot.w/2
		if (!rtl && x >= mid) || (rtl && x <= mid) {
			i++
		}
	}
	boundary := d.slots[len(d.slots)-1].index + 1
	if i < len(d.slots) {
		boundary = d.slots[i].index
	}
	from := d.slots[d.source].index
	if boundary == from || boundary == from+1 {
		return orchDrop{kind: orchStay}
	}
	return orchDrop{kind: orchMove, slot: i, boundary: boundary}
}

// Resolve a visible boundary against the live queue. Hidden trailing batches
// stay behind the last visible slot for both pointer and keyboard moves.
func (s *State) reorderAtNeighbor(id, neighbor string, after bool) bool {
	i := s.orch.orchestration.IndexOf(neighbor)
	if i < 0 {
		return false
	}
	if after {
		i++
	}
	return s.ReorderBlock(id, i)
}

func (d *orchDragState) commit(state *State, o OrchestrationOptions) {
	var changed bool
	switch d.drop.kind {
	case orchMerge:
		if d.drop.reject != "" {
			if o.OnReject != nil {
				o.OnReject(d.drop.reject)
			}
			return
		}
		changed = state.MergeBlocks(d.pressID, d.slots[d.drop.slot].id)
	case orchMove:
		changed = state.ReorderBlock(d.pressID, d.drop.boundary)
	}
	if changed && o.OnChange != nil {
		o.OnChange()
	}
}
