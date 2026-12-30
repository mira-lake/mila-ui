package calendarcore

import (
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// MaxNavSearchDays bounds directional disabled-day skipping during keyboard
// navigation and focus recovery.
const MaxNavSearchDays = 366

// CalendarNav retains engine-independent navigation, focus, and pointer-anchor
// state for one calendar view.
type CalendarNav struct {
	UnitCursor        int
	UnitFocus         bool
	Month, Cursor     time.Time
	ObservedDay       int
	ObservedLocation  *time.Location
	Mode              Mode
	Zoom              bool
	zoomColumn        int
	zoomMonth         time.Time
	windowMonths      int
	Focus             bool
	KeyNav            bool
	PointerAnchorOK   bool
	PointerAnchorX    float32
	PointerAnchorY    float32
	PointerAnchorIn   bool
	PointerRootBounds Rect
}

// EnterKeyNav activates keyboard navigation mode and clears the pointer anchor.
func (n *CalendarNav) EnterKeyNav() {
	n.KeyNav = true
	n.PointerAnchorOK = false
}

// ClearTransient resets keyboard-navigation and pointer-anchor transient state.
func (n *CalendarNav) ClearTransient() {
	n.KeyNav = false
	n.PointerAnchorOK = false
}

// SetCursor updates the active day cursor.
func (n *CalendarNav) SetCursor(day time.Time) {
	n.Cursor = day
}

// ApplyVisibleCursor adopts a visibility-clamped cursor and preserves day
// focus when a day cell was already focused.
func (n *CalendarNav) ApplyVisibleCursor(next time.Time, moved bool, hasFocusedDay func() bool) {
	if !moved {
		return
	}
	n.Cursor = next
	if !n.Focus && hasFocusedDay != nil && hasFocusedDay() {
		n.Focus = true
	}
}

// ConsumeDayFocus consumes a pending day-grid focus request.
func (n *CalendarNav) ConsumeDayFocus() bool {
	if !n.Focus {
		return false
	}
	n.Focus = false
	return true
}

// EnterUnitView transfers any pending day-grid focus request to the unit grid.
func (n *CalendarNav) EnterUnitView() {
	if n.Focus {
		n.UnitFocus = true
		n.Focus = false
	}
}

// ApplyClampedUnitCursor clamps UnitCursor onto an enabled unit cell and arms
// UnitFocus if the stop shifted while a unit cell held focus.
func (n *CalendarNav) ApplyClampedUnitCursor(count int, enabled *[MaxUnitCells]bool, hasFocusedUnit func() bool) {
	next, shifted := ClampUnitCursor(n.UnitCursor, count, enabled)
	// Preserve the preferred column and row while paging through empty grids.
	if next >= 0 {
		n.UnitCursor = next
	}
	if (shifted || next < 0) && !n.UnitFocus && hasFocusedUnit != nil && hasFocusedUnit() {
		n.UnitFocus = true
	}
}

// FocusUnit moves the unit-grid cursor to index, schedules focus, and enters
// keyboard navigation mode.
func (n *CalendarNav) FocusUnit(index int) {
	n.UnitCursor = index
	n.UnitFocus = true
	n.EnterKeyNav()
}

// SelectUnit updates the roving unit cursor after pointer or click activation.
func (n *CalendarNav) SelectUnit(index int) {
	n.UnitCursor = index
}

// ConsumeUnitFocus consumes a pending unit-grid focus request matching index.
func (n *CalendarNav) ConsumeUnitFocus(index int) bool {
	if !n.UnitFocus || index != n.UnitCursor {
		return false
	}
	n.UnitFocus = false
	return true
}

// Sync aligns the browsed month, cursor, and location with caller value v,
// fallback seed day, active mode, and visible month count while preserving
// browsed dates across location-only changes and keeping multi-month windows
// stable when the new day already falls inside the visible span.
func (n *CalendarNav) Sync(v Value, seed time.Time, mode Mode, months int, heading time.Time) {
	// A focused heading chooses the surviving month, preserving a cursor
	// already in that month. Apply this only once per contraction.
	if months == 1 && n.windowMonths > 1 && !n.Zoom {
		if !heading.IsZero() && !SameDate(MonthStart(n.Cursor), heading) {
			n.Cursor = heading
		}
		if SameDate(MonthStart(n.Cursor), ShiftMonth(n.Month, 1)) {
			n.Month = MonthStart(n.Cursor)
		}
	}
	n.windowMonths = max(1, months)

	day := DateNumber(v.Start)
	d := v.Start
	if d.IsZero() {
		d = seed
	}
	loc := d.Location()
	if n.ObservedLocation == nil || n.ObservedDay != day || n.Mode != mode {
		sameModeVisible := n.ObservedLocation != nil &&
			n.Mode == mode &&
			!n.Zoom &&
			n.inWindow(d)
		if n.Mode != mode {
			n.ClearTransient()
		}
		n.ObservedDay = day
		n.Cursor = Civil(d)
		if !sameModeVisible {
			n.Month = MonthStart(d)
		} else if loc != n.ObservedLocation {
			n.Month = CivilIn(n.Month, loc)
		}
		n.Mode = mode
		n.Zoom = false
		n.UnitCursor = UnitIndex(d, mode)
	} else if loc != n.ObservedLocation {
		n.Month = CivilIn(n.Month, loc)
		n.Cursor = CivilIn(n.Cursor, loc)
		if n.Zoom {
			n.zoomMonth = CivilIn(n.zoomMonth, loc)
		}
	}
	n.ObservedLocation = loc
}

// ResetForDraft initializes navigation for a freshly opened date picker draft.
func (n *CalendarNav) ResetForDraft(v Value, today time.Time, mode Mode) {
	n.ObservedLocation = nil
	n.ClearTransient()
	n.Sync(v, today, mode, 1, time.Time{})
	n.UnitFocus = false
	n.Focus = true
}

// DismissDraft clears focus and transient state when a date picker closes.
func (n *CalendarNav) DismissDraft() {
	n.UnitFocus = false
	n.Focus = false
	n.ClearTransient()
}

func (n *CalendarNav) inWindow(d time.Time) bool {
	return n.windowMonths > 1 && !n.Month.IsZero() &&
		DateNumber(d) >= DateNumber(n.Month) &&
		DateNumber(d) < DateNumber(ShiftMonth(n.Month, n.windowMonths))
}

func (n *CalendarNav) recoverDay(d time.Time) {
	n.Cursor = d
	if !n.inWindow(d) {
		n.Month = MonthStart(d)
	}
}

// RecoverFocusCursor moves Cursor (and Month) to the nearest allowed day
// within MaxNavSearchDays when Focus is pending on a disallowed day, scanning
// forward by default and backward when clamped at cons.Max.
func (n *CalendarNav) RecoverFocusCursor(mode Mode, val Value, cons Constraints, first time.Weekday) bool {
	if !n.Focus || AllowsDay(mode, val, cons, first, n.Cursor) {
		return false
	}
	var startSerial, maxDelta int64
	hasRangeUpper := false
	if mode == ModeRange && HasActiveRangeStart(val, cons) {
		start := Civil(val.Start)
		if cons.MaxDays > 0 || cons.DisabledDate != nil {
			maxSpan := MaxPredicateRangeDays
			if cons.MaxDays > 0 && (cons.DisabledDate == nil || cons.MaxDays < maxSpan) {
				maxSpan = cons.MaxDays
			}
			startSerial = CivilSerial(start)
			maxDelta = int64(maxSpan - 1)
			hasRangeUpper = true
		}
	}
	d := n.Cursor
	loc := d.Location()
	dir := 1
	if !cons.Min.IsZero() && DateNumber(d) < DateNumber(cons.Min) {
		d, _ = stepExistingCivilDate(cons.Min.Year(), cons.Min.Month(), cons.Min.Day(), 1, loc)
	}
	if !cons.Max.IsZero() && DateNumber(d) >= DateNumber(cons.Max) {
		d, _ = stepExistingCivilDate(cons.Max.Year(), cons.Max.Month(), cons.Max.Day(), -1, loc)
		dir = -1
	}
	if target, found, handled := FindRangeStep(mode, val, cons, d, dir, MaxNavSearchDays); handled {
		if found {
			n.recoverDay(target)
			return true
		}
		return false
	}
	for range MaxNavSearchDays {
		if dir < 0 && !cons.Min.IsZero() && DateNumber(d) < DateNumber(cons.Min) {
			break
		}
		if dir > 0 && !cons.Max.IsZero() && DateNumber(d) > DateNumber(cons.Max) {
			break
		}
		if hasRangeUpper {
			ds := CivilSerial(d)
			if dir > 0 && ds > startSerial && ds-startSerial > maxDelta {
				break
			}
			if dir < 0 && ds < startSerial && startSerial-ds > maxDelta {
				break
			}
		}
		if AllowsDay(mode, val, cons, first, d) {
			n.recoverDay(d)
			return true
		}
		next, ok := stepExistingCivilDate(d.Year(), d.Month(), d.Day()+dir, dir, loc)
		if !ok || DateNumber(next) == DateNumber(d) {
			break
		}
		d = next
	}
	return false
}

// TrackPointer updates or exits keyboard navigation mode when the pointer moves
// noticeably or enters the root bounds at the origin.
func (n *CalendarNav) TrackPointer(wx, wy float32, over bool, rootBounds Rect) {
	if !n.KeyNav {
		return
	}
	if !n.PointerAnchorOK {
		n.PointerAnchorX, n.PointerAnchorY = wx, wy
		n.PointerAnchorIn = over
		n.PointerRootBounds = rootBounds
		n.PointerAnchorOK = true
		return
	}
	moved := kernelbase.PointerMoved(wx, wy, n.PointerAnchorX, n.PointerAnchorY, 0.25)
	enteredAtOrigin := !n.PointerAnchorIn && over && wx == 0 && wy == 0 && rootBounds == n.PointerRootBounds
	if moved || enteredAtOrigin {
		n.ClearTransient()
		return
	}
	n.PointerAnchorIn = over
	n.PointerRootBounds = rootBounds
}

// DayNavKey identifies a calendar day-grid keyboard navigation command.
type DayNavKey uint8

const (
	// NavLeft moves one visual column to the left.
	NavLeft DayNavKey = iota
	// NavRight moves one visual column to the right.
	NavRight
	// NavUp moves one week backward.
	NavUp
	// NavDown moves one week forward.
	NavDown
	// NavHome moves to the first day of the current week.
	NavHome
	// NavEnd moves to the last day of the current week.
	NavEnd
	// NavPageUp moves one month backward.
	NavPageUp
	// NavPageDown moves one month forward.
	NavPageDown
	// NavYearUp moves one year backward.
	NavYearUp
	// NavYearDown moves one year forward.
	NavYearDown
)

// DayKeyTarget computes the raw target civil day for a navigation key before
// disabled-day skipping, stepping across omitted civil dates in day's location.
func DayKeyTarget(day time.Time, key DayNavKey, first time.Weekday, rtl bool) time.Time {
	right := 1
	if rtl {
		right = -1
	}
	y, m, dd := day.Date()
	loc := day.Location()
	switch key {
	case NavLeft:
		d, _ := stepExistingCivilDate(y, m, dd-right, -right, loc)
		return d
	case NavRight:
		d, _ := stepExistingCivilDate(y, m, dd+right, right, loc)
		return d
	case NavUp:
		d, _ := stepExistingCivilDate(y, m, dd-7, -1, loc)
		return d
	case NavDown:
		d, _ := stepExistingCivilDate(y, m, dd+7, 1, loc)
		return d
	case NavHome:
		d, _ := stepExistingCivilDate(y, m, dd-WeekOffset(day, first), 1, loc)
		return d
	case NavEnd:
		d, _ := stepExistingCivilDate(y, m, dd+6-WeekOffset(day, first), -1, loc)
		return d
	case NavPageUp:
		return shiftMonthExisting(day, -1)
	case NavPageDown:
		return shiftMonthExisting(day, 1)
	case NavYearUp:
		return shiftMonthExisting(day, -12)
	case NavYearDown:
		return shiftMonthExisting(day, 12)
	default:
		return day
	}
}

func shiftMonthExisting(day time.Time, months int) time.Time {
	targetMon := day.Month() + time.Month(months)
	clamped := min(day.Day(), DaysInMonth(day.Year(), targetMon))
	if d, ok := civilDateExact(day.Year(), targetMon, clamped, day.Location()); ok {
		return d
	}
	if d, ok := stepExistingCivilDate(day.Year(), targetMon, clamped-1, -1, day.Location()); ok {
		return d
	}
	d, _ := stepExistingCivilDate(day.Year(), targetMon, clamped+1, 1, day.Location())
	return d
}

// MoveDay resolves the nearest allowed day from target in the direction of
// travel from origin (bounded to MaxNavSearchDays). It returns ok=false when
// no allowed day exists in that window.
func MoveDay(origin, target time.Time, mode Mode, val Value, cons Constraints, first time.Weekday) (time.Time, bool) {
	direction := 1
	if DateNumber(target) < DateNumber(origin) {
		direction = -1
	}
	d := target
	if resolved, found, handled := FindRangeStep(mode, val, cons, d, direction, MaxNavSearchDays); handled {
		if !found {
			return time.Time{}, false
		}
		return Civil(resolved), true
	}
	var startSerial, maxDelta int64
	hasRangeUpper := false
	if mode == ModeRange && HasActiveRangeStart(val, cons) {
		start := Civil(val.Start)
		if cons.MaxDays > 0 || cons.DisabledDate != nil {
			maxSpan := MaxPredicateRangeDays
			if cons.MaxDays > 0 && (cons.DisabledDate == nil || cons.MaxDays < maxSpan) {
				maxSpan = cons.MaxDays
			}
			startSerial = CivilSerial(start)
			maxDelta = int64(maxSpan - 1)
			hasRangeUpper = true
		}
	}
	hasMin := !cons.Min.IsZero()
	minNum := DateNumber(cons.Min)
	hasMax := !cons.Max.IsZero()
	maxNum := DateNumber(cons.Max)
	loc := d.Location()
	for range MaxNavSearchDays {
		if !d.IsZero() {
			dn := DateNumber(d)
			if direction < 0 && hasMin && dn < minNum {
				return time.Time{}, false
			}
			if direction > 0 && hasMax && dn > maxNum {
				return time.Time{}, false
			}
		}
		if hasRangeUpper {
			ds := CivilSerial(d)
			if direction > 0 && ds > startSerial && ds-startSerial > maxDelta {
				return time.Time{}, false
			}
			if direction < 0 && ds < startSerial && startSerial-ds > maxDelta {
				return time.Time{}, false
			}
		}
		if AllowsDay(mode, val, cons, first, d) {
			return Civil(d), true
		}
		next, ok := stepExistingCivilDate(d.Year(), d.Month(), d.Day()+direction, direction, loc)
		if !ok || DateNumber(next) == DateNumber(d) {
			return time.Time{}, false
		}
		d = next
	}
	return time.Time{}, false
}

// StepDayKey applies a day-grid keyboard command from day to n, skipping
// disabled days inward at week edges and in the direction of travel otherwise.
// A grid provides cached availability and keeps multi-month windows
// stable while the destination remains visible.
func (n *CalendarNav) StepDayKey(day time.Time, key DayNavKey, first time.Weekday, rtl bool, mode Mode, val Value, cons Constraints, grid *DayGrid) bool {
	var next time.Time
	var ok bool
	if key == NavHome || key == NavEnd {
		start, step := day.Day()-WeekOffset(day, first), 1
		if key == NavEnd {
			start, step = start+6, -1
		}
		for i := range 7 {
			d, exists := civilDateExact(day.Year(), day.Month(), start+i*step, day.Location())
			if exists && grid.SlotAllowed(d, mode, val, cons, first) {
				next, ok = d, true
				break
			}
		}
	} else {
		target := DayKeyTarget(day, key, first, rtl)
		if grid != nil && grid.SlotAllowed(target, mode, val, cons, first) {
			next, ok = target, true
		} else {
			next, ok = MoveDay(day, target, mode, val, cons, first)
		}
	}
	if !ok {
		return false
	}
	n.Cursor = next
	months := 1
	if grid != nil && grid.Months > 1 {
		months = grid.Months
	}
	if months > 1 && !n.Month.IsZero() {
		end := ShiftMonth(n.Month, months)
		nn := DateNumber(next)
		if nn >= DateNumber(n.Month) && nn < DateNumber(end) {
			// Keep the multi-month window stable when next is already visible.
		} else if nn >= DateNumber(end) && nn < DateNumber(ShiftMonth(n.Month, months+1)) {
			n.Month = ShiftMonth(n.Month, 1)
		} else {
			n.Month = MonthStart(next)
		}
	} else {
		n.Month = MonthStart(next)
	}
	n.Focus = true
	n.EnterKeyNav()
	return true
}

// CanStepPage reports whether stepping the visible calendar page by delta
// stays within Min/Max bounds.
func CanStepPage(month time.Time, mode Mode, zoom bool, cons Constraints, months, delta int) bool {
	if delta < 0 && !cons.Min.IsZero() {
		minDate := Civil(cons.Min)
		switch {
		case mode == ModeYear:
			return YearGridStart(month.Year())-1 >= minDate.Year()
		case mode >= ModeMonth || zoom:
			return month.Year()-1 >= minDate.Year()
		default:
			prev := ShiftMonth(month, -1)
			return MonthIndex(prev) >= MonthIndex(minDate)
		}
	}
	if delta > 0 && !cons.Max.IsZero() {
		maxDate := Civil(cons.Max)
		switch {
		case mode == ModeYear:
			return YearGridStart(month.Year())+12 <= maxDate.Year()
		case mode >= ModeMonth || zoom:
			return month.Year()+1 <= maxDate.Year()
		default:
			nextEnd := ShiftMonth(month, months)
			return MonthIndex(nextEnd) <= MonthIndex(maxDate)
		}
	}
	return true
}

// PageMonthDelta converts a page step delta (-1 or +1) into a month offset
// matching the active view granularity.
func PageMonthDelta(mode Mode, zoom bool, delta int) int {
	if mode == ModeYear {
		return delta * 144
	}
	if mode >= ModeMonth || zoom {
		return delta * 12
	}
	return delta
}

// UnitColumn returns the visible unit grid column, or -1 for days only.
// Remember the original column across a temporary window contraction.
func (n *CalendarNav) UnitColumn() int {
	if n.Zoom {
		return min(n.zoomColumn, max(0, n.windowMonths-1))
	}
	if n.Mode >= ModeMonth {
		return 0
	}
	return -1
}

// PageMonth is the header paging anchor. Year browsing leaves the visible
// day window anchored at Month until a month is chosen.
func (n *CalendarNav) PageMonth() time.Time {
	if n.Zoom {
		return n.zoomMonth
	}
	return n.Month
}

func (n *CalendarNav) shiftPage(months int) {
	if n.Zoom {
		n.zoomMonth = ShiftMonth(n.zoomMonth, months)
	} else {
		n.Month = ShiftMonth(n.Month, months)
	}
}

// StepPage advances Month and Cursor by one header page step when permitted.
func (n *CalendarNav) StepPage(mode Mode, cons Constraints, months, delta int) bool {
	if !CanStepPage(n.PageMonth(), mode, n.Zoom, cons, months, delta) {
		return false
	}
	shift := PageMonthDelta(mode, n.Zoom, delta)
	if !n.PairedZoom() {
		n.Cursor = ShiftMonth(n.Cursor, shift)
	}
	n.shiftPage(shift)
	return true
}

// StepUnitPage advances Month by a year (or 12 years in ModeYear) from a unit
// grid keyboard shortcut when permitted.
func (n *CalendarNav) StepUnitPage(mode Mode, cons Constraints, delta int) bool {
	if !CanStepPage(n.PageMonth(), mode, n.Zoom, cons, 1, delta) {
		return false
	}
	years := delta
	if mode == ModeYear {
		years *= 12
	}
	n.shiftPage(12 * years)
	n.UnitFocus = true
	n.EnterKeyNav()
	return true
}

func (n *CalendarNav) leaveZoom(month time.Time, cons Constraints) {
	first := ShiftMonth(month, -n.UnitColumn())
	if !cons.Max.IsZero() {
		lastStart := ShiftMonth(MonthStart(CivilIn(cons.Max, month.Location())), 1-max(1, n.windowMonths))
		if DateNumber(first) > DateNumber(lastStart) {
			first = lastStart
		}
	}
	if !cons.Min.IsZero() {
		earliest := MonthStart(CivilIn(cons.Min, month.Location()))
		if DateNumber(first) < DateNumber(earliest) {
			first = earliest
		}
	}
	n.Month = first
	n.CancelZoom()
}

// ToggleZoom toggles month-zoom view anchored at month.
func (n *CalendarNav) ToggleZoom(month time.Time, column int, cons Constraints) {
	if n.Zoom && column == n.UnitColumn() {
		if n.windowMonths > 1 {
			n.CancelZoom()
		} else {
			n.leaveZoom(n.zoomMonth, cons)
		}
		return
	}
	n.zoomColumn = column
	n.Zoom = true

	n.zoomMonth = month
	if n.windowMonths <= 1 && !SameDate(MonthStart(n.Cursor), month) {
		n.Cursor = month
	}
	n.UnitCursor = int(month.Month()) - 1
	n.UnitFocus = true
}

// PairedZoom reports whether one column still shows days during zoom.
func (n *CalendarNav) PairedZoom() bool { return n.Zoom && n.windowMonths == 2 }

// CancelZoom restores the day window without applying a browsed year.
func (n *CalendarNav) CancelZoom() {
	n.Zoom = false
	n.UnitFocus = false
}

// SelectZoomMonth exits zoom mode onto month day d and schedules day focus.
func (n *CalendarNav) SelectZoomMonth(unitIdx int, d time.Time, cons Constraints) {
	n.UnitCursor = unitIdx
	n.leaveZoom(d, cons)
	n.Cursor = d
	n.Focus = true
}

// CurrentActionSpec computes the message key suffix, navigation-only flag, and
// disabled state for the header's current-day/unit action.
func CurrentActionSpec(mode Mode, zoom bool, month, today time.Time, months int, cons Constraints, first time.Weekday, disabled, readOnly bool) (key string, navigate, actionDisabled bool) {
	key = "Today"
	switch mode {
	case ModeWeek:
		key = "ThisWeek"
	case ModeMonth:
		key = "ThisMonth"
	case ModeQuarter:
		key = "ThisQuarter"
	case ModeYear:
		key = "ThisYear"
	case ModeMultiple, ModeRange:
		key = "BackToToday"
	}
	navigate = mode == ModeMultiple || mode == ModeRange
	actionDisabled = disabled
	if navigate {
		actionDisabled = actionDisabled || !zoom && DateNumber(today) >= DateNumber(month) && DateNumber(today) < DateNumber(ShiftMonth(month, months))
	} else {
		actionDisabled = actionDisabled || readOnly || !cons.AllowsRange(DateUnit(today, mode, first))
	}
	return key, navigate, actionDisabled
}

// JumpToToday moves navigation state to today and resets zoom mode.
func (n *CalendarNav) JumpToToday(today time.Time, mode Mode, val Value, cons Constraints, first time.Weekday) {
	n.Cursor = today
	n.Month = MonthStart(today)
	n.Zoom = false
	n.Focus = AllowsDay(mode, val, cons, first, today)
	n.UnitCursor = UnitIndex(today, mode)
}
