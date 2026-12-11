package splitcore_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
)

func TestSteadyStateZeroAllocations(t *testing.T) {
	t.Run("ComputeSplitLayoutAndDividerMetrics", func(t *testing.T) {
		in := splitcore.SplitInput{
			Width:        1000,
			MinPane:      40,
			Gutter:       14,
			Mode:         splitcore.SplitBoth,
			SideWidth:    320,
			HasSideWidth: true,
		}
		allocs := testing.AllocsPerRun(50, func() {
			minP, gut := splitcore.DividerMetrics(40, 6, 2, 2)
			in.MinPane, in.Gutter = minP, gut
			_ = splitcore.ComputeSplitLayout(in)
		})
		if allocs != 0 {
			t.Fatalf("ComputeSplitLayout allocs = %v, want 0", allocs)
		}
	})

	t.Run("DividerGeometryAndStateMachine", func(t *testing.T) {
		var st splitcore.DividerState
		st.Sync(true, true, false)
		allocs := testing.AllocsPerRun(50, func() {
			geom := splitcore.ComputeDividerGeometry(240, true, 240, 40, 800, 6, true)
			_, _ = st.Sync(true, true, false)
			_, _ = st.StepKey(splitcore.DividerKeyLeft, 240, 40, 10, geom)
			_ = st.StepPointer(splitcore.DividerPointerInput{
				Held: true, DX: -15, Current: 240, Geometry: geom, MinPane: 40,
			})
			_ = st.StepPointer(splitcore.DividerPointerInput{
				Ended: true, Current: 255, Geometry: geom, MinPane: 40,
			})
			_, _, _ = st.DoubleClickReset(255, 40, 240)
		})
		if allocs != 0 {
			t.Fatalf("DividerState hot path allocs = %v, want 0", allocs)
		}
	})

	t.Run("PlanWorkbenchBoundedAndUnbounded", func(t *testing.T) {
		unbounded := splitcore.WorkbenchInput{
			Width: 1280, MinPane: 40, Gutter: 14, Pane: splitcore.WorkbenchAll,
			NavSaved: 260, HasNavSaved: true, ToolSaved: 340, HasToolSaved: true,
		}
		bounded := unbounded
		bounded.Bounds = splitcore.WorkbenchBoundsInput{
			NavigationMin: 220, NavigationMax: 420, NavigationMaxRatio: 0.35,
			ToolMin: 280, ToolMax: 600, ToolMaxRatio: 0.55,
			ConversationMin: 420, DragCollapse: true,
		}
		allocs := testing.AllocsPerRun(50, func() {
			p1 := splitcore.PlanWorkbench(unbounded)
			p2 := splitcore.PlanWorkbench(bounded)
			_, _ = p1.Target.SeamPositions()
			_, _ = p2.Target.SeamPositions()
		})
		if allocs != 0 {
			t.Fatalf("PlanWorkbench allocs = %v, want 0", allocs)
		}
	})

	t.Run("RevealStateAndPlanSidePane", func(t *testing.T) {
		var st splitcore.RevealState
		openA := splitcore.WorkbenchAlloc{AW: 240, AGap: 1, BW: 759, Draggable: true, ShowA: true}
		openC := splitcore.WorkbenchAlloc{BW: 699, CGap: 1, CW: 300, Draggable: true, ShowC: true}
		p0 := st.Prepare(splitcore.RevealPrepareInput{
			Width: 1000, Pane: splitcore.WorkbenchAll, NavFitted: 240, ToolFitted: 300,
			ShowA: true, ShowC: false, Target: openA,
		})
		st.Finish(p0, splitcore.RevealFinishInput{NavProgress: 1})

		allocs := testing.AllocsPerRun(50, func() {
			p := st.Prepare(splitcore.RevealPrepareInput{
				Width: 1000, Pane: splitcore.WorkbenchAll, NavFitted: 240, ToolFitted: 300,
				ShowA: false, ShowC: true, Target: openC,
			})
			step := st.Finish(p, splitcore.RevealFinishInput{
				NavActive: true, NavProgress: 0.5, ToolActive: true, ToolProgress: 0.5,
			})
			_ = splitcore.PlanSidePane(splitcore.SidePaneInput{
				All: true, FrameVisible: true, FrameActive: true,
				SlotWidth: step.Cur.AW, BodyWidth: step.ABodyW, IsLeft: true,
			})
		})
		if allocs != 0 {
			t.Fatalf("RevealState/PlanSidePane allocs = %v, want 0", allocs)
		}
	})

	t.Run("PlanShellPlacementAndTitleBar", func(t *testing.T) {
		shellIn := splitcore.ShellInput{
			Width: 1440, TitleBarHeight: 34, RailWidth: 52, HeaderHeight: 38,
			HasTitleBar: true, HasHeader: true, HasPrefs: true,
			Pane: splitcore.WorkbenchAll, MinPane: 40,
			NavSaved: 260, HasNavSaved: true, ToolSaved: 340, HasToolSaved: true,
			Bounds: splitcore.WorkbenchBoundsInput{
				NavigationMin: 220, NavigationMax: 420, NavigationMaxRatio: 0.35,
				ToolMin: 280, ToolMax: 600, ToolMaxRatio: 0.55,
				ConversationMin: 420, DragCollapse: true,
			},
		}
		tbIn := splitcore.TitleBarInput{
			Chrome: splitcore.ChromeAuto, GOOS: "darwin",
			Height: 34, RailWidth: 44, SystemLeftInset: 76, SystemRightInset: 12,
			HasLeading: true, HasWindowControls: true,
		}
		allocs := testing.AllocsPerRun(50, func() {
			sp := splitcore.PlanShell(shellIn)
			_ = splitcore.PlanShellPlacement(sp.Target, sp.HeaderHeight, splitcore.WorkbenchAll)
			_ = splitcore.PlanTitleBar(tbIn)
			_ = splitcore.WindowCaptionWidth(46)
		})
		if allocs != 0 {
			t.Fatalf("PlanShell/PlanTitleBar allocs = %v, want 0", allocs)
		}
	})
}
