package calendar

import (
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"slices"
	"time"
)

// CalendarMode identifies the unit or collection selected in a calendar.
type CalendarMode uint8

const (
	CalendarDay CalendarMode = iota
	CalendarMultiple
	CalendarRange
	CalendarWeek
	CalendarMonth
	CalendarQuarter
	CalendarYear
)

// DateRange contains inclusive civil days. Zero endpoints mean absent values.
// These are dates, not instants or an automatically generated query interval.
type DateRange struct{ Start, End time.Time }

// CalendarValue holds one date, a range, or multiple dates according to Mode.
// A range may have only Start while its second endpoint is being chosen.
type CalendarValue struct {
	DateRange
	Days []time.Time
}

// DateConstraints blocks days outside inclusive bounds or matching DisabledDate.
// MaxDays limits inclusive range length; zero means unlimited. A range cannot
// cross blocked days. Callbacks must be pure and inexpensive.
type DateConstraints struct {
	Min, Max     time.Time
	DisabledDate func(time.Time) bool
	MaxDays      int
}

// CalendarState retains only local navigation and focus for one calendar/window.
// Give each instance its own state and stable key. Changing appearance does not
// clear the selection, which remains caller-owned.
type CalendarState struct {
	units                   [12]ui.Handle
	unitCursor              int
	unitFocus               bool
	labels                  calendarLabels
	month, cursor, observed time.Time
	mode                    CalendarMode
	zoom                    bool
	focus                   bool
	days                    [84]ui.Handle
	grid                    ui.Handle
}

// DateFieldState retains a popup's candidate separately from the caller's value.
// Escape, outside press and cancellation never adopt the candidate. Reopening
// starts from the current caller value. Do not share across objects/windows.
type DateFieldState struct {
	Open     bool
	draft    CalendarValue
	calendar CalendarState
}

func civil(d time.Time) time.Time {
	if d.IsZero() {
		return time.Time{}
	}
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
}
func dateNumber(d time.Time) int {
	if d.IsZero() {
		return 0
	}
	return d.Year()*10000 + int(d.Month())*100 + d.Day()
}
func sameDate(a, b time.Time) bool { return dateNumber(a) == dateNumber(b) }
func monthStart(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, d.Location())
}

// ShiftMonth shifts d by n calendar months, clamping its day to the target
// month's last day. The result is midnight in d's location.
func ShiftMonth(d time.Time, n int) time.Time {
	last := time.Date(d.Year(), d.Month()+time.Month(n)+1, 0, 0, 0, 0, 0, d.Location())
	return time.Date(last.Year(), last.Month(), min(d.Day(), last.Day()), 0, 0, 0, 0, d.Location())
}
func dateDays(a, b time.Time) int {
	// UTC is used only to count civil dates, avoiding DST's 23/25-hour days.
	x := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	y := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	// Unix seconds avoid time.Duration's roughly 292-year saturation limit.
	return int((y.Unix()-x.Unix())/86400) + 1
}
func (l DateConstraints) allows(d time.Time) bool {
	return !d.IsZero() && (l.Min.IsZero() || dateNumber(d) >= dateNumber(l.Min)) && (l.Max.IsZero() || dateNumber(d) <= dateNumber(l.Max)) && (l.DisabledDate == nil || !l.DisabledDate(d))
}
func orderedRange(a, b time.Time) DateRange {
	if dateNumber(a) > dateNumber(b) {
		a, b = b, a
	}
	return DateRange{civil(a), civil(b)}
}

// AllowsRange reports whether both inclusive civil endpoints and every day
// between them satisfy the constraints. Predicates receive normalized local days.
func (l DateConstraints) AllowsRange(r DateRange) bool {
	r = DateRange{civil(r.Start), civil(r.End)}
	if !l.allows(r.Start) || !l.allows(r.End) || dateNumber(r.End) < dateNumber(r.Start) {
		return false
	}
	if l.MaxDays > 0 && dateDays(r.Start, r.End) > l.MaxDays {
		return false
	}
	if l.DisabledDate != nil {
		for d := r.Start; dateNumber(d) <= dateNumber(r.End); {
			if l.DisabledDate(d) {
				return false
			}
			if sameDate(d, r.End) {
				break
			}
			next := civil(d.AddDate(0, 0, 1))
			// Some location transitions omit a local day or midnight. Do not
			// loop forever when time.Date normalizes back to the same date.
			if dateNumber(next) <= dateNumber(d) {
				return false
			}
			d = next
		}
	}
	return true
}
func dateUnit(d time.Time, mode CalendarMode, first time.Weekday) DateRange {
	a, b := civil(d), civil(d)
	switch mode {
	case CalendarWeek:
		a = a.AddDate(0, 0, -(int(a.Weekday())-int(first)+7)%7)
		b = a.AddDate(0, 0, 6)
	case CalendarMonth:
		a = monthStart(a)
		b = a.AddDate(0, 1, -1)
	case CalendarQuarter:
		a = time.Date(a.Year(), time.Month((int(a.Month())-1)/3*3+1), 1, 0, 0, 0, 0, a.Location())
		b = a.AddDate(0, 3, -1)
	case CalendarYear:
		a = time.Date(a.Year(), 1, 1, 0, 0, 0, 0, a.Location())
		b = a.AddDate(1, 0, -1)
	}
	return DateRange{a, b}
}
func chosenDate(v CalendarValue, d time.Time, mode CalendarMode) bool {
	if mode == CalendarMultiple {
		return slices.ContainsFunc(v.Days, func(x time.Time) bool { return sameDate(x, d) })
	}
	return sameDate(v.Start, d) || sameDate(v.End, d)
}
func (s *CalendarState) sync(v CalendarValue, seed time.Time, mode CalendarMode) {
	if s.month.IsZero() || !sameDate(s.observed, v.Start) || s.mode != mode {
		d := v.Start
		if d.IsZero() {
			d = seed
		}
		s.cursor = civil(d)
		s.month = monthStart(d)
		s.observed = v.Start
		s.mode = mode
		s.zoom = false
		s.unitCursor = int(d.Month()) - 1
		if mode == CalendarQuarter {
			s.unitCursor /= 3
		}
		if mode == CalendarYear {
			s.unitCursor = d.Year() % 12
		}
	}
}
func nextCalendarValue(v CalendarValue, d time.Time, mode CalendarMode, first time.Weekday) CalendarValue {
	d = civil(d)
	switch mode {
	case CalendarMultiple:
		v.Days = slices.Clone(v.Days)
		i := slices.IndexFunc(v.Days, func(x time.Time) bool { return sameDate(x, d) })
		if i >= 0 {
			v.Days = slices.Delete(v.Days, i, i+1)
		} else {
			v.Days = append(v.Days, d)
		}
		slices.SortFunc(v.Days, func(a, b time.Time) int { return dateNumber(a) - dateNumber(b) })
	case CalendarRange:
		if v.Start.IsZero() || !v.End.IsZero() {
			v.DateRange = DateRange{Start: d}
		} else {
			v.DateRange = orderedRange(v.Start, d)
		}
	default:
		v.DateRange = dateUnit(d, mode, first)
	}
	return v
}

// The current two-month label snapshot is bounded by the calendar instance.
// Hover, selection and focus changes do not repeat CLDR formatting.
type calendarLabels struct {
	locale      string
	month       int
	first       time.Weekday
	week        [7]string
	months      [12]string
	titles      [2]string
	day, number [84]string
}

func (s *CalendarState) prepareLabels(locale string, first time.Weekday) {
	l := &s.labels
	if l.locale == locale && l.month == dateNumber(s.month) && l.first == first {
		return
	}
	*l = calendarLabels{locale: locale, month: dateNumber(s.month), first: first, week: i18n.Weekdays(locale, i18n.Short, true), months: i18n.Months(locale, i18n.Short, true)}
	for m := range 2 {
		month := s.month.AddDate(0, m, 0)
		l.titles[m] = i18n.FormatDate(locale, month, i18n.DateOptions{Skeleton: "yMMMM"})
		start := month.AddDate(0, 0, -(int(month.Weekday())-int(first)+7)%7)
		for n := range 42 {
			d := start.AddDate(0, 0, n)
			l.day[m*42+n] = i18n.FormatDate(locale, d, i18n.DateOptions{Skeleton: "yMMMMd"})
			l.number[m*42+n] = i18n.FormatNumber(locale, d.Day(), i18n.NumberOptions{})
		}
	}
}
