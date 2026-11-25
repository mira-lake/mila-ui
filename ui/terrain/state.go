package terrain

import (
	"fmt"
	"math"
	"slices"
	"sort"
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
	known    [168]bool
	summary  TerrainSummary
	peaks    []TerrainHour
	Revision uint64
}

// Replace atomically adopts up to 168 distinct, nonnegative finite hours.
// Every day needs a readable label. Duplicate coordinates/IDs, invalid values,
// overflowing totals and malformed coordinates preserve the previous snapshot.
// Missing coordinates remain unknown; an explicit zero is a known zero.
func (s *ActivityTerrainState) Replace(days [7]string, hours []TerrainHour) error {
	for i, label := range days {
		if label == "" {
			return fmt.Errorf("terrain day %d needs a label", i)
		}
	}
	if len(hours) > 168 {
		return fmt.Errorf("terrain accepts at most 168 hours")
	}
	var next [168]TerrainHour
	var known [168]bool
	var summary TerrainSummary
	ids := make(map[string]bool, len(hours))
	peaks := make([]TerrainHour, 0, len(hours))
	for _, hour := range hours {
		if hour.Day < 0 || hour.Day > 6 || hour.Hour < 0 || hour.Hour > 23 {
			return fmt.Errorf("terrain hour %q has invalid coordinates", hour.ID)
		}
		i := hour.Day*24 + hour.Hour
		if hour.ID == "" || ids[hour.ID] || known[i] {
			return fmt.Errorf("terrain hour %q needs a unique ID and coordinate", hour.ID)
		}
		if hour.Value < 0 || math.IsNaN(hour.Value) || math.IsInf(hour.Value, 0) {
			return fmt.Errorf("terrain hour %q has an invalid value", hour.ID)
		}
		ids[hour.ID], next[i], known[i] = true, hour, true
		summary.Total += hour.Value
		summary.DayTotals[hour.Day] += hour.Value
		summary.KnownHours++
		if hour.Value > 0 {
			summary.ActiveHours++
			peaks = append(peaks, hour)
		}
	}
	if math.IsInf(summary.Total, 0) {
		return fmt.Errorf("terrain total overflows")
	}
	sort.SliceStable(peaks, func(i, j int) bool {
		if peaks[i].Value != peaks[j].Value {
			return peaks[i].Value > peaks[j].Value
		}
		return peaks[i].Day*24+peaks[i].Hour < peaks[j].Day*24+peaks[j].Hour
	})
	if len(peaks) > 0 {
		summary.Peak = peaks[0]
	}
	s.Days, s.Hours, s.known, s.summary = days, next, known, summary
	s.peaks = slices.Replace(s.peaks, 0, len(s.peaks), peaks[:min(3, len(peaks))]...)
	if !ids[s.Selected] {
		s.Selected = ""
	}
	s.Revision++
	return nil
}

// Summary returns known-only totals from the last accepted snapshot.
func (s *ActivityTerrainState) Summary() TerrainSummary { return s.summary }

// Hour returns a copy of a known hour. Omitted or out-of-range hours return false.
func (s *ActivityTerrainState) Hour(day, hour int) (TerrainHour, bool) {
	if day < 0 || day > 6 || hour < 0 || hour > 23 {
		return TerrainHour{}, false
	}
	i := day*24 + hour
	return s.Hours[i], s.known[i]
}
