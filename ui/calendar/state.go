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

// State retains only local navigation and focus for one calendar/window.
// Give each instance its own state and stable key. Changing appearance does not
// clear the selection, which remains caller-owned.
// With no Start, Today or the window clock supplies the navigation location.
// A location change preserves browsed civil dates that exist in the new location.
type State struct {
	units             [12]ui.Handle
	unitCursor        int
	unitFocus         bool
	labels            calendarLabels
	month, cursor     time.Time
	observedDay       int
	observedLocation  *time.Location
	mode              CalendarMode
	zoom              bool
	focus             bool
	keyNav            bool
	pointerAnchorOK   bool
	pointerAnchorX    float32
	pointerAnchorY    float32
	pointerAnchorIn   bool
	pointerRootBounds ui.Rect
	headers           [2]ui.Handle
	days              [84]ui.Handle
}

func (s *State) enterKeyNav() {
	s.keyNav = true
	s.pointerAnchorOK = false
}

func (s *State) clearTransient() {
	s.keyNav = false
	s.pointerAnchorOK = false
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
	s.calendar.observedLocation = nil
	s.calendar.clearTransient()
	s.calendar.sync(value, today, mode)
	s.calendar.unitFocus, s.calendar.focus = false, true
}

func (s *DateFieldState) dismiss() {
	s.Open = false
	if s.presented {
		s.presented, s.draft = false, CalendarValue{}
		s.presetsHeight = 0
		s.calendar.unitFocus, s.calendar.focus = false, false
		s.calendar.clearTransient()
	}
}

func civil(d time.Time) time.Time {
	if d.IsZero() {
		return time.Time{}
	}
	return civilIn(d, d.Location())
}

func civilIn(d time.Time, loc *time.Location) time.Time {
	year, month, day := d.Date()
	return civilDate(year, month, day, loc)
}

func civilDate(year int, month time.Month, day int, loc *time.Location) time.Time {
	target := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	d := time.Date(year, month, day, 0, 0, 0, 0, loc)
	if sameDate(d, target) {
		return d
	}
	// A clock jump at midnight can make time.Date return the previous
	// evening. The new zone starts at the first valid time of this day.
	noon := time.Date(year, month, day, 12, 0, 0, 0, loc)
	if !sameDate(noon, target) {
		return d
	}
	start, _ := noon.ZoneBounds()
	if !start.IsZero() && sameDate(start, target) {
		return start
	}
	return noon
}

func addCivilDays(d time.Time, days int) time.Time {
	return civilDate(d.Year(), d.Month(), d.Day()+days, d.Location())
}

func dateNumber(d time.Time) int {
	if d.IsZero() {
		return 0
	}
	year, month, day := d.Date()
	return year*10000 + int(month)*100 + day
}
func sameDate(a, b time.Time) bool { return dateNumber(a) == dateNumber(b) }
func monthStart(d time.Time) time.Time {
	return civilDate(d.Year(), d.Month(), 1, d.Location())
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// ShiftMonth shifts d by n calendar months, clamping its day to the target
// month's last day. The result is the start of the day in d's location.
func ShiftMonth(d time.Time, n int) time.Time {
	month := d.Month() + time.Month(n)
	return civilDate(d.Year(), month, min(d.Day(), daysInMonth(d.Year(), month)), d.Location())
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
// When DisabledDate is set, spans longer than 3660 days fail closed to bound
// the number of predicate calls during rendering.
func (l DateConstraints) AllowsRange(r DateRange) bool {
	r = DateRange{civil(r.Start), civil(r.End)}
	if !l.allows(r.Start) || !l.allows(r.End) || dateNumber(r.End) < dateNumber(r.Start) {
		return false
	}
	if l.MaxDays > 0 || l.DisabledDate != nil {
		days := dateDays(r.Start, r.End)
		if l.MaxDays > 0 && days > l.MaxDays || l.DisabledDate != nil && days > 3660 {
			return false
		}
	}
	if l.DisabledDate != nil {
		for d := addCivilDays(r.Start, 1); dateNumber(d) < dateNumber(r.End); {
			if dateNumber(d) <= dateNumber(r.Start) {
				return false
			}
			if l.DisabledDate(d) {
				return false
			}
			next := addCivilDays(d, 1)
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
		a = addCivilDays(a, -weekOffset(a, first))
		b = addCivilDays(a, 6)
	case CalendarMonth:
		a = monthStart(a)
		b = civilDate(a.Year(), a.Month()+1, 0, a.Location())
	case CalendarQuarter:
		a = civilDate(a.Year(), time.Month((int(a.Month())-1)/3*3+1), 1, a.Location())
		b = civilDate(a.Year(), a.Month()+3, 0, a.Location())
	case CalendarYear:
		a = civilDate(a.Year(), time.January, 1, a.Location())
		b = civilDate(a.Year(), time.December, 31, a.Location())
	}
	return DateRange{a, b}
}

func weekOffset(d time.Time, first time.Weekday) int {
	return (int(d.Weekday()) - int(first) + 7) % 7
}

func yearGridStart(year int) int {
	return year - (year%12+12)%12
}

func calendarUnitIndex(d time.Time, mode CalendarMode) int {
	switch mode {
	case CalendarQuarter:
		return (int(d.Month()) - 1) / 3
	case CalendarYear:
		return d.Year() - yearGridStart(d.Year())
	default:
		return int(d.Month()) - 1
	}
}
func chosenDate(v CalendarValue, d time.Time, mode CalendarMode) bool {
	if mode == CalendarMultiple {
		return slices.ContainsFunc(v.Days, func(x time.Time) bool { return sameDate(x, d) })
	}
	return sameDate(v.Start, d) || sameDate(v.End, d)
}
func (s *State) sync(v CalendarValue, seed time.Time, mode CalendarMode) {
	day := dateNumber(v.Start)
	d := v.Start
	if d.IsZero() {
		d = seed
	}
	loc := d.Location()
	if s.observedLocation == nil || s.observedDay != day || s.mode != mode {
		if s.mode != mode {
			s.clearTransient()
		}
		s.observedDay = day
		s.cursor = civil(d)
		s.month = monthStart(d)
		s.mode = mode
		s.zoom = false
		s.unitCursor = calendarUnitIndex(d, mode)
	} else if loc != s.observedLocation {
		s.month = civilIn(s.month, loc)
		s.cursor = civilIn(s.cursor, loc)
	}
	s.observedLocation = loc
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
	if date := dateNumber(month); title.date != date || title.text == "" {
		title.date = date
		title.text = i18n.FormatDate(l.locale, month, i18n.DateOptions{Skeleton: "yMMMM"})
	}
	return title.text
}

func (l *calendarLabels) dayText(slot int, d time.Time) (number, label string) {
	cell := &l.days[slot]
	if date := dateNumber(d); cell.date != date || cell.label == "" {
		cell.date = date
		cell.number = i18n.FormatNumber(l.locale, d.Day(), i18n.NumberOptions{})
		cell.label = i18n.FormatDate(l.locale, d, i18n.DateOptions{Skeleton: "yMMMMd"})
	}
	return cell.number, cell.label
}
