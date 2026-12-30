package calendarcore

import "time"

const (
	// DayRows is the fixed number of week rows in a calendar month grid.
	DayRows = 6
	// SlotsPerMonth is the number of day cells in one month grid (6 x 7).
	SlotsPerMonth = DayRows * 7
	// MaxVisibleMonths is the maximum number of side-by-side months rendered.
	MaxVisibleMonths = 2
	// MaxDaySlots is the maximum total day slots across visible months.
	MaxDaySlots = MaxVisibleMonths * SlotsPerMonth
	// MaxUnitCells is the maximum number of cells in a month/quarter/year grid.
	MaxUnitCells = 12
	// TwoMonthMinWidth is the minimum viewport width in DIPs for two-month mode.
	TwoMonthMinWidth float32 = 700
)

// VisibleMonths resolves whether one or two months are displayed side by side.
func VisibleMonths(requested int, width float32, mode Mode, zoom bool) int {
	if requested == 2 && width >= TwoMonthMinWidth && mode < ModeMonth && !zoom {
		return 2
	}
	return 1
}

// IsDayGrid reports whether mode and zoom display a day-cell calendar grid.
func IsDayGrid(mode Mode, zoom bool) bool {
	return mode < ModeMonth && !zoom
}

// DayGrid stores fixed-size day grid buffers populated without heap allocation.
type DayGrid struct {
	Months  int
	Days    [MaxDaySlots]time.Time
	Hidden  [MaxDaySlots]bool
	Allowed [MaxDaySlots]bool
}

// BuildDayGrid fills out with civil days, visibility masks, and per-slot
// allow flags for months starting at month.
func BuildDayGrid(month time.Time, months int, mode Mode, val Value, cons Constraints, first time.Weekday, out *DayGrid) {
	if out == nil {
		return
	}
	*out = DayGrid{}
	if months <= 0 {
		return
	}
	if months > MaxVisibleMonths {
		months = MaxVisibleMonths
	}
	out.Months = months
	activeRangeStart := mode == ModeRange && HasActiveRangeStart(val, cons)
	rangeScan := activeRangeStart && cons.DisabledDate != nil
	var lastWeekStart, lastWeekEnd int
	var hasLastWeek, lastWeekAllowed bool
	for m := range months {
		curMonth := ShiftMonth(month, m)
		curYear, curMon := curMonth.Year(), curMonth.Month()
		loc := curMonth.Location()
		startOffset := 1 - WeekOffset(curMonth, first)
		for row := range DayRows {
			for col := range 7 {
				slot := m*SlotsPerMonth + row*7 + col
				day, exists := civilDateExact(curYear, curMon, startOffset+row*7+col, loc)
				if !exists {
					out.Hidden[slot] = true
					continue
				}
				out.Days[slot] = day
				if months == 2 && day.Month() != curMon {
					out.Hidden[slot] = true
					continue
				}
				if rangeScan {
					continue
				}
				if mode == ModeRange && !activeRangeStart {
					out.Allowed[slot] = cons.Allows(day)
					continue
				}
				if mode == ModeWeek {
					dn := DateNumber(day)
					if hasLastWeek && dn >= lastWeekStart && dn <= lastWeekEnd {
						out.Allowed[slot] = lastWeekAllowed
						continue
					}
					unit := DateUnit(day, ModeWeek, first)
					ws, we := DateNumber(unit.Start), DateNumber(unit.End)
					if dn >= ws && dn <= we {
						lastWeekAllowed = cons.AllowsRange(unit)
						lastWeekStart, lastWeekEnd = ws, we
						hasLastWeek = true
						out.Allowed[slot] = lastWeekAllowed
						continue
					}
				}
				out.Allowed[slot] = AllowsDay(mode, val, cons, first, day)
			}
		}
	}
	if rangeScan {
		FillRangeAllowed(mode, val, cons, first, months, &out.Days, &out.Hidden, &out.Allowed)
	}
}

// SlotAllowed looks up whether day is allowed, reusing cached grid flags when
// day appears in a visible slot and falling back to AllowsDay otherwise.
func (g *DayGrid) SlotAllowed(day time.Time, mode Mode, val Value, cons Constraints, first time.Weekday) bool {
	if g == nil {
		return AllowsDay(mode, val, cons, first, day)
	}
	total := min(max(0, g.Months)*SlotsPerMonth, MaxDaySlots)
	for slot := range total {
		if !g.Hidden[slot] && SameDate(g.Days[slot], day) {
			return g.Allowed[slot]
		}
	}
	return AllowsDay(mode, val, cons, first, day)
}

// EnsureVisibleCursor checks whether cursor lies within [month, month+months)
// and is allowed, scanning forward across the visible span if needed.
func (g *DayGrid) EnsureVisibleCursor(cursor, month time.Time, mode Mode, val Value, cons Constraints, first time.Weekday) (next time.Time, moved bool) {
	months := g.Months
	if months <= 0 {
		return cursor, false
	}
	end := ShiftMonth(month, months)
	monthSerial := CivilSerial(month)
	endSerial := CivilSerial(end)
	visible := func(d time.Time) bool {
		if d.IsZero() {
			return false
		}
		s := CivilSerial(d)
		return s >= monthSerial && s < endSerial
	}
	if visible(cursor) && g.SlotAllowed(cursor, mode, val, cons, first) {
		return cursor, false
	}
	span := DateDays(month, end) - 1
	if span <= 0 {
		return cursor, false
	}
	d := cursor
	if !visible(d) {
		d = month
	}
	for range span {
		if g.SlotAllowed(d, mode, val, cons, first) {
			return Civil(d), true
		}
		nextDay, ok := stepExistingCivilDate(d.Year(), d.Month(), d.Day()+1, 1, d.Location())
		if !ok || CivilSerial(nextDay) <= CivilSerial(d) {
			break
		}
		d = nextDay
		if !visible(d) {
			d = month
		}
	}
	return cursor, false
}

// KeyPreviewCandidate resolves the keyboard-driven range preview end day from
// cursor, reusing cached grid flags when cursor is visible.
func (g *DayGrid) KeyPreviewCandidate(cursor time.Time, mode Mode, val Value, cons Constraints, first time.Weekday) time.Time {
	total := min(max(0, g.Months)*SlotsPerMonth, MaxDaySlots)
	for slot := range total {
		if !g.Hidden[slot] && SameDate(g.Days[slot], cursor) {
			if g.Allowed[slot] {
				return g.Days[slot]
			}
			return time.Time{}
		}
	}
	if AllowsDay(mode, val, cons, first, cursor) {
		return cursor
	}
	return time.Time{}
}

// UnitGrid stores fixed-size month/quarter/year grid buffers without allocation.
type UnitGrid struct {
	Count    int
	Columns  int
	Dates    [MaxUnitCells]time.Time
	Enabled  [MaxUnitCells]bool
	Selected [MaxUnitCells]bool
	Current  [MaxUnitCells]bool
}

func unitGridSpec(mode Mode, zoom bool) (count, columns int, unit Mode) {
	count, columns = 12, 3
	if mode == ModeQuarter {
		count, columns = 4, 2
	}
	unit = mode
	if zoom {
		unit = ModeMonth
	}
	return count, columns, unit
}

// BuildUnitGrid populates out for a month, quarter, or year unit grid.
func BuildUnitGrid(month, today time.Time, mode Mode, zoom bool, val Value, cons Constraints, first time.Weekday, out *UnitGrid) {
	if out == nil {
		return
	}
	*out = UnitGrid{}
	count, columns, unit := unitGridSpec(mode, zoom)
	out.Count = count
	out.Columns = columns
	valNum := DateNumber(val.Start)
	todayNum := DateNumber(today)
	for n := range count {
		d := UnitDate(month, n, mode)
		r := DateUnit(d, unit, first)
		startNum, endNum := DateNumber(r.Start), DateNumber(r.End)
		out.Dates[n] = d
		out.Enabled[n] = zoom || cons.AllowsRange(r)
		out.Selected[n] = !val.Start.IsZero() && valNum >= startNum && valNum <= endNum
		out.Current[n] = !today.IsZero() && todayNum >= startNum && todayNum <= endNum
	}
}

// ClampUnitCursor finds the nearest enabled unit without wrapping. Equidistant
// cells favor the later unit. An empty page returns (-1, false).
func ClampUnitCursor(cursor, count int, enabled *[MaxUnitCells]bool) (next int, shifted bool) {
	if count <= 0 || enabled == nil {
		return -1, false
	}
	count = min(count, MaxUnitCells)
	at := min(max(cursor, 0), count-1)
	for distance := 0; distance < count; distance++ {
		if i := at + distance; i < count && enabled[i] {
			return i, i != cursor
		}
		if i := at - distance; i >= 0 && enabled[i] {
			return i, i != cursor
		}
	}
	return -1, false
}

// StepUnitCursor moves from index from by delta modulo count, skipping disabled
// cells up to count attempts.
func StepUnitCursor(from, delta, count int, enabled *[MaxUnitCells]bool) (next int, ok bool) {
	if count <= 0 || enabled == nil {
		return from, false
	}
	if count > MaxUnitCells {
		count = MaxUnitCells
	}
	for tries := 1; tries <= count; tries++ {
		at := ((from+delta*tries)%count + count) % count
		if enabled[at] {
			return at, true
		}
	}
	return from, false
}

// CellRole classifies how a calendar day cell participates in selection or
// hover/keyboard range preview.
type CellRole uint8

const (
	// CellNormal is an unselected day cell.
	CellNormal CellRole = iota
	// CellSelectedSingle is a standalone selected day cell.
	CellSelectedSingle
	// CellRangeStart is the first day of a multi-day range.
	CellRangeStart
	// CellRangeEnd is the last day of a multi-day range.
	CellRangeEnd
	// CellRangeMiddle lies strictly inside a confirmed multi-day range.
	CellRangeMiddle
	// CellPreviewMiddle lies strictly inside a draft preview range.
	CellPreviewMiddle
	// CellPreviewEnd is the hovered or focused draft endpoint of a preview range.
	CellPreviewEnd
)

// AccessSelected reports whether the cell represents a committed selection.
func (r CellRole) AccessSelected() bool {
	return r == CellSelectedSingle || r == CellRangeStart || r == CellRangeEnd || r == CellRangeMiddle
}

// PreviewState holds confirmed-span and draft-preview metadata for rendering.
type PreviewState struct {
	Range         DateRange
	End           time.Time
	ConfirmedSpan bool
	PreviewSpan   bool
}

// IsPickingRangeEnd reports whether the calendar is actively choosing the
// second endpoint of a date range.
func IsPickingRangeEnd(dayGrid bool, mode Mode, disabled, readOnly bool, val Value) bool {
	return dayGrid && mode == ModeRange && !disabled && !readOnly && !val.Start.IsZero() && val.End.IsZero()
}

// ResolvePreview computes confirmed and preview range flags for val and an
// optional candidate end day.
func ResolvePreview(val Value, candidate time.Time) PreviewState {
	st := PreviewState{
		ConfirmedSpan: !val.Start.IsZero() && !val.End.IsZero() && DateNumber(val.Start) < DateNumber(val.End),
	}
	if !candidate.IsZero() && !val.Start.IsZero() && !SameDate(candidate, val.Start) {
		st.End = candidate
		st.Range = OrderedRange(val.Start, candidate)
		st.PreviewSpan = !st.Range.End.IsZero() && DateNumber(st.Range.Start) < DateNumber(st.Range.End)
	}
	return st
}

// ResolveCellRole determines the visual role of day within confirmed and
// preview range spans. previewStart is true when CellPreviewEnd sits on the
// earlier endpoint of previewRange.
func ResolveCellRole(v Value, day time.Time, selected bool, preview PreviewState) (role CellRole, previewStart bool) {
	if preview.ConfirmedSpan {
		switch {
		case SameDate(day, v.Start):
			return CellRangeStart, false
		case SameDate(day, v.End):
			return CellRangeEnd, false
		case DateNumber(day) > DateNumber(v.Start) && DateNumber(day) < DateNumber(v.End):
			return CellRangeMiddle, false
		}
	}
	if preview.PreviewSpan {
		switch {
		case SameDate(day, v.Start):
			if SameDate(day, preview.Range.Start) {
				return CellRangeStart, false
			}
			return CellRangeEnd, false
		case SameDate(day, preview.End):
			return CellPreviewEnd, SameDate(day, preview.Range.Start)
		case DateNumber(day) > DateNumber(preview.Range.Start) && DateNumber(day) < DateNumber(preview.Range.End):
			return CellPreviewMiddle, false
		}
	}
	if selected {
		return CellSelectedSingle, false
	}
	return CellNormal, false
}

// CellRadii computes corner radii [topLeft, topRight, bottomRight, bottomLeft]
// for a day cell given its role, grid column (0..6), and RTL direction.
func CellRadii(base float32, role CellRole, previewStart bool, col int, rtl bool) [4]float32 {
	roundAll := [4]float32{base, base, base, base}
	roundLeft := [4]float32{base, 0, 0, base}
	roundRight := [4]float32{0, base, base, 0}
	if rtl {
		roundLeft, roundRight = roundRight, roundLeft
	}
	switch role {
	case CellRangeStart:
		if col == 6 {
			return roundAll
		}
		return roundLeft
	case CellRangeEnd:
		if col == 0 {
			return roundAll
		}
		return roundRight
	case CellPreviewEnd:
		if previewStart {
			if col == 6 {
				return roundAll
			}
			return roundLeft
		}
		if col == 0 {
			return roundAll
		}
		return roundRight
	case CellRangeMiddle, CellPreviewMiddle:
		return [4]float32{0, 0, 0, 0}
	default:
		return roundAll
	}
}
