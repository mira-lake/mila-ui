package heatmap

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

// HeatmapDay is one civil date and a nonnegative quantity. Label is an optional
// host-formatted accessible/tooltip description; Date is always YYYY-MM-DD.
type HeatmapDay struct {
	Date  string
	Value float64
	Label string
}

// HeatmapSummary describes only the supplied range, including zero-filled days.
type HeatmapSummary struct {
	Total                     float64
	ActiveDays, LongestStreak int
	Peak                      HeatmapDay
}

// ActivityHeatmapState belongs to one chart/window. Replace validates and adopts
// a snapshot outside rendering. Selected is a viewing choice, never a write or
// an activity fact. A hidden chart may retain this state; disposal releases it.
type ActivityHeatmapState struct {
	Selected string
	days     []HeatmapDay
	dates    []time.Time
	summary  HeatmapSummary
}

// dayIndex searches the inclusive range that Replace stores in YYYY-MM-DD order.
func (s *ActivityHeatmapState) dayIndex(date string) (int, bool) {
	return slices.BinarySearchFunc(s.days, date, func(day HeatmapDay, key string) int {
		return strings.Compare(day.Date, key)
	})
}

// Replace runs on the owning UI thread and adopts an inclusive range of 1–366 days. Missing dates mean zero;
// duplicate, out-of-range, malformed or invalid values reject the entire update,
// preserving the previous snapshot and selection. Dates are civil UTC dates;
// hosts aggregate timestamped events in their chosen timezone before calling.
func (s *ActivityHeatmapState) Replace(start, end string, days []HeatmapDay) error {
	first, err := time.Parse(time.DateOnly, start)
	if err != nil {
		return fmt.Errorf("heatmap start: %w", err)
	}
	last, err := time.Parse(time.DateOnly, end)
	if err != nil {
		return fmt.Errorf("heatmap end: %w", err)
	}
	count := int(last.Sub(first).Hours()/24) + 1
	if count < 1 || count > 366 {
		return fmt.Errorf("heatmap range must contain 1–366 days")
	}
	if len(days) > count {
		return fmt.Errorf("heatmap has more entries than dates in its range")
	}
	values := make(map[string]HeatmapDay, len(days))
	for _, day := range days {
		date, err := time.Parse(time.DateOnly, day.Date)
		if err != nil {
			return fmt.Errorf("heatmap date %q: %w", day.Date, err)
		}
		if date.Before(first) || date.After(last) {
			return fmt.Errorf("heatmap date %q is outside the range", day.Date)
		}
		if _, exists := values[day.Date]; exists {
			return fmt.Errorf("heatmap date %q is duplicated", day.Date)
		}
		if day.Value < 0 || math.IsNaN(day.Value) || math.IsInf(day.Value, 0) {
			return fmt.Errorf("heatmap date %q has an invalid value", day.Date)
		}
		values[day.Date] = day
	}
	snapshot := make([]HeatmapDay, count)
	dates := make([]time.Time, count)
	var summary HeatmapSummary
	streak := 0
	selectedExists := false
	for i := range snapshot {
		date := first.AddDate(0, 0, i)
		key := date.Format(time.DateOnly)
		day := values[key]
		day.Date = key
		if day.Label == "" {
			day.Label = fmt.Sprintf("%s · %g", key, day.Value)
		}
		snapshot[i], dates[i] = day, date
		summary.Total += day.Value
		if day.Value > 0 {
			summary.ActiveDays++
			streak++
		} else {
			streak = 0
		}
		summary.LongestStreak = max(summary.LongestStreak, streak)
		if i == 0 || day.Value > summary.Peak.Value {
			summary.Peak = day
		}
		selectedExists = selectedExists || key == s.Selected
	}
	if math.IsInf(summary.Total, 0) {
		return fmt.Errorf("heatmap total exceeds the numeric range")
	}
	s.days, s.dates, s.summary = snapshot, dates, summary
	if !selectedExists {
		s.Selected = ""
	}
	return nil
}

// Summary returns exact data, independent of display animation.
func (s *ActivityHeatmapState) Summary() HeatmapSummary { return s.summary }
