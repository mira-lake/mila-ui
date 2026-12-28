package reordercore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const maxRetainedEntries = 256

// DragState retains the pure pointer drag, pending commit, FLIP settle poses,
// and drop-glow state for one reorderable list instance. Its zero value is
// ready to use.
type DragState struct {
	PressID          string
	StartSnapshot    []string
	FromIndex        int
	ToIndex          int
	RawDX            float32
	RawDY            float32
	MaxTravel        float32
	GrabOffsetY      float32
	DragVisualY      float32
	Lifted           bool
	Canceled         bool
	FromSurface      bool
	DisallowedTarget bool
	DisallowedSlot   int
	Slots            []RowSlot
	LastAutoScroll   time.Time

	Commit           *MoveCommit
	Settles          map[string]SettlePose
	settlePeak       int
	SettleDeclined   bool
	SkipNeighborPose bool

	DropGlowID    string
	DropGlowUntil time.Time
}

// Dragging reports whether a pointer drag gesture has crossed the movement
// threshold and is actively previewing slot displacement.
func (d *DragState) Dragging() bool {
	return d != nil && d.Lifted && !d.Canceled
}

// ActiveID returns the stable item ID currently pressed or lifted, or "" when
// no active un-canceled pointer gesture is in progress.
func (d *DragState) ActiveID() string {
	if d == nil || d.Canceled {
		return ""
	}
	return d.PressID
}

// TargetIndex returns the zero-based preview target slot index while Dragging
// is true, or -1 when idle.
func (d *DragState) TargetIndex() int {
	if !d.Dragging() {
		return -1
	}
	return d.ToIndex
}

// TargetDisallowed reports whether an active pointer drag is hovering over a
// candidate slot rejected by move policy or RejectIncoming.
func (d *DragState) TargetDisallowed() bool {
	return d.Dragging() && d.DisallowedTarget
}

// Cancel aborts any active press, drag, or pending move commit without
// emitting a move intent.
func (d *DragState) Cancel() {
	if d == nil {
		return
	}
	if d.PressID != "" {
		d.CancelActive()
	}
	d.Commit = nil
}

// ResetActive clears active press and drag fields while preserving settled
// motion, pending commits, and reusable slot capacity.
func (d *DragState) ResetActive() {
	if d == nil {
		return
	}
	d.GrabOffsetY = 0
	d.PressID = ""
	d.StartSnapshot = nil
	d.Lifted = false
	d.Canceled = false
	d.FromSurface = false
	d.DisallowedTarget = false
	d.DisallowedSlot = -1
	d.RawDX = 0
	d.RawDY = 0
	d.MaxTravel = 0
	clear(d.Slots)
	if cap(d.Slots) > maxRetainedEntries {
		d.Slots = nil
	} else {
		d.Slots = d.Slots[:0]
	}
	d.LastAutoScroll = time.Time{}
}

// CancelActive marks the active press as canceled while keeping PressID set
// until the originating pointer press releases, preventing mid-press
// resurrection.
func (d *DragState) CancelActive() {
	if d == nil {
		return
	}
	d.Canceled = true
	d.Lifted = false
	d.StartSnapshot = nil
	clear(d.Slots)
	if cap(d.Slots) > maxRetainedEntries {
		d.Slots = nil
	} else {
		d.Slots = d.Slots[:0]
	}
	d.DisallowedTarget = false
	d.DisallowedSlot = -1
	d.LastAutoScroll = time.Time{}
}

// ResetAll resets every field in DragState to its idle zero state.
func (d *DragState) ResetAll() {
	if d == nil {
		return
	}
	*d = DragState{DisallowedSlot: -1}
}

func (d *DragState) clearSettlesMap() {
	if d.Settles != nil {
		oversized := d.settlePeak > maxRetainedEntries || len(d.Settles) > maxRetainedEntries
		clear(d.Settles)
		if oversized {
			d.Settles = nil
			d.settlePeak = 0
		}
	} else {
		d.settlePeak = 0
	}
}

func (d *DragState) finishEmptySettles() {
	if len(d.Settles) != 0 {
		return
	}
	d.SettleDeclined = false
	if d.settlePeak > maxRetainedEntries {
		d.Settles = nil
		d.settlePeak = 0
	}
}

// ClearSettles removes all pending row settle poses and motion flags.
func (d *DragState) ClearSettles() {
	if d == nil {
		return
	}
	d.clearSettlesMap()
	d.SettleDeclined = false
	d.SkipNeighborPose = false
}

// SetSettle records a finite settle pose for id. Non-empty IDs with non-finite
// residuals are ignored; non-finite velocities normalize to 0.
func (d *DragState) SetSettle(id string, sp SettlePose) {
	if d == nil || id == "" || !kernelbase.IsFinite32(sp.Residual) {
		return
	}
	if !kernelbase.IsFinite32(sp.Velocity) {
		sp.Velocity = 0
	}
	if d.Settles == nil {
		d.Settles = make(map[string]SettlePose, 4)
	}
	d.Settles[id] = sp
	if len(d.Settles) > d.settlePeak {
		d.settlePeak = len(d.Settles)
	}
}

// PruneSettles deletes settle entries whose IDs are no longer in present or
// when idsValid is false, clearing stale drop-glow state and resetting
// SettleDeclined when no settles remain.
func (d *DragState) PruneSettles(present map[string]struct{}, idsValid bool) {
	if d == nil {
		return
	}
	for id := range d.Settles {
		if _, ok := present[id]; !ok || !idsValid {
			delete(d.Settles, id)
		}
	}
	d.finishEmptySettles()
	if d.DropGlowID != "" {
		if _, ok := present[d.DropGlowID]; !ok || !idsValid {
			d.DropGlowID = ""
			d.DropGlowUntil = time.Time{}
		}
	}
}

// Lift transitions a pressed item across the drag threshold into lifted
// preview mode, discarding stale settle poses and drop-glow state from prior
// moves.
func (d *DragState) Lift() {
	if d == nil {
		return
	}
	d.Lifted = true
	d.ClearSettles()
	d.DropGlowID = ""
	d.DropGlowUntil = time.Time{}
}

// DisplayOrdinal returns the 1-based ordinal to render for item id, holding
// its pre-move ordinal during the FLIP break/seed frames so digits roll in
// lockstep with row motion.
func (d *DragState) DisplayOrdinal(id string, ordPos int, reduced, visActive bool) int {
	if d == nil || reduced || visActive || id == "" {
		return ordPos
	}
	if sp, ok := d.Settles[id]; ok && sp.FromOrd > 0 && (sp.NeedBreak || !sp.Seeded) {
		return sp.FromOrd
	}
	return ordPos
}

func (d *DragState) previewCommit(count int) *MoveCommit {
	if d == nil || count <= 0 {
		return nil
	}
	p := d.Commit
	if p == nil || p.Phase == PhaseDelivered || p.Keyboard || len(p.Slots) != count {
		return nil
	}
	if p.Move.From < 0 || p.Move.From >= count || p.Move.To < 0 || p.Move.To >= count {
		return nil
	}
	return p
}

// PreviewVisualOrder reports whether a pointer drag or pending pointer commit
// is actively previewing a reorder from from to to across count rows.
func (d *DragState) PreviewVisualOrder(count int) (active bool, from, to int) {
	if d == nil || count <= 0 {
		return false, -1, -1
	}
	if p := d.previewCommit(count); p != nil {
		return true, p.Move.From, p.Move.To
	}
	if d.Lifted && !d.Canceled && d.FromIndex >= 0 && d.FromIndex < count && d.ToIndex >= 0 && d.ToIndex < count {
		return true, d.FromIndex, d.ToIndex
	}
	return false, -1, -1
}

// PreviewVisualOrderMatching reports whether a pointer preview is active and
// its gesture snapshot matches snapshot (preventing double preview once host
// adopts a grouped move).
func (d *DragState) PreviewVisualOrderMatching(count int, snapshot []string) (active bool, from, to int) {
	if d == nil || count <= 0 {
		return false, -1, -1
	}
	if p := d.previewCommit(count); p != nil {
		if !kernelbase.StringsEqual(p.Snapshot, snapshot) {
			return false, -1, -1
		}
		return true, p.Move.From, p.Move.To
	}
	if d.Lifted && !d.Canceled && d.FromIndex >= 0 && d.FromIndex < count && d.ToIndex >= 0 && d.ToIndex < count {
		if !kernelbase.StringsEqual(d.StartSnapshot, snapshot) {
			return false, -1, -1
		}
		return true, d.FromIndex, d.ToIndex
	}
	return false, -1, -1
}

// PreviewOrdinal returns the 1-based visual position of row index under an
// optional active reorder preview (from -> to).
func PreviewOrdinal(index int, active bool, from, to int) int {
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

// UpdateLanding clamps DragVisualY for pointerY and resolves the target slot
// and policy disallow state for moving from, passing live slots and dragTop to
// normalize when provided.
func (d *DragState) UpdateLanding(
	from int,
	pointerY float32,
	normalize func(slots []RowSlot, from, rawSlot int, dragTop float32) int,
	allow func(from, to int) bool,
) {
	if d == nil || from < 0 || from >= len(d.Slots) {
		return
	}
	d.DragVisualY = ClampDragVisualY(d.Slots, from, pointerY, d.GrabOffsetY)
	target, rawTarget, disallowed := AllowedLandingSlot(d.Slots, from, d.ToIndex, d.DragVisualY, normalize, allow)
	d.FromIndex, d.ToIndex = from, target
	d.DisallowedTarget = disallowed
	d.DisallowedSlot = -1
	if disallowed {
		d.DisallowedSlot = rawTarget
	}
}

// DragEnv carries the per-frame configuration and pure callbacks used by
// StepDrag without binding to any UI toolkit.
type DragEnv struct {
	CanReorder        bool
	RootDisabled      bool
	Reduced           bool
	AllowSurface      bool
	ScrollChanged     bool
	HasScroll         bool
	DirectSource      bool
	SourceIndex       int
	SourceFromSurface bool
	SourceSample      SourceSample
	TopPad            float32
	Gap               float32
	ListBounds        Rect
	GestureIDs        []string
	MovableAt         func(i int) bool
	PollRow           func(i int, readSurface, readSurfaceClick bool) RowSample
	PollActiveOnly    func(i int, fromSurface bool) SourceSample
	RowBounds         func(i int) Rect
	EscapePressed     func() bool
	PointerY          func() float32
	RootHasPointer    func() bool
	AutoScroll        func()
	NormalizeTarget   func(slots []RowSlot, from, rawSlot int, dragTop float32) int
	AllowMove         func(from, to int) bool
	OnSelect          func(id string)
}

// DragStepResult summarizes the side-effect intents and visual pose inputs
// produced by one call to StepDrag.
type DragStepResult struct {
	NeedInvalidate     bool
	SkipRowPoses       bool
	VisualActive       bool
	ActiveIdx          int
	TargetIdx          int
	ActiveSlots        []RowSlot
	PressStarted       bool
	ClearTrackedScroll bool
}

func activePressIndex(items ItemList, pressID string, env DragEnv) int {
	n := items.Len()
	if env.DirectSource && env.SourceIndex >= 0 && env.SourceIndex < n && items.ItemMeta(env.SourceIndex).ID == pressID {
		return env.SourceIndex
	}
	return ItemIndexByID(items, pressID)
}

func (d *DragState) resolveDirectSource(cur int, env DragEnv) (sm SourceSample, unrelated bool) {
	if cur >= 0 && env.SourceIndex == cur && env.SourceFromSurface == d.FromSurface {
		return env.SourceSample, false
	}
	if cur < 0 && env.SourceIndex < 0 {
		return env.SourceSample, false
	}
	if cur >= 0 {
		return SourceSample{}, true
	}
	return SourceSample{}, false
}

// StepDrag advances the pointer reorder state machine in d by one frame. It
// handles unavailability teardown, grip/surface polling, threshold lift, Escape
// cancel, mid-drag host mutation invalidation, surface tap vs drag
// discrimination, drop commit creation, and return-home settling.
func StepDrag(d *DragState, items ItemList, env DragEnv) DragStepResult {
	if d == nil || items == nil {
		return DragStepResult{SkipRowPoses: true, ActiveIdx: -1, TargetIdx: -1}
	}
	n := items.Len()
	itemID := func(i int) string { return items.ItemMeta(i).ID }
	movableAt := func(i int) bool {
		return env.MovableAt == nil || env.MovableAt(i)
	}

	if !env.CanReorder {
		var res DragStepResult
		res.ActiveIdx, res.TargetIdx = -1, -1
		wasLifted := d.Lifted
		if d.PressID != "" {
			// Disabling or hiding the list does not necessarily release the
			// host's pointer capture. Keep the canceled press until it ends.
			cur := activePressIndex(items, d.PressID, env)
			var sm SourceSample
			unrelated := false
			if env.DirectSource {
				sm, unrelated = d.resolveDirectSource(cur, env)
			} else if cur >= 0 && env.PollActiveOnly != nil {
				sm = env.PollActiveOnly(cur, d.FromSurface)
			}
			if unrelated || sm.Held() {
				d.CancelActive()
			} else {
				d.ResetActive()
			}
			res.ClearTrackedScroll = true
		}
		d.Commit = nil
		d.DropGlowID = ""
		d.DropGlowUntil = time.Time{}
		if wasLifted {
			res.NeedInvalidate = true
		}
		if env.RootDisabled || env.Reduced {
			d.ClearSettles()
			res.SkipRowPoses = true
			return res
		}
		// Keep host-driven FLIP transitions animating smoothly to rest even on read-only lists.
		return res
	}

	normalizeAt := env.NormalizeTarget

	prevLifted := d.Lifted && !d.Canceled
	prevTo := d.ToIndex
	prevDisallowed := d.DisallowedTarget
	var res DragStepResult
	res.ActiveIdx, res.TargetIdx = -1, -1

	cur := -1
	if d.PressID != "" {
		cur = activePressIndex(items, d.PressID, env)
	}
	pressedIndex := -1
	fromSurface := false
	unrelatedDirectSource := false
	var sm SourceSample
	if env.DirectSource {
		srcIdx := env.SourceIndex
		if d.PressID != "" {
			sm, unrelatedDirectSource = d.resolveDirectSource(cur, env)
		} else if d.Commit == nil && srcIdx >= 0 && srcIdx < n {
			item := items.ItemMeta(srcIdx)
			if !item.Disabled && movableAt(srcIdx) && (!env.SourceFromSurface || env.AllowSurface) {
				if env.SourceSample.Held() {
					pressedIndex, sm, fromSurface = srcIdx, env.SourceSample, env.SourceFromSurface
				} else if env.SourceFromSurface && env.SourceSample.Clicked && env.OnSelect != nil {
					env.OnSelect(item.ID)
				}
			}
		}
	} else {
		// Poll every movable drag source once per frame for polling-based callers.
		// Also poll the currently pressed item even if it became disabled mid-press
		// so we keep tracking its release and prevent a canceled gesture from
		// resurrecting.
		for i := range n {
			item := items.ItemMeta(i)
			isActivePress := i == cur
			movable := !item.Disabled && movableAt(i)
			if !movable && !isActivePress {
				continue
			}
			var rs RowSample
			if env.PollRow != nil {
				rs = env.PollRow(i, env.AllowSurface || (isActivePress && d.FromSurface), env.OnSelect != nil)
			}
			switch {
			case isActivePress:
				sm = rs.Grip
				if d.FromSurface {
					sm = rs.Surface
				}
			case d.PressID != "" || d.Commit != nil || pressedIndex >= 0:
			case rs.Grip.Held():
				pressedIndex, sm = i, rs.Grip
			case env.AllowSurface && rs.Surface.Held():
				pressedIndex, sm, fromSurface = i, rs.Surface, true
			case rs.Surface.Clicked:
				// Same-frame press and release on the body without a drag.
				if env.OnSelect != nil {
					env.OnSelect(item.ID)
				}
			}
		}
	}

	if d.PressID != "" {
		invalidated := d.Canceled || env.ScrollChanged || (d.FromSurface && !env.AllowSurface) ||
			cur < 0 || items.ItemMeta(cur).Disabled || !movableAt(cur) ||
			!kernelbase.StringsEqual(d.StartSnapshot, env.GestureIDs)
		if unrelatedDirectSource {
			// Ignore events from unrelated rows while the active source remains
			// pressed, canceling (never resetting) if the gesture was invalidated.
			if invalidated {
				d.CancelActive()
				res.ClearTrackedScroll = true
			}
		} else if invalidated {
			// Item vanished, became disabled, or host mutated visible/hidden group
			// order or membership mid-gesture: stay canceled until the original
			// press actually ends so a mid-press re-enable cannot resurrect it.
			if sm.Held() {
				d.CancelActive()
			} else {
				d.ResetActive()
			}
			res.ClearTrackedScroll = true
		} else {
			sysCanceled := sm.SysCanceled
			if sm.Held() && !sysCanceled {
				if env.EscapePressed != nil && env.EscapePressed() {
					d.SettleDeclined = false
					if d.Lifted && len(d.Slots) == n {
						residual := d.DragVisualY - d.Slots[cur].Y
						if !env.Reduced && kernelbase.IsFinite32(residual) && kernelbase.Abs32(residual) > .5 {
							d.SetSettle(d.PressID, SettlePose{
								Residual: residual,
								Primary:  true,
							})
						}
					}
					d.ToIndex = cur
					d.CancelActive()
					res.ClearTrackedScroll = true
				} else if sm.Dragging {
					dx := kernelbase.FiniteOrZero32(sm.DX)
					dy := kernelbase.FiniteOrZero32(sm.DY)
					d.RawDX = kernelbase.FiniteOrZero32(d.RawDX + dx)
					d.RawDY = kernelbase.FiniteOrZero32(d.RawDY + dy)
					if travel := float32(math.Hypot(float64(d.RawDX), float64(d.RawDY))); kernelbase.IsFinite32(travel) && travel > d.MaxTravel {
						d.MaxTravel = travel
					}
					// Refresh clean slot heights if copy reflowed while IDs stayed identical.
					d.Slots = CaptureRowSlots(d.Slots, true, env.ListBounds, n, itemID, env.RowBounds, env.TopPad, env.Gap)
					if !d.Lifted && kernelbase.Abs32(d.RawDY) >= DragThreshold && len(d.Slots) == n {
						ptrY := float32(0)
						if env.PointerY != nil {
							ptrY = env.PointerY()
						}
						if d.GrabOffsetY <= 0 {
							var rb Rect
							if env.RowBounds != nil {
								rb = env.RowBounds(cur)
							}
							visTop := RowVisualTop(env.ListBounds, rb, d.Slots[cur].Y)
							d.GrabOffsetY = ComputeGrabOffsetY(ptrY, d.RawDY, visTop, d.Slots[cur].H)
						}
						d.Lift()
					}
					if d.Lifted && len(d.Slots) == n {
						if env.HasScroll && env.AutoScroll != nil {
							env.AutoScroll()
						}
						ptrY := float32(0)
						if env.PointerY != nil {
							ptrY = env.PointerY()
						}
						d.UpdateLanding(cur, ptrY, normalizeAt, env.AllowMove)
					}
				}
			} else {
				priorLifted := d.Lifted
				// Only commit a lifted drag when the originating input source itself
				// genuinely ended the drag (Ended). If the element disappeared or
				// swapped identity mid-drag (e.g. wide/narrow layout switch), abort
				// cleanly instead of committing while the pointer is still held.
				wasGenuineDrop := priorLifted && !d.Canceled && !sysCanceled && sm.Ended
				if wasGenuineDrop && env.RootHasPointer != nil {
					wasGenuineDrop = env.RootHasPointer()
				}
				wasSurfaceTap := !priorLifted && !d.Canceled && !sysCanceled && d.FromSurface && sm.Clicked && d.MaxTravel < DragThreshold
				releasedID := d.PressID
				from := cur
				prevTo := d.ToIndex
				visY := d.DragVisualY
				grabOff := d.GrabOffsetY
				// Normalize non-finite release velocity before seeding settle springs:
				// NaN settles from zero velocity, and ±Inf clamps to ±MaxReleaseVelocity.
				relVY := ClampVelocity(sm.EndVelY, MaxReleaseVelocity)
				slots := d.Slots
				startSnap := d.StartSnapshot
				d.Slots = nil
				d.StartSnapshot = nil
				d.ResetActive()
				res.ClearTrackedScroll = true

				committed := false
				if wasSurfaceTap && env.OnSelect != nil {
					env.OnSelect(releasedID)
				} else if wasGenuineDrop && len(slots) == n {
					// Re-measure live row geometry and recompute landing from the final
					// pointer position so height reflows or layout shifts while stationary
					// never commit a stale target.
					slots = CaptureRowSlots(slots, false, env.ListBounds, n, itemID, env.RowBounds, env.TopPad, env.Gap)
					if len(slots) == n {
						to := prevTo
						allowed := false
						if env.PointerY != nil {
							ptrY := env.PointerY()
							visY = ClampDragVisualY(slots, from, ptrY, grabOff)
							var disallowed bool
							to, _, disallowed = AllowedLandingSlot(slots, from, prevTo, visY, normalizeAt, env.AllowMove)
							allowed = !disallowed && to != from
						} else if to != from && to >= 0 && to < n {
							allowed = env.AllowMove == nil || env.AllowMove(from, to)
						}
						if allowed {
							if len(startSnap) != len(env.GestureIDs) {
								startSnap = kernelbase.StringsClone(env.GestureIDs)
							}
							d.Commit = &MoveCommit{
								Move:     Move{ID: releasedID, From: from, To: to},
								RowCount: n,
								Snapshot: startSnap,
								VisualY:  visY,
								Velocity: relVY,
								Slots:    slots,
							}
							if !env.Reduced {
								d.Commit.VisualYs = CaptureRowVisualYs(env.ListBounds, n, itemID, env.RowBounds)
							}
							committed = true
						} else {
							d.SettleDeclined = false
							residual := visY - slots[from].Y
							if !env.Reduced && kernelbase.IsFinite32(residual) && kernelbase.Abs32(residual) > .5 {
								d.SetSettle(releasedID, SettlePose{
									Residual: residual,
									Velocity: relVY,
									Primary:  true,
								})
							}
						}
					}
				} else if priorLifted && len(slots) == n {
					// Cancellation, outside release, or a lost source node returns home.
					d.SettleDeclined = false
					residual := visY - slots[from].Y
					if !env.Reduced && kernelbase.IsFinite32(residual) && kernelbase.Abs32(residual) > .5 {
						d.SetSettle(releasedID, SettlePose{
							Residual: residual,
							Primary:  true,
						})
					}
				}
				if !committed && d.Slots == nil && slots != nil {
					clear(slots)
					d.Slots = slots[:0]
				}
			}
		}
	} else if pressedIndex >= 0 {
		i := pressedIndex
		dx := kernelbase.FiniteOrZero32(sm.DX)
		dy := kernelbase.FiniteOrZero32(sm.DY)
		d.PressID = itemID(i)
		d.StartSnapshot = kernelbase.StringsClone(env.GestureIDs)
		d.FromIndex = i
		d.ToIndex = i
		d.RawDX = dx
		d.RawDY = dy
		d.MaxTravel = kernelbase.FiniteOrZero32(float32(math.Hypot(float64(dx), float64(dy))))
		d.Lifted = false
		d.Canceled = false
		d.FromSurface = fromSurface
		d.DisallowedTarget = false
		d.DisallowedSlot = -1
		res.PressStarted = true
		d.Slots = CaptureRowSlots(d.Slots, false, env.ListBounds, n, itemID, env.RowBounds, env.TopPad, env.Gap)
		if len(d.Slots) == n {
			ptrY := float32(0)
			if env.PointerY != nil {
				ptrY = env.PointerY()
			}
			var rb Rect
			if env.RowBounds != nil {
				rb = env.RowBounds(i)
			}
			visTop := RowVisualTop(env.ListBounds, rb, d.Slots[i].Y)
			d.GrabOffsetY = ComputeGrabOffsetY(ptrY, dy, visTop, d.Slots[i].H)
			if sm.Dragging && kernelbase.Abs32(d.RawDY) >= DragThreshold {
				d.Lift()
				d.UpdateLanding(i, ptrY, normalizeAt, env.AllowMove)
			}
		}
	}

	nowLifted := d.Lifted && !d.Canceled
	if nowLifted != prevLifted || (nowLifted && (d.ToIndex != prevTo || d.DisallowedTarget != prevDisallowed)) {
		res.NeedInvalidate = true
	}

	if d.Lifted && !d.Canceled && len(d.Slots) == n &&
		d.FromIndex >= 0 && d.FromIndex < n && d.ToIndex >= 0 && d.ToIndex < n {
		res.VisualActive = true
		res.ActiveIdx = d.FromIndex
		res.TargetIdx = d.ToIndex
		res.ActiveSlots = d.Slots
	} else if p := d.previewCommit(n); p != nil {
		res.VisualActive = true
		res.ActiveIdx = p.Move.From
		res.TargetIdx = p.Move.To
		res.ActiveSlots = p.Slots
	}
	return res
}

// DetectHostPermutationFLIP checks whether the host permuted the same set of
// unique item IDs while idle and seeds FLIP settle poses in d from each row's
// live painted Y coordinate so host-driven reorders animate smoothly.
func DetectHostPermutationFLIP(
	d *DragState,
	identity *IdentityState,
	items ItemList,
	listBounds Rect,
	rowBounds func(int) Rect,
	idsValid, reduced, listDisabled bool,
	topPad, gap float32,
	compact bool,
	isHeader func(int) bool,
) bool {
	if d == nil || identity == nil || items == nil || rowBounds == nil {
		return false
	}
	n := items.Len()
	if d.PressID != "" || d.Commit != nil || reduced || listDisabled || !idsValid ||
		len(identity.LastIDs) != n || n <= 1 ||
		EqualIDs(identity.LastIDs, items) || !SameIDSet(identity.LastIDs, items) {
		return false
	}
	if !kernelbase.IsFiniteRect(listBounds) || listBounds.W <= 0 {
		return false
	}
	cursor := kernelbase.FiniteOrZero32(topPad)
	gap = kernelbase.FiniteOrZero32(gap)
	d.ClearSettles()
	seeded := false
	for i := range n {
		b := rowBounds(i)
		if !kernelbase.IsFiniteRect(b) || b.H <= 0 {
			d.ClearSettles()
			identity.ClearIdleGeometry()
			return false
		}
		oldY := b.Y - listBounds.Y
		res := oldY - cursor
		if kernelbase.IsFinite32(res) && kernelbase.Abs32(res) > .5 {
			d.SetSettle(items.ItemMeta(i).ID, SettlePose{
				Residual:  res,
				NeedBreak: true,
			})
			seeded = true
		}
		cursor += b.H + gap
		if !kernelbase.IsFinite32(cursor) {
			d.ClearSettles()
			identity.ClearIdleGeometry()
			return false
		}
	}
	if seeded {
		d.SkipNeighborPose = true
	}
	identity.ClearIdleGeometry()
	return seeded
}
