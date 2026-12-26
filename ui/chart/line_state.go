package chart

import (
	"github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// LineChartPoint is a host-labelled position. X must be finite and strictly
// increasing; unequal intervals keep their actual spacing. ID survives updates.
type LineChartPoint struct {
	// ID uniquely identifies this point within a snapshot and across updates.
	ID string
	// Label is the display text shown on axis ticks and inspection readouts.
	Label string
	// X is the finite, strictly increasing horizontal coordinate in host units.
	X float64
}

// LineChartSeries contains one value per point. NaN means missing, never zero.
// Color is optional; the default is assigned by stable series identity.
type LineChartSeries struct {
	// ID uniquely identifies this series across snapshots and legend toggles.
	ID string
	// Label is the display name shown in the legend and inspection readout.
	Label string
	// Values holds one observation per snapshot point, using math.NaN() for missing values.
	Values []float64
	// Color optionally overrides the theme series palette color for this series.
	Color style.Color
}

// LineChartSnapshot pairs strictly increasing X positions with series measured
// at those positions. Replace requires unique nonempty IDs within each list
// and one Y value per point per series. NaN leaves a gap.
type LineChartSnapshot struct {
	// Points lists the ordered X-axis coordinates and labels for the snapshot.
	Points []LineChartPoint
	// Series lists the measured series aligned one-to-one with Points.
	Series []LineChartSeries
}

// LineChartState belongs to one chart in one window. Replace detaches snapshots;
// inspection and legend visibility do not modify the host's data.
// Use the zero value and update it on the UI thread.
type LineChartState struct {
	updates      changes
	core         chartcore.TrendState
	seriesColors []style.Color
}

func sameSeriesColors(series []LineChartSeries, cached []style.Color) bool {
	if len(series) != len(cached) {
		return false
	}
	for i, ser := range series {
		if ser.Color != cached[i] {
			return false
		}
	}
	return true
}

func sameTrendSeries(s *chartcore.TrendState, src []LineChartSeries) bool {
	return s.SameSeriesValues(len(src), func(i int) (string, string, []float64) {
		ser := src[i]
		return ser.ID, ser.Label, ser.Values
	})
}

func trendSeries(src []LineChartSeries) []chartcore.TrendSeries {
	out := make([]chartcore.TrendSeries, len(src))
	for i, ser := range src {
		out[i] = chartcore.TrendSeries{ID: ser.ID, Label: ser.Label, Values: ser.Values}
	}
	return out
}

func cloneSeriesColors(src []LineChartSeries) []style.Color {
	colors := make([]style.Color, len(src))
	for i, ser := range src {
		colors[i] = ser.Color
	}
	return colors
}

func (s *LineChartState) sameCoreSnapshot(data LineChartSnapshot) bool {
	if !sameTrendSeries(&s.core, data.Series) {
		return false
	}
	return s.core.SamePoints(len(data.Points), func(i int) (string, string, float64) {
		p := data.Points[i]
		return p.ID, p.Label, p.X
	})
}

// Replace atomically accepts a complete snapshot. Invalid updates keep the last
// data, selection and visibility. An empty snapshot clears the chart.
// Repeating a snapshot preserves animation progress.
func (s *LineChartState) Replace(data LineChartSnapshot) error {
	sameColors := sameSeriesColors(data.Series, s.seriesColors)
	if s.core.Revision() != 0 && sameColors && s.sameCoreSnapshot(data) {
		return nil
	}
	points := make([]chartcore.TrendPoint, len(data.Points))
	for i, p := range data.Points {
		points[i] = chartcore.TrendPoint{ID: p.ID, Label: p.Label, X: p.X}
	}
	before := s.inspectionID()
	changed, err := s.core.Replace(chartcore.TrendSnapshot{Points: points, Series: trendSeries(data.Series)}, true)
	if err != nil {
		return err
	}
	if changed {
		s.seriesColors = cloneSeriesColors(data.Series)
		s.updates.replaced(before, s.inspectionID())
		notify(s.updates.data)
	}
	return nil
}

func (s *LineChartState) lineColor(t *theme.Tokens, seriesIdx int) style.Color {
	return seriesColorAt(&s.core, s.seriesColors, t, seriesIdx)
}

// SelectedID returns the original ID of the point under inspection, or an
// empty string if no point is under inspection.
func (s *LineChartState) SelectedID() string {
	return s.core.SelectedID()
}

// Inspect selects an original point for reading. An empty ID clears inspection.
func (s *LineChartState) Inspect(id string) bool {
	before := s.inspectionID()
	ok := s.core.Inspect(id)
	if ok {
		s.updates.host++
	}
	if before != s.inspectionID() {
		notify(s.updates.cursor)
	}
	return ok
}

// SetSeriesVisible changes only this chart's presentation, by original ID.
func (s *LineChartState) SetSeriesVisible(id string, visible bool) bool {
	before := s.SeriesVisible(id)
	ok := s.core.SetSeriesVisible(id, visible)
	if ok && before != visible {
		notify(s.updates.data)
	}
	return ok
}

// SeriesVisible reports whether id names a series in the current snapshot
// that is enabled for display. New series are visible by default.
func (s *LineChartState) SeriesVisible(id string) bool {
	return s.core.SeriesVisible(id)
}

func (s *LineChartState) layoutRevision() uint64 {
	return s.core.StructRev() + s.core.XGeomRev() + s.core.Visibility()
}
