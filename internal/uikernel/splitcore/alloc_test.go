package splitcore

import (
	"testing"
)

func TestSteadyStateZeroAllocations(t *testing.T) {
	t.Run("ComputeSplitLayoutAndDividerMetrics", func(t *testing.T) {
		in := SplitInput{
			Width:        1000,
			MinPane:      40,
			Gutter:       14,
			Mode:         SplitBoth,
			SideWidth:    320,
			HasSideWidth: true,
		}
		allocs := testing.AllocsPerRun(50, func() {
			minP, gut := DividerMetrics(40, 6, 2, 2)
			in.MinPane, in.Gutter = minP, gut
			_ = ComputeSplitLayout(in)
		})
		if allocs != 0 {
			t.Fatalf("ComputeSplitLayout allocs = %v, want 0", allocs)
		}
	})

	t.Run("DividerGeometry", func(t *testing.T) {
		allocs := testing.AllocsPerRun(50, func() {
			_ = ComputeDividerGeometry(240, true, 240, 40, 800, 6, true)
		})
		if allocs != 0 {
			t.Fatalf("ComputeDividerGeometry allocs = %v, want 0", allocs)
		}
	})

	t.Run("RevealStateAndPlanSidePane", func(t *testing.T) {
		var st RevealState
		openA := WorkbenchAlloc{AW: 240, AGap: 1, BW: 759, Draggable: true, ShowA: true}
		openC := WorkbenchAlloc{BW: 699, CGap: 1, CW: 300, Draggable: true, ShowC: true}
		p0 := st.Prepare(RevealPrepareInput{
			Width: 1000, Pane: WorkbenchAll, NavFitted: 240, ToolFitted: 300,
			ShowA: true, ShowC: false, Target: openA,
		})
		st.Finish(p0, RevealFinishInput{NavProgress: 1})

		allocs := testing.AllocsPerRun(50, func() {
			p := st.Prepare(RevealPrepareInput{
				Width: 1000, Pane: WorkbenchAll, NavFitted: 240, ToolFitted: 300,
				ShowA: false, ShowC: true, Target: openC,
			})
			step := st.Finish(p, RevealFinishInput{
				NavActive: true, NavProgress: 0.5, ToolActive: true, ToolProgress: 0.5,
			})
			_ = PlanSidePane(SidePaneInput{
				All: true, FrameVisible: true, FrameActive: true,
				SlotWidth: step.Cur.AW, BodyWidth: step.ABodyW, IsLeft: true,
			})
		})
		if allocs != 0 {
			t.Fatalf("RevealState/PlanSidePane allocs = %v, want 0", allocs)
		}
	})

	t.Run("PlanShellPlacementAndTitleBar", func(t *testing.T) {
		shellIn := ShellInput{
			Width: 1440, TitleBarHeight: 34, RailWidth: 52, HeaderHeight: 38,
			HasTitleBar: true, HasHeader: true, HasPrefs: true,
			Pane: WorkbenchAll, MinPane: 40,
			NavSaved: 260, HasNavSaved: true, ToolSaved: 340, HasToolSaved: true,
			Bounds: WorkbenchBoundsInput{
				NavigationMin: 220, NavigationMax: 420, NavigationMaxRatio: 0.35,
				ToolMin: 280, ToolMax: 600, ToolMaxRatio: 0.55,
				ConversationMin: 420, DragCollapse: true,
			},
		}
		tbIn := TitleBarInput{
			Chrome: ChromeAuto, GOOS: "darwin",
			Height: 34, RailWidth: 44, SystemLeftInset: 76, SystemRightInset: 12,
			HasLeading: true, HasWindowControls: true,
		}
		allocs := testing.AllocsPerRun(50, func() {
			sp := PlanShell(shellIn)
			_ = PlanShellPlacement(sp.Bounded.Alloc, sp.HeaderHeight, WorkbenchAll)
			_ = PlanTitleBar(tbIn)
			_ = WindowCaptionWidth(46)
		})
		if allocs != 0 {
			t.Fatalf("PlanShell/PlanTitleBar allocs = %v, want 0", allocs)
		}
	})
}

func BenchmarkPlanShell(b *testing.B) {
	in := ShellInput{Width: 854, MinPane: 40, HasPrefs: true, Bounds: WorkbenchBoundsInput{ConversationMin: 300, ToolMin: 220}}
	for b.Loop() {
		_ = PlanShell(in)
	}
}

func BenchmarkSplitWithDivider(b *testing.B) {
	in := SplitInput{Width: 1000, MinPane: 40, Gutter: 14, SideWidth: 320, HasSideWidth: true}
	for b.Loop() {
		p := ComputeSplitLayout(in)
		_ = ComputeDividerGeometry(in.SideWidth, true, 240, in.MinPane, p.Width, 6, true)
	}
}
