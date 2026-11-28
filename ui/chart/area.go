package chart

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	AreaOverlay AreaChartMode = iota
	AreaStacked
	AreaNormalized
)

// AreaChartOptions shares native axes, legends, inspection and host callbacks
// with LineChart. Normalized areas use a fixed 0..100% domain and nonnegative
// visible values. Hiding a series removes it from the stack and denominator.
type AreaChartOptions struct {
	LineChartOptions
	Mode     AreaChartMode
	Gradient bool
}

// AreaChart fills between a zero baseline or stacked boundaries. Missing data
// in any visible component breaks the whole stack at that point, rather than
// silently treating an unknown component as zero.
func AreaChart(c *ui.Context, s *AreaChartState, o AreaChartOptions) ui.Element {
	if o.Mode == AreaNormalized {
		o.Range = nil
	}
	return trendChart(c, s, o.LineChartOptions, &o)
}

type areaChartGeometry struct {
	revision, visibility uint64
	mode                 AreaChartMode
	low, high            [][]float64
	total                []float64
	complete             []bool
	lo, hi               float64
	valid                bool
}

// areaGeometry owns composition for area and bar charts. Consumers treat the
// cached bounds, totals and coverage as read-only.
func (s *LineChartState) areaGeometry(mode AreaChartMode) *areaChartGeometry {
	if g := s.area; g != nil && g.revision == s.revision && g.visibility == s.visibility && g.mode == mode {
		return g
	}
	n := len(s.data.Points)
	g := &areaChartGeometry{revision: s.revision, visibility: s.visibility, mode: mode, low: make([][]float64, len(s.data.Series)), high: make([][]float64, len(s.data.Series)), total: make([]float64, n), complete: make([]bool, n), valid: mode <= AreaNormalized}
	var input [][]float64
	if mode != AreaOverlay {
		input = make([][]float64, len(s.data.Series))
	}
	visible := false
	for _, series := range s.data.Series {
		visible = visible || !s.hidden[series.ID]
	}
	for i := range n {
		g.complete[i] = visible
	}
	for k, series := range s.data.Series {
		hidden := s.hidden[series.ID]
		if mode == AreaOverlay {
			g.low[k], g.high[k] = make([]float64, n), series.Values
		} else if hidden {
			input[k] = make([]float64, n)
		} else {
			input[k] = series.Values
		}
		if hidden {
			continue
		}
		for i, v := range series.Values {
			if math.IsNaN(v) {
				g.complete[i] = false
				continue
			}
			if mode == AreaNormalized && v < 0 {
				g.valid = false
			}
			g.total[i] += v
			if mode == AreaOverlay {
				g.lo, g.hi = min(g.lo, v), max(g.hi, v)
			}
		}
	}
	if mode != AreaOverlay {
		// Missing components break their whole stack. Only complete stacks
		// need numeric headroom, since no part of a gap is drawn.
		for i, total := range g.total {
			if g.complete[i] && (!lineFinite(total) || math.Abs(total) > math.MaxFloat64/8) {
				g.valid = false
			}
		}
		stacks := chart.Stack(input, chart.StackStandard)
		for k, stack := range stacks {
			visible := !s.hidden[s.data.Series[k].ID]
			g.low[k], g.high[k] = make([]float64, n), make([]float64, n)
			for i, segment := range stack {
				if !g.complete[i] {
					g.low[k][i], g.high[k][i] = math.NaN(), math.NaN()
					continue
				}
				g.low[k][i], g.high[k][i] = segment.Lo, segment.Hi
				if input[k][i] < 0 {
					g.low[k][i], g.high[k][i] = segment.Hi, segment.Lo
				}
				// A small signed sum does not bound either side of a stack.
				for _, bound := range []float64{segment.Lo, segment.Hi} {
					if !lineFinite(bound) || math.Abs(bound) > math.MaxFloat64/8 {
						g.valid = false
					}
				}
				if visible && mode != AreaNormalized {
					g.lo = min(g.lo, segment.Lo, segment.Hi)
					g.hi = max(g.hi, segment.Lo, segment.Hi)
				}
				if mode == AreaNormalized && g.total[i] > 0 {
					g.low[k][i] = stackFraction(g.low[k][i], g.total[i])
					g.high[k][i] = stackFraction(g.high[k][i], g.total[i])
				}
			}
		}
	}
	s.area = g
	return g
}

func stackFraction(part, total float64) float64 {
	// A reciprocal can overflow for subnormal totals. Dividing directly
	// also keeps large observations bounded before scaling to a percentage.
	return part / total
}

func normalizedScale() (chart.Linear, []chart.Tick) {
	y := chart.NewLinear(0, 1)
	y.Format = func(v float64) string { return fmt.Sprintf("%.0f%%", 100*v) }
	return y, y.Ticks(4)
}

func (g *areaChartGeometry) scale(o AreaChartOptions) (chart.Linear, []chart.Tick) {
	if o.Mode == AreaNormalized {
		return normalizedScale()
	}
	lo, hi := g.lo, g.hi
	for _, threshold := range o.Thresholds {
		if lineFinite(threshold.Value) && math.Abs(threshold.Value) <= math.MaxFloat64/8 {
			lo, hi = min(lo, threshold.Value), max(hi, threshold.Value)
		}
	}
	if lo == hi {
		hi = lo + 1
	} else {
		pad := (hi - lo) * .1
		if lo < 0 {
			lo -= pad
		}
		if hi > 0 {
			hi += pad
		}
	}
	y := chart.NewLinear(lo, hi)
	// Native round-tick reciprocals can overflow below the normal range.
	// Keep the actual domain rather than adopting a collapsed/NaN nice scale.
	if hi-lo >= 4*0x1p-1022 {
		y = y.Nice(4)
	}
	if o.Range != nil {
		y = chart.NewLinear(o.Range.Min, o.Range.Max)
	}
	y.Format = axisTickFormatter(y, o.FormatValue)
	var ticks []chart.Tick
	if y.Hi-y.Lo >= 4*0x1p-1022 {
		ticks = y.Ticks(4)
		if y.Format == nil {
			ticks = trimDefaultTicks(ticks)
		}
	}
	if len(ticks) == 0 {
		for _, value := range []float64{y.Lo, y.Hi} {
			label := fmt.Sprintf("%g", value)
			if y.Format != nil {
				label = y.Format(value)
			}
			ticks = append(ticks, chart.Tick{At: y.At(value), Value: value, Label: label})
		}
	}
	return y, ticks
}

func chartSeriesValue(c *ui.Context, value float64, g *areaChartGeometry, i int, format func(float64) string) string {
	if math.IsNaN(value) {
		return i18n.Text(c, "lineMissing", nil)
	}
	text := format(value)
	if g != nil && g.mode == AreaNormalized {
		if !g.complete[i] {
			return text + " · " + i18n.Text(c, "areaShareUnknown", nil)
		}
		if g.total[i] == 0 {
			return text + " · —"
		}
		return text + fmt.Sprintf(" · %.1f%%", 100*stackFraction(value, g.total[i]))
	}
	return text
}

func stackTotal(c *ui.Context, g *areaChartGeometry, i int, format func(float64) string) string {
	if g.complete[i] {
		return format(g.total[i])
	}
	return i18n.Text(c, "lineMissing", nil)
}

func compositionReading(c *ui.Context, s *LineChartState, g *areaChartGeometry, i int, format func(float64) string, unit string) string {
	var b strings.Builder
	b.WriteString(s.data.Points[i].Label)
	for _, series := range s.data.Series {
		if s.hidden[series.ID] {
			continue
		}
		fmt.Fprintf(&b, ", %s: %s %s", series.Label, chartSeriesValue(c, series.Values[i], g, i, format), unit)
	}
	if g.mode != AreaOverlay {
		fmt.Fprintf(&b, ", %s: %s %s", i18n.Text(c, "areaTotal", nil), stackTotal(c, g, i, format), unit)
	}
	return b.String()
}

// AreaGeometry is a detached snapshot of computed series bounds for inspection
// and testing. Its slices, including each Low and High row, belong to the caller.
type AreaGeometry struct {
	Valid    bool
	Complete []bool
	Total    []float64
	Low      [][]float64
	High     [][]float64
}

// Geometry returns a detached snapshot for mode, reusing the internal geometry
// cache. Mutating the result does not change chart data, rendering or later calls.
func (s *LineChartState) Geometry(mode AreaChartMode) *AreaGeometry {
	g := s.areaGeometry(mode)
	snapshot := &AreaGeometry{
		Valid: g.valid, Complete: slices.Clone(g.complete), Total: slices.Clone(g.total),
		Low: make([][]float64, len(g.low)), High: make([][]float64, len(g.high)),
	}
	for k := range g.low {
		snapshot.Low[k] = slices.Clone(g.low[k])
		snapshot.High[k] = slices.Clone(g.high[k])
	}
	return snapshot
}

// HasCachedGeometry reports whether cached area geometry is currently retained.
func (s *LineChartState) HasCachedGeometry() bool { return s.area != nil }
