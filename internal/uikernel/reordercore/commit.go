package reordercore

import (
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// MovePhase tracks the multi-frame verification lifecycle of a committed drag
// or keyboard reorder before host callback delivery.
type MovePhase uint8

// MovePhase values.
const (
	PhaseWaitForLayout MovePhase = iota
	PhaseVerify
	PhaseReady
	PhaseDelivered
)

// MoveCommit captures a verified user move intent alongside its pre-move
// snapshot and row geometry for post-delivery reconciliation and FLIP settling.
type MoveCommit struct {
	Move     Move
	Phase    MovePhase
	Snapshot []string
	Keyboard bool
	Slots    []RowSlot
	VisualYs map[string]float32
	VisualY  float32
	Velocity float32
}

// CommitValidFor reports whether p still refers to the same enabled, movable
// item and matching host snapshot in items.
func CommitValidFor(p *MoveCommit, items ItemList, movableAt func(int) bool, matchSnapshot func([]string) bool) bool {
	if p == nil || items == nil {
		return false
	}
	n := items.Len()
	if p.Move.From < 0 || p.Move.From >= n || p.Move.To < 0 || p.Move.To >= n || p.Move.From == p.Move.To {
		return false
	}
	item := items.ItemMeta(p.Move.From)
	if item.ID != p.Move.ID || item.Disabled || (movableAt != nil && !movableAt(p.Move.From)) {
		return false
	}
	if matchSnapshot != nil {
		return matchSnapshot(p.Snapshot)
	}
	return EqualIDs(p.Snapshot, items)
}

// BeginKeyboardMove resolves a keyboard move command from keyFrom in direction
// dir and creates a pending MoveCommit in d when no pointer drag or commit is
// active. It returns true when a commit was created.
func BeginKeyboardMove(
	d *DragState,
	items ItemList,
	keyFrom int,
	dir KeyMoveDir,
	allowMove func(from, to int) bool,
	gestureIDs []string,
	listBounds Rect,
	rowBounds func(int) Rect,
	topPad, gap float32,
	reduced, hideNumbers bool,
	isHeader func(int) bool,
	ordinalAt func(int) int,
) bool {
	if d == nil || items == nil || d.PressID != "" || d.Commit != nil {
		return false
	}
	n := items.Len()
	if keyFrom < 0 || keyFrom >= n {
		return false
	}
	to := ResolveKeyboardTarget(keyFrom, n, dir, allowMove)
	if to < 0 {
		return false
	}
	itemID := func(i int) string { return items.ItemMeta(i).ID }
	slots := CaptureRowSlots(nil, false, listBounds, n, itemID, rowBounds, topPad, gap)
	if !reduced && !hideNumbers && len(slots) == n {
		RecordSlotOrdinals(slots, isHeader, ordinalAt)
	}
	commit := &MoveCommit{
		Move:     Move{ID: itemID(keyFrom), From: keyFrom, To: to},
		Snapshot: kernelbase.StringsClone(gestureIDs),
		Keyboard: true,
		Slots:    slots,
	}
	if !reduced {
		commit.VisualYs = CaptureRowVisualYs(listBounds, n, itemID, rowBounds)
	}
	d.Commit = commit
	return true
}

// ReconcileOutcome classifies the action returned by ReconcileCommit.
type ReconcileOutcome uint8

// ReconcileOutcome values.
const (
	ReconcileNone ReconcileOutcome = iota
	ReconcilePending
	ReconcileCleared
	ReconcileScheduleDelivery
	ReconcileDeclined
	ReconcileAccepted
	ReconcileDone
)

// ReconcileResult describes the state transition and follow-up actions from
// ReconcileCommit.
type ReconcileResult struct {
	Outcome ReconcileOutcome
	Commit  *MoveCommit
	MovedTo int
	FocusID string
	Reveal  bool
}

// ReconcileCommit advances an in-flight MoveCommit in d across layout
// verification, delivery scheduling, and post-delivery host adoption or
// decline settling.
func ReconcileCommit(
	d *DragState,
	identity *IdentityState,
	items ItemList,
	canReorder, reduced bool,
	movableAt func(int) bool,
	matchSnapshot func([]string) bool,
	topPad, gap float32,
	compact bool,
	isHeader func(int) bool,
	now time.Time,
	dropGlowHold time.Duration,
) ReconcileResult {
	if d == nil {
		return ReconcileResult{Outcome: ReconcileNone, MovedTo: -1}
	}
	d.SkipNeighborPose = false
	p := d.Commit
	if p == nil {
		return ReconcileResult{Outcome: ReconcileNone, MovedTo: -1}
	}
	if p.Phase == PhaseWaitForLayout || p.Phase == PhaseVerify {
		if !canReorder || !CommitValidFor(p, items, movableAt, matchSnapshot) {
			d.Commit = nil
			return ReconcileResult{Outcome: ReconcileCleared, MovedTo: -1}
		}
		return ReconcileResult{Outcome: ReconcilePending, Commit: p, MovedTo: -1}
	}
	if p.Phase == PhaseReady {
		if !canReorder || !CommitValidFor(p, items, movableAt, matchSnapshot) {
			d.Commit = nil
			return ReconcileResult{Outcome: ReconcileCleared, MovedTo: -1}
		}
		return ReconcileResult{Outcome: ReconcileScheduleDelivery, Commit: p, MovedTo: -1}
	}

	// PhaseDelivered: reconcile host adoption vs host decline.
	d.Commit = nil
	if identity != nil {
		identity.ClearIdleGeometry()
	}
	if items == nil {
		return ReconcileResult{Outcome: ReconcileDone, MovedTo: -1}
	}
	id := p.Move.ID
	movedTo := ItemIndexByID(items, id)
	if movedTo < 0 || len(p.Slots) != items.Len() {
		return ReconcileResult{Outcome: ReconcileDone, MovedTo: -1}
	}

	res := ReconcileResult{MovedTo: movedTo}
	if p.Keyboard && canReorder && !items.ItemMeta(movedTo).Disabled && (movableAt == nil || movableAt(movedTo)) {
		res.FocusID = id
		res.Reveal = movedTo != p.Move.From
	}
	if movedTo == p.Move.From {
		res.Outcome = ReconcileDeclined
		if !p.Keyboard && !reduced {
			clear(d.Settles)
			d.SettleDeclined = true
			if offset := p.VisualY - p.Slots[movedTo].Y; kernelbase.IsFinite32(offset) && kernelbase.Abs32(offset) > .5 {
				d.SetSettle(id, SettlePose{Residual: offset, Primary: true, Declined: true})
			}
		}
		return res
	}

	res.Outcome = ReconcileAccepted
	clear(d.Settles)
	d.SettleDeclined = false
	if !reduced {
		d.DropGlowID = id
		d.DropGlowUntil = now.Add(dropGlowHold)
		d.SkipNeighborPose = true
		SettleCommitRows(p, d, items, topPad, gap, compact, isHeader)
	}
	return res
}

// TryDeliverCommit performs delivery-time revalidation on commit p and invokes
// deliver when all liveness, snapshot, and policy checks still pass. It returns
// true when the caller should invalidate the view.
func (d *DragState) TryDeliverCommit(
	p *MoveCommit,
	available bool,
	valid bool,
	canMove func(Move) bool,
	deliver func(Move),
) (invalidate bool) {
	if d == nil || p == nil || d.Commit != p || p.Phase != PhaseReady {
		return false
	}
	if !available || !valid || (canMove != nil && !canMove(p.Move)) {
		d.Commit = nil
		return true
	}
	// Host policy in canMove may have called Cancel().
	if d.Commit == p {
		p.Phase = PhaseDelivered
		if deliver != nil {
			deliver(p.Move)
		}
	}
	return true
}

// DeliverGroupMove resolves a live GroupMove from layout for commit move m,
// guarding against cancellation inside canMove before invoking onMove.
func DeliverGroupMove(
	d *DragState,
	layout *GroupLayout,
	live GroupList,
	m Move,
	canMove func(GroupMove) bool,
	onMove func(GroupMove),
) bool {
	if d == nil || layout == nil {
		return false
	}
	p := d.Commit
	intent, ok := GroupIntentLive(layout, live, m.From, m.To, canMove)
	if d.Commit != p {
		return false // Host policy canceled the move.
	}
	if !ok {
		d.Commit = nil
		return false
	}
	if onMove != nil {
		onMove(intent)
	}
	return true
}

// ObserveCommitPaint advances commit verification during the window-layer
// post-layout observation pass. It cancels gestures when the list becomes
// unavailable, retires suppressed ready commits without replay, and advances
// WaitForLayout -> Verify -> Ready. It returns true when the caller should
// invalidate the view.
func (d *DragState) ObserveCommitPaint(p *MoveCommit, verifying, available, valid bool) (invalidate bool) {
	if d == nil {
		return false
	}
	if !available {
		d.Cancel()
		return true
	}
	if p == nil || d.Commit != p || p.Phase == PhaseDelivered {
		return false
	}
	if p.Phase == PhaseReady {
		// Delivery action was suppressed before paint (e.g., late disable or
		// inert ancestor): retire the commit so re-enabling never replays it.
		d.Commit = nil
		return true
	}
	if !verifying {
		// A paint can repeat. Advance to layout verification on the next build.
		p.Phase = PhaseVerify
		return true
	}
	if !valid {
		d.Commit = nil
		return true
	}
	p.Phase = PhaseReady
	return true
}

// SettleCommitRows seeds per-row FLIP residuals in d after an accepted pointer
// or keyboard move, guarding non-finite positions and fallback row heights.
func SettleCommitRows(
	p *MoveCommit,
	d *DragState,
	items ItemList,
	topPad, gap float32,
	compact bool,
	isHeader func(int) bool,
) {
	if p == nil || d == nil || items == nil {
		return
	}
	previous := make(map[string]RowSlot, len(p.Slots))
	for _, slot := range p.Slots {
		previous[slot.ID] = slot
	}
	y := kernelbase.FiniteOrZero32(topPad)
	gap = kernelbase.FiniteOrZero32(gap)
	n := items.Len()
	for i := range n {
		id := items.ItemMeta(i).ID
		slot := previous[id]
		oldY, measured := p.VisualYs[id]
		if measured && !kernelbase.IsFinite32(oldY) {
			measured = false
		}
		pose := SettlePose{Primary: id == p.Move.ID, NeedBreak: true}
		if p.Keyboard && slot.Ordinal > 0 {
			pose.FromOrd = slot.Ordinal
		}
		if pose.Primary && !p.Keyboard {
			oldY, measured = p.VisualY, kernelbase.IsFinite32(p.VisualY)
			pose.Velocity, pose.NeedBreak = p.Velocity, false
		} else if p.Keyboard && !measured {
			oldY, measured = slot.Y, kernelbase.IsFinite32(slot.Y) && kernelbase.PosFinite32(slot.H)
		}
		if measured {
			res := oldY - y
			if kernelbase.IsFinite32(res) && kernelbase.Abs32(res) > .5 {
				pose.Residual = res
				d.SetSettle(id, pose)
			}
		}
		h := slot.H
		if !kernelbase.PosFinite32(h) {
			header := isHeader != nil && isHeader(i)
			h = FallbackRowHeight(compact, header)
		}
		y += h + gap
		if !kernelbase.IsFinite32(y) {
			break
		}
	}
}
