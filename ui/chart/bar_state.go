package chart

import (
	"fmt"
	"math"
)

// BarChartCategory preserves host order and original identity through ranking.
type BarChartCategory struct{ ID, Label string }

// BarChartSeries defines a chart model or configuration value.
type BarChartSeries = LineChartSeries

// BarChartTarget is a known reference for a category. Omit unknown targets.
type BarChartTarget struct {
	CategoryID, Label string
	Value             float64
}

// BarChartSnapshot defines a chart model or configuration value.
type BarChartSnapshot struct {
	Categories []BarChartCategory
	Series     []BarChartSeries
	Targets    []BarChartTarget
}

// BarChartState retains a detached category snapshot and local inspection.
// Keep one zero-initialized state per chart/window and update on the UI thread.
type BarChartState struct {
	trend     LineChartState
	targets   map[string]BarChartTarget
	geometry  *areaChartGeometry
	stackEnds []barStackEnds
}

// A zero end means that side has no nonempty segment. Other ends are
// one-based series indices, so a fresh slice also describes stack gaps.
type barStackEnds struct{ positive, negative int }

// Replace validates the whole update before adopting it. Reordering preserves
// inspection and legend visibility by original IDs, never by rank or label.
func (s *BarChartState) Replace(data BarChartSnapshot) error {
	points := make([]LineChartPoint, len(data.Categories))
	ids := make(map[string]bool, len(points))
	for i, p := range data.Categories {
		points[i] = LineChartPoint{ID: p.ID, Label: p.Label, X: float64(i)}
		ids[p.ID] = true
	}
	targets := make(map[string]BarChartTarget, len(data.Targets))
	for _, t := range data.Targets {
		_, duplicate := targets[t.CategoryID]
		if !ids[t.CategoryID] || duplicate || !lineFinite(t.Value) || math.Abs(t.Value) > math.MaxFloat64/8 {
			return fmt.Errorf("bar chart: invalid target for %q", t.CategoryID)
		}
		targets[t.CategoryID] = t
	}
	if err := s.trend.Replace(LineChartSnapshot{Points: points, Series: data.Series}); err != nil {
		return fmt.Errorf("bar chart: %w", err)
	}
	s.targets = targets
	s.geometry = nil
	s.stackEnds = nil
	return nil
}

func (s *BarChartState) barGeometry(mode BarChartMode) *areaChartGeometry {
	g := s.trend.areaGeometry(AreaChartMode(mode))
	if s.geometry == g {
		return g
	}
	s.stackEnds = nil
	if mode != BarGrouped {
		s.stackEnds = make([]barStackEnds, len(g.complete))
	}
	if mode == BarNormalized {
		// Divide boundaries directly. Native normalized stacks multiply by
		// 1/total, which overflows for supported subnormal observations.
		for i, total := range g.total {
			if !g.complete[i] || total == 0 {
				continue
			}
			sum := 0.0
			for k, series := range s.trend.data.Series {
				if s.trend.hidden[series.ID] {
					continue
				}
				g.low[k][i] = sum / total
				sum += series.Values[i]
				g.high[k][i] = sum / total
				if g.low[k][i] < g.high[k][i] {
					s.stackEnds[i].positive = k + 1
				}
			}
		}
	}
	visible := false
	for k, series := range s.trend.data.Series {
		if s.trend.hidden[series.ID] {
			continue
		}
		visible = true
		if mode == BarStacked {
			for i, low := range g.low[k] {
				if !g.complete[i] {
					continue
				}
				// A cancelling signed total does not bound either side of a stack.
				high := g.high[k][i]
				if !lineFinite(low) || !lineFinite(high) || math.Abs(low) > math.MaxFloat64/8 || math.Abs(high) > math.MaxFloat64/8 {
					g.valid = false
					continue
				}
				if low == high {
					continue
				}
				if series.Values[i] > 0 {
					s.stackEnds[i].positive = k + 1
				} else if series.Values[i] < 0 {
					s.stackEnds[i].negative = k + 1
				}
			}
		}
	}
	if !visible {
		for i := range g.complete {
			g.complete[i] = false
		}
	}
	s.geometry = g
	return g
}

// SelectedID performs the SelectedID operation on this chart state.
func (s *BarChartState) SelectedID() string { return s.trend.SelectedID() }

// Inspect performs the Inspect operation on this chart state.
func (s *BarChartState) Inspect(id string) bool { return s.trend.Inspect(id) }

// SetSeriesVisible performs the SetSeriesVisible operation on this chart state.
func (s *BarChartState) SetSeriesVisible(id string, visible bool) bool {
	return s.trend.SetSeriesVisible(id, visible)
}

// SeriesVisible performs the SeriesVisible operation on this chart state.
func (s *BarChartState) SeriesVisible(id string) bool { return s.trend.SeriesVisible(id) }
