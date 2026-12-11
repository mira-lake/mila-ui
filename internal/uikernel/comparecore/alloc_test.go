package comparecore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
)

func TestSteadyStateZeroAllocations(t *testing.T) {
	t.Run("ComputeDualViewportAndLabelVisibility", func(t *testing.T) {
		var sinkLay comparecore.DualViewportLayout
		var sinkVis float32
		allocs := testing.AllocsPerRun(100, func() {
			sinkLay = comparecore.ComputeDualViewport(0.42, false)
			sinkLay = comparecore.ComputeDualViewport(0.42, true)
			sinkVis = comparecore.LabelVisibility(0.42, 400, 64, true, false)
			sinkVis += comparecore.LabelVisibility(0.42, 400, 64, false, true)
		})
		if allocs != 0 || sinkLay.Before.Invisible || sinkVis < 0 {
			t.Fatalf("viewport/label steady-state allocs = %v, want 0", allocs)
		}
	})

	t.Run("ComputeDividerLayoutAndWipeSweepLine", func(t *testing.T) {
		bounds := comparecore.Rect{X: 12, Y: 24, W: 480, H: 240}
		inMid := comparecore.DividerLayoutInput{
			Bounds:       bounds,
			Shown:        0.5,
			Radius:       12,
			Edge:         comparecore.EdgePeek,
			Hover:        0.6,
			Press:        0.2,
			Focused:      true,
			HighContrast: true,
			FocusWidth:   2,
			FocusOffset:  2,
			FocusHasHalo: true,
		}
		inEdge := inMid
		inEdge.Shown = 0.01
		inHide := inMid
		inHide.Shown = 1.0
		inHide.Edge = comparecore.EdgeHide

		var sinkDiv comparecore.DividerLayout
		var sinkSweep comparecore.DividerLineLayout
		allocs := testing.AllocsPerRun(100, func() {
			sinkDiv = comparecore.ComputeDividerLayout(inMid)
			sinkDiv = comparecore.ComputeDividerLayout(inEdge)
			sinkDiv = comparecore.ComputeDividerLayout(inHide)
			sinkSweep = comparecore.ComputeWipeSweepLine(bounds, 0.35, false)
			sinkSweep = comparecore.ComputeWipeSweepLine(bounds, 0.02, true)
		})
		if allocs != 0 || !sinkSweep.Visible || !sinkDiv.FrameFocus.Visible {
			t.Fatalf("divider/wipe geometry steady-state allocs = %v, want 0", allocs)
		}
	})

	t.Run("FormatPercent", func(t *testing.T) {
		var sink string
		allocs := testing.AllocsPerRun(100, func() {
			sink = comparecore.FormatPercent(0)
			sink = comparecore.FormatPercent(37.4)
			sink = comparecore.FormatPercent(100)
			sink = comparecore.FormatPercent(math.NaN())
		})
		if allocs != 0 || sink != "0%" {
			t.Fatalf("FormatPercent steady-state allocs = %v, want 0", allocs)
		}
	})

	t.Run("SliderStateDragKeyHitTestLoop", func(t *testing.T) {
		st := comparecore.NewState()
		bounds := comparecore.Rect{X: 0, Y: 0, W: 400, H: 200}
		pos := 0.5
		// Warm up initial mount frame.
		f := st.BeginFrame(comparecore.FrameInput{RawPos: pos, InView: true})
		mp := st.PlanMotion(f.Current, f.Reduced)
		st.FinishVisual(comparecore.VisualFinishInput{
			Target: mp.Target, RawShown: mp.Target, PosSettled: true,
			Mode: comparecore.HandleOnly, Edge: comparecore.EdgePeek,
		})
		st.RecordLastValue(pos)

		var hit bool
		allocs := testing.AllocsPerRun(100, func() {
			f = st.BeginFrame(comparecore.FrameInput{RawPos: pos, InView: true, Step: 0.05})
			_ = st.RailHiddenBeforeInput(comparecore.HandleOnly, comparecore.EdgePeek, f.Current, true)
			_ = st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerDown, X: 200})
			_ = st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerMove, X: 260})
			ed := st.ResolvePointer(comparecore.PointerStepInput{
				RawPos: pos, Current: f.Current, Width: 400,
				Interaction: comparecore.HandleOnly, SpringDuration: 280 * time.Millisecond,
				DragDX: 60, HeldPrimary: true,
			})
			if ed.Pending {
				if ed.WriteValue {
					pos = ed.NextPos
				}
				st.ApplyEdit(ed)
			}
			_ = st.HandlePointerEvent(comparecore.PointerEvent{Kind: comparecore.PointerUp, X: 260})
			rel := st.ResolvePointer(comparecore.PointerStepInput{
				RawPos: pos, Current: pos, Width: 400,
				Interaction: comparecore.HandleOnly, SpringDuration: 280 * time.Millisecond,
				DragVX: 50, DragEnded: true,
			})
			if rel.Pending {
				st.ApplyEdit(rel)
			}
			if next, ok := st.ApplyKeyStep(pos, -0.05, false, 0, false); ok {
				pos = next
			}
			mp = st.PlanMotion(pos, false)
			_ = st.FinishVisual(comparecore.VisualFinishInput{
				Target: mp.Target, RawShown: mp.Target, PosSettled: true,
				Mode: comparecore.HandleOnly, Edge: comparecore.EdgePeek,
			})
			hit = st.HitTest(200, 100, bounds)
			st.RecordLastValue(pos)
		})
		if allocs != 0 {
			t.Fatalf("State steady-state loop allocs = %v, want 0 (hit=%v)", allocs, hit)
		}
	})

	t.Run("WipeStateSteadyLoop", func(t *testing.T) {
		var w comparecore.WipeState
		p := w.BeginFrame(comparecore.WipeFrameInput{
			Active: comparecore.Before, Visible: true, DefaultDur: 260 * time.Millisecond,
		})
		_ = w.FinishJump(p.Target)

		var shown float32
		allocs := testing.AllocsPerRun(100, func() {
			p = w.BeginFrame(comparecore.WipeFrameInput{
				Active: comparecore.After, Visible: true, DefaultDur: 260 * time.Millisecond,
			})
			shown, _ = w.FinishAnimate(0.35, p.Target, false)
			w.ObservePaint(shown, false, false)
			p = w.BeginFrame(comparecore.WipeFrameInput{
				Active: comparecore.Before, Visible: true, DefaultDur: 260 * time.Millisecond,
			})
			shown, _ = w.FinishAnimate(1, p.Target, true)
			w.ObservePaint(shown, false, false)
		})
		if allocs != 0 || shown != 1 {
			t.Fatalf("WipeState steady-state loop allocs = %v, want 0", allocs)
		}
	})
}
