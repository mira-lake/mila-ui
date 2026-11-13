package chart

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"math"
)

// PieChartItem is one nonnegative category. NaN means unknown, never zero.
// IDs and optional colors keep their meaning when the host reorders items.
type PieChartItem struct {
	ID, Label string
	Value     float64
	Color     ui.Color
}

// PieChartSnapshot defines a chart model or configuration value.
type PieChartSnapshot struct{ Items []PieChartItem }

// PieChartState holds one detached snapshot and local reading/visibility state.
// Keep a separate zero value per chart/window; update it on the UI thread.
type PieChartState struct {
	legend    LineChartState
	inspected string
	geometry  *pieChartGeometry
}

// Replace atomically adopts categories, preserving reading and visibility by ID.
// Invalid updates keep the previous snapshot. Empty Items clears the chart.
func (s *PieChartState) Replace(data PieChartSnapshot) error {
	next := LineChartSnapshot{}
	if len(data.Items) > 0 {
		next.Points = []LineChartPoint{{ID: "composition"}}
	}
	total := 0.0
	for _, item := range data.Items {
		if !math.IsNaN(item.Value) {
			if item.Value < 0 || !lineFinite(item.Value) || item.Value > math.MaxFloat64/8-total {
				return fmt.Errorf("pie chart: unsupported value for %q", item.ID)
			}
			total += item.Value
		}
		next.Series = append(next.Series, LineChartSeries{ID: item.ID, Label: item.Label, Values: []float64{item.Value}, Color: item.Color})
	}
	if err := s.legend.Replace(next); err != nil {
		return fmt.Errorf("pie chart: %w", err)
	}
	if !s.ItemVisible(s.inspected) {
		s.inspected = ""
	}
	s.geometry = nil
	return nil
}

// InspectedID performs the InspectedID operation on this chart state.
func (s *PieChartState) InspectedID() string { return s.inspected }

// Inspect reads a visible category without selecting a host filter.
// An empty ID clears reading. Zero and unknown values remain readable.
func (s *PieChartState) Inspect(id string) bool {
	if id != "" && !s.ItemVisible(id) {
		return false
	}
	s.inspected = id
	return true
}

// SetItemVisible performs the SetItemVisible operation on this chart state.
func (s *PieChartState) SetItemVisible(id string, visible bool) bool {
	if !s.legend.SetSeriesVisible(id, visible) {
		return false
	}
	if !visible && s.inspected == id {
		s.inspected = ""
	}
	return true
}

// ItemVisible performs the ItemVisible operation on this chart state.
func (s *PieChartState) ItemVisible(id string) bool { return s.legend.SeriesVisible(id) }

type pieChartGeometry struct {
	revision, visibility uint64
	total                float64
	complete             bool
	visible              []int
	ids                  []string
	indices              []int
	slices               []chart.Slice
}

func (s *PieChartState) composition() *pieChartGeometry {
	if g := s.geometry; g != nil && g.revision == s.legend.revision && g.visibility == s.legend.visibility {
		return g
	}
	g := &pieChartGeometry{revision: s.legend.revision, visibility: s.legend.visibility, complete: true}
	values := []float64{}
	for i, item := range s.legend.data.Series {
		if s.legend.hidden[item.ID] {
			continue
		}
		g.visible = append(g.visible, i)
		v := item.Values[0]
		if math.IsNaN(v) {
			g.complete = false
		} else {
			g.total += v
			if v > 0 {
				g.ids = append(g.ids, item.ID)
				g.indices = append(g.indices, i)
				values = append(values, v)
			}
		}
	}
	if g.complete {
		// Normalize before native Pie's reciprocal so subnormal totals cannot
		// overflow its scale factor, and very large totals keep their shares.
		if g.total > 0 {
			for i := range values {
				values[i] /= g.total
			}
		}
		pad := .025
		if len(values) == 1 {
			pad = 0
		}
		g.slices = chart.Pie(values, pad)
	} else {
		// Unknown categories have no known fraction of the whole.
		g.ids = nil
		g.indices = nil
	}
	s.geometry = g
	return g
}
