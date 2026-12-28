package calendarcore

import (
	"math"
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
	if d.Location() == time.UTC && d.Nanosecond() == 0 && d.Unix()%86400 == 0 {
		return d.Round(0)
	}
	return CivilIn(d, d.Location())
}

// CivilIn projects d's calendar year, month, and day into loc as the start of
// that civil day. A nil loc defaults to time.UTC.
func CivilIn(d time.Time, loc *time.Location) time.Time {
	year, month, day := d.Date()
	return CivilDate(year, month, day, loc)
}

func sameYMD(t time.Time, year int, month time.Month, day int) bool {
	y, m, d := t.Date()
	return y == year && m == month && d == day
}

// CivilDate constructs the first valid local instant on the given civil date in
// loc, handling midnight DST jumps and fall-back midnights via ZoneBounds. A
// nil loc defaults to time.UTC.
func CivilDate(year int, month time.Month, day int, loc *time.Location) time.Time {
	if loc == nil || loc == time.UTC {
		return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	}
	ty, tm, td := time.Date(year, month, day, 12, 0, 0, 0, time.UTC).Date()
	d := time.Date(year, month, day, 0, 0, 0, 0, loc)
	if sameYMD(d, ty, tm, td) {
		if start, _ := d.ZoneBounds(); !start.IsZero() && sameYMD(start, ty, tm, td) && !start.After(d) {
			prev := start.Add(-time.Nanosecond)
			if sameYMD(prev, ty, tm, td) {
				first := prev.Add(
					-time.Duration(prev.Hour())*time.Hour -
						time.Duration(prev.Minute())*time.Minute -
						time.Duration(prev.Second())*time.Second -
						time.Duration(prev.Nanosecond()),
				)
				if sameYMD(first, ty, tm, td) && first.Before(d) {
					return first
				}
				if pStart, _ := prev.ZoneBounds(); !pStart.IsZero() && sameYMD(pStart, ty, tm, td) && pStart.Before(d) {
					return pStart
				}
			}
		}
		return d
	}
	// A clock jump at midnight can make time.Date return the previous
	// evening. The new zone starts at the first valid time of this day.
	noon := time.Date(year, month, day, 12, 0, 0, 0, loc)
	if !sameYMD(noon, ty, tm, td) {
		return d
	}
	start, _ := noon.ZoneBounds()
	if !start.IsZero() && sameYMD(start, ty, tm, td) {
		return start
	}
	return noon
}

func civilDateExact(year int, month time.Month, day int, loc *time.Location) (time.Time, bool) {
	if loc == nil || loc == time.UTC {
		d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		if d.IsZero() {
			return time.Time{}, false
		}
		return d, true
	}
	ty, tm, td := time.Date(year, month, day, 12, 0, 0, 0, time.UTC).Date()
	d := CivilDate(year, month, day, loc)
	if d.IsZero() || !sameYMD(d, ty, tm, td) {
		return time.Time{}, false
	}
	return d, true
}

func stepExistingCivilDate(year int, month time.Month, day, dir int, loc *time.Location) (time.Time, bool) {
	if dir == 0 {
		dir = 1
	}
	for i := range 8 {
		if d, ok := civilDateExact(year, month, day+i*dir, loc); ok {
			return d, true
		}
	}
	return CivilDate(year, month, day, loc), false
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

func daysInGregorianMonth(year int, month time.Month) int {
	switch month {
	case time.April, time.June, time.September, time.November:
		return 30
	case time.February:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	default:
		return 31
	}
}

// DaysInMonth returns the number of calendar days in the given year and month.
func DaysInMonth(year int, month time.Month) int {
	if month < time.January || month > time.December {
		m0 := int(month) - 1
		q := m0 / 12
		r := m0 % 12
		if r < 0 {
			r += 12
			q--
		}
		year += q
		month = time.Month(r + 1)
	}
	return daysInGregorianMonth(year, month)
}

// ShiftMonth shifts d by n calendar months, clamping its day to the target
// month's last day. The result is the start of the day in d's location.
func ShiftMonth(d time.Time, n int) time.Time {
	month := d.Month() + time.Month(n)
	return CivilDate(d.Year(), month, min(d.Day(), DaysInMonth(d.Year(), month)), d.Location())
}

func civilSerialYMD(year, month, day int) int64 {
	y := int64(year)
	m := int64(month)
	if m <= 2 {
		y--
	}
	var era int64
	if y >= 0 {
		era = y / 400
	} else {
		era = (y - 399) / 400
	}
	yoe := y - era*400
	var doy int64
	if m > 2 {
		doy = (153*(m-3)+2)/5 + int64(day) - 1
	} else {
		doy = (153*(m+9)+2)/5 + int64(day) - 1
	}
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

func dateDays64(a, b time.Time) int64 {
	return CivilSerial(b) - CivilSerial(a) + 1
}

func clampInt64ToInt(v int64) int {
	if v > math.MaxInt {
		return math.MaxInt
	}
	if v < math.MinInt {
		return math.MinInt
	}
	return int(v)
}

// DateDays returns the inclusive count of civil days from a to b using
// overflow-safe proleptic Gregorian day serials.
func DateDays(a, b time.Time) int {
	return clampInt64ToInt(dateDays64(a, b))
}

// DiffAbsDays returns the absolute number of civil days between a and b.
func DiffAbsDays(a, b time.Time) int {
	d := CivilSerial(b) - CivilSerial(a)
	if d < 0 {
		d = -d
	}
	return clampInt64ToInt(d)
}

// CivilSerial returns a monotonic UTC day number for d's civil calendar date.
func CivilSerial(d time.Time) int64 {
	y, m, day := d.Date()
	return civilSerialYMD(y, int(m), day)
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
		off := WeekOffset(a, first)
		y, m, day := a.Date()
		loc := a.Location()
		if d.IsZero() && off == 0 {
			a = time.Time{}
		} else {
			a, _ = stepExistingCivilDate(y, m, day-off, 1, loc)
		}
		b, _ = stepExistingCivilDate(y, m, day+6-off, -1, loc)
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
