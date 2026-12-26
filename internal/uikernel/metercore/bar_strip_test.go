package metercore

import (
	"math"
	"testing"
)

func TestResolveBarStripDimensions(t *testing.T) {
	def := ResolveBarStripDimensions(0, -1, float32(math.NaN()))
	if def.BarHeight != DefaultBarStripHeight || def.BarWidth != DefaultBarStripBarWidth ||
		def.MinTileWidth != DefaultBarStripMinTileWidth || def.MaxTileWidth != DefaultBarStripMaxTileWidth {
		t.Fatalf("unexpected defaults: %+v", def)
	}

	clamped := ResolveBarStripDimensions(44, 80, 60)
	if clamped.BarHeight != 44 || clamped.MinTileWidth != 80 || clamped.MaxTileWidth != 80 {
		t.Fatalf("expected MaxTileWidth clamped to MinTileWidth: %+v", clamped)
	}
}

func TestBarStripScaleAndShare(t *testing.T) {
	samples := []BarStripSample{
		{Value: 12},
		{Value: 0},
		{Value: 1, Projection: 50},
		{Value: 999, Unknown: true},
		{Value: math.NaN(), Projection: math.Inf(1)},
		{Value: -5, Projection: -2},
	}

	if got := BarStripScale(samples, 0); got != 50 {
		t.Fatalf("BarStripScale auto = %v, want 50", got)
	}
	if got := BarStripScale(samples, 100); got != 100 {
		t.Fatalf("BarStripScale explicit = %v, want 100", got)
	}
	if got := BarStripScale([]BarStripSample{{Value: 0}, {Unknown: true}}, 0); got != 0 {
		t.Fatalf("BarStripScale zero-only = %v, want 0", got)
	}

	tiny := ComputeBarStripShare(BarStripSample{Value: 1, Projection: 50}, 50)
	if !tiny.Known || tiny.Observed != MinBarStripPositiveShare || tiny.Projected != 1 {
		t.Fatalf("tiny positive share = %+v, want known observed=%v projected=1", tiny, MinBarStripPositiveShare)
	}

	zero := ComputeBarStripShare(BarStripSample{Value: 0}, 50)
	if !zero.Known || zero.Observed != 0 || zero.Projected != 0 {
		t.Fatalf("zero share = %+v, want known 0/0", zero)
	}

	unkWithProj := ComputeBarStripShare(BarStripSample{Value: 20, Projection: 25, Unknown: true}, 50)
	if unkWithProj.Known || unkWithProj.Observed != 0 || unkWithProj.Projected != 0.5 {
		t.Fatalf("unknown with projection = %+v, want unknown 0/0.5", unkWithProj)
	}

	shorterProj := ComputeBarStripShare(BarStripSample{Value: 40, Projection: 20}, 50)
	if !shorterProj.Known || shorterProj.Observed != 0.8 || shorterProj.Projected != 0 {
		t.Fatalf("projection below value = %+v, want 0.8/0", shorterProj)
	}

	overflowObs := ComputeBarStripShare(BarStripSample{Value: 2, Projection: 4}, math.SmallestNonzeroFloat64)
	if !overflowObs.Known || overflowObs.Observed != 1 || overflowObs.Projected != 0 {
		t.Fatalf("overflow observed share = %+v, want known 1/0", overflowObs)
	}
	overflowProj := ComputeBarStripShare(BarStripSample{Value: 0, Projection: 2}, math.SmallestNonzeroFloat64)
	if !overflowProj.Known || overflowProj.Observed != 0 || overflowProj.Projected != 1 {
		t.Fatalf("overflow projected share = %+v, want known 0/1", overflowProj)
	}

	obsH, projH := BarStripFillHeights(tiny, 40)
	if obsH <= 0 || projH != 40 || obsH >= projH {
		t.Fatalf("fill heights = (%v, %v)", obsH, projH)
	}
	if o, p := BarStripFillHeights(tiny, 0); o != 0 || p != 0 {
		t.Fatalf("zero track height = (%v, %v), want 0, 0", o, p)
	}
}

func TestBarStripProjectionAtVisibleFloor(t *testing.T) {
	got := ComputeBarStripShare(BarStripSample{Value: 1, Projection: 7}, 100)
	if got.Observed != MinBarStripPositiveShare || got.Projected != 0 {
		t.Errorf("coincident heights: %+v", got)
	}
}
