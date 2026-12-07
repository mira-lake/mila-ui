package tabs

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/draggeom"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	tabDragThreshold  float32 = 5
	tabEdgeScrollZone float32 = 36
	tabAutoScrollStep         = 12 * time.Millisecond
)

var (
	tabNeighborSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 210 * time.Millisecond, Bounce: .03},
	}
	tabSettleSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .02},
	}
)

type tabSlot struct {
	id         string
	x, y, w, h float32
}

type tabDragState struct {
	pressID        string
	toIndex        int
	rawDX          float32
	grabOffsetX    float32
	dragVisualX    float32
	lifted         bool
	canceled       bool
	suppressID     string
	slots          []tabSlot
	lastAutoScroll time.Time
	observeInput   func(ui.InputEvent)
	releasePoint   ui.Point
	releasedInside bool

	awaitCommitID    string
	awaitCommitFrom  int
	awaitCommitTo    int
	awaitVisualX     float32
	awaitSlots       []tabSlot
	settleID         string
	settleResidualX  float32
	settleSeeded     bool
	skipNeighborPose bool
}

func (d *tabDragState) resetActive() {
	d.pressID = ""
	d.lifted = false
	d.canceled = false
	d.toIndex = 0
	d.rawDX = 0
	d.grabOffsetX = 0
	d.dragVisualX = 0
	d.slots = nil
	d.lastAutoScroll = time.Time{}
	d.releasedInside = false
}

func (d *tabDragState) resetAll() {
	*d = tabDragState{}
}

func (d *tabDragState) settle(id string, residual float32, reduced bool) {
	if !reduced && abs32(residual) > .5 {
		d.settleID = id
		d.settleResidualX = residual
		d.settleSeeded = false
	}
}

func (d *tabDragState) cancelPress() {
	d.canceled = true
	d.lifted = false
	d.slots = nil
	d.suppressID = d.pressID
}

// The viewport receives the release only when it is hit. A later hover can
// already be elsewhere by the time DragEnded is delivered to the source tab.
func (d *tabDragState) observeRelease(ev ui.InputEvent) {
	if ev.Button != 0 {
		return
	}
	switch ev.Kind {
	case ui.InputPointerDown:
		d.releasedInside = false
	case ui.InputPointerUp:
		d.releasedInside = !ev.Canceled
		d.releasePoint = ui.Point{X: ev.X, Y: ev.Y}
	}
}

func (d *tabDragState) pointerX(list, viewport ui.Element) (float32, bool) {
	if d.releasedInside {
		wx, wy := viewport.LocalToWindow(d.releasePoint.X, d.releasePoint.Y)
		x, _, ok := list.WindowToLocal(wx, wy)
		return x, ok
	}
	x, _, _ := list.PointerPosition()
	return x, false
}

func resolvePostCommitDrag(d *tabDragState, items []TabItem, rtl, reduced bool) {
	d.skipNeighborPose = false
	if d.awaitCommitID == "" {
		return
	}
	id, from, visualX, slots := d.awaitCommitID, d.awaitCommitFrom, d.awaitVisualX, d.awaitSlots
	d.awaitCommitID = ""
	d.awaitSlots = nil
	if to := tabIndexByID(items, id); to >= 0 && len(slots) == len(items) {
		d.skipNeighborPose = to != from
		d.settle(id, visualX-slotLandingX(slots, from, to, rtl), reduced)
	}
}

func stepTabDrag(
	c *ui.Context,
	local *tabsLocal,
	list, viewport ui.Element,
	elements, shells []ui.Element,
	items []TabItem,
	selectedID string,
	o Options,
	canReorder, rtl, reduced bool,
) (activeIdx, targetIdx int) {
	d := &local.drag
	if !canReorder {
		// A pointer can stay down across hide/disable and then resume sending
		// moves. Keep the original press canceled until that press is gone.
		if d.pressID != "" {
			if idx := tabIndexByID(items, d.pressID); idx >= 0 {
				if _, _, held := elements[idx].Dragged(); held {
					d.cancelPress()
					return -1, -1
				}
			}
		}
		d.resetAll()
		return -1, -1
	}

	if d.observeInput == nil {
		d.observeInput = d.observeRelease
	}
	viewport.ObserveInput(d.observeInput)
	cur := -1
	if d.pressID != "" {
		cur = tabIndexByID(items, d.pressID)
		if cur < 0 {
			d.resetActive()
		}
	} else if d.awaitCommitID == "" {
		for i, item := range items {
			if item.Disabled {
				continue
			}
			// Poll every enabled tab so it can receive the next native press.
			if _, _, held := elements[i].Dragged(); held && cur < 0 {
				cur = i
			}
		}
	}

	if cur >= 0 {
		el := elements[cur]
		dx, _, held := el.Dragged()
		sysCanceled := el.PressCanceled()
		ptrX, releasedInside := d.pointerX(list, viewport)
		if d.pressID == "" {
			d.pressID = items[cur].ID
			d.toIndex = cur
			d.slots = make([]tabSlot, len(items))
			for i, item := range items {
				d.slots[i].id = item.ID
			}
			box := shells[cur].LayoutBounds()
			start := box.X - list.LayoutBounds().X
			d.grabOffsetX = max(0, min(ptrX-dx-start, box.W))
		}
		d.trackPress(list, shells, items, cur, dx, held)
		if held {
			if d.lifted {
				if list.Shortcut(0, ui.KeyEscape) {
					d.settle(d.pressID, d.dragVisualX-d.slots[cur].x, reduced)
					d.cancelPress()
				} else {
					autoScrollStripOnDrag(c, &local.strip, viewport, d, rtl)
					d.updatePosition(ptrX, cur, rtl)
				}
			}
		} else {
			_, _, ended := el.DragEnded()
			if d.lifted {
				drop := ended && releasedInside && !sysCanceled
				if drop {
					d.updatePosition(ptrX, cur, rtl)
				}
				id, to, visX, slots := d.pressID, d.toIndex, d.dragVisualX, d.slots
				if drop && to != cur {
					d.awaitCommitID = id
					d.awaitCommitFrom = cur
					d.awaitCommitTo = to
					d.awaitVisualX = visX
					d.awaitSlots = slots
					list.SetChanged().OnChange(func() {
						if !validTabDrag(slots, items, cur) {
							d.awaitCommitID = ""
							d.awaitSlots = nil
							local.suppressRevealOnce = false
							return
						}
						local.suppressRevealOnce = id != selectedID
						o.OnReorder(id, to)
					})
				} else {
					d.settle(id, visX-slots[cur].x, reduced)
				}
			}
			d.resetActive()
		}
	}

	activeIdx, targetIdx = -1, -1
	var slots []tabSlot
	if d.lifted {
		activeIdx, targetIdx, slots = cur, d.toIndex, d.slots
	} else if d.awaitCommitID != "" {
		activeIdx, targetIdx, slots = d.awaitCommitFrom, d.awaitCommitTo, d.awaitSlots
	}
	applyTabPoses(c, list, elements, shells, items, d, activeIdx, targetIdx, slots, rtl, reduced, o)
	return activeIdx, targetIdx
}

func validTabDrag(slots []tabSlot, items []TabItem, from int) bool {
	return !items[from].Disabled && slices.EqualFunc(slots, items, func(slot tabSlot, item TabItem) bool {
		return slot.id == item.ID
	})
}

func (d *tabDragState) trackPress(list ui.Element, elements []ui.Element, items []TabItem, from int, dx float32, held bool) {
	if d.canceled {
		return
	}
	lb := list.LayoutBounds()
	if lb.W <= 0 || !validTabDrag(d.slots, items, from) {
		d.cancelPress()
		return
	}
	d.rawDX += dx
	if !d.lifted && (!held || abs32(d.rawDX) < tabDragThreshold) {
		return
	}
	// LayoutBounds excludes drag and spring translations. Keep the original
	// IDs and grab point while updating the list-relative slots in place.
	for i, el := range elements {
		b := el.LayoutBounds()
		if b.W <= 0 {
			if d.lifted {
				d.cancelPress()
			}
			return
		}
		slot := &d.slots[i]
		slot.x, slot.y = b.X-lb.X, b.Y-lb.Y
		slot.w, slot.h = b.W, b.H
	}
	if !d.lifted {
		d.lifted = true
		d.suppressID = d.pressID
		d.settleID = ""
	}
}

func (d *tabDragState) updatePosition(ptrX float32, from int, rtl bool) {
	left, right := d.slots[0], d.slots[len(d.slots)-1]
	if rtl {
		left, right = right, left
	}
	w := d.slots[from].w
	x := ptrX - min(d.grabOffsetX, w)
	d.dragVisualX = max(left.x-6, min(x, right.x+right.w-w+6))
	d.toIndex, _ = draggeom.Nearest(d.slots, from, d.dragVisualX, rtl, tabAxis)
}

func applyTabPoses(
	c *ui.Context,
	list ui.Element,
	elements, shells []ui.Element,
	items []TabItem,
	d *tabDragState,
	activeIdx, targetIdx int,
	slots []tabSlot,
	rtl, reduced bool,
	o Options,
) {
	if activeIdx >= 0 {
		visX := d.dragVisualX
		if d.awaitCommitID != "" {
			visX = d.awaitVisualX
		}
		dragOffsetX := visX - slots[activeIdx].x
		liftY := float32(0)
		if o.Variant == TabsDeck {
			liftY = -1.5
		}
		shells[activeIdx].Translate(dragOffsetX, liftY).ZIndex(10)
		elements[activeIdx].Cursor(ui.CursorGrabbing)
		tok := theme.TokensOf(c)
		mark := tabMark(tok, o.Accent)
		styleDraggedTab(c, elements[activeIdx], o, tok, mark)

		step := slots[activeIdx].w + theme.SpaceMicro
		for i := range shells {
			if i == activeIdx {
				continue
			}
			shift := neighborShiftX(i, activeIdx, targetIdx, step, rtl)
			if reduced {
				if shift != 0 {
					shells[i].Translate(shift, 0)
				}
			} else {
				shells[i].AnimatePose(ui.Pose{X: shift}, tabNeighborSpring)
			}
		}

		// Paint a sculpted recessed cavity plus a floor-gutter magnetic landing bar
		// so the target slot reads clearly both mid-cross and immediately before drop,
		// without a perimeter dashed stroke colliding parallel to the card's border.
		landX := slotLandingX(slots, activeIdx, targetIdx, rtl)
		landY := slots[activeIdx].y
		landW := slots[activeIdx].w
		landH := slots[activeIdx].h
		isDeck := o.Variant == TabsDeck
		fill, rim := tok.Surface.Inset, tok.Border.Subtle
		radius := tok.Radius.Control
		list.Draw(func(p *ui.Painter, r ui.Rect) {
			if landW <= 8 || landH <= 8 {
				return
			}
			inset := float32(1.5)
			well := ui.Rect{
				X: r.X + landX + inset,
				Y: r.Y + landY + inset,
				W: landW - inset*2,
				H: landH - inset*2,
			}
			wellRadius := theme.NestedRadius(radius, 1)
			p.Fill(well, fill, wellRadius)
			p.Stroke(well, rim, wellRadius, 1)
			barInset := min(float32(10), max(4, landW*.1))
			barY := r.Y + landY + landH - 2
			if isDeck {
				barY = r.Y + landY + landH + .5
			}
			railBar := ui.Rect{
				X: r.X + landX + barInset,
				Y: barY,
				W: max(8, landW-barInset*2),
				H: 2,
			}
			p.Fill(railBar, mark, 1)
		})
		return
	}

	if reduced {
		d.settleID = ""
		d.skipNeighborPose = false
		return
	}

	for i, item := range items {
		if d.settleID != "" && item.ID == d.settleID {
			if !d.settleSeeded {
				shells[i].ZIndex(5).AnimatePose(ui.Pose{X: d.settleResidualX}, tabSettleSpring)
				d.settleSeeded = true
				c.Invalidate()
			} else {
				shells[i].AnimatePose(ui.Pose{}, tabSettleSpring)
				d.settleID = ""
			}
			continue
		}
		if d.skipNeighborPose {
			continue
		}
		shells[i].AnimatePose(ui.Pose{}, tabNeighborSpring)
	}
	d.skipNeighborPose = false
}

func tabAxis(slot tabSlot) (start, extent float32) {
	return slot.x, slot.w
}

func slotLandingX(slots []tabSlot, from, to int, rtl bool) float32 {
	return draggeom.Landing(slots, from, to, rtl, tabAxis)
}

func neighborShiftX(i, from, to int, step float32, rtl bool) float32 {
	if rtl {
		step = -step
	}
	return draggeom.NeighborShift(i, from, to, step)
}

func autoScrollStripOnDrag(c *ui.Context, strip *ui.ScrollState, viewport ui.Element, d *tabDragState, rtl bool) {
	if strip.MaxX <= 0 {
		return
	}
	ptrX, _, inside := viewport.PointerPosition()
	if !inside {
		return
	}
	width := viewport.LayoutBounds().W
	zone := min(tabEdgeScrollZone, width*.24)
	if zone <= 0 {
		return
	}
	delta := float32(0)
	switch {
	case ptrX < zone:
		delta = -(2.5 + 9.5*(zone-ptrX)/zone)
	case ptrX > width-zone:
		delta = 2.5 + 9.5*(ptrX-width+zone)/zone
	default:
		return
	}
	if rtl {
		delta = -delta
	}
	next := max(0, min(strip.MaxX, strip.X+delta))
	if next == strip.X {
		return
	}

	now := c.Now()
	if d.lastAutoScroll.IsZero() || now.Sub(d.lastAutoScroll) >= tabAutoScrollStep {
		strip.X = next
		d.lastAutoScroll = now
	}
	// Read the new pointer-to-list position after the scroll commits, even
	// for the final step to an edge. A stationary bound schedules nothing.
	c.After(16 * time.Millisecond)
}

func tabIndexByID(items []TabItem, id string) int {
	for i := range items {
		if items[i].ID == id {
			return i
		}
	}
	return -1
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
