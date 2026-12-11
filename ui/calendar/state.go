package calendar

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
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

// State retains only local navigation and focus for one calendar/window.
// Give each instance its own state and stable key. Changing appearance does not
// clear the selection, which remains caller-owned.
// With no Start, Today or the window clock supplies the navigation location.
// A location change preserves browsed civil dates that exist in the new location.
type State struct {
	nav     calendarcore.CalendarNav
	labels  calendarLabels
	units   [12]ui.Handle
	headers [2]ui.Handle
	days    [84]ui.Handle
}

// DateFieldState retains a popup's candidate separately from the caller's value.
// Dismissal or an unavailable trigger discards the candidate. Reopening starts
// from the current caller value. Do not share across objects/windows.
type DateFieldState struct {
	Open          bool
	presented     bool
	draft         CalendarValue
	calendar      State
	presetsHeight float32
}

func (s *DateFieldState) beginDraft(value CalendarValue, today time.Time, mode CalendarMode) {
	s.presented, s.draft = true, value
	s.presetsHeight = 0
	// Reuse the window's bound handles across popup lifetimes.
	s.calendar.nav.ResetForDraft(toCoreValue(value), today, calendarcore.Mode(mode))
}

func (s *DateFieldState) dismiss() {
	s.Open = false
	if s.presented {
		s.presented, s.draft = false, CalendarValue{}
		s.presetsHeight = 0
		s.calendar.nav.DismissDraft()
	}
}

func toCoreRange(r DateRange) calendarcore.DateRange {
	return calendarcore.DateRange{Start: r.Start, End: r.End}
}

func fromCoreRange(r calendarcore.DateRange) DateRange {
	return DateRange{Start: r.Start, End: r.End}
}

func toCoreValue(v CalendarValue) calendarcore.Value {
	return calendarcore.Value{
		DateRange: toCoreRange(v.DateRange),
		Days:      v.Days,
	}
}

func fromCoreValue(v calendarcore.Value) CalendarValue {
	return CalendarValue{
		DateRange: fromCoreRange(v.DateRange),
		Days:      v.Days,
	}
}

func toCoreConstraints(c DateConstraints) calendarcore.Constraints {
	return calendarcore.Constraints{
		Min:          c.Min,
		Max:          c.Max,
		DisabledDate: c.DisabledDate,
		MaxDays:      c.MaxDays,
	}
}

func toCoreRect(r ui.Rect) calendarcore.Rect {
	return calendarcore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

// ShiftMonth shifts d by n calendar months, clamping its day to the target
// month's last day. The result is the start of the day in d's location.
func ShiftMonth(d time.Time, n int) time.Time {
	return calendarcore.ShiftMonth(d, n)
}

// AllowsRange reports whether both inclusive civil endpoints and every day
// between them satisfy the constraints. Predicates receive normalized local days.
// When DisabledDate is set, spans longer than 3660 days fail closed to bound
// the number of predicate calls during rendering.
func (l DateConstraints) AllowsRange(r DateRange) bool {
	return toCoreConstraints(l).AllowsRange(toCoreRange(r))
}

// Each slot caches its displayed civil date. A change of location only needs
// new day labels where the visible dates differ.
type calendarLabels struct {
	locale string
	week   [7]string
	months [12]string
	titles [2]struct {
		date int
		text string
	}
	days [84]struct {
		date          int
		number, label string
	}
}

func (l *calendarLabels) setLocale(locale string) {
	if l.locale == locale && l.week[0] != "" {
		return
	}
	*l = calendarLabels{locale: locale, week: i18n.Weekdays(locale, i18n.Short, true), months: i18n.Months(locale, i18n.Short, true)}
}

func (l *calendarLabels) monthTitle(slot int, month time.Time) string {
	title := &l.titles[slot]
	if date := calendarcore.DateNumber(month); title.date != date || title.text == "" {
		title.date = date
		title.text = i18n.FormatDate(l.locale, month, i18n.DateOptions{Skeleton: "yMMMM"})
	}
	return title.text
}

func (l *calendarLabels) dayText(slot int, d time.Time) (number, label string) {
	cell := &l.days[slot]
	if date := calendarcore.DateNumber(d); cell.date != date || cell.label == "" {
		cell.date = date
		cell.number = i18n.FormatNumber(l.locale, d.Day(), i18n.NumberOptions{})
		cell.label = i18n.FormatDate(l.locale, d, i18n.DateOptions{Skeleton: "yMMMMd"})
	}
	return cell.number, cell.label
}
