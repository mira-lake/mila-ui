package chart

import (
	"fmt"
	"math"
	"slices"

	"github.com/egoist/mygo/ui/chart"
)

// BarChartCategory preserves host order and original identity through ranking.
type BarChartCategory struct{ ID, Label string }

// BarChartSeries supplies one value per category in snapshot order. Values
// use the original measurement units. NaN marks a missing observation.
type BarChartSeries = LineChartSeries

// BarChartTarget is a known reference for a category. Omit unknown targets.
type BarChartTarget struct {
	CategoryID, Label string
	Value             float64
}

// BarChartSnapshot pairs categories in host order with their measured series
// and optional targets. Each target names a distinct existing category and
// uses the same units as the series. Normalized bars cannot display targets.
type BarChartSnapshot struct {
	Categories []BarChartCategory
	Series     []BarChartSeries
	Targets    []BarChartTarget
}

// BarChartState retains a detached category snapshot and local inspection.
// Keep one zero-initialized state per chart/window and update on the UI thread.
type BarChartState struct {
	trend      LineChartState
	targets    map[string]BarChartTarget
	geometry   *areaChartGeometry
	stackEnds  []barStackEnds
	categories barCategoryLayout
}

type barCategoryLayout struct {
	band         chart.Band
	centers      []float32
	bottom, left []chart.Tick
}

func barCategories(points []LineChartPoint) barCategoryLayout {
	labels := make([]string, len(points))
	for i, p := range points {
		labels[i] = p.Label
	}
	band := chart.NewBand(labels...).Padding(.3, .18)
	ticks := band.Ticks()
	left := slices.Clone(ticks)
	centers := make([]float32, len(ticks))
	for i, tick := range ticks {
		centers[i] = tick.At
		left[i].At = 1 - tick.At
	}
	return barCategoryLayout{band: band, centers: centers, bottom: barSparseTicks(ticks), left: left}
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
	s.categories = barCategories(points)
	return nil
}

func (s *BarChartState) barGeometry(mode BarChartMode) *areaChartGeometry {
	g := s.trend.areaGeometry(AreaChartMode(mode))
	if s.geometry == g {
		return g
	}
	s.geometry = g
	s.stackEnds = nil
	if mode == BarGrouped || !g.valid {
		return g
	}
	// Only the outermost nonempty segment on each side gets a rounded cap.
	// The shared bounds run from the baseline side toward the outside edge.
	s.stackEnds = make([]barStackEnds, len(g.complete))
	for k, series := range s.trend.data.Series {
		if s.trend.hidden[series.ID] {
			continue
		}
		for i, base := range g.low[k] {
			if !g.complete[i] {
				continue
			}
			edge := g.high[k][i]
			if edge > base {
				s.stackEnds[i].positive = k + 1
			} else if edge < base {
				s.stackEnds[i].negative = k + 1
			}
		}
	}
	return g
}

// SelectedID returns the original ID of the category under inspection, or an
// empty string if no category is under inspection.
func (s *BarChartState) SelectedID() string { return s.trend.SelectedID() }

// Inspect sets the category under inspection by its original ID. An empty ID
// clears inspection. It returns false only for an unknown nonempty ID, which
// leaves the current inspection in place.
func (s *BarChartState) Inspect(id string) bool { return s.trend.Inspect(id) }

// SetSeriesVisible shows or hides a series by its original ID. It returns
// whether the series exists, even if its visibility was already as requested.
func (s *BarChartState) SetSeriesVisible(id string, visible bool) bool {
	return s.trend.SetSeriesVisible(id, visible)
}

// SeriesVisible reports whether id names a series in the current snapshot
// that is enabled for display. New series are visible by default.
func (s *BarChartState) SeriesVisible(id string) bool { return s.trend.SeriesVisible(id) }
