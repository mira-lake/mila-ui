package chart

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"math"
	"slices"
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

// LineChartState belongs to one chart in one window. Replace detaches snapshots;
// inspection and legend visibility do not modify the host's data.
// Use the zero value and update it on the UI thread.
type LineChartState struct {
	data       LineChartSnapshot
	revision   uint64
	selected   int
	ready      bool
	hidden     map[string]bool
	colors     map[string]int
	nextColor  int
	visibility uint64
	area       *areaChartGeometry
}

// Replace atomically accepts a complete snapshot. Invalid updates keep the last
// data, selection and visibility. An empty snapshot clears the chart.
func (s *LineChartState) Replace(data LineChartSnapshot) error {
	ids := make(map[string]bool, len(data.Points))
	for i, p := range data.Points {
		if p.ID == "" || ids[p.ID] || math.IsNaN(p.X) || math.IsInf(p.X, 0) || (i > 0 && p.X <= data.Points[i-1].X) {
			return fmt.Errorf("line chart: invalid point at %d", i)
		}
		ids[p.ID] = true
	}
	ids = make(map[string]bool, len(data.Series))
	for i, series := range data.Series {
		if series.ID == "" || ids[series.ID] || len(series.Values) != len(data.Points) {
			return fmt.Errorf("line chart: invalid series at %d", i)
		}
		ids[series.ID] = true
		for _, v := range series.Values {
			if math.IsInf(v, 0) || math.Abs(v) > math.MaxFloat64/8 {
				return fmt.Errorf("line chart: value exceeds drawable range in series %q", series.ID)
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
