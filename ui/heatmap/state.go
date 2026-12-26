package heatmap

import (
	"fmt"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// HeatmapDay is one civil date and a nonnegative quantity. Label is an optional
// host-formatted accessible/tooltip description; Date is always YYYY-MM-DD.
type HeatmapDay struct {
	// Date is the civil date formatted as YYYY-MM-DD.
	Date string
	// Value is the nonnegative numeric activity quantity recorded for Date.
	Value float64
	// Label supplies an optional host-formatted tooltip and accessible description for the day cell.
	Label string
}

// HeatmapSummary describes only the supplied range, including zero-filled days.
type HeatmapSummary struct {
	// Total is the exact sum of all adopted values, rounded once to float64.
	Total float64
	// ActiveDays counts days in the adopted range with Value > 0.
	ActiveDays int
	// LongestStreak is the longest consecutive run of days with Value > 0 in the adopted range.
	LongestStreak int
	// Peak is the earliest day achieving the maximum Value in the adopted range.
	Peak HeatmapDay
}

// ActivityHeatmapState belongs to one chart/window. Replace validates and adopts
// a snapshot outside rendering. Selected is a viewing choice, never a write or
// an activity fact. A hidden chart may retain this state; disposal releases it.
type ActivityHeatmapState struct {
	// Selected holds the currently selected civil date (YYYY-MM-DD), or empty when none is selected.
	// Once mounted, use Select to change it so the chart receives the update.
	Selected string
	snapshot *calendarSnapshot

	cellSize    float32
	hasCellSize bool

	sigOwner    *ActivityHeatmapState
	snapVer     uint64
	selVer      uint64
	snapVerSig  *ui.Signal[uint64]
	selVerSig   *ui.Signal[uint64]
	cellSizeSig *ui.Signal[float32]
}

func (s *ActivityHeatmapState) ensureSignals() (*ui.Signal[uint64], *ui.Signal[uint64], *ui.Signal[float32]) {
	if s == nil {
		return nil, nil, nil
	}
	if s.sigOwner != s || s.snapVerSig == nil || s.selVerSig == nil || s.cellSizeSig == nil {
		s.sigOwner = s
		s.snapVerSig = ui.NewSignal(s.snapVer)
		s.selVerSig = ui.NewSignal(s.selVer)
		s.cellSizeSig = ui.NewSignal(normalizeCellSize(s.cellSize))
	}
	return s.snapVerSig, s.selVerSig, s.cellSizeSig
}

// SetCellSize sets the square cell side in DIPs (clamped to 9–32; nonpositive
// or nonfinite values select 9) while preserving the scroll anchor on any
// mounted chart observing this state. Clear does not reset cell size.
func (s *ActivityHeatmapState) SetCellSize(dip float32) {
	if s == nil {
		return
	}
	norm := normalizeCellSize(dip)
	if s.hasCellSize && s.cellSize == norm {
		return
	}
	s.cellSize = norm
	s.hasCellSize = true
	if s.sigOwner == s && s.cellSizeSig != nil {
		s.cellSizeSig.Set(norm)
	}
}

func (s *ActivityHeatmapState) notifySnapshot() {
	if s == nil {
		return
	}
	s.snapVer++
	if s.sigOwner == s && s.snapVerSig != nil {
		s.snapVerSig.Set(s.snapVer)
	}
}

func (s *ActivityHeatmapState) notifySelected() {
	if s == nil {
		return
	}
	s.selVer++
	if s.sigOwner == s && s.selVerSig != nil {
		s.selVerSig.Set(s.selVer)
	}
}

// Select sets Selected to date and notifies any mounted chart observing this state.
func (s *ActivityHeatmapState) Select(date string) {
	if s == nil || s.Selected == date {
		return
	}
	s.Selected = date
	s.notifySelected()
}

// Clear removes the adopted snapshot and clears Selected, returning the chart to
// its empty unavailable state.
func (s *ActivityHeatmapState) Clear() {
	if s == nil {
		return
	}
	hadSnap := s.snapshot != nil && len(s.snapshot.days) > 0
	hadSel := s.Selected != ""
	s.snapshot = nil
	s.Selected = ""
	if hadSnap {
		s.notifySnapshot()
	}
	if hadSel {
		s.notifySelected()
	}
}

type calendarDay struct {
	HeatmapDay
	date         time.Time
	defaultLabel bool
}

func newCalendarDay(date time.Time, day HeatmapDay) calendarDay {
	// A supplied date can be a substring of a larger input buffer.
	day.Date = date.Format(time.DateOnly)
	// Format the default once. Only a label retained by the snapshot needs a string.
	var buf [64]byte
	label := append(buf[:0], day.Date...)
	label = append(label, " · "...)
	label = strconv.AppendFloat(label, day.Value, 'g', -1, 64)
	if day.Label == "" {
		day.Label = string(label)
	}
	return calendarDay{HeatmapDay: day, date: date, defaultLabel: day.Label == string(label)}
}

type calendarSnapshot struct {
	days    []calendarDay // Immutable, in YYYY-MM-DD order.
	summary HeatmapSummary
}

var emptySnapshot calendarSnapshot

func (s *ActivityHeatmapState) current() *calendarSnapshot {
	if s == nil || s.snapshot == nil {
		return &emptySnapshot
	}
	return s.snapshot
}

func (s *calendarSnapshot) dayIndex(date string) (int, bool) {
	return slices.BinarySearchFunc(s.days, date, func(day calendarDay, key string) int {
		return strings.Compare(day.Date, key)
	})
}

func (s *calendarSnapshot) hasRange(start, end string) bool {
	return len(s.days) > 0 && s.days[0].Date == start && s.days[len(s.days)-1].Date == end
}

func (d calendarDay) matches(day HeatmapDay) bool {
	// The sign of zero is visible in the default label and selection callback.
	return d.Value == day.Value && math.Signbit(d.Value) == math.Signbit(day.Value) &&
		(d.Label == day.Label || day.Label == "" && d.defaultLabel)
}

// A unique match against the accepted calendar also validates the date and value.
func (s *calendarSnapshot) matches(start, end string, days []HeatmapDay) bool {
	if !s.hasRange(start, end) || len(days) > len(s.days) {
		return false
	}
	var seen [366]bool
	for pos, day := range days {
		i := pos
		if s.days[i].Date != day.Date {
			var ok bool
			if i, ok = s.dayIndex(day.Date); !ok {
				return false
			}
		}
		if seen[i] || !s.days[i].matches(day) {
			return false
		}
		seen[i] = true
	}
	if len(days) < len(s.days) {
		for i, old := range s.days {
			if !seen[i] && !old.matches(HeatmapDay{}) {
				return false
			}
		}
	}
	return true
}

// Replace runs on the owning UI thread and adopts an inclusive range of 1–366 days. Missing dates mean zero;
// duplicate, out-of-range, malformed or invalid values reject the entire update,
// preserving the previous snapshot and selection. Dates are civil UTC dates;
// hosts aggregate timestamped events in their chosen timezone before calling.
// Repeating equivalent days in any order preserves the current animation.
func (s *ActivityHeatmapState) Replace(start, end string, days []HeatmapDay) error {
	if s == nil {
		return nil
	}
	changed := false
	if !s.current().matches(start, end, days) {
		snapshot, err := s.current().newCalendarSnapshot(start, end, days)
		if err != nil {
			return err
		}
		s.snapshot = snapshot
		changed = true
	}
	selChanged := false
	if s.Selected != "" {
		if _, ok := s.snapshot.dayIndex(s.Selected); !ok {
			s.Selected = ""
			selChanged = true
		}
	}
	if changed {
		s.notifySnapshot()
	}
	if selChanged {
		s.notifySelected()
	}
	return nil
}

func (old *calendarSnapshot) newCalendarSnapshot(start, end string, days []HeatmapDay) (*calendarSnapshot, error) {
	first, err := time.Parse(time.DateOnly, start)
	if err != nil {
		return nil, fmt.Errorf("heatmap start: %w", err)
	}
	last, err := time.Parse(time.DateOnly, end)
	if err != nil {
		return nil, fmt.Errorf("heatmap end: %w", err)
	}
	count := int(last.Sub(first).Hours()/24) + 1
	if count < 1 || count > 366 {
		return nil, fmt.Errorf("heatmap range must contain 1–366 days")
	}
	if len(days) > count {
		return nil, fmt.Errorf("heatmap has more entries than dates in its range")
	}
	// Each slot holds the input index plus one. A missing day keeps its zero slot.
	sameRange := old.hasRange(start, end)
	var slots [366]int
	for i, day := range days {
		offset := i
		if !sameRange || old.days[i].Date != day.Date {
			date, err := time.Parse(time.DateOnly, day.Date)
			if err != nil {
				return nil, fmt.Errorf("heatmap date %q: %w", day.Date, err)
			}
			if date.Before(first) || date.After(last) {
				return nil, fmt.Errorf("heatmap date %q is outside the range", day.Date)
			}
			offset = int(date.Sub(first) / (24 * time.Hour))
		}
		if slots[offset] != 0 {
			return nil, fmt.Errorf("heatmap date %q is duplicated", day.Date)
		}
		if day.Value < 0 || math.IsNaN(day.Value) || math.IsInf(day.Value, 0) {
			return nil, fmt.Errorf("heatmap date %q has an invalid value", day.Date)
		}
		slots[offset] = i + 1
	}
	snapshot := make([]calendarDay, count)
	var summary HeatmapSummary
	streak := 0
	for i := range snapshot {
		var day HeatmapDay
		if slot := slots[i]; slot != 0 {
			day = days[slot-1]
		}
		if sameRange && old.days[i].matches(day) {
			snapshot[i] = old.days[i]
		} else {
			snapshot[i] = newCalendarDay(first.AddDate(0, 0, i), day)
		}

		if day.Value > 0 {
			summary.ActiveDays++
			streak++
		} else {
			streak = 0
		}
		summary.LongestStreak = max(summary.LongestStreak, streak)
		if i == 0 || day.Value > summary.Peak.Value {
			summary.Peak = snapshot[i].HeatmapDay
		}
	}
	summary.Total = calendarTotal(snapshot)
	if math.IsInf(summary.Total, 0) {
		return nil, fmt.Errorf("heatmap total exceeds the numeric range")
	}
	return &calendarSnapshot{days: snapshot, summary: summary}, nil
}

// Summary returns exact data, independent of display animation.
func (s *ActivityHeatmapState) Summary() HeatmapSummary { return s.current().summary }

// calendarTotal keeps the common case of small integer counts allocation-free.
// Other inputs can span every binary64 exponent. Include nine carry bits for
// the sum of at most 366 nonnegative terms and check overflow before rounding.
func calendarTotal(days []calendarDay) float64 {
	var sum float64
	for i, day := range days {
		v := day.Value
		if v <= 1<<53-sum && v == math.Trunc(v) {
			sum += v
			continue
		}
		var total, term big.Float
		total.SetPrec(1024 + 1074 + 9).SetFloat64(sum)
		for _, d := range days[i:] {
			if d.Value != 0 {
				total.Add(&total, term.SetFloat64(d.Value))
			}
		}
		if total.Cmp(term.SetFloat64(math.MaxFloat64)) > 0 {
			return math.Inf(1)
		}
		rounded, _ := total.Float64()
		return rounded
	}
	return sum
}
