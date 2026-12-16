package diffspans

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestGeometryHelpersClusterEdgeAccumulateAndShapeDispatch(t *testing.T) {
	// rectAccum first-include and union expansion.
	var acc rectAccum
	acc.include(10, 20, 30, 40)
	if !acc.valid || acc.x0 != 10 || acc.y0 != 20 || acc.x1 != 30 || acc.y1 != 40 {
		t.Fatalf("first include = %+v", acc)
	}
	acc.include(5, 25, 35, 50)
	if acc.x0 != 5 || acc.y0 != 20 || acc.x1 != 35 || acc.y1 != 50 {
		t.Fatalf("union include = %+v", acc)
	}

	// clusterEdge LTR & RTL endpoints and interior interpolation.
	if got := clusterEdge(10, 50, 4, false, 0); got != 10 {
		t.Fatalf("LTR start = %v, want 10", got)
	}
	if got := clusterEdge(10, 50, 4, false, 4); got != 50 {
		t.Fatalf("LTR end = %v, want 50", got)
	}
	if got := clusterEdge(10, 50, 4, false, 1); math.Abs(float64(got-20)) > 1e-5 {
		t.Fatalf("LTR quarter = %v, want 20", got)
	}
	if got := clusterEdge(10, 50, 4, true, 0); got != 50 {
		t.Fatalf("RTL start = %v, want 50", got)
	}
	if got := clusterEdge(10, 50, 4, true, 4); got != 10 {
		t.Fatalf("RTL end = %v, want 10", got)
	}
	if got := clusterEdge(10, 50, 4, true, 1); math.Abs(float64(got-40)) > 1e-5 {
		t.Fatalf("RTL quarter = %v, want 40", got)
	}

	// accumulateClusters forward scan, multi-rune split, and cursor backtrack (e.g. RTL visual order).
	active := []Marker{
		{ID: 0, StartRune: 0, EndRune: 2},
		{ID: 1, StartRune: 2, EndRune: 5},
		{ID: 2, StartRune: 6, EndRune: 8},
	}
	bounds := make([]rectAccum, len(active))
	cursor := 0
	// Advance cursor past markers 0 and 1 by visiting cluster [6, 8).
	accumulateClusters(active, bounds, 0, 12, 6, 2, 100, 120, false, &cursor)
	if cursor != 2 || !bounds[2].valid || bounds[2].x0 != 100 || bounds[2].x1 != 120 {
		t.Fatalf("forward cluster: cursor=%d bounds=%+v", cursor, bounds)
	}
	// Backtrack into cluster [1, 4) spanning both marker 0 ([1,2)) and marker 1 ([2,4)) in RTL order.
	accumulateClusters(active, bounds, 0, 12, 1, 3, 10, 40, true, &cursor)
	if cursor != 0 {
		t.Fatalf("backtrack cursor = %d, want 0", cursor)
	}
	if !bounds[0].valid || math.Abs(float64(bounds[0].x0-30)) > 1e-4 || math.Abs(float64(bounds[0].x1-40)) > 1e-4 {
		t.Fatalf("marker 0 RTL split bounds = %+v, want [30, 40]", bounds[0])
	}
	if !bounds[1].valid || math.Abs(float64(bounds[1].x0-10)) > 1e-4 || math.Abs(float64(bounds[1].x1-30)) > 1e-4 {
		t.Fatalf("marker 1 RTL split bounds = %+v, want [10, 30]", bounds[1])
	}
	// Zero-width cluster (cLeft == cRight) and non-overlapping cluster leave bounds unchanged.
	prev0 := bounds[0]
	accumulateClusters(active, bounds, 0, 12, 0, 1, 5, 5, false, &cursor)
	if bounds[0] != prev0 {
		t.Fatalf("zero-width cluster mutated bounds: %+v vs %+v", bounds[0], prev0)
	}
	// Backtrack when cursor is past len(active).
	cursor = len(active)
	accumulateClusters(active, bounds, 0, 12, 0, 2, 0, 20, false, &cursor)
	if cursor != 0 || bounds[0].x0 != 0 {
		t.Fatalf("backtrack from end: cursor=%d bounds[0]=%+v", cursor, bounds[0])
	}

	// shapeRichLayout dispatch between withFn and ctxFn.
	var usedWith, usedCtx bool
	withFn := func([]ui.Span, s.Attr, ui.TextShape) int {
		usedWith = true
		return 1
	}
	ctxFn := func(*ui.Context, []ui.Span, s.Attr, float32) int {
		usedCtx = true
		return 2
	}
	if got := shapeRichLayout(nil, nil, s.Attr{}, 100, false, withFn, ctxFn); got != 1 || !usedWith || usedCtx {
		t.Fatalf("nil context dispatch = %d (with=%t ctx=%t)", got, usedWith, usedCtx)
	}
	usedWith, usedCtx = false, false
	if got := shapeRichLayout(&ui.Context{}, nil, s.Attr{}, 100, true, withFn, ctxFn); got != 1 || !usedWith || usedCtx {
		t.Fatalf("RTL dispatch = %d (with=%t ctx=%t)", got, usedWith, usedCtx)
	}
	usedWith, usedCtx = false, false
	if got := shapeRichLayout(&ui.Context{}, nil, s.Attr{}, 100, false, withFn, ctxFn); got != 2 || usedWith || !usedCtx {
		t.Fatalf("LTR non-nil ctx dispatch = %d (with=%t ctx=%t)", got, usedWith, usedCtx)
	}
}
