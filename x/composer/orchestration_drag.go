package composer

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

const orchDragThreshold float32 = 5

type orchSlotRect struct {
	id   string
	x, w float32
}

type orchDragState struct {
	changes *ui.Signal[int]
	pressID string

	lifted       bool
	slots        []orchSlotRect
	mergeTarget  string
	mergeAllowed bool
	insertIndex  int
}

func (d *orchDragState) resetActive() {
	*d = orchDragState{changes: d.changes, insertIndex: -1}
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

func stepOrchDrag(state *State, o resolvedOptions, track ui.Element, pills []ui.Element, blocks []composercore.TurnBlock, reduced ui.Reader[bool], rtl ui.Reader[bool]) {
	if !track.Valid() || o.disabled || o.readOnly || len(pills) < 2 {
		return
	}
	c := ui.Current()
	d := &state.orch.orchDrag
	gate := composerface.ObserveElementGate(track, false)
	changes := d.changes
	notify := func() { changes.Set(changes.Peek() + 1) }
	var releaseEnabled bool
	cancel := func() {
		releaseEnabled = false
		if d.pressID != "" {
			d.resetActive()
			notify()
		}
	}
	ui.OnCleanup(func() {
		releaseEnabled = false
		d.resetActive()
	})
	// Another button may steal capture without delivering a cancel
	// event to the original pill. Retire on the outside press itself.
	track.OnPressOutside(cancel)
	track.OnShortcut(0, ui.KeyEscape, cancel)
	mount.ObserveInput(track, func(ev ui.InputEvent) {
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
	ui.Effect(func() { changes.Get(); track.Repaint() })
	track.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if d.lifted && d.mergeTarget == "" && d.insertIndex >= 0 && len(d.slots) == len(blocks) {
			line := r.X + orchInsertionX(d.slots, d.insertIndex, rtl.Peek())
			p.Fill(ui.Rect{X: line - 1, Y: r.Y + 3, W: 2, H: r.H - 6}, composerTokens(p).Action.InlineText, 1)
		}
	})
	for i, pill := range pills {
		if !orchAccess(state, blocks[i]).canReorder() {
			continue
		}
		id := blocks[i].ID
		var start float32
		shift := ui.NewSignal(float32(0))
		pill.Style(s.Dynamic(func() s.Attr {
			changes.Get()
			if !d.lifted || d.pressID != id {
				return s.Attr{}
			}
			pose := s.Transform{X: shift.Get()}
			if !reduced.Get() {
				pose.Scale = 1.03
			}
			return s.Of(s.Pose(pose), s.ZIndex(10), s.Opacity(.9))
		}))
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
				if gate.InputBlocked() {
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
				return
			}
			if d.pressID != id {
				return
			}
			if ev.Kind == ui.PointerRelease {
				wasReleased := releaseEnabled
				drop := *d
				blocked := gate.InputBlocked() || !c.WindowActive().Peek()
				cancel()
				if !wasReleased || blocked {
					return
				}
				x, _, ok := track.WindowToLocal(ev.Window.X, ev.Window.Y)
				if !ok {
					return
				}
				if drop.lifted && orchSlotsMatch(drop.slots, visibleOrchBlocks(state.orch.orchestration.Blocks, o.Orchestration.HideBatchCards)) {
					drop.updateTarget(state, x, rtl.Peek())
					drop.commit(state, o.Orchestration)
				}
				return
			}
			if ev.Kind != ui.PointerMove || gate.Blocked() {
				if gate.Blocked() {
					cancel()
				}
				return
			}
			x, _, ok := track.WindowToLocal(ev.Window.X, ev.Window.Y)
			if !ok {
				cancel()
				return
			}
			dx := x - start
			wasLifted := d.lifted
			if !wasLifted {
				if math.Abs(float64(dx)) < float64(orchDragThreshold) {
					return
				}
				d.slots = captureOrchSlots(track, pills, blocks)
				if d.slots == nil {
					cancel()
					return
				}
				d.lifted = true
				state.orch.orchMoreOpen = false
			}
			target, allowed, index := d.mergeTarget, d.mergeAllowed, d.insertIndex
			d.updateTarget(state, x, rtl.Peek())
			shift.Set(dx)
			// Only the source moves while the drop feedback stays the same.
			if !wasLifted || target != d.mergeTarget || allowed != d.mergeAllowed || index != d.insertIndex {
				notify()
			}
		})
	}
}

func orchSlotsMatch(slots []orchSlotRect, blocks []composercore.TurnBlock) bool {
	if len(slots) != len(blocks) {
		return false
	}
	for i, slot := range slots {
		if slot.id != blocks[i].ID {
			return false
		}
	}
	return true
}

// captureOrchSlots samples all drop targets in the track's pointer coordinate space.
func captureOrchSlots(track ui.Element, pills []ui.Element, blocks []composercore.TurnBlock) []orchSlotRect {
	slots := make([]orchSlotRect, len(pills))
	for i, pill := range pills {
		b := pill.LayoutBounds()
		left, y := pill.LocalToWindow(0, b.H/2)
		right, rightY := pill.LocalToWindow(b.W, b.H/2)
		x1, _, ok1 := track.WindowToLocal(left, y)
		x2, _, ok2 := track.WindowToLocal(right, rightY)
		if !ok1 || !ok2 || !(x2 > x1) {
			return nil
		}
		slots[i] = orchSlotRect{id: blocks[i].ID, x: x1, w: x2 - x1}
	}
	return slots
}

func (d *orchDragState) clearTarget() {
	d.mergeTarget = ""
	d.mergeAllowed = false
	d.insertIndex = -1
}

func (d *orchDragState) updateTarget(state *State, x float32, rtl bool) {
	d.clearTarget()
	for _, slot := range d.slots {
		margin := slot.w * .18
		if slot.id != d.pressID && x >= slot.x+margin && x <= slot.x+slot.w-margin {
			d.mergeTarget = slot.id
			d.mergeAllowed, _ = state.orch.orchestration.CanMerge(d.pressID, slot.id)
			return
		}
	}
	d.insertIndex = len(d.slots)
	for i, slot := range d.slots {
		mid := slot.x + slot.w/2
		if (!rtl && x < mid) || (rtl && x > mid) {
			d.insertIndex = i
			return
		}
	}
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

// commit resolves the captured neighbor against the live queue, including hidden blocks.
func (d *orchDragState) commit(state *State, o OrchestrationOptions) {
	var changed bool
	switch {
	case d.mergeTarget != "":
		if ok, reason := state.orch.orchestration.CanMerge(d.pressID, d.mergeTarget); !ok {
			if o.OnReject != nil {
				o.OnReject(reason)
			}
			return
		}
		changed = state.MergeBlocks(d.pressID, d.mergeTarget)
	case d.insertIndex < 0:
		return
	case d.insertIndex < len(d.slots):
		changed = state.reorderAtNeighbor(d.pressID, d.slots[d.insertIndex].id, false)
	case d.insertIndex == len(d.slots) && len(d.slots) > 0:
		changed = state.reorderAtNeighbor(d.pressID, d.slots[d.insertIndex-1].id, true)
	}
	if changed && o.OnChange != nil {
		o.OnChange()
	}
}
