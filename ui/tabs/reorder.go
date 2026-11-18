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
	tabAutoScrollStep float32 = 12 * float32(time.Millisecond)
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
	fromIndex      int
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
	d.rawDX = 0
	d.slots = nil
}

func (d *tabDragState) resetAll() {
	*d = tabDragState{}
}

func resolvePostCommitDrag(d *tabDragState, items []TabItem, rtl, reduced bool) {
	d.skipNeighborPose = false
	if d.awaitCommitID == "" {
		return
	}
	committedID := d.awaitCommitID
	from := d.awaitCommitFrom
	visX := d.awaitVisualX
	slots := d.awaitSlots
	d.awaitCommitID = ""
	d.awaitSlots = nil

	movedTo := tabIndexByID(items, committedID)
	if movedTo < 0 || len(slots) != len(items) {
		return
	}
	if movedTo != from {
		d.skipNeighborPose = true
		landingX := slotLandingX(slots, from, movedTo, rtl)
		residual := visX - landingX
		if !reduced && abs32(residual) > .5 {
			d.settleID = committedID
			d.settleResidualX = residual
			d.settleSeeded = false
		}
		return
	}
	// Host declined the reorder request; glide both neighbors and the released tab home.
	residual := visX - slots[from].x
	if !reduced && abs32(residual) > .5 {
		d.settleID = committedID
		d.settleResidualX = residual
		d.settleSeeded = false
	}
}

func stepTabDrag(
	c *ui.Context,
	local *tabsLocal,
	list ui.Element,
	elements []ui.Element,
	items []TabItem,
	selectedID string,
	o TabsOptions,
) (visualActive bool, activeIdx, targetIdx int, activeSlots []tabSlot) {
	d := &local.drag
	canReorder := o.OnReorder != nil && !o.Disabled && len(items) > 1
	if !canReorder {
		if d.pressID != "" || d.lifted || d.awaitCommitID != "" || d.settleID != "" {
			d.resetAll()
		}
		return false, -1, -1, nil
	}

	rtl := c.Direction() == ui.RightToLeft
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion

	if d.pressID != "" {
		cur := tabIndexByID(items, d.pressID)
		if cur < 0 || items[cur].Disabled {
			d.suppressID = d.pressID
			d.resetActive()
		} else {
			dx, _, dragging := elements[cur].Dragged()
			sysCanceled := elements[cur].PressCanceled()
			if len(d.slots) > 0 && !slices.EqualFunc(d.slots, items, func(slot tabSlot, item TabItem) bool {
				return slot.id == item.ID
			}) {
				// The host changed the order or membership under the pointer.
				// Stay canceled until release so this press cannot start a new drag.
				d.canceled = true
				d.lifted = false
				d.slots = nil
				d.suppressID = d.pressID
			}
			if dragging {
				if d.lifted && !d.canceled && list.Shortcut(0, ui.KeyEscape) {
					d.canceled = true
					d.toIndex = cur
					if len(d.slots) == len(items) {
						residual := d.dragVisualX - d.slots[cur].x
						if !reduced && abs32(residual) > .5 {
							d.settleID = d.pressID
							d.settleResidualX = residual
							d.settleSeeded = false
						}
					}
					d.lifted = false
					d.suppressID = d.pressID
				} else if !d.canceled {
					d.rawDX += dx
					if !d.lifted && abs32(d.rawDX) >= tabDragThreshold {
						if len(d.slots) != len(items) {
							d.slots = captureTabSlots(list, elements, items, o.Variant, rtl)
						}
						if len(d.slots) == len(items) {
							ptrX, _, _ := list.PointerPosition()
							grab := (ptrX - d.rawDX) - d.slots[cur].x
							d.grabOffsetX = max(0, min(grab, d.slots[cur].w))
							d.lifted = true
							d.fromIndex = cur
							d.suppressID = d.pressID
							d.settleID = ""
						}
					}
					if d.lifted && len(d.slots) == len(items) {
						autoScrollStripOnDrag(c, &local.strip, list, d, rtl)
						ptrX, _, _ := list.PointerPosition()
						minX, maxRight := tabSlotsSpan(d.slots)
						w := d.slots[cur].w
						d.dragVisualX = max(minX-6, min(ptrX-d.grabOffsetX, maxRight-w+6))
						d.fromIndex = cur
						d.toIndex = nearestLandingSlot(d.slots, cur, d.dragVisualX, rtl)
					}
				}
			} else {
				wasLifted := d.lifted && !d.canceled && !sysCanceled
				releasedID := d.pressID
				from := cur
				to := d.toIndex
				visX := d.dragVisualX
				slots := d.slots
				if d.lifted || d.canceled || sysCanceled {
					d.suppressID = releasedID
				}
				d.resetActive()

				if wasLifted && len(slots) == len(items) {
					if to != from && to >= 0 && to < len(items) {
						d.awaitCommitID = releasedID
						d.awaitCommitFrom = from
						d.awaitCommitTo = to
						d.awaitVisualX = visX
						d.awaitSlots = slots
						list.SetChanged().OnChange(func() {
							local.suppressRevealOnce = releasedID != selectedID
							o.OnReorder(releasedID, to)
						})
					} else {
						residual := visX - slots[from].x
						if !reduced && abs32(residual) > .5 {
							d.settleID = releasedID
							d.settleResidualX = residual
							d.settleSeeded = false
						}
					}
				} else if sysCanceled && len(slots) == len(items) {
					residual := visX - slots[from].x
					if !reduced && abs32(residual) > .5 {
						d.settleID = releasedID
						d.settleResidualX = residual
						d.settleSeeded = false
					}
				}
			}
		}
	} else if d.awaitCommitID == "" {
		for i, item := range items {
			if item.Disabled {
				continue
			}
			dx, _, dragging := elements[i].Dragged()
			if !dragging {
				continue
			}
			d.pressID = item.ID
			d.fromIndex = i
			d.toIndex = i
			d.rawDX = dx
			d.lifted = false
			d.canceled = false
			d.slots = captureTabSlots(list, elements, items, o.Variant, rtl)
			if abs32(d.rawDX) >= tabDragThreshold && len(d.slots) == len(items) {
				ptrX, _, _ := list.PointerPosition()
				grab := (ptrX - d.rawDX) - d.slots[i].x
				d.grabOffsetX = max(0, min(grab, d.slots[i].w))
				d.lifted = true
				d.suppressID = item.ID
				d.settleID = ""
				minX, maxRight := tabSlotsSpan(d.slots)
				d.dragVisualX = max(minX-6, min(ptrX-d.grabOffsetX, maxRight-d.slots[i].w+6))
				d.toIndex = nearestLandingSlot(d.slots, i, d.dragVisualX, rtl)
			}
			break
		}
	}

	if d.lifted && len(d.slots) == len(items) {
		visualActive = true
		activeIdx = d.fromIndex
		targetIdx = d.toIndex
		activeSlots = d.slots
	} else if d.awaitCommitID != "" && len(d.awaitSlots) == len(items) {
		visualActive = true
		activeIdx = d.awaitCommitFrom
		targetIdx = d.awaitCommitTo
		activeSlots = d.awaitSlots
	}

	applyTabPoses(c, list, elements, items, d, visualActive, activeIdx, targetIdx, activeSlots, rtl, reduced, o)
	return visualActive, activeIdx, targetIdx, activeSlots
}

func applyTabPoses(
	c *ui.Context,
	list ui.Element,
	elements []ui.Element,
	items []TabItem,
	d *tabDragState,
	visualActive bool,
	activeIdx, targetIdx int,
	slots []tabSlot,
	rtl, reduced bool,
	o TabsOptions,
) {
	if visualActive && activeIdx >= 0 && activeIdx < len(elements) && len(slots) == len(elements) {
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
	lb := list.Bounds()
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
		b := el.Bounds()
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

func autoScrollStripOnDrag(c *ui.Context, strip *ui.ScrollState, list ui.Element, d *tabDragState, rtl bool) {
	vp := strip.Bounds(c)
	lb := list.Bounds()
	if vp.W <= 0 || lb.W <= vp.W {
		return
	}
	maxScroll := lb.W - vp.W
	ptrX, _, _ := list.PointerPosition()
	winPtrX := lb.X + ptrX
	zone := min(tabEdgeScrollZone, vp.W*.24)
	if zone <= 0 {
		return
	}

	physDelta := float32(0)
	if winPtrX < vp.X+zone {
		ratio := min(1, max(0, (vp.X+zone-winPtrX)/zone))
		physDelta = -(2.5 + 9.5*ratio)
	} else if winPtrX > vp.X+vp.W-zone {
		ratio := min(1, max(0, (winPtrX-(vp.X+vp.W-zone))/zone))
		physDelta = 2.5 + 9.5*ratio
	}
	if physDelta == 0 {
		return
	}

	scrollDelta := physDelta
	if rtl {
		scrollDelta = -scrollDelta
	}
	nextX := max(0, min(maxScroll, strip.X+scrollDelta))
	if abs32(nextX-strip.X) < .25 {
		return
	}

	now := c.Now()
	if d.lastAutoScroll.IsZero() || now.Sub(d.lastAutoScroll) >= time.Duration(tabAutoScrollStep) {
		strip.X = nextX
		d.lastAutoScroll = now
	}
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
