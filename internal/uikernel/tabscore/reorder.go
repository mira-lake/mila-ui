package tabscore

import (
	"math"
	"time"
)

const (
	tabDragThreshold  float32 = 5
	tabEdgeScrollZone float32 = 36
	maxReusableSlots          = 256
)

// Slot records one tab's list-relative resting rectangle and immutable ID
// during an active drag-reorder gesture.
type Slot struct {
	ID         string
	X, Y, W, H float32
}

// DragWellSpec holds the sculpted recessed landing cavity and floor-gutter
// magnetic landing bar rectangles painted behind the target reorder slot.
type DragWellSpec struct {
	Show bool
	Well Rect
	Bar  Rect
}

// SettleAction classifies the spring pose action for one tab on an idle frame.
type SettleAction uint8

const (
	// SettleNone applies no pose animation (used when skipping neighbor reset).
	SettleNone SettleAction = iota
	// SettleSeed seeds the initial residual X offset for the dropped tab.
	SettleSeed
	// SettleFinish animates the dropped tab from its seeded residual back to 0.
	SettleFinish
	// SettleNeighborReset animates a neighbor tab back to its resting 0 pose.
	SettleNeighborReset
)

// DragState owns the UI-independent horizontal tab drag-reorder state machine,
// commit snapshot validation, edge auto-scroll cadence, and settle residuals.
type DragState struct {
	pressID        string
	toIndex        int
	rawDX          float32
	grabOffsetX    float32
	dragVisualX    float32
	lifted         bool
	canceled       bool
	suppressID     string
	slots          []Slot
	lastAutoScroll time.Time
	releaseX       float32
	releaseY       float32
	releasedInside bool

	awaitCommitID    string
	awaitCommitFrom  int
	awaitCommitTo    int
	awaitVisualX     float32
	awaitSlots       []Slot
	settleID         string
	settleResidualX  float32
	settleSeeded     bool
	skipNeighborPose bool
}

// PressID returns the immutable ID of the currently pressed tab, or "".
func (d *DragState) PressID() string {
	if d == nil {
		return ""
	}
	return d.pressID
}

// IsLifted reports whether the active press has crossed the drag threshold.
func (d *DragState) IsLifted() bool {
	return d != nil && d.lifted
}

// AwaitingCommit reports whether a drag drop is awaiting deferred delivery.
func (d *DragState) AwaitingCommit() bool {
	return d != nil && d.awaitCommitID != ""
}

// ReleasePoint returns the viewport-local coordinates of the latest observed
// pointer release and whether that release landed inside the viewport.
func (d *DragState) ReleasePoint() (x, y float32, inside bool) {
	if d == nil {
		return 0, 0, false
	}
	return d.releaseX, d.releaseY, d.releasedInside
}

// ObservePointerDown resets release hit tracking on a primary button press.
func (d *DragState) ObservePointerDown(button int) {
	if d == nil || button != 0 {
		return
	}
	d.releasedInside = false
}

// ObservePointerUp records whether a primary pointer release landed inside the
// viewport and stores its viewport-local coordinates.
func (d *DragState) ObservePointerUp(button int, canceled bool, x, y float32) {
	if d == nil || button != 0 {
		return
	}
	if !canceled && isFinite32(x) && isFinite32(y) {
		d.releasedInside = true
		d.releaseX, d.releaseY = x, y
	} else {
		d.releasedInside = false
		d.releaseX, d.releaseY = 0, 0
	}
}

// ResetActive clears active press/drag state while preserving any pending
// commit or post-drop settle state. Retained slot strings are cleared and
// oversized scratch capacity is released.
func (d *DragState) ResetActive() {
	if d == nil {
		return
	}
	d.pressID = ""
	d.lifted = false
	d.canceled = false
	d.toIndex = 0
	d.rawDX = 0
	d.grabOffsetX = 0
	d.dragVisualX = 0
	d.slots = clearSlots(d.slots)
	d.lastAutoScroll = time.Time{}
	d.releasedInside = false
}

// clearAwaitCommit clears any pending deferred commit and releases its slot
// snapshot strings.
func (d *DragState) clearAwaitCommit() {
	if d == nil {
		return
	}
	d.awaitCommitID = ""
	d.awaitCommitFrom = 0
	d.awaitCommitTo = 0
	d.awaitVisualX = 0
	clear(d.awaitSlots)
	d.awaitSlots = nil
}

// ResetAll zeroes the entire drag state machine and releases all slot strings.
func (d *DragState) ResetAll() {
	if d == nil {
		return
	}
	clear(d.slots)
	clear(d.awaitSlots)
	*d = DragState{}
}

// CancelPress marks the current press canceled and suppresses click selection
// on the dragged tab until the press ends.
func (d *DragState) CancelPress() {
	if d == nil {
		return
	}
	d.canceled = true
	d.lifted = false
	d.slots = clearSlots(d.slots)
	d.suppressID = d.pressID
}

// CancelByEscape settles a lifted drag back to its home slot and cancels the
// press.
func (d *DragState) CancelByEscape(from int, reduced bool) {
	if d == nil {
		return
	}
	if from >= 0 && from < len(d.slots) {
		d.settle(d.pressID, d.dragVisualX-d.slots[from].X, reduced)
	}
	d.CancelPress()
}

func (d *DragState) settle(id string, residual float32, reduced bool) {
	if !reduced && id != "" && isFinite32(residual) && abs32(residual) > 0.5 {
		d.settleID = id
		d.settleResidualX = residual
		d.settleSeeded = false
	}
}

// ResolvePostCommitDrag reconciles the previous frame's committed reorder
// against the updated host items, seeding residual settle motion on the
// landing slot and clearing stale commit snapshots.
func ResolvePostCommitDrag[L TabList](d *DragState, items L, rtl, reduced bool) {
	if d == nil {
		return
	}
	d.skipNeighborPose = false
	if d.awaitCommitID == "" {
		return
	}
	id, from, visualX, slots := d.awaitCommitID, d.awaitCommitFrom, d.awaitVisualX, d.awaitSlots
	d.awaitCommitID = ""
	d.awaitSlots = nil
	if to := IndexByID(items, id); to >= 0 && len(slots) == items.Len() {
		d.skipNeighborPose = to != from
		d.settle(id, visualX-slotLandingX(slots, from, to, rtl), reduced)
	}
	clear(slots)
}

// BeginDragPress initializes press tracking and slot IDs when a pointer press
// begins on enabled tab cur.
func BeginDragPress[L TabList](d *DragState, items L, cur int, ptrX, dx, shellX, shellW, listX float32) {
	n := items.Len()
	if d == nil || cur < 0 || cur >= n {
		return
	}
	id := items.TabAt(cur).ID
	if id == "" {
		return
	}
	d.pressID = id
	d.toIndex = cur
	if cap(d.slots) >= n {
		d.slots = d.slots[:n]
		clear(d.slots)
	} else {
		clear(d.slots)
		d.slots = make([]Slot, n)
	}
	for i := range n {
		d.slots[i].ID = items.TabAt(i).ID
	}
	w := nonNegFinite(shellW)
	if isFinite32(ptrX) && isFinite32(dx) && isFinite32(shellX) && isFinite32(listX) {
		start := shellX - listX
		grab := ptrX - dx - start
		if isFinite32(grab) {
			d.grabOffsetX = max(float32(0), min(grab, w))
			return
		}
	}
	d.grabOffsetX = w * 0.5
}

// BeginDragTrack validates the in-progress press snapshot, accumulates drag
// travel, and reports whether shell layout bounds should be refreshed into
// d.slots on this frame.
func BeginDragTrack[L TabList](d *DragState, items L, from int, listBounds Rect, dx float32, held bool) bool {
	if d == nil || d.canceled {
		return false
	}
	if !isFiniteRect(listBounds) || listBounds.W <= 0 || !validTabDrag(d.slots, items, from) {
		d.CancelPress()
		return false
	}
	if isFinite32(dx) {
		d.rawDX += dx
	}
	if !d.lifted && (!held || abs32(d.rawDX) < tabDragThreshold) {
		return false
	}
	return true
}

// UpdateSlotBounds refreshes slot i's list-relative resting geometry from its
// un-translated shell LayoutBounds. Returns false when the slot is unmeasured
// or non-finite.
func (d *DragState) UpdateSlotBounds(i int, shellBounds, listBounds Rect) bool {
	if d == nil || i < 0 || i >= len(d.slots) {
		return false
	}
	if !isFiniteRect(shellBounds) || !isFiniteRect(listBounds) || shellBounds.W <= 0 {
		return false
	}
	relX := shellBounds.X - listBounds.X
	relY := shellBounds.Y - listBounds.Y
	if !isFinite32(relX) || !isFinite32(relY) {
		return false
	}
	slot := &d.slots[i]
	slot.X, slot.Y = relX, relY
	slot.W, slot.H = shellBounds.W, shellBounds.H
	return true
}

// AbortUnmeasuredTrack cancels an already-lifted drag when a tab becomes
// unmeasured mid-gesture.
func (d *DragState) AbortUnmeasuredTrack() {
	if d != nil && d.lifted {
		d.CancelPress()
	}
}

// MarkLifted promotes a press past the drag threshold to a lifted drag and
// arms click suppression for the pressed tab ID.
func (d *DragState) MarkLifted() {
	if d == nil || d.lifted {
		return
	}
	d.lifted = true
	d.suppressID = d.pressID
	d.settleID = ""
}

// UpdatePosition clamps the dragged tab's visual X to the strip span with a
// 6 DIP rubber-band margin and resolves the nearest landing slot index.
func (d *DragState) UpdatePosition(ptrX float32, from int, rtl bool) {
	if d == nil || len(d.slots) == 0 || from < 0 || from >= len(d.slots) {
		return
	}
	left, right := d.slots[0], d.slots[len(d.slots)-1]
	if rtl {
		left, right = right, left
	}
	w := nonNegFinite(d.slots[from].W)
	lo := finiteOrZero(left.X) - 6
	hi := finiteOrZero(right.X) + nonNegFinite(right.W) - w + 6
	if hi < lo {
		hi = lo
	}
	var x float32
	switch {
	case math.IsNaN(float64(ptrX)):
		x = finiteOrZero(d.slots[from].X)
	case math.IsInf(float64(ptrX), -1):
		x = lo
	case math.IsInf(float64(ptrX), 1):
		x = hi
	default:
		x = ptrX - min(nonNegFinite(d.grabOffsetX), w)
		if !isFinite32(x) {
			x = finiteOrZero(d.slots[from].X)
		}
	}
	d.dragVisualX = max(lo, min(x, hi))
	d.toIndex, _ = nearestSlotIndex(d.slots, from, d.dragVisualX, rtl)
}

// FinishRelease handles pointer release on tab from. When a lifted drag lands
// cleanly on a different slot inside the strip, it stages an awaited commit
// snapshot and returns (commitID, true) for deferred delivery. Otherwise it
// seeds a home settle animation if lifted and resets active press state.
func (d *DragState) FinishRelease(from int, ended, releasedInside, sysCanceled bool, ptrX float32, rtl, reduced bool) (commitID string, shouldCommit bool) {
	if d == nil {
		return "", false
	}
	if d.lifted && from >= 0 && from < len(d.slots) {
		drop := ended && releasedInside && !sysCanceled
		if drop {
			d.UpdatePosition(ptrX, from, rtl)
		}
		id, to, visX := d.pressID, d.toIndex, d.dragVisualX
		if drop && to != from && id != "" {
			clear(d.awaitSlots)
			d.awaitCommitID = id
			d.awaitCommitFrom = from
			d.awaitCommitTo = to
			d.awaitVisualX = visX
			// Detach d.slots into awaitSlots so ResetActive does not clear them.
			d.awaitSlots = d.slots
			d.slots = nil
			d.ResetActive()
			return id, true
		}
		d.settle(id, visX-d.slots[from].X, reduced)
	}
	d.ResetActive()
	return "", false
}

// ValidateCommitDrag re-validates a staged drag commit against live items on
// deferred callback delivery. Invalid or stale commits clear awaiting state
// and return ok=false.
func ValidateCommitDrag[L TabList](d *DragState, items L, commitID string, stripDisabled, hasOnReorder bool) (toIndex int, ok bool) {
	if d == nil || commitID == "" || d.awaitCommitID != commitID {
		return 0, false
	}
	if stripDisabled || !hasOnReorder ||
		!validTabDrag(d.awaitSlots, items, d.awaitCommitFrom) ||
		d.awaitCommitTo < 0 || d.awaitCommitTo >= items.Len() ||
		d.awaitCommitTo == d.awaitCommitFrom {
		d.clearAwaitCommit()
		return 0, false
	}
	return d.awaitCommitTo, true
}

// ApplyDragSelectionSuppression prevents a lifted or canceled drag gesture from
// switching tab selection on release.
func ApplyDragSelectionSuppression[L TabList](d *DragState, items L, index, indexBeforeInput int) (nextIndex int, suppressedID string) {
	if d == nil || d.suppressID == "" {
		return index, ""
	}
	suppressedID = d.suppressID
	nextIndex = index
	if index >= 0 && index < items.Len() && items.TabAt(index).ID == suppressedID {
		nextIndex = indexBeforeInput
	}
	if !d.lifted && d.pressID == "" {
		d.suppressID = ""
	}
	return nextIndex, suppressedID
}

// ActiveDragPose returns the active/target indices, dragged visual X offset
// relative to its home slot, and active slots slice while lifted or awaiting
// commit, or activeIdx=-1 when idle.
func (d *DragState) ActiveDragPose(cur int) (activeIdx, targetIdx int, dragOffsetX float32, slots []Slot) {
	if d == nil {
		return -1, -1, 0, nil
	}
	var visX float32
	switch {
	case d.lifted && cur >= 0 && cur < len(d.slots):
		activeIdx, targetIdx, visX, slots = cur, d.toIndex, d.dragVisualX, d.slots
	case d.awaitCommitID != "" && d.awaitCommitFrom >= 0 && d.awaitCommitFrom < len(d.awaitSlots):
		activeIdx, targetIdx, visX, slots = d.awaitCommitFrom, d.awaitCommitTo, d.awaitVisualX, d.awaitSlots
	default:
		return -1, -1, 0, nil
	}
	dragOffsetX = finiteOrZero(visX - slots[activeIdx].X)
	return activeIdx, targetIdx, dragOffsetX, slots
}

// BeginIdleSettle prepares per-item spring settle evaluation on an idle frame.
// Returns false when reduced motion skips all settle animations.
func (d *DragState) BeginIdleSettle(reduced bool) bool {
	if d == nil {
		return false
	}
	if reduced {
		d.settleID = ""
		d.skipNeighborPose = false
		return false
	}
	return true
}

// StepSettleItem returns the spring settle action for one item ID on an idle
// frame and advances the settle state machine.
func (d *DragState) StepSettleItem(id string) (action SettleAction, residualX float32) {
	if d == nil {
		return SettleNone, 0
	}
	if d.settleID != "" && id == d.settleID {
		if !d.settleSeeded {
			d.settleSeeded = true
			return SettleSeed, d.settleResidualX
		}
		d.settleID = ""
		d.settleResidualX = 0
		d.settleSeeded = false
		return SettleFinish, 0
	}
	if d.skipNeighborPose {
		return SettleNone, 0
	}
	return SettleNeighborReset, 0
}

// EndIdleSettle finishes an idle settle pass by clearing the one-frame
// neighbor-pose skip flag.
func (d *DragState) EndIdleSettle() {
	if d != nil {
		d.skipNeighborPose = false
	}
}

// StepAutoScroll computes horizontal edge auto-scroll movement during an active
// drag. Non-finite or zero-width viewports return safely without dividing by
// zero or scheduling frames.
func (d *DragState) StepAutoScroll(
	ptrX float32,
	inside bool,
	viewportW, scrollX, maxX float32,
	rtl bool,
	now time.Time,
	stepInterval time.Duration,
) (nextScrollX float32, scrolled, schedule bool) {
	if d == nil || !inside ||
		!isFinite32(ptrX) || !isFinite32(viewportW) || !isFinite32(scrollX) || !isFinite32(maxX) ||
		maxX <= 0 || viewportW <= 0 {
		return finiteOrZero(scrollX), false, false
	}
	zone := min(tabEdgeScrollZone, viewportW*0.24)
	if !isFinite32(zone) || zone <= 0 {
		return scrollX, false, false
	}
	var delta float32
	switch {
	case ptrX < zone:
		delta = -(2.5 + 9.5*(zone-ptrX)/zone)
	case ptrX > viewportW-zone:
		delta = 2.5 + 9.5*(ptrX-viewportW+zone)/zone
	default:
		return scrollX, false, false
	}
	if !isFinite32(delta) {
		return scrollX, false, false
	}
	if rtl {
		delta = -delta
	}
	next := max(float32(0), min(maxX, scrollX+delta))
	if !isFinite32(next) || next == scrollX {
		return scrollX, false, false
	}
	if d.lastAutoScroll.IsZero() || now.Sub(d.lastAutoScroll) >= stepInterval {
		d.lastAutoScroll = now
		return next, true, true
	}
	// Read the new pointer-to-list position after the scroll commits, even
	// for the final step to an edge. A stationary bound schedules nothing.
	return scrollX, false, true
}

// NeighborShiftX returns the horizontal displacement in DIP for tab index i
// when a tab moves from from to to with stride step, mirrored for RTL.
func NeighborShiftX(i, from, to int, step float32, rtl bool) float32 {
	if !isFinite32(step) {
		return 0
	}
	if rtl {
		step = -step
	}
	if to > from && i > from && i <= to {
		return -step
	}
	if to < from && i >= to && i < from {
		return step
	}
	return 0
}

// DragWellGeometry computes the recessed cavity well and magnetic landing bar
// rectangles in window coordinates for listRect during a drag reorder.
func DragWellGeometry(listRect Rect, slots []Slot, activeIdx, targetIdx int, rtl, isDeck bool) DragWellSpec {
	if !isFiniteRect(listRect) || activeIdx < 0 || activeIdx >= len(slots) || targetIdx < 0 || targetIdx >= len(slots) {
		return DragWellSpec{}
	}
	landX := slotLandingX(slots, activeIdx, targetIdx, rtl)
	landY := finiteOrZero(slots[activeIdx].Y)
	landW := nonNegFinite(slots[activeIdx].W)
	landH := nonNegFinite(slots[activeIdx].H)
	if landW <= 8 || landH <= 8 {
		return DragWellSpec{}
	}
	const inset = float32(1.5)
	well := Rect{
		X: listRect.X + landX + inset,
		Y: listRect.Y + landY + inset,
		W: landW - inset*2,
		H: landH - inset*2,
	}
	barInset := min(float32(10), max(float32(4), landW*0.1))
	barY := listRect.Y + landY + landH - 2
	if isDeck {
		barY = listRect.Y + landY + landH + 0.5
	}
	bar := Rect{
		X: listRect.X + landX + barInset,
		Y: barY,
		W: max(float32(8), landW-barInset*2),
		H: 2,
	}
	if !isFiniteRect(well) || !isFiniteRect(bar) {
		return DragWellSpec{}
	}
	return DragWellSpec{Show: true, Well: well, Bar: bar}
}

func slotLandingX(slots []Slot, from, to int, rtl bool) float32 {
	if from < 0 || from >= len(slots) || to < 0 || to >= len(slots) {
		return 0
	}
	start := finiteOrZero(slots[to].X)
	if (!rtl && to > from) || (rtl && to < from) {
		extent := nonNegFinite(slots[to].W)
		movingExtent := nonNegFinite(slots[from].W)
		res := start + extent - movingExtent
		if isFinite32(res) {
			return res
		}
	}
	return start
}

func nearestSlotIndex(slots []Slot, from int, position float32, rtl bool) (index int, distance float32) {
	if len(slots) == 0 || from < 0 || from >= len(slots) {
		return from, 0
	}
	if math.IsNaN(float64(position)) {
		return from, 0
	}
	if math.IsInf(float64(position), -1) {
		best, bestX := from, slotLandingX(slots, from, from, rtl)
		for cand := range slots {
			if x := slotLandingX(slots, from, cand, rtl); x < bestX {
				best, bestX = cand, x
			}
		}
		return best, 0
	}
	if math.IsInf(float64(position), 1) {
		best, bestX := from, slotLandingX(slots, from, from, rtl)
		for cand := range slots {
			if x := slotLandingX(slots, from, cand, rtl); x > bestX {
				best, bestX = cand, x
			}
		}
		return best, 0
	}
	distanceTo := func(to int) float32 {
		return float32(math.Abs(float64(position) - float64(slotLandingX(slots, from, to, rtl))))
	}
	index, distance = from, distanceTo(from)
	for candidate := range slots {
		if d := distanceTo(candidate); d < distance {
			index, distance = candidate, d
		}
	}
	return index, distance
}

func validTabDrag[L TabList](slots []Slot, items L, from int) bool {
	n := items.Len()
	if from < 0 || from >= n || len(slots) != n || items.TabAt(from).Disabled {
		return false
	}
	for i := range n {
		if slots[i].ID != items.TabAt(i).ID {
			return false
		}
	}
	return true
}

func clearSlots(slots []Slot) []Slot {
	clear(slots)
	if cap(slots) > maxReusableSlots {
		return nil
	}
	return slots[:0]
}
