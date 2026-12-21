package splitcore

import (
	"math"
	"testing"
)

func TestDividerMetrics(t *testing.T) {
	minPane, gutter := DividerMetrics(40, 6, 2, 2)
	if minPane != 40 || gutter != 14 {
		t.Fatalf("DividerMetrics(40,6,2,2) = (%v,%v), want (40,14)", minPane, gutter)
	}

	// Gutter is capped at 2*minPane+1.
	minPane, gutter = DividerMetrics(4, 20, 5, 5)
	if minPane != 4 || gutter != 9 {
		t.Fatalf("capped gutter = (%v,%v), want (4,9)", minPane, gutter)
	}

	// Non-finite and negative inputs sanitize safely.
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	minPane, gutter = DividerMetrics(nan, inf, -3, nan)
	if minPane != 0 || gutter != 0 {
		t.Fatalf("non-finite metrics = (%v,%v), want (0,0)", minPane, gutter)
	}

	// MaxFloat32 inputs do not overflow to +Inf.
	minPane, gutter = DividerMetrics(math.MaxFloat32, math.MaxFloat32, math.MaxFloat32, math.MaxFloat32)
	if math.IsInf(float64(minPane), 0) || math.IsInf(float64(gutter), 0) {
		t.Fatalf("MaxFloat32 overflowed: (%v,%v)", minPane, gutter)
	}
}

func TestComputeSplitLayout(t *testing.T) {
	// Normal draggable two-pane split conserves total width.
	plan := ComputeSplitLayout(SplitInput{
		Width:        1000,
		MinPane:      40,
		Gutter:       14,
		Mode:         SplitBoth,
		SideWidth:    760,
		HasSideWidth: true,
	})
	if !plan.ShowRail || !plan.FixedPanes || plan.HideMain || plan.HideSide {
		t.Fatalf("unexpected flags: %+v", plan)
	}
	if plan.SideWidth != 753.5 || plan.MainWidth != 232.5 {
		t.Fatalf("widths = main:%v side:%v, want 232.5 / 753.5", plan.MainWidth, plan.SideWidth)
	}
	if sum := plan.MainWidth + plan.Gutter + plan.SideWidth; math.Abs(float64(sum-plan.Width)) > 1e-4 {
		t.Fatalf("width not conserved: sum=%v width=%v", sum, plan.Width)
	}

	// Below minimum drag room: hides rail and splits evenly.
	tight := ComputeSplitLayout(SplitInput{
		Width:        80,
		MinPane:      40,
		Gutter:       14,
		Mode:         SplitBoth,
		SideWidth:    200,
		HasSideWidth: true,
	})
	if tight.ShowRail || tight.MainWidth != 40 || tight.SideWidth != 40 {
		t.Fatalf("compressed split = %+v", tight)
	}

	// Single-pane modes hide opposite pane and disable rail.
	mainOnly := ComputeSplitLayout(SplitInput{
		Width: 800, MinPane: 40, Gutter: 14, Mode: SplitMain,
	})
	if mainOnly.ShowRail || mainOnly.FixedPanes || mainOnly.HideMain || !mainOnly.HideSide {
		t.Fatalf("SplitMain flags = %+v", mainOnly)
	}
	sideOnly := ComputeSplitLayout(SplitInput{
		Width: 800, MinPane: 40, Gutter: 14, Mode: SplitSide,
	})
	if sideOnly.ShowRail || sideOnly.FixedPanes || !sideOnly.HideMain || sideOnly.HideSide {
		t.Fatalf("SplitSide flags = %+v", sideOnly)
	}

	// Unknown mode value (e.g., 255) preserves raw non-SplitBoth behavior: both panes visible and flexible, no rail.
	unknownMode := ComputeSplitLayout(SplitInput{
		Width: 800, MinPane: 40, Gutter: 14, Mode: SplitMode(255),
	})
	if unknownMode.ShowRail || unknownMode.FixedPanes || unknownMode.HideMain || unknownMode.HideSide {
		t.Fatalf("SplitMode(255) flags = %+v", unknownMode)
	}

	// Precision-lost proposed width falls back to valid viewport width.
	fallback := ComputeSplitLayout(SplitInput{
		Width:         math.MaxFloat32,
		ViewportWidth: 900,
		MinPane:       40,
		Gutter:        14,
		Mode:          SplitBoth,
		SideWidth:     float32(math.Inf(1)),
		HasSideWidth:  true,
	})
	if fallback.Width != 900 || !fallback.ShowRail {
		t.Fatalf("fallback width = %+v, want 900 draggable", fallback)
	}
	// +Inf saved width clamps to maxShown = 900 - 1 - 40 = 859, minus inset 6.5 = 852.5.
	if fallback.SideWidth != 852.5 {
		t.Fatalf("+Inf side width = %v, want 852.5", fallback.SideWidth)
	}

	// Invalid proposed width AND invalid viewport fallback resolve cleanly to 0.
	zero := ComputeSplitLayout(SplitInput{
		Width:         float32(math.Inf(1)),
		ViewportWidth: float32(math.Inf(1)),
		MinPane:       40,
		Gutter:        999,
		Mode:          SplitBoth,
	})
	if zero.Width != 0 || zero.ShowRail || zero.Gutter != 81 {
		t.Fatalf("bad fallback split = %+v", zero)
	}

	// NaN proposed width resolves to 0.
	nanPlan := ComputeSplitLayout(SplitInput{
		Width:         float32(math.NaN()),
		ViewportWidth: 600,
		MinPane:       40,
		Gutter:        14,
		Mode:          SplitBoth,
	})
	if nanPlan.Width != 0 || nanPlan.ShowRail {
		t.Fatalf("NaN proposed width = %+v", nanPlan)
	}

	// Extreme minPane caps huge gutter without overflowing.
	hugeMin := ComputeSplitLayout(SplitInput{
		Width:   500,
		MinPane: math.MaxFloat32,
		Gutter:  math.MaxFloat32,
		Mode:    SplitBoth,
	})
	if hugeMin.ShowRail || math.IsInf(float64(hugeMin.Gutter), 0) {
		t.Fatalf("huge minPane plan = %+v", hugeMin)
	}
}

func TestComputeDividerGeometry(t *testing.T) {
	ltr := ComputeDividerGeometry(200, true, 240, 40, 600, 6, false)
	rtl := ComputeDividerGeometry(200, true, 240, 40, 600, 6, true)

	if ltr.Shown != 200 || ltr.MaxShown != 559 || ltr.Sign != 1 || ltr.LineX != 200 || ltr.HandleLeft != 197.5 {
		t.Fatalf("unexpected LTR geom: %+v", ltr)
	}
	if rtl.Shown != 200 || rtl.MaxShown != 559 || rtl.Sign != -1 || rtl.LineX != 399 || rtl.HandleLeft != 396.5 {
		t.Fatalf("unexpected RTL geom: %+v", rtl)
	}
	if ltr.LineX+rtl.LineX+1 != 600 {
		t.Fatalf("RTL symmetry violated: LTR=%v RTL=%v", ltr.LineX, rtl.LineX)
	}

	// Non-finite reset falls back to minPane; missing saved width falls back to minPane.
	fallback := ComputeDividerGeometry(0, false, float32(math.NaN()), 40, 600, 6, false)
	if fallback.Shown != 40 || fallback.Reset != 40 {
		t.Fatalf("fallback geom = %+v", fallback)
	}
}
