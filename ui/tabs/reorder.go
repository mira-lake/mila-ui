package tabs

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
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
	elements []ui.Element,
	items []TabItem,
	selectedID string,
	o TabsOptions,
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
		if cur >= 0 {
			d.pressID = items[cur].ID
			d.toIndex = cur
			d.slots = captureTabSlots(list, elements, items, o.Variant, rtl)
		}
	}

	if cur >= 0 {
		el := elements[cur]
		dx, _, held := el.Dragged()
		sysCanceled := el.PressCanceled()
		if items[cur].Disabled || list.LayoutBounds().W <= 0 ||
			(len(d.slots) > 0 && !slices.EqualFunc(d.slots, items, func(slot tabSlot, item TabItem) bool {
				return slot.id == item.ID
			})) {
			d.cancelPress()
		}
		if held {
			if !d.canceled {
				if d.lifted && list.Shortcut(0, ui.KeyEscape) {
					d.settle(d.pressID, d.dragVisualX-d.slots[cur].x, reduced)
					d.cancelPress()
				} else {
					advanceTabDrag(c, &local.strip, list, viewport, elements, items, d, cur, dx, o.Variant, rtl)
				}
			}
		} else {
			_, _, ended := el.DragEnded()
			_, _, inside := viewport.PointerPosition()
			if d.lifted {
				id, to, visX, slots := d.pressID, d.toIndex, d.dragVisualX, d.slots
				if ended && inside && !sysCanceled && to != cur {
					d.awaitCommitID = id
					d.awaitCommitFrom = cur
					d.awaitCommitTo = to
					d.awaitVisualX = visX
					d.awaitSlots = slots
					list.SetChanged().OnChange(func() {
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
	applyTabPoses(c, list, elements, items, d, activeIdx, targetIdx, slots, rtl, reduced, o)
	return activeIdx, targetIdx
}

func advanceTabDrag(
	c *ui.Context, strip *ui.ScrollState, list, viewport ui.Element, elements []ui.Element,
	items []TabItem, d *tabDragState, from int, dx float32, variant TabsVariant, rtl bool,
) {
	d.rawDX += dx
	if !d.lifted {
		if abs32(d.rawDX) < tabDragThreshold {
			return
		}
		if len(d.slots) != len(items) {
			d.slots = captureTabSlots(list, elements, items, variant, rtl)
			if len(d.slots) != len(items) {
				return
			}
		}
		ptrX, _, _ := list.PointerPosition()
		d.grabOffsetX = max(0, min(ptrX-d.rawDX-d.slots[from].x, d.slots[from].w))
		d.lifted = true
		d.suppressID = d.pressID
		d.settleID = ""
	}
	autoScrollStripOnDrag(c, strip, viewport, d, rtl)
	ptrX, _, _ := list.PointerPosition()
	minX, maxRight := tabSlotsSpan(d.slots)
	d.dragVisualX = max(minX-6, min(ptrX-d.grabOffsetX, maxRight-d.slots[from].w+6))
	d.toIndex = nearestLandingSlot(d.slots, from, d.dragVisualX, rtl)
}

func applyTabPoses(
	c *ui.Context,
	list ui.Element,
	elements []ui.Element,
	items []TabItem,
	d *tabDragState,
	activeIdx, targetIdx int,
	slots []tabSlot,
	rtl, reduced bool,
	o TabsOptions,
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
		elements[activeIdx].Translate(dragOffsetX, liftY).ZIndex(10).Cursor(ui.CursorGrabbing)
		styleDraggedTab(c, elements[activeIdx], o)

		step := slots[activeIdx].w + theme.SpaceMicro
		for i := range elements {
			if i == activeIdx {
				continue
			}
			shift := neighborShiftX(i, activeIdx, targetIdx, step, rtl)
			if reduced {
				if shift != 0 {
					elements[i].Translate(shift, 0)
				}
			} else {
				elements[i].AnimatePose(ui.Pose{X: shift}, tabNeighborSpring)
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
		t := c.Theme()
		accent := theme.EmphasisColor(c, o.Accent)
		fill := t.Text.Alpha(.078)
		rim := t.Border.Mix(t.Text, .18).Alpha(.72)
		barColor := accent.Alpha(.78)
		if t.Dark {
			fill = ui.RGBA(0, 0, 0, .32)
			rim = ui.RGBA(255, 255, 255, .07)
			barColor = accent.Alpha(.86)
		}
		radius := t.Radius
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
			wellRadius := max(0, radius-1)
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
			p.Fill(railBar, barColor, 1)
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
				elements[i].ZIndex(5).AnimatePose(ui.Pose{X: d.settleResidualX}, tabSettleSpring)
				d.settleSeeded = true
				c.Invalidate()
			} else {
				elements[i].AnimatePose(ui.Pose{}, tabSettleSpring)
				d.settleID = ""
			}
			continue
		}
		if d.skipNeighborPose {
			continue
		}
		elements[i].AnimatePose(ui.Pose{}, tabNeighborSpring)
	}
	d.skipNeighborPose = false
}

func captureTabSlots(list ui.Element, elements []ui.Element, items []TabItem, variant TabsVariant, rtl bool) []tabSlot {
	lb := list.LayoutBounds()
	if lb.W <= 0 || len(elements) != len(items) {
		return nil
	}
	pad := float32(0)
	if variant == TabsDeck {
		pad = 3
	}
	out := make([]tabSlot, len(items))
	cursor := pad
	if rtl {
		cursor = lb.W - pad
	}
	for i, el := range elements {
		b := el.LayoutBounds()
		if b.W <= 0 {
			return nil
		}
		var slotX float32
		if rtl {
			cursor -= b.W
			slotX = cursor
			cursor -= theme.SpaceMicro
		} else {
			slotX = cursor
			cursor += b.W + theme.SpaceMicro
		}
		out[i] = tabSlot{
			id: items[i].ID,
			x:  slotX,
			y:  b.Y - lb.Y,
			w:  b.W,
			h:  b.H,
		}
	}
	return out
}

func tabSlotsSpan(slots []tabSlot) (minX, maxRight float32) {
	if len(slots) == 0 {
		return 0, 0
	}
	minX = slots[0].x
	maxRight = slots[0].x + slots[0].w
	for _, s := range slots[1:] {
		minX = min(minX, s.x)
		maxRight = max(maxRight, s.x+s.w)
	}
	return minX, maxRight
}

func slotLandingX(slots []tabSlot, from, to int, rtl bool) float32 {
	if from < 0 || from >= len(slots) || to < 0 || to >= len(slots) {
		return 0
	}
	if to == from {
		return slots[from].x
	}
	if to > from {
		if rtl {
			return slots[to].x
		}
		return slots[to].x + slots[to].w - slots[from].w
	}
	if rtl {
		return slots[to].x + slots[to].w - slots[from].w
	}
	return slots[to].x
}

func nearestLandingSlot(slots []tabSlot, from int, dragLeft float32, rtl bool) int {
	best := from
	bestDist := abs32(dragLeft - slotLandingX(slots, from, from, rtl))
	for cand := range slots {
		dist := abs32(dragLeft - slotLandingX(slots, from, cand, rtl))
		if dist < bestDist {
			bestDist = dist
			best = cand
		}
	}
	return best
}

func neighborShiftX(i, from, to int, step float32, rtl bool) float32 {
	if to > from && i > from && i <= to {
		if rtl {
			return step
		}
		return -step
	}
	if to < from && i >= to && i < from {
		if rtl {
			return -step
		}
		return step
	}
	return 0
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
