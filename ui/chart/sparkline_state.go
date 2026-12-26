package chart

import "github.com/mira-lake/mila-ui/internal/uikernel/chartcore"

// SparklinePoint represents one ordered sample in a compact trend series.
// Value may be math.NaN() for a missing observation, which remains distinct
// from zero. ID is unique within a snapshot and survives updates.
type SparklinePoint struct {
	// ID uniquely identifies this sample within a snapshot and across updates.
	ID string
	// Label optionally names this sample in the inspection readout and accessible description.
	Label string
	// Value is the numeric sample; math.NaN() marks a missing observation distinct from zero.
	Value float64
}

// SparklineSnapshot carries a complete ordered sequence of sparkline samples.
type SparklineSnapshot struct {
	// Points lists the ordered samples from oldest to newest.
	Points []SparklinePoint
}

// SparklineState retains detached sample data and inspection state for one
// sparkline instance in one window. Use the zero value on the UI thread;
// inspection and rendering never mutate caller slices.
type SparklineState struct {
	updates changes
	layout  uint64
	core    chartcore.SparklineState
}

func (s *SparklineState) samePoints(points []SparklinePoint) bool {
	cur := s.core.Points()
	if len(points) != len(cur) {
		return false
	}
	for i := len(points) - 1; i >= 0; i-- {
		p, q := points[i], cur[i]
		if !chartcore.SameValue(p.Value, q.Value) || p.ID != q.ID || p.Label != q.Label {
			return false
		}
	}
	return true
}

// Replace atomically validates and copies a complete snapshot. Invalid updates
// leave the previous data and inspection untouched. An empty snapshot clears
// the sparkline. Repeating a snapshot preserves animation progress.
func (s *SparklineState) Replace(data SparklineSnapshot) error {
	if s == nil {
		return nil
	}
	if s.core.Revision() != 0 && s.samePoints(data.Points) {
		return nil
	}
	old := s.core.Points()
	sameIDs := len(old) == len(data.Points)
	pts := make([]chartcore.SparklinePoint, len(data.Points))
	for i, p := range data.Points {
		sameIDs = sameIDs && old[i].ID == p.ID
		pts[i] = chartcore.SparklinePoint{ID: p.ID, Label: p.Label, Value: p.Value}
	}
	before := s.inspectionID()
	changed, err := s.core.Replace(pts, true)
	if changed {
		if !sameIDs {
			s.layout++
		}
		s.updates.replaced(before, s.inspectionID())
		notify(s.updates.data)
	}
	return err
}

// SelectedID returns the original ID of the currently inspected sample, or an
// empty string when the sparkline rests on its current summary reading.
func (s *SparklineState) SelectedID() string {
	if s == nil {
		return ""
	}
	return s.core.SelectedID()
}

// Inspect selects a sample by its original ID. Passing an empty ID clears
// inspection back to the resting summary reading.
func (s *SparklineState) Inspect(id string) bool {
	if s == nil {
		return false
	}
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

func (s *SparklineState) layoutRevision() uint64 { return s.layout }
