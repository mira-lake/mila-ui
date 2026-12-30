package calendar

import (
	"time"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func buildCalendarGridMemo(
	ctx weak.Pointer[ui.Context],
	state *State,
	valueMemo *ui.Memo[*CalendarValue],
	chosenDaysMemo *ui.Memo[map[int]struct{}],
	o Options,
	fixedFirst *time.Weekday,
	readTodayDay func() time.Time,
	effDis ui.Reader[bool],
	winHidden ui.Reader[bool],
	focusedDaySlot func() int,
	focusedUnitSlot func(int) int,
) *ui.Memo[*calendarGridSnap] {
	coreMode := calendarcore.Mode(o.Mode)
	visibleMonths := ui.NewMemo(func() int {
		c := ctx.Value()
		if c == nil || o.Months != 2 || coreMode >= calendarcore.ModeMonth {
			return 1
		}
		return calendarcore.VisibleMonths(o.Months, c.Size().Get().Width, coreMode)
	})

	var header calendarHeaderSlots
	var snapSeq uint64
	return ui.NewMemoFunc(func() *calendarGridSnap {
		c := ctx.Value()
		if c == nil {
			return &calendarGridSnap{}
		}
		snapSeq++
		_ = state.gridVersion()
		locale := c.Locale()
		today := readTodayDay()
		val := toCoreValue(*valueMemo.Get())
		var chosenDays map[int]struct{}
		if chosenDaysMemo != nil {
			chosenDays = chosenDaysMemo.Get()
		}
		cons := toCoreConstraints(readConstraints(o.Constraints))
		first := calendarFirst(c, fixedFirst)
		disabled := effDis.Get()
		hidden := winHidden.Get()

		months := visibleMonths.Get()

		g := &calendarGridSnap{
			seq:               snapSeq,
			header:            &header,
			state:             state,
			today:             today,
			mode:              o.Mode,
			val:               val,
			cons:              cons,
			first:             first,
			disabled:          disabled,
			hidden:            hidden,
			showToday:         o.ShowToday,
			rangeStartAllowed: coreMode == calendarcore.ModeRange && calendarcore.HasActiveRangeStart(val, cons),
		}

		var heading time.Time
		if months == 1 && header.secondTitle.Valid() {
			switch {
			case ui.Untrack(header.secondTitle.Element().Focused):
				heading = ShiftMonth(state.nav.Month, 1)
			case ui.Untrack(header.title.Element().Focused):
				heading = state.nav.Month
			}
		}
		oldColumn := state.nav.UnitColumn()
		state.nav.Sync(val, today, coreMode, months, heading)
		state.nav.RecoverFocusCursor(coreMode, val, cons, first)
		if state.labels.locale != locale {
			header.titleWidth = [2]float32{}
		}
		state.labels.setLocale(locale)

		g.months = months
		g.unitColumn = state.nav.UnitColumn()
		g.zoom = state.nav.Zoom
		g.pageMonth = state.nav.PageMonth()
		// When the host replaces the value, the focused unit may disappear.
		// Apply page-local focus after recovery so Escape never browses away
		// from an empty page. The normal focus fallback is its heading.
		if state.restorePageFocus {
			state.restorePageFocus = false
			state.nav.Focus = true
		}
		if !disabled && oldColumn >= 0 && oldColumn != g.unitColumn && focusedUnitSlot(oldColumn) >= 0 {
			state.nav.Focus = g.unitColumn < 0
			state.nav.UnitFocus = g.unitColumn >= 0
		}

		if disabled || hidden {
			state.nav.ClearTransient()
		}

		if g.unitColumn < 0 || months == 2 {
			calendarcore.BuildDayGrid(state.nav.Month, months, coreMode, val, cons, first, &g.grid)
			hasFocusedDay := func() bool { return focusedDaySlot() >= 0 }
			if !disabled {
				next, moved := g.grid.EnsureVisibleCursor(state.nav.Cursor, state.nav.Month, coreMode, val, cons, first)
				state.nav.ApplyVisibleCursor(next, moved, hasFocusedDay)
			}
			todayNum := calendarcore.DateNumber(today)
			for m := range months {
				if !g.showsDays(m) {
					continue
				}
				month := ShiftMonth(state.nav.Month, m)
				g.monthMonths[m] = month.Month()
				g.monthTitles[m] = state.labels.monthTitle(m, month)
				base := m * calendarcore.SlotsPerMonth
				for i := range calendarcore.SlotsPerMonth {
					slot := base + i
					if g.grid.Hidden[slot] {
						continue
					}
					day := g.grid.Days[slot]
					dn := calendarcore.DateNumber(day)
					g.dayNumbers[slot], g.dayLabels[slot] = state.labels.dayText(slot, day)
					g.isToday[slot] = dn == todayNum
					if o.Mode == Multiple {
						_, g.selected[slot] = chosenDays[dn]
					} else {
						g.selected[slot] = calendarcore.ChosenDate(val, day, coreMode)
					}
				}
			}
			if !disabled && !g.zoom {
				if fSlot := focusedDaySlot(); fSlot >= 0 {
					mIdx := fSlot / calendarcore.SlotsPerMonth
					matches := fSlot < months*calendarcore.SlotsPerMonth &&
						!g.grid.Hidden[fSlot] &&
						g.grid.Allowed[fSlot] &&
						calendarcore.SameDate(g.grid.Days[fSlot], state.nav.Cursor) &&
						g.grid.Days[fSlot].Month() == g.monthMonths[mIdx]
					if !matches {
						state.nav.Focus = true
					}
				}
			}
		}
		if g.unitColumn >= 0 {
			state.nav.EnterUnitView()
			unitValue, current := val, today
			if state.nav.PairedZoom() {
				// The grid navigates this column, independently of the selection.
				unitValue.Start = calendarcore.ShiftMonth(state.nav.Month, g.unitColumn)
				current = time.Time{}
			}
			calendarcore.BuildUnitGrid(g.pageMonth, current, coreMode, g.zoom, unitValue, cons, first, &g.unitGrid)
			hasFocusedUnit := func() bool { return focusedUnitSlot(g.unitColumn) >= 0 }
			state.nav.ApplyClampedUnitCursor(g.unitGrid.Count, &g.unitGrid.Enabled, hasFocusedUnit)
			if !disabled {
				if fUnit := focusedUnitSlot(g.unitColumn); fUnit >= 0 && fUnit != state.nav.UnitCursor &&
					state.nav.UnitCursor >= 0 && state.nav.UnitCursor < g.unitGrid.Count && g.unitGrid.Enabled[state.nav.UnitCursor] {
					state.nav.UnitFocus = true
				}
			}
		}

		g.navMonth = state.nav.Month
		g.weekNames = state.labels.week
		g.monthNames = state.labels.months
		return g
	}, nil)
}

func buildCalendarNavMemo(
	gridMemo ui.Reader[*calendarGridSnap],
	state *State,
	readOnlyProp prop.Bool,
	rtlReader ui.Reader[bool],
	body ui.Element,
) ui.Reader[calendarViewSnap] {
	return readers.MemoFunc(func() calendarViewSnap {
		g := gridMemo.Get()
		_ = state.navVersion()
		readOnly := prop.ReadBool(readOnlyProp)
		rtl := rtlReader.Get()
		focusWithin := body.Valid() && body.FocusWithin()
		if g != nil && !g.disabled && !g.hidden && state.nav.KeyNav && !state.nav.Focus && !state.nav.UnitFocus && !focusWithin {
			state.nav.ClearTransient()
		}
		return calendarViewSnap{
			grid:       g,
			cursor:     state.nav.Cursor,
			unitCursor: state.nav.UnitCursor,
			readOnly:   readOnly,
			rtl:        rtl,
			keyNav:     state.nav.KeyNav,
		}
	}, calendarViewSnapEqual)
}

func buildCalendarPreviewMemo(
	calMemo ui.Reader[calendarViewSnap],
	hover *ui.Signal[calendarHover],
	focusedDaySlotSig *ui.Signal[int],
) ui.Reader[calendarcore.PreviewState] {
	return readers.MemoFunc(func() calendarcore.PreviewState {
		sn := calMemo.Get()
		g := sn.grid
		if g == nil || g.state == nil || g.mode == Multiple {
			return calendarcore.PreviewState{}
		}
		var candidate time.Time
		if calendarcore.IsPickingRangeEnd(g.months == 2 || g.unitColumn < 0, calendarcore.Mode(g.mode), g.disabled, sn.readOnly, g.val) && g.rangeStartAllowed {
			if sn.keyNav {
				if focusedDaySlotSig.Get() >= 0 {
					candidate = g.grid.KeyPreviewCandidate(sn.cursor, calendarcore.Mode(g.mode), g.val, g.cons, g.first)
				}
			} else {
				h := hover.Get()
				if h.slot >= 0 && g.daySlot(h.slot) && g.grid.Allowed[h.slot] {
					candidate = g.grid.Days[h.slot]
				} else if g.zoom && !h.end.IsZero() && calendarcore.SameDate(h.start, g.val.Start) && calendarcore.SameDate(h.page, g.navMonth) {
					candidate = g.grid.KeyPreviewCandidate(h.end, calendarcore.Mode(g.mode), g.val, g.cons, g.first)
				}
			}
		}
		return calendarcore.ResolvePreview(g.val, candidate)
	}, func(a, b calendarcore.PreviewState) bool { return a == b })
}
