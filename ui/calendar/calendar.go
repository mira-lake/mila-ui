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
	return root.OnKey(state.escapeZoom)
}

type calendarHover struct {
	slot int
	// Carry an active range preview from the day grid to the title.
	start, end, page time.Time
}

type calendarHeaderSlots struct {
	titleWidth                                [2]float32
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
	unitColumn        int
	pageMonth         time.Time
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
		calendarcore.CanStepPage(g.pageMonth, calendarcore.Mode(g.mode), g.zoom, g.cons, g.months, delta)
}

func (g *calendarGridSnap) showsDays(column int) bool {
	return g != nil && column < g.months && column != g.unitColumn
}

func (g *calendarGridSnap) daySlot(slot int) bool {
	return g.showsDays(slot/calendarcore.SlotsPerMonth) && !g.grid.Hidden[slot]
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

	root := ui.Column().Role(ui.RoleTable).KeepFocus().BaseStyle(calendarRootBase)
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
	var unitSlots [calendarcore.MaxVisibleMonths][calendarcore.MaxUnitCells]handlepool.Slot
	var body ui.Element
	mount.Bind(state, func(st *State) { st.nav.DismissDraft() })
	ui.OnCleanup(func() {
		for i := range daySlots {
			daySlots[i].Release()
		}
		for col := range unitSlots {
			for i := range unitSlots[col] {
				unitSlots[col][i].Release()
			}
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
	focusedUnitSlot := func(col int) int {
		for i := range unitSlots[col] {
			slot := &unitSlots[col][i]
			if ui.Untrack(func() bool { return slot.Focused() }) {
				return i
			}
		}
		return -1
	}

	hover := ui.NewSignal(calendarHover{slot: -1}).OwnedWrite()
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
			hover.Set(calendarHover{slot: -1})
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
	previewMemo := buildCalendarPreviewMemo(calMemo, hover, focusedDaySlotSig)

	pick := func(d time.Time) bool {
		sn := calMemo.Peek()
		g := sn.grid
		if g == nil || g.state == nil || g.disabled {
			return false
		}
		civil := calendarcore.Civil(d)
		outsideWindow := g.mode < Month &&
			(calendarcore.DateNumber(civil) < calendarcore.DateNumber(g.navMonth) ||
				calendarcore.DateNumber(civil) >= calendarcore.DateNumber(calendarcore.ShiftMonth(g.navMonth, g.months)))
		applyCursor := func() {
			if g.zoom {
				g.state.nav.CancelZoom()
			}
			g.state.nav.SetCursor(civil)
			if outsideWindow {
				g.state.nav.Month = calendarcore.MonthStart(civil)
				g.state.nav.Focus = true
			}
			if outsideWindow || g.zoom {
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
		hover,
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
			hover.Set(calendarHover{slot: -1})
		}
	})

	bindCalendarFocus(state, gridMemo, calMemo, &readOnlyEpoch, &daySlots, &unitSlots)
	return root, previewMemo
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
	hover *ui.Signal[calendarHover],
	focusedDaySlotSig *ui.Signal[int],
	daySlots *[calendarcore.MaxDaySlots]handlepool.Slot,
	unitSlots *[calendarcore.MaxVisibleMonths][calendarcore.MaxUnitCells]handlepool.Slot,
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
	pulse := choiceface.NewCellPulse(body)
	var pageEpoch uint64
	readers.WatchUint64(func() uint64 {
		g := gridMemo.Get()
		if g == nil || g.unitColumn >= 0 {
			return 0
		}
		return uint64(calendarcore.DateNumber(g.navMonth))
	}, func(page, _ uint64) {
		// A preview carried onto the title belongs to one zoom session.
		if page != 0 && !hover.Peek().end.IsZero() {
			hover.Set(calendarHover{slot: -1})
		}
		pageEpoch++
		pulse.Play(ui.Element{})
	})
	body.Children(func() {
		ui.Row().BaseStyle(calendarMonthsRowBase).Children(func() {
			ui.For(monthIndices.Get, func(m int) int { return m }, func(m int) {
				monthIdx := m
				isDayGrid := ui.NewMemo(func() bool { return gridMemo.Get().showsDays(monthIdx) })
				ui.Column().BaseStyle(calendarMonthColBase).Children(func() {
					var sticky ui.Element
					head := ui.Column().BaseStyle(calendarHeaderColBase)
					if stickyHeader {
						sticky = head
						head.Style(
							s.Position(s.Sticky),
							s.Top(0),
							s.Background(func() s.Color { return tokens.Get().Surface.OverlayOpaque }),
						)
					}
					head.Children(func() {
						buildCalendarHeader(ctx, tokens, gridMemo, calMemo, monthIdx, stickyHeader, sampleLiveToday, constraintsFn, fixedFirst, readOnlyProp, pick, anchorPointer)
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
						mountCalendarDayGrid(sticky, pulse, styleCache, tokens, tokenStamp, calMemo, previewMemo, hover, focusedDaySlotSig, daySlots, monthIdx, readOnlyProp, readOnlyEpoch, &pageEpoch, pick, anchorPointer)
					}, func() {
						buildCalendarUnits(sticky, tokens, tokenStamp, calMemo, &unitSlots[monthIdx], readOnlyProp, readOnlyEpoch, pick, anchorPointer)
					})
				})
			})
		})
	})
}

// The table keeps focus on inert presses. Only enabled targets receive
// pointer events and take focus, without scrolling under the pointer.
func focusOnPrimaryPress(el ui.Element) {
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 {
			el.Focus(ui.FocusOptions{NoRing: true, PreventScroll: true})
		}
	})
}

// Native focus scrolling considers the full viewport, including the
// portion covered by the sticky heading. Reveal that space above the cell.
func bindCalendarReveal(cell, sticky ui.Element) {
	if !sticky.Valid() {
		return
	}
	cell.OnFocus(func(focused bool) {
		if !focused || !ui.Untrack(cell.FocusVisible) {
			return
		}
		r, header := cell.Bounds(), sticky.Bounds()
		if r.H == 0 {
			// A newly mounted grid has no bounds until the next layout.
			cell.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.End, NearestContainer: true})
		} else if r.Y < header.Y+header.H {
			cell.Reveal(ui.Rect{Y: -header.H, W: r.W, H: r.H + header.H})
		}
	})
}

func mountCalendarDayGrid(
	sticky ui.Element,
	pulse *choiceface.CellPulse,
	styleCache *calendarCellStyleCache,
	tokens ui.Reader[*theme.Tokens],
	tokenStamp ui.Reader[uint64],
	calMemo ui.Reader[calendarViewSnap],
	previewMemo ui.Reader[calendarcore.PreviewState],
	hover *ui.Signal[calendarHover],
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
		if hs := hover.Peek().slot; hs >= base && hs < end {
			hover.Set(calendarHover{slot: -1})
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
						if !g.daySlot(slot) {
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
						stop := !g.zoom && calendarcore.SameDate(day, sn.cursor) && monthMatch
						return calendarCellSnap{
							dateNum:      calendarcore.DateNumber(day),
							text:         g.dayNumbers[slot],
							label:        g.dayLabels[slot],
							role:         role,
							multiple:     g.mode == Multiple,
							previewStart: previewStart,
							today:        g.isToday[slot],
							outside:      !monthMatch,
							subdued:      g.zoom,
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
						if g == nil || g.state == nil || !g.daySlot(slot) || g.disabled || !g.grid.Allowed[slot] {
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
							if cg == nil || cg.state != g.state || !cg.daySlot(slot) || cg.disabled || !cg.grid.Allowed[slot] {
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
								hover.Set(calendarHover{slot: slot})
							} else if hover.Peek().slot == slot {
								next := calendarHover{slot: -1}
								g := calMemo.Peek().grid
								if g.months == 2 && !g.zoom && g.mode == Range {
									next.start, next.end, next.page = g.val.Start, previewMemo.Peek().End, g.navMonth
								}
								hover.Set(next)
							}
						},
						captureTarget,
						func() {
							sn := calMemo.Peek()
							g := sn.grid
							if g == nil || g.state == nil || !g.daySlot(slot) || g.disabled {
								return
							}
							pick(g.grid.Days[slot])
						},
					)
					bindCalendarReveal(cell, sticky)
					focusOnPrimaryPress(cell)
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
	unitSlots *[calendarcore.MaxVisibleMonths][calendarcore.MaxUnitCells]handlepool.Slot,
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
		opts := ui.FocusOptions{FocusVisible: g.state.nav.KeyNav}
		target := &g.header.title
		if g.unitColumn < 0 {
			if !g.state.nav.ConsumeDayFocus() {
				return
			}
			cursor := g.state.nav.Cursor
			for slot := range g.months * calendarcore.SlotsPerMonth {
				if g.grid.Hidden[slot] || !g.grid.Allowed[slot] {
					continue
				}
				day := g.grid.Days[slot]
				if calendarcore.SameDate(day, cursor) && day.Month() == g.monthMonths[slot/calendarcore.SlotsPerMonth] {
					target = &daySlots[slot]
					break
				}
			}
		} else {
			idx := g.state.nav.UnitCursor
			if idx < 0 || idx >= calendarcore.MaxUnitCells || !g.state.nav.ConsumeUnitFocus(idx) {
				return
			}
			target = &unitSlots[g.unitColumn][idx]
			if !g.unitGrid.Enabled[idx] {
				target = g.pageFallback()
				opts.FocusVisible = opts.FocusVisible || target == &g.header.title
			}
		}
		if !target.Focus(opts) {
			target.RequestFocus(opts)
		}
	})
}
