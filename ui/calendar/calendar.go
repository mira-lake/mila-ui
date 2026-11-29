package calendar

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"time"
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
	return civil(today)
}
func calendarFirst(c *ui.Context, first *time.Weekday) time.Weekday {
	if first != nil && *first >= 0 && *first <= 6 {
		return *first
	}
	return c.Region().FirstWeekday
}

// Calendar draws one or two months, or a month/quarter/year unit grid. Native
// ButtonBase owns activation, focus, disabled state and accessibility. The
// shared date navigation adds arrows, week Home/End, PageUp/Down and Shift+Page
// for years without changing the selection. Enter/Space selects. No host I/O.
func Calendar(c *ui.Context, s *State, o Options) ui.Element {
	tok := theme.TokensFor(c.Theme())
	today := calendarToday(c, o.Today)
	s.sync(o.Value, today, o.Mode)
	first := calendarFirst(c, o.WeekStartsOn)
	if !calendarAllows(o, first, s.cursor) && s.focus {
		d := s.cursor
		if !o.Constraints.Min.IsZero() && dateNumber(d) < dateNumber(o.Constraints.Min) {
			d = civil(o.Constraints.Min)
		}
		if !o.Constraints.Max.IsZero() && dateNumber(d) > dateNumber(o.Constraints.Max) {
			d = civil(o.Constraints.Max)
		}
		for n := 0; n < 366; n++ {
			if calendarAllows(o, first, d) {
				s.cursor = d
				s.month = monthStart(d)
				break
			}
			d = addCivilDays(d, 1)
		}
	}
	s.labels.setLocale(c.Locale())
	months := 1
	w, _ := c.Size()
	if o.Months == 2 && w >= 700 && o.Mode < CalendarMonth && !s.zoom {
		months = 2
	}
	if o.Mode < CalendarMonth && !s.zoom && !o.Disabled {
		end := ShiftMonth(s.month, months)
		visible := func(d time.Time) bool {
			return dateNumber(d) >= dateNumber(s.month) && dateNumber(d) < dateNumber(end)
		}
		if !visible(s.cursor) || !calendarAllows(o, first, s.cursor) {
			d := s.cursor
			for range dateDays(s.month, end) - 1 {
				if !visible(d) {
					d = s.month
				}
				if calendarAllows(o, first, d) {
					s.cursor = civil(d)
					for i := range s.days {
						s.focus = s.focus || s.days[i].Focused(c)
					}
					break
				}
				d = addCivilDays(d, 1)
			}
		}
	}
	pick := func(d time.Time) {
		if o.Disabled || o.ReadOnly {
			return
		}
		next := nextCalendarValue(o.Value, d, o.Mode, first)
		valid := o.Constraints.allows(d)
		if o.Mode != CalendarMultiple && !next.End.IsZero() {
			valid = o.Constraints.AllowsRange(next.DateRange)
		}
		if !valid {
			return
		}
		s.cursor = civil(d)
		if o.OnChange != nil {
			o.OnChange(next)
		}
	}
	root := ui.Column(c).Role(ui.RoleTable).MinWidth(0).Gap(theme.SpaceControl).Label(o.Label).Disabled(o.Disabled)
	root.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceSection).Children(func() {
			for m := range months {
				c.Key(m)
				ui.Column(c).Width(280).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
					month := ShiftMonth(s.month, m)
					calendarHeader(c, s, o, month, m, months, pick)
					if o.Mode >= CalendarMonth || s.zoom {
						calendarUnits(c, s, o, month, pick)
						return
					}
					names := s.labels.week
					ui.Row(c).Children(func() {
						for j := range 7 {
							ui.Text(c, names[(int(first)+j)%7]).Width(40).MinWidth(0).Height(28).TextAlign(ui.Center).FontSize(theme.FontCaption).TextColor(tok.Text.Secondary).Role(ui.RoleColumnHeader)
						}
					})
					start := addCivilDays(month, -weekOffset(month, first))
					for row := range 6 {
						c.Key(row)
						ui.Row(c).Role(ui.RoleRow).Children(func() {
							for col := range 7 {
								slot := m*42 + row*7 + col
								day := addCivilDays(start, row*7+col)
								c.Key(col)
								if months == 2 && day.Month() != month.Month() {
									ui.Box(c).Size(40, 36).MinWidth(0)
									continue
								}
								disabled := !calendarAllows(o, first, day)
								selected := chosenDate(o.Value, day, o.Mode)
								inside := !o.Value.End.IsZero() && dateNumber(day) >= dateNumber(o.Value.Start) && dateNumber(day) <= dateNumber(o.Value.End)
								// A single calendar shows adjacent dates. Two-month views omit
								// duplicates, and only the cursor is a native Tab stop.
								stop := sameDate(day, s.cursor) && day.Month() == month.Month()
								number, label := s.labels.dayText(slot, day)
								cell := calendarCell(c, tok, number, label, selected, inside, sameDate(day, today), day.Month() != month.Month(), disabled || o.Disabled, o.ReadOnly).
									Bind(&s.days[slot]).TabStop(stop)
								if s.focus && stop && !disabled {
									s.days[slot].Focus(c)
									s.focus = false
								}
								cell.OnClick(func() { s.cursor = day; pick(day) })
								calendarKeys(cell, s, day, o, first, horizontalStep(c))
							}
						})
					}
				})
			}
		})
	})
	return root
}

func calendarCell(c *ui.Context, tok theme.Tokens, text, label string, selected, inside, today, outside, disabled, readOnly bool) ui.Element {
	b := ui.ButtonBase(c).Size(40, 36).MinWidth(0).Shrink(1).Padding(0).Center().Radius(c.Theme().Radius).Label(label).AccessSelected(selected || inside).Disabled(disabled).ReadOnly(readOnly)
	tok.ConfigureFocusRing(b, false)
	fg, bg := tok.Text.Primary, ui.Transparent
	switch {
	case b.IsDisabled():
		fg = tok.Text.Tertiary
	case selected || inside:
		bg = calendarSelectionFace(tok, b, readOnly)
		if selected {
			b.Border(1, tok.Selection.Border)
		} else {
			b.Radius(0)
			// OLED's selected rest face is black. Join the range between
			// endpoints with two rules so its middle remains visible.
			if tok.Mode == theme.AppearanceBlack || tok.HighContrast {
				b.BorderColor(tok.Selection.Border).BorderWidth(1, 0, 1, 0)
			}
		}
	default:
		if outside {
			fg = tok.Text.Tertiary
		}
		if !readOnly {
			switch {
			case b.Pressed():
				bg = tok.Surface.Pressed
			case b.Hovered():
				bg = tok.Surface.Hover
			}
		}
	}
	b.Background(bg).TextColor(fg)
	if today && !selected {
		b.Border(1, tok.Selection.Mark)
	}
	b.Children(func() { ui.Text(c, text).FontSize(theme.FontBody).FontWeight(500).FontFeatures("tnum").TextColor(fg) })
	return b
}
func calendarSelectionFace(tok theme.Tokens, cell ui.Element, readOnly bool) ui.Color {
	switch {
	case !readOnly && cell.Pressed():
		return tok.Selection.SurfacePressed
	case !readOnly && cell.Hovered():
		return tok.Selection.SurfaceHover
	default:
		return tok.Selection.Surface
	}
}

func calendarHeader(c *ui.Context, s *State, o Options, month time.Time, index, months int, pick func(time.Time)) {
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
			c.Key(key)
			button.Button(c, label, button.Options{Icon: icon, Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}}).Disabled(o.Disabled).OnClick(func() {
				n := delta
				if o.Mode == CalendarYear {
					n *= 144
				} else if o.Mode >= CalendarMonth || s.zoom {
					n *= 12
				}
				s.cursor = ShiftMonth(s.cursor, n)
				s.month = ShiftMonth(s.month, n)
			})
		}
		var title string
		switch {
		case o.Mode == CalendarYear:
			base := yearGridStart(month.Year())
			title = fmt.Sprintf("%d – %d", base, base+11)
		case o.Mode >= CalendarMonth || s.zoom:
			title = fmt.Sprint(month.Year())
		default:
			title = s.labels.monthTitle(index, month)
		}
		c.Key("heading")
		if o.Mode >= CalendarMonth {
			ui.Text(c, title).Grow(1).FontSize(theme.FontBody).FontWeight(600)
		} else {
			heading := button.Button(c, title, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: o.Disabled}}).Shrink(1).MinWidth(0).Justify(ui.Start).Padding(0)
			calendarHeaderText(c, heading).OnClick(func() {
				s.zoom = !s.zoom
				if s.zoom {
					s.month = month
					if !sameDate(monthStart(s.cursor), month) {
						s.cursor = month
					}
					s.unitCursor = int(month.Month()) - 1
					s.unitFocus = true
				}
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
		tok := theme.TokensFor(c.Theme())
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
	today := calendarToday(c, o.Today)
	first := calendarFirst(c, o.WeekStartsOn)
	key := "Today"
	switch o.Mode {
	case CalendarWeek:
		key = "ThisWeek"
	case CalendarMonth:
		key = "ThisMonth"
	case CalendarQuarter:
		key = "ThisQuarter"
	case CalendarYear:
		key = "ThisYear"
	case CalendarMultiple, CalendarRange:
		key = "BackToToday"
	}
	navigate := o.Mode == CalendarMultiple || o.Mode == CalendarRange
	disabled := o.Disabled
	if navigate {
		// The current day is already visible anywhere in the normalized month
		// pair. Keep a stable, disabled action rather than a no-effect jump.
		disabled = disabled || !s.zoom && dateNumber(today) >= dateNumber(s.month) && dateNumber(today) < dateNumber(ShiftMonth(s.month, months))
	} else {
		disabled = disabled || o.ReadOnly || !o.Constraints.AllowsRange(dateUnit(today, o.Mode, first))
	}
	c.Key("today")
	action := button.Button(c, calendarText(c, key), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: disabled}}).FontSize(theme.FontCaption).Padding(0, theme.SpaceMicro).TextColor(theme.TokensFor(c.Theme()).Text.Muted)
	calendarHeaderText(c, action).OnClick(func() {
		if !navigate {
			pick(today)
		}
		s.cursor = today
		s.month = monthStart(today)
		s.zoom = false
		s.focus = calendarAllows(o, first, today)
		s.unitCursor = calendarUnitIndex(today, o.Mode)
	})
}

func calendarAllows(o Options, first time.Weekday, day time.Time) bool {
	if !o.Constraints.allows(day) {
		return false
	}
	if o.Mode == CalendarRange && !o.Value.Start.IsZero() && o.Value.End.IsZero() {
		return o.Constraints.AllowsRange(orderedRange(o.Value.Start, day))
	}
	if o.Mode == CalendarWeek {
		return o.Constraints.AllowsRange(dateUnit(day, o.Mode, first))
	}
	return true
}

func horizontalStep(c *ui.Context) int {
	if c.Direction() == ui.RightToLeft {
		return -1
	}
	return 1
}

func calendarKeys(b ui.Element, s *State, day time.Time, o Options, first time.Weekday, right int) {
	move := func(d time.Time) {
		// Disabled buttons cannot receive focus. Find a valid nearby day in the
		// direction of travel, bounded to a year; an empty window leaves focus put.
		direction := 1
		if dateNumber(d) < dateNumber(day) {
			direction = -1
		}
		for tries := 0; !calendarAllows(o, first, d); tries++ {
			if tries >= 366 {
				return
			}
			d = addCivilDays(d, direction)
		}
		s.cursor = civil(d)
		s.month = monthStart(d)
		s.focus = true
	}
	for _, k := range [...]struct {
		key ui.Key
		n   int
	}{{ui.KeyLeft, -right}, {ui.KeyRight, right}, {ui.KeyUp, -7}, {ui.KeyDown, 7}} {
		b.OnShortcut(0, k.key, func() { move(addCivilDays(day, k.n)) })
	}
	b.OnShortcut(0, ui.KeyHome, func() { move(addCivilDays(day, -weekOffset(day, first))) })
	b.OnShortcut(0, ui.KeyEnd, func() { move(addCivilDays(day, 6-weekOffset(day, first))) })
	b.OnShortcut(0, ui.KeyPageUp, func() { move(ShiftMonth(day, -1)) })
	b.OnShortcut(0, ui.KeyPageDown, func() { move(ShiftMonth(day, 1)) })
	b.OnShortcut(ui.Shift, ui.KeyPageUp, func() { move(ShiftMonth(day, -12)) })
	b.OnShortcut(ui.Shift, ui.KeyPageDown, func() { move(ShiftMonth(day, 12)) })
}
func calendarUnits(c *ui.Context, s *State, o Options, month time.Time, pick func(time.Time)) {
	if s.focus {
		s.unitFocus = true
		s.focus = false
	}
	right := horizontalStep(c)
	count, columns := 12, 3
	if o.Mode == CalendarQuarter {
		count, columns = 4, 2
	}
	unit := o.Mode
	if s.zoom {
		unit = CalendarMonth
	}
	first := calendarFirst(c, o.WeekStartsOn)
	// This build's enabled units also choose the roving stop. Never retain a
	// predicate result across builds: callers may change its captured inputs.
	var dates [12]time.Time
	var enabled [12]bool
	for n := range count {
		dates[n] = calendarUnitDate(month, n, o.Mode)
		enabled[n] = s.zoom || o.Constraints.AllowsRange(dateUnit(dates[n], unit, first))
	}
	s.unitCursor = (s.unitCursor%count + count) % count
	if !enabled[s.unitCursor] {
		for offset := 1; offset <= count; offset++ {
			at := (s.unitCursor + offset) % count
			if enabled[at] {
				s.unitCursor = at
				for i := range s.units {
					s.unitFocus = s.unitFocus || s.units[i].Focused(c)
				}
				break
			}
		}
	}
	names := s.labels.months
	tok := theme.TokensFor(c.Theme())
	for row := 0; row < (count+columns-1)/columns; row++ {
		c.Key(row)
		ui.Row(c).Gap(theme.SpaceMicro).Children(func() {
			for col := range columns {
				n := row*columns + col
				if n >= count {
					break
				}
				d := dates[n]
				label := names[n]
				if o.Mode == CalendarYear {
					label = fmt.Sprint(d.Year())
				}
				if o.Mode == CalendarQuarter {
					label = fmt.Sprintf("Q%d", n+1)
				}
				r := dateUnit(d, unit, first)
				selected := !o.Value.Start.IsZero() && dateNumber(o.Value.Start) >= dateNumber(r.Start) && dateNumber(o.Value.Start) <= dateNumber(r.End)
				c.Key(col)
				b := button.Button(c, label, button.Options{Style: button.Style{Variant: button.Quiet, Disabled: o.Disabled || !enabled[n]}}).
					Width((280 - float32(columns-1)*theme.SpaceMicro) / float32(columns)).MinWidth(0).Shrink(1).Height(48).
					AccessSelected(selected).Bind(&s.units[n]).TabStop(n == s.unitCursor).ReadOnly(o.ReadOnly && !s.zoom)
				if selected && !b.IsDisabled() {
					b.Background(calendarSelectionFace(tok, b, o.ReadOnly && !s.zoom)).Border(1, tok.Selection.Border)
				}
				if s.unitFocus && n == s.unitCursor {
					s.units[n].Focus(c)
					s.unitFocus = false
				}
				for _, key := range [...]struct {
					k     ui.Key
					delta int
				}{{ui.KeyLeft, -right}, {ui.KeyRight, right}, {ui.KeyUp, -columns}, {ui.KeyDown, columns}} {
					b.OnShortcut(0, key.k, func() {
						for tries := 1; tries <= count; tries++ {
							at := (n + key.delta*tries + count*12) % count
							if enabled[at] {
								s.unitCursor = at
								s.unitFocus = true
								break
							}
						}
					})
				}
				for _, key := range [...]struct {
					k     ui.Key
					delta int
				}{{ui.KeyPageUp, -1}, {ui.KeyPageDown, 1}} {
					b.OnShortcut(0, key.k, func() {
						years := key.delta
						if o.Mode == CalendarYear {
							years *= 12
						}
						s.month = ShiftMonth(s.month, 12*years)
						s.unitFocus = true
					})
				}
				b.OnClick(func() {
					s.unitCursor = n
					if s.zoom {
						s.month = d
						s.cursor = d
						s.zoom = false
						s.focus = true
					} else {
						pick(d)
					}
				})
			}
		})
	}
}

func calendarUnitDate(month time.Time, n int, mode CalendarMode) time.Time {
	if mode == CalendarYear {
		return civilDate(yearGridStart(month.Year())+n, time.January, 1, month.Location())
	}
	if mode == CalendarQuarter {
		n *= 3
	}
	return civilDate(month.Year(), time.Month(n+1), 1, month.Location())
}
