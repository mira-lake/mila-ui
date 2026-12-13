package calendarcore

import (
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Mode identifies the unit or collection selected in a calendar.
type Mode uint8

const (
	// ModeDay selects a single civil day.
	ModeDay Mode = iota
	// ModeMultiple selects a sorted set of distinct civil days.
	ModeMultiple
	// ModeRange selects an inclusive civil day range.
	ModeRange
	// ModeWeek selects a full seven-day week.
	ModeWeek
	// ModeMonth selects a full calendar month.
	ModeMonth
	// ModeQuarter selects a full three-month calendar quarter.
	ModeQuarter
	// ModeYear selects a full calendar year.
	ModeYear
)

// DateRange contains inclusive civil days. Zero endpoints mean absent values.
type DateRange struct {
	Start, End time.Time
}

// Value holds one date, a range, or multiple dates according to Mode.
type Value struct {
	DateRange
	Days []time.Time
}

// Rect describes an axis-aligned rectangle in layout coordinates.
type Rect = kernelbase.Rect

// Civil normalizes d to the start of its local civil day, preserving zero time.
func Civil(d time.Time) time.Time {
	if d.IsZero() {
		return time.Time{}
	}
	return CivilIn(d, d.Location())
}

// CivilIn projects d's calendar year, month, and day into loc as the start of
// that civil day. A nil loc defaults to time.UTC.
func CivilIn(d time.Time, loc *time.Location) time.Time {
	year, month, day := d.Date()
	return CivilDate(year, month, day, loc)
}

// CivilDate constructs the first valid local instant on the given civil date in
// loc, handling midnight DST jumps via ZoneBounds. A nil loc defaults to time.UTC.
func CivilDate(year int, month time.Month, day int, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.UTC
	}
	target := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	d := time.Date(year, month, day, 0, 0, 0, 0, loc)
	if SameDate(d, target) {
		return d
	}
	// A clock jump at midnight can make time.Date return the previous
	// evening. The new zone starts at the first valid time of this day.
	noon := time.Date(year, month, day, 12, 0, 0, 0, loc)
	if !SameDate(noon, target) {
		return d
	}
	start, _ := noon.ZoneBounds()
	if !start.IsZero() && SameDate(start, target) {
		return start
	}
	return noon
}

// AddCivilDays adds days civil calendar days to d in d's location.
func AddCivilDays(d time.Time, days int) time.Time {
	return CivilDate(d.Year(), d.Month(), d.Day()+days, d.Location())
}

// DateNumber encodes d's civil date as YYYYMMDD, or 0 for zero time.
func DateNumber(d time.Time) int {
	if d.IsZero() {
		return 0
	}
	year, month, day := d.Date()
	return year*10000 + int(month)*100 + day
}

// SameDate reports whether a and b represent the same civil date.
func SameDate(a, b time.Time) bool {
	return DateNumber(a) == DateNumber(b)
}

// MonthStart returns the first civil day of d's month in d's location.
func MonthStart(d time.Time) time.Time {
	return CivilDate(d.Year(), d.Month(), 1, d.Location())
}

// DaysInMonth returns the number of calendar days in the given year and month.
func DaysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// ShiftMonth shifts d by n calendar months, clamping its day to the target
// month's last day. The result is the start of the day in d's location.
func ShiftMonth(d time.Time, n int) time.Time {
	month := d.Month() + time.Month(n)
	return CivilDate(d.Year(), month, min(d.Day(), DaysInMonth(d.Year(), month)), d.Location())
}

// DateDays returns the inclusive count of civil days from a to b using UTC
// Unix seconds so multi-century spans do not saturate time.Duration.
func DateDays(a, b time.Time) int {
	x := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	y := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return int((y.Unix()-x.Unix())/86400) + 1
}

// DiffAbsDays returns the absolute number of civil days between a and b.
func DiffAbsDays(a, b time.Time) int {
	d := DateDays(a, b) - 1
	if d < 0 {
		return -d
	}
	return d
}

// CivilSerial returns a monotonic UTC day number for d's civil calendar date.
func CivilSerial(d time.Time) int64 {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400
}

// MonthIndex returns a monotonic integer index for d's year and month.
func MonthIndex(d time.Time) int {
	return d.Year()*12 + int(d.Month())
}

// WeekOffset returns the number of days from week start first to d's weekday.
func WeekOffset(d time.Time, first time.Weekday) int {
	return (int(d.Weekday()) - int(first) + 7) % 7
}

// YearGridStart returns the first year in the twelve-year grid containing year,
// handling negative years via Euclidean modulo.
func YearGridStart(year int) int {
	return year - (year%12+12)%12
}

// OrderedRange normalizes a and b to civil days ordered with Start <= End.
func OrderedRange(a, b time.Time) DateRange {
	if DateNumber(a) > DateNumber(b) {
		a, b = b, a
	}
	return DateRange{Start: Civil(a), End: Civil(b)}
}

// DateUnit expands d into the inclusive civil date range of its unit for mode.
func DateUnit(d time.Time, mode Mode, first time.Weekday) DateRange {
	a, b := Civil(d), Civil(d)
	switch mode {
	case ModeWeek:
		a = AddCivilDays(a, -WeekOffset(a, first))
		b = AddCivilDays(a, 6)
	case ModeMonth:
		a = MonthStart(a)
		b = CivilDate(a.Year(), a.Month()+1, 0, a.Location())
	case ModeQuarter:
		a = CivilDate(a.Year(), time.Month((int(a.Month())-1)/3*3+1), 1, a.Location())
		b = CivilDate(a.Year(), a.Month()+3, 0, a.Location())
	case ModeYear:
		a = CivilDate(a.Year(), time.January, 1, a.Location())
		b = CivilDate(a.Year(), time.December, 31, a.Location())
	}
	return DateRange{Start: a, End: b}
}

// UnitIndex returns the zero-based cell index of d within its unit grid.
func UnitIndex(d time.Time, mode Mode) int {
	switch mode {
	case ModeQuarter:
		return (int(d.Month()) - 1) / 3
	case ModeYear:
		return d.Year() - YearGridStart(d.Year())
	default:
		return int(d.Month()) - 1
	}
}

// UnitDate returns the first civil day of the n-th unit cell for month and mode.
func UnitDate(month time.Time, n int, mode Mode) time.Time {
	if mode == ModeYear {
		return CivilDate(YearGridStart(month.Year())+n, time.January, 1, month.Location())
	}
	if mode == ModeQuarter {
		n *= 3
	}
	return CivilDate(month.Year(), time.Month(n+1), 1, month.Location())
}

// FirstWeekday resolves an optional caller weekday override against regionFirst.
func FirstWeekday(override *time.Weekday, regionFirst time.Weekday) time.Weekday {
	if override != nil && *override >= time.Sunday && *override <= time.Saturday {
		return *override
	}
	if regionFirst < time.Sunday || regionFirst > time.Saturday {
		return time.Sunday
	}
	return regionFirst
}

// NormalizePickerMode maps unsupported multi-value modes to ModeDay for single
// date pickers.
func NormalizePickerMode(mode Mode) Mode {
	if mode == ModeMultiple || mode == ModeRange {
		return ModeDay
	}
	return mode
}

// QuarterNumber returns the 1-based calendar quarter (1..4) of d.
func QuarterNumber(d time.Time) int {
	return (int(d.Month())-1)/3 + 1
}
