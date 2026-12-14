package terrain

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// TerrainHour is one known hour of a host-defined seven-day reporting period.
// Day is 0–6 and Hour is 0–23. ID identifies the original hour across updates;
// timezone aggregation, repeated civil hours and accounting belong to the host.
type TerrainHour struct {
	ID        string
	Day, Hour int
	Value     float64
	Label     string
}

// TerrainSummary counts known hours only. An omitted hour is unknown, not zero.
type TerrainSummary struct {
	Total                   float64
	KnownHours, ActiveHours int
	DayTotals               [7]float64
	Peak                    TerrainHour
}

// ActivityTerrainState retains a single chart's adopted snapshot and viewing
// choices. Selected is an original hour ID, never a write or an activity fact.
// Keep one state per window; call Replace on its UI thread, outside rendering.
type ActivityTerrainState struct {
	Selected string
	TopView  bool
	Days     [7]string
	Hours    [168]TerrainHour
	summary  TerrainSummary
	peaks    [3]TerrainHour
	Revision uint64 // Number of successful Replace calls.

	// Keep the accepted week independent of the host-visible arrays, which
	// can also be used to prepare the next Replace input.
	adopted      terrainWeek
	dataRevision uint64
	revSig       *ui.Signal[uint64]
	selSig       *ui.Signal[string]
	topSig       *ui.Signal[bool]
	owner        *ActivityTerrainState
}

type terrainWeek struct {
	days  [7]string
	hours [168]TerrainHour
}

// Replace atomically adopts up to 168 distinct, nonnegative finite hours.
// Every day needs a readable label. Invalid hours or an overflowing total
// for a new or changed week preserve the previous snapshot.
// Missing coordinates remain unknown; an explicit zero is a known zero.
// Repeating the adopted week in any order preserves its totals and camera.
func (s *ActivityTerrainState) Replace(days [7]string, hours []TerrainHour) error {
	if s == nil {
		return nil
	}
	for i, label := range days {
		if label == "" {
			return fmt.Errorf("terrain day %d needs a label", i)
		}
	}
	if len(hours) > 168 {
		return fmt.Errorf("terrain accepts at most 168 hours")
	}
	next := terrainWeek{days: days}
	var summary TerrainSummary
	same := s.dataRevision != 0 && s.adopted.days == days && len(hours) == s.summary.KnownHours
	selected := false
	for _, hour := range hours {
		if hour.Day < 0 || hour.Day > 6 || hour.Hour < 0 || hour.Hour > 23 {
			return fmt.Errorf("terrain hour %q has invalid coordinates", hour.ID)
		}
		i := hour.Day*24 + hour.Hour
		if hour.ID == "" || next.hours[i].ID != "" {
			return fmt.Errorf("terrain hour %q needs a unique ID and coordinate", hour.ID)
		}
		if hour.Value < 0 || math.IsNaN(hour.Value) || math.IsInf(hour.Value, 0) {
			return fmt.Errorf("terrain hour %q has an invalid value", hour.ID)
		}
		next.hours[i] = hour
		selected = selected || hour.ID == s.Selected
		if same {
			old := s.adopted.hours[i]
			// A formatter can distinguish signed zero.
			same = old == hour && math.Signbit(old.Value) == math.Signbit(hour.Value)
		}
		summary.Total += hour.Value
		summary.DayTotals[hour.Day] += hour.Value
		summary.KnownHours++
		if hour.Value > 0 {
			summary.ActiveHours++
		}
	}
	if !same {
		if math.IsInf(summary.Total, 0) {
			return fmt.Errorf("terrain total overflows")
		}
		// Matching slots already have unique accepted IDs. New contents
		// need the cross-coordinate check before any projection is published.
		ids := make(map[string]bool, len(hours))
		for _, hour := range hours {
			if ids[hour.ID] {
				return fmt.Errorf("terrain hour %q needs a unique ID and coordinate", hour.ID)
			}
			ids[hour.ID] = true
		}
		s.peaks = topHours(&next.hours)
		summary.Peak = s.peaks[0]
		s.adopted, s.summary = next, summary
		s.dataRevision++
	}
	s.Days, s.Hours = days, next.hours
	if !selected {
		s.Selected = ""
	}
	s.Revision++
	s.publish()
	return nil
}

// Slots arrive in chronological order, so only a strictly larger value can
// displace an earlier hour. Empty ranks have value zero.
func topHours(slots *[168]TerrainHour) (peaks [3]TerrainHour) {
	for i := range slots {
		value := slots[i].Value
		if value <= peaks[len(peaks)-1].Value {
			continue
		}
		for rank := range peaks {
			if value > peaks[rank].Value {
				copy(peaks[rank+1:], peaks[rank:])
				peaks[rank] = slots[i]
				break
			}
		}
	}
	return peaks
}

// Summary returns known-only totals from the last accepted snapshot.
func (s *ActivityTerrainState) Summary() TerrainSummary {
	if s == nil {
		return TerrainSummary{}
	}
	return s.summary
}

// Hour returns a copy of a known hour. Omitted or out-of-range hours return false.
func (s *ActivityTerrainState) Hour(day, hour int) (TerrainHour, bool) {
	if s == nil || day < 0 || day > 6 || hour < 0 || hour > 23 {
		return TerrainHour{}, false
	}
	i := day*24 + hour
	h := s.adopted.hours[i]
	return h, h.ID != ""
}

func (s *ActivityTerrainState) ensureSignals() {
	if s.owner != s || s.revSig == nil {
		s.owner = s
		s.revSig = ui.NewSignal(s.dataRevision)
		s.selSig = ui.NewSignal(s.Selected)
		s.topSig = ui.NewSignal(s.TopView)
	}
}

func (s *ActivityTerrainState) publish() {
	if s.owner == s && s.revSig != nil {
		s.revSig.Set(s.dataRevision)
		s.selSig.Set(s.Selected)
		s.topSig.Set(s.TopView)
	}
}

// SetSelected sets the original hour to inspect. Use an empty ID to clear it.
func (s *ActivityTerrainState) SetSelected(id string) { s.Selected = id; s.publish() }

// SetTopView switches the mounted terrain between its two camera presets.
func (s *ActivityTerrainState) SetTopView(top bool) { s.TopView = top; s.publish() }
