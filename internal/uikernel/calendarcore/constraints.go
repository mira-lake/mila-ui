package calendarcore

import (
	"sort"
	"time"
)

// MaxPredicateRangeDays caps inclusive range validation when DisabledDate is
// set so rendering fails closed with bounded predicate calls.
const MaxPredicateRangeDays = 3660

// Constraints blocks days outside inclusive bounds or matching DisabledDate.
// MaxDays limits inclusive range length; zero means unlimited.
type Constraints struct {
	Min, Max     time.Time
	DisabledDate func(time.Time) bool
	MaxDays      int
}

// Allows reports whether a single civil day satisfies bounds and DisabledDate.
func (c Constraints) Allows(d time.Time) bool {
	return !d.IsZero() &&
		(c.Min.IsZero() || DateNumber(d) >= DateNumber(c.Min)) &&
		(c.Max.IsZero() || DateNumber(d) <= DateNumber(c.Max)) &&
		(c.DisabledDate == nil || !c.DisabledDate(d))
}

// AllowsRange reports whether both inclusive civil endpoints and every day
// between them satisfy c. Predicates receive normalized local days. When
// DisabledDate is set, spans longer than MaxPredicateRangeDays fail closed.
func (c Constraints) AllowsRange(r DateRange) bool {
	r = DateRange{Start: Civil(r.Start), End: Civil(r.End)}
	if !c.Allows(r.Start) || !c.Allows(r.End) || DateNumber(r.End) < DateNumber(r.Start) {
		return false
	}
	if c.MaxDays > 0 || c.DisabledDate != nil {
		days := dateDays64(r.Start, r.End)
		if days <= 0 || (c.MaxDays > 0 && days > int64(c.MaxDays)) || (c.DisabledDate != nil && days > MaxPredicateRangeDays) {
			return false
		}
	}
	if c.DisabledDate != nil {
		steps := 0
		for d := AddCivilDays(r.Start, 1); DateNumber(d) < DateNumber(r.End); {
			steps++
			if steps > MaxPredicateRangeDays || DateNumber(d) <= DateNumber(r.Start) {
				return false
			}
			if c.DisabledDate(d) {
				return false
			}
			next := AddCivilDays(d, 1)
			// Some location transitions omit a local day or midnight. Do not
			// loop forever when time.Date normalizes back to the same date.
			if DateNumber(next) <= DateNumber(d) {
				return false
			}
			d = next
		}
	}
	return true
}

// HasActiveRangeStart reports whether val is awaiting a second range endpoint
// anchored on a start day that is still allowed by cons.
func HasActiveRangeStart(val Value, cons Constraints) bool {
	return !val.Start.IsZero() && val.End.IsZero() && cons.Allows(Civil(val.Start))
}

// AllowsDay reports whether day is selectable under mode, current selection val,
// constraints cons, and week start first.
func AllowsDay(mode Mode, val Value, cons Constraints, first time.Weekday, day time.Time) bool {
	if !cons.Allows(day) {
		return false
	}
	if mode == ModeRange && HasActiveRangeStart(val, cons) {
		return cons.AllowsRange(OrderedRange(val.Start, day))
	}
	if mode == ModeWeek {
		return cons.AllowsRange(DateUnit(day, mode, first))
	}
	return true
}

// ChosenDate reports whether d is selected by v in mode.
func ChosenDate(v Value, d time.Time, mode Mode) bool {
	if mode == ModeMultiple {
		for _, x := range v.Days {
			if SameDate(x, d) {
				return true
			}
		}
		return false
	}
	return SameDate(v.Start, d) || SameDate(v.End, d)
}

// NextValue computes the candidate selection after activating civil day d in mode.
func NextValue(v Value, d time.Time, mode Mode, first time.Weekday) Value {
	d = Civil(d)
	switch mode {
	case ModeMultiple:
		dn := DateNumber(d)
		n := len(v.Days)
		strictlySorted := true
		found := -1
		insertAt := n
		prevNum := 0
		for i, x := range v.Days {
			xn := DateNumber(x)
			if i > 0 && xn <= prevNum {
				strictlySorted = false
			}
			prevNum = xn
			if found < 0 && xn == dn {
				found = i
			}
			if strictlySorted && insertAt == n && xn > dn {
				insertAt = i
			}
		}
		if strictlySorted {
			if found >= 0 {
				if n == 1 {
					v.Days = nil
				} else {
					days := make([]time.Time, n-1)
					copy(days[:found], v.Days[:found])
					copy(days[found:], v.Days[found+1:])
					v.Days = days
				}
			} else {
				days := make([]time.Time, n+1)
				copy(days[:insertAt], v.Days[:insertAt])
				days[insertAt] = d
				copy(days[insertAt+1:], v.Days[insertAt:])
				v.Days = days
			}
		} else {
			days := make([]time.Time, 0, n+1)
			if found >= 0 {
				for _, x := range v.Days {
					if DateNumber(x) != dn {
						days = append(days, x)
					}
				}
			} else {
				days = append(days, v.Days...)
				days = append(days, d)
			}
			sort.Slice(days, func(i, j int) bool {
				return DateNumber(days[i]) < DateNumber(days[j])
			})
			// Deduplicate identical civil dates while preserving first entry.
			w := 0
			for _, x := range days {
				if w > 0 && DateNumber(x) == DateNumber(days[w-1]) {
					continue
				}
				days[w] = x
				w++
			}
			days = days[:w]
			if len(days) == 0 {
				v.Days = nil
			} else {
				v.Days = days
			}
		}
	case ModeRange:
		if v.Start.IsZero() || !v.End.IsZero() {
			v.DateRange = DateRange{Start: d}
		} else {
			v.DateRange = OrderedRange(v.Start, d)
		}
	default:
		v.DateRange = DateUnit(d, mode, first)
	}
	return v
}

// TryPick validates picking d under mode and constraints, returning the next
// value and true when the pick is permitted.
func TryPick(v Value, d time.Time, mode Mode, cons Constraints, first time.Weekday) (Value, bool) {
	if mode == ModeRange && !v.Start.IsZero() && v.End.IsZero() && !cons.Allows(Civil(v.Start)) {
		d = Civil(d)
		if !cons.Allows(d) {
			return Value{}, false
		}
		return Value{DateRange: DateRange{Start: d}}, true
	}
	next := NextValue(v, d, mode, first)
	valid := cons.Allows(d)
	if mode != ModeMultiple && !next.End.IsZero() {
		valid = cons.AllowsRange(next.DateRange)
	}
	if !valid {
		return Value{}, false
	}
	return next, true
}

// RangeReachableBounds scans outward once from an already-validated start over
// a verified contiguous same-location civil subdomain covering [winMin, winMax]
// for ModeRange end selection when DisabledDate is set. It returns empty=true
// when no day in the window can be allowed, or ok=false on any location
// mismatch, zero-time crossing, or calendar discontinuity so callers can fall
// back to exact per-day AllowsDay checks.
func RangeReachableBounds(cons Constraints, start time.Time, winMin, winMax int64, loc *time.Location) (minReachable, maxReachable int64, empty, ok bool) {
	if cons.DisabledDate == nil || start.IsZero() || loc == nil || start.Location() != loc {
		return 0, 0, false, false
	}

	startSerial := CivilSerial(start)
	maxSpan := MaxPredicateRangeDays
	if cons.MaxDays > 0 && cons.MaxDays < maxSpan {
		maxSpan = cons.MaxDays
	}
	maxDelta := int64(maxSpan - 1)
	if (winMin > startSerial && winMin-startSerial > maxDelta) ||
		(startSerial > winMax && startSerial-winMax > maxDelta) {
		return 0, 0, true, true
	}
	lowerBound := startSerial - maxDelta
	upperBound := startSerial + maxDelta
	if !cons.Min.IsZero() {
		lowerBound = max(lowerBound, CivilSerial(cons.Min))
	}
	if !cons.Max.IsZero() {
		upperBound = min(upperBound, CivilSerial(cons.Max))
	}
	if winMax < lowerBound || winMin > upperBound {
		return 0, 0, true, true
	}

	needMin := max(winMin, lowerBound)
	needMax := min(winMax, upperBound)

	minReachable = startSerial
	maxReachable = startSerial

	if needMax > startSerial {
		cur := start
		curSerial := startSerial
		curNum := DateNumber(cur)
		for curSerial < needMax {
			next := AddCivilDays(cur, 1)
			nextSerial := CivilSerial(next)
			nextNum := DateNumber(next)
			if next.IsZero() || next.Location() != loc || nextSerial != curSerial+1 || nextNum <= curNum || !Civil(next).Equal(next) {
				return 0, 0, false, false
			}
			if cons.DisabledDate(next) {
				break
			}
			cur = next
			curSerial = nextSerial
			curNum = nextNum
			maxReachable = curSerial
		}
	}

	if needMin < startSerial {
		cur := start
		curSerial := startSerial
		curNum := DateNumber(cur)
		for curSerial > needMin {
			prev := AddCivilDays(cur, -1)
			prevSerial := CivilSerial(prev)
			prevNum := DateNumber(prev)
			if prev.IsZero() || prev.Location() != loc || prevSerial != curSerial-1 || prevNum >= curNum || !Civil(prev).Equal(prev) {
				return 0, 0, false, false
			}
			fwd := AddCivilDays(prev, 1)
			if fwd.IsZero() || fwd.Location() != loc || CivilSerial(fwd) != curSerial || DateNumber(fwd) <= prevNum || !fwd.Equal(cur) {
				return 0, 0, false, false
			}
			if cons.DisabledDate(prev) {
				break
			}
			cur = prev
			curSerial = prevSerial
			curNum = prevNum
			minReachable = curSerial
		}
	}

	return minReachable, maxReachable, false, true
}

// FillRangeAllowed computes slotAllowed for ModeRange end selection when
// DisabledDate is set. Inside a verified contiguous same-location civil
// subdomain it scans once outward from val.Start to bound reachable days in
// O(1) per slot; any anomaly falls back to exact per-slot AllowsDay checks.
func FillRangeAllowed(
	mode Mode,
	val Value,
	cons Constraints,
	first time.Weekday,
	months int,
	slotDays *[MaxDaySlots]time.Time,
	slotHidden *[MaxDaySlots]bool,
	slotAllowed *[MaxDaySlots]bool,
) {
	if months < 0 {
		return
	}
	total := min(months*SlotsPerMonth, MaxDaySlots)
	fallback := func() {
		for slot := range total {
			if slotHidden[slot] {
				continue
			}
			slotAllowed[slot] = AllowsDay(mode, val, cons, first, slotDays[slot])
		}
	}

	start := Civil(val.Start)
	if !cons.Allows(start) {
		fallback()
		return
	}

	var visMin, visMax int64
	hasVisible := false
	prevSerial := int64(0)
	prevNum := 0
	loc := start.Location()
	for slot := range total {
		if slotHidden[slot] {
			continue
		}
		day := slotDays[slot]
		if day.IsZero() || day.Location() != loc || !Civil(day).Equal(day) {
			fallback()
			return
		}
		s := CivilSerial(day)
		num := DateNumber(day)
		if !hasVisible {
			visMin, visMax = s, s
			hasVisible = true
		} else {
			if s != prevSerial+1 || num <= prevNum {
				fallback()
				return
			}
			visMax = s
		}
		prevSerial = s
		prevNum = num
	}
	if !hasVisible {
		return
	}

	minReachable, maxReachable, empty, ok := RangeReachableBounds(cons, start, visMin, visMax, loc)
	if !ok {
		fallback()
		return
	}
	if empty {
		for slot := range total {
			if !slotHidden[slot] {
				slotAllowed[slot] = false
			}
		}
		return
	}

	for slot := range total {
		if slotHidden[slot] {
			continue
		}
		s := CivilSerial(slotDays[slot])
		slotAllowed[slot] = s >= minReachable && s <= maxReachable
	}
}

// FindRangeStep accelerates bounded linear day scans (such as keyboard
// navigation) in ModeRange with DisabledDate by reusing RangeReachableBounds.
// It returns handled=false on any anomalous calendar domain so callers can
// fall back to exact per-candidate AllowsDay checks.
func FindRangeStep(mode Mode, val Value, cons Constraints, d time.Time, direction, maxTries int) (target time.Time, found, handled bool) {
	if mode != ModeRange || val.Start.IsZero() || !val.End.IsZero() || cons.DisabledDate == nil || maxTries <= 0 {
		return time.Time{}, false, false
	}
	if direction != 1 && direction != -1 {
		return time.Time{}, false, false
	}
	start := Civil(val.Start)
	if !cons.Allows(start) {
		return time.Time{}, false, false
	}
	if d.IsZero() || d.Location() != start.Location() || !Civil(d).Equal(d) {
		return time.Time{}, false, false
	}
	loc := start.Location()
	startSerial := CivilSerial(start)
	dSerial := CivilSerial(d)
	var winMin, winMax int64
	if direction > 0 {
		if dSerial >= startSerial {
			winMin, winMax = dSerial, dSerial
		} else {
			winMin = dSerial
			winMax = min(startSerial, dSerial+int64(maxTries-1))
		}
	} else {
		if dSerial <= startSerial {
			winMin, winMax = dSerial, dSerial
		} else {
			winMin = max(startSerial, dSerial-int64(maxTries-1))
			winMax = dSerial
		}
	}
	minReachable, maxReachable, empty, ok := RangeReachableBounds(cons, start, winMin, winMax, loc)
	if !ok {
		return time.Time{}, false, false
	}
	if empty {
		return time.Time{}, false, true
	}

	var targetSerial int64
	if direction > 0 {
		if dSerial > maxReachable {
			return time.Time{}, false, true
		}
		targetSerial = max(dSerial, minReachable)
		if targetSerial-dSerial >= int64(maxTries) {
			return time.Time{}, false, true
		}
	} else {
		if dSerial < minReachable {
			return time.Time{}, false, true
		}
		targetSerial = min(dSerial, maxReachable)
		if dSerial-targetSerial >= int64(maxTries) {
			return time.Time{}, false, true
		}
	}

	// Step along the candidate trajectory from d to targetSerial with zero
	// predicate calls, falling back if the trajectory hits any discontinuity.
	cur := d
	curSerial := dSerial
	curNum := DateNumber(cur)
	for curSerial != targetSerial {
		next := AddCivilDays(cur, direction)
		nextSerial := CivilSerial(next)
		nextNum := DateNumber(next)
		monotonic := nextNum > curNum
		if direction < 0 {
			monotonic = nextNum < curNum
		}
		if next.IsZero() || next.Location() != loc || nextSerial != curSerial+int64(direction) || !monotonic || !Civil(next).Equal(next) {
			return time.Time{}, false, false
		}
		cur = next
		curSerial = nextSerial
		curNum = nextNum
	}
	return cur, true, true
}
