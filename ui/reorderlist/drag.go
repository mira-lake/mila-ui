package reorderlist

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	trayPad            float32 = 6
	trayRadius         float32 = theme.RadiusPanel + 4
	rowGap             float32 = 8
	rowMinHeight       float32 = 56
	gripSize           float32 = 40
	narrowGripSize     float32 = 36
	gripRadius         float32 = 7
	dragThreshold      float32 = 4
	edgeScrollZone     float32 = 44
	autoScrollMinSpeed float32 = 90
	autoScrollMaxSpeed float32 = 420
	autoScrollInitDT           = 16 * time.Millisecond
	autoScrollMinDT            = 4 * time.Millisecond
	autoScrollMaxDT            = 40 * time.Millisecond
	dropGlowHold               = 150 * time.Millisecond
)

var (
	neighborSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: .03},
	}
	settleSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 195 * time.Millisecond, Bounce: .02},
	}
	declineSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 250 * time.Millisecond, Bounce: .14},
	}
	ordinalSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 180 * time.Millisecond, Bounce: 0},
	}
)

type rowSlot struct {
	id         string
	x, y, w, h float32
}

type settlePose struct {
	residual  float32
	primary   bool
	declined  bool
	needBreak bool
	seeded    bool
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
	awaitCommitFrom  int
	awaitCommitTo    int
	awaitVisualY     float32
	awaitSlots       []rowSlot
	awaitVisualYs    map[string]float32
	awaitKeyboard    bool
	settles          map[string]settlePose
	settleDeclined   bool
	skipNeighborPose bool

	dropGlowID    string
	dropGlowUntil time.Time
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

func (d *dragState) setSettle(id string, sp settlePose) {
	if id == "" {
		return
	}
	if d.settles == nil {
		d.settles = make(map[string]settlePose, 4)
	}
	d.settles[id] = sp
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

func resolvePostCommitDrag(c *ui.Context, state *State, items []Item, reduced bool, config listConfig) {
	d := &state.drag
	d.skipNeighborPose = false
	if d.awaitCommitID == "" {
		return
	}
	committedID := d.awaitCommitID
	from := d.awaitCommitFrom
	visY := d.awaitVisualY
	slots := d.awaitSlots
	oldVisualYs := d.awaitVisualYs
	wasKeyboard := d.awaitKeyboard
	d.awaitCommitID = ""
	d.awaitSlots = nil
	d.awaitVisualYs = nil
	d.awaitKeyboard = false

	movedTo := itemIndexByID(items, committedID)
	if movedTo < 0 || len(slots) != len(items) {
		return
	}
	if movedTo != from {
		position, total := movedTo+1, len(items)
		if config.position != nil {
			position, total = config.position(movedTo)
		}
		title := items[movedTo].Title
		if title == "" {
			title = i18n.Text(c, "reorderListUntitled", map[string]any{"position": position})
		}
		c.Announce(i18n.Text(c, "reorderListMoved", map[string]any{
			"title":    title,
			"position": position,
			"total":    total,
		}))
		d.settleDeclined = false
		clear(d.settles)
		if !reduced {
			d.dropGlowID = committedID
			d.dropGlowUntil = c.Now().Add(dropGlowHold)
		}
		heightByID := make(map[string]float32, len(slots))
		origYByID := make(map[string]float32, len(slots))
		for _, s := range slots {
			heightByID[s.id] = s.h
			origYByID[s.id] = s.y
		}
		newYByID := make(map[string]float32, len(items))
		cursor := trayPad
		for _, it := range items {
			h := heightByID[it.ID]
			if h <= 0 {
				h = rowMinHeight
			}
			newYByID[it.ID] = cursor
			cursor += h + rowGap
		}
		if wasKeyboard {
			state.pendingFocusID = committedID
			state.revealID = committedID
			if !reduced {
				d.skipNeighborPose = true
				for _, it := range items {
					oldY := origYByID[it.ID]
					if oldVis, ok := oldVisualYs[it.ID]; ok {
						oldY = oldVis
					}
					res := oldY - newYByID[it.ID]
					if abs32(res) > .5 {
						d.setSettle(it.ID, settlePose{
							residual:  res,
							primary:   it.ID == committedID,
							needBreak: true,
						})
					}
				}
			}
			return
		}
		d.skipNeighborPose = true
		if !reduced {
			for _, it := range items {
				if it.ID == committedID {
					res := visY - newYByID[committedID]
					if abs32(res) > .5 {
						d.setSettle(committedID, settlePose{
							residual: res,
							primary:  true,
						})
					}
					continue
				}
				oldY, ok := oldVisualYs[it.ID]
				if !ok {
					continue
				}
				res := oldY - newYByID[it.ID]
				if abs32(res) > .5 {
					d.setSettle(it.ID, settlePose{
						residual:  res,
						needBreak: true,
					})
				}
			}
		}
		return
	}

	// Host declined the reorder request; spring displaced rows and the released card home with elastic feedback.
	if wasKeyboard {
		state.pendingFocusID = committedID
		return
	}
	d.settleDeclined = true
	clear(d.settles)
	residual := visY - slots[from].y
	if !reduced && abs32(residual) > .5 {
		d.setSettle(committedID, settlePose{
			residual: residual,
			primary:  true,
			declined: true,
		})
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
	config listConfig,
) {
	d := &state.drag
	if !canReorder {
		if d.pressID != "" || d.lifted || d.awaitCommitID != "" || len(d.settles) > 0 || d.dropGlowID != "" {
			d.resetAll()
		}
		return
	}

	prevLifted := d.lifted && !d.canceled
	prevTo := d.toIndex
	topPad := trayPad

	if d.pressID != "" {
		cur := itemIndexByID(items, d.pressID)
		if cur < 0 || items[cur].Disabled || (config.movable != nil && !config.movable(items[cur].ID)) || !equalIDs(d.startIDs, items) {
			// Item vanished, became disabled, or host mutated list order/membership mid-gesture:
			// mark canceled while held so no stale or wrong-item Move can fire on release.
			if cur >= 0 && cur < len(grips) {
				_, _, stillDragging := grips[cur].Dragged()
				if stillDragging || grips[cur].Pressed() {
					d.canceled = true
					d.lifted = false
					d.lastAutoScroll = time.Time{}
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
					d.settleDeclined = false
					d.lastAutoScroll = time.Time{}
					if d.lifted && len(d.slots) == len(items) {
						residual := d.dragVisualY - d.slots[cur].y
						if !reduced && abs32(residual) > .5 {
							d.setSettle(d.pressID, settlePose{
								residual: residual,
								primary:  true,
							})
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
							visTop := rowVisualTop(list, rows[cur], d.slots[cur].y)
							grab := (ptrY - d.rawDY) - visTop
							d.grabOffsetY = max(4, min(grab, d.slots[cur].h-4))
						}
						d.lifted = true
						d.fromIndex = cur
						delete(d.settles, d.pressID)
						d.settleDeclined = false
						d.dropGlowID = ""
					}
					if d.lifted && len(d.slots) == len(items) {
						if boundedScroll {
							autoScrollViewportOnDrag(c, &state.scroll, list, d)
						}
						_, ptrY, _ := list.PointerPosition()
						minY, maxBottom := rowSlotsSpan(d.slots)
						h := d.slots[cur].h
						d.dragVisualY = max(minY-4, min(ptrY-d.grabOffsetY, maxBottom-h+4))
						d.fromIndex = cur
						d.toIndex = allowedLandingSlot(d.slots, cur, d.dragVisualY, config.allowMove)
					}
				}
			} else {
				priorLifted := d.lifted
				wasLifted := priorLifted && !d.canceled && !sysCanceled
				releasedID := d.pressID
				startSnap := slices.Clone(d.startIDs)
				from := cur
				to := d.toIndex
				visY := d.dragVisualY
				slotsCopy := slices.Clone(d.slots)
				visualYs := captureRowVisualYs(list, rows, items)
				if visualYs != nil && wasLifted {
					visualYs[releasedID] = visY
				}
				d.resetActive()

				if wasLifted && len(slotsCopy) == len(items) && equalIDs(startSnap, items) {
					if to != from && to >= 0 && to < len(items) && (config.allowMove == nil || config.allowMove(from, to)) {
						d.awaitCommitID = releasedID
						d.awaitCommitFrom = from
						d.awaitCommitTo = to
						d.awaitVisualY = visY
						d.awaitSlots = slotsCopy
						d.awaitVisualYs = visualYs
						d.awaitKeyboard = false
						emitMove := Move{ID: releasedID, From: from, To: to}
						root.SetChanged().OnChange(func() {
							o.OnReorder(emitMove)
						})
					} else {
						d.settleDeclined = false
						residual := visY - slotsCopy[from].y
						if !reduced && abs32(residual) > .5 {
							d.setSettle(releasedID, settlePose{
								residual: residual,
								primary:  true,
							})
						}
					}
				} else if priorLifted && sysCanceled && len(slotsCopy) == len(items) && from >= 0 && from < len(slotsCopy) {
					d.settleDeclined = false
					residual := visY - slotsCopy[from].y
					if !reduced && abs32(residual) > .5 {
						d.setSettle(releasedID, settlePose{
							residual: residual,
							primary:  true,
						})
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
				visTop := rowVisualTop(list, rows[i], d.slots[i].y)
				grab := (ptrY - dy) - visTop
				d.grabOffsetY = max(4, min(grab, d.slots[i].h-4))
				if dragging && abs32(d.rawDY) >= dragThreshold {
					d.lifted = true
					delete(d.settles, d.pressID)
					d.settleDeclined = false
					d.dropGlowID = ""
					minY, maxBottom := rowSlotsSpan(d.slots)
					d.dragVisualY = max(minY-4, min(ptrY-d.grabOffsetY, maxBottom-d.slots[i].h+4))
					d.toIndex = allowedLandingSlot(d.slots, i, d.dragVisualY, config.allowMove)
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

		// Quiet recessed slot well in the vacated target position (no accent spur).
		landX := slots[activeIdx].x
		landY := slotLandingY(slots, activeIdx, targetIdx)
		landW := slots[activeIdx].w
		landH := slots[activeIdx].h
		fill := ui.RGBA(32, 30, 24, .05)
		rim := t.Border.Alpha(.38)
		if t.Dark {
			fill = ui.RGBA(0, 0, 0, .28)
			rim = ui.RGBA(0, 0, 0, .42)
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
		})
		return
	}

	// Tactile press elevation while grip is held prior to crossing dragThreshold.
	pressIdx := -1
	if d.pressID != "" && !d.canceled && !d.lifted {
		pressIdx = itemIndexByID(items, d.pressID)
	}

	dropGlowIdx := -1
	if d.dropGlowID != "" {
		now := c.Now()
		if !reduced && now.Before(d.dropGlowUntil) {
			dropGlowIdx = itemIndexByID(items, d.dropGlowID)
			c.After(d.dropGlowUntil.Sub(now) + time.Millisecond)
		} else {
			d.dropGlowID = ""
			d.dropGlowUntil = time.Time{}
		}
	}

	if reduced {
		if pressIdx >= 0 && pressIdx < len(rows) {
			rows[pressIdx].ZIndex(10)
			grips[pressIdx].Cursor(ui.CursorGrabbing)
			styleLiftedRow(t, rows[pressIdx], grips[pressIdx], accent, false)
		}
		clear(d.settles)
		d.settleDeclined = false
		d.skipNeighborPose = false
		return
	}

	returnSpring := neighborSpring
	if d.settleDeclined {
		returnSpring = declineSpring
	}

	needInvalidate := false
	for i, item := range items {
		if i == pressIdx {
			rows[i].ZIndex(10)
			grips[i].Cursor(ui.CursorGrabbing)
			styleLiftedRow(t, rows[i], grips[i], accent, false)
			if sp, ok := d.settles[item.ID]; ok {
				rows[i].Translate(0, sp.residual)
			}
			continue
		}
		if i == dropGlowIdx {
			glowBorder := t.Border.Mix(accent, .42)
			if t.Dark {
				glowBorder = ui.RGBA(255, 255, 255, .12).Mix(accent, .38)
			}
			rows[i].Border(1, glowBorder)
		}
		if sp, ok := d.settles[item.ID]; ok {
			anim := neighborSpring
			if sp.primary {
				anim = settleSpring
			}
			if sp.declined {
				anim = declineSpring
			}
			if sp.needBreak {
				if sp.primary {
					rows[i].ZIndex(8)
				}
				rows[i].Translate(0, sp.residual)
				sp.needBreak = false
				d.settles[item.ID] = sp
				needInvalidate = true
				continue
			}
			if !sp.seeded {
				if sp.primary {
					rows[i].ZIndex(8)
				}
				rows[i].AnimatePose(ui.Pose{Y: sp.residual}, anim)
				sp.seeded = true
				d.settles[item.ID] = sp
				needInvalidate = true
				continue
			}
			delete(d.settles, item.ID)
			if len(d.settles) == 0 {
				d.settleDeclined = false
			}
			rows[i].AnimatePose(ui.Pose{}, anim)
			continue
		}
		if d.skipNeighborPose {
			continue
		}
		rows[i].AnimatePose(ui.Pose{}, returnSpring)
	}
	if needInvalidate {
		c.Invalidate()
	}
	d.skipNeighborPose = false
}

func styleLiftedRow(t *ui.Theme, row, grip ui.Element, accent ui.Color, fullLift bool) {
	cardBase := cardSurfaceColor(t)
	gripFill := gripActiveSurface(t)
	if fullLift {
		if t.Dark {
			elevated := cardBase.Mix(t.SurfaceHover, .65).Mix(t.Text, .04)
			border := ui.RGBA(255, 255, 255, .14).Mix(accent, .32)
			row.Background(elevated).
				Border(1, border).
				InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, .09)).
				Shadow(0, 14, 30, -8, ui.RGBA(0, 0, 0, .58)).
				Shadow(0, 3, 8, -2, ui.RGBA(0, 0, 0, .34))
		} else {
			border := t.Border.Mix(accent, .34)
			row.Background(cardBase).
				Border(1, border).
				Shadow(0, 12, 28, -8, ui.RGBA(24, 22, 16, .16)).
				Shadow(0, 2, 6, -1, ui.RGBA(24, 22, 16, .08))
		}
	} else {
		if t.Dark {
			elevated := cardBase.Mix(t.SurfaceHover, .38)
			border := ui.RGBA(255, 255, 255, .12).Mix(accent, .24)
			row.Background(elevated).
				Border(1, border).
				InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, .06)).
				Shadow(0, 6, 16, -4, ui.RGBA(0, 0, 0, .44))
		} else {
			border := t.Border.Mix(accent, .26)
			row.Background(cardBase).
				Border(1, border).
				Shadow(0, 5, 14, -4, ui.RGBA(24, 22, 16, .11)).
				Shadow(0, 1, 3, 0, ui.RGBA(24, 22, 16, .05))
		}
	}
	grip.Background(gripFill).TextColor(t.Text)
}

func rowVisualTop(list, row ui.Element, fallback float32) float32 {
	lb := list.Bounds()
	rb := row.Bounds()
	if lb.W <= 0 || rb.H <= 0 {
		return fallback
	}
	return rb.Y - lb.Y
}

func captureRowVisualYs(list ui.Element, rows []ui.Element, items []Item) map[string]float32 {
	lb := list.Bounds()
	if lb.W <= 0 || len(rows) != len(items) {
		return nil
	}
	out := make(map[string]float32, len(items))
	for i, el := range rows {
		b := el.Bounds()
		if b.H <= 0 {
			continue
		}
		out[items[i].ID] = b.Y - lb.Y
	}
	return out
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
		d.lastAutoScroll = time.Time{}
		return
	}
	maxScroll := lb.H - vp.H
	ptrX, ptrY, _ := list.PointerPosition()
	winPtrY := lb.Y + ptrY
	if lb.X+ptrX < vp.X || lb.X+ptrX > vp.X+vp.W || winPtrY < vp.Y || winPtrY > vp.Y+vp.H {
		d.lastAutoScroll = time.Time{}
		return
	}
	zone := min(edgeScrollZone, vp.H*.26)
	if zone <= 0 {
		d.lastAutoScroll = time.Time{}
		return
	}

	speed := float32(0)
	if winPtrY < vp.Y+zone {
		ratio := min(1, max(0, (vp.Y+zone-winPtrY)/zone))
		speed = -(autoScrollMinSpeed + (autoScrollMaxSpeed-autoScrollMinSpeed)*ratio)
	} else if winPtrY > vp.Y+vp.H-zone {
		ratio := min(1, max(0, (winPtrY-(vp.Y+vp.H-zone))/zone))
		speed = autoScrollMinSpeed + (autoScrollMaxSpeed-autoScrollMinSpeed)*ratio
	}
	if speed == 0 {
		d.lastAutoScroll = time.Time{}
		return
	}
	if (speed < 0 && scroll.Y <= .05) || (speed > 0 && scroll.Y >= maxScroll-.05) {
		d.lastAutoScroll = time.Time{}
		return
	}

	now := c.Now()
	dt := autoScrollInitDT
	if !d.lastAutoScroll.IsZero() {
		elapsed := now.Sub(d.lastAutoScroll)
		if elapsed < autoScrollMinDT {
			c.After(autoScrollInitDT - elapsed)
			return
		}
		dt = min(autoScrollMaxDT, elapsed)
	}

	delta := speed * float32(dt.Seconds())
	nextY := max(0, min(maxScroll, scroll.Y+delta))
	if abs32(nextY-scroll.Y) < .05 {
		d.lastAutoScroll = time.Time{}
		return
	}
	scroll.Y = nextY
	d.lastAutoScroll = now
	c.After(autoScrollInitDT)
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

func allowedLandingSlot(slots []rowSlot, from int, y float32, allow func(int, int) bool) int {
	target := nearestLandingSlotY(slots, from, y)
	if allow != nil && !allow(from, target) {
		return from
	}
	return target
}
