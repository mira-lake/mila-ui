package sidebar

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/draggeom"
	"github.com/mira-lake/mila-ui/internal/uishared/dragmotion"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	workspaceDragThreshold       float32 = 6
	workspaceDragPreLiftTravel   float32 = 2
	workspaceDragPreLiftHold             = theme.DurationFast
	workspaceDragDropGlowHold            = dragmotion.DropGlowHold
	workspaceDragTickPad                 = dragmotion.TimerTickPad
	workspaceDragMaxVelocity     float32 = 1800
	workspaceDragEdgeScrollZone  float32 = 36
	workspaceDragAutoScrollMin   float32 = 90
	workspaceDragAutoScrollMax   float32 = 360
	workspaceDragAutoScrollStep          = 15 * time.Millisecond
	workspaceDragAutoScrollMinDT         = workspaceDragAutoScrollStep / 4
	workspaceDragAutoScrollMaxDT         = dragmotion.AutoScrollMaxDelta
)

var (
	workspaceNeighborSpring = dragmotion.NeighborSpring()
	workspaceSettleSpring   = dragmotion.SettleSpring()
	workspaceDeclineSpring  = dragmotion.DeclineSpring()
)

type workspaceDragScope struct {
	kind        workspaceDragKind
	projectID   string
	worktreeID  string
	hasWorktree bool
}

func (s workspaceDragScope) matchesSibling(e *workspaceDragEntry) bool {
	if e.kind != s.kind {
		return false
	}
	switch s.kind {
	case workspaceDragProject:
		return true
	case workspaceDragWorktree:
		return e.projectID == s.projectID && e.hasWorktree
	case workspaceDragSession:
		return e.projectID == s.projectID && e.hasWorktree == s.hasWorktree && e.worktreeID == s.worktreeID
	default:
		return false
	}
}

func (s workspaceDragScope) virtualUnitID(e *workspaceDragEntry) (workspaceNodeID, bool) {
	switch s.kind {
	case workspaceDragProject:
		if e.projectID == "" {
			return workspaceNodeID{}, false
		}
		return workspaceProjectNodeID(e.projectID), true
	case workspaceDragWorktree:
		if e.projectID != s.projectID || !e.hasWorktree || e.worktreeID == "" {
			return workspaceNodeID{}, false
		}
		return workspaceWorktreeNodeID(e.projectID, e.worktreeID), true
	case workspaceDragSession:
		if e.kind == workspaceDragSession && e.projectID == s.projectID && e.hasWorktree == s.hasWorktree && e.worktreeID == s.worktreeID {
			return e.nodeID, true
		}
		return workspaceNodeID{}, false
	default:
		return workspaceNodeID{}, false
	}
}

func (s workspaceDragScope) slotIndexOf(e *workspaceDragEntry) int {
	switch s.kind {
	case workspaceDragProject:
		return e.projectIdx
	case workspaceDragWorktree:
		if e.projectID == s.projectID && e.hasWorktree {
			return e.worktreeIdx
		}
		return -1
	case workspaceDragSession:
		if e.kind == workspaceDragSession && e.projectID == s.projectID && e.hasWorktree == s.hasWorktree && e.worktreeID == s.worktreeID {
			return e.sessionIdx
		}
		return -1
	default:
		return -1
	}
}

func (s workspaceDragScope) containsNode(lifted, candidate workspaceNodeID) bool {
	switch s.kind {
	case workspaceDragProject:
		return candidate.projectID == lifted.projectID
	case workspaceDragWorktree:
		return candidate.projectID == s.projectID && candidate.hasWorktree && candidate.worktreeID == lifted.worktreeID
	case workspaceDragSession:
		return candidate == lifted
	default:
		return false
	}
}

type workspaceSettlePose struct {
	residual  float32
	velocity  float32
	primary   bool
	declined  bool
	needBreak bool
	seeded    bool
}

type workspaceCapturedVisualY struct {
	index int
	y     float32
}

type workspaceCommitPhase uint8

const (
	workspaceCommitWaitLayout workspaceCommitPhase = iota
	workspaceCommitReady
	workspaceCommitDelivered
)

type workspaceDragCommit struct {
	seq           uint64
	phase         workspaceCommitPhase
	scheduled     bool
	scope         workspaceDragScope
	id            workspaceNodeID
	fromIndex     int
	toIndex       int
	snapshot      []string
	showWorktrees bool
	slots         workspaceSlotModel
	visualYs      map[workspaceNodeID]workspaceCapturedVisualY
	visualY       float32
	velocity      float32
}

type workspaceDragCommitActionKey uint64

func (p *workspaceDragCommit) validFor(projects []WorkspaceProject, treeDisabled bool, o WorkspaceTreeOptions) bool {
	if p == nil || treeDisabled || o.DisableReorder || p.showWorktrees != o.ShowWorktrees || !workspaceDragCallbackActive(o, p.scope.kind) {
		return false
	}
	if p.fromIndex < 0 || p.fromIndex >= len(p.snapshot) || p.toIndex < 0 || p.toIndex >= len(p.snapshot) || p.fromIndex == p.toIndex {
		return false
	}
	curIdx, eligible := workspaceVerifySiblings(projects, treeDisabled, o.ShowWorktrees, p.scope, p.id.itemID, p.snapshot)
	return eligible && curIdx == p.fromIndex
}

type workspaceDragObserverKey uint64

// workspaceDragState retains persistent pointer drag-to-reorder state for one
// WorkspaceTree via ui.Local. It stores only plain values (never ui.Element).
type workspaceDragState struct {
	pressID            workspaceNodeID
	pressAt            time.Time
	preLifted          bool
	scope              workspaceDragScope
	showWorktrees      bool
	virtual            bool
	siblingSnapshot    []string
	fromIndex          int
	toIndex            int
	rawDX              float32
	rawDY              float32
	grabOffsetY        float32
	dragVisualY        float32
	slots              workspaceSlotModel
	slotScratch        []workspaceDragSlot
	overrideScratch    []workspaceSlotOverride
	entryScratch       []workspaceDragEntry
	lifted             bool
	canceled           bool
	neighborPoseSeeded bool
	lastAutoScroll     time.Time

	commitSeq         uint64
	pendingCommit     *workspaceDragCommit
	settles           map[workspaceNodeID]workspaceSettlePose
	returningOffsets  map[workspaceNodeID]float32
	returningScope    workspaceDragScope
	returningActive   bool
	returningPrimed   bool
	settlingPrimaryID workspaceNodeID
	settleDeclined    bool
	skipNeighborPose  bool

	dropGlowID    workspaceNodeID
	dropGlowUntil time.Time

	suppressClickID   workspaceNodeID
	clearSuppressNext bool
}

// Close resets all drag, commit, and settle state when WorkspaceTree unmounts.
func (d *workspaceDragState) Close() error {
	*d = workspaceDragState{}
	return nil
}

func (d *workspaceDragState) beginFrame() {
	if d.clearSuppressNext {
		d.suppressClickID = workspaceNodeID{}
		d.clearSuppressNext = false
	}
}

func (d *workspaceDragState) isVisualActive() bool {
	if d == nil {
		return false
	}
	if d.lifted && !d.canceled {
		return true
	}
	return d.pendingCommit != nil
}

func (d *workspaceDragState) hasMotion() bool {
	if d == nil {
		return false
	}
	return d.lifted || d.pendingCommit != nil || len(d.settles) > 0 || d.returningActive
}

func (d *workspaceDragState) hasAnyState() bool {
	if d == nil {
		return false
	}
	return d.pressID.valid() || d.hasMotion() || d.dropGlowID.valid()
}

func (d *workspaceDragState) suppressClick(id workspaceNodeID) bool {
	if d == nil || !id.valid() {
		return false
	}
	return d.suppressClickID == id || (d.lifted && d.pressID == id)
}

func (d *workspaceDragState) setSettle(id workspaceNodeID, sp workspaceSettlePose) {
	if !id.valid() {
		return
	}
	if d.settles == nil {
		d.settles = make(map[workspaceNodeID]workspaceSettlePose, 4)
	}
	d.settles[id] = sp
}

func (d *workspaceDragState) recordReturningOffset(id workspaceNodeID, offset float32) {
	if !id.valid() || uimath.Abs32(offset) <= 1 {
		return
	}
	if d.returningOffsets == nil {
		d.returningOffsets = make(map[workspaceNodeID]float32, 4)
	}
	d.returningOffsets[id] = offset
}

func (d *workspaceDragState) clearSettles() {
	clear(d.settles)
	clear(d.returningOffsets)
	d.returningActive = false
	d.returningPrimed = false
	d.neighborPoseSeeded = false
	d.returningScope = workspaceDragScope{}
	d.settlingPrimaryID = workspaceNodeID{}
	d.settleDeclined = false
	d.skipNeighborPose = false
}

func (d *workspaceDragState) clearVisualFeedback() {
	d.clearSettles()
	d.dropGlowID = workspaceNodeID{}
	d.dropGlowUntil = time.Time{}
}

func (d *workspaceDragState) lift() {
	d.lifted = true
	d.preLifted = false
	d.suppressClickID = d.pressID
	d.clearSuppressNext = false
	delete(d.settles, d.pressID)
	delete(d.returningOffsets, d.pressID)
	d.settleDeclined = false
	d.dropGlowID = workspaceNodeID{}
	d.dropGlowUntil = time.Time{}
	d.returningScope = d.scope
	d.returningActive = true
	d.settlingPrimaryID = workspaceNodeID{}
}

func (d *workspaceDragState) startReturnHome(scope workspaceDragScope, id workspaceNodeID, residual, velocity float32, reduced bool) {
	d.settleDeclined = false
	if reduced {
		return
	}
	d.returningScope = scope
	d.returningActive = true
	d.returningPrimed = true
	if uimath.Abs32(residual) > .5 {
		d.setSettle(id, workspaceSettlePose{
			residual: residual,
			velocity: velocity,
			primary:  true,
		})
		d.recordReturningOffset(id, residual)
		d.settlingPrimaryID = id
	}
}

func (d *workspaceDragState) cancelActive() {
	if d.pressID.valid() {
		d.suppressClickID = d.pressID
		d.clearSuppressNext = false
	}
	d.canceled = true
	d.lifted = false
	d.preLifted = false
	clear(d.siblingSnapshot)
	d.siblingSnapshot = d.siblingSnapshot[:0]
	d.slots = workspaceSlotModel{}
	d.lastAutoScroll = time.Time{}
}

func (d *workspaceDragState) finishPress() {
	if d.suppressClickID.valid() {
		d.clearSuppressNext = true
	}
	d.pressID = workspaceNodeID{}
	d.pressAt = time.Time{}
	d.preLifted = false
	d.scope = workspaceDragScope{}
	d.showWorktrees = false
	d.virtual = false
	clear(d.siblingSnapshot)
	d.siblingSnapshot = d.siblingSnapshot[:0]
	d.fromIndex = 0
	d.toIndex = 0
	d.rawDX = 0
	d.rawDY = 0
	d.grabOffsetY = 0
	d.dragVisualY = 0
	d.slots = workspaceSlotModel{}
	d.lifted = false
	d.canceled = false
	d.neighborPoseSeeded = false
	d.lastAutoScroll = time.Time{}
}

func (d *workspaceDragState) updateLanding(from int, pointerY float32) {
	if from < 0 || from >= d.slots.len() {
		return
	}
	minY, maxBottom := d.slots.span()
	h := d.slots.slotAt(from).h
	d.dragVisualY = max(minY-4, min(pointerY-d.grabOffsetY, maxBottom-h+4))
	target := d.slots.nearestLanding(from, d.toIndex, d.dragVisualY)
	d.fromIndex, d.toIndex = from, target
}

type workspaceDragEntry struct {
	kind             workspaceDragKind
	nodeID           workspaceNodeID
	projectID        string
	worktreeID       string
	hasWorktree      bool
	itemID           string
	projectIdx       int
	worktreeIdx      int
	sessionIdx       int
	staticY          float32
	eligible         bool
	selected         bool
	focusVisible     bool
	sample           workspaceDragSample
	rowBounds        ui.Rect
	unitBounds       ui.Rect
	unitVisualBounds ui.Rect
}

type workspaceDragFrame struct {
	state        *workspaceDragState
	enabled      bool
	virtual      bool
	collectAll   bool
	entries      []workspaceDragEntry
	addElements  func(row, unit ui.Element)
	pressedFound bool
	pressedEntry workspaceDragEntry
}

func (f *workspaceDragFrame) register(e workspaceDragEntry, row, unit ui.Element) int {
	if f == nil || f.state == nil || !row.Valid() {
		return -1
	}
	if !f.collectAll {
		if f.enabled && e.eligible {
			sm := pollWorkspaceDragRow(row)
			if !f.pressedFound && sm.held {
				if !unit.Valid() {
					unit = row
				}
				e.sample = sm
				e.rowBounds = row.LayoutBounds()
				e.unitBounds = unit.LayoutBounds()
				e.unitVisualBounds = unit.Bounds()
				f.pressedFound = true
				f.pressedEntry = e
			}
		}
		return -1
	}
	if (f.enabled && e.eligible) || f.state.pressID == e.nodeID {
		e.sample = pollWorkspaceDragRow(row)
	}
	if !unit.Valid() {
		unit = row
	}
	e.rowBounds = row.LayoutBounds()
	e.unitBounds = unit.LayoutBounds()
	idx := len(f.entries)
	f.entries = append(f.entries, e)
	if f.addElements != nil {
		f.addElements(row, unit)
	}
	return idx
}

func (f *workspaceDragFrame) isActiveDrag() bool {
	return f != nil && f.state != nil && f.state.isVisualActive()
}

func (f *workspaceDragFrame) isLifted(id workspaceNodeID) bool {
	if f == nil || f.state == nil || !id.valid() {
		return false
	}
	if f.state.lifted && !f.state.canceled && f.state.pressID == id {
		return true
	}
	return f.state.pendingCommit != nil && f.state.pendingCommit.id == id
}

func (f *workspaceDragFrame) isPreLifted(id workspaceNodeID) bool {
	if f == nil || f.state == nil || !id.valid() {
		return false
	}
	return f.state.preLifted && !f.state.lifted && !f.state.canceled && f.state.pressID == id
}

func (f *workspaceDragFrame) isInsideLiftedCard(candidate workspaceNodeID) bool {
	if f == nil || f.state == nil || !candidate.valid() {
		return false
	}
	d := f.state
	if d.lifted && !d.canceled {
		return d.scope.containsNode(d.pressID, candidate)
	}
	if p := d.pendingCommit; p != nil {
		return p.scope.containsNode(p.id, candidate)
	}
	if d.preLifted && !d.canceled && d.pressID.valid() {
		return d.scope.containsNode(d.pressID, candidate)
	}
	return false
}

func workspaceDragCallbackActive(o WorkspaceTreeOptions, kind workspaceDragKind) bool {
	switch kind {
	case workspaceDragProject:
		return o.OnReorderProject != nil
	case workspaceDragWorktree:
		return o.OnReorderWorktree != nil
	case workspaceDragSession:
		return o.OnReorderSession != nil
	default:
		return false
	}
}

func workspaceAutoScrollOnDrag(c *ui.Context, scroll *ui.ScrollState, treeRoot ui.Element, d *workspaceDragState) {
	if scroll == nil {
		return
	}
	vp := scroll.Bounds(c)
	tb := treeRoot.LayoutBounds()
	maxScroll := scroll.MaxY
	if maxScroll <= 0 && tb.H > vp.H {
		maxScroll = tb.H - vp.H
	}
	if vp.H <= 0 || maxScroll <= 0 {
		d.lastAutoScroll = time.Time{}
		return
	}
	ptrX, ptrY, _ := treeRoot.PointerPosition()
	winPtrX := tb.X + ptrX
	winPtrY := tb.Y + ptrY
	if winPtrX < vp.X-48 || winPtrX > vp.X+vp.W+48 || winPtrY < vp.Y-64 || winPtrY > vp.Y+vp.H+64 {
		d.lastAutoScroll = time.Time{}
		return
	}
	zone := min(workspaceDragEdgeScrollZone, vp.H*0.25)
	if zone <= 0 {
		d.lastAutoScroll = time.Time{}
		return
	}
	speed := float32(0)
	if winPtrY < vp.Y+zone {
		ratio := min(float32(1), max(float32(0), (vp.Y+zone-winPtrY)/zone))
		speed = -(workspaceDragAutoScrollMin + (workspaceDragAutoScrollMax-workspaceDragAutoScrollMin)*ratio)
	} else if winPtrY > vp.Y+vp.H-zone {
		ratio := min(float32(1), max(float32(0), (winPtrY-(vp.Y+vp.H-zone))/zone))
		speed = workspaceDragAutoScrollMin + (workspaceDragAutoScrollMax-workspaceDragAutoScrollMin)*ratio
	}
	if speed == 0 || (speed < 0 && scroll.Y <= 0.05) || (speed > 0 && scroll.Y >= maxScroll-0.05) {
		d.lastAutoScroll = time.Time{}
		return
	}
	now := c.Now()
	dt := workspaceDragAutoScrollStep
	if !d.lastAutoScroll.IsZero() {
		elapsed := now.Sub(d.lastAutoScroll)
		if elapsed < workspaceDragAutoScrollMinDT {
			c.After(workspaceDragAutoScrollStep - elapsed)
			return
		}
		dt = min(workspaceDragAutoScrollMaxDT, elapsed)
	}
	nextY := max(float32(0), min(maxScroll, scroll.Y+speed*float32(dt.Seconds())))
	if uimath.Abs32(nextY-scroll.Y) < 0.05 {
		d.lastAutoScroll = time.Time{}
		return
	}
	scroll.Y = nextY
	d.lastAutoScroll = now
	c.After(workspaceDragAutoScrollStep)
}

type workspaceDragSample struct {
	dx          float32
	dy          float32
	endVelY     float32
	held        bool
	ended       bool
	sysCanceled bool
}

func pollWorkspaceDragRow(row ui.Element) workspaceDragSample {
	if !row.Valid() {
		return workspaceDragSample{}
	}
	dx, dy, held := row.Dragged()
	_, endVelY, ended := row.DragEnded()
	sysCanceled := row.PressCanceled()
	return workspaceDragSample{
		dx:          dx,
		dy:          dy,
		endVelY:     endVelY,
		held:        held,
		ended:       ended,
		sysCanceled: sysCanceled,
	}
}

func reconcileWorkspaceDragCommit(
	c *ui.Context,
	treeEl ui.Element,
	d *workspaceDragState,
	projects []WorkspaceProject,
	treeDisabled bool,
	o WorkspaceTreeOptions,
	dragEnabled, reduced bool,
) {
	if d == nil {
		return
	}
	d.skipNeighborPose = false
	p := d.pendingCommit
	if p == nil {
		return
	}
	if p.phase != workspaceCommitDelivered {
		if !dragEnabled || !p.validFor(projects, treeDisabled, o) {
			d.pendingCommit = nil
			d.clearVisualFeedback()
			return
		}
		if p.phase != workspaceCommitReady {
			return
		}
		// Schedule host callback through MyGo's post-build notice-action flush
		// inside the tree's child scope so callbacks never execute on the paint
		// stack and MyGo's immediate second pass reconciles the updated order
		// without a one-frame snap. In MyGo v0.10.0, runNoticeActions runs
		// before layout and paint, so this intercepts late chained Disabled(true)
		// on the delivery frame, whereas late chained Hidden(true) takes effect
		// during layout and paint.
		windowHidden := c.WindowHidden()
		services := c.Services()
		p.scheduled = true
		mount.ScheduleAction(c, workspaceDragCommitActionKey(p.seq), func() {
			if d.pendingCommit != p || p.phase != workspaceCommitReady {
				return
			}
			if !treeEl.Valid() || treeEl.IsDisabled() || windowHidden || !treeEl.InView() ||
				!p.validFor(projects, treeDisabled, o) {
				d.pendingCommit = nil
				d.clearVisualFeedback()
				services.Invalidate()
				return
			}
			p.phase = workspaceCommitDelivered
			switch p.scope.kind {
			case workspaceDragProject:
				if o.OnReorderProject != nil {
					o.OnReorderProject(p.id.itemID, p.toIndex)
				}
			case workspaceDragWorktree:
				if o.OnReorderWorktree != nil {
					o.OnReorderWorktree(p.scope.projectID, p.id.itemID, p.toIndex)
				}
			case workspaceDragSession:
				if o.OnReorderSession != nil {
					wtID := ""
					if p.scope.hasWorktree {
						wtID = p.scope.worktreeID
					}
					o.OnReorderSession(p.scope.projectID, wtID, p.id.itemID, p.toIndex)
				}
			}
		})
		return
	}
	d.pendingCommit = nil
	if !dragEnabled || p.slots.len() == 0 || p.showWorktrees != o.ShowWorktrees {
		d.clearVisualFeedback()
		return
	}
	outcome := workspaceMatchPostCommitSiblings(projects, treeDisabled, o.ShowWorktrees, p.scope, p.snapshot, p.fromIndex, p.toIndex)
	switch outcome {
	case workspacePostCommitMismatch:
		d.clearVisualFeedback()
		return

	case workspacePostCommitDeclined:
		// Host declined the move (exact original order): spring back to origin.
		clear(d.settles)
		clear(d.returningOffsets)
		if !reduced {
			d.settleDeclined = true
			d.returningScope = p.scope
			d.returningActive = true
			d.returningPrimed = true
			d.settlingPrimaryID = p.id
			if offset := p.visualY - p.slots.slotAt(p.fromIndex).y; uimath.Abs32(offset) > .5 {
				d.setSettle(p.id, workspaceSettlePose{
					residual: offset,
					primary:  true,
					declined: true,
				})
				d.recordReturningOffset(p.id, offset)
			}
		} else {
			d.clearVisualFeedback()
		}
		return

	case workspacePostCommitAccepted:
		clear(d.settles)
		clear(d.returningOffsets)
		d.settleDeclined = false
		if reduced {
			d.clearVisualFeedback()
			return
		}
		d.dropGlowID = p.id
		d.dropGlowUntil = c.Now().Add(workspaceDragDropGlowHold)
		d.skipNeighborPose = true
		d.returningScope = p.scope
		d.returningActive = true
		d.returningPrimed = true
		d.settlingPrimaryID = p.id

		newPrimaryY := p.slots.landingY(p.fromIndex, p.toIndex)
		if residual := p.visualY - newPrimaryY; uimath.Abs32(residual) > .5 {
			d.setSettle(p.id, workspaceSettlePose{
				residual: residual,
				velocity: p.velocity,
				primary:  true,
			})
			d.recordReturningOffset(p.id, residual)
		}
		step := p.slots.slotAt(p.fromIndex).h + workspaceSlotGap(p.scope.kind)
		for nodeID, capY := range p.visualYs {
			if nodeID == p.id {
				continue
			}
			oldIdx := capY.index
			if oldIdx < 0 || oldIdx >= p.slots.len() {
				continue
			}
			newY := p.slots.slotAt(oldIdx).y + draggeom.NeighborShift(oldIdx, p.fromIndex, p.toIndex, step)
			if residual := capY.y - newY; uimath.Abs32(residual) > .5 {
				d.setSettle(nodeID, workspaceSettlePose{
					residual:  residual,
					needBreak: true,
				})
				d.recordReturningOffset(nodeID, residual)
			}
		}
	}
}

func observeWorkspaceDragGesture(
	c *ui.Context,
	root ui.Element,
	d *workspaceDragState,
	projects []WorkspaceProject,
	treeDisabled bool,
	o WorkspaceTreeOptions,
) {
	if d == nil || (d.pendingCommit == nil && !d.pressID.valid()) {
		return
	}
	p := d.pendingCommit
	// The window overlay observes committed layout even if an ancestor or the
	// caller hides, clips, or disables the tree after WorkspaceTree returns.
	// Paint only verifies target visibility and advances the commit gate; the
	// next build dispatches host callbacks against the confirmed target.
	ref := handlepool.Local(c, root, "workspace-drag-root")
	root.Bind(ref)
	services := c.Services()
	observer := overlay.Owner(c, workspaceDragObserverKey(root.ID())).AccessHidden(true)
	observer.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		target := c.Resolve(*ref)
		if !target.Valid() || target.IsDisabled() || c.WindowHidden() || !target.InView() {
			if d.pressID.valid() {
				d.cancelActive()
			}
			d.pendingCommit = nil
			d.clearVisualFeedback()
			services.Invalidate()
			return
		}
		if p == nil || d.pendingCommit != p {
			return
		}
		if p.phase == workspaceCommitReady && p.scheduled {
			// A scheduled commit that still reaches paint undelivered was
			// suppressed after build (for example by late Disabled(true));
			// retire it so re-enabling later cannot fire a stale reorder.
			d.pendingCommit = nil
			d.clearVisualFeedback()
			services.Invalidate()
			return
		}
		if p.phase != workspaceCommitWaitLayout {
			return
		}
		if !p.validFor(projects, treeDisabled, o) {
			d.pendingCommit = nil
			d.clearVisualFeedback()
			services.Invalidate()
			return
		}
		// Paint can repeat; arm delivery once committed layout confirms visibility.
		p.phase = workspaceCommitReady
		services.Invalidate()
	})
}

func stepWorkspaceDrag(
	c *ui.Context,
	frame *workspaceDragFrame,
	rows, units []ui.Element,
	treeRoot ui.Element,
	scrollState *ui.ScrollState,
	projects []WorkspaceProject,
	treeDisabled bool,
	o WorkspaceTreeOptions,
	tok theme.Tokens,
	rtl, reduced bool,
) {
	if frame == nil || frame.state == nil || len(rows) != len(frame.entries) || len(units) != len(frame.entries) {
		return
	}
	d := frame.state
	if frame.collectAll {
		defer func() {
			clear(frame.entries)
			d.entryScratch = frame.entries[:0]
		}()
	}
	if !d.hasAnyState() && !frame.pressedFound {
		return
	}
	if !frame.enabled {
		wasLifted := d.lifted
		if d.pressID.valid() {
			stillHeld := false
			for i := range frame.entries {
				if frame.entries[i].nodeID == d.pressID {
					stillHeld = frame.entries[i].sample.held
					break
				}
			}
			if stillHeld {
				d.cancelActive()
			} else {
				d.finishPress()
			}
		}
		d.pendingCommit = nil
		d.clearVisualFeedback()
		if wasLifted {
			c.Invalidate()
		}
		return
	}

	prevLifted := d.lifted && !d.canceled
	prevPreLifted := d.preLifted && !d.canceled
	prevTo := d.toIndex

	activeEntryIdx := -1
	var activeSample workspaceDragSample
	pressedEntryIdx := -1
	var pressedSample workspaceDragSample

	if frame.collectAll {
		for i := range frame.entries {
			e := &frame.entries[i]
			sm := e.sample
			switch {
			case d.pressID.valid() && e.nodeID == d.pressID:
				activeEntryIdx = i
				activeSample = sm
			case !d.pressID.valid() && d.pendingCommit == nil && pressedEntryIdx < 0 && sm.held && e.eligible:
				pressedEntryIdx = i
				pressedSample = sm
			}
		}
	}

	if d.pressID.valid() {
		curIdx, itemEligible := workspaceVerifySiblings(
			projects, treeDisabled, o.ShowWorktrees,
			d.scope, d.pressID.itemID, d.siblingSnapshot,
		)
		valid := !d.canceled &&
			d.showWorktrees == o.ShowWorktrees &&
			d.virtual == frame.virtual &&
			activeEntryIdx >= 0 &&
			itemEligible &&
			curIdx >= 0 &&
			workspaceDragCallbackActive(o, d.scope.kind)

		if !valid {
			if activeEntryIdx >= 0 && activeSample.held {
				d.cancelActive()
			} else {
				d.finishPress()
			}
		} else if activeSample.held && !activeSample.sysCanceled {
			stepWorkspaceDragHeld(c, d, frame, units, treeRoot, scrollState, projects, o, activeEntryIdx, curIdx, activeSample, reduced)
		} else {
			stepWorkspaceDragRelease(c, d, frame, rows, units, treeRoot, projects, o, curIdx, activeSample, reduced)
		}
	} else if pressedEntryIdx >= 0 || (!frame.collectAll && frame.pressedFound && d.pendingCommit == nil) {
		startWorkspaceDragPress(c, d, frame, units, treeRoot, projects, treeDisabled, o, pressedEntryIdx, pressedSample)
	}

	nowLifted := d.lifted && !d.canceled
	nowPreLifted := d.preLifted && !d.canceled
	if nowLifted != prevLifted || nowPreLifted != prevPreLifted || (nowLifted && d.toIndex != prevTo) {
		c.Invalidate()
	}

	if !frame.collectAll {
		return
	}

	var visualActive bool
	var activeScope workspaceDragScope
	var activeID workspaceNodeID
	var activeIdx, targetIdx int
	var activeSlots *workspaceSlotModel
	var activeVisualY float32
	if d.lifted && !d.canceled && d.slots.len() > 1 && d.fromIndex >= 0 && d.fromIndex < d.slots.len() {
		visualActive = true
		activeScope = d.scope
		activeID = d.pressID
		activeIdx = d.fromIndex
		targetIdx = d.toIndex
		activeSlots = &d.slots
		activeVisualY = d.dragVisualY
	} else if p := d.pendingCommit; p != nil && p.slots.len() > 1 && p.fromIndex >= 0 && p.fromIndex < p.slots.len() {
		visualActive = true
		activeScope = p.scope
		activeID = p.id
		activeIdx = p.fromIndex
		targetIdx = p.toIndex
		activeSlots = &p.slots
		activeVisualY = p.visualY
	}

	applyWorkspaceDragPoses(
		c, frame, rows, units, treeRoot, tok, rtl, reduced,
		visualActive, activeScope, activeID, activeIdx, targetIdx, activeSlots, activeVisualY,
	)
}

func stepWorkspaceDragHeld(
	c *ui.Context,
	d *workspaceDragState,
	frame *workspaceDragFrame,
	units []ui.Element,
	treeRoot ui.Element,
	scrollState *ui.ScrollState,
	projects []WorkspaceProject,
	o WorkspaceTreeOptions,
	activeEntryIdx, curIdx int,
	activeSample workspaceDragSample,
	reduced bool,
) {
	if d.lifted && (treeRoot.Shortcut(0, ui.KeyEscape) || c.Root().Shortcut(0, ui.KeyEscape)) {
		if d.slots.len() == len(d.siblingSnapshot) && curIdx < d.slots.len() {
			d.startReturnHome(d.scope, d.pressID, d.dragVisualY-d.slots.slotAt(curIdx).y, 0, reduced)
		}
		d.toIndex = curIdx
		d.cancelActive()
		return
	}
	d.rawDX += activeSample.dx
	d.rawDY += activeSample.dy
	d.slots = workspaceComputeSlotModel(
		&d.slotScratch, &d.overrideScratch,
		projects, o.ShowWorktrees, d.scope, treeRoot, frame.entries, frame.virtual,
	)
	if !d.lifted && uimath.Abs32(d.rawDY) >= workspaceDragThreshold && d.slots.len() == len(d.siblingSnapshot) {
		_, ptrY, _ := treeRoot.PointerPosition()
		if d.grabOffsetY <= 0 {
			activeSlot := d.slots.slotAt(curIdx)
			visTop := workspaceUnitVisualTop(treeRoot, units[activeEntryIdx], activeSlot.y)
			grab := (ptrY - d.rawDY) - visTop
			d.grabOffsetY = max(4, min(grab, activeSlot.h-4))
		}
		d.lift()
	}
	if d.lifted && d.slots.len() == len(d.siblingSnapshot) {
		workspaceAutoScrollOnDrag(c, scrollState, treeRoot, d)
		_, ptrY, _ := treeRoot.PointerPosition()
		d.updateLanding(curIdx, ptrY)
	} else if !d.lifted && !d.preLifted {
		now := c.Now()
		elapsed := now.Sub(d.pressAt)
		if elapsed >= workspaceDragPreLiftHold || uimath.Abs32(d.rawDY) >= workspaceDragPreLiftTravel {
			d.preLifted = true
		} else {
			c.After(workspaceDragPreLiftHold - elapsed)
		}
	}
}

func stepWorkspaceDragRelease(
	c *ui.Context,
	d *workspaceDragState,
	frame *workspaceDragFrame,
	rows, units []ui.Element,
	treeRoot ui.Element,
	projects []WorkspaceProject,
	o WorkspaceTreeOptions,
	curIdx int,
	activeSample workspaceDragSample,
	reduced bool,
) {
	priorLifted := d.lifted
	_, _, insideWin := c.Root().PointerPosition()
	genuineDrop := priorLifted && !d.canceled && !activeSample.sysCanceled && activeSample.ended && insideWin

	releasedID := d.pressID
	scope := d.scope
	from := curIdx
	to := d.toIndex
	visY := d.dragVisualY
	// Normalize non-finite release velocity before seeding settle springs:
	// NaN settles from zero velocity, and ±Inf clamps to ±workspaceDragMaxVelocity.
	relVY := draggeom.ClampVelocity(activeSample.endVelY, workspaceDragMaxVelocity)
	snapLen := len(d.siblingSnapshot)
	slots := d.slots
	if genuineDrop && slots.len() != snapLen {
		slots = workspaceComputeSlotModel(
			&d.slotScratch, &d.overrideScratch,
			projects, o.ShowWorktrees, scope, treeRoot, frame.entries, frame.virtual,
		)
	}
	if genuineDrop && slots.len() == snapLen {
		_, ptrY, _ := treeRoot.PointerPosition()
		minY, maxBottom := slots.span()
		h := slots.slotAt(from).h
		visY = max(minY-4, min(ptrY-d.grabOffsetY, maxBottom-h+4))
		to = slots.nearestLanding(from, to, visY)
	}

	var commitSnap []string
	var commitSlots workspaceSlotModel
	var commitVisualYs map[workspaceNodeID]workspaceCapturedVisualY
	if genuineDrop && slots.len() == snapLen && to != from && to >= 0 && to < snapLen {
		commitSnap = slices.Clone(d.siblingSnapshot)
		commitSlots = slots.cloneForCommit()
		if !reduced {
			commitVisualYs = workspaceCaptureSiblingVisualYs(treeRoot, frame, rows, units, scope, &slots)
		}
	}
	fromSlotY := float32(0)
	if slots.len() == snapLen {
		fromSlotY = slots.slotAt(from).y
	}
	d.finishPress()

	if len(commitSnap) > 0 {
		d.commitSeq++
		d.pendingCommit = &workspaceDragCommit{
			seq:           d.commitSeq,
			phase:         workspaceCommitWaitLayout,
			scope:         scope,
			id:            releasedID,
			fromIndex:     from,
			toIndex:       to,
			snapshot:      commitSnap,
			showWorktrees: o.ShowWorktrees,
			slots:         commitSlots,
			visualYs:      commitVisualYs,
			visualY:       visY,
			velocity:      relVY,
		}
	} else if genuineDrop && slots.len() == snapLen {
		d.startReturnHome(scope, releasedID, visY-fromSlotY, relVY, reduced)
	} else if priorLifted && slots.len() == snapLen {
		d.startReturnHome(scope, releasedID, visY-fromSlotY, 0, reduced)
	}
}

func startWorkspaceDragPress(
	c *ui.Context,
	d *workspaceDragState,
	frame *workspaceDragFrame,
	units []ui.Element,
	treeRoot ui.Element,
	projects []WorkspaceProject,
	treeDisabled bool,
	o WorkspaceTreeOptions,
	pressedEntryIdx int,
	pressedSample workspaceDragSample,
) {
	var pressedEntry *workspaceDragEntry
	var pressedVisualBounds ui.Rect
	if pressedEntryIdx >= 0 {
		pressedEntry = &frame.entries[pressedEntryIdx]
		pressedVisualBounds = units[pressedEntryIdx].Bounds()
	} else {
		pressedEntry = &frame.pressedEntry
		pressedVisualBounds = pressedEntry.unitVisualBounds
		pressedSample = pressedEntry.sample
	}
	scope := workspaceDragScope{
		kind:        pressedEntry.kind,
		projectID:   pressedEntry.projectID,
		worktreeID:  pressedEntry.worktreeID,
		hasWorktree: pressedEntry.hasWorktree,
	}
	snap, curIdx, itemEligible := workspaceCaptureSiblingSnapshot(
		d.siblingSnapshot, projects, treeDisabled, o.ShowWorktrees,
		scope, pressedEntry.itemID,
	)
	if !itemEligible || curIdx < 0 || len(snap) <= 1 {
		clear(d.siblingSnapshot)
		d.siblingSnapshot = d.siblingSnapshot[:0]
		return
	}
	d.pressID = pressedEntry.nodeID
	d.pressAt = c.Now()
	d.preLifted = false
	d.scope = scope
	d.showWorktrees = o.ShowWorktrees
	d.virtual = frame.virtual
	d.siblingSnapshot = snap
	d.fromIndex = curIdx
	d.toIndex = curIdx
	d.rawDX = pressedSample.dx
	d.rawDY = pressedSample.dy
	d.lifted = false
	d.canceled = false
	d.suppressClickID = workspaceNodeID{}
	d.clearSuppressNext = false
	slotEntries := frame.entries
	var singleEntry [1]workspaceDragEntry
	if !frame.collectAll {
		singleEntry[0] = *pressedEntry
		slotEntries = singleEntry[:]
	}
	d.slots = workspaceComputeSlotModel(
		&d.slotScratch, &d.overrideScratch,
		projects, o.ShowWorktrees, scope, treeRoot, slotEntries, frame.virtual,
	)
	if d.slots.len() == len(snap) {
		_, ptrY, _ := treeRoot.PointerPosition()
		activeSlot := d.slots.slotAt(curIdx)
		visTop := workspaceRectVisualTop(treeRoot.Bounds(), pressedVisualBounds, activeSlot.y)
		grab := (ptrY - pressedSample.dy) - visTop
		d.grabOffsetY = max(4, min(grab, activeSlot.h-4))
		if uimath.Abs32(d.rawDY) >= workspaceDragThreshold {
			d.lift()
			d.updateLanding(curIdx, ptrY)
		} else if uimath.Abs32(d.rawDY) >= workspaceDragPreLiftTravel {
			d.preLifted = true
		} else {
			c.After(workspaceDragPreLiftHold)
		}
	}
	if !frame.collectAll {
		// Rebuild once so sibling poses seed immediately before lift.
		c.Invalidate()
	}
}
