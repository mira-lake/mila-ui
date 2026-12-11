package calendar

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures an inline shared calendar. Value and OnChange are
// caller-owned. Today is an optional deterministic local-day seed, otherwise
// the window clock is used. WeekStartsOn nil follows Context.Region.
type Options struct {
	Label              string
	Value              CalendarValue
	Mode               CalendarMode
	Constraints        DateConstraints
	Today              time.Time
	WeekStartsOn       *time.Weekday
	Months             int
	Disabled, ReadOnly bool

	// ShowToday adds a current-day/unit pick for single selection, or a
	// navigation-only Back to today action for multiple/range selection.
	ShowToday bool
	OnChange  func(CalendarValue)
}

func calendarText(c *ui.Context, key string) string { return i18n.Text(c, "calendar"+key, nil) }
func calendarToday(c *ui.Context, today time.Time) time.Time {
	if today.IsZero() {
		today = c.Now()
	}
	return calendarcore.Civil(today)
}
func calendarFirst(c *ui.Context, first *time.Weekday) time.Weekday {
	return calendarcore.FirstWeekday(first, c.Region().FirstWeekday)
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
// Passing a nil state returns an empty element.
func Calendar(c *ui.Context, s *State, o Options) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	return calendarView(c, s, o, ui.Color{})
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

func hasFocusedDay(c *ui.Context, s *State) bool {
	for i := range s.days {
		if s.days[i].Focused(c) {
			return true
		}
	}
	return false
}

func calendarView(c *ui.Context, s *State, o Options, stickyHeaderBg ui.Color) ui.Element {
	tok := theme.TokensOf(c)
	today := calendarToday(c, o.Today)
	mode := calendarcore.Mode(o.Mode)
	val := toCoreValue(o.Value)
	cons := toCoreConstraints(o.Constraints)
	s.nav.Sync(val, today, mode)
	first := calendarFirst(c, o.WeekStartsOn)
	s.nav.RecoverFocusCursor(mode, val, cons, first)
	s.labels.setLocale(c.Locale())
	w, _ := c.Size()
	months := calendarcore.VisibleMonths(o.Months, w, mode, s.nav.Zoom)
	dayGrid := calendarcore.IsDayGrid(mode, s.nav.Zoom)
	var grid calendarcore.DayGrid
	if dayGrid {
		calendarcore.BuildDayGrid(s.nav.Month, months, mode, val, cons, first, &grid)
	}
	if dayGrid && !o.Disabled {
		next, moved := grid.EnsureVisibleCursor(s.nav.Cursor, s.nav.Month, mode, val, cons, first)
		s.nav.ApplyVisibleCursor(next, moved, func() bool { return hasFocusedDay(c, s) })
	}
	pick := func(d time.Time) {
		if o.Disabled || o.ReadOnly {
			return
		}
		next, ok := calendarcore.TryPick(val, d, mode, cons, first)
		if !ok {
			return
		}
		s.nav.SetCursor(calendarcore.Civil(d))
		if o.OnChange != nil {
			o.OnChange(fromCoreValue(next))
		}
	}
	root := ui.Column(c).Role(ui.RoleTable).MinWidth(0).Gap(theme.SpaceControl).Label(o.Label).Disabled(o.Disabled)
	root.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			s.nav.ClearTransient()
		case ui.InputKeyDown:
			if isCalendarNavKey(ev.Key) {
				s.nav.EnterKeyNav()
			}
		}
	})
	if o.Disabled || c.WindowHidden() {
		s.nav.ClearTransient()
	} else {
		if s.nav.KeyNav && !s.nav.Focus && !s.nav.UnitFocus && !root.FocusWithin() {
			s.nav.ClearTransient()
		}
		if s.nav.KeyNav {
			if rb := root.LayoutBounds(); rb.W > 0 || rb.H > 0 {
				px, py, over := root.PointerPosition()
				wx, wy := root.LocalToWindow(px, py)
				s.nav.TrackPointer(wx, wy, over, toCoreRect(root.Bounds()))
			}
		}
	}

	var candidate time.Time
	if calendarcore.IsPickingRangeEnd(dayGrid, mode, o.Disabled, o.ReadOnly, val) {
		if s.nav.KeyNav {
			if s.nav.Focus || hasFocusedDay(c, s) {
				candidate = grid.KeyPreviewCandidate(s.nav.Cursor, mode, val, cons, first)
			}
		} else if root.Hovered() {
			if rb := root.LayoutBounds(); rb.W > 0 || rb.H > 0 {
				px, py, over := root.PointerPosition()
				if over {
					lx, ly := rb.X+px, rb.Y+py
					for m := range months {
						if s.headers[m].Bounds(c).Contains(lx, ly) {
							continue
						}
						base := m * calendarcore.SlotsPerMonth
						for i := range calendarcore.SlotsPerMonth {
							slot := base + i
							if grid.Hidden[slot] {
								continue
							}
							if s.days[slot].Bounds(c).Contains(lx, ly) {
								if grid.Allowed[slot] {
									candidate = grid.Days[slot]
								}
								break
							}
						}
						if !candidate.IsZero() {
							break
						}
					}
				}
			}
		}
	}
	preview := calendarcore.ResolvePreview(val, candidate)
	rtl := c.Direction() == ui.RightToLeft
	var keyEnv *calendarKeyEnv
	if dayGrid {
		keyEnv = &calendarKeyEnv{
			s:     s,
			mode:  mode,
			val:   val,
			cons:  cons,
			first: first,
			rtl:   rtl,
			days:  &grid.Days,
		}
	}

	root.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceSection).Children(func() {
			for m := range months {
				c.Key(m)
				ui.Column(c).Width(calendarMonthWidth).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
					month := ShiftMonth(s.nav.Month, m)
					head := ui.Column(c).FillWidth().Gap(theme.SpaceHairline).Bind(&s.headers[m])
					if stickyHeaderBg.A != 0 {
						head.Sticky().Top(0).Background(stickyHeaderBg)
					}
					head.Children(func() {
						calendarHeader(c, s, o, month, m, months, pick)
						if dayGrid {
							names := s.labels.week
							ui.Row(c).Children(func() {
								for j := range 7 {
									ui.Text(c, names[(int(first)+j)%7]).Width(calendarDayCellWidth).MinWidth(0).Height(theme.ControlHeightCompact).TextAlign(ui.Center).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).Role(ui.RoleColumnHeader)
								}
							})
						}
					})
					if !dayGrid {
						calendarUnits(c, s, o, month, today, pick)
						return
					}
					ui.Column(c).FillWidth().Gap(theme.SpaceHairline).Children(func() {
						for row := range calendarcore.DayRows {
							c.Key(row)
							ui.Row(c).Role(ui.RoleRow).Children(func() {
								for col := range 7 {
									slot := m*calendarcore.SlotsPerMonth + row*7 + col
									day := grid.Days[slot]
									c.Key(col)
									if grid.Hidden[slot] {
										ui.Box(c).Size(calendarDayCellWidth, calendarDayCellHeight).MinWidth(0)
										continue
									}
									disabled := !grid.Allowed[slot]
									selected := calendarcore.ChosenDate(val, day, mode)
									role, previewStart := calendarcore.ResolveCellRole(val, day, selected, preview)
									// A single calendar shows adjacent dates. Two-month views omit
									// duplicates, and only the cursor is a native Tab stop.
									stop := calendarcore.SameDate(day, s.nav.Cursor) && day.Month() == month.Month()
									number, label := s.labels.dayText(slot, day)
									cell := calendarCell(c, tok, number, label, calendarCellConfig{
										role:         role,
										previewStart: previewStart,
										today:        calendarcore.SameDate(day, today),
										outside:      day.Month() != month.Month(),
										disabled:     disabled || o.Disabled,
										readOnly:     o.ReadOnly,
										keyNav:       s.nav.KeyNav,
										col:          col,
										rtl:          rtl,
									}).Bind(&s.days[slot]).TabStop(stop)
									if stop && !disabled && s.nav.ConsumeDayFocus() {
										s.days[slot].Focus(c)
									}
									cell.OnClick(func() {
										d := keyEnv.days[slot]
										s.nav.SetCursor(d)
										pick(d)
									})
									calendarKeys(cell, keyEnv, slot)
								}
							})
						}
					})
				})
			}
		})
	})
	return root
}

func calendarHeader(c *ui.Context, s *State, o Options, month time.Time, index, months int, pick func(time.Time)) {
	tok := theme.TokensOf(c)
	mode := calendarcore.Mode(o.Mode)
	cons := toCoreConstraints(o.Constraints)
	ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
		arrow := func(back bool) {
			key, label, icon := "next", calendarText(c, "Next"), icons.ChevronRight()
			delta := 1
			if back {
				key, label, icon, delta = "previous", calendarText(c, "Previous"), icons.ChevronLeft(), -1
			}
			if c.Direction() == ui.RightToLeft {
				if back {
					icon = icons.ChevronRight()
				} else {
					icon = icons.ChevronLeft()
				}
			}
			disabled := o.Disabled || !calendarcore.CanStepPage(s.nav.Month, mode, s.nav.Zoom, cons, months, delta)
			c.Key(key)
			button.Button(c, label, button.Options{Icon: icon, Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, Disabled: disabled}}).OnClick(func() {
				if !disabled {
					s.nav.StepPage(mode, cons, months, delta)
				}
			})
		}
		var title string
		switch {
		case o.Mode == CalendarYear:
			base := calendarcore.YearGridStart(month.Year())
			title = fmt.Sprintf("%d – %d", base, base+11)
		case o.Mode >= CalendarMonth || s.nav.Zoom:
			title = fmt.Sprint(month.Year())
		default:
			title = s.labels.monthTitle(index, month)
		}
		c.Key("heading")
		if o.Mode >= CalendarMonth {
			ui.Text(c, title).Grow(1).FontSize(tok.Typography.Body).FontWeight(600)
		} else {
			heading := button.Button(c, title, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: o.Disabled}}).Shrink(1).MinWidth(0).Justify(ui.Start).Padding(0)
			calendarHeaderText(c, heading).OnClick(func() {
				s.nav.ToggleZoom(month)
			})
			ui.Box(c).MinWidth(0).Grow(1)
		}
		if index == months-1 {
			if o.ShowToday {
				calendarCurrentAction(c, s, o, months, pick)
			}
			arrow(true)
			arrow(false)
		}
	})
}

func calendarHeaderText(c *ui.Context, b ui.Element) ui.Element {
	// Text actions stay on the header surface; native focus rings remain intact.
	// The title's adjacent spacer owns flexible room, not its hit/hover region.
	b.Background(ui.Transparent)
	if !b.IsDisabled() {
		tok := theme.TokensOf(c)
		switch {
		case b.Pressed():
			b.TextColor(tok.Action.InlineHover)
		case b.Hovered():
			b.TextColor(tok.Action.InlineText)
		}
	}
	return b
}

func calendarCurrentAction(c *ui.Context, s *State, o Options, months int, pick func(time.Time)) {
	tok := theme.TokensOf(c)
	today := calendarToday(c, o.Today)
	first := calendarFirst(c, o.WeekStartsOn)
	mode := calendarcore.Mode(o.Mode)
	cons := toCoreConstraints(o.Constraints)
	val := toCoreValue(o.Value)
	key, navigate, disabled := calendarcore.CurrentActionSpec(mode, s.nav.Zoom, s.nav.Month, today, months, cons, first, o.Disabled, o.ReadOnly)
	c.Key("today")
	action := button.Button(c, calendarText(c, key), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: disabled}}).FontSize(tok.Typography.Caption).Padding(0, theme.SpaceMicro).TextColor(theme.TokensOf(c).Text.Muted)
	calendarHeaderText(c, action).OnClick(func() {
		if !navigate {
			pick(today)
		}
		s.nav.JumpToToday(today, mode, val, cons, first)
	})
}

func horizontalStep(c *ui.Context) int {
	if c.Direction() == ui.RightToLeft {
		return -1
	}
	return 1
}

type calendarKeyEnv struct {
	s     *State
	mode  calendarcore.Mode
	val   calendarcore.Value
	cons  calendarcore.Constraints
	first time.Weekday
	rtl   bool
	days  *[calendarcore.MaxDaySlots]time.Time
}

var calendarDayShortcuts = [...]struct {
	mods ui.Modifiers
	key  ui.Key
	nav  calendarcore.DayNavKey
}{
	{0, ui.KeyLeft, calendarcore.NavLeft},
	{0, ui.KeyRight, calendarcore.NavRight},
	{0, ui.KeyUp, calendarcore.NavUp},
	{0, ui.KeyDown, calendarcore.NavDown},
	{0, ui.KeyHome, calendarcore.NavHome},
	{0, ui.KeyEnd, calendarcore.NavEnd},
	{0, ui.KeyPageUp, calendarcore.NavPageUp},
	{0, ui.KeyPageDown, calendarcore.NavPageDown},
	{ui.Shift, ui.KeyPageUp, calendarcore.NavYearUp},
	{ui.Shift, ui.KeyPageDown, calendarcore.NavYearDown},
}

func calendarKeys(b ui.Element, env *calendarKeyEnv, slot int) {
	for _, sc := range calendarDayShortcuts {
		nav := sc.nav
		b.OnShortcut(sc.mods, sc.key, func() {
			env.s.nav.StepDayKey(env.days[slot], nav, env.first, env.rtl, env.mode, env.val, env.cons)
		})
	}
}
