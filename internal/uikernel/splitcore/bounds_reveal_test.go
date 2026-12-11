package splitcore_test

import (
	"math"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
)

func TestPlanWorkbenchUnbounded(t *testing.T) {
	// Draggable 3-pane workbench conserves total width.
	plan := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
		Width:        1280,
		MinPane:      40,
		Gutter:       14,
		Pane:         splitcore.WorkbenchAll,
		NavSaved:     250,
		HasNavSaved:  true,
		ToolSaved:    400,
		HasToolSaved: true,
	})
	if plan.Bounds.Custom || !plan.All || !plan.ShowA || !plan.ShowC || !plan.Target.Draggable {
		t.Fatalf("unexpected unbounded plan flags: %+v", plan)
	}
	sum := plan.Target.AW + plan.Target.AGap + plan.Target.BW + plan.Target.CGap + plan.Target.CW
	if math.Abs(float64(sum-plan.Width)) > 1e-4 {
		t.Fatalf("unbounded 3-pane width not conserved: sum=%v width=%v (%+v)", sum, plan.Width, plan.Target)
	}
	if plan.ToolRoom != 41 || plan.Left != 251 {
		t.Fatalf("toolRoom=%v left=%v, want 41/251", plan.ToolRoom, plan.Left)
	}

	// Below drag threshold: shares room evenly without gutters.
	narrow := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
		Width:        100,
		MinPane:      40,
		Gutter:       14,
		Pane:         splitcore.WorkbenchAll,
		NavSaved:     250,
		HasNavSaved:  true,
		ToolSaved:    400,
		HasToolSaved: true,
	})
	if narrow.Target.Draggable || narrow.Target.AGap != 0 || narrow.Target.CGap != 0 {
		t.Fatalf("narrow unbounded should not be draggable: %+v", narrow.Target)
	}
	sumNarrow := narrow.Target.AW + narrow.Target.BW + narrow.Target.CW
	if math.Abs(float64(sumNarrow-100)) > 1e-3 {
		t.Fatalf("narrow sum = %v, want 100", sumNarrow)
	}

	// Single-pane mode disables ShowA and ShowC.
	single := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
		Width:   800,
		MinPane: 40,
		Gutter:  14,
		Pane:    splitcore.WorkbenchTool,
	})
	if single.All || single.ShowA || single.ShowC {
		t.Fatalf("single-pane flags = %+v", single)
	}

	// Unknown pane value (255) stays non-All and disables both side rails.
	unknownPane := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
		Width:   800,
		MinPane: 40,
		Gutter:  14,
		Pane:    splitcore.WorkbenchPane(255),
	})
	if unknownPane.All || unknownPane.ShowA || unknownPane.ShowC {
		t.Fatalf("WorkbenchPane(255) flags = %+v", unknownPane)
	}

	// Huge gutter is capped safely without overflow (both finite and MaxFloat32 minPane).
	cappedGutter := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
		Width:   1000,
		MinPane: 40,
		Gutter:  200,
		Pane:    splitcore.WorkbenchAll,
	})
	if !cappedGutter.Target.Draggable || cappedGutter.Target.AGap != 81 || cappedGutter.Target.CGap != 81 {
		t.Fatalf("capped gutter alloc = %+v, want gaps=81", cappedGutter.Target)
	}
	hugeGutter := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
		Width:   1000,
		MinPane: math.MaxFloat32,
		Gutter:  math.MaxFloat32,
		Pane:    splitcore.WorkbenchAll,
	})
	if hugeGutter.Target.Draggable {
		t.Fatalf("expected non-draggable for MaxFloat32 minPane: %+v", hugeGutter.Target)
	}
}

func TestPlanWorkbenchBoundedCompressionAndSeamPositions(t *testing.T) {
	// Standard bounded layout with ratio caps and drag collapse thresholds.
	plan := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
		Width:        1388,
		MinPane:      40,
		Pane:         splitcore.WorkbenchAll,
		NavSaved:     260,
		HasNavSaved:  true,
		ToolSaved:    340,
		HasToolSaved: true,
		Bounds: splitcore.WorkbenchBoundsInput{
			NavigationMin:      220,
			NavigationMax:      420,
			NavigationMaxRatio: 0.35,
			ToolMin:            280,
			ToolMax:            800,
			ToolMaxRatio:       0.55,
			ConversationMin:    420,
			DragCollapse:       true,
		},
	})
	if !plan.Bounds.Custom || !plan.Target.Draggable {
		t.Fatalf("expected custom draggable bounded plan: %+v", plan)
	}
	if plan.Bounds.NavCollapseAt != 132 || plan.Bounds.ToolCollapseAt != 168 {
		t.Fatalf("default collapse thresholds = (%v,%v), want (132,168)", plan.Bounds.NavCollapseAt, plan.Bounds.ToolCollapseAt)
	}
	if plan.Target.AW != 260 || plan.Target.CW != 340 || plan.Target.BW != 1388-260-340-2 {
		t.Fatalf("unexpected bounded alloc: %+v", plan.Target)
	}
	navX, toolX := plan.Target.SeamPositions()
	if navX != 260 || toolX != 1388-340-1 {
		t.Fatalf("SeamPositions = (%v,%v), want (260,%v)", navX, toolX, 1388-340-1)
	}

	// Narrow compression: compresses C1 first down to ToolMin, then A2 down to NavMin,
	// then C1 down to nativeMin, then A2 down to nativeMin to protect ConversationMin.
	tight := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
		Width:        520,
		MinPane:      40,
		Pane:         splitcore.WorkbenchAll,
		NavSaved:     260,
		HasNavSaved:  true,
		ToolSaved:    340,
		HasToolSaved: true,
		Bounds: splitcore.WorkbenchBoundsInput{
			NavigationMin:      220,
			NavigationMax:      420,
			NavigationMaxRatio: 0.35,
			ToolMin:            280,
			ToolMax:            800,
			ToolMaxRatio:       0.55,
			ConversationMin:    420,
		},
	})
	// usable = 518; B1 protected at 420 -> C1 squeezed to 40, A2 squeezed to 58.
	if tight.Target.BW != 420 || tight.Target.CW != 40 || tight.Target.AW != 58 {
		t.Fatalf("tight compression = %+v, want A=58 B=420 C=40", tight.Target)
	}

	// Final safety guarantee when ConversationMin < nativeMin or extreme NavigationMin = 1e30.
	extreme := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
		Width:       1000,
		MinPane:     40,
		Pane:        splitcore.WorkbenchAll,
		ToolClosed:  true,
		NavSaved:    260,
		HasNavSaved: true,
		Bounds: splitcore.WorkbenchBoundsInput{
			NavigationMin:   1e30,
			ConversationMin: 420,
		},
	})
	if extreme.Target.AW < 40 || extreme.Target.BW < 420 {
		t.Fatalf("extreme NavigationMin broke bounds: %+v", extreme.Target)
	}

	// Trigger final safety guarantee branch where both C and A must yield down to nativeMin.
	safety := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
		Width:        130,
		MinPane:      40,
		Pane:         splitcore.WorkbenchAll,
		NavSaved:     120,
		HasNavSaved:  true,
		ToolSaved:    120,
		HasToolSaved: true,
		Bounds: splitcore.WorkbenchBoundsInput{
			NavigationMin:   80,
			ToolMin:         80,
			ConversationMin: 30, // below nativeMin so final safety pass trims C then A
		},
	})
	if !safety.Target.Draggable || safety.Target.AW < 40 || safety.Target.BW < 40 || safety.Target.CW < 40 {
		t.Fatalf("final safety guarantee failed: %+v", safety.Target)
	}

	// Single-side A2 compression down to nativeMin when C1 is closed.
	aOnlyTight := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
		Width:       200,
		MinPane:     40,
		Pane:        splitcore.WorkbenchAll,
		ToolClosed:  true,
		NavSaved:    180,
		HasNavSaved: true,
		Bounds: splitcore.WorkbenchBoundsInput{
			NavigationMin:   120,
			ConversationMin: 150,
		},
	})
	if aOnlyTight.Target.AW != 49 || aOnlyTight.Target.BW != 150 {
		t.Fatalf("A-only tight compression = %+v, want A=49 B=150", aOnlyTight.Target)
	}

	// Non-draggable bounded fallback splits evenly.
	nonDrag := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
		Width:       90,
		MinPane:     40,
		Pane:        splitcore.WorkbenchAll,
		NavSaved:    200,
		HasNavSaved: true,
		Bounds: splitcore.WorkbenchBoundsInput{
			NavigationMin: 120,
		},
	})
	if nonDrag.Target.Draggable || nonDrag.Target.AW != 30 || nonDrag.Target.BW != 30 || nonDrag.Target.CW != 30 {
		t.Fatalf("non-draggable bounded = %+v", nonDrag.Target)
	}

	// Overflow-safe SeamPositions on extreme synthetic struct.
	nX, tX := (splitcore.WorkbenchAlloc{AW: math.MaxFloat32, AGap: 1, BW: math.MaxFloat32}).SeamPositions()
	if math.IsInf(float64(nX), 0) || math.IsInf(float64(tX), 0) {
		t.Fatalf("SeamPositions overflowed: (%v,%v)", nX, tX)
	}
}

func TestRevealStateChoreographyAndSidePane(t *testing.T) {
	var st splitcore.RevealState
	allocOpenA := splitcore.WorkbenchAlloc{AW: 220, AGap: 1, BW: 779, Draggable: true, ShowA: true}
	allocOpenC := splitcore.WorkbenchAlloc{BW: 699, CGap: 1, CW: 300, Draggable: true, ShowC: true}
	allocClosed := splitcore.WorkbenchAlloc{BW: 1000, Draggable: true}

	// Frame 1: uninitialized always snaps.
	p1 := st.Prepare(splitcore.RevealPrepareInput{
		Width: 1000, Pane: splitcore.WorkbenchAll, NavFitted: 220, ToolFitted: 300,
		ShowA: true, ShowC: false, Target: allocOpenA,
	})
	if !p1.GlobalSnap {
		t.Fatal("initial frame must snap")
	}
	s1 := st.Finish(p1, splitcore.RevealFinishInput{NavActive: false, NavProgress: 1, ToolActive: false, ToolProgress: 0})
	if s1.Cur != allocOpenA || s1.ABodyW != 220 || s1.HideNavVisual || s1.HideToolVisual {
		t.Fatalf("frame 1 step = %+v", s1)
	}

	// Frame 2: simultaneous close A + open C -> dualAnim mode, does NOT snap.
	p2 := st.Prepare(splitcore.RevealPrepareInput{
		Width: 1000, Pane: splitcore.WorkbenchAll, NavFitted: 220, ToolFitted: 300,
		ShowA: false, ShowC: true, Target: allocOpenC,
	})
	if p2.GlobalSnap {
		t.Fatal("toggle without resize/edit must not snap")
	}
	// Mid-flight: A at 50% closing (0.5), C at 50% opening (0.5).
	s2 := st.Finish(p2, splitcore.RevealFinishInput{NavActive: true, NavProgress: 0.5, ToolActive: true, ToolProgress: 0.5})
	if math.Abs(float64(s2.Cur.AW-110)) > 0.5 || math.Abs(float64(s2.Cur.CW-150)) > 0.5 {
		t.Fatalf("dual mid-flight = %+v", s2)
	}
	if !s2.HideNavVisual || !s2.HideToolVisual || s2.ABodyW != 220 || s2.CBodyW != 300 {
		t.Fatalf("dual visual/body flags = %+v", s2)
	}

	// Past 150ms: A has settled at 0 while C is at 0.8 -> A MUST stay 0!
	p3 := st.Prepare(splitcore.RevealPrepareInput{
		Width: 1000, Pane: splitcore.WorkbenchAll, NavFitted: 220, ToolFitted: 300,
		ShowA: false, ShowC: true, Target: allocOpenC,
	})
	s3 := st.Finish(p3, splitcore.RevealFinishInput{NavActive: false, NavProgress: 0, ToolActive: true, ToolProgress: 0.8})
	if s3.Cur.AW != 0 || s3.Cur.AGap != 0 || math.Abs(float64(s3.Cur.CW-240)) > 0.5 {
		t.Fatalf("past-150ms dual anim resurrected A: %+v", s3.Cur)
	}

	// Settle C cleanly.
	p4 := st.Prepare(splitcore.RevealPrepareInput{
		Width: 1000, Pane: splitcore.WorkbenchAll, NavFitted: 220, ToolFitted: 300,
		ShowA: false, ShowC: true, Target: allocOpenC,
	})
	s4 := st.Finish(p4, splitcore.RevealFinishInput{NavActive: false, NavProgress: 0, ToolActive: false, ToolProgress: 1})
	if s4.Cur != allocOpenC {
		t.Fatalf("settled alloc = %+v, want %+v", s4.Cur, allocOpenC)
	}

	// Single-side close C (exercises non-dual toolActive branch).
	p5 := st.Prepare(splitcore.RevealPrepareInput{
		Width: 1000, Pane: splitcore.WorkbenchAll, NavFitted: 220, ToolFitted: 300,
		ShowA: false, ShowC: false, Target: allocClosed,
	})
	s5 := st.Finish(p5, splitcore.RevealFinishInput{NavActive: false, NavProgress: 0, ToolActive: true, ToolProgress: 0.5})
	if math.Abs(float64(s5.Cur.CW-150)) > 0.5 || !s5.HideToolVisual {
		t.Fatalf("single C close mid = %+v", s5)
	}

	// Single-side open A after settle (exercises non-dual navActive branch).
	_ = st.Finish(p5, splitcore.RevealFinishInput{NavActive: false, NavProgress: 0, ToolActive: false, ToolProgress: 0})
	p6 := st.Prepare(splitcore.RevealPrepareInput{
		Width: 1000, Pane: splitcore.WorkbenchAll, NavFitted: 220, ToolFitted: 300,
		ShowA: true, ShowC: false, Target: allocOpenA,
	})
	s6 := st.Finish(p6, splitcore.RevealFinishInput{NavActive: true, NavProgress: 0.5, ToolActive: false, ToolProgress: 0})
	if math.Abs(float64(s6.Cur.AW-110)) > 0.5 || !s6.HideNavVisual {
		t.Fatalf("single A open mid = %+v", s6)
	}

	// Snap triggers: resize, binding change, ReduceMotion, ForceSnap.
	if !st.Prepare(splitcore.RevealPrepareInput{Width: 900, Pane: splitcore.WorkbenchAll, NavFitted: 220, ToolFitted: 300, ShowA: true, Target: allocOpenA}).GlobalSnap {
		t.Fatal("width change should snap")
	}
	if !st.Prepare(splitcore.RevealPrepareInput{Width: 1000, Pane: splitcore.WorkbenchAll, NavBindingChanged: true, NavFitted: 220, ToolFitted: 300, ShowA: true, Target: allocOpenA}).GlobalSnap {
		t.Fatal("binding swap should snap")
	}
	if !st.Prepare(splitcore.RevealPrepareInput{Width: 1000, Pane: splitcore.WorkbenchAll, NavFitted: 220, ToolFitted: 300, ShowA: true, ForceSnap: true, Target: allocOpenA}).GlobalSnap {
		t.Fatal("ForceSnap should snap")
	}

	// Dual anim overflow scaling when sum > width, plus non-finite progress sanitization.
	var stOverflow splitcore.RevealState
	pInit := stOverflow.Prepare(splitcore.RevealPrepareInput{
		Width: 200, Pane: splitcore.WorkbenchAll, ShowA: true, ShowC: false,
		Target: splitcore.WorkbenchAlloc{AW: 180, AGap: 1, BW: 19, ShowA: true},
	})
	stOverflow.Finish(pInit, splitcore.RevealFinishInput{NavProgress: 1})
	pDual := stOverflow.Prepare(splitcore.RevealPrepareInput{
		Width: 200, Pane: splitcore.WorkbenchAll, ShowA: false, ShowC: true,
		Target: splitcore.WorkbenchAlloc{CW: 180, CGap: 1, BW: 19, ShowC: true},
	})
	sScale := stOverflow.Finish(pDual, splitcore.RevealFinishInput{
		NavActive: true, NavProgress: 0.9, ToolActive: true, ToolProgress: 0.9,
	})
	total := sScale.Cur.AW + sScale.Cur.AGap + sScale.Cur.BW + sScale.Cur.CGap + sScale.Cur.CW
	if math.Abs(float64(total-200)) > 0.5 || sScale.Cur.BW < 0 {
		t.Fatalf("dual overflow scaling broke budget: %+v (total=%v)", sScale.Cur, total)
	}
	// Non-finite progress sanitizes cleanly.
	sNaN := stOverflow.Finish(pDual, splitcore.RevealFinishInput{
		NavActive: true, NavProgress: float32(math.NaN()), ToolActive: true, ToolProgress: float32(math.Inf(1)),
	})
	if math.IsNaN(float64(sNaN.Cur.BW)) || math.IsInf(float64(sNaN.Cur.BW), 0) {
		t.Fatalf("non-finite progress leaked NaN/Inf: %+v", sNaN.Cur)
	}
}

func TestPlanSidePane(t *testing.T) {
	// Single-pane mode.
	single := splitcore.PlanSidePane(splitcore.SidePaneInput{
		SinglePane: true, SlotWidth: 200, BodyWidth: 200, CollapseArmed: true,
	})
	if single.Mode != splitcore.SidePaneSingle || single.HideContent || !single.ShowArmedTint {
		t.Fatalf("single = %+v", single)
	}

	// Layer flush left vs right anchor polarity.
	flushL := splitcore.PlanSidePane(splitcore.SidePaneInput{
		All: true, FrameVisible: false, NeedsLayerFlush: true, IsLeft: true, CollapseArmed: true,
	})
	flushR := splitcore.PlanSidePane(splitcore.SidePaneInput{
		All: true, FrameVisible: false, NeedsLayerFlush: true, IsLeft: false, CollapseArmed: true,
	})
	if flushL.Mode != splitcore.SidePaneLayerFlush || flushL.AnchorEnd || !flushL.HideContent || flushL.ShowArmedTint {
		t.Fatalf("flushL = %+v", flushL)
	}
	if flushR.Mode != splitcore.SidePaneLayerFlush || !flushR.AnchorEnd || !flushR.HideContent || flushR.ShowArmedTint {
		t.Fatalf("flushR = %+v", flushR)
	}

	// Hidden.
	hidden := splitcore.PlanSidePane(splitcore.SidePaneInput{
		All: true, FrameVisible: false, NeedsLayerFlush: false,
	})
	if hidden.Mode != splitcore.SidePaneHidden || hidden.HideContent || hidden.ShowArmedTint {
		t.Fatalf("hidden = %+v", hidden)
	}

	// Revealing left vs right anchor polarity.
	revL := splitcore.PlanSidePane(splitcore.SidePaneInput{
		All: true, FrameVisible: true, FrameActive: true, SlotWidth: 100, BodyWidth: 220, IsLeft: true, CollapseArmed: true,
	})
	revR := splitcore.PlanSidePane(splitcore.SidePaneInput{
		All: true, FrameVisible: true, FrameActive: true, SlotWidth: 100, BodyWidth: 220, IsLeft: false,
	})
	if revL.Mode != splitcore.SidePaneRevealing || !revL.AnchorEnd || revL.BodyWidth != 220 || !revL.ShowArmedTint {
		t.Fatalf("revL = %+v", revL)
	}
	if revR.Mode != splitcore.SidePaneRevealing || revR.AnchorEnd || revR.BodyWidth != 220 {
		t.Fatalf("revR = %+v", revR)
	}

	// Settled.
	settled := splitcore.PlanSidePane(splitcore.SidePaneInput{
		All: true, FrameVisible: true, FrameActive: false, SlotWidth: 220, BodyWidth: 220,
	})
	if settled.Mode != splitcore.SidePaneSettled || settled.SlotWidth != 220 {
		t.Fatalf("settled = %+v", settled)
	}
}
