package chart

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
)

// PieChartItem is one nonnegative category. NaN means unknown, never zero.
// IDs and optional colors keep their meaning when the host reorders items.
type PieChartItem struct {
	// ID uniquely identifies this category across updates, colors, and legend visibility.
	ID string
	// Label is the display name shown in the legend and inspection readout.
	Label string
	// Value is the nonnegative numeric magnitude; math.NaN() represents an unknown value.
	Value float64
	// Color optionally overrides the theme series palette color for this slice.
	Color style.Color
}

// PieChartSnapshot contains the categories in clockwise order from twelve o'clock.
type PieChartSnapshot struct {
	// Items lists the ordered pie categories starting clockwise from twelve o'clock.
	Items []PieChartItem
}

// PieChartState holds one detached snapshot and local reading/visibility state.
// Keep a separate zero value per chart/window; update it on the UI thread.
type PieChartState struct {
	updates    changes
	core       chartcore.PieState
	itemColors []style.Color
	topology   uint64
}

func (s *PieChartState) sameItemColors(items []PieChartItem) bool {
	if len(items) != len(s.itemColors) {
		return false
	}
	for i, item := range items {
		if item.Color != s.itemColors[i] {
			return false
		}
	}
	return true
}

func (s *PieChartState) sameCoreItems(items []PieChartItem) bool {
	seriesList := s.core.Legend.Series()
	if len(items) != len(seriesList) {
		return false
	}
	for i, item := range items {
		ser := seriesList[i]
		if item.ID != ser.ID || item.Label != ser.Label ||
			len(ser.Values) == 0 || !chartcore.SameValue(item.Value, ser.Values[0]) {
			return false
		}
	}
	return true
}

// Replace atomically adopts categories, preserving reading and visibility by ID.
// Invalid updates keep the previous snapshot. Empty Items clears the chart.
// Repeating a snapshot preserves animation progress.
func (s *PieChartState) Replace(data PieChartSnapshot) error {
	sameColors := s.sameItemColors(data.Items)
	if s.core.Legend.Revision() != 0 && sameColors && s.sameCoreItems(data.Items) {
		s.core.SanitizeInspection()
		return nil
	}
	old := s.core.Legend.Series()
	changedSectors := false
	items := make([]chartcore.PieItem, len(data.Items))
	for i, item := range data.Items {
		if !changedSectors && i < len(old) && old[i].ID == item.ID {
			v := old[i].Values[0]
			changedSectors = ((v > 0) != (item.Value > 0) || math.IsNaN(v) != math.IsNaN(item.Value)) && !s.core.Legend.SeriesHidden(item.ID)
		}
		items[i] = chartcore.PieItem{ID: item.ID, Label: item.Label, Value: item.Value}
	}
	before := s.inspectionID()
	changed, err := s.core.Replace(items, true)
	if err != nil {
		return err
	}
	if changed {
		if changedSectors {
			s.topology++
		}
		colors := make([]style.Color, len(data.Items))
		for i, item := range data.Items {
			colors[i] = item.Color
		}
		s.itemColors = colors
		s.updates.replaced(before, s.inspectionID())
		notify(s.updates.data)
	}
	return nil
}

// InspectedID returns the ID of the category under inspection, or an empty
// string if none is inspected. Inspection is independent of PieChartOptions.SelectedID,
// which represents host-owned selection.
func (s *PieChartState) InspectedID() string { return s.core.InspectedID() }

// Inspect reads a visible category without selecting a host filter.
// An empty ID clears reading. Zero and unknown values remain readable.
func (s *PieChartState) Inspect(id string) bool {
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

// SetItemVisible sets whether the pie includes the category with the given ID.
// Hiding the inspected category clears inspection. It returns whether the ID exists.
func (s *PieChartState) SetItemVisible(id string, visible bool) bool {
	inspected := s.InspectedID()
	before := s.ItemVisible(id)
	ok := s.core.SetItemVisible(id, visible)
	if ok && before != visible {
		s.updates.replaced(inspected, s.InspectedID())
		notify(s.updates.data)
	}
	return ok
}

// ItemVisible reports whether id names a category included in the current
// composition. A visible category can have a zero or unknown value.
func (s *PieChartState) ItemVisible(id string) bool { return s.core.ItemVisible(id) }

func (s *PieChartState) layoutRevision() uint64 {
	return s.core.Legend.StructRev() + s.core.Legend.Visibility() + s.topology
}
