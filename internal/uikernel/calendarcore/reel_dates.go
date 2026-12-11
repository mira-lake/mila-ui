package calendarcore

import "time"

// ReelLayout selects date-and-time or time-only drum configurations.
type ReelLayout uint8

const (
	// ReelRelative displays a continuous day drum paired with time drums.
	ReelRelative ReelLayout = iota
	// ReelCalendar displays independent month, day, and year drums with time drums.
	ReelCalendar
	// ReelTime displays only hour, minute, and optional AM/PM drums.
	ReelTime
)

// ReelClock controls 12-hour versus 24-hour time drums.
type ReelClock uint8

const (
	// ReelClockAuto follows the host region hour cycle and locale convention.
	ReelClockAuto ReelClock = iota
	// ReelClock12 shows 1..12 hours paired with an AM/PM period drum.
	ReelClock12
	// ReelClock24 shows 00..23 hours without a period drum.
	ReelClock24
)

const (
	// MaxReelColumns is the maximum number of simultaneous drums in a DateReel.
	MaxReelColumns = 6
	// MaxReelDateSearchDays bounds symmetric outward search for allowed days.
	MaxReelDateSearchDays = 732
)

// NormalizeMinuteStep clamps step to one of the supported minute intervals
// (1, 5, 10, 15, 20, or 30), defaulting 0 to 5.
func NormalizeMinuteStep(step int) int {
	switch {
	case step == 0:
		return 5
	case step <= 1:
		return 1
	case step <= 5:
		return 5
	case step <= 10:
		return 10
	case step <= 15:
		return 15
	case step <= 20:
		return 20
	default:
		return 30
	}
}

// ResolveTwentyFourHour resolves 24-hour clock mode from explicit clock option,
// region hour cycle (12 or 24), and a formatted 15:00 locale sample fallback.
func ResolveTwentyFourHour(clock ReelClock, regionHourCycle int, sampleHas15 bool) bool {
	switch clock {
	case ReelClock12:
		return false
	case ReelClock24:
		return true
	default:
		switch regionHourCycle {
		case 12:
			return false
		case 24:
			return true
		default:
			return sampleHas15
		}
	}
}

// ReelReferenceNow selects today (or clockNow when today is zero) projected
// into value's location when value is non-zero.
func ReelReferenceNow(value, today, clockNow time.Time) time.Time {
	ref := today
	if ref.IsZero() {
		ref = clockNow
	}
	if !value.IsZero() {
		return ref.In(value.Location())
	}
	return ref
}

// SameWallMoment reports whether a and b represent the exact same instant,
// calendar fields, and location name.
func SameWallMoment(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return a.IsZero() && b.IsZero()
	}
	return a.Year() == b.Year() &&
		a.Month() == b.Month() &&
		a.Day() == b.Day() &&
		a.Hour() == b.Hour() &&
		a.Minute() == b.Minute() &&
		a.Second() == b.Second() &&
		a.Nanosecond() == b.Nanosecond() &&
		a.Location().String() == b.Location().String() &&
		a.Equal(b)
}

// NearestMinuteSlot rounds minutes to the nearest slot index within [0, count-1].
func NearestMinuteSlot(minutes, step, count int) int {
	if step <= 0 || count <= 0 {
		return 0
	}
	if minutes <= 0 {
		return 0
	}
	return min(count-1, (minutes+step/2)/step)
}

// SnapMomentToStep rounds t's hour and minute to the nearest minute step and
// clears seconds and nanoseconds while retaining t's civil date and location.
func SnapMomentToStep(t time.Time, step int) time.Time {
	step = NormalizeMinuteStep(step)
	totalMin := t.Hour()*60 + t.Minute()
	snapped := NearestMinuteSlot(totalMin, step, 24*60/step) * step
	return time.Date(t.Year(), t.Month(), t.Day(), snapped/60, snapped%60, 0, 0, t.Location())
}

// ReelBounds computes inclusive minimum and maximum civil days for layout and
// constraints relative to today.
func ReelBounds(today time.Time, layout ReelLayout, cons Constraints) (minDay, maxDay time.Time) {
	loc := today.Location()
	base := Civil(today)
	if layout == ReelCalendar {
		minDay = CivilDate(base.Year()-100, time.January, 1, loc)
		maxDay = CivilDate(base.Year()+10, time.December, 31, loc)
	} else {
		minDay = AddCivilDays(base, -30)
		maxDay = CivilDate(base.Year()+1, base.Month(), base.Day(), loc)
	}
	if !cons.Min.IsZero() {
		minDay = CivilDate(cons.Min.Year(), cons.Min.Month(), cons.Min.Day(), loc)
	}
	if !cons.Max.IsZero() {
		maxDay = CivilDate(cons.Max.Year(), cons.Max.Month(), cons.Max.Day(), loc)
	}
	if DateNumber(maxDay) < DateNumber(minDay) {
		// Supply a renderable drum even for an empty explicit interval.
		// DayAllowed still checks the original constraints before adoption.
		if cons.Min.IsZero() {
			minDay = maxDay
		} else {
			maxDay = minDay
		}
	}
	return minDay, maxDay
}

// DayAllowed reports whether d lies within [minDay, maxDay] and satisfies cons.
func DayAllowed(d, minDay, maxDay time.Time, cons Constraints) bool {
	dn := DateNumber(d)
	if dn < DateNumber(minDay) || dn > DateNumber(maxDay) {
		return false
	}
	return cons.Allows(Civil(d))
}

// ClampMomentToValidDay clamps candidate's civil date into [minDay, maxDay]
// and searches outward symmetrically within MaxReelDateSearchDays for the
// nearest allowed day, preserving candidate's hour, minute, and location.
func ClampMomentToValidDay(candidate, minDay, maxDay time.Time, cons Constraints) (time.Time, bool) {
	loc := candidate.Location()
	hr, mn := candidate.Hour(), candidate.Minute()
	d := Civil(candidate)
	if DateNumber(d) < DateNumber(minDay) {
		d = minDay
	}
	if DateNumber(d) > DateNumber(maxDay) {
		d = maxDay
	}
	if DayAllowed(d, minDay, maxDay, cons) {
		return time.Date(d.Year(), d.Month(), d.Day(), hr, mn, 0, 0, loc), true
	}
	totalSpan := min(max(0, DateDays(minDay, maxDay)), MaxReelDateSearchDays)
	for offset := 1; offset <= totalSpan; offset++ {
		fwd := AddCivilDays(d, offset)
		if DateNumber(fwd) <= DateNumber(maxDay) && DayAllowed(fwd, minDay, maxDay, cons) {
			return time.Date(fwd.Year(), fwd.Month(), fwd.Day(), hr, mn, 0, 0, loc), true
		}
		back := AddCivilDays(d, -offset)
		if DateNumber(back) >= DateNumber(minDay) && DayAllowed(back, minDay, maxDay, cons) {
			return time.Date(back.Year(), back.Month(), back.Day(), hr, mn, 0, 0, loc), true
		}
	}
	return time.Date(d.Year(), d.Month(), d.Day(), hr, mn, 0, 0, loc), false
}

// ReelPresetTarget resolves a preset time into a snapped candidate moment.
// ReelTime retains draft's civil date and location while applying the preset's
// wall-clock hour and minute.
func ReelPresetTarget(presetTime, now, draft time.Time, layout ReelLayout, minuteStep int) time.Time {
	target := presetTime.In(now.Location())
	if layout == ReelTime {
		target = time.Date(draft.Year(), draft.Month(), draft.Day(), presetTime.Hour(), presetTime.Minute(), 0, 0, draft.Location())
	}
	return SnapMomentToStep(target, minuteStep)
}

// ReelDateColumnCount returns the number of date columns rendered for layout.
func ReelDateColumnCount(layout ReelLayout) int {
	switch layout {
	case ReelCalendar:
		return 3
	case ReelTime:
		return 0
	default:
		return 1
	}
}

// RelativeDayOffset returns the signed day offset (-1, 0, or 1) when target is
// yesterday, today, or tomorrow relative to today.
func RelativeDayOffset(target, today time.Time) (int, bool) {
	diff := DateDays(today, target) - 1
	if diff >= -1 && diff <= 1 {
		return diff, true
	}
	return 0, false
}

// CapitalizeASCIIFirst uppercases a leading lowercase ASCII letter in word.
func CapitalizeASCIIFirst(word string) string {
	if word == "" {
		return ""
	}
	r := []rune(word)
	if r[0] >= 'a' && r[0] <= 'z' {
		r[0] -= 'a' - 'A'
		return string(r)
	}
	return word
}

// ReelRelativeDaySkeleton chooses the CLDR date skeleton for a relative-day
// drum entry outside Today.
func ReelRelativeDaySkeleton(day, today time.Time) string {
	if day.Year() != today.Year() && DiffAbsDays(today, day) > 300 {
		return "yMMMd"
	}
	return "MMMEd"
}

// ReelHeadlineSkeleton chooses the CLDR date skeleton for the reel headline
// when a relative day word does not apply.
func ReelHeadlineSkeleton(t, today time.Time) string {
	if t.Year() != today.Year() {
		return "yMMMEd"
	}
	return "MMMEd"
}
