package splitcore

import (
	"math"
	"testing"
)

func TestWorkbenchAllocSeamPositions(t *testing.T) {
	alloc := WorkbenchAlloc{AW: 260, AGap: 1, BW: 786, CGap: 1, CW: 340, Draggable: true, ShowA: true, ShowC: true}
	navX, toolX := alloc.SeamPositions()
	if navX != 260 || toolX != 1047 {
		t.Fatalf("SeamPositions = (%v,%v), want (260,1047)", navX, toolX)
	}
	nX, tX := (WorkbenchAlloc{AW: math.MaxFloat32, AGap: 1, BW: math.MaxFloat32}).SeamPositions()
	if math.IsInf(float64(nX), 0) || math.IsInf(float64(tX), 0) {
		t.Fatalf("SeamPositions overflowed: (%v,%v)", nX, tX)
	}
}

func TestRevealStateChoreographyAndSidePane(t *testing.T) {
	var st RevealState
	allocOpenA := WorkbenchAlloc{AW: 220, AGap: 1, BW: 779, Draggable: true, ShowA: true}
	allocOpenC := WorkbenchAlloc{BW: 699, CGap: 1, CW: 300, Draggable: true, ShowC: true}
	allocClosed := WorkbenchAlloc{BW: 1000, Draggable: true}

	// Frame 1: uninitialized always snaps.
	p1 := st.Prepare(RevealPrepareInput{
		Width: 1000, Pane: WorkbenchAll, NavFitted: 220, ToolFitted: 300,
		ShowA: true, ShowC: false, Target: allocOpenA,
	})
	if !p1.GlobalSnap {
		t.Fatal("initial frame must snap")
	}
	s1 := st.Finish(p1, RevealFinishInput{NavActive: false, NavProgress: 1, ToolActive: false, ToolProgress: 0})
	if s1.Cur != allocOpenA || s1.ABodyW != 220 || s1.HideNavVisual || s1.HideToolVisual {
		t.Fatalf("frame 1 step = %+v", s1)
	}

	// Frame 2: simultaneous close A + open C -> dualAnim mode, does NOT snap.
	p2 := st.Prepare(RevealPrepareInput{
		Width: 1000, Pane: WorkbenchAll, NavFitted: 220, ToolFitted: 300,
		ShowA: false, ShowC: true, Target: allocOpenC,
	})
	if p2.GlobalSnap {
		t.Fatal("toggle without resize/edit must not snap")
	}
	// Mid-flight: A at 50% closing (0.5), C at 50% opening (0.5).
	s2 := st.Finish(p2, RevealFinishInput{NavActive: true, NavProgress: 0.5, ToolActive: true, ToolProgress: 0.5})
	if math.Abs(float64(s2.Cur.AW-110)) > 0.5 || math.Abs(float64(s2.Cur.CW-150)) > 0.5 {
		t.Fatalf("dual mid-flight = %+v", s2)
	}
	if !s2.HideNavVisual || !s2.HideToolVisual || s2.ABodyW != 220 || s2.CBodyW != 300 {
		t.Fatalf("dual visual/body flags = %+v", s2)
	}

	// Past 150ms: A has settled at 0 while C is at 0.8 -> A MUST stay 0!
	p3 := st.Prepare(RevealPrepareInput{
		Width: 1000, Pane: WorkbenchAll, NavFitted: 220, ToolFitted: 300,
		ShowA: false, ShowC: true, Target: allocOpenC,
	})
	s3 := st.Finish(p3, RevealFinishInput{NavActive: false, NavProgress: 0, ToolActive: true, ToolProgress: 0.8})
	if s3.Cur.AW != 0 || s3.Cur.AGap != 0 || math.Abs(float64(s3.Cur.CW-240)) > 0.5 {
		t.Fatalf("past-150ms dual anim resurrected A: %+v", s3.Cur)
	}

	// Settle C cleanly.
	p4 := st.Prepare(RevealPrepareInput{
		Width: 1000, Pane: WorkbenchAll, NavFitted: 220, ToolFitted: 300,
		ShowA: false, ShowC: true, Target: allocOpenC,
	})
	s4 := st.Finish(p4, RevealFinishInput{NavActive: false, NavProgress: 0, ToolActive: false, ToolProgress: 1})
	if s4.Cur != allocOpenC {
		t.Fatalf("settled alloc = %+v, want %+v", s4.Cur, allocOpenC)
	}

	// Single-side close C (exercises non-dual toolActive branch).
	p5 := st.Prepare(RevealPrepareInput{
		Width: 1000, Pane: WorkbenchAll, NavFitted: 220, ToolFitted: 300,
		ShowA: false, ShowC: false, Target: allocClosed,
	})
	s5 := st.Finish(p5, RevealFinishInput{NavActive: false, NavProgress: 0, ToolActive: true, ToolProgress: 0.5})
	if math.Abs(float64(s5.Cur.CW-150)) > 0.5 || !s5.HideToolVisual {
		t.Fatalf("single C close mid = %+v", s5)
	}

	// Single-side open A after settle (exercises non-dual navActive branch).
	_ = st.Finish(p5, RevealFinishInput{NavActive: false, NavProgress: 0, ToolActive: false, ToolProgress: 0})
	p6 := st.Prepare(RevealPrepareInput{
		Width: 1000, Pane: WorkbenchAll, NavFitted: 220, ToolFitted: 300,
		ShowA: true, ShowC: false, Target: allocOpenA,
	})
	s6 := st.Finish(p6, RevealFinishInput{NavActive: true, NavProgress: 0.5, ToolActive: false, ToolProgress: 0})
	if math.Abs(float64(s6.Cur.AW-110)) > 0.5 || !s6.HideNavVisual {
		t.Fatalf("single A open mid = %+v", s6)
	}

	// Snap triggers: resize, binding change, ReduceMotion, ForceSnap.
	if !st.Prepare(RevealPrepareInput{Width: 900, Pane: WorkbenchAll, NavFitted: 220, ToolFitted: 300, ShowA: true, Target: allocOpenA}).GlobalSnap {
		t.Fatal("width change should snap")
	}
	if !st.Prepare(RevealPrepareInput{Width: 1000, Pane: WorkbenchAll, NavBindingChanged: true, NavFitted: 220, ToolFitted: 300, ShowA: true, Target: allocOpenA}).GlobalSnap {
		t.Fatal("binding swap should snap")
	}
	if !st.Prepare(RevealPrepareInput{Width: 1000, Pane: WorkbenchAll, NavFitted: 220, ToolFitted: 300, ShowA: true, ForceSnap: true, Target: allocOpenA}).GlobalSnap {
		t.Fatal("ForceSnap should snap")
	}

	// Dual anim overflow scaling when sum > width, plus non-finite progress sanitization.
	var stOverflow RevealState
	pInit := stOverflow.Prepare(RevealPrepareInput{
		Width: 200, Pane: WorkbenchAll, ShowA: true, ShowC: false,
		Target: WorkbenchAlloc{AW: 180, AGap: 1, BW: 19, ShowA: true},
	})
	stOverflow.Finish(pInit, RevealFinishInput{NavProgress: 1})
	pDual := stOverflow.Prepare(RevealPrepareInput{
		Width: 200, Pane: WorkbenchAll, ShowA: false, ShowC: true,
		Target: WorkbenchAlloc{CW: 180, CGap: 1, BW: 19, ShowC: true},
	})
	sScale := stOverflow.Finish(pDual, RevealFinishInput{
		NavActive: true, NavProgress: 0.9, ToolActive: true, ToolProgress: 0.9,
	})
	total := sScale.Cur.AW + sScale.Cur.AGap + sScale.Cur.BW + sScale.Cur.CGap + sScale.Cur.CW
	if math.Abs(float64(total-200)) > 0.5 || sScale.Cur.BW < 0 {
		t.Fatalf("dual overflow scaling broke budget: %+v (total=%v)", sScale.Cur, total)
	}
	// Non-finite progress sanitizes cleanly.
	sNaN := stOverflow.Finish(pDual, RevealFinishInput{
		NavActive: true, NavProgress: float32(math.NaN()), ToolActive: true, ToolProgress: float32(math.Inf(1)),
	})
	if math.IsNaN(float64(sNaN.Cur.BW)) || math.IsInf(float64(sNaN.Cur.BW), 0) {
		t.Fatalf("non-finite progress leaked NaN/Inf: %+v", sNaN.Cur)
	}
}

func TestPlanSidePane(t *testing.T) {
	// Single-pane mode.
	single := PlanSidePane(SidePaneInput{
		SinglePane: true, SlotWidth: 200, BodyWidth: 200, CollapseArmed: true,
	})
	if single.Mode != SidePaneSingle || single.HideContent || !single.ShowArmedTint {
		t.Fatalf("single = %+v", single)
	}

	// Layer flush left vs right anchor polarity.
	flushL := PlanSidePane(SidePaneInput{
		All: true, FrameVisible: false, NeedsLayerFlush: true, IsLeft: true, CollapseArmed: true,
	})
	flushR := PlanSidePane(SidePaneInput{
		All: true, FrameVisible: false, NeedsLayerFlush: true, IsLeft: false, CollapseArmed: true,
	})
	if flushL.Mode != SidePaneLayerFlush || flushL.AnchorEnd || !flushL.HideContent || flushL.ShowArmedTint {
		t.Fatalf("flushL = %+v", flushL)
	}
	if flushR.Mode != SidePaneLayerFlush || !flushR.AnchorEnd || !flushR.HideContent || flushR.ShowArmedTint {
		t.Fatalf("flushR = %+v", flushR)
	}

	// Hidden.
	hidden := PlanSidePane(SidePaneInput{
		All: true, FrameVisible: false, NeedsLayerFlush: false,
	})
	if hidden.Mode != SidePaneHidden || hidden.HideContent || hidden.ShowArmedTint {
		t.Fatalf("hidden = %+v", hidden)
	}

	// Revealing left vs right anchor polarity.
	revL := PlanSidePane(SidePaneInput{
		All: true, FrameVisible: true, FrameActive: true, SlotWidth: 100, BodyWidth: 220, IsLeft: true, CollapseArmed: true,
	})
	revR := PlanSidePane(SidePaneInput{
		All: true, FrameVisible: true, FrameActive: true, SlotWidth: 100, BodyWidth: 220, IsLeft: false,
	})
	if revL.Mode != SidePaneRevealing || !revL.AnchorEnd || revL.BodyWidth != 220 || !revL.ShowArmedTint {
		t.Fatalf("revL = %+v", revL)
	}
	if revR.Mode != SidePaneRevealing || revR.AnchorEnd || revR.BodyWidth != 220 {
		t.Fatalf("revR = %+v", revR)
	}

	// Settled.
	settled := PlanSidePane(SidePaneInput{
		All: true, FrameVisible: true, FrameActive: false, SlotWidth: 220, BodyWidth: 220,
	})
	if settled.Mode != SidePaneSettled || settled.SlotWidth != 220 {
		t.Fatalf("settled = %+v", settled)
	}
}

func TestRevealSnapIgnoresStaleSamples(t *testing.T) {
	var st RevealState
	in := RevealPrepareInput{Width: 1000, ShowA: true, Target: WorkbenchAlloc{AW: 240, AGap: 1, BW: 759, ShowA: true}}
	st.Finish(st.Prepare(in), RevealFinishInput{NavProgress: 1})
	in.ShowA = false
	in.Target = WorkbenchAlloc{BW: 1000}
	st.Finish(st.Prepare(in), RevealFinishInput{NavActive: true, NavProgress: 0.75})
	in.Width = 600
	in.Target.BW = 600
	for _, p := range []float32{0.5, 0.25} {
		step := st.Finish(st.Prepare(in), RevealFinishInput{NavActive: true, NavProgress: p})
		if step != (RevealStep{Cur: in.Target}) {
			t.Errorf("stale sample %v after resize: %+v", p, step)
		}
	}
	in.ShowA = true
	in.Target = WorkbenchAlloc{AW: 240, AGap: 1, BW: 359, ShowA: true}
	step := st.Finish(st.Prepare(in), RevealFinishInput{NavActive: true, NavProgress: 0.5})
	if step.Cur.AW != 120 {
		t.Errorf("reopen after snap: %+v", step)
	}
}

func TestRevealMinimumChangeUpdatesTarget(t *testing.T) {
	var st RevealState
	input := ShellInput{Width: 554, MinPane: 40, NavSaved: 260, HasNavSaved: true, ToolSaved: 240, HasToolSaved: true, ToolClosed: true, Bounds: WorkbenchBoundsInput{ConversationMin: 200}}
	prepare := func() RevealPlan {
		p := PlanShell(input)
		return st.Prepare(RevealPrepareInput{
			Width: p.WorkspaceWidth, ShowA: p.ShowA, ShowC: p.ShowC, Target: p.Bounded.Alloc,
			NavFitted: p.Bounded.NavIndependentFitted, ToolFitted: p.Bounded.ToolIndependentFitted,
		})
	}
	st.Finish(prepare(), RevealFinishInput{NavProgress: 1})
	input.ToolClosed = false
	sample := RevealFinishInput{NavProgress: 1, ToolActive: true, ToolProgress: 0.5}
	st.Finish(prepare(), sample)
	input.MinPane = 60
	p := prepare()
	step := st.Finish(p, sample)
	if !p.GlobalSnap || step.Cur != p.target || step.CBodyW != 60 {
		t.Fatalf("changed minimum: snap=%t target=%+v step=%+v", p.GlobalSnap, p.target, step)
	}
}

func TestRevealStaggeredAndReversedBodyWidths(t *testing.T) {
	var st RevealState
	in := RevealPrepareInput{Width: 502, Target: WorkbenchAlloc{BW: 502}}
	st.Finish(st.Prepare(in), RevealFinishInput{})
	in.ShowA = true
	in.Target = WorkbenchAlloc{AW: 260, AGap: 1, BW: 241, ShowA: true}
	st.Finish(st.Prepare(in), RevealFinishInput{NavActive: true, NavProgress: 0.9})
	both := WorkbenchAlloc{AW: 140, AGap: 1, BW: 200, CGap: 1, CW: 160, ShowA: true, ShowC: true}
	in.ShowC = true
	in.Target = both
	check := func(a, c float32) {
		t.Helper()
		step := st.Finish(st.Prepare(in), RevealFinishInput{NavActive: true, NavProgress: a, ToolActive: true, ToolProgress: c})
		if step.ABodyW != 260 || step.CBodyW < step.Cur.CW || step.ABodyW < step.Cur.AW {
			t.Errorf("progress %v/%v: %+v", a, c, step)
		}
	}
	check(0.92, 0.1)
	in.ShowA = false
	in.Target = WorkbenchAlloc{BW: 261, CGap: 1, CW: 240, ShowC: true}
	check(0.8, 0.8)
	in.ShowA = true
	in.Target = both
	check(0.85, 0.85)
	step := st.Finish(st.Prepare(in), RevealFinishInput{NavProgress: 1, ToolProgress: 1})
	if step.ABodyW != 140 || step.CBodyW != 160 {
		t.Fatalf("settled: %+v", step)
	}
}
