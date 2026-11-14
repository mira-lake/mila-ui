package reorderlist

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	rowGap             float32 = 8
	rowMinHeight       float32 = 56
	gripSize           float32 = 40
	gripRadius         float32 = 5
	dragThreshold      float32 = 4
	edgeScrollZone     float32 = 44
	autoScrollInterval         = 14 * time.Millisecond
	keyboardLiftHold           = 180 * time.Millisecond
)

var (
	neighborSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: .03},
	}
	settleSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .02},
	}
	liftSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 150 * time.Millisecond, Bounce: 0},
	}
	ordinalSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 180 * time.Millisecond, Bounce: 0},
	}
)

type rowSlot struct {
	id         string
	x, y, w, h float32
}

type dragState struct {
	pressID        string
	startIDs       []string
	fromIndex      int
	toIndex        int
	rawDY          float32
	grabOffsetY    float32
	dragVisualY    float32
	lifted         bool
	canceled       bool
	slots          []rowSlot
	lastAutoScroll time.Time

	awaitCommitID    string
	awaitStartIDs    []string
	awaitCommitFrom  int
	awaitCommitTo    int
	awaitVisualY     float32
	awaitSlots       []rowSlot
	awaitKeyboard    bool
	settleID         string
	settleResidualY  float32
	settleSeeded     bool
	skipNeighborPose bool

	keyLiftID    string
	keyLiftUntil time.Time
}

func (d *dragState) resetActive() {
	d.pressID = ""
	d.startIDs = nil
	d.lifted = false
	d.canceled = false
	d.rawDY = 0
	d.slots = nil
	d.lastAutoScroll = time.Time{}
}

func (d *dragState) resetAll() {
	*d = dragState{}
}

func snapshotIDs(items []Item) []string {
	ids := make([]string, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	return ids
}

func equalIDs(ids []string, items []Item) bool {
	if len(ids) != len(items) {
		return false
	}
	for i := range items {
		if ids[i] != items[i].ID {
			return false
		}
	}
	return true
}

func validUniqueIDs(items []Item) bool {
	seen := make(map[string]struct{}, len(items))
	for _, it := range items {
		if it.ID == "" {
			return false
		}
		if _, dup := seen[it.ID]; dup {
			return false
		}
		seen[it.ID] = struct{}{}
	}
	return true
}

func itemIndexByID(items []Item, id string) int {
	for i := range items {
		if items[i].ID == id {
			return i
		}
	}
	return -1
}

func resolvePostCommitDrag(c *ui.Context, state *State, items []Item, reduced bool) {
	d := &state.drag
	d.skipNeighborPose = false
	if d.awaitCommitID == "" {
		return
	}
	committedID := d.awaitCommitID
	from := d.awaitCommitFrom
	visY := d.awaitVisualY
	slots := d.awaitSlots
	wasKeyboard := d.awaitKeyboard
	d.awaitCommitID = ""
	d.awaitSlots = nil
	d.awaitStartIDs = nil
	d.awaitKeyboard = false

	movedTo := itemIndexByID(items, committedID)
	if movedTo < 0 || len(slots) != len(items) {
		return
	}
	if movedTo != from {
		title := items[movedTo].Title
		if title == "" {
			title = i18n.Text(c, "reorderListUntitled", map[string]any{"position": movedTo + 1})
		}
		c.Announce(i18n.Text(c, "reorderListMoved", map[string]any{
			"title":    title,
			"position": movedTo + 1,
			"total":    len(items),
		}))
		if wasKeyboard {
			state.pendingFocusID = committedID
			state.revealID = committedID
			if !reduced {
				d.keyLiftID = committedID
				d.keyLiftUntil = c.Now().Add(keyboardLiftHold)
				landingY := slotLandingY(slots, from, movedTo)
				residual := slots[from].y - landingY
				if abs32(residual) > .5 {
					d.settleID = committedID
					d.settleResidualY = residual
					d.settleSeeded = false
				}
			}
			return
		}
		d.skipNeighborPose = true
		landingY := slotLandingY(slots, from, movedTo)
		residual := visY - landingY
		if !reduced && abs32(residual) > .5 {
			d.settleID = committedID
			d.settleResidualY = residual
			d.settleSeeded = false
		}
		return
	}

	// Host declined the reorder request; glide displaced rows and the released card home.
	if wasKeyboard {
		state.pendingFocusID = committedID
		return
	}
	residual := visY - slots[from].y
	if !reduced && abs32(residual) > .5 {
		d.settleID = committedID
		d.settleResidualY = residual
		d.settleSeeded = false
	}
}

func previewVisualOrder(d *dragState, count int) (active bool, from, to int) {
	if d.lifted && !d.canceled && d.fromIndex >= 0 && d.fromIndex < count && d.toIndex >= 0 && d.toIndex < count {
		return true, d.fromIndex, d.toIndex
	}
	if d.awaitCommitID != "" && !d.awaitKeyboard && d.awaitCommitFrom >= 0 && d.awaitCommitFrom < count && d.awaitCommitTo >= 0 && d.awaitCommitTo < count {
		return true, d.awaitCommitFrom, d.awaitCommitTo
	}
	return false, -1, -1
}

func previewOrdinal(index int, active bool, from, to int) int {
	if !active {
		return index + 1
	}
	if index == from {
		return to + 1
	}
	if to > from && index > from && index <= to {
		return index
	}
	if to < from && index >= to && index < from {
		return index + 2
	}
	return index + 1
}

func stepReorderDrag(
	c *ui.Context,
	state *State,
	root ui.Element,
	list ui.Element,
	rows []ui.Element,
	grips []ui.Element,
	items []Item,
	canReorder bool,
	boundedScroll bool,
	reduced bool,
	o Options,
) {
	d := &state.drag
	if !canReorder {
		if d.pressID != "" || d.lifted || d.awaitCommitID != "" || d.settleID != "" || d.keyLiftID != "" {
			d.resetAll()
		}
		return
	}

	prevLifted := d.lifted && !d.canceled
	prevTo := d.toIndex
	topPad := float32(0)
	if boundedScroll {
		topPad = 4
	}

	if d.pressID != "" {
		cur := itemIndexByID(items, d.pressID)
		if cur < 0 || items[cur].Disabled || !equalIDs(d.startIDs, items) {
			// Item vanished, became disabled, or host mutated list order/membership mid-gesture:
			// mark canceled while held so no stale or wrong-item Move can fire on release.
			if cur >= 0 && cur < len(grips) {
				_, _, stillDragging := grips[cur].Dragged()
				if stillDragging || grips[cur].Pressed() {
					d.canceled = true
					d.lifted = false
				} else {
					d.resetActive()
				}
			} else {
				d.resetActive()
			}
		} else {
			_, dy, dragging := grips[cur].Dragged()
			held := dragging || grips[cur].Pressed()
			sysCanceled := grips[cur].PressCanceled()
			if held && !sysCanceled {
				if !d.canceled && (list.Shortcut(0, ui.KeyEscape) || c.Shortcut(0, ui.KeyEscape)) {
					d.canceled = true
					if d.lifted && len(d.slots) == len(items) {
						residual := d.dragVisualY - d.slots[cur].y
						if !reduced && abs32(residual) > .5 {
							d.settleID = d.pressID
							d.settleResidualY = residual
							d.settleSeeded = false
						}
					}
					d.toIndex = cur
					d.lifted = false
				} else if !d.canceled && dragging {
					d.rawDY += dy
					// Refresh clean slot heights if copy reflowed while IDs stayed identical.
					if fresh := captureRowSlots(list, rows, items, topPad); len(fresh) == len(items) {
						d.slots = fresh
					}
					if !d.lifted && abs32(d.rawDY) >= dragThreshold && len(d.slots) == len(items) {
						_, ptrY, _ := list.PointerPosition()
						if d.grabOffsetY <= 0 {
							grab := (ptrY - d.rawDY) - d.slots[cur].y
							d.grabOffsetY = max(4, min(grab, d.slots[cur].h-4))
						}
						d.lifted = true
						d.fromIndex = cur
						d.settleID = ""
						d.keyLiftID = ""
					}
					if d.lifted && len(d.slots) == len(items) {
						if boundedScroll {
							autoScrollViewportOnDrag(c, &state.scroll, list, d)
						}
						_, ptrY, _ := list.PointerPosition()
						minY, maxBottom := rowSlotsSpan(d.slots)
						h := d.slots[cur].h
						d.dragVisualY = max(minY-6, min(ptrY-d.grabOffsetY, maxBottom-h+6))
						d.fromIndex = cur
						d.toIndex = nearestLandingSlotY(d.slots, cur, d.dragVisualY)
					}
				}
			} else {
				wasLifted := d.lifted && !d.canceled && !sysCanceled
				releasedID := d.pressID
				startSnap := slices.Clone(d.startIDs)
				from := cur
				to := d.toIndex
				visY := d.dragVisualY
				slotsCopy := slices.Clone(d.slots)
				d.resetActive()

				if wasLifted && len(slotsCopy) == len(items) && equalIDs(startSnap, items) {
					if to != from && to >= 0 && to < len(items) {
						d.awaitCommitID = releasedID
						d.awaitStartIDs = startSnap
						d.awaitCommitFrom = from
						d.awaitCommitTo = to
						d.awaitVisualY = visY
						d.awaitSlots = slotsCopy
						d.awaitKeyboard = false
						emitMove := Move{ID: releasedID, From: from, To: to}
						root.SetChanged().OnChange(func() {
							o.OnReorder(emitMove)
						})
					} else {
						residual := visY - slotsCopy[from].y
						if !reduced && abs32(residual) > .5 {
							d.settleID = releasedID
							d.settleResidualY = residual
							d.settleSeeded = false
						}
					}
				} else if sysCanceled && len(slotsCopy) == len(items) && from >= 0 && from < len(slotsCopy) {
					residual := visY - slotsCopy[from].y
					if !reduced && abs32(residual) > .5 {
						d.settleID = releasedID
						d.settleResidualY = residual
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
			_, dy, dragging := grips[i].Dragged()
			pressed := grips[i].Pressed()
			if !dragging && !pressed {
				continue
			}
			d.pressID = item.ID
			d.startIDs = snapshotIDs(items)
			d.fromIndex = i
			d.toIndex = i
			d.rawDY = dy
			d.lifted = false
			d.canceled = false
			d.slots = captureRowSlots(list, rows, items, topPad)
			if len(d.slots) == len(items) {
				_, ptrY, _ := list.PointerPosition()
				grab := (ptrY - dy) - d.slots[i].y
				d.grabOffsetY = max(4, min(grab, d.slots[i].h-4))
				if dragging && abs32(d.rawDY) >= dragThreshold {
					d.lifted = true
					d.settleID = ""
					d.keyLiftID = ""
					minY, maxBottom := rowSlotsSpan(d.slots)
					d.dragVisualY = max(minY-6, min(ptrY-d.grabOffsetY, maxBottom-d.slots[i].h+6))
					d.toIndex = nearestLandingSlotY(d.slots, i, d.dragVisualY)
				}
			}
			break
		}
	}

	nowLifted := d.lifted && !d.canceled
	if nowLifted != prevLifted || (nowLifted && d.toIndex != prevTo) {
		c.Invalidate()
	}

	var visualActive bool
	var activeIdx, targetIdx int
	var activeSlots []rowSlot
	if d.lifted && !d.canceled && len(d.slots) == len(items) {
		visualActive = true
		activeIdx = d.fromIndex
		targetIdx = d.toIndex
		activeSlots = d.slots
	} else if d.awaitCommitID != "" && !d.awaitKeyboard && len(d.awaitSlots) == len(items) {
		visualActive = true
		activeIdx = d.awaitCommitFrom
		targetIdx = d.awaitCommitTo
		activeSlots = d.awaitSlots
	}

	applyRowPoses(c, list, rows, grips, items, d, visualActive, activeIdx, targetIdx, activeSlots, reduced, o)
}

func applyRowPoses(
	c *ui.Context,
	list ui.Element,
	rows []ui.Element,
	grips []ui.Element,
	items []Item,
	d *dragState,
	visualActive bool,
	activeIdx, targetIdx int,
	slots []rowSlot,
	reduced bool,
	o Options,
) {
	t := c.Theme()
	accent := theme.EmphasisColor(c, o.Accent)

	if visualActive && activeIdx >= 0 && activeIdx < len(rows) && len(slots) == len(rows) {
		visY := d.dragVisualY
		if d.awaitCommitID != "" {
			visY = d.awaitVisualY
		}
		dragOffsetY := visY - slots[activeIdx].y
		rows[activeIdx].Translate(0, dragOffsetY).ZIndex(20).Cursor(ui.CursorGrabbing)
		grips[activeIdx].Cursor(ui.CursorGrabbing)
		if !reduced {
			rows[activeIdx].AnimatePose(ui.Pose{Scale: 1.016}, liftSpring)
		}
		styleLiftedRow(t, rows[activeIdx], grips[activeIdx], accent, true)

		step := slots[activeIdx].h + rowGap
		for i := range rows {
			if i == activeIdx {
				continue
			}
			shift := neighborShiftY(i, activeIdx, targetIdx, step)
			if reduced {
				if shift != 0 {
					rows[i].Translate(0, shift)
				}
			} else {
				rows[i].AnimatePose(ui.Pose{Y: shift}, neighborSpring)
			}
		}

		// Sculpted recessed landing cavity in the vacated target slot.
		landX := slots[activeIdx].x
		landY := slotLandingY(slots, activeIdx, targetIdx)
		landW := slots[activeIdx].w
		landH := slots[activeIdx].h
		fill := t.Text.Alpha(.045)
		rim := t.Border.Mix(accent, .28).Alpha(.7)
		barColor := accent.Alpha(.78)
		if t.Dark {
			fill = ui.RGBA(0, 0, 0, .28)
			rim = ui.RGBA(255, 255, 255, .09).Mix(accent, .26)
			barColor = accent.Alpha(.86)
		}
		list.Draw(func(p *ui.Painter, r ui.Rect) {
			if landW <= 12 || landH <= 12 {
				return
			}
			inset := float32(1)
			well := ui.Rect{
				X: r.X + landX + inset,
				Y: r.Y + landY + inset,
				W: landW - inset*2,
				H: landH - inset*2,
			}
			radius := max(float32(0), theme.RadiusPanel-inset)
			p.Fill(well, fill, radius)
			p.Stroke(well, rim, radius, 1)
			railH := min(float32(22), max(12, landH*.38))
			rail := ui.Rect{
				X: well.X + 3,
				Y: well.Y + (well.H-railH)/2,
				W: 2.5,
				H: railH,
			}
			p.Fill(rail, barColor, 1.25)
		})
		return
	}

	// Tactile press-lift while grip is held prior to crossing dragThreshold.
	pressIdx := -1
	if d.pressID != "" && !d.canceled && !d.lifted {
		pressIdx = itemIndexByID(items, d.pressID)
	}

	keyLiftIdx := -1
	if d.keyLiftID != "" {
		now := c.Now()
		if !reduced && now.Before(d.keyLiftUntil) {
			keyLiftIdx = itemIndexByID(items, d.keyLiftID)
			c.After(d.keyLiftUntil.Sub(now) + time.Millisecond)
		} else {
			d.keyLiftID = ""
			d.keyLiftUntil = time.Time{}
		}
	}

	if reduced {
		if pressIdx >= 0 && pressIdx < len(rows) {
			rows[pressIdx].ZIndex(10)
			grips[pressIdx].Cursor(ui.CursorGrabbing)
			styleLiftedRow(t, rows[pressIdx], grips[pressIdx], accent, false)
		}
		d.settleID = ""
		d.skipNeighborPose = false
		return
	}

	for i, item := range items {
		if i == pressIdx {
			rows[i].ZIndex(10).AnimatePose(ui.Pose{Scale: 1.012}, liftSpring)
			grips[i].Cursor(ui.CursorGrabbing)
			styleLiftedRow(t, rows[i], grips[i], accent, false)
			continue
		}
		if d.settleID != "" && item.ID == d.settleID {
			scale := float32(0)
			if i == keyLiftIdx {
				scale = 1.012
				styleLiftedRow(t, rows[i], grips[i], accent, false)
			}
			if !d.settleSeeded {
				pose := ui.Pose{Y: d.settleResidualY}
				if scale > 0 {
					pose.Scale = scale
				}
				rows[i].ZIndex(8).AnimatePose(pose, settleSpring)
				d.settleSeeded = true
				c.Invalidate()
			} else {
				pose := ui.Pose{}
				if scale > 0 {
					pose.Scale = scale
				}
				rows[i].AnimatePose(pose, settleSpring)
				d.settleID = ""
			}
			continue
		}
		if i == keyLiftIdx {
			rows[i].ZIndex(8).AnimatePose(ui.Pose{Scale: 1.012}, liftSpring)
			styleLiftedRow(t, rows[i], grips[i], accent, false)
			continue
		}
		if d.skipNeighborPose {
			continue
		}
		rows[i].AnimatePose(ui.Pose{}, neighborSpring)
	}
	d.skipNeighborPose = false
}

func styleLiftedRow(t *ui.Theme, row, grip ui.Element, accent ui.Color, fullLift bool) {
	border := t.Border.Mix(accent, .36)
	gripFill := gripActiveSurface(t)
	if fullLift {
		border = t.Border.Mix(accent, .52)
		shade := float32(.13)
		ambient := float32(.06)
		if t.Dark {
			shade = .42
			ambient = .24
		}
		row.Border(1, border).
			Shadow(0, 10, 24, -6, ui.RGBA(0, 0, 0, shade)).
			Shadow(0, 2, 6, -1, ui.RGBA(0, 0, 0, ambient))
	} else {
		shade := float32(.09)
		if t.Dark {
			shade = .3
		}
		row.Border(1, border).
			Shadow(0, 4, 12, -3, ui.RGBA(0, 0, 0, shade))
	}
	grip.Background(gripFill).TextColor(t.Text)
}

func captureRowSlots(list ui.Element, rows []ui.Element, items []Item, topPad float32) []rowSlot {
	lb := list.Bounds()
	if lb.W <= 0 || len(rows) != len(items) {
		return nil
	}
	out := make([]rowSlot, len(items))
	cursor := topPad
	for i, el := range rows {
		b := el.Bounds()
		if b.W <= 0 || b.H <= 0 {
			return nil
		}
		out[i] = rowSlot{
			id: items[i].ID,
			x:  b.X - lb.X,
			y:  cursor,
			w:  b.W,
			h:  b.H,
		}
		cursor += b.H + rowGap
	}
	return out
}

func rowSlotsSpan(slots []rowSlot) (minY, maxBottom float32) {
	if len(slots) == 0 {
		return 0, 0
	}
	minY = slots[0].y
	maxBottom = slots[0].y + slots[0].h
	for _, s := range slots[1:] {
		minY = min(minY, s.y)
		maxBottom = max(maxBottom, s.y+s.h)
	}
	return minY, maxBottom
}

func slotLandingY(slots []rowSlot, from, to int) float32 {
	if from < 0 || from >= len(slots) || to < 0 || to >= len(slots) {
		return 0
	}
	if to == from {
		return slots[from].y
	}
	if to > from {
		return slots[to].y + slots[to].h - slots[from].h
	}
	return slots[to].y
}

func nearestLandingSlotY(slots []rowSlot, from int, dragTop float32) int {
	best := from
	bestDist := abs32(dragTop - slotLandingY(slots, from, from))
	for cand := range slots {
		dist := abs32(dragTop - slotLandingY(slots, from, cand))
		if dist < bestDist {
			bestDist = dist
			best = cand
		}
	}
	return best
}

func neighborShiftY(i, from, to int, step float32) float32 {
	if to > from && i > from && i <= to {
		return -step
	}
	if to < from && i >= to && i < from {
		return step
	}
	return 0
}

func autoScrollViewportOnDrag(c *ui.Context, scroll *ui.ScrollState, list ui.Element, d *dragState) {
	vp := scroll.Bounds(c)
	lb := list.Bounds()
	if vp.H <= 0 || lb.H <= vp.H {
		return
	}
	maxScroll := lb.H - vp.H
	_, ptrY, _ := list.PointerPosition()
	winPtrY := lb.Y + ptrY
	zone := min(edgeScrollZone, vp.H*.26)
	if zone <= 0 {
		return
	}

	delta := float32(0)
	if winPtrY < vp.Y+zone {
		ratio := min(1, max(0, (vp.Y+zone-winPtrY)/zone))
		delta = -(3 + 10*ratio)
	} else if winPtrY > vp.Y+vp.H-zone {
		ratio := min(1, max(0, (winPtrY-(vp.Y+vp.H-zone))/zone))
		delta = 3 + 10*ratio
	}
	if delta == 0 {
		return
	}

	nextY := max(0, min(maxScroll, scroll.Y+delta))
	if abs32(nextY-scroll.Y) < .25 {
		return
	}

	now := c.Now()
	if d.lastAutoScroll.IsZero() || now.Sub(d.lastAutoScroll) >= autoScrollInterval {
		scroll.Y = nextY
		d.lastAutoScroll = now
	}
	c.After(16 * time.Millisecond)
}

func revealItemInScroll(c *ui.Context, scroll *ui.ScrollState, list ui.Element, rows []ui.Element, idx int, reduced bool) {
	if idx < 0 || idx >= len(rows) {
		return
	}
	vp := scroll.Bounds(c)
	lb := list.Bounds()
	if vp.H <= 0 || lb.H <= vp.H {
		return
	}
	rb := rows[idx].Bounds()
	if rb.H <= 0 {
		return
	}
	itemTop := rb.Y - lb.Y
	itemBottom := itemTop + rb.H
	pad := float32(6)
	nextY := scroll.Y
	if itemTop-pad < scroll.Y {
		nextY = max(0, itemTop-pad)
	} else if itemBottom+pad > scroll.Y+vp.H {
		nextY = min(lb.H-vp.H, itemBottom+pad-vp.H)
	}
	if abs32(nextY-scroll.Y) < .5 {
		return
	}
	if reduced {
		scroll.Y = nextY
	} else {
		scroll.ScrollTo(scroll.X, nextY, settleSpring)
	}
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
