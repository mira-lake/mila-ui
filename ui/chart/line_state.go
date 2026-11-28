package chart

import (
	"fmt"
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

// LineChartPoint is a host-labelled position. X must be finite and strictly
// increasing; unequal intervals keep their actual spacing. ID survives updates.
type LineChartPoint struct {
	ID, Label string
	X         float64
}

// LineChartSeries contains one value per point. NaN means missing, never zero.
// Color is optional; the default is assigned by stable series identity.
type LineChartSeries struct {
	ID, Label string
	Values    []float64
	Color     ui.Color
}

// LineChartSnapshot pairs strictly increasing X positions with series measured
// at those positions. Replace requires unique nonempty IDs within each list
// and one Y value per point per series. NaN leaves a gap.
type LineChartSnapshot struct {
	Points []LineChartPoint
	Series []LineChartSeries
}

// Formatters can distinguish signed zero, and overlay geometry exposes the
// original samples, including the bit patterns of missing values.
func sameChartValue(a, b float64) bool {
	return math.Float64bits(a) == math.Float64bits(b)
}

func sameLineChartPoint(a, b LineChartPoint) bool {
	return sameChartValue(a.X, b.X) && a.ID == b.ID && a.Label == b.Label
}

func (a LineChartSnapshot) equal(b LineChartSnapshot) bool {
	if len(a.Points) != len(b.Points) || len(a.Series) != len(b.Series) {
		return false
	}
	for i, series := range a.Series {
		other := b.Series[i]
		if series.ID != other.ID || series.Label != other.Label || series.Color != other.Color ||
			(series.Values == nil) != (other.Values == nil) || !slices.EqualFunc(series.Values, other.Values, sameChartValue) {
			return false
		}
	}
	return slices.EqualFunc(a.Points, b.Points, sameLineChartPoint)
}

// LineChartState belongs to one chart in one window. Replace detaches snapshots;
// inspection and legend visibility do not modify the host's data.
// Use the zero value and update it on the UI thread.
type LineChartState struct {
	data       LineChartSnapshot
	revision   uint64
	xs         []float32
	xTicks     []chart.Tick
	extent     lineExtent
	hasValues  []bool
	selected   int
	ready      bool
	hidden     map[string]bool
	colors     map[string]int
	nextColor  int
	visibility uint64
	area       *areaChartGeometry
}

type lineExtent struct {
	lo, hi float64
	known  bool
}

func (e *lineExtent) include(v float64) {
	if !e.known {
		e.lo, e.hi, e.known = v, v, true
		return
	}
	e.lo, e.hi = min(e.lo, v), max(e.hi, v)
}

// Replace atomically accepts a complete snapshot. Invalid updates keep the last
// data, selection and visibility. An empty snapshot clears the chart.
// Repeating a snapshot preserves animation progress.
func (s *LineChartState) Replace(data LineChartSnapshot) error {
	if s.revision != 0 && s.data.equal(data) {
		return nil
	}
	ids := make(map[string]bool, len(data.Points))
	samePoints := len(data.Points) == len(s.data.Points)
	for i, p := range data.Points {
		if p.ID == "" || ids[p.ID] || math.IsNaN(p.X) || math.IsInf(p.X, 0) || (i > 0 && p.X <= data.Points[i-1].X) {
			return fmt.Errorf("line chart: invalid point at %d", i)
		}
		ids[p.ID] = true
		samePoints = samePoints && sameLineChartPoint(p, s.data.Points[i])
	}
	ids = make(map[string]bool, len(data.Series))
	var extent lineExtent
	hasValues := make([]bool, len(data.Series))
	for i, series := range data.Series {
		if series.ID == "" || ids[series.ID] || len(series.Values) != len(data.Points) {
			return fmt.Errorf("line chart: invalid series at %d", i)
		}
		ids[series.ID] = true
		for _, v := range series.Values {
			if math.IsInf(v, 0) || math.Abs(v) > math.MaxFloat64/8 {
				return fmt.Errorf("line chart: value exceeds drawable range in series %q", series.ID)
			}
			if !math.IsNaN(v) {
				extent.include(v)
				hasValues[i] = true
			}
		}
	}
	if len(data.Points) > 1 && math.IsInf(data.Points[len(data.Points)-1].X-data.Points[0].X, 0) {
		return fmt.Errorf("line chart: x range exceeds numerical limits")
	}
	selected := s.SelectedID()
	next := LineChartSnapshot{Points: slices.Clone(data.Points), Series: slices.Clone(data.Series)}
	colors, hidden := make(map[string]int, len(data.Series)), make(map[string]bool, len(data.Series))
	for i := range next.Series {
		v := &next.Series[i]
		v.Values = slices.Clone(v.Values)
		color, ok := s.colors[v.ID]
		if !ok {
			color = s.nextColor
			s.nextColor++
		}
		colors[v.ID], hidden[v.ID] = color, s.hidden[v.ID]
	}
	s.data, s.colors, s.hidden = next, colors, hidden
	if !samePoints {
		// Existing plots can still read the previous positions and labels.
		// Compute new slices on demand for the next trend plot.
		s.xs, s.xTicks = nil, nil
	}
	s.extent, s.hasValues = extent, hasValues
	s.selected, s.ready = -1, true
	for i, p := range next.Points {
		if p.ID == selected {
			s.selected = i
			break
		}
	}
	s.revision++
	s.area = nil
	return nil
}

func (s *LineChartState) xAxis() ([]float32, []chart.Tick) {
	if s.xs == nil {
		s.xs = lineXPositions(s.data.Points)
		s.xTicks = lineXTicks(s.data.Points, s.xs)
	}
	return s.xs, s.xTicks
}

// SelectedID returns the original ID of the point under inspection, or an
// empty string if no point is under inspection.
func (s *LineChartState) SelectedID() string {
	if s.ready && s.selected >= 0 && s.selected < len(s.data.Points) {
		return s.data.Points[s.selected].ID
	}
	return ""
}

// Inspect selects an original point for reading. An empty ID clears inspection.
func (s *LineChartState) Inspect(id string) bool {
	if id == "" {
		s.selected, s.ready = -1, true
		return true
	}
	for i, p := range s.data.Points {
		if p.ID == id {
			s.selected, s.ready = i, true
			return true
		}
	}
	return false
}

// SetSeriesVisible changes only this chart's presentation, by original ID.
func (s *LineChartState) SetSeriesVisible(id string, visible bool) bool {
	if _, ok := s.colors[id]; !ok {
		return false
	}
	if s.hidden[id] != !visible {
		s.visibility++
	}
	s.hidden[id] = !visible
	return true
}

// SeriesVisible reports whether id names a series in the current snapshot
// that is enabled for display. New series are visible by default.
func (s *LineChartState) SeriesVisible(id string) bool {
	_, exists := s.colors[id]
	return exists && !s.hidden[id]
}
