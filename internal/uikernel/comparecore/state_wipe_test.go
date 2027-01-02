package comparecore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
)

const testSpringDur = 280 * time.Millisecond

func initStateAt(pos float64, mode comparecore.Interaction, edge comparecore.EdgeBehavior, rtl bool) comparecore.State {
	st := comparecore.NewState()
	f := st.BeginFrame(comparecore.FrameInput{RawPos: pos, InView: true})
	m := st.PlanMotion(f.Current, f.Reduced)
	st.FinishVisual(comparecore.VisualFinishInput{
		Target:     m.Target,
		RawShown:   m.Target,
		PosSettled: true,
		Reduced:    f.Reduced,
		Mode:       mode,
		Edge:       edge,
		RTL:        rtl,
	})
	st.RecordLastValue(pos)
	return st
}

func TestStateLifecycleRebindCutExternalWriteAndShortcuts(t *testing.T) {
	pos := 0.5
	st := initStateAt(pos, comparecore.SurfaceDrag, comparecore.EdgePeek, false)

	// Start dragging to preview 0.8 (uncommitted).
	if !st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 200}) {
		t.Fatal("primary PointerDown rejected")
	}
	if st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, Button: 1, X: 200}) {
		t.Fatal("secondary PointerDown should be ignored")
	}
	if st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: float32(math.NaN())}) {
		t.Fatal("NaN PointerDown should be rejected")
	}
	if !st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: 320}) {
		t.Fatal("primary PointerMove rejected")
	}
	if st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: float32(math.Inf(1))}) {
		t.Fatal("Inf PointerMove should be rejected")
	}
	if st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerEventKind(99)}) {
		t.Fatal("unknown pointer event kind should be ignored")
	}

	f := st.BeginFrame(comparecore.FrameInput{RawPos: pos, InView: true})
	edit := st.ResolvePointer(comparecore.PointerStepInput{
		RawPos:         pos,
		Current:        f.Current,
		Width:          400,
		Interaction:    comparecore.SurfaceDrag,
		SpringDuration: testSpringDur,
		DragDX:         120,
		HeldPrimary:    true,
	})
	if !edit.Pending || !edit.WriteValue || !edit.FireChange || edit.FireCommit {
		t.Fatalf("drag preview edit = %+v, want pending write+change without commit", edit)
	}
	if !st.PressActive() || !st.Dragging() {
		t.Fatalf("expected PressActive && Dragging, got active=%v dragging=%v", st.PressActive(), st.Dragging())
	}
	pos = edit.NextPos
	st.ApplyEdit(edit)
	// A subsequent non-pending hold frame (zero movement) must leave uncommitted drag state intact.
	holdNoOp := st.ResolvePointer(comparecore.PointerStepInput{
		RawPos:         pos,
		Current:        pos,
		Width:          400,
		Interaction:    comparecore.SurfaceDrag,
		SpringDuration: testSpringDur,
		DragDX:         0,
		HeldPrimary:    true,
	})
	if holdNoOp.Pending {
		t.Fatalf("stationary hold should not emit pending edit: %+v", holdNoOp)
	}
	// Motion during active drag jumps immediately.
	mp := st.PlanMotion(pos, false)
	if !mp.Jump {
		t.Fatalf("active drag should jump visual position, got %+v", mp)
	}
	st.RecordLastValue(pos)

	// Cut (disabled) rolls back uncommitted preview to dragOrigin (0.5) and rotates control key.
	cutFrame := st.BeginFrame(comparecore.FrameInput{RawPos: pos, InView: true, Disabled: true})
	if !cutFrame.Cut || !cutFrame.RotateControl || !cutFrame.RestorePos || cutFrame.RestoredPos != 0.5 {
		t.Fatalf("cut rollback frame = %+v, want RestorePos=true RestoredPos=0.5 RotateControl=true", cutFrame)
	}
	if !st.Cut() || st.PressActive() || st.Dragging() {
		t.Fatalf("cut should clear press/drag state: cut=%v active=%v dragging=%v", st.Cut(), st.PressActive(), st.Dragging())
	}
	pos = cutFrame.RestoredPos
	st.RecordLastValue(pos)

	// Uncut and test external write superseding active press.
	_ = st.BeginFrame(comparecore.FrameInput{RawPos: pos, InView: true})
	st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 200})
	_ = st.ResolvePointer(comparecore.PointerStepInput{
		RawPos: pos, Current: pos, Width: 400, HeldPrimary: true,
	})
	st.RecordLastValue(pos)

	pos = 0.25
	extFrame := st.BeginFrame(comparecore.FrameInput{RawPos: pos, InView: true})
	if !extFrame.RotateControl || st.PressActive() {
		t.Fatalf("external write during press should rotate control and clear press: frame=%+v active=%v", extFrame, st.PressActive())
	}
	mp = st.PlanMotion(extFrame.Current, extFrame.Reduced)
	if mp.Jump || mp.Kind != comparecore.MotionGlide {
		t.Fatalf("external write should glide smoothly, got %+v", mp)
	}
	st.RecordLastValue(pos)

	// Rebind jumps immediately and rotates control; a non-pending pointer poll
	// guarded by ed.Pending preserves the rebind jump.
	rebindFrame := st.BeginFrame(comparecore.FrameInput{RawPos: 0.9, BoundChanged: true, InView: true})
	if !rebindFrame.Rebound || !rebindFrame.RotateControl {
		t.Fatalf("rebind frame = %+v, want Rebound && RotateControl", rebindFrame)
	}
	if idle := st.ResolvePointer(comparecore.PointerStepInput{RawPos: 0.9, Current: rebindFrame.Current, Width: 400}); idle.Pending {
		t.Fatalf("post-rebind idle ResolvePointer should not be pending: %+v", idle)
	}
	mp = st.PlanMotion(rebindFrame.Current, rebindFrame.Reduced)
	if !mp.Jump {
		t.Fatalf("rebind should jump without gliding: %+v", mp)
	}

	// Keyboard stepping: fine, coarse, Home, End, ultra-fine precision, and repeat jump.
	next, changed := st.ApplyKeyStep(0.5, 1e-10, false, 0, false)
	if !changed || math.Abs(next-(0.5+1e-10)) > 1e-13 {
		t.Fatalf("ultra-fine step failed: next=%.14f changed=%v", next, changed)
	}
	// Non-repeat key uses MotionKey spring.
	fKey := st.BeginFrame(comparecore.FrameInput{RawPos: next, InView: true, Step: 0.1})
	if fKey.FineStep != 0.1 {
		t.Fatalf("FineStep = %v, want 0.1", fKey.FineStep)
	}
	if math.Abs(fKey.CoarseStep-0.3) > 1e-12 {
		t.Fatalf("CoarseStep = %v, want 0.3", fKey.CoarseStep)
	}
	if idle := st.ResolvePointer(comparecore.PointerStepInput{RawPos: next, Current: fKey.Current, Width: 400}); idle.Pending {
		t.Fatalf("idle ResolvePointer should not be pending: %+v", idle)
	}
	if mp := st.PlanMotion(fKey.Current, fKey.Reduced); mp.Jump || mp.Kind != comparecore.MotionKey {
		t.Fatalf("single key step should use MotionKey, got %+v", mp)
	}
	// Repeated key switches to immediate jump.
	next, changed = st.ApplyKeyStep(next, 0.05, false, 0, false)
	if !changed {
		t.Fatal("expected second key step to change position")
	}
	_ = st.BeginFrame(comparecore.FrameInput{RawPos: next, InView: true, ShortcutRepeated: true, Step: -1})
	if mp := st.PlanMotion(next, false); !mp.Jump {
		t.Fatalf("repeated shortcut should jump immediately, got %+v", mp)
	}
	// Home/End and no-op at edge.
	if end, ok := st.ApplyKeyStep(0.5, 0, true, 1, true); !ok || end != 1 {
		t.Fatalf("End jump = (%v, %v), want (1, true)", end, ok)
	}
	if _, ok := st.ApplyKeyStep(1, 0.05, false, 0, true); ok {
		t.Fatal("stepping past 1 should report changed=false")
	}
	// IEEE-754 drift near 0 and 1 snaps cleanly to exact endpoints.
	if z, ok := st.ApplyKeyStep(0.3, -0.3, false, 0, true); !ok || z != 0 {
		t.Fatalf("0.3 - 0.3 = (%v, %v), want (0, true)", z, ok)
	}
	if one, ok := st.ApplyKeyStep(0.7, 0.3, false, 0, true); !ok || one != 1 {
		t.Fatalf("0.7 + 0.3 = (%v, %v), want (1, true)", one, ok)
	}
	// NaN delta is a safe no-op.
	if same, ok := st.ApplyKeyStep(0.4, math.NaN(), false, 0, true); ok || same != 0.4 {
		t.Fatalf("NaN delta = (%v, %v), want (0.4, false)", same, ok)
	}
}

func TestStatePointerFlickCancelClickAndDoubleClick(t *testing.T) {
	// 1. Fast flick right (LTR) -> target 1.0 with MotionFlick velocity.
	pos := 0.5
	st := initStateAt(pos, comparecore.SurfaceDrag, comparecore.EdgePeek, false)
	st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 200})
	st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: 280})
	dragEdit := st.ResolvePointer(comparecore.PointerStepInput{
		RawPos: pos, Current: pos, Width: 400, DragDX: 80, HeldPrimary: true, SpringDuration: testSpringDur,
	})
	pos = dragEdit.NextPos
	st.ApplyEdit(dragEdit)
	st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: 280})
	release := comparecore.PointerStepInput{
		RawPos: pos, Current: pos, Width: 400, DragVX: 1200, DragEnded: true, SpringDuration: testSpringDur,
	}
	reduced := st
	flickEdit := st.ResolvePointer(release)
	if !flickEdit.Pending || !flickEdit.WriteValue || flickEdit.NextPos != 1 || !flickEdit.FireChange || !flickEdit.FireCommit {
		t.Fatalf("LTR flick right edit = %+v", flickEdit)
	}
	st.ApplyEdit(flickEdit)
	mp := st.PlanMotion(1, false)
	if mp.Jump || mp.Kind != comparecore.MotionFlick || !mp.UseFlickVel || mp.FlickVel <= 0 || mp.FlickVel > 12 {
		t.Fatalf("flick motion plan = %+v, want positive bounded velocity", mp)
	}
	// Velocity is consumed once.
	mp2 := st.PlanMotion(1, false)
	if mp2.UseFlickVel {
		t.Fatalf("flick velocity should only be emitted once, got %+v", mp2)
	}

	// A callback can turn reduced motion off between release and planning.
	release.Reduced = true
	instant := reduced.ResolvePointer(release)
	reduced.ApplyEdit(instant)
	if plan := reduced.PlanMotion(instant.NextPos, false); !plan.Jump || plan.Target != 1 {
		t.Fatalf("reduced flick plan = %+v, want an immediate jump to 1", plan)
	}

	// 2. RTL flick leftward reveals Before (target 1.0) and flick back to drag origin
	// fires OnChange without OnCommit.
	pos = 1.0
	stRTL := initStateAt(pos, comparecore.SurfaceDrag, comparecore.EdgePeek, true)
	stRTL.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 20})
	stRTL.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: 140})
	e1 := stRTL.ResolvePointer(comparecore.PointerStepInput{
		RawPos: pos, Current: pos, Width: 400, RTL: true, DragDX: 120, HeldPrimary: true, SpringDuration: testSpringDur,
	})
	pos = e1.NextPos
	stRTL.ApplyEdit(e1)
	stRTL.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: 140})
	// Flick left (vx < 0) in RTL => vPos > 0 => target 1.0 (same as origin 1.0, different from pos).
	e2 := stRTL.ResolvePointer(comparecore.PointerStepInput{
		RawPos: pos, Current: pos, Width: 400, RTL: true, DragVX: -1000, DragEnded: true, SpringDuration: testSpringDur,
	})
	if !e2.Pending || !e2.FireChange || e2.FireCommit || e2.NextPos != 1.0 {
		t.Fatalf("RTL flick back to origin = %+v, want FireChange=true FireCommit=false NextPos=1", e2)
	}

	// 3. Slow drag returning back to origin produces no commit; slow drag ending away commits.
	pos = 0.5
	stSlow := initStateAt(pos, comparecore.SurfaceDrag, comparecore.EdgePeek, false)
	stSlow.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 200})
	stSlow.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: 260})
	_ = stSlow.ResolvePointer(comparecore.PointerStepInput{RawPos: pos, Current: pos, Width: 400, DragDX: 60, HeldPrimary: true})
	// Release without updating pos -> current == origin -> no commit.
	stSlow.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: 200})
	if noOp := stSlow.ResolvePointer(comparecore.PointerStepInput{RawPos: pos, Current: pos, Width: 400, DisableFlick: true}); noOp.Pending {
		t.Fatalf("slow drag back to origin should not commit: %+v", noOp)
	}

	// 4. PressCanceled restores drag origin when moved and clears when unchanged.
	stCancel := initStateAt(0.5, comparecore.SurfaceDrag, comparecore.EdgePeek, false)
	stCancel.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 200})
	stCancel.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: 300})
	ed := stCancel.ResolvePointer(comparecore.PointerStepInput{RawPos: 0.5, Current: 0.5, Width: 400, DragDX: 100, HeldPrimary: true})
	stCancel.ApplyEdit(ed)
	stCancel.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, Canceled: true})
	rev := stCancel.ResolvePointer(comparecore.PointerStepInput{RawPos: ed.NextPos, Current: ed.NextPos, Width: 400, PressCanceled: true})
	if !rev.Pending || !rev.WriteValue || rev.NextPos != 0.5 || !rev.FireChange || rev.FireCommit {
		t.Fatalf("PressCanceled revert = %+v, want NextPos=0.5 FireChange=true FireCommit=false", rev)
	}

	// 5. Sub-frame click glide & HandleOnly double-click reset + suppressUntilUp.
	stClick := initStateAt(0.8, comparecore.SurfaceDrag, comparecore.EdgePeek, false)
	stClick.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 100, Clicks: 1})
	stClick.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: 100, Clicks: 1})
	cEdit := stClick.ResolvePointer(comparecore.PointerStepInput{RawPos: 0.8, Current: 0.8, Width: 400})
	if !cEdit.Pending || math.Abs(cEdit.NextPos-0.25) > 1e-6 || !cEdit.FireCommit {
		t.Fatalf("sub-frame surface click = %+v, want NextPos=0.25", cEdit)
	}

	// Double-click held primary on HandleOnly resets to 0.5 and suppresses drag until release.
	stDbl := initStateAt(0.8, comparecore.HandleOnly, comparecore.EdgePeek, false)
	stDbl.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 320, Clicks: 2})
	dblEdit := stDbl.ResolvePointer(comparecore.PointerStepInput{
		RawPos: 0.8, Current: 0.8, Width: 400, Interaction: comparecore.HandleOnly, HeldPrimary: true,
	})
	if !dblEdit.Pending || dblEdit.NextPos != 0.5 || !dblEdit.FireCommit {
		t.Fatalf("double-click reset edit = %+v, want NextPos=0.5", dblEdit)
	}
	// While still held, drag moves are suppressed.
	if sup := stDbl.ResolvePointer(comparecore.PointerStepInput{
		RawPos: 0.5, Current: 0.5, Width: 400, Interaction: comparecore.HandleOnly, DragDX: 50, HeldPrimary: true,
	}); sup.Pending {
		t.Fatalf("drag should stay suppressed until release: %+v", sup)
	}
	// Release after suppressed double-click should be no-op.
	stDbl.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: 320, Clicks: 2})
	if rel := stDbl.ResolvePointer(comparecore.PointerStepInput{
		RawPos: 0.5, Current: 0.5, Width: 400, Interaction: comparecore.HandleOnly,
	}); rel.Pending {
		t.Fatalf("release after suppressed double-click should be no-op: %+v", rel)
	}

	// 6. Held double-click when already at defaultPosition (0.5) returns no-op.
	stDblAtDef := initStateAt(0.5, comparecore.HandleOnly, comparecore.EdgePeek, false)
	stDblAtDef.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 200, Clicks: 2})
	if ed := stDblAtDef.ResolvePointer(comparecore.PointerStepInput{
		RawPos: 0.5, Current: 0.5, Width: 400, Interaction: comparecore.HandleOnly, HeldPrimary: true,
	}); ed.Pending {
		t.Fatalf("double-click already at 0.5 should not emit edit: %+v", ed)
	}

	// 7. Sub-frame double-click on HandleOnly resets to 0.5, and second double-click at 0.5 is no-op.
	stSubDbl := initStateAt(0.8, comparecore.HandleOnly, comparecore.EdgePeek, false)
	stSubDbl.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 320, Clicks: 2})
	stSubDbl.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: float32(math.NaN()), Clicks: 2})
	if ed := stSubDbl.ResolvePointer(comparecore.PointerStepInput{
		RawPos: 0.8, Current: 0.8, Width: 400, Interaction: comparecore.HandleOnly,
	}); !ed.Pending || ed.NextPos != 0.5 || !ed.FireCommit {
		t.Fatalf("sub-frame HandleOnly double-click = %+v, want NextPos=0.5", ed)
	}
	stSubDbl.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 200, Clicks: 2})
	stSubDbl.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: 200, Clicks: 2})
	if ed := stSubDbl.ResolvePointer(comparecore.PointerStepInput{
		RawPos: 0.5, Current: 0.5, Width: 400, Interaction: comparecore.HandleOnly,
	}); ed.Pending {
		t.Fatalf("sub-frame HandleOnly double-click at 0.5 should be no-op: %+v", ed)
	}

	// 8. Held press without drag movement then release triggers click glide (or no-op without PointerUp).
	stTap := initStateAt(0.5, comparecore.SurfaceDrag, comparecore.EdgePeek, false)
	stTap.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 100, Clicks: 1})
	_ = stTap.ResolvePointer(comparecore.PointerStepInput{RawPos: 0.5, Current: 0.5, Width: 400, HeldPrimary: true})
	stTap.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: 100, Clicks: 1})
	if ed := stTap.ResolvePointer(comparecore.PointerStepInput{RawPos: 0.5, Current: 0.5, Width: 400}); !ed.Pending || math.Abs(ed.NextPos-0.25) > 1e-6 {
		t.Fatalf("held tap release click = %+v, want NextPos=0.25", ed)
	}
	// Release without PointerUp when pressActive was active (no move) is no-op.
	_ = stTap.ResolvePointer(comparecore.PointerStepInput{RawPos: 0.25, Current: 0.25, Width: 400, HeldPrimary: true})
	if ed := stTap.ResolvePointer(comparecore.PointerStepInput{RawPos: 0.25, Current: 0.25, Width: 400}); ed.Pending {
		t.Fatalf("release without PointerUp should be no-op: %+v", ed)
	}

	// 9. Fast leftward flick in LTR clamps negative velocity and targets 0.0;
	// flick already at 0.0 from origin 0.0 is a clean no-op.
	stLeft := initStateAt(0.5, comparecore.SurfaceDrag, comparecore.EdgePeek, false)
	stLeft.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 200})
	stLeft.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: 120})
	dL := stLeft.ResolvePointer(comparecore.PointerStepInput{RawPos: 0.5, Current: 0.5, Width: 400, DragDX: -80, HeldPrimary: true})
	stLeft.ApplyEdit(dL)
	stLeft.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: 120})
	fL := stLeft.ResolvePointer(comparecore.PointerStepInput{
		RawPos: dL.NextPos, Current: dL.NextPos, Width: 400, DragVX: -12000, DragEnded: true, SpringDuration: testSpringDur,
	})
	if !fL.Pending || fL.NextPos != 0 || !fL.FireChange || !fL.FireCommit {
		t.Fatalf("LTR leftward flick edit = %+v, want NextPos=0", fL)
	}
	stLeft.ApplyEdit(fL)
	if mpL := stLeft.PlanMotion(0, false); mpL.Kind != comparecore.MotionFlick || mpL.FlickVel >= 0 || mpL.FlickVel < -12 {
		t.Fatalf("leftward flick motion plan = %+v, want negative clamped velocity", mpL)
	}
	// Flick already resting at edge 0 with origin 0 -> neither changed nor committed.
	stAtZero := initStateAt(0, comparecore.SurfaceDrag, comparecore.EdgePeek, false)
	stAtZero.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 0})
	stAtZero.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: -20})
	_ = stAtZero.ResolvePointer(comparecore.PointerStepInput{RawPos: 0, Current: 0, Width: 400, DragDX: -20, HeldPrimary: true})
	stAtZero.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: -20})
	if ed := stAtZero.ResolvePointer(comparecore.PointerStepInput{
		RawPos: 0, Current: 0, Width: 400, DragVX: -1000, DragEnded: true, SpringDuration: testSpringDur,
	}); ed.Pending {
		t.Fatalf("flick already at origin edge 0 should be no-op: %+v", ed)
	}

	// 10. Slow drag moving away from origin commits without writing value again;
	// PressCanceled when already back at origin clears uncommitted without edit.
	stCommit := initStateAt(0.5, comparecore.SurfaceDrag, comparecore.EdgePeek, false)
	stCommit.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 200})
	stCommit.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: 280})
	edC := stCommit.ResolvePointer(comparecore.PointerStepInput{RawPos: 0.5, Current: 0.5, Width: 400, DragDX: 80, HeldPrimary: true})
	stCommit.ApplyEdit(edC)
	stCommit.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: 280})
	if rel := stCommit.ResolvePointer(comparecore.PointerStepInput{
		RawPos: edC.NextPos, Current: edC.NextPos, Width: 400, DisableFlick: true,
	}); !rel.Pending || rel.WriteValue || !rel.FireCommit {
		t.Fatalf("slow drag commit = %+v, want Pending=true WriteValue=false FireCommit=true", rel)
	}
	stCancelSame := initStateAt(0.5, comparecore.SurfaceDrag, comparecore.EdgePeek, false)
	stCancelSame.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 200})
	stCancelSame.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: 200})
	_ = stCancelSame.ResolvePointer(comparecore.PointerStepInput{RawPos: 0.5, Current: 0.5, Width: 400, DragDX: 10, HeldPrimary: true})
	if rev := stCancelSame.ResolvePointer(comparecore.PointerStepInput{RawPos: 0.5, Current: 0.5, Width: 400, PressCanceled: true}); rev.Pending {
		t.Fatalf("PressCanceled already at dragOrigin should not emit edit: %+v", rev)
	}
}

func TestStateHitTestAndRailHidden(t *testing.T) {
	r := comparecore.Rect{X: 10, Y: 20, W: 400, H: 200}

	// SurfaceDrag hits anywhere inside valid bounds when enabled.
	stSurf := initStateAt(0.5, comparecore.SurfaceDrag, comparecore.EdgePeek, false)
	if !stSurf.HitTest(20, 30, r) {
		t.Fatal("SurfaceDrag should hit valid point")
	}
	if stSurf.HitTest(float32(math.NaN()), 30, r) || stSurf.HitTest(20, 30, comparecore.Rect{W: 0, H: 10}) {
		t.Fatal("HitTest should reject NaN point and empty bounds")
	}

	// HandleOnly at mid-split hits within ±16 DIP of dividerX (10 + 200 = 210).
	stMid := initStateAt(0.5, comparecore.HandleOnly, comparecore.EdgePeek, false)
	if !stMid.HitTest(210, 40, r) || !stMid.HitTest(226, 40, r) || stMid.HitTest(230, 40, r) {
		t.Fatal("HandleOnly mid hit band mismatch")
	}

	// HandleOnly + EdgePeek docked at 1.0 (right edge in LTR): only centered right 20x68 band hits.
	stPeek := initStateAt(1.0, comparecore.HandleOnly, comparecore.EdgePeek, false)
	if !stPeek.HitTest(405, 120, r) {
		t.Fatal("EdgePeek centered right grab tab should hit")
	}
	if stPeek.HitTest(405, 30, r) || stPeek.HitTest(350, 120, r) {
		t.Fatal("EdgePeek outside corner or away from edge should pass through")
	}
	// Docked at 0.0 (left edge in LTR): centered left 20px band hits.
	stPeekLeft := initStateAt(0.0, comparecore.HandleOnly, comparecore.EdgePeek, false)
	if !stPeekLeft.HitTest(18, 120, r) || stPeekLeft.HitTest(40, 120, r) {
		t.Fatal("EdgePeek left edge grab tab mismatch")
	}

	// HandleOnly + EdgeHide docked and settled hides rail and passes all pointer events through.
	stHide := initStateAt(1.0, comparecore.HandleOnly, comparecore.EdgeHide, false)
	if stHide.HitTest(405, 120, r) {
		t.Fatal("HandleOnly+EdgeHide settled at edge should pass pointer events through")
	}
	// Disabled state always returns false on HitTest.
	stDis := initStateAt(0.5, comparecore.SurfaceDrag, comparecore.EdgePeek, false)
	res := stDis.FinishVisual(comparecore.VisualFinishInput{
		Target: 0.5, RawShown: 0.5, PosSettled: true, Mode: comparecore.SurfaceDrag, Disabled: true,
	})
	if res.RailHidden || stDis.HitTest(200, 100, r) {
		t.Fatalf("disabled HitTest should return false, res=%+v", res)
	}
}

func TestWipeStateTransitionsAndLateDisableRecovery(t *testing.T) {
	var w comparecore.WipeState
	defDur := 260 * time.Millisecond

	// Frame 1: initial mount jumps immediately to Before (1).
	p1 := w.BeginFrame(comparecore.WipeFrameInput{
		Active: comparecore.Before, Visible: true, DefaultDur: defDur,
	})
	if p1.Action != comparecore.WipeJump || p1.Target != 1 {
		t.Fatalf("initial mount plan = %+v, want WipeJump to 1", p1)
	}
	if shown := w.FinishJump(1); shown != 1 {
		t.Fatalf("FinishJump(1) = %v, want 1", shown)
	}
	w.ObservePaint(1, true) // late ancestor Disabled(true)
	if !w.PaintDisabled() {
		t.Fatal("ObservePaint(true) did not record PaintDisabled")
	}

	// Frame 2: switch to After while late-disabled holds at Target=0 without disturbing channelVal=1.
	p2 := w.BeginFrame(comparecore.WipeFrameInput{
		Active: comparecore.After, Visible: true, DefaultDur: defDur,
	})
	if p2.Action != comparecore.WipeHoldDisabled || p2.Target != 0 {
		t.Fatalf("late-disabled plan = %+v, want WipeHoldDisabled to 0", p2)
	}
	w.ObservePaint(0, true)

	// Frame 3 (pass 1): ancestor re-enables on same frame pane switches back to Before.
	p3a := w.BeginFrame(comparecore.WipeFrameInput{
		Active: comparecore.Before, Visible: true, DefaultDur: defDur,
	})
	if p3a.Action != comparecore.WipeHoldDisabled || p3a.Target != 1 {
		t.Fatalf("same-frame re-enable pass 1 = %+v, want WipeHoldDisabled", p3a)
	}
	w.ObservePaint(1, false) // detects re-enable, preserves paintedShown=0, sets resumed=true
	if w.PaintDisabled() {
		t.Fatal("ObservePaint(false) did not clear PaintDisabled")
	}

	// Frame 3 (pass 2): rebuild animates with PreJump=0 and positive Velocity=1e-6 toward Target=1.
	p3b := w.BeginFrame(comparecore.WipeFrameInput{
		Active: comparecore.Before, Visible: true, Duration: 0, DefaultDur: defDur,
	})
	if p3b.Action != comparecore.WipeAnimate || !p3b.PreJump || p3b.PreJumpValue != 0 || p3b.Velocity <= 0 || p3b.Duration != defDur {
		t.Fatalf("resumed sweep plan = %+v, want WipeAnimate PreJump=0 Vel>0 Dur=%v", p3b, defDur)
	}
	shown, drawSweep := w.FinishAnimate(0.45, p3b.Target, false)
	if shown != 0.45 || !drawSweep {
		t.Fatalf("mid-sweep FinishAnimate = (%v, %v), want (0.45, true)", shown, drawSweep)
	}
	w.ObservePaint(shown, false)

	// Reverse direction and test negative Velocity=-1e-6 on resume from 0.45 toward 0.
	w.ObservePaint(shown, true)
	_ = w.BeginFrame(comparecore.WipeFrameInput{Active: comparecore.After, Visible: true, DefaultDur: defDur})
	w.ObservePaint(0, false)
	pRev := w.BeginFrame(comparecore.WipeFrameInput{
		Active: comparecore.After, Visible: true, Duration: 150 * time.Millisecond, DefaultDur: defDur,
	})
	// channelVal == paintedShown == 0.45 here so no PreJump needed, duration honors override.
	if pRev.Action != comparecore.WipeAnimate || pRev.PreJump || pRev.Duration != 150*time.Millisecond {
		t.Fatalf("custom duration animate plan = %+v", pRev)
	}
	// Now desync channelVal (0) vs paintedShown (1) and resume downward toward 0 -> Velocity < 0.
	settledShown, sweepAfter := w.FinishAnimate(0.01, 0, true)
	if settledShown != 0 || sweepAfter {
		t.Fatalf("settled FinishAnimate = (%v, %v), want (0, false)", settledShown, sweepAfter)
	}
	w.ObservePaint(1, true)
	w.ObservePaint(0, false)
	pDown := w.BeginFrame(comparecore.WipeFrameInput{Active: comparecore.After, Visible: true, DefaultDur: -time.Second})
	if !pDown.PreJump || pDown.PreJumpValue != 1 || pDown.Velocity >= 0 || pDown.Duration != 0 {
		t.Fatalf("downward resume plan = %+v, want PreJump=1 Vel<0 Dur=0", pDown)
	}

	// DisabledNow clears resumed and jumps immediately.
	pDis := w.BeginFrame(comparecore.WipeFrameInput{
		Active: comparecore.Before, Visible: true, DisabledNow: true, DefaultDur: defDur,
	})
	if pDis.Action != comparecore.WipeJump || !w.PaintDisabled() {
		t.Fatalf("DisabledNow plan = %+v PaintDisabled=%v", pDis, w.PaintDisabled())
	}
}

func TestDragReleaseAppliesReleaseCoordinate(t *testing.T) {
	runCase := func(t *testing.T, rtl bool, pressX, moveX, releaseX, wantMove, wantFinal float64, wantCommit bool) {
		t.Helper()
		pos := 0.5
		st := initStateAt(pos, comparecore.HandleOnly, comparecore.EdgePeek, rtl)

		if !st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: float32(pressX), Y: 80}) {
			t.Fatal("PointerDown rejected")
		}
		f0 := st.BeginFrame(comparecore.FrameInput{RawPos: pos, InView: true})
		_ = st.ResolvePointer(comparecore.PointerStepInput{
			RawPos: pos, Current: f0.Current, Width: 400, Height: 160, RTL: rtl,
			Interaction: comparecore.HandleOnly, DisableFlick: true, HeldPrimary: true,
		})

		if !st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: float32(moveX), Y: 80}) {
			t.Fatal("PointerMove rejected")
		}
		f1 := st.BeginFrame(comparecore.FrameInput{RawPos: pos, InView: true})
		eMove := st.ResolvePointer(comparecore.PointerStepInput{
			RawPos: pos, Current: f1.Current, Width: 400, Height: 160, RTL: rtl,
			Interaction: comparecore.HandleOnly, DisableFlick: true, HeldPrimary: true,
			DragDX: float32(moveX - pressX),
		})
		if !eMove.Pending || !eMove.WriteValue || math.Abs(eMove.NextPos-wantMove) > 1e-6 {
			t.Fatalf("move edit = %+v, want NextPos=%.4f", eMove, wantMove)
		}
		st.ApplyEdit(eMove)
		pos = eMove.NextPos
		st.FinishVisual(comparecore.VisualFinishInput{
			Target: float32(pos), LogicalPos: pos, HasLogicalPos: true,
			RawShown: float32(pos), PosSettled: true,
			Mode: comparecore.HandleOnly, Edge: comparecore.EdgePeek, RTL: rtl,
		})
		st.RecordLastValue(pos)

		// Release at a distinct coordinate without an intervening Move.
		st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: float32(releaseX), Y: 80})
		f2 := st.BeginFrame(comparecore.FrameInput{RawPos: pos, InView: true})
		eUp := st.ResolvePointer(comparecore.PointerStepInput{
			RawPos: pos, Current: f2.Current, Width: 400, Height: 160, RTL: rtl,
			Interaction: comparecore.HandleOnly, DisableFlick: true, HeldPrimary: false, DragEnded: true,
		})
		if wantCommit != eUp.FireCommit {
			t.Fatalf("release FireCommit=%v, want %v (edit=%+v)", eUp.FireCommit, wantCommit, eUp)
		}
		if eUp.WriteValue {
			pos = eUp.NextPos
		}
		if math.Abs(pos-wantFinal) > 1e-6 {
			t.Fatalf("final pos=%.4f, want %.4f (edit=%+v)", pos, wantFinal, eUp)
		}
		if wantFinal != wantMove && (!eUp.Pending || !eUp.WriteValue || !eUp.FireChange) {
			t.Fatalf("distinct release coordinate should write & notify OnChange: edit=%+v", eUp)
		}
	}

	t.Run("ltr-release-further", func(t *testing.T) {
		runCase(t, false, 200, 240, 280, 0.6, 0.7, true)
	})
	t.Run("ltr-release-back-to-origin", func(t *testing.T) {
		runCase(t, false, 200, 240, 200, 0.6, 0.5, false)
	})
	t.Run("ltr-offcenter-grab", func(t *testing.T) {
		// Divider at 200, grab handle 10px right (210): move to 250 -> 240 (0.6), release at 290 -> 280 (0.7).
		runCase(t, false, 210, 250, 290, 0.6, 0.7, true)
	})
	t.Run("rtl-release-further", func(t *testing.T) {
		// RTL: 200->0.5, move left to 160->0.6, release left at 120->0.7.
		runCase(t, true, 200, 160, 120, 0.6, 0.7, true)
	})
}

func TestHitTestCoversClampedHandleAndVisibleEdgePeek(t *testing.T) {
	// Near-edge clamped center handle on 400x200 at shown=0.02:
	// LTR: divX=8, handle center clamped to 16 (covers x=2..30, y=86..114).
	r400 := comparecore.Rect{X: 0, Y: 0, W: 400, H: 200}
	stLTR := initStateAt(0.02, comparecore.HandleOnly, comparecore.EdgePeek, false)
	if !stLTR.HitTest(28, 100, r400) {
		t.Fatal("LTR near-edge visible handle at (28,100) missed HitTest")
	}
	if stLTR.HitTest(28, 20, r400) {
		t.Fatal("LTR corner control at (28,20) should not be blocked by handle hit box")
	}

	stRTL := initStateAt(0.02, comparecore.HandleOnly, comparecore.EdgePeek, true)
	if !stRTL.HitTest(372, 100, r400) {
		t.Fatal("RTL near-edge visible handle at (372,100) missed HitTest")
	}
	if stRTL.HitTest(372, 20, r400) {
		t.Fatal("RTL corner control at (372,20) should not be blocked by handle hit box")
	}

	// Wide container 3000x200 at shown=0.01: edge peek tab is ~74% opaque at x=2..8, y=78..122.
	r3000 := comparecore.Rect{X: 0, Y: 0, W: 3000, H: 200}
	stWideLTR := initStateAt(0.01, comparecore.HandleOnly, comparecore.EdgePeek, false)
	if !stWideLTR.HitTest(5, 100, r3000) {
		t.Fatal("LTR wide visible edge peek tab at (5,100) missed HitTest")
	}
	if stWideLTR.HitTest(5, 20, r3000) {
		t.Fatal("LTR wide corner at (5,20) should not be blocked by edge peek hit box")
	}

	stWideRTL := initStateAt(0.01, comparecore.HandleOnly, comparecore.EdgePeek, true)
	if !stWideRTL.HitTest(2995, 100, r3000) {
		t.Fatal("RTL wide visible edge peek tab at (2995,100) missed HitTest")
	}
	if stWideRTL.HitTest(2995, 20, r3000) {
		t.Fatal("RTL wide corner at (2995,20) should not be blocked by edge peek hit box")
	}
}

func TestEdgeHideVisualAndHitConsistency(t *testing.T) {
	r := comparecore.Rect{X: 0, Y: 0, W: 400, H: 200}
	for _, rtl := range []bool{false, true} {
		// Exact edges 0 and 1: both visually hidden and pass-through.
		for _, edgePos := range []float64{0, 1} {
			st := initStateAt(edgePos, comparecore.HandleOnly, comparecore.EdgeHide, rtl)
			vis := st.FinishVisual(comparecore.VisualFinishInput{
				Target: float32(edgePos), LogicalPos: edgePos, HasLogicalPos: true,
				RawShown: float32(edgePos), PosSettled: true,
				Mode: comparecore.HandleOnly, Edge: comparecore.EdgeHide, RTL: rtl,
			})
			lay := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
				Bounds: r, Shown: vis.Shown, RTL: rtl, Edge: comparecore.EdgeHide,
				HandleOnly: true, RailHidden: vis.RailHidden,
			})
			if !vis.RailHidden || st.HitTest(5, 50, r) || st.HitTest(395, 50, r) {
				t.Fatalf("rtl=%v edgePos=%v expected RailHidden and pass-through, vis=%+v", rtl, edgePos, vis)
			}
			if lay.Line.Visible || lay.Handle.Visible {
				t.Fatalf("rtl=%v edgePos=%v expected hidden divider layout, got %+v", rtl, edgePos, lay)
			}
		}

		// Near-edge non-zero positions (0.00051, 0.99949): visual layout and input must agree
		// (never an invisible divider that still intercepts pointer hits).
		for _, pos := range []float64{0.00051, 0.99949} {
			st := initStateAt(pos, comparecore.HandleOnly, comparecore.EdgeHide, rtl)
			vis := st.FinishVisual(comparecore.VisualFinishInput{
				Target: float32(pos), LogicalPos: pos, HasLogicalPos: true,
				RawShown: float32(pos), PosSettled: true,
				Mode: comparecore.HandleOnly, Edge: comparecore.EdgeHide, RTL: rtl,
			})
			lay := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
				Bounds: r, Shown: vis.Shown, RTL: rtl, Edge: comparecore.EdgeHide,
				HandleOnly: true, RailHidden: vis.RailHidden,
			})
			visuallyHidden := !lay.Line.Visible && !lay.Handle.Visible
			hit := st.HitTest(5, 50, r) || st.HitTest(395, 50, r)
			if visuallyHidden && (!vis.RailHidden || hit) {
				t.Fatalf("rtl=%v pos=%v divider is invisible yet blocks input: RailHidden=%v hit=%v lay=%+v",
					rtl, pos, vis.RailHidden, hit, lay)
			}
			if !visuallyHidden && vis.RailHidden {
				t.Fatalf("rtl=%v pos=%v divider is visible yet RailHidden=true", rtl, pos)
			}
		}
	}
}

func TestUnsettledEdgeHide(t *testing.T) {
	st := initStateAt(0.5, comparecore.HandleOnly, comparecore.EdgeHide, false)
	vis := st.FinishVisual(comparecore.VisualFinishInput{Target: 0, RawShown: .00051, Mode: comparecore.HandleOnly, Edge: comparecore.EdgeHide})
	r := comparecore.Rect{W: 400, H: 200}
	lay := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{Bounds: r, Shown: vis.Shown, Edge: comparecore.EdgeHide, HandleOnly: true, RailHidden: vis.RailHidden})
	if !lay.Line.Visible && st.HitTest(5, 50, r) {
		t.Fatal("transparent rail still intercepts pointer")
	}
}

func TestReleaseDiscardsVelocityFromOldCoordinates(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		st := initStateAt(.5, comparecore.HandleOnly, comparecore.EdgePeek, false)
		st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 200})
		st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: 280})
		drag := st.ResolvePointer(comparecore.PointerStepInput{RawPos: .5, Current: .5, Width: 400, DragDX: 80, HeldPrimary: true, Interaction: comparecore.HandleOnly})
		st.ApplyEdit(drag)
		st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: 280})
		width := float32(560)
		if rtl {
			width = 400
		}
		release := st.ResolvePointer(comparecore.PointerStepInput{RawPos: drag.NextPos, Current: drag.NextPos, Width: width, RTL: rtl, DragVX: 1800, DragEnded: true, Interaction: comparecore.HandleOnly})
		if release.WriteValue || !release.FireCommit || release.NextPos != .7 {
			t.Errorf("width=%v RTL=%v release=%+v", width, rtl, release)
		}
	}
}

func TestSurfaceDragEdgeHideFades(t *testing.T) {
	for _, shown := range []float32{.005, .995} {
		lay := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{Bounds: comparecore.Rect{W: 400, H: 160}, Shown: shown, Edge: comparecore.EdgeHide})
		if alpha := lay.Line.Alpha; alpha <= 0 || alpha >= .25 || alpha != lay.Handle.Alpha {
			t.Errorf("shown %v: line alpha %v, handle alpha %v", shown, alpha, lay.Handle.Alpha)
		}
	}
}

func TestCancelAndCutPreserveRawOriginWhileNormalReleaseClamps(t *testing.T) {
	cases := []struct {
		origin    float64
		wantShown float64
	}{
		{-14, 0},
		{16, 1},
		{math.NaN(), 0.5},
		{math.Inf(-1), 0},
		{math.Inf(1), 1},
	}

	for _, tc := range cases {
		initPos := tc.origin
		// PressCanceled restores exact raw origin without committing; PlanMotion clamps target.
		st := initStateAt(initPos, comparecore.SurfaceDrag, comparecore.EdgePeek, true)
		f1 := st.BeginFrame(comparecore.FrameInput{RawPos: initPos, InView: true, Step: 0.05})
		st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 10, Clicks: 1})
		st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: 790})
		ed1 := st.ResolvePointer(comparecore.PointerStepInput{
			RawPos: initPos, Current: f1.Current, Width: 800, RTL: true, Reduced: true,
			Interaction: comparecore.SurfaceDrag, DisableFlick: true, SpringDuration: 1,
			DragDX: 780, HeldPrimary: true,
		})
		if !ed1.Pending || !ed1.WriteValue || ed1.NextPos < 0 || ed1.NextPos > 1 || math.IsNaN(ed1.NextPos) {
			t.Fatalf("origin=%v drag preview edit = %+v", initPos, ed1)
		}
		st.ApplyEdit(ed1)
		st.RecordLastValue(ed1.NextPos)

		f2 := st.BeginFrame(comparecore.FrameInput{RawPos: ed1.NextPos, InView: true, Reduced: true})
		st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: 790, Canceled: true})
		ed2 := st.ResolvePointer(comparecore.PointerStepInput{
			RawPos: ed1.NextPos, Current: f2.Current, Width: 800, RTL: true, Reduced: true,
			Interaction: comparecore.SurfaceDrag, DisableFlick: true, SpringDuration: 1,
			PressCanceled: true, DragVX: 500, DragEnded: true,
		})
		if !ed2.Pending || !ed2.WriteValue || !ed2.FireChange || ed2.FireCommit || !comparecore.SameFloat(ed2.NextPos, initPos) {
			t.Fatalf("origin=%v cancel edit = %+v, want restore to %v", initPos, ed2, initPos)
		}
		st.ApplyEdit(ed2)
		mp := st.PlanMotion(ed2.NextPos, true)
		if mp.Target != float32(tc.wantShown) {
			t.Fatalf("origin=%v PlanMotion target = %v, want %v", initPos, mp.Target, float32(tc.wantShown))
		}

		// Cut restores exact raw origin in RestoredPos while setting Current to the clamped origin.
		stCut := initStateAt(initPos, comparecore.SurfaceDrag, comparecore.EdgePeek, false)
		fc1 := stCut.BeginFrame(comparecore.FrameInput{RawPos: initPos, InView: true})
		stCut.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 10})
		stCut.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: 300})
		edc := stCut.ResolvePointer(comparecore.PointerStepInput{
			RawPos: initPos, Current: fc1.Current, Width: 800, DragDX: 290, HeldPrimary: true,
		})
		stCut.ApplyEdit(edc)
		stCut.RecordLastValue(edc.NextPos)

		fc2 := stCut.BeginFrame(comparecore.FrameInput{RawPos: edc.NextPos, InView: true, Disabled: true})
		if !fc2.Cut || !fc2.RestorePos || !comparecore.SameFloat(fc2.RestoredPos, initPos) {
			t.Fatalf("origin=%v cut frame = %+v, want RestoredPos=%v", initPos, fc2, initPos)
		}
		if fc2.Current != tc.wantShown {
			t.Fatalf("origin=%v cut Current = %v, want %v", initPos, fc2.Current, tc.wantShown)
		}

		// Normal non-canceled release always emits clamped finite NextPos in [0,1].
		stRel := initStateAt(initPos, comparecore.SurfaceDrag, comparecore.EdgePeek, false)
		fr1 := stRel.BeginFrame(comparecore.FrameInput{RawPos: initPos, InView: true})
		stRel.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 10})
		stRel.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: 300})
		edr1 := stRel.ResolvePointer(comparecore.PointerStepInput{
			RawPos: initPos, Current: fr1.Current, Width: 800, DragDX: 290, HeldPrimary: true,
		})
		stRel.ApplyEdit(edr1)
		stRel.RecordLastValue(edr1.NextPos)

		fr2 := stRel.BeginFrame(comparecore.FrameInput{RawPos: edr1.NextPos, InView: true})
		stRel.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: 320})
		edr2 := stRel.ResolvePointer(comparecore.PointerStepInput{
			RawPos: edr1.NextPos, Current: fr2.Current, Width: 800, DisableFlick: true, DragEnded: true,
		})
		if !edr2.Pending || !edr2.WriteValue || !edr2.FireCommit || math.IsNaN(edr2.NextPos) || edr2.NextPos < 0 || edr2.NextPos > 1 {
			t.Fatalf("origin=%v normal release edit = %+v, want clamped commit in [0,1]", initPos, edr2)
		}
	}
}
