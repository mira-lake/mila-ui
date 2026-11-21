package reorderlist

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	trayPad               float32 = 6
	trayRadius            float32 = theme.RadiusPanel + 4
	rowGap                float32 = 8
	rowMinHeight          float32 = 56
	compactRowMinHeight   float32 = 40
	groupHeaderMinHeight  float32 = 34
	gripSize              float32 = 40
	narrowGripSize        float32 = 36
	gripRadius            float32 = 7
	dragThreshold         float32 = 4
	edgeScrollZone        float32 = 44
	edgeScrollOvershoot   float32 = 96
	edgeScrollHorizMargin float32 = 48
	autoScrollMinSpeed    float32 = 90
	autoScrollMaxSpeed    float32 = 420
	maxReleaseVelocity    float32 = 1800
	autoScrollInitDT              = 16 * time.Millisecond
	autoScrollMinDT               = 4 * time.Millisecond
	autoScrollMaxDT               = 40 * time.Millisecond
	dropGlowHold                  = 150 * time.Millisecond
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

type keyMoveDir uint8

const (
	keyMoveNone keyMoveDir = iota
	keyMoveUp
	keyMoveDown
	keyMoveHome
	keyMoveEnd
)

type rowSlot struct {
	id         string
	x, y, w, h float32
}

type settlePose struct {
	residual  float32
	velocity  float32
	primary   bool
	declined  bool
	needBreak bool
	seeded    bool
}

type dragState struct {
	pressID          string
	startSnapshot    []string
	fromIndex        int
	toIndex          int
	rawDX            float32
	rawDY            float32
	maxTravel        float32
	grabOffsetY      float32
	dragVisualY      float32
	lastVelocityY    float32
	lifted           bool
	canceled         bool
	fromSurface      bool
	disallowedTarget bool
	disallowedSlot   int
	slots            []rowSlot
	lastAutoScroll   time.Time

	awaitCommitID    string
	awaitCommitFrom  int
	awaitCommitTo    int
	awaitVisualY     float32
	awaitVelocity    float32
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
	d.grabOffsetY = 0
	d.pressID = ""
	d.startSnapshot = nil
	d.lifted = false
	d.canceled = false
	d.fromSurface = false
	d.disallowedTarget = false
	d.disallowedSlot = -1
	d.rawDX = 0
	d.rawDY = 0
	d.maxTravel = 0
	d.lastVelocityY = 0
	d.slots = nil
	d.lastAutoScroll = time.Time{}
}

func (d *dragState) resetAll() {
	*d = dragState{}
	d.disallowedSlot = -1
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

func surfaceMetrics(s Surface) (topPad, gap float32) {
	if s == SurfaceInset || s == SurfaceFlush {
		return 0, 0
	}
	return trayPad, rowGap
}

func fallbackRowHeight(item Item, compact, grouped bool) float32 {
	if grouped && isGroupHeader(item) {
		return groupHeaderMinHeight
	}
	if compact {
		return compactRowMinHeight
	}
	return rowMinHeight
}

func snapshotIDs(items []Item) []string {
	ids := make([]string, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	return ids
}

func currentGestureSnapshot(items []Item, config listConfig) []string {
	if len(config.fullSnapshot) > 0 {
		return config.fullSnapshot
	}
	return snapshotIDs(items)
}

func matchesGestureSnapshot(start []string, items []Item, config listConfig) bool {
	if len(config.fullSnapshot) > 0 {
		return slices.Equal(start, config.fullSnapshot)
	}
	return equalIDs(start, items)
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

func sameIDSet(ids []string, items []Item) bool {
	if len(ids) != len(items) || len(items) == 0 {
		return false
	}
	if len(items) <= 24 {
		for _, id := range ids {
			if itemIndexByID(items, id) < 0 {
				return false
			}
		}
		return true
	}
	have := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		have[id] = struct{}{}
	}
	for _, it := range items {
		if _, ok := have[it.ID]; !ok {
			return false
		}
	}
	return true
}

func validUniqueIDs(items []Item) bool {
	if len(items) <= 24 {
		for i := range items {
			id := items[i].ID
			if id == "" {
				return false
			}
			for j := i + 1; j < len(items); j++ {
				if items[j].ID == id {
					return false
				}
			}
		}
		return true
	}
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

func hasAnyAllowedSlot(from, count int, allow func(int, int) bool) bool {
	if allow == nil {
		return count > 1
	}
	for to := range count {
		if to != from && allow(from, to) {
			return true
		}
	}
	return false
}

func resolveKeyboardTarget(from, count int, dir keyMoveDir, allow func(int, int) bool) int {
	if from < 0 || from >= count || dir == keyMoveNone {
		return -1
	}
	ok := func(to int) bool {
		return to >= 0 && to < count && to != from && (allow == nil || allow(from, to))
	}
	switch dir {
	case keyMoveUp:
		for to := from - 1; to >= 0; to-- {
			if ok(to) {
				return to
			}
		}
	case keyMoveDown:
		for to := from + 1; to < count; to++ {
			if ok(to) {
				return to
			}
		}
	case keyMoveHome:
		for to := 0; to < from; to++ {
			if ok(to) {
				return to
			}
		}
	case keyMoveEnd:
		for to := count - 1; to > from; to-- {
			if ok(to) {
				return to
			}
		}
	}
	return -1
}

func resolvePostCommitDrag(c *ui.Context, state *State, items []Item, reduced bool, o Options, config listConfig) {
	d := &state.drag
	d.skipNeighborPose = false
	topPad, gap := surfaceMetrics(o.Surface)
	if d.awaitCommitID == "" {
		return
	}

	committedID := d.awaitCommitID
	from := d.awaitCommitFrom
	visY := d.awaitVisualY
	velY := d.awaitVelocity
	slots := d.awaitSlots
	oldVisualYs := d.awaitVisualYs
	wasKeyboard := d.awaitKeyboard
	d.awaitCommitID = ""
	d.awaitSlots = nil
	d.awaitVisualYs = nil
	d.awaitVelocity = 0
	d.awaitKeyboard = false
	state.clearIdleGeometry()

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
		cursor := topPad
		for _, it := range items {
			h := heightByID[it.ID]
			if h <= 0 {
				h = fallbackRowHeight(it, o.Compact, config.grouped)
			}
			newYByID[it.ID] = cursor
			cursor += h + gap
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
							velocity: velY,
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

func detectHostPermutationFLIP(state *State, list ui.Element, rows []ui.Element, items []Item, idsValid, reduced bool, o Options, config listConfig) {
	d := &state.drag
	if d.pressID != "" || d.awaitCommitID != "" || reduced || o.Disabled || !idsValid ||
		len(state.lastIDs) != len(items) || len(items) <= 1 ||
		equalIDs(state.lastIDs, items) || !sameIDSet(state.lastIDs, items) {
		return
	}
	lb := list.Bounds()
	if lb.W <= 0 || len(rows) != len(items) {
		return
	}
	topPad, gap := surfaceMetrics(o.Surface)
	cursor := topPad
	d.settleDeclined = false
	clear(d.settles)
	seeded := false
	for i, it := range items {
		// Element.Bounds() includes live transformed s.world from paint-only
		// repose() frames, so consecutive mid-flight host reorders start from
		// each row's exact painted Y coordinate with zero discontinuity.
		b := rows[i].Bounds()
		h := b.H
		if h <= 0 {
			h = fallbackRowHeight(it, o.Compact, config.grouped)
		}
		if b.H > 0 {
			oldY := b.Y - lb.Y
			res := oldY - cursor
			if abs32(res) > .5 {
				d.setSettle(it.ID, settlePose{
					residual:  res,
					needBreak: true,
				})
				seeded = true
			}
		}
		cursor += h + gap
	}
	if seeded {
		d.skipNeighborPose = true
	}
	state.clearIdleGeometry()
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

type sourceSample struct {
	dx          float32
	dy          float32
	velY        float32
	endVelY     float32
	dragging    bool
	pressed     bool
	sysCanceled bool
	ended       bool
	clicked     bool
}

type rowSamples struct {
	grip    sourceSample
	surface sourceSample
}

func pollElementSource(el ui.Element, readClick bool) sourceSample {
	if !el.Valid() {
		return sourceSample{}
	}
	dx, dy, dragging := el.Dragged()
	_, velY := el.DragVelocity()
	_, endVelY, ended := el.DragEnded()
	pressed := el.Pressed()
	sysCanceled := el.PressCanceled()
	clicked := false
	if readClick {
		clicked = el.Clicked()
	}
	return sourceSample{
		dx:          dx,
		dy:          dy,
		velY:        velY,
		endVelY:     endVelY,
		dragging:    dragging,
		pressed:     pressed,
		sysCanceled: sysCanceled,
		ended:       ended,
		clicked:     clicked,
	}
}

func (r rowSamples) forSource(fromSurface bool) sourceSample {
	if fromSurface {
		return r.surface
	}
	return r.grip
}

func clampVelocity(vy float32) float32 {
	return max(-maxReleaseVelocity, min(maxReleaseVelocity, vy))
}

func stepReorderDrag(
	c *ui.Context,
	state *State,
	root ui.Element,
	list ui.Element,
	rows []ui.Element,
	grips []ui.Element,
	surfaces []ui.Element,
	items []Item,
	canReorder bool,
	scrollTarget *ui.ScrollState,
	reduced bool,
	o Options,
	config listConfig,
) {
	d := &state.drag
	topPad, gap := surfaceMetrics(o.Surface)
	if !canReorder {
		if d.pressID != "" || d.lifted || d.awaitCommitID != "" || d.dropGlowID != "" {
			d.resetActive()
			d.awaitCommitID = ""
			d.awaitSlots = nil
			d.awaitVisualYs = nil
			d.awaitVelocity = 0
			d.dropGlowID = ""
			d.dropGlowUntil = time.Time{}
		}
		if o.Disabled || reduced {
			clear(d.settles)
			d.settleDeclined = false
			d.skipNeighborPose = false
			return
		}
		// Keep host-driven FLIP transitions animating smoothly to rest even on read-only lists.
		applyRowPoses(c, list, rows, grips, surfaces, items, d, false, -1, -1, nil, gap, reduced, o)
		return
	}

	allowSurface := o.DragHandle == HandleRow
	prevLifted := d.lifted && !d.canceled
	prevTo := d.toIndex
	prevDisallowed := d.disallowedTarget

	// Always poll every movable drag source once per frame so MyGo keeps
	// flagDraggable active across idle and commit transition frames. Also poll
	// the currently pressed item even if it became disabled mid-press so we keep
	// tracking its release and prevent a canceled gesture from resurrecting.
	samples := make([]rowSamples, len(items))
	for i, item := range items {
		isActivePress := d.pressID != "" && item.ID == d.pressID
		movable := !item.Disabled && (config.movableAt == nil || config.movableAt(i))
		if !movable && !isActivePress {
			continue
		}
		samples[i].grip = pollElementSource(grips[i], false)
		if allowSurface || (isActivePress && d.fromSurface) {
			samples[i].surface = pollElementSource(surfaces[i], o.OnSelect != nil)
		}
	}

	if d.pressID != "" {
		cur := itemIndexByID(items, d.pressID)
		if cur < 0 || items[cur].Disabled || (config.movableAt != nil && !config.movableAt(cur)) || !matchesGestureSnapshot(d.startSnapshot, items, config) {
			// Item vanished, became disabled, or host mutated visible/hidden group
			// order or membership mid-gesture: stay canceled until the original
			// press actually ends so a mid-press re-enable cannot resurrect it.
			if cur >= 0 && cur < len(samples) {
				sm := samples[cur].forSource(d.fromSurface)
				if sm.dragging || sm.pressed {
					d.canceled = true
					d.lifted = false
					d.disallowedTarget = false
					d.disallowedSlot = -1
					d.lastAutoScroll = time.Time{}
				} else {
					d.resetActive()
				}
			} else {
				d.resetActive()
			}
		} else {
			sm := samples[cur].forSource(d.fromSurface)
			held := sm.dragging || sm.pressed
			sysCanceled := sm.sysCanceled
			if held && !sysCanceled {
				if !d.canceled && (list.Shortcut(0, ui.KeyEscape) || c.Shortcut(0, ui.KeyEscape)) {
					d.canceled = true
					d.settleDeclined = false
					d.disallowedTarget = false
					d.disallowedSlot = -1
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
				} else if !d.canceled && sm.dragging {
					d.rawDX += sm.dx
					d.rawDY += sm.dy
					if travel := float32(math.Hypot(float64(d.rawDX), float64(d.rawDY))); travel > d.maxTravel {
						d.maxTravel = travel
					}
					if sm.velY != 0 {
						d.lastVelocityY = clampVelocity(sm.velY)
					}
					// Refresh clean slot heights if copy reflowed while IDs stayed identical.
					if fresh := captureRowSlots(list, rows, items, topPad, gap); len(fresh) == len(items) {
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
						if scrollTarget != nil {
							autoScrollViewportOnDrag(c, scrollTarget, list, d)
						}
						_, ptrY, _ := list.PointerPosition()
						minY, maxBottom := rowSlotsSpan(d.slots)
						h := d.slots[cur].h
						d.dragVisualY = max(minY-4, min(ptrY-d.grabOffsetY, maxBottom-h+4))
						d.fromIndex = cur
						target, rawTarget, disallowed := allowedLandingSlot(d.slots, cur, d.toIndex, d.dragVisualY, config.normalizeTarget, config.allowMove)
						d.toIndex = target
						d.disallowedTarget = disallowed
						if disallowed {
							d.disallowedSlot = rawTarget
						} else {
							d.disallowedSlot = -1
						}
					}
				}
			} else {
				priorLifted := d.lifted
				// Only commit a lifted drag when the originating input source itself
				// genuinely ended the drag (DragEnded). If the element disappeared or
				// swapped identity mid-drag (e.g. wide/narrow layout switch), abort
				// cleanly instead of committing while the pointer is still held.
				wasGenuineDrop := priorLifted && !d.canceled && !sysCanceled && sm.ended
				wasSurfaceTap := !priorLifted && !d.canceled && !sysCanceled && d.fromSurface && sm.clicked && d.maxTravel < dragThreshold
				releasedID := d.pressID
				startSnap := slices.Clone(d.startSnapshot)
				from := cur
				to := d.toIndex
				visY := d.dragVisualY
				relVY := d.lastVelocityY
				if sm.ended {
					relVY = clampVelocity(sm.endVelY)
				}
				slotsCopy := slices.Clone(d.slots)
				visualYs := captureRowVisualYs(list, rows, items)
				if visualYs != nil && wasGenuineDrop {
					visualYs[releasedID] = visY
				}
				d.resetActive()

				if wasSurfaceTap && o.OnSelect != nil {
					selectID := releasedID
					root.SetChanged().OnChange(func() {
						o.OnSelect(selectID)
					})
				} else if wasGenuineDrop && len(slotsCopy) == len(items) && matchesGestureSnapshot(startSnap, items, config) {
					if to != from && to >= 0 && to < len(items) && (config.allowMove == nil || config.allowMove(from, to)) {
						d.awaitCommitID = releasedID
						d.awaitCommitFrom = from
						d.awaitCommitTo = to
						d.awaitVisualY = visY
						d.awaitVelocity = relVY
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
								velocity: relVY,
								primary:  true,
							})
						}
					}
				} else if priorLifted && len(slotsCopy) == len(items) && from >= 0 && from < len(slotsCopy) {
					// System PressCanceled or lost source node mid-drag: spring cleanly home.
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
			if item.Disabled || (config.movableAt != nil && !config.movableAt(i)) {
				continue
			}
			var sm sourceSample
			fromSurface := false
			switch {
			case samples[i].grip.dragging || samples[i].grip.pressed:
				sm = samples[i].grip
			case allowSurface && (samples[i].surface.dragging || samples[i].surface.pressed):
				sm = samples[i].surface
				fromSurface = true
			case allowSurface && o.OnSelect != nil && samples[i].surface.clicked:
				// Same-frame press+release click on body surface without drag movement.
				selectID := item.ID
				root.SetChanged().OnChange(func() {
					o.OnSelect(selectID)
				})
				continue
			default:
				continue
			}
			d.pressID = item.ID
			d.startSnapshot = slices.Clone(currentGestureSnapshot(items, config))
			d.fromIndex = i
			d.toIndex = i
			d.rawDX = sm.dx
			d.rawDY = sm.dy
			d.maxTravel = float32(math.Hypot(float64(sm.dx), float64(sm.dy)))
			d.lastVelocityY = clampVelocity(sm.velY)
			d.lifted = false
			d.canceled = false
			d.fromSurface = fromSurface
			d.disallowedTarget = false
			d.disallowedSlot = -1
			d.slots = captureRowSlots(list, rows, items, topPad, gap)
			if len(d.slots) == len(items) {
				_, ptrY, _ := list.PointerPosition()
				visTop := rowVisualTop(list, rows[i], d.slots[i].y)
				grab := (ptrY - sm.dy) - visTop
				d.grabOffsetY = max(4, min(grab, d.slots[i].h-4))
				if sm.dragging && abs32(d.rawDY) >= dragThreshold {
					d.lifted = true
					delete(d.settles, d.pressID)
					d.settleDeclined = false
					d.dropGlowID = ""
					minY, maxBottom := rowSlotsSpan(d.slots)
					d.dragVisualY = max(minY-4, min(ptrY-d.grabOffsetY, maxBottom-d.slots[i].h+4))
					target, rawTarget, disallowed := allowedLandingSlot(d.slots, i, i, d.dragVisualY, config.normalizeTarget, config.allowMove)
					d.toIndex = target
					d.disallowedTarget = disallowed
					if disallowed {
						d.disallowedSlot = rawTarget
					}
				}
			}
			break
		}
	}

	nowLifted := d.lifted && !d.canceled
	if nowLifted != prevLifted || (nowLifted && (d.toIndex != prevTo || d.disallowedTarget != prevDisallowed)) {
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

	applyRowPoses(c, list, rows, grips, surfaces, items, d, visualActive, activeIdx, targetIdx, activeSlots, gap, reduced, o)
}

func applyRowPoses(
	c *ui.Context,
	list ui.Element,
	rows []ui.Element,
	grips []ui.Element,
	surfaces []ui.Element,
	items []Item,
	d *dragState,
	visualActive bool,
	activeIdx, targetIdx int,
	slots []rowSlot,
	gap float32,
	reduced bool,
	o Options,
) {
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	accent := theme.EmphasisColor(c, o.Accent)
	flatSurface := o.Surface == SurfaceInset || o.Surface == SurfaceFlush

	if visualActive && activeIdx >= 0 && activeIdx < len(rows) && len(slots) == len(rows) {
		visY := d.dragVisualY
		if d.awaitCommitID != "" {
			visY = d.awaitVisualY
		}
		dragOffsetY := visY - slots[activeIdx].y
		cursor := ui.CursorGrabbing
		if d.disallowedTarget {
			cursor = ui.CursorNotAllowed
		}
		rows[activeIdx].Translate(0, dragOffsetY).ZIndex(20).Cursor(cursor)
		grips[activeIdx].Cursor(cursor)
		if surfaces[activeIdx].Valid() {
			surfaces[activeIdx].Cursor(cursor)
		}
		styleLiftedRow(t, rows[activeIdx], grips[activeIdx], accent, true, d.disallowedTarget, flatSurface)

		step := slots[activeIdx].h + gap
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

		// Recessed landing slot well (visible across Light, Dark, and Pure Black themes).
		landX := slots[activeIdx].x
		landY := slotLandingY(slots, activeIdx, targetIdx)
		landW := slots[activeIdx].w
		landH := slots[activeIdx].h
		fill := ui.RGBA(32, 30, 24, .05)
		rim := t.Border.Alpha(.38)
		if black {
			fill = ui.RGBA(255, 255, 255, .045)
			rim = t.Border.Mix(t.Text, .22).Alpha(.65)
		} else if t.Dark {
			fill = ui.RGBA(0, 0, 0, .28)
			rim = ui.RGBA(255, 255, 255, .085)
		}
		disallowed := d.disallowedTarget
		railColor := accent.Alpha(.72)
		if disallowed {
			railColor = t.TextMuted.Alpha(.45)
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
			if flatSurface {
				radius = 6
			}
			p.Fill(well, fill, radius)
			p.Stroke(well, rim, radius, 1)
			if flatSurface && !disallowed {
				rail := ui.Rect{
					X: well.X + 4,
					Y: well.Y + 6,
					W: 2.5,
					H: max(6, well.H-12),
				}
				p.Fill(rail, railColor, 1.25)
			}
		})
		return
	}

	// Tactile press elevation while handle is held prior to crossing dragThreshold.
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
			styleLiftedRow(t, rows[pressIdx], grips[pressIdx], accent, false, false, flatSurface)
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
			styleLiftedRow(t, rows[i], grips[i], accent, false, false, flatSurface)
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
			if flatSurface {
				gb := glowBorder
				rows[i].DrawOver(func(p *ui.Painter, r ui.Rect) {
					p.Stroke(r, gb, theme.RadiusPanel, 1)
				})
			} else {
				rows[i].Border(1, glowBorder)
			}
		}
		if sp, ok := d.settles[item.ID]; ok {
			anim := neighborSpring
			if sp.primary {
				anim = settleSpring
				if sp.velocity != 0 {
					anim.Spring.Velocity = sp.velocity
				}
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

func styleLiftedRow(t *ui.Theme, row, grip ui.Element, accent ui.Color, fullLift, disallowed, flatSurface bool) {
	cardBase := cardSurfaceColor(t)
	gripFill := gripActiveSurface(t)
	borderAccent := accent
	if disallowed {
		borderAccent = t.TextMuted.Mix(t.Danger, .55)
	}
	row.Radius(theme.RadiusPanel)
	var border ui.Color
	if fullLift {
		if t.Dark {
			elevated := cardBase.Mix(t.SurfaceHover, .65).Mix(t.Text, .04)
			border = ui.RGBA(255, 255, 255, .14).Mix(borderAccent, .32)
			row.Background(elevated).
				InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, .09)).
				Shadow(0, 14, 30, -8, ui.RGBA(0, 0, 0, .58)).
				Shadow(0, 3, 8, -2, ui.RGBA(0, 0, 0, .34))
		} else {
			border = t.Border.Mix(borderAccent, .34)
			row.Background(cardBase).
				Shadow(0, 12, 28, -8, ui.RGBA(24, 22, 16, .16)).
				Shadow(0, 2, 6, -1, ui.RGBA(24, 22, 16, .08))
		}
	} else {
		if t.Dark {
			elevated := cardBase.Mix(t.SurfaceHover, .38)
			border = ui.RGBA(255, 255, 255, .12).Mix(borderAccent, .24)
			row.Background(elevated).
				InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, .06)).
				Shadow(0, 6, 16, -4, ui.RGBA(0, 0, 0, .44))
		} else {
			border = t.Border.Mix(borderAccent, .26)
			row.Background(cardBase).
				Shadow(0, 5, 14, -4, ui.RGBA(24, 22, 16, .11)).
				Shadow(0, 1, 3, 0, ui.RGBA(24, 22, 16, .05))
		}
	}
	if flatSurface {
		// Paint border as an overlay stroke so borderless inset/flush rows never
		// lose 2 DIP of inner layout width or reflow wrapped text when lifted.
		b := border
		row.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(r, b, theme.RadiusPanel, 1)
		})
	} else {
		row.Border(1, border)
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

func captureRowSlots(list ui.Element, rows []ui.Element, items []Item, topPad, gap float32) []rowSlot {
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
		cursor += b.H + gap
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

func nearestLandingSlotY(slots []rowSlot, from, currentTo int, dragTop float32) int {
	if len(slots) == 0 {
		return from
	}
	nearest := from
	nearestDist := abs32(dragTop - slotLandingY(slots, from, from))
	for cand := range slots {
		dist := abs32(dragTop - slotLandingY(slots, from, cand))
		if dist < nearestDist {
			nearestDist = dist
			nearest = cand
		}
	}
	if currentTo >= 0 && currentTo < len(slots) && currentTo != nearest {
		curDist := abs32(dragTop - slotLandingY(slots, from, currentTo))
		hysteresis := min(float32(5), slots[currentTo].h*.12)
		if nearestDist+hysteresis >= curDist {
			return currentTo
		}
	}
	return nearest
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
	maxScroll := scroll.MaxY
	if maxScroll <= 0 && lb.H > vp.H {
		maxScroll = lb.H - vp.H
	}
	if vp.H <= 0 || maxScroll <= 0 {
		d.lastAutoScroll = time.Time{}
		return
	}
	ptrX, ptrY, _ := list.PointerPosition()
	winPtrX := lb.X + ptrX
	winPtrY := lb.Y + ptrY
	if winPtrX < vp.X-edgeScrollHorizMargin || winPtrX > vp.X+vp.W+edgeScrollHorizMargin ||
		winPtrY < vp.Y-edgeScrollOvershoot || winPtrY > vp.Y+vp.H+edgeScrollOvershoot {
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

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func allowedLandingSlot(slots []rowSlot, from, currentTo int, y float32, normalize func(int, int) int, allow func(int, int) bool) (target, rawTarget int, disallowed bool) {
	rawTarget = nearestLandingSlotY(slots, from, currentTo, y)
	if normalize != nil {
		rawTarget = normalize(from, rawTarget)
	}
	if allow != nil && rawTarget != from && !allow(from, rawTarget) {
		return from, rawTarget, true
	}
	return rawTarget, rawTarget, false
}
