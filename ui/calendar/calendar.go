package calendar

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures an inline shared calendar. Value and OnChange are
// caller-owned. Today is an optional deterministic local-day seed, otherwise
// the window clock is used. WeekStartsOn nil follows Context.Region.
// Optional *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Label            string
	LabelFunc        func() string
	Value            CalendarValue
	ValueFunc        func() CalendarValue
	Mode             CalendarMode
	ModeFunc         func() CalendarMode
	Constraints      DateConstraints
	ConstraintsFunc  func() DateConstraints
	Today            time.Time
	TodayFunc        func() time.Time
	WeekStartsOn     *time.Weekday
	WeekStartsOnFunc func() *time.Weekday
	Months           int
	MonthsFunc       func() int
	Disabled         bool
	DisabledFunc     func() bool
	ReadOnly         bool
	ReadOnlyFunc     func() bool

	// ShowToday adds a current-day/unit pick for single selection, or a
	// navigation-only Back to today action for multiple/range selection.
	ShowToday     bool
	ShowTodayFunc func() bool

	// StateFunc optionally supplies a reactive *State overriding the state argument.
	StateFunc func() *State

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
	if today.IsZero() {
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
// for years without changing the selection. Enter/Space selects. No host I/O.
// Passing a nil state (with nil StateFunc) returns an empty element.
func Calendar(state *State, o Options) ui.Element {
	if state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	return calendarView(state, o, nil)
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

func calendarView(state *State, o Options, stickyHeaderBg func(*theme.Tokens) s.Color) ui.Element {
	c := ui.Current()

	readState, _ := resolveOptionReader(state, o.StateFunc)
	readLabel, labelDyn := resolveOptionReader(o.Label, o.LabelFunc)
	var valueFn func() CalendarValue
	if o.ValueFunc != nil {
		rawValFn := o.ValueFunc
		valueFn = func() CalendarValue {
			return cloneCalendarValue(rawValFn())
		}
	}
	readValue, _ := resolveOptionReaderFunc(cloneCalendarValue(o.Value), valueFn, calendarValueEqual)
	readMode, _ := resolveOptionReader(o.Mode, o.ModeFunc)
	readConstraints, _ := resolveOptionReaderFunc(o.Constraints, o.ConstraintsFunc, nil)
	readToday, _ := resolveOptionReader(o.Today, o.TodayFunc)
	readWeekStartsOn, _ := resolveOptionReader(o.WeekStartsOn, o.WeekStartsOnFunc)
	readMonths, _ := resolveOptionReader(o.Months, o.MonthsFunc)
	readOwnDis, ownDisDyn := resolveOptionReader(o.Disabled, o.DisabledFunc)
	readReadOnly, _ := resolveOptionReader(o.ReadOnly, o.ReadOnlyFunc)
	readShowToday, _ := resolveOptionReader(o.ShowToday, o.ShowTodayFunc)

	root := ui.Column().Role(ui.RoleTable).BaseStyle(calendarRootBase)
	if labelDyn {
		root.Label(readLabel)
	} else if o.Label != "" {
		root.Label(o.Label)
	}

	probe := attachDisabledProbe(root, true, readers.False, nil)
	tokens := probe.Tokens()
	rtlReader := mount.WatchRTL(c, root)
	winHidden := c.WindowHidden()

	effDisabled := func() bool {
		own := readOwnDis()
		inherited := probe.Get()
		return own || inherited
	}

	var daySlots [calendarcore.MaxDaySlots]handlepool.Slot
	var unitSlots [calendarcore.MaxUnitCells]handlepool.Slot
	ui.OnCleanup(func() {
		for i := range daySlots {
			daySlots[i].Release()
		}
		for i := range unitSlots {
			unitSlots[i].Release()
		}
	})

	hasFocusedDay := func() bool {
		for i := range daySlots {
			if ui.Untrack(daySlots[i].Focused) {
				return true
			}
		}
		return false
	}
	hasFocusedUnit := func() bool {
		for i := range unitSlots {
			if ui.Untrack(unitSlots[i].Focused) {
				return true
			}
		}
		return false
	}

	hoverSlotSig := ui.NewSignal(-1).OwnedWrite()
	var lastWX, lastWY float32
	var lastOver bool

	var body ui.Element
	root.Children(func() {
		body = ui.Column().BaseStyle(calendarBodyBase)
		if ownDisDyn {
			body.Disabled(readOwnDis)
		} else if o.Disabled {
			body.Disabled(true)
		}
	})

	anchorPointer := func(st *State) {
		if st != nil && st.nav.KeyNav {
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
		wx, wy := body.LocalToWindow(x, y)
		lastWX, lastWY, lastOver = wx, wy, true
		st := ui.Untrack(readState)
		if st == nil || !st.nav.KeyNav {
			return
		}
		st.nav.TrackPointer(wx, wy, true, toCoreRect(body.Bounds()))
		if !st.nav.KeyNav {
			st.bump()
		}
	})
	body.ObserveInput(func(ev ui.InputEvent) {
		st := ui.Untrack(readState)
		if st == nil {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			if st.nav.KeyNav || st.nav.PointerAnchorOK {
				st.nav.ClearTransient()
				st.bump()
			}
		case ui.InputKeyDown:
			if isCalendarNavKey(ev.Key) {
				st.nav.EnterKeyNav()
				st.nav.TrackPointer(lastWX, lastWY, lastOver, toCoreRect(body.Bounds()))
				st.bump()
			}
		}
	})

	calMemo := ui.NewMemoFunc(func() *calendarViewSnap {
		st := readState()
		_ = st.version()
		locale := c.Locale()
		today := calendarToday(c, readToday())
		mode := readMode()
		coreMode := calendarcore.Mode(mode)
		val := toCoreValue(readValue())
		cons := toCoreConstraints(readConstraints())
		first := calendarFirst(c, readWeekStartsOn())
		monthsReq := readMonths()
		disabled := effDisabled()
		readOnly := readReadOnly()
		showToday := readShowToday()
		hidden := winHidden.Get()
		rtl := rtlReader.Get()
		focusWithin := body.FocusWithin()
		winSize := c.Size().Get()

		snap := &calendarViewSnap{
			state:     st,
			locale:    locale,
			today:     today,
			mode:      mode,
			val:       val,
			cons:      cons,
			first:     first,
			disabled:  disabled,
			readOnly:  readOnly,
			showToday: showToday,
			rtl:       rtl,
		}
		if st == nil {
			return snap
		}

		st.nav.Sync(val, today, coreMode)
		st.nav.RecoverFocusCursor(coreMode, val, cons, first)
		st.labels.setLocale(locale)

		months := calendarcore.VisibleMonths(monthsReq, winSize.Width, coreMode, st.nav.Zoom)
		dayGrid := calendarcore.IsDayGrid(coreMode, st.nav.Zoom)
		snap.months = months
		snap.dayGrid = dayGrid
		snap.zoom = st.nav.Zoom

		if disabled || hidden {
			st.nav.ClearTransient()
		} else if st.nav.KeyNav && !st.nav.Focus && !st.nav.UnitFocus && !focusWithin {
			st.nav.ClearTransient()
		}

		if dayGrid {
			calendarcore.BuildDayGrid(st.nav.Month, months, coreMode, val, cons, first, &snap.grid)
			if !disabled {
				next, moved := snap.grid.EnsureVisibleCursor(st.nav.Cursor, st.nav.Month, coreMode, val, cons, first)
				st.nav.ApplyVisibleCursor(next, moved, hasFocusedDay)
			}
			for m := range months {
				month := ShiftMonth(st.nav.Month, m)
				snap.monthTitles[m] = st.labels.monthTitle(m, month)
				base := m * calendarcore.SlotsPerMonth
				for i := range calendarcore.SlotsPerMonth {
					slot := base + i
					if !snap.grid.Hidden[slot] {
						snap.dayNumbers[slot], snap.dayLabels[slot] = st.labels.dayText(slot, snap.grid.Days[slot])
					}
				}
			}
			if calendarcore.IsPickingRangeEnd(true, coreMode, disabled, readOnly, val) && st.nav.KeyNav {
				if st.nav.Focus || hasFocusedDay() {
					snap.keyCandidate = snap.grid.KeyPreviewCandidate(st.nav.Cursor, coreMode, val, cons, first)
				}
			}
		} else {
			st.nav.EnterUnitView()
			calendarcore.BuildUnitGrid(st.nav.Month, today, coreMode, st.nav.Zoom, val, cons, first, &snap.unitGrid)
			st.nav.ApplyClampedUnitCursor(snap.unitGrid.Count, &snap.unitGrid.Enabled, hasFocusedUnit)
		}

		snap.navMonth = st.nav.Month
		snap.cursor = st.nav.Cursor
		snap.unitCursor = st.nav.UnitCursor
		snap.keyNav = st.nav.KeyNav
		snap.weekNames = st.labels.week
		snap.monthNames = st.labels.months
		return snap
	}, nil)

	previewMemo := ui.NewMemo(func() calendarcore.PreviewState {
		sn := calMemo.Get()
		if sn == nil || sn.state == nil {
			return calendarcore.PreviewState{}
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
		return calendarcore.ResolvePreview(sn.val, candidate)
	})

	pick := func(d time.Time) {
		sn := calMemo.Peek()
		if sn == nil || sn.state == nil || sn.disabled || sn.readOnly || ui.Untrack(readOwnDis) || probe.Peek() {
			return
		}
		next, ok := calendarcore.TryPick(sn.val, d, calendarcore.Mode(sn.mode), sn.cons, sn.first)
		if !ok {
			return
		}
		sn.state.nav.SetCursor(calendarcore.Civil(d))
		sn.state.bump()
		if o.OnChange != nil {
			o.OnChange(fromCoreValue(next))
		}
	}

	monthIndices := ui.NewMemoFunc(func() []int {
		sn := calMemo.Get()
		if sn == nil || sn.months <= 0 {
			return nil
		}
		if sn.months == 2 {
			return []int{0, 1}
		}
		return []int{0}
	}, func(a, b []int) bool { return len(a) == len(b) })

	isDayGrid := ui.NewMemo(func() bool {
		sn := calMemo.Get()
		return sn != nil && sn.dayGrid
	})

	body.Children(func() {
		ui.Row().BaseStyle(calendarMonthsRowBase).Children(func() {
			ui.For(monthIndices, func(m int) int { return m }, func(m int) {
				monthIdx := m
				ui.Column().BaseStyle(calendarMonthColBase).Children(func() {
					head := ui.Column().BaseStyle(calendarHeaderColBase)
					if stickyHeaderBg != nil {
						head.Style(s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							bg := stickyHeaderBg(tok)
							if bg.A == 0 {
								return s.Attr{}
							}
							return s.Of(s.Position(s.Sticky), s.Top(0), s.Background(bg))
						}))
					}
					head.OnHover(func(over bool) {
						if over {
							hoverSlotSig.Set(-1)
						}
					})
					head.Children(func() {
						buildCalendarHeader(c, tokens, calMemo, monthIdx, pick)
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
										Style(s.Dynamic(func() s.Attr {
											tok := tokens.Get()
											return s.Of(
												s.FontSize(tok.Typography.Caption),
												s.TextColor(tok.Text.Secondary),
											)
										}))
								}
							})
						})
					})

					ui.Show(isDayGrid, func() {
						ui.Column().BaseStyle(calendarWeeksColBase).Children(func() {
							for row := range calendarcore.DayRows {
								ui.Row().Role(ui.RoleRow).Children(func() {
									for col := range 7 {
										slot := monthIdx*calendarcore.SlotsPerMonth + row*7 + col
										colIdx := col
										cellSnapMemo := ui.NewMemo(func() calendarCellSnap {
											sn := calMemo.Get()
											if sn == nil || !sn.dayGrid || monthIdx >= sn.months || sn.grid.Hidden[slot] {
												return calendarCellSnap{hidden: true, col: colIdx}
											}
											day := sn.grid.Days[slot]
											month := ShiftMonth(sn.navMonth, monthIdx)
											disabled := !sn.grid.Allowed[slot] || sn.disabled
											selected := calendarcore.ChosenDate(sn.val, day, calendarcore.Mode(sn.mode))
											preview := previewMemo.Get()
											role, previewStart := calendarcore.ResolveCellRole(sn.val, day, selected, preview)
											stop := calendarcore.SameDate(day, sn.cursor) && day.Month() == month.Month()
											return calendarCellSnap{
												text:         sn.dayNumbers[slot],
												label:        sn.dayLabels[slot],
												role:         role,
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
										})

										cell := buildCalendarCell(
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
					}, func() {
						if monthIdx == 0 {
							buildCalendarUnits(tokens, calMemo, &unitSlots, pick, anchorPointer)
						}
					})
				})
			})
		})
	})

	// Clear hover slot when calendar becomes disabled or window hides.
	ui.Watch(func() bool {
		dis := effDisabled()
		hid := winHidden.Get()
		return dis || hid
	}, func(off, _ bool) {
		if off {
			hoverSlotSig.Set(-1)
		}
	})

	// Deliver requested day or unit focus after mounted slots bind.
	ui.Watch(func() *calendarViewSnap {
		return calMemo.Get()
	}, func(sn, _ *calendarViewSnap) {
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
						if !daySlots[slot].Focus() {
							daySlots[slot].RequestFocus()
						}
						return
					}
				}
			}
		} else {
			idx := sn.unitCursor
			if idx >= 0 && idx < calendarcore.MaxUnitCells && sn.state.nav.ConsumeUnitFocus(idx) {
				if !unitSlots[idx].Focus() {
					unitSlots[idx].RequestFocus()
				}
			}
		}
	})

	return root
}

func buildCalendarHeader(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	calMemo ui.Reader[*calendarViewSnap],
	index int,
	pick func(time.Time),
) {
	isUnitMode := ui.NewMemo(func() bool {
		sn := calMemo.Get()
		return sn != nil && sn.mode >= CalendarMonth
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
		case sn.mode == CalendarYear:
			base := calendarcore.YearGridStart(month.Year())
			return fmt.Sprintf("%d – %d", base, base+11)
		case sn.mode >= CalendarMonth || sn.zoom:
			return fmt.Sprint(month.Year())
		default:
			if index >= 0 && index < len(sn.monthTitles) {
				return sn.monthTitles[index]
			}
			return ""
		}
	}

	ui.Row().BaseStyle(calendarHeaderRowBase).Children(func() {
		ui.Show(isUnitMode, func() {
			ui.Text(titleText).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(
					s.Grow(1),
					s.FontSize(tok.Typography.Body),
					s.FontWeight(s.Semibold),
				)
			}))
		}, func() {
			heading := button.Button(titleText, button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					DisabledFunc: func() bool { sn := calMemo.Get(); return sn == nil || sn.disabled },
				},
			})
			styleCalendarHeaderText(heading, tokens, func() s.Attr {
				return s.Of(s.Shrink(1), s.MinWidth(0), s.Justify(s.Start), s.Padding(0))
			})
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
				buildCalendarCurrentAction(c, tokens, calMemo, pick)
			})
			buildCalendarArrow(c, calMemo, true)
			buildCalendarArrow(c, calMemo, false)
		})
	})
}

func buildCalendarArrow(c *ui.Context, calMemo ui.Reader[*calendarViewSnap], back bool) {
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
		func() string { return calendarTextFor(c, labelKey) },
		button.Options{
			IconFunc: arrowIcon,
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				IconOnly:     true,
				DisabledFunc: arrowDis,
			},
		},
	)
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

func styleCalendarHeaderText(b ui.Element, tokens ui.Reader[*theme.Tokens], extra func() s.Attr) ui.Element {
	// Text actions stay on the header surface; native focus rings remain intact.
	// The title's adjacent spacer owns flexible room, not its hit/hover region.
	b.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		var ex s.Attr
		if extra != nil {
			ex = extra()
		}
		return s.Of(
			ex,
			s.Background(s.Transparent),
			s.BorderColor(s.Transparent),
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
	}))
	return b
}

func buildCalendarCurrentAction(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	calMemo ui.Reader[*calendarViewSnap],
	pick func(time.Time),
) {
	type currentSpec struct {
		key      string
		navigate bool
		disabled bool
	}
	specMemo := ui.NewMemo(func() currentSpec {
		sn := calMemo.Get()
		if sn == nil || sn.state == nil {
			return currentSpec{key: "Today", disabled: true}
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
		return currentSpec{key: k, navigate: nav, disabled: dis}
	})

	action := button.Button(
		func() string { return calendarTextFor(c, specMemo.Get().key) },
		button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				DisabledFunc: func() bool { return specMemo.Get().disabled },
			},
		},
	)
	styleCalendarHeaderText(action, tokens, func() s.Attr {
		tok := tokens.Get()
		return s.Of(
			s.FontSize(tok.Typography.Caption),
			s.Padding(0, theme.SpaceMicro),
			s.TextColor(tok.Text.Muted),
		)
	})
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
