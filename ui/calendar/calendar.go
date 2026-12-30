package calendar

import (
	"slices"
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
	root, _ := calendarView(state, value.Get, o, false, func(next CalendarValue, _ time.Time) bool {
		value.Set(next)
		if o.OnChange != nil {
			o.OnChange(cloneCalendarValue(next))
		}
		return true
	})
	return root
}

type calendarHeaderSlots struct {
	previous, next, today, title, secondTitle handlepool.Slot
}

type calendarGridSnap struct {
	header            *calendarHeaderSlots
	seq               uint64
	state             *State
	today             time.Time
	mode              CalendarMode
	val               calendarcore.Value
	cons              calendarcore.Constraints
	first             time.Weekday
	months            int
	dayGrid           bool
	zoom              bool
	navMonth          time.Time
	disabled          bool
	hidden            bool
	showToday         bool
	rangeStartAllowed bool
	grid              calendarcore.DayGrid
	unitGrid          calendarcore.UnitGrid
	weekNames         [7]string
	monthNames        [12]string
	monthMonths       [2]time.Month
	monthTitles       [2]string
	dayNumbers        [calendarcore.MaxDaySlots]string
	dayLabels         [calendarcore.MaxDaySlots]string
	selected          [calendarcore.MaxDaySlots]bool
	isToday           [calendarcore.MaxDaySlots]bool
}

func (g *calendarGridSnap) canStepPage(delta int) bool {
	return g != nil && g.state != nil && !g.disabled &&
		calendarcore.CanStepPage(g.navMonth, calendarcore.Mode(g.mode), g.zoom, g.cons, g.months, delta)
}

type calendarViewSnap struct {
	grid       *calendarGridSnap
	cursor     time.Time
	unitCursor int
	readOnly   bool
	rtl        bool
	keyNav     bool
}

func calendarViewSnapEqual(a, b calendarViewSnap) bool {
	return a.grid == b.grid &&
		calendarcore.SameDate(a.cursor, b.cursor) &&
		a.cursor.Location() == b.cursor.Location() &&
		a.unitCursor == b.unitCursor &&
		a.readOnly == b.readOnly &&
		a.rtl == b.rtl &&
		a.keyNav == b.keyNav
}

func calendarView(
	state *State,
	readValue func() CalendarValue,
	o Options,
	stickyHeader bool,
	onPick func(CalendarValue, time.Time) bool,
) (ui.Element, ui.Reader[calendarcore.PreviewState]) {
	c := ui.Current()
	ctx := weak.Make(c)
	alive := mount.Alive()
	fixedFirst := copyWeekdayPtr(o.WeekStartsOn)
	valueMemo := calendarValueMemo(readValue)

	var chosenDaysMemo *ui.Memo[map[int]struct{}]
	if o.Mode == Multiple {
		chosenDaysMemo = ui.NewMemoFunc(func() map[int]struct{} {
			days := valueMemo.Get().Days
			if len(days) == 0 {
				return nil
			}
			m := make(map[int]struct{}, len(days))
			for _, d := range days {
				if !d.IsZero() {
					m[calendarcore.DateNumber(d)] = struct{}{}
				}
			}
			return m
		}, nil)
	}

	root := ui.Column().Role(ui.RoleTable).BaseStyle(calendarRootBase)
	if o.Mode == Multiple {
		root.Multiselectable(true)
	}
	tokens := paintutil.ObserveTheme(root)
	tokenStamp := ui.NewMemo(func() uint64 {
		return paintutil.TokenStamp(tokens.Get())
	})
	effDis := paintutil.EffectiveDisabled(root)
	rtlReader := mount.WatchRTL(c, root)
	winHidden := c.WindowHidden()

	binding := ui.NewMemo(func() time.Time { return valueMemo.Get().Start })
	readTodayDay, sampleLiveToday := setupCalendarTodaySource(ctx, o.Today, effDis, winHidden, binding)

	var readOnlyEpoch uint64
	var styleCache calendarCellStyleCache

	var daySlots [calendarcore.MaxDaySlots]handlepool.Slot
	var unitSlots [calendarcore.MaxUnitCells]handlepool.Slot
	var body ui.Element
	mount.Bind(state, func(st *State) { st.nav.DismissDraft() })
	ui.OnCleanup(func() {
		for i := range daySlots {
			daySlots[i].Release()
		}
		for i := range unitSlots {
			unitSlots[i].Release()
		}
		styleCache.clear()
		body = ui.Element{}
	})

	focusedDaySlot := func() int {
		for i := range daySlots {
			slot := &daySlots[i]
			if ui.Untrack(func() bool { return slot.Focused() }) {
				return i
			}
		}
		return -1
	}
	focusedUnitSlot := func() int {
		for i := range unitSlots {
			slot := &unitSlots[i]
			if ui.Untrack(func() bool { return slot.Focused() }) {
				return i
			}
		}
		return -1
	}

	hoverSlotSig := ui.NewSignal(-1).OwnedWrite()
	focusedDaySlotSig := ui.NewSignal(-1).OwnedWrite()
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
			state.bumpNav()
		}
	})
	mount.ObserveInput(body, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown && (state.nav.KeyNav || state.nav.PointerAnchorOK) {
			state.nav.ClearTransient()
			state.bumpNav()
		}
	})

	gridMemo := buildCalendarGridMemo(ctx, state, valueMemo, chosenDaysMemo, o, fixedFirst, readTodayDay, effDis, winHidden, focusedDaySlot, focusedUnitSlot)
	calMemo := buildCalendarNavMemo(gridMemo, state, o.ReadOnly, rtlReader, body)
	previewMemo := buildCalendarPreviewMemo(calMemo, hoverSlotSig, focusedDaySlotSig)

	pick := func(d time.Time) bool {
		sn := calMemo.Peek()
		g := sn.grid
		if g == nil || g.state == nil || g.disabled {
			return false
		}
		civil := calendarcore.Civil(d)
		outsideWindow := g.dayGrid &&
			(calendarcore.DateNumber(civil) < calendarcore.DateNumber(g.navMonth) ||
				calendarcore.DateNumber(civil) >= calendarcore.DateNumber(calendarcore.ShiftMonth(g.navMonth, g.months)))
		applyCursor := func() {
			g.state.nav.SetCursor(civil)
			if outsideWindow {
				g.state.nav.Month = calendarcore.MonthStart(civil)
				g.state.nav.Focus = true
				g.state.bump()
			} else {
				g.state.bumpNav()
			}
		}
		if sn.readOnly || effDis.Peek() || readers.PeekBool(o.ReadOnly) {
			applyCursor()
			return false
		}
		next, ok := calendarcore.TryPick(g.val, civil, calendarcore.Mode(g.mode), g.cons, g.first)
		if !ok {
			applyCursor()
			return false
		}
		if onPick != nil {
			if !onPick(fromCoreValue(next), civil) || !*alive {
				return false
			}
		}
		applyCursor()
		return *alive
	}

	mountCalendarMonths(
		ctx,
		body,
		tokens,
		tokenStamp,
		&styleCache,
		gridMemo,
		calMemo,
		previewMemo,
		hoverSlotSig,
		focusedDaySlotSig,
		&daySlots,
		&unitSlots,
		stickyHeader,
		o.ReadOnly,
		func() uint64 { return readOnlyEpoch },
		sampleLiveToday,
		o.Constraints,
		fixedFirst,
		pick,
		anchorPointer,
	)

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

	bindCalendarFocus(state, gridMemo, calMemo, &readOnlyEpoch, &daySlots, &unitSlots)
	return root, previewMemo
}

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
	focusedUnitSlot func() int,
) *ui.Memo[*calendarGridSnap] {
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
		coreMode := calendarcore.Mode(o.Mode)
		val := toCoreValue(*valueMemo.Get())
		var chosenDays map[int]struct{}
		if chosenDaysMemo != nil {
			chosenDays = chosenDaysMemo.Get()
		}
		cons := toCoreConstraints(readConstraints(o.Constraints))
		first := calendarFirst(c, fixedFirst)
		disabled := effDis.Get()
		hidden := winHidden.Get()

		var visibleWidth float32
		if twoMonthFit.Get() {
			visibleWidth = calendarcore.TwoMonthMinWidth
		}
		windowMonths := calendarcore.VisibleMonths(o.Months, visibleWidth, coreMode, false)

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

		// A focused heading represents its month when the grid contracts.
		if windowMonths == 1 && header.secondTitle.Valid() {
			switch {
			case ui.Untrack(header.secondTitle.Element().Focused):
				state.nav.SetCursor(ShiftMonth(state.nav.Month, 1))
			case ui.Untrack(header.title.Element().Focused):
				state.nav.SetCursor(state.nav.Month)
			}
		}
		state.nav.Sync(val, today, coreMode, windowMonths)
		state.nav.RecoverFocusCursor(coreMode, val, cons, first)
		state.labels.setLocale(locale)

		months := calendarcore.VisibleMonths(o.Months, visibleWidth, coreMode, state.nav.Zoom)
		dayGrid := calendarcore.IsDayGrid(coreMode, state.nav.Zoom)
		g.months = months
		g.dayGrid = dayGrid
		g.zoom = state.nav.Zoom

		if disabled || hidden {
			state.nav.ClearTransient()
		}

		if dayGrid {
			calendarcore.BuildDayGrid(state.nav.Month, months, coreMode, val, cons, first, &g.grid)
			hasFocusedDay := func() bool { return focusedDaySlot() >= 0 }
			if !disabled {
				next, moved := g.grid.EnsureVisibleCursor(state.nav.Cursor, state.nav.Month, coreMode, val, cons, first)
				state.nav.ApplyVisibleCursor(next, moved, hasFocusedDay)
			}
			todayNum := calendarcore.DateNumber(today)
			for m := range months {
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
			if !disabled {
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
		} else {
			state.nav.EnterUnitView()
			calendarcore.BuildUnitGrid(state.nav.Month, today, coreMode, state.nav.Zoom, val, cons, first, &g.unitGrid)
			hasFocusedUnit := func() bool { return focusedUnitSlot() >= 0 }
			state.nav.ApplyClampedUnitCursor(g.unitGrid.Count, &g.unitGrid.Enabled, hasFocusedUnit)
			if !disabled {
				if fUnit := focusedUnitSlot(); fUnit >= 0 && fUnit != state.nav.UnitCursor &&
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
	hoverSlotSig *ui.Signal[int],
	focusedDaySlotSig *ui.Signal[int],
) ui.Reader[calendarcore.PreviewState] {
	return readers.MemoFunc(func() calendarcore.PreviewState {
		sn := calMemo.Get()
		g := sn.grid
		if g == nil || g.state == nil || g.mode == Multiple {
			return calendarcore.PreviewState{}
		}
		var candidate time.Time
		if calendarcore.IsPickingRangeEnd(g.dayGrid, calendarcore.Mode(g.mode), g.disabled, sn.readOnly, g.val) && g.rangeStartAllowed {
			if sn.keyNav {
				if focusedDaySlotSig.Get() >= 0 {
					candidate = g.grid.KeyPreviewCandidate(sn.cursor, calendarcore.Mode(g.mode), g.val, g.cons, g.first)
				}
			} else {
				hs := hoverSlotSig.Get()
				if hs >= 0 && hs < g.months*calendarcore.SlotsPerMonth && !g.grid.Hidden[hs] && g.grid.Allowed[hs] {
					candidate = g.grid.Days[hs]
				}
			}
		}
		return calendarcore.ResolvePreview(g.val, candidate)
	}, func(a, b calendarcore.PreviewState) bool { return a == b })
}

func mountCalendarMonths(
	ctx weak.Pointer[ui.Context],
	body ui.Element,
	tokens ui.Reader[*theme.Tokens],
	tokenStamp ui.Reader[uint64],
	styleCache *calendarCellStyleCache,
	gridMemo ui.Reader[*calendarGridSnap],
	calMemo ui.Reader[calendarViewSnap],
	previewMemo ui.Reader[calendarcore.PreviewState],
	hoverSlotSig *ui.Signal[int],
	focusedDaySlotSig *ui.Signal[int],
	daySlots *[calendarcore.MaxDaySlots]handlepool.Slot,
	unitSlots *[calendarcore.MaxUnitCells]handlepool.Slot,
	stickyHeader bool,
	readOnlyProp prop.Bool,
	readOnlyEpoch func() uint64,
	sampleLiveToday func() time.Time,
	constraintsFn func() DateConstraints,
	fixedFirst *time.Weekday,
	pick func(time.Time) bool,
	anchorPointer func(*State),
) {
	monthIndices := ui.NewMemoFunc(func() []int {
		g := gridMemo.Get()
		if g == nil || g.months <= 0 {
			return nil
		}
		if g.months == 2 {
			return []int{0, 1}
		}
		return []int{0}
	}, slices.Equal)
	isDayGrid := ui.NewMemo(func() bool {
		g := gridMemo.Get()
		return g != nil && g.dayGrid
	})

	pulse := choiceface.NewCellPulse(body)
	var pageEpoch uint64
	readers.WatchUint64(func() uint64 {
		g := gridMemo.Get()
		if g == nil || !g.dayGrid {
			return 0
		}
		return uint64(calendarcore.DateNumber(g.navMonth))
	}, func(_, _ uint64) {
		pageEpoch++
		pulse.Play(ui.Element{})
	})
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
						buildCalendarHeader(ctx, tokens, gridMemo, calMemo, monthIdx, sampleLiveToday, constraintsFn, fixedFirst, readOnlyProp, pick, anchorPointer)
						ui.Show(isDayGrid, func() {
							ui.Row().Children(func() {
								for j := range 7 {
									colIdx := j
									ui.Text(func() string {
										g := gridMemo.Get()
										if g == nil {
											return ""
										}
										return g.weekNames[(int(g.first)+colIdx)%7]
									}).
										BaseStyle(calendarWeekdayBase).
										Role(ui.RoleColumnHeader).
										Style(paintutil.SecondaryCaption(tokens))
								}
							})
						})
					})

					ui.Show(isDayGrid, func() {
						mountCalendarDayGrid(pulse, styleCache, tokens, tokenStamp, calMemo, previewMemo, hoverSlotSig, focusedDaySlotSig, daySlots, monthIdx, readOnlyProp, readOnlyEpoch, &pageEpoch, pick, anchorPointer)
					}, func() {
						if monthIdx == 0 {
							buildCalendarUnits(tokens, tokenStamp, calMemo, unitSlots, readOnlyProp, readOnlyEpoch, pick, anchorPointer)
						}
					})
				})
			})
		})
	})
}

func mountCalendarDayGrid(
	pulse *choiceface.CellPulse,
	styleCache *calendarCellStyleCache,
	tokens ui.Reader[*theme.Tokens],
	tokenStamp ui.Reader[uint64],
	calMemo ui.Reader[calendarViewSnap],
	previewMemo ui.Reader[calendarcore.PreviewState],
	hoverSlotSig *ui.Signal[int],
	focusedDaySlotSig *ui.Signal[int],
	daySlots *[calendarcore.MaxDaySlots]handlepool.Slot,
	monthIdx int,
	readOnlyProp prop.Bool,
	readOnlyEpoch func() uint64,
	pageEpoch *uint64,
	pick func(time.Time) bool,
	anchorPointer func(*State),
) {
	ui.OnCleanup(func() {
		base := monthIdx * calendarcore.SlotsPerMonth
		end := base + calendarcore.SlotsPerMonth
		if hs := hoverSlotSig.Peek(); hs >= base && hs < end {
			hoverSlotSig.Set(-1)
		}
		if fs := focusedDaySlotSig.Peek(); fs >= base && fs < end {
			focusedDaySlotSig.Set(-1)
		}
	})

	ui.Column().BaseStyle(calendarWeeksColBase).Children(func() {
		for row := range calendarcore.DayRows {
			ui.Row().Role(ui.RoleRow).Children(func() {
				for col := range 7 {
					slot := monthIdx*calendarcore.SlotsPerMonth + row*7 + col
					colIdx := col
					cellSnapMemo := readers.MemoFunc(func() calendarCellSnap {
						sn := calMemo.Get()
						g := sn.grid
						if g == nil || !g.dayGrid || monthIdx >= g.months || g.grid.Hidden[slot] {
							return calendarCellSnap{hidden: true, col: colIdx}
						}
						day := g.grid.Days[slot]
						monthMatch := day.Month() == g.monthMonths[monthIdx]
						disabled := !g.grid.Allowed[slot] || g.disabled
						var preview calendarcore.PreviewState
						if g.mode == Range || g.mode == Week {
							preview = previewMemo.Get()
						}
						role, previewStart := calendarcore.ResolveCellRole(g.val, day, g.selected[slot], preview)
						stop := calendarcore.SameDate(day, sn.cursor) && monthMatch
						return calendarCellSnap{
							dateNum:      calendarcore.DateNumber(day),
							text:         g.dayNumbers[slot],
							label:        g.dayLabels[slot],
							role:         role,
							multiple:     g.mode == Multiple,
							previewStart: previewStart,
							today:        g.isToday[slot],
							outside:      !monthMatch,
							disabled:     disabled,
							readOnly:     sn.readOnly,
							keyNav:       sn.keyNav,
							stop:         stop,
							col:          colIdx,
							rtl:          sn.rtl,
						}
					}, func(a, b calendarCellSnap) bool { return a == b })

					captureTarget := func() func() bool {
						sn := calMemo.Peek()
						g := sn.grid
						if g == nil || g.state == nil || !g.dayGrid || g.disabled || g.grid.Hidden[slot] || !g.grid.Allowed[slot] {
							return func() bool { return false }
						}
						dayNum := calendarcore.DateNumber(g.grid.Days[slot])
						mode := g.mode
						first := g.first
						wasSelected := g.selected[slot]
						startNum := calendarcore.DateNumber(g.val.Start)
						endNum := calendarcore.DateNumber(g.val.End)
						rangeStartAllowed := g.rangeStartAllowed
						pressedRO := sn.readOnly || readers.PeekBool(readOnlyProp)
						epoch, page := readOnlyEpoch(), *pageEpoch
						return func() bool {
							cur := calMemo.Peek()
							cg := cur.grid
							if cg == nil || cg.state != g.state || !cg.dayGrid || cg.disabled || cg.grid.Hidden[slot] || !cg.grid.Allowed[slot] {
								return false
							}
							if page != *pageEpoch || cg.mode != mode || calendarcore.DateNumber(cg.grid.Days[slot]) != dayNum {
								return false
							}
							switch mode {
							case Multiple:
								if cg.selected[slot] != wasSelected {
									return false
								}
							case Range:
								if calendarcore.DateNumber(cg.val.Start) != startNum ||
									calendarcore.DateNumber(cg.val.End) != endNum ||
									cg.rangeStartAllowed != rangeStartAllowed {
									return false
								}
							case Week:
								if cg.first != first {
									return false
								}
							}
							curRO := cur.readOnly || readers.PeekBool(readOnlyProp)
							if pressedRO {
								return curRO
							}
							return !curRO && readOnlyEpoch() == epoch
						}
					}

					cell := buildCalendarCell(
						pulse,
						styleCache,
						tokens,
						tokenStamp,
						cellSnapMemo,
						func(over bool) {
							if over {
								hoverSlotSig.Set(slot)
							} else if hoverSlotSig.Peek() == slot {
								hoverSlotSig.Set(-1)
							}
						},
						captureTarget,
						func() {
							sn := calMemo.Peek()
							g := sn.grid
							if g == nil || g.state == nil || !g.dayGrid || g.grid.Hidden[slot] || g.disabled {
								return
							}
							pick(g.grid.Days[slot])
						},
					)
					cell.OnFocus(func(focused bool) {
						if focused {
							focusedDaySlotSig.Set(slot)
							if ui.Untrack(cell.FocusVisible) {
								if g := calMemo.Peek().grid; g != nil && g.state != nil && !g.state.nav.KeyNav {
									g.state.nav.EnterKeyNav()
									if anchorPointer != nil {
										anchorPointer(g.state)
									}
									g.state.bumpNav()
								}
							}
						} else if focusedDaySlotSig.Peek() == slot {
							focusedDaySlotSig.Set(-1)
						}
					})
					daySlots[slot].Bind(cell)
					bindCalendarDayKeys(cell, calMemo, slot, anchorPointer)
				}
			})
		}
	})
}

func bindCalendarFocus(
	state *State,
	gridMemo ui.Reader[*calendarGridSnap],
	calMemo ui.Reader[calendarViewSnap],
	readOnlyEpoch *uint64,
	daySlots *[calendarcore.MaxDaySlots]handlepool.Slot,
	unitSlots *[calendarcore.MaxUnitCells]handlepool.Slot,
) {
	readers.WatchUint64(func() uint64 {
		g := gridMemo.Get()
		sn := calMemo.Get()
		h := stampInit()
		if g != nil {
			h = stampUint64(h, g.seq)
		}
		h = stampUint64(h, state.navVersion())
		h <<= 1
		if sn.readOnly {
			h |= 1
		}
		return h
	}, func(cur, prev uint64) {
		if cur&1 != 0 && prev&1 == 0 {
			*readOnlyEpoch++
		}
		g := gridMemo.Peek()
		if g == nil || g.state == nil {
			return
		}
		g.state.syncZoom()
		if g.disabled {
			return
		}
		if g.dayGrid {
			if !g.state.nav.ConsumeDayFocus() {
				return
			}
			cursor := g.state.nav.Cursor
			for m := range g.months {
				base := m * calendarcore.SlotsPerMonth
				for i := range calendarcore.SlotsPerMonth {
					slot := base + i
					if g.grid.Hidden[slot] || !g.grid.Allowed[slot] {
						continue
					}
					day := g.grid.Days[slot]
					if calendarcore.SameDate(day, cursor) && day.Month() == g.monthMonths[m] {
						opts := ui.FocusOptions{FocusVisible: g.state.nav.KeyNav}
						if !daySlots[slot].Focus(opts) {
							daySlots[slot].RequestFocus(opts)
						}
						return
					}
				}
			}
			g.header.title.Focus()
		} else {
			idx := g.state.nav.UnitCursor
			if idx >= 0 && idx < calendarcore.MaxUnitCells && g.state.nav.ConsumeUnitFocus(idx) {
				opts := ui.FocusOptions{FocusVisible: g.state.nav.KeyNav}
				target := &unitSlots[idx]
				if !g.unitGrid.Enabled[idx] {
					switch {
					case g.canStepPage(-1):
						target = &g.header.previous
					case g.canStepPage(1):
						target = &g.header.next
					default:
						target = &g.header.title
						opts.FocusVisible = true
					}
				}
				if !target.Focus(opts) {
					target.RequestFocus(opts)
				}
			}
		}
	})
}
