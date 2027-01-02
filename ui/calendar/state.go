package calendar

import (
	"slices"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

// CalendarMode identifies the unit or collection selected in a calendar.
type CalendarMode uint8

const (
	// Day selects a single civil day.
	Day CalendarMode = iota
	// Multiple selects a sorted set of civil days.
	Multiple
	// Range selects an inclusive start and end civil day pair.
	Range
	// Week selects a full locale-aligned week.
	Week
	// Month selects a calendar month unit.
	Month
	// Quarter selects a calendar quarter unit.
	Quarter
	// Year selects a calendar year unit.
	Year
)

// DateRange contains inclusive civil days. Zero endpoints mean absent values.
// These are dates, not instants or an automatically generated query interval.
type DateRange struct {
	// Start is the inclusive first civil day, or zero when absent.
	Start time.Time
	// End is the inclusive last civil day, or zero when absent or still pending.
	End time.Time
}

// CalendarValue holds one date, a range, or multiple dates according to Mode.
// A range may have only Start while its second endpoint is being chosen.
type CalendarValue struct {
	DateRange
	// Days holds the sorted set of selected civil days when Mode is Multiple.
	Days []time.Time
}

func calendarValueEqual(a, b CalendarValue) bool {
	return a.Start == b.Start && a.End == b.End && slices.Equal(a.Days, b.Days)
}

func cloneCalendarValue(v CalendarValue) CalendarValue {
	if len(v.Days) > 0 {
		v.Days = slices.Clone(v.Days)
	} else {
		v.Days = nil
	}
	return v
}

// DateConstraints blocks days outside inclusive bounds or matching DisabledDate.
// MaxDays limits inclusive range length; zero means unlimited. A range cannot
// cross blocked days. Callbacks must be pure and inexpensive.
type DateConstraints struct {
	// Min is the earliest selectable civil day (inclusive); zero leaves the lower bound open.
	Min time.Time
	// Max is the latest selectable civil day (inclusive); zero leaves the upper bound open.
	Max time.Time
	// DisabledDate reports whether an individual civil day is blocked from selection.
	DisabledDate func(time.Time) bool
	// MaxDays caps the inclusive length of a selected range; zero means unlimited.
	MaxDays int
}

// State retains only local navigation and focus for one calendar/window.
// The zero value is ready. Give each instance its own state. Changing
// appearance does not clear the selection, which remains caller-owned.
// With no Start, Today or the window clock supplies the navigation location.
// A location change preserves browsed civil dates that exist in the new location.
type State struct {
	nav              calendarcore.CalendarNav
	escape           mount.EscapePress
	restorePageFocus bool
	labels           calendarLabels
	gridRev          *ui.Signal[uint64]
	navRev           *ui.Signal[uint64]
	zoomSig          *ui.Signal[bool]
}

func (st *State) ensureSignals() {
	if st.gridRev == nil {
		st.gridRev = ui.NewSignal(uint64(0)).OwnedWrite()
		st.navRev = ui.NewSignal(uint64(0)).OwnedWrite()
		st.zoomSig = ui.NewSignal(st.nav.Zoom).OwnedWrite()
	}
}

func (st *State) escapeZoom(k ui.KeyEvent) bool {
	if st.escape.Handle(k) {
		return true
	}
	if k.Key != ui.KeyEscape || k.Mods != 0 || !st.nav.PairedZoom() {
		return false
	}
	if !k.Repeat {
		st.escape.Take()
		st.nav.CancelZoom()
		st.nav.EnterKeyNav()
		st.restorePageFocus = true
		st.bump()
	}
	return true
}

func (st *State) syncZoom() {
	if st == nil {
		return
	}
	st.ensureSignals()
	if st.zoomSig.Peek() != st.nav.Zoom {
		st.zoomSig.Set(st.nav.Zoom)
	}
}

func (st *State) zoom() bool {
	if st == nil {
		return false
	}
	st.ensureSignals()
	return st.zoomSig.Get()
}

func (st *State) bump() {
	if st == nil {
		return
	}
	st.ensureSignals()
	st.syncZoom()
	st.gridRev.Set(st.gridRev.Peek() + 1)
	st.navRev.Set(st.navRev.Peek() + 1)
}

func (st *State) bumpNav() {
	if st == nil {
		return
	}
	st.ensureSignals()
	st.navRev.Set(st.navRev.Peek() + 1)
}

func (st *State) gridVersion() uint64 {
	if st == nil {
		return 0
	}
	st.ensureSignals()
	return st.gridRev.Get()
}

func (st *State) navVersion() uint64 {
	if st == nil {
		return 0
	}
	st.ensureSignals()
	return st.navRev.Get()
}

// DateFieldState retains a popup's open state and candidate separately from the
// caller's value. The zero value is ready. Dismissal or an unavailable trigger
// discards the candidate. Reopening starts from the current caller value. Do
// not share across objects or windows.
type DateFieldState struct {
	presented      bool
	draft          CalendarValue
	draftAnchor    time.Time
	calendar       State
	openSig        *ui.Signal[bool]
	closeEpoch     uint64
	closeWriteSeq  uint64
	draftSig       *ui.Signal[CalendarValue]
	draftAnchorSig *ui.Signal[time.Time]
	owner          any
}

func (st *DateFieldState) ensureSignals() {
	if st.openSig == nil {
		st.openSig = ui.NewSignalFunc(false, func(prev, next bool) bool {
			if !next {
				st.closeWriteSeq++
			}
			if prev == next {
				return true
			}
			if prev && !next {
				st.closeEpoch++
			}
			return false
		}).OwnedWrite()
		st.draftSig = ui.NewSignalFunc(st.draft, calendarValueEqual).OwnedWrite()
		st.draftAnchorSig = ui.NewSignal(st.draftAnchor).OwnedWrite()
	}
}

// Open reports reactively whether the picker popover is open.
func (st *DateFieldState) Open() bool {
	if st == nil {
		return false
	}
	st.ensureSignals()
	return st.openSig.Get()
}

func (st *DateFieldState) openPeek() bool {
	return st != nil && st.openSig != nil && st.openSig.Peek()
}

// OpenSignal returns the reactive signal backing the popover's open state.
// Prefer SetOpen for imperative open and close operations; direct batched
// close-then-reopen writes through OpenSignal also begin a fresh draft session.
func (st *DateFieldState) OpenSignal() *ui.Signal[bool] {
	if st == nil {
		return nil
	}
	st.ensureSignals()
	return st.openSig
}

// SetOpen opens or closes the picker popover. Closing discards any uncommitted
// draft. Opening from a closed state seeds a fresh draft from the caller's
// current value; calling SetOpen(true) while already open is a no-op.
func (st *DateFieldState) SetOpen(open bool) {
	if st == nil {
		return
	}
	if !open {
		st.dismiss()
		return
	}
	st.ensureSignals()
	if st.openSig.Peek() {
		return
	}
	st.openSig.Set(true)
}

func (st *DateFieldState) setDraft(value CalendarValue) {
	st.setDraftWithAnchor(value, value.Start)
}

func (st *DateFieldState) applyPresetRange(r DateRange) {
	if st == nil {
		return
	}
	st.setDraft(CalendarValue{DateRange: r})
	if st.calendar.nav.Zoom {
		st.calendar.nav.CancelZoom()
		st.calendar.bump()
	}
}

func (st *DateFieldState) setDraftWithAnchor(value CalendarValue, anchor time.Time) {
	if st == nil {
		return
	}
	value = cloneCalendarValue(value)
	anchor = calendarcore.Civil(anchor)
	st.draft = value
	st.draftAnchor = anchor
	st.ensureSignals()
	st.draftSig.Set(value)
	st.draftAnchorSig.Set(anchor)
}

func (st *DateFieldState) draftGet() CalendarValue {
	if st == nil {
		return CalendarValue{}
	}
	st.ensureSignals()
	return st.draftSig.Get()
}

func (st *DateFieldState) draftAnchorGet() time.Time {
	if st == nil {
		return time.Time{}
	}
	st.ensureSignals()
	return st.draftAnchorSig.Get()
}

func (st *DateFieldState) beginDraft(value CalendarValue, anchor time.Time, today time.Time, mode CalendarMode) {
	st.presented = true
	st.setDraftWithAnchor(value, anchor)
	st.calendar.nav.ResetForDraft(toCoreValue(value), today, calendarcore.Mode(mode))
	st.calendar.bump()
}

func (st *DateFieldState) dismiss() {
	if st == nil {
		return
	}
	if st.openSig != nil {
		st.openSig.Set(false)
	}
	if st.presented {
		st.presented = false
		st.setDraftWithAnchor(CalendarValue{}, time.Time{})
		st.calendar.nav.DismissDraft()
		st.calendar.bump()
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
	*l = calendarLabels{
		locale: locale,
		week:   i18n.Weekdays(locale, i18n.Short, true),
		months: i18n.Months(locale, i18n.Short, true),
	}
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
