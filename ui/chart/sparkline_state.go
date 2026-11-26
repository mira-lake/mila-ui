package chart

import (
	"fmt"
	"math"
	"slices"
)

// SparklinePoint represents one ordered sample in a compact trend series.
// Value may be math.NaN() for a missing observation, which remains distinct
// from zero. ID is unique within a snapshot and survives updates.
type SparklinePoint struct {
	ID, Label string
	Value     float64
}

// SparklineSnapshot carries a complete ordered sequence of sparkline samples.
type SparklineSnapshot struct {
	Points []SparklinePoint
}

func sameSparklinePoints(a, b []SparklinePoint) bool {
	if len(a) != len(b) {
		return false
	}
	// A live series often changes only its latest sample.
	for i := len(a) - 1; i >= 0; i-- {
		p, q := a[i], b[i]
		if !sameChartValue(p.Value, q.Value) || p.ID != q.ID || p.Label != q.Label {
			return false
		}
	}
	return true
}

// SparklineState retains detached sample data and inspection state for one
// sparkline instance in one window. Use the zero value on the UI thread;
// inspection and rendering never mutate caller slices.
type SparklineState struct {
	points   []SparklinePoint
	revision uint64
	selected int
	ready    bool
}

// Replace atomically validates and copies a complete snapshot. Invalid updates
// leave the previous data and inspection untouched. An empty snapshot clears
// the sparkline. Repeating a snapshot preserves animation progress.
func (s *SparklineState) Replace(data SparklineSnapshot) error {
	if s.revision != 0 && sameSparklinePoints(s.points, data.Points) {
		return nil
	}
	var ids map[string]struct{}
	if len(data.Points) > 64 {
		ids = make(map[string]struct{}, len(data.Points))
	}
	for i, p := range data.Points {
		if p.ID == "" {
			return fmt.Errorf("sparkline: invalid or duplicate point ID at %d", i)
		}
		if ids != nil {
			if _, dup := ids[p.ID]; dup {
				return fmt.Errorf("sparkline: invalid or duplicate point ID at %d", i)
			}
			ids[p.ID] = struct{}{}
		} else {
			for j := range i {
				if data.Points[j].ID == p.ID {
					return fmt.Errorf("sparkline: invalid or duplicate point ID at %d", i)
				}
			}
		}
		if math.IsInf(p.Value, 0) || (!math.IsNaN(p.Value) && math.Abs(p.Value) > math.MaxFloat64/8) {
			return fmt.Errorf("sparkline: value exceeds drawable range at %q", p.ID)
		}
	}
	selected := s.SelectedID()
	s.points = slices.Replace(s.points, 0, len(s.points), data.Points...)
	s.selected, s.ready = -1, true
	if selected != "" {
		s.selected = slices.IndexFunc(s.points, func(p SparklinePoint) bool {
			return p.ID == selected
		})
	}
	s.revision++
	return nil
}

// SelectedID returns the original ID of the currently inspected sample, or an
// empty string when the sparkline rests on its current summary reading.
func (s *SparklineState) SelectedID() string {
	if s != nil && s.ready && s.selected >= 0 && s.selected < len(s.points) {
		return s.points[s.selected].ID
	}
	return ""
}

// Inspect selects a sample by its original ID. Passing an empty ID clears
// inspection back to the resting summary reading.
func (s *SparklineState) Inspect(id string) bool {
	if s == nil {
		return false
	}
	if id == "" {
		s.selected, s.ready = -1, true
		return true
	}
	if i := slices.IndexFunc(s.points, func(p SparklinePoint) bool { return p.ID == id }); i >= 0 {
		s.selected, s.ready = i, true
		return true
	}
	return false
}
