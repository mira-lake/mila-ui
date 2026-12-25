package calendar

import (
	"fmt"
	"slices"
	"strconv"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures an inline shared calendar. Today is an optional
// deterministic local-day seed; when nil or zero, the window clock is used.
// WeekStartsOn nil follows Context.Region. Set accessible labels and disabled
// state directly on the returned Element via .Label(...) and .Disabled(...).
type Options struct {
	// Mode chooses single-day, multiple-day, range, week, month, quarter, or year selection.
	Mode CalendarMode
	// Constraints dynamically blocks days outside inclusive bounds or matching DisabledDate.
	Constraints func() DateConstraints
	// Today optionally supplies a deterministic local-day reference.
	Today func() time.Time
	// WeekStartsOn overrides the first weekday when non-nil; nil follows Context.Region.
	WeekStartsOn *time.Weekday
	// Months chooses 1 or 2 visible months for day grids (2 collapses to 1 below 700 DIP).
	Months int
	// ReadOnly allows navigation and focus without changing the selection.
	ReadOnly prop.Bool
	// ShowToday adds a current-day/unit pick for single selection, or a
	// navigation-only Back to today action for multiple/range selection.
	ShowToday bool
	// OnChange runs after a valid pick writes a detached copy to value.
	OnChange func(CalendarValue)
}

var (
	calendarRootBase = s.Of(
		s.MinWidth(0),
		s.Gap(theme.SpaceControl),
	)
	calendarBodyBase = s.Of(
		s.MinWidth(0),
	)
	calendarMonthsRowBase = s.Of(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceSection),
	)
	calendarMonthColBase = s.Of(
		s.Width(calendarMonthWidth),
		s.MinWidth(0),
		s.Gap(theme.SpaceMicro),
	)
	calendarHeaderColBase = s.Of(
		s.Width(s.Fill),
		s.Gap(theme.SpaceHairline),
	)
	calendarHeaderRowBase = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(theme.SpaceMicro),
	)
	calendarWeekdayBase = s.Of(
		s.Width(calendarDayCellWidth),
		s.MinWidth(0),
		s.Height(theme.ControlHeightCompact),
		s.TextAlign(s.Center),
	)
	calendarWeeksColBase = s.Of(
		s.Width(s.Fill),
		s.Gap(theme.SpaceHairline),
	)
)

func calendarTextFor(c *ui.Context, key string) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "calendar"+key, nil)
}

func calendarToday(c *ui.Context, today time.Time) time.Time {
	if today.IsZero() && c != nil {
		today = c.Now()
	}
	return calendarcore.Civil(today)
}

func calendarFirst(c *ui.Context, first *time.Weekday) time.Weekday {
	return calendarcore.FirstWeekday(first, c.Region().Get().FirstWeekday)
}

const (
	calendarMonthWidth    float32 = 280
	calendarDayCellWidth  float32 = 40
	calendarDayCellHeight float32 = 34
	calendarUnitRowHeight float32 = 48
	datePresetsMaxHeight  float32 = 120
)

func calendarLayoutMetrics() calendarcore.CalendarMetrics {
	return calendarcore.CalendarMetrics{
		MonthWidth:           calendarMonthWidth,
		DayCellHeight:        calendarDayCellHeight,
		UnitRowHeight:        calendarUnitRowHeight,
		ControlHeightSmall:   theme.ControlHeightSmall,
		ControlHeightCompact: theme.ControlHeightCompact,
		ControlHeightMedium:  theme.ControlHeightMedium,
		SpaceHairline:        theme.SpaceHairline,
		SpaceMicro:           theme.SpaceMicro,
		SpaceTight:           theme.SpaceTight,
		SpaceControl:         theme.SpaceControl,
		SpaceGroup:           theme.SpaceGroup,
		SpaceSection:         theme.SpaceSection,
		PresetsMaxHeight:     datePresetsMaxHeight,
	}
}

// Calendar draws one or two months, or a month/quarter/year unit grid. Native
// ButtonBase owns activation, focus, disabled state and accessibility. The
// shared date navigation adds arrows, week Home/End, PageUp/Down and Shift+Page
// for years without changing the selection. Enter/Space selects and writes a
// detached CalendarValue copy to value before invoking OnChange. Construct
// value with ui.NewSignalFunc(CalendarValue{}, nil) because CalendarValue
// contains a Days slice. Passing a nil state or nil value returns an empty
// element.
func Calendar(state *State, value *ui.Signal[CalendarValue], o Options) ui.Element {
	if state == nil || value == nil {
		return ui.Element{}
	}
	return calendarView(state, value.Get, o, false, func(next CalendarValue) {
		value.Set(cloneCalendarValue(next))
		if o.OnChange != nil {
			o.OnChange(cloneCalendarValue(next))
		}
	})
}

func isCalendarNavKey(k ui.Key) bool {
	switch k {
	case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown,
		ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown, ui.KeyTab:
		return true
	default:
		return false
	}
}

type calendarViewSnap struct {
	state        *State
	locale       string
	today        time.Time
	mode         CalendarMode
	val          calendarcore.Value
	cons         calendarcore.Constraints
	first        time.Weekday
	months       int
	dayGrid      bool
	zoom         bool
	navMonth     time.Time
	cursor       time.Time
	unitCursor   int
	disabled     bool
	readOnly     bool
	showToday    bool
	keyNav       bool
	rtl          bool
	grid         calendarcore.DayGrid
	unitGrid     calendarcore.UnitGrid
	weekNames    [7]string
	monthNames   [12]string
	monthTitles  [2]string
	dayNumbers   [calendarcore.MaxDaySlots]string
	dayLabels    [calendarcore.MaxDaySlots]string
	keyCandidate time.Time
}

func calendarView(
	state *State,
	readValue func() CalendarValue,
	o Options,
	stickyHeader bool,
	onPick func(CalendarValue),
) ui.Element {
	c := ui.Current()
	ctx := weak.Make(c)
	fixedFirst := copyWeekdayPtr(o.WeekStartsOn)
	valueMemo := calendarValueMemo(readValue)

	root := ui.Column().Role(ui.RoleTable).BaseStyle(calendarRootBase)
	tokens := paintutil.ObserveTheme(root)
	effDis := paintutil.EffectiveDisabled(root)
	rtlReader := mount.WatchRTL(c, root)
	winHidden := c.WindowHidden()

	var daySlots [calendarcore.MaxDaySlots]handlepool.Slot
	var unitSlots [calendarcore.MaxUnitCells]handlepool.Slot
	var body ui.Element
	ui.OnCleanup(func() {
		for i := range daySlots {
			daySlots[i].Release()
		}
		for i := range unitSlots {
			unitSlots[i].Release()
		}
		body = ui.Element{}
	})

	hasFocusedDay := func() bool {
		for i := range daySlots {
			slot := &daySlots[i]
			if ui.Untrack(func() bool { return slot.Focused() }) {
				return true
			}
		}
		return false
	}
	hasFocusedUnit := func() bool {
		for i := range unitSlots {
			slot := &unitSlots[i]
			if ui.Untrack(func() bool { return slot.Focused() }) {
				return true
			}
		}
		return false
	}

	hoverSlotSig := ui.NewSignal(-1).OwnedWrite()
	var lastWX, lastWY float32
	var lastOver bool

	root.Children(func() {
		body = ui.Column().BaseStyle(calendarBodyBase)
	})

	anchorPointer := func(st *State) {
		if st != nil && st.nav.KeyNav && body.Valid() {
			st.nav.TrackPointer(lastWX, lastWY, lastOver, toCoreRect(body.Bounds()))
		}
	}

	body.OnHover(func(over bool) {
		lastOver = over
		if !over {
			hoverSlotSig.Set(-1)
		}
	})
	body.OnPointerMove(func(x, y float32) {
		if !body.Valid() {
			return
		}
		wx, wy := body.LocalToWindow(x, y)
		lastWX, lastWY, lastOver = wx, wy, true
		if !state.nav.KeyNav {
			return
		}
		state.nav.TrackPointer(wx, wy, true, toCoreRect(body.Bounds()))
		if !state.nav.KeyNav {
			state.bump()
		}
	})
	mount.ObserveInput(body, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if state.nav.KeyNav || state.nav.PointerAnchorOK {
				state.nav.ClearTransient()
				state.bump()
			}
		case ui.InputKeyDown:
			if isCalendarNavKey(ev.Key) {
				state.nav.EnterKeyNav()
				if body.Valid() {
					state.nav.TrackPointer(lastWX, lastWY, lastOver, toCoreRect(body.Bounds()))
				}
				state.bump()
			}
		}
	})

	calMemo := buildCalendarSnapMemo(ctx, state, valueMemo, o, fixedFirst, effDis, winHidden, rtlReader, body, hasFocusedDay, hasFocusedUnit)
	previewMemo := buildCalendarPreviewMemo(calMemo, hoverSlotSig)

	pick := func(d time.Time) {
		sn := calMemo.Peek()
		if sn == nil || sn.state == nil || sn.disabled || sn.readOnly || effDis.Peek() || readers.PeekBool(o.ReadOnly) {
			return
		}
		next, ok := calendarcore.TryPick(sn.val, d, calendarcore.Mode(sn.mode), sn.cons, sn.first)
		if !ok {
			return
		}
		sn.state.nav.SetCursor(calendarcore.Civil(d))
		sn.state.bump()
		if onPick != nil {
			onPick(cloneCalendarValue(fromCoreValue(next)))
		}
	}

	mountCalendarMonths(ctx, body, tokens, calMemo, previewMemo, hoverSlotSig, &daySlots, &unitSlots, stickyHeader, pick, anchorPointer)

	// Clear hover slot when calendar becomes disabled or window hides.
	readers.WatchBool(func() bool {
		dis := effDis.Get()
		hid := winHidden.Get()
		return dis || hid
	}, func(off, _ bool) {
		if off {
			hoverSlotSig.Set(-1)
		}
	})

	bindCalendarFocus(calMemo, &daySlots, &unitSlots)
	return root
}

func buildCalendarSnapMemo(
	ctx weak.Pointer[ui.Context],
	state *State,
	valueMemo *ui.Memo[*CalendarValue],
	o Options,
	fixedFirst *time.Weekday,
	effDis ui.Reader[bool],
	winHidden ui.Reader[bool],
	rtlReader ui.Reader[bool],
	body ui.Element,
	hasFocusedDay func() bool,
	hasFocusedUnit func() bool,
) *ui.Memo[*calendarViewSnap] {
	twoMonthFit := ui.NewMemo(func() bool {
		if o.Months != 2 || calendarcore.Mode(o.Mode) >= calendarcore.ModeMonth {
			return false
		}
		c := ctx.Value()
		if c == nil {
			return false
		}
		return c.Size().Get().Width >= calendarcore.TwoMonthMinWidth
	})

	return ui.NewMemoFunc(func() *calendarViewSnap {
		c := ctx.Value()
		if c == nil {
			return &calendarViewSnap{}
		}
		_ = state.version()
		locale := c.Locale()
		today := calendarToday(c, readToday(o.Today))
		coreMode := calendarcore.Mode(o.Mode)
		val := toCoreValue(*valueMemo.Get())
		cons := toCoreConstraints(readConstraints(o.Constraints))
		first := calendarFirst(c, fixedFirst)
		disabled := effDis.Get()
		readOnly := prop.ReadBool(o.ReadOnly)
		hidden := winHidden.Get()
		rtl := rtlReader.Get()
		focusWithin := body.Valid() && body.FocusWithin()

		snap := &calendarViewSnap{
			state:     state,
			locale:    locale,
			today:     today,
			mode:      o.Mode,
			val:       val,
			cons:      cons,
			first:     first,
			disabled:  disabled,
			readOnly:  readOnly,
			showToday: o.ShowToday,
			rtl:       rtl,
		}

		state.nav.Sync(val, today, coreMode)
		state.nav.RecoverFocusCursor(coreMode, val, cons, first)
		state.labels.setLocale(locale)

		var visibleWidth float32
		if twoMonthFit.Get() {
			visibleWidth = calendarcore.TwoMonthMinWidth
		}
		months := calendarcore.VisibleMonths(o.Months, visibleWidth, coreMode, state.nav.Zoom)
		dayGrid := calendarcore.IsDayGrid(coreMode, state.nav.Zoom)
		snap.months = months
		snap.dayGrid = dayGrid
		snap.zoom = state.nav.Zoom

		if disabled || hidden {
			state.nav.ClearTransient()
		} else if state.nav.KeyNav && !state.nav.Focus && !state.nav.UnitFocus && !focusWithin {
			state.nav.ClearTransient()
		}

		if dayGrid {
			calendarcore.BuildDayGrid(state.nav.Month, months, coreMode, val, cons, first, &snap.grid)
			if !disabled {
				next, moved := snap.grid.EnsureVisibleCursor(state.nav.Cursor, state.nav.Month, coreMode, val, cons, first)
				state.nav.ApplyVisibleCursor(next, moved, hasFocusedDay)
			}
			for m := range months {
				month := ShiftMonth(state.nav.Month, m)
				snap.monthTitles[m] = state.labels.monthTitle(m, month)
				base := m * calendarcore.SlotsPerMonth
				for i := range calendarcore.SlotsPerMonth {
					slot := base + i
					if !snap.grid.Hidden[slot] {
						snap.dayNumbers[slot], snap.dayLabels[slot] = state.labels.dayText(slot, snap.grid.Days[slot])
					}
				}
			}
			if calendarcore.IsPickingRangeEnd(true, coreMode, disabled, readOnly, val) && state.nav.KeyNav {
				if state.nav.Focus || hasFocusedDay() {
					snap.keyCandidate = snap.grid.KeyPreviewCandidate(state.nav.Cursor, coreMode, val, cons, first)
				}
			}
		} else {
			state.nav.EnterUnitView()
			calendarcore.BuildUnitGrid(state.nav.Month, today, coreMode, state.nav.Zoom, val, cons, first, &snap.unitGrid)
			state.nav.ApplyClampedUnitCursor(snap.unitGrid.Count, &snap.unitGrid.Enabled, hasFocusedUnit)
		}

		snap.navMonth = state.nav.Month
		snap.cursor = state.nav.Cursor
		snap.unitCursor = state.nav.UnitCursor
		snap.keyNav = state.nav.KeyNav
		snap.weekNames = state.labels.week
		snap.monthNames = state.labels.months
		return snap
	}, nil)
}

func buildCalendarPreviewMemo(
	calMemo ui.Reader[*calendarViewSnap],
	hoverSlotSig *ui.Signal[int],
) *ui.Memo[*calendarcore.PreviewState] {
	return ui.NewMemoFunc(func() *calendarcore.PreviewState {
		sn := calMemo.Get()
		if sn == nil || sn.state == nil || sn.mode == Multiple {
			return &calendarcore.PreviewState{}
		}
		var candidate time.Time
		if calendarcore.IsPickingRangeEnd(sn.dayGrid, calendarcore.Mode(sn.mode), sn.disabled, sn.readOnly, sn.val) {
			if sn.keyNav {
				candidate = sn.keyCandidate
			} else {
				hs := hoverSlotSig.Get()
				if hs >= 0 && hs < sn.months*calendarcore.SlotsPerMonth && !sn.grid.Hidden[hs] && sn.grid.Allowed[hs] {
					candidate = sn.grid.Days[hs]
				}
			}
		}
		return new(calendarcore.ResolvePreview(sn.val, candidate))
	}, func(a, b *calendarcore.PreviewState) bool { return *a == *b })
}

func mountCalendarMonths(
	ctx weak.Pointer[ui.Context],
	body ui.Element,
	tokens ui.Reader[*theme.Tokens],
	calMemo ui.Reader[*calendarViewSnap],
	previewMemo ui.Reader[*calendarcore.PreviewState],
	hoverSlotSig *ui.Signal[int],
	daySlots *[calendarcore.MaxDaySlots]handlepool.Slot,
	unitSlots *[calendarcore.MaxUnitCells]handlepool.Slot,
	stickyHeader bool,
	pick func(time.Time),
	anchorPointer func(*State),
) {
	monthIndices := ui.NewMemoFunc(func() []int {
		sn := calMemo.Get()
		if sn == nil || sn.months <= 0 {
			return nil
		}
		if sn.months == 2 {
			return []int{0, 1}
		}
		return []int{0}
	}, slices.Equal)
	isDayGrid := ui.NewMemo(func() bool {
		sn := calMemo.Get()
		return sn != nil && sn.dayGrid
	})

	pulse := choiceface.NewCellPulse(body)
	body.Children(func() {
		ui.Row().BaseStyle(calendarMonthsRowBase).Children(func() {
			ui.For(monthIndices.Get, func(m int) int { return m }, func(m int) {
				monthIdx := m
				ui.Column().BaseStyle(calendarMonthColBase).Children(func() {
					head := ui.Column().BaseStyle(calendarHeaderColBase)
					if stickyHeader {
						head.Style(
							s.Position(s.Sticky),
							s.Top(0),
							s.Background(func() s.Color { return tokens.Get().Surface.OverlayOpaque }),
						)
					}
					head.OnHover(func(over bool) {
						if over {
							hoverSlotSig.Set(-1)
						}
					})
					head.Children(func() {
						buildCalendarHeader(ctx, tokens, calMemo, monthIdx, pick)
						ui.Show(isDayGrid, func() {
							ui.Row().Children(func() {
								for j := range 7 {
									colIdx := j
									ui.Text(func() string {
										sn := calMemo.Get()
										if sn == nil {
											return ""
										}
										return sn.weekNames[(int(sn.first)+colIdx)%7]
									}).
										BaseStyle(calendarWeekdayBase).
										Role(ui.RoleColumnHeader).
										Style(paintutil.SecondaryCaption(tokens))
								}
							})
						})
					})

					ui.Show(isDayGrid, func() {
						mountCalendarDayGrid(pulse, tokens, calMemo, previewMemo, hoverSlotSig, daySlots, monthIdx, pick, anchorPointer)
					}, func() {
						if monthIdx == 0 {
							buildCalendarUnits(tokens, calMemo, unitSlots, pick, anchorPointer)
						}
					})
				})
			})
		})
	})
}

func mountCalendarDayGrid(
	pulse *choiceface.CellPulse,
	tokens ui.Reader[*theme.Tokens],
	calMemo ui.Reader[*calendarViewSnap],
	previewMemo ui.Reader[*calendarcore.PreviewState],
	hoverSlotSig *ui.Signal[int],
	daySlots *[calendarcore.MaxDaySlots]handlepool.Slot,
	monthIdx int,
	pick func(time.Time),
	anchorPointer func(*State),
) {
	ui.Column().BaseStyle(calendarWeeksColBase).Children(func() {
		for row := range calendarcore.DayRows {
			ui.Row().Role(ui.RoleRow).Children(func() {
				for col := range 7 {
					slot := monthIdx*calendarcore.SlotsPerMonth + row*7 + col
					colIdx := col
					cellSnapMemo := ui.NewMemoFunc(func() *calendarCellSnap {
						sn := calMemo.Get()
						if sn == nil || !sn.dayGrid || monthIdx >= sn.months || sn.grid.Hidden[slot] {
							return &calendarCellSnap{hidden: true, col: colIdx}
						}
						day := sn.grid.Days[slot]
						month := ShiftMonth(sn.navMonth, monthIdx)
						disabled := !sn.grid.Allowed[slot] || sn.disabled
						selected := calendarcore.ChosenDate(sn.val, day, calendarcore.Mode(sn.mode))
						preview := *previewMemo.Get()
						role, previewStart := calendarcore.ResolveCellRole(sn.val, day, selected, preview)
						stop := calendarcore.SameDate(day, sn.cursor) && day.Month() == month.Month()
						return &calendarCellSnap{
							text:         sn.dayNumbers[slot],
							label:        sn.dayLabels[slot],
							role:         role,
							multiple:     sn.mode == Multiple,
							previewStart: previewStart,
							today:        calendarcore.SameDate(day, sn.today),
							outside:      day.Month() != month.Month(),
							disabled:     disabled,
							readOnly:     sn.readOnly,
							keyNav:       sn.keyNav,
							stop:         stop,
							col:          colIdx,
							rtl:          sn.rtl,
						}
					}, func(a, b *calendarCellSnap) bool { return *a == *b })

					cell := buildCalendarCell(
						pulse,
						tokens,
						cellSnapMemo,
						func(over bool) {
							if over {
								hoverSlotSig.Set(slot)
							} else if hoverSlotSig.Peek() == slot {
								hoverSlotSig.Set(-1)
							}
						},
						func() {
							sn := calMemo.Peek()
							if sn == nil || sn.state == nil || !sn.dayGrid || sn.grid.Hidden[slot] || sn.disabled {
								return
							}
							d := sn.grid.Days[slot]
							sn.state.nav.SetCursor(d)
							sn.state.bump()
							pick(d)
						},
					)
					daySlots[slot].Bind(cell)
					bindCalendarDayKeys(cell, calMemo, slot, anchorPointer)
				}
			})
		}
	})
}

func bindCalendarFocus(
	calMemo ui.Reader[*calendarViewSnap],
	daySlots *[calendarcore.MaxDaySlots]handlepool.Slot,
	unitSlots *[calendarcore.MaxUnitCells]handlepool.Slot,
) {
	readers.WatchSnapshot(calMemo.Get, func(sn, _ *calendarViewSnap) {
		if sn == nil || sn.state == nil || sn.disabled {
			return
		}
		if sn.dayGrid {
			if !sn.state.nav.ConsumeDayFocus() {
				return
			}
			for m := range sn.months {
				month := ShiftMonth(sn.navMonth, m)
				base := m * calendarcore.SlotsPerMonth
				for i := range calendarcore.SlotsPerMonth {
					slot := base + i
					if sn.grid.Hidden[slot] || !sn.grid.Allowed[slot] {
						continue
					}
					day := sn.grid.Days[slot]
					if calendarcore.SameDate(day, sn.cursor) && day.Month() == month.Month() {
						opts := ui.FocusOptions{FocusVisible: sn.state.nav.KeyNav}
						if !daySlots[slot].Focus(opts) {
							daySlots[slot].RequestFocus(opts)
						}
						return
					}
				}
			}
		} else {
			idx := sn.unitCursor
			if idx >= 0 && idx < calendarcore.MaxUnitCells && sn.state.nav.ConsumeUnitFocus(idx) {
				opts := ui.FocusOptions{FocusVisible: sn.state.nav.KeyNav}
				if !unitSlots[idx].Focus(opts) {
					unitSlots[idx].RequestFocus(opts)
				}
			}
		}
	})
}

func buildCalendarHeader(
	ctx weak.Pointer[ui.Context],
	tokens ui.Reader[*theme.Tokens],
	calMemo ui.Reader[*calendarViewSnap],
	index int,
	pick func(time.Time),
) {
	isUnitMode := ui.NewMemo(func() bool {
		sn := calMemo.Get()
		return sn != nil && sn.mode >= Month
	})
	isLastMonth := ui.NewMemo(func() bool {
		sn := calMemo.Get()
		return sn != nil && index == sn.months-1
	})
	showTodayMemo := ui.NewMemo(func() bool {
		sn := calMemo.Get()
		return sn != nil && sn.showToday && index == sn.months-1
	})

	titleText := func() string {
		sn := calMemo.Get()
		if sn == nil || sn.state == nil {
			return ""
		}
		month := ShiftMonth(sn.navMonth, index)
		switch {
		case sn.mode == Year:
			base := calendarcore.YearGridStart(month.Year())
			return fmt.Sprintf("%d – %d", base, base+11)
		case sn.mode >= Month || sn.zoom:
			return strconv.Itoa(month.Year())
		default:
			if index >= 0 && index < len(sn.monthTitles) {
				return sn.monthTitles[index]
			}
			return ""
		}
	}

	ui.Row().BaseStyle(calendarHeaderRowBase).Children(func() {
		ui.Show(isUnitMode, func() {
			ui.Text(titleText).Style(
				s.Grow(1),
				paintutil.BodySize(tokens),
				s.FontWeight(s.Semibold),
			)
		}, func() {
			heading := button.Button(titleText, button.Options{
				Style: button.Style{
					Variant: button.Quiet,
					Size:    button.Small,
				},
			}).Disabled(func() bool { sn := calMemo.Get(); return sn == nil || sn.disabled })
			styleCalendarHeaderText(heading,
				s.Shrink(1),
				s.MinWidth(0),
				s.Justify(s.Start),
				s.Padding(0),
			)
			mount.BindGuardedClick(heading, nil, func() {
				sn := calMemo.Peek()
				if sn == nil || sn.state == nil || sn.disabled {
					return
				}
				month := ShiftMonth(sn.navMonth, index)
				sn.state.nav.ToggleZoom(month)
				sn.state.bump()
			})
			ui.Box().Style(s.MinWidth(0), s.Grow(1))
		})

		ui.Show(isLastMonth, func() {
			ui.Show(showTodayMemo, func() {
				buildCalendarCurrentAction(ctx, tokens, calMemo, pick)
			})
			buildCalendarArrow(ctx, calMemo, true)
			buildCalendarArrow(ctx, calMemo, false)
		})
	})
}

func buildCalendarArrow(ctx weak.Pointer[ui.Context], calMemo ui.Reader[*calendarViewSnap], back bool) {
	delta := 1
	labelKey := "Next"
	if back {
		delta = -1
		labelKey = "Previous"
	}
	arrowDis := func() bool {
		sn := calMemo.Get()
		if sn == nil || sn.state == nil || sn.disabled {
			return true
		}
		return !calendarcore.CanStepPage(sn.navMonth, calendarcore.Mode(sn.mode), sn.zoom, sn.cons, sn.months, delta)
	}
	arrowIcon := func() *ui.SVG {
		sn := calMemo.Get()
		rtl := sn != nil && sn.rtl
		if back != rtl {
			return icons.ChevronLeft()
		}
		return icons.ChevronRight()
	}
	arrowBtn := button.Button(
		func() string { return calendarTextFor(ctx.Value(), labelKey) },
		button.Options{
			Icon: arrowIcon,
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Small,
				IconOnly: true,
			},
		},
	).Disabled(arrowDis)
	mount.BindGuardedClick(arrowBtn, nil, func() {
		sn := calMemo.Peek()
		if sn == nil || sn.state == nil || sn.disabled {
			return
		}
		if calendarcore.CanStepPage(sn.navMonth, calendarcore.Mode(sn.mode), sn.zoom, sn.cons, sn.months, delta) {
			sn.state.nav.StepPage(calendarcore.Mode(sn.mode), sn.cons, sn.months, delta)
			sn.state.bump()
		}
	})
}

func styleCalendarHeaderText(b ui.Element, attrs ...s.Attr) ui.Element {
	// Text actions stay on the header surface; native focus rings remain intact.
	// The title's adjacent spacer owns flexible room, not its hit/hover region.
	if len(attrs) > 0 {
		b.Style(attrs...)
	}
	b.Style(
		s.Background(s.Transparent),
		s.BorderColor(s.Transparent),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(
				s.Hover(
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.TextColor(tok.Action.InlineText),
				),
				s.Pressed(
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.TextColor(tok.Action.InlineHover),
				),
				s.Disabled(
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.TextColor(tok.Disabled.Text),
				),
			)
		}),
	)
	return b
}

func buildCalendarCurrentAction(
	ctx weak.Pointer[ui.Context],
	tokens ui.Reader[*theme.Tokens],
	calMemo ui.Reader[*calendarViewSnap],
	pick func(time.Time),
) {
	type currentSpec struct {
		key      string
		navigate bool
		disabled bool
	}
	specMemo := ui.NewMemoFunc(func() *currentSpec {
		sn := calMemo.Get()
		if sn == nil || sn.state == nil {
			return &currentSpec{key: "Today", disabled: true}
		}
		k, nav, dis := calendarcore.CurrentActionSpec(
			calendarcore.Mode(sn.mode),
			sn.zoom,
			sn.navMonth,
			sn.today,
			sn.months,
			sn.cons,
			sn.first,
			sn.disabled,
			sn.readOnly,
		)
		return &currentSpec{key: k, navigate: nav, disabled: dis}
	}, func(a, b *currentSpec) bool { return *a == *b })

	action := button.Button(
		func() string { return calendarTextFor(ctx.Value(), specMemo.Get().key) },
		button.Options{
			Style: button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			},
		},
	).Disabled(func() bool { return specMemo.Get().disabled })
	styleCalendarHeaderText(action,
		paintutil.CaptionSize(tokens),
		s.Padding(0, theme.SpaceMicro),
	)
	mount.BindGuardedClick(action, nil, func() {
		sn := calMemo.Peek()
		sp := specMemo.Peek()
		if sn == nil || sn.state == nil || sp.disabled {
			return
		}
		if !sp.navigate {
			pick(sn.today)
		}
		sn.state.nav.JumpToToday(sn.today, calendarcore.Mode(sn.mode), sn.val, sn.cons, sn.first)
		sn.state.bump()
	})
}

func bindCalendarDayKeys(b ui.Element, calMemo ui.Reader[*calendarViewSnap], slot int, anchorPointer func(*State)) {
	b.OnKey(func(ev ui.KeyEvent) bool {
		sn := calMemo.Peek()
		if sn == nil || sn.state == nil || !sn.dayGrid || sn.disabled || sn.grid.Hidden[slot] {
			return false
		}
		var nav calendarcore.DayNavKey
		matched := false
		switch {
		case ev.Mods == 0:
			switch ev.Key {
			case ui.KeyLeft:
				nav, matched = calendarcore.NavLeft, true
			case ui.KeyRight:
				nav, matched = calendarcore.NavRight, true
			case ui.KeyUp:
				nav, matched = calendarcore.NavUp, true
			case ui.KeyDown:
				nav, matched = calendarcore.NavDown, true
			case ui.KeyHome:
				nav, matched = calendarcore.NavHome, true
			case ui.KeyEnd:
				nav, matched = calendarcore.NavEnd, true
			case ui.KeyPageUp:
				nav, matched = calendarcore.NavPageUp, true
			case ui.KeyPageDown:
				nav, matched = calendarcore.NavPageDown, true
			}
		case ev.Mods == ui.Shift:
			switch ev.Key {
			case ui.KeyPageUp:
				nav, matched = calendarcore.NavYearUp, true
			case ui.KeyPageDown:
				nav, matched = calendarcore.NavYearDown, true
			}
		}
		if !matched {
			return false
		}
		sn.state.nav.StepDayKey(sn.grid.Days[slot], nav, sn.first, sn.rtl, calendarcore.Mode(sn.mode), sn.val, sn.cons)
		if anchorPointer != nil {
			anchorPointer(sn.state)
		}
		sn.state.bump()
		return true
	})
}
