package chart

import (
	"fmt"
	"math"
	"math/big"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

// PieChartItem is one nonnegative category. NaN means unknown, never zero.
// IDs and optional colors keep their meaning when the host reorders items.
type PieChartItem struct {
	ID, Label string
	Value     float64
	Color     ui.Color
}

// PieChartSnapshot contains the categories in clockwise order from twelve o'clock.
type PieChartSnapshot struct{ Items []PieChartItem }

// PieChartState holds one detached snapshot and local reading/visibility state.
// Keep a separate zero value per chart/window; update it on the UI thread.
type PieChartState struct {
	legend    LineChartState
	inspected string
	geometry  *pieChartGeometry
}

const pieValueLimit = math.MaxFloat64 / 8

// Replace atomically adopts categories, preserving reading and visibility by ID.
// Invalid updates keep the previous snapshot. Empty Items clears the chart.
// Repeating a snapshot preserves animation progress.
func (s *PieChartState) Replace(data PieChartSnapshot) error {
	sameItems := s.legend.revision != 0 && slices.EqualFunc(data.Items, s.legend.data.Series, func(item PieChartItem, series LineChartSeries) bool {
		return item.ID == series.ID && item.Label == series.Label && item.Color == series.Color && sameChartValue(item.Value, series.Values[0])
	})
	if !sameItems {
		if err := s.replaceLegend(data.Items); err != nil {
			return err
		}
		s.geometry = nil
	}
	// A legend click can hide the inspected item between view builds.
	if s.inspected != "" && !s.ItemVisible(s.inspected) {
		s.inspected = ""
	}
	return nil
}

func (s *PieChartState) replaceLegend(items []PieChartItem) error {
	next := LineChartSnapshot{}
	if len(items) > 0 {
		next.Points = []LineChartPoint{{ID: "composition"}}
	}
	upper := 0.0
	for _, item := range items {
		if !math.IsNaN(item.Value) {
			if item.Value < 0 || item.Value > pieValueLimit {
				return fmt.Errorf("pie chart: unsupported value for %q", item.ID)
			}
			if item.Value > 0 {
				upper = math.Nextafter(upper+item.Value, math.Inf(1))
			}
		}
		next.Series = append(next.Series, LineChartSeries{ID: item.ID, Label: item.Label, Values: []float64{item.Value}, Color: item.Color})
	}
	// The rounded-up bound handles ordinary data. Near the limit, compare the
	// exact sum so adding a tiny value to a large one cannot depend on order.
	if upper > pieValueLimit && pieSumExceedsLimit(items) {
		return fmt.Errorf("pie chart: sum exceeds supported range")
	}
	if err := s.legend.Replace(next); err != nil {
		return fmt.Errorf("pie chart: %w", err)
	}
	return nil
}

func pieSumExceedsLimit(items []PieChartItem) bool {
	var total, value big.Rat
	limit := new(big.Rat).SetFloat64(pieValueLimit)
	for _, item := range items {
		if item.Value > 0 {
			total.Add(&total, value.SetFloat64(item.Value))
			if total.Cmp(limit) > 0 {
				return true
			}
		}
	}
	return false
}

// InspectedID returns the ID of the category under inspection, or an empty
// string if none is inspected. Inspection is independent of PieChartOptions.SelectedID.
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

// SetItemVisible sets whether the pie includes the category with the given ID.
// Hiding the inspected category clears inspection. It returns whether the ID exists.
func (s *PieChartState) SetItemVisible(id string, visible bool) bool {
	if !s.legend.SetSeriesVisible(id, visible) {
		return false
	}
	if !visible && s.inspected == id {
		s.inspected = ""
	}
	return true
}

// ItemVisible reports whether id names a category included in the current
// composition. A visible category can have a zero or unknown value.
func (s *PieChartState) ItemVisible(id string) bool { return s.legend.SeriesVisible(id) }

type pieChartGeometry struct {
	revision, visibility uint64
	donut                bool
	total                float64
	complete             bool
	visible              []string
	ids                  []string
	indices              []int
	slices               []chart.Slice
}

func (s *PieChartState) composition(donut bool) *pieChartGeometry {
	if g := s.geometry; g != nil && g.revision == s.legend.revision && g.visibility == s.legend.visibility && g.donut == donut {
		return g
	}
	g := &pieChartGeometry{revision: s.legend.revision, visibility: s.legend.visibility, donut: donut, complete: true}
	values := []float64{}
	for i, item := range s.legend.data.Series {
		if s.legend.hidden[item.ID] {
			continue
		}
		g.visible = append(g.visible, item.ID)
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
		// Solid pies have inner radius 0, where angular padding creates tapered
		// V-shaped cracks. Keep solid pies flush and seamless; reserve parallel
		// geometric gaps for donuts where inner > 0 produces uniform-width
		// breathing space against the enclosing surface, capped for tiny slices.
		pad := 0.0
		if donut && len(values) > 1 {
			minShare := values[0]
			for _, v := range values[1:] {
				minShare = min(minShare, v)
			}
			pad = min(0.028, minShare*2*math.Pi*0.25)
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
