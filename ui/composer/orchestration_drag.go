package composer

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
)

const orchDragThreshold float32 = 5

type orchSlotRect struct {
	id   string
	x, w float32
}

type orchDragState struct {
	pressID      string
	rawDX        float32
	grabOffsetX  float32
	lifted       bool
	slots        []orchSlotRect
	mergeTarget  string
	mergeAllowed bool
	insertIndex  int
}

func (d *orchDragState) resetActive() {
	*d = orchDragState{insertIndex: -1}
}

func (d *orchDragState) resetAll() {
	d.resetActive()
}

// A pill keeps its press handler while the keyed track follows the currently mounted owner.
type orchPressRoute struct {
	drag *orchDragState
}

func (r *orchPressRoute) bind(pill ui.Element, id string) {
	handle := ui.Local(pill, "orchestration-press", func() func(ui.InputEvent) {
		return func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
				*r.drag = orchDragState{pressID: id, insertIndex: -1}
			}
		}
	})
	pill.ObserveInput(*handle)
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

// stepOrchDrag admits a native capture only on a new press on an eligible pill.
// Dragged alone can stay true across window hides, rebinding and read-only builds.
func stepOrchDrag(c *ui.Context, state *State, o Options, track ui.Element, pills []ui.Element, blocks []composercore.TurnBlock, reduced bool) {
	d := &state.orchDrag
	if !track.Valid() {
		d.resetActive()
		return
	}
	route := ui.Local(track, "orchestration-press-route", func() orchPressRoute { return orchPressRoute{} })
	route.drag = d
	if o.Disabled || o.ReadOnly || len(pills) < 2 || track.IsDisabled() || !track.InView() {
		d.resetActive()
		return
	}
	source := -1
	var dx float32
	var held bool
	for i, pill := range pills {
		if !orchAccess(state, blocks[i]).canReorder() {
			continue
		}
		// Qualify the original hit and the block in the current build.
		route.bind(pill, blocks[i].ID)
		delta, _, down := pill.Dragged()
		if d.pressID != "" && blocks[i].ID == d.pressID {
			source, dx, held = i, delta, down
		}
	}
	if source < 0 {
		d.resetActive()
		return
	}

	pill := pills[source]
	if !held {
		_, _, ended := pill.DragEnded()
		drop := *d
		d.resetActive()
		if ended && drop.lifted && !pill.PressCanceled() {
			drop.commit(state, o.Orchestration)
		}
		return
	}
	if d.lifted && track.Shortcut(0, ui.KeyEscape) {
		d.resetActive()
		return
	}

	d.rawDX += dx
	if !d.lifted && math.Abs(float64(d.rawDX)) < float64(orchDragThreshold) {
		return
	}
	if !orchSlotsMatch(d.slots, blocks) {
		d.slots = captureOrchSlots(track, pills, blocks)
		if d.slots == nil {
			d.clearTarget()
			return
		}
	}
	ptrX, _, _ := track.PointerPosition()
	slot := d.slots[source]
	if !d.lifted {
		d.grabOffsetX = max(0, min(ptrX-d.rawDX-slot.x, slot.w))
		d.lifted = true
		state.orchMoreOpen = false
	}
	d.updateTarget(state, ptrX, c.Direction() == ui.RightToLeft)
	shift := ptrX - d.grabOffsetX - slot.x
	if reduced {
		pill.Translate(shift, 0)
	} else {
		pill.AnimatePose(ui.Pose{X: shift, Scale: 1.03}, ui.Animation{Duration: 40 * time.Millisecond})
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
			d.mergeAllowed, _ = state.orchestration.CanMerge(d.pressID, slot.id)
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

// commit resolves the captured neighbor against the live queue, including hidden blocks.
func (d *orchDragState) commit(state *State, o OrchestrationOptions) {
	var changed bool
	switch {
	case d.mergeTarget != "":
		if ok, reason := state.orchestration.CanMerge(d.pressID, d.mergeTarget); !ok {
			if o.OnReject != nil {
				o.OnReject(reason)
			}
			return
		}
		changed = state.MergeBlocks(d.pressID, d.mergeTarget)
	case d.insertIndex < 0:
		return
	case d.insertIndex < len(d.slots):
		if before := state.orchestration.IndexOf(d.slots[d.insertIndex].id); before >= 0 {
			changed = state.ReorderBlock(d.pressID, before)
		}
	case d.insertIndex == len(d.slots) && len(d.slots) > 0:
		if after := state.orchestration.IndexOf(d.slots[d.insertIndex-1].id); after >= 0 {
			changed = state.ReorderBlock(d.pressID, after+1)
		}
	}
	if changed && o.OnChange != nil {
		o.OnChange()
	}
}
