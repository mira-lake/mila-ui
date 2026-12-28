package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
)

// AreaChartState retains caller-owned state for chart across frames.
// Area charts retain the same detached trend snapshots and original-ID
// inspection as line charts. Keep a distinct state for each actual instance.
type AreaChartState = LineChartState

// AreaChartSnapshot pairs ordered X positions with the original, unstacked
// observations. Series order determines the order of stacked bands.
type AreaChartSnapshot = LineChartSnapshot

// AreaChartPoint locates a sample by finite, strictly increasing X in host
// units. Inspection returns its original ID even when spacing is uneven.
type AreaChartPoint = LineChartPoint

// AreaChartSeries supplies one original Y value per point. NaN leaves a gap
// in this fill, or in the entire stack when the series is visible and stacked.
type AreaChartSeries = LineChartSeries

// AreaChartMode chooses fills to zero (AreaOverlay, the default), separate
// positive and negative stacks (AreaStacked), or shares of the visible
// nonnegative total on a 0..1 axis (AreaNormalized).
type AreaChartMode uint8

const (
	// AreaOverlay fills each visible series independently to the zero baseline.
	AreaOverlay AreaChartMode = iota
	// AreaStacked stacks positive and negative visible series into separate cumulative bands.
	AreaStacked
	// AreaNormalized plots visible nonnegative series as cumulative shares on a 0..1 domain.
	AreaNormalized
)

const (
	_ uint = uint(AreaOverlay) - uint(chartcore.AreaOverlay)
	_ uint = uint(chartcore.AreaOverlay) - uint(AreaOverlay)
	_ uint = uint(AreaStacked) - uint(chartcore.AreaStacked)
	_ uint = uint(chartcore.AreaStacked) - uint(AreaStacked)
	_ uint = uint(AreaNormalized) - uint(chartcore.AreaNormalized)
	_ uint = uint(chartcore.AreaNormalized) - uint(AreaNormalized)
)

// AreaChartOptions shares native axes, legends, inspection and host callbacks
// with LineChart. Normalized areas use a fixed 0..100% domain and nonnegative
// visible values. Hiding a series removes it from the stack and denominator.
type AreaChartOptions struct {
	LineChartOptions
	// Mode selects overlaid, stacked, or 100% normalized area bands; zero defaults to AreaOverlay.
	Mode AreaChartMode
	// Gradient enables vertical top-to-bottom fill gradients inside each area band when true.
	Gradient bool
}

// AreaChart fills between a zero baseline or stacked boundaries. Missing data
// in any visible component breaks the whole stack at that point, rather than
// silently treating an unknown component as zero.
func AreaChart(s *AreaChartState, o AreaChartOptions) ui.Element {
	if s == nil {
		panic("chart: AreaChart requires a non-nil *AreaChartState")
	}
	return trendChart(s, o.LineChartOptions, &o, plotPace())
}

// AreaGeometry is a detached snapshot of computed series bounds for inspection
// and testing. Its slices, including each Low and High row, belong to the caller.
type AreaGeometry struct {
	// Valid reports whether the snapshot satisfied the active area mode's domain constraints.
	Valid bool
	// Complete marks each point index where every visible series had a finite value.
	Complete []bool
	// Total holds the visible series sum at each point index.
	Total []float64
	// Low holds the baseline-side Y boundary for each series and point index.
	// For negative stacked or overlay values, Low is closer to zero than High so Low > High.
	Low [][]float64
	// High holds the outer (value-side) Y boundary for each series and point index.
	// For negative values, High lies below Low so Low > High.
	High [][]float64
}

// Geometry returns a detached snapshot for mode, reusing the internal geometry
// cache. Mutating the result does not change chart data, rendering or later calls.
func (s *LineChartState) Geometry(mode AreaChartMode) *AreaGeometry {
	g := s.core.AreaGeometry(chartcore.AreaMode(mode)).Clone()
	return &AreaGeometry{
		Valid:    g.Valid,
		Complete: g.Complete,
		Total:    g.Total,
		Low:      g.Low,
		High:     g.High,
	}
}

// HasCachedGeometry reports whether cached area geometry is currently retained.
func (s *LineChartState) HasCachedGeometry() bool { return s.core.HasCachedGeometry() }
