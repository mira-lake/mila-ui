package calendarcore

import (
	"math"
	"strconv"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// ReelColKind identifies the semantic unit represented by a single reel drum.
type ReelColKind uint8

const (
	// ReelColRelativeDay selects an offset day from MinDay.
	ReelColRelativeDay ReelColKind = iota
	// ReelColMonth selects calendar month 1..12.
	ReelColMonth
	// ReelColCalendarDay selects calendar day-of-month 1..31.
	ReelColCalendarDay
	// ReelColYear selects calendar year offset from MinDay.Year().
	ReelColYear
	// ReelColHour selects hour 0..23 (24h) or 0..11 (12h where 0 is 12).
	ReelColHour
	// ReelColMinute selects stepped minute index 0..(60/step-1).
	ReelColMinute
	// ReelColPeriod selects AM (0) or PM (1) in 12-hour mode.
	ReelColPeriod
)

// ReelAlign specifies horizontal text alignment inside a reel drum.
type ReelAlign uint8

const (
	// ReelAlignStart aligns drum text to the inline start edge.
	ReelAlignStart ReelAlign = iota
	// ReelAlignCenter centers drum text horizontally.
	ReelAlignCenter
	// ReelAlignEnd aligns drum text to the inline end edge.
	ReelAlignEnd
)

// ReelColSpec describes one logical and measured drum column in a DateReel.
type ReelColSpec struct {
	Kind     ReelColKind
	Cyclic   bool
	Align    ReelAlign
	Key      string
	Label    string
	Count    int
	SlotBase int // Integer origin of the local animation coordinates.
	PageStep int
	Width    float32
	PadL     float32
	PadR     float32
}

// ReelDomain holds normalized civil-date bounds and time-clock settings for a
// DateReel frame.
type ReelDomain struct {
	Today, MinDay, MaxDay time.Time
	Layout                ReelLayout
	Constraints           Constraints
	TwentyFour            bool
	YMDOrder              bool
	MinuteStep            int
}

// NewReelDomain constructs a normalized ReelDomain for now and configuration.
func NewReelDomain(now time.Time, layout ReelLayout, cons Constraints, twentyFour, ymdOrder bool, minuteStep int) ReelDomain {
	if layout == ReelTime {
		cons = Constraints{}
	}
	minDay, maxDay := ReelBounds(now, layout, cons)
	return ReelDomain{
		Today:       Civil(now),
		MinDay:      minDay,
		MaxDay:      maxDay,
		Layout:      layout,
		Constraints: cons,
		TwentyFour:  twentyFour,
		YMDOrder:    ymdOrder,
		MinuteStep:  NormalizeMinuteStep(minuteStep),
	}
}

// Resolve clamps candidate to the nearest valid moment in p.
func (p ReelDomain) Resolve(candidate time.Time) (time.Time, bool) {
	if p.Layout == ReelTime {
		return candidate, true
	}
	return clampMomentToValidDay(candidate, p.MinDay, p.MaxDay, p.Constraints, NormalizeMinuteStep(p.MinuteStep))
}

// Allowed reports whether candidate is permitted in p.
func (p ReelDomain) Allowed(candidate time.Time) bool {
	return p.Layout == ReelTime || DayAllowed(candidate, p.MinDay, p.MaxDay, p.Constraints)
}

// Columns constructs the ordered drum specifications for p without heap
// allocation.
func (p ReelDomain) Columns() ([MaxReelColumns]ReelColSpec, int) {
	var columns [MaxReelColumns]ReelColSpec
	specs := columns[:0]
	switch p.Layout {
	case ReelCalendar:
		years := max(1, p.MaxDay.Year()-p.MinDay.Year()+1)
		if p.YMDOrder {
			specs = append(specs,
				ReelColSpec{Kind: ReelColYear, Key: "year", Label: "Year", Count: years, Align: ReelAlignCenter, PageStep: 10},
				ReelColSpec{Kind: ReelColMonth, Key: "month", Label: "Month", Count: 12, Cyclic: true, Align: ReelAlignCenter, PageStep: 3},
				ReelColSpec{Kind: ReelColCalendarDay, Key: "day", Label: "Day", Count: 31, Align: ReelAlignCenter, PageStep: 7},
			)
		} else {
			specs = append(specs,
				ReelColSpec{Kind: ReelColMonth, Key: "month", Label: "Month", Count: 12, Cyclic: true, Align: ReelAlignCenter, PageStep: 3},
				ReelColSpec{Kind: ReelColCalendarDay, Key: "day", Label: "Day", Count: 31, Align: ReelAlignCenter, PageStep: 7},
				ReelColSpec{Kind: ReelColYear, Key: "year", Label: "Year", Count: years, Align: ReelAlignCenter, PageStep: 10},
			)
		}
	case ReelTime:
	default:
		specs = append(specs, ReelColSpec{Kind: ReelColRelativeDay, Key: "day", Label: "Day", Count: max(1, DateDays(p.MinDay, p.MaxDay)), Align: ReelAlignEnd, PageStep: 7})
	}
	hours, hourPage := 12, 3
	if p.TwentyFour {
		hours, hourPage = 24, 6
	}
	step := NormalizeMinuteStep(p.MinuteStep)
	minutes := 60 / step
	specs = append(specs,
		ReelColSpec{Kind: ReelColHour, Key: "hour", Label: "Hour", Count: hours, Cyclic: true, Align: ReelAlignCenter, PageStep: hourPage},
		ReelColSpec{Kind: ReelColMinute, Key: "minute", Label: "Minute", Count: minutes, Cyclic: minutes >= 6, Align: ReelAlignCenter, PageStep: max(1, 15/step)},
	)
	if !p.TwentyFour {
		specs = append(specs, ReelColSpec{Kind: ReelColPeriod, Key: "period", Label: "Period", Count: 2, Align: ReelAlignStart, PageStep: 1})
	}
	return columns, len(specs)
}

// ModFloor computes the Euclidean remainder of a modulo n in [0, n-1].
func ModFloor(a, n int) int {
	if n <= 0 {
		return 0
	}
	r := a % n
	if r < 0 {
		r += n
	}
	return r
}

// NearestReelSlot maps discrete target index want to the turn closest to
// continuous wheel position target when spec is cyclic.
func NearestReelSlot(target float32, want int, spec ReelColSpec) int {
	if !spec.Cyclic || spec.Count <= 0 {
		return want
	}
	if !kernelbase.IsFinite32(target) {
		return ModFloor(want, spec.Count)
	}
	current := int(math.Round(float64(target)))
	delta := ModFloor(want, spec.Count) - ModFloor(current, spec.Count)
	distance := float64(current+delta) - float64(target)
	if distance > float64(spec.Count)/2 {
		delta -= spec.Count
	} else if distance < -float64(spec.Count)/2 {
		delta += spec.Count
	}
	return current + delta
}

// ColumnBoundsRange returns the inclusive discrete index bounds [lo, hi] for sp
// given draft's month length.
func ColumnBoundsRange(sp ReelColSpec, draft time.Time) (lo, hi int) {
	switch sp.Kind {
	case ReelColCalendarDay:
		return 0, max(0, DaysInMonth(draft.Year(), draft.Month())-1)
	default:
		return 0, max(0, sp.Count-1)
	}
}

// HomeEndSlot returns the target raw slot for Home (toEnd=false) or End
// (toEnd=true), staying on anchor's current turn for cyclic columns.
func HomeEndSlot(sp ReelColSpec, draft time.Time, anchor float32, toEnd bool) int {
	lo, hi := ColumnBoundsRange(sp, draft)
	slot := lo
	if toEnd {
		slot = hi
	}
	if sp.Cyclic && sp.Count > 0 && kernelbase.IsFinite32(anchor) {
		turn := int(math.Round(float64(anchor)))
		slot += turn - ModFloor(turn, sp.Count)
	}
	return slot
}

// IndexFor maps draft onto the discrete zero-based slot index for kind.
func (p ReelDomain) IndexFor(draft time.Time, kind ReelColKind) int {
	switch kind {
	case ReelColRelativeDay:
		return max(0, DateDays(p.MinDay, draft)-1)
	case ReelColMonth:
		return int(draft.Month()) - 1
	case ReelColCalendarDay:
		return draft.Day() - 1
	case ReelColYear:
		return max(0, draft.Year()-p.MinDay.Year())
	case ReelColHour:
		if p.TwentyFour {
			return draft.Hour()
		}
		return draft.Hour() % 12
	case ReelColMinute:
		step := NormalizeMinuteStep(p.MinuteStep)
		return (draft.Minute() / step) % (60 / step)
	case ReelColPeriod:
		if draft.Hour() >= 12 {
			return 1
		}
		return 0
	default:
		return 0
	}
}

// candidateForSlot builds the unvalidated candidate moment after moving column
// sp to rawSlot, returning the candidate, clamped raw slot index, and whether
// the slot mapped to an existing local civil instant.
func (p ReelDomain) candidateForSlot(draft, clock time.Time, sp ReelColSpec, rawSlot int) (candidate time.Time, clampedRaw int, ok bool) {
	var discrete int
	if sp.Cyclic {
		discrete = ModFloor(rawSlot, sp.Count)
		clampedRaw = rawSlot
	} else {
		lo, hi := ColumnBoundsRange(sp, draft)
		rawSlot = max(lo, min(hi, rawSlot))
		discrete = rawSlot
		clampedRaw = rawSlot
	}

	loc := draft.Location()
	yr, mo, dy := draft.Date()
	hr, mn := clock.Hour(), clock.Minute()

	switch sp.Kind {
	case ReelColRelativeDay:
		yr, mo, dy = time.Date(p.MinDay.Year(), p.MinDay.Month(), p.MinDay.Day()+discrete, 0, 0, 0, 0, time.UTC).Date()
	case ReelColMonth:
		mo = time.Month(discrete + 1)
		dy = min(dy, DaysInMonth(yr, mo))
	case ReelColCalendarDay:
		dy = min(discrete+1, DaysInMonth(yr, mo))
	case ReelColYear:
		yr = p.MinDay.Year() + discrete
		dy = min(dy, DaysInMonth(yr, mo))
	case ReelColHour:
		if p.TwentyFour {
			hr = discrete
		} else {
			period := hr / 12
			hr = period*12 + discrete
		}
	case ReelColMinute:
		mn = discrete * NormalizeMinuteStep(p.MinuteStep)
	case ReelColPeriod:
		hr = discrete*12 + (hr % 12)
	}

	if cand, valid := wallSlot(yr, mo, dy, hr, mn, loc, clock); valid {
		return cand, clampedRaw, true
	}
	// Date edits may land on a day with a missing hour. Keep that day
	// when possible. Direct clock edits into a gap leave the draft intact.
	if sp.Kind < ReelColHour {
		if day, exists := civilDateExact(yr, mo, dy, loc); exists {
			if cand, valid := momentOnCivilDay(day, clock, hr, mn, NormalizeMinuteStep(p.MinuteStep), loc); valid {
				return cand, clampedRaw, true
			}
		}
	}
	return draft, clampedRaw, false
}

// StepSlot resolves the target slot for a directional step delta from current.
// For day columns, it skips missing civil days and (when DisabledDate is set)
// blocked days in the requested direction rather than snapping back.
func (p ReelDomain) StepSlot(draft time.Time, sp ReelColSpec, current, delta int) (slot int, ok bool) {
	if delta == 0 {
		return current, false
	}
	target := current + delta
	if sp.Kind == ReelColHour || sp.Kind == ReelColMinute || sp.Kind == ReelColPeriod {
		direction := 1
		if delta < 0 {
			direction = -1
		}
		for range sp.Count {
			if !sp.Cyclic {
				target = max(0, min(target, sp.Count-1))
			}
			cand, _, valid := p.candidateForSlot(draft, draft, sp, target)
			if valid && p.IndexFor(cand, sp.Kind) == ModFloor(target, sp.Count) {
				return target, true
			}
			target += direction
		}
		return current, false
	}
	if sp.Kind != ReelColRelativeDay && sp.Kind != ReelColCalendarDay {
		return target, true
	}
	if p.Constraints.DisabledDate == nil {
		lo, hi := ColumnBoundsRange(sp, draft)
		clamped := max(lo, min(hi, target))
		var exists bool
		if sp.Kind == ReelColCalendarDay {
			_, exists = civilDateExact(draft.Year(), draft.Month(), clamped+1, draft.Location())
		} else {
			_, exists = civilDateExact(p.MinDay.Year(), p.MinDay.Month(), p.MinDay.Day()+clamped, draft.Location())
		}
		if exists {
			return target, true
		}
	}
	lo, hi := ColumnBoundsRange(sp, draft)
	direction := 1
	if delta > 0 {
		lo = current + 1
	} else {
		direction = -1
		hi = current - 1
	}
	if lo > hi {
		return current, false
	}
	target = max(lo, min(hi, target))
	for offset := 0; offset <= min(MaxReelDateSearchDays, hi-lo); offset++ {
		for side, cand := range [...]int{target + direction*offset, target - direction*offset} {
			if offset == 0 && side != 0 {
				continue
			}
			if cand < lo || cand > hi {
				continue
			}
			var day time.Time
			var exists bool
			if sp.Kind == ReelColCalendarDay {
				day, exists = civilDateExact(draft.Year(), draft.Month(), cand+1, draft.Location())
			} else {
				day, exists = civilDateExact(p.MinDay.Year(), p.MinDay.Month(), p.MinDay.Day()+cand, draft.Location())
			}
			if exists && DayAllowed(day, p.MinDay, p.MaxDay, p.Constraints) {
				return cand, true
			}
		}
	}
	return current, false
}

func (p ReelDomain) relativeDayDate(idx int) (time.Time, bool) {
	return civilDateExact(p.MinDay.Year(), p.MinDay.Month(), p.MinDay.Day()+idx, p.MinDay.Location())
}

// RelativeDaySlot resolves offset slot idx from p.MinDay to its exact local
// civil day, reporting ok=false when that calendar date is skipped in
// p.MinDay's location and whether an existing day is dimmed under p.
func (p ReelDomain) RelativeDaySlot(idx int) (day time.Time, dimmed, ok bool) {
	d, exists := p.relativeDayDate(idx)
	if !exists {
		return time.Time{}, true, false
	}
	return d, !DayAllowed(d, p.MinDay, p.MaxDay, p.Constraints), true
}

// MonthDimmed reports whether monthIdx (0..11) in draft's year lies completely
// outside [p.MinDay, p.MaxDay].
func (p ReelDomain) MonthDimmed(draft time.Time, monthIdx int) bool {
	y := draft.Year()
	mo := monthIdx
	if mo < 0 || mo >= 12 {
		q := mo / 12
		r := mo % 12
		if r < 0 {
			r += 12
			q--
		}
		y += q
		mo = r
	}
	month := mo + 1
	lastDay := daysInGregorianMonth(y, time.Month(month))
	monthFirst := civilSerialYMD(y, month, 1)
	monthLast := civilSerialYMD(y, month, lastDay)
	return monthLast < CivilSerial(p.MinDay) || monthFirst > CivilSerial(p.MaxDay)
}

// CalendarDayEntry formats the day-of-month label and dimmed state for idx (0..30).
func (p ReelDomain) CalendarDayEntry(draft time.Time, idx int) (text string, dimmed bool) {
	dayNum := idx + 1
	text = strconv.Itoa(dayNum)
	maxInMonth := DaysInMonth(draft.Year(), draft.Month())
	if dayNum > maxInMonth {
		return text, true
	}
	d, ok := civilDateExact(draft.Year(), draft.Month(), dayNum, draft.Location())
	if !ok {
		return text, true
	}
	return text, !DayAllowed(d, p.MinDay, p.MaxDay, p.Constraints)
}

// HourText formats hour drum slot idx for 24-hour or 12-hour display.
func (p ReelDomain) HourText(idx int) string {
	if p.TwentyFour {
		return kernelbase.FormatTwoDigits(idx)
	}
	if idx == 0 {
		return "12"
	}
	return strconv.Itoa(idx)
}

// MinuteText formats minute drum slot idx for two-digit display.
func (p ReelDomain) MinuteText(idx int) string {
	return kernelbase.FormatTwoDigits(idx * NormalizeMinuteStep(p.MinuteStep))
}

// StepFocusColumn computes the adjacent focused drum index for Left/Right keys
// taking RTL reading order into account.
func StepFocusColumn(index, count int, right, rtl bool) (next int, ok bool) {
	next = index - 1
	if right != rtl {
		next = index + 1
	}
	if next >= 0 && next < count {
		return next, true
	}
	return index, false
}

// ReelKeyDelta computes the signed slot delta for Up/Down/PageUp/PageDown keys.
func ReelKeyDelta(pageStep int, isPage, isDecrease bool) int {
	delta := 1
	if isPage {
		delta = pageStep
	}
	if isDecrease {
		return -delta
	}
	return delta
}
