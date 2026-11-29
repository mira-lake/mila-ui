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

const (
	calendarMonthWidth    float32 = 280
	calendarDayCellWidth  float32 = 40
	calendarDayCellHeight float32 = 34
	calendarUnitRowHeight float32 = 48
	calendarDayRows               = 6
)

func calendarContentHeight(mode CalendarMode, zoom bool) float32 {
	switch {
	case mode == CalendarQuarter && !zoom:
		return theme.ControlHeightSmall + 2*calendarUnitRowHeight + 2*theme.SpaceMicro
	case mode >= CalendarMonth || zoom:
		return theme.ControlHeightSmall + 4*calendarUnitRowHeight + 4*theme.SpaceMicro
	default:
		header := theme.ControlHeightSmall + theme.SpaceHairline + theme.ControlHeightCompact
		grid := float32(calendarDayRows)*calendarDayCellHeight + float32(calendarDayRows-1)*theme.SpaceHairline
		return header + theme.SpaceMicro + grid
	}
}

// Calendar draws one or two months, or a month/quarter/year unit grid. Native
// ButtonBase owns activation, focus, disabled state and accessibility. The
// shared date navigation adds arrows, week Home/End, PageUp/Down and Shift+Page
// for years without changing the selection. Enter/Space selects. No host I/O.
func Calendar(c *ui.Context, s *State, o Options) ui.Element {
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
	root.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			s.keyNav = false
			s.pointerAnchorOK = false
		case ui.InputKeyDown:
			if isCalendarNavKey(ev.Key) {
				s.enterKeyNav()
			}
		}
	})
	if o.Disabled || c.WindowHidden() {
		s.clearTransient()
	} else {
		if s.keyNav && !s.focus && !s.unitFocus && !root.FocusWithin() {
			s.keyNav = false
			s.pointerAnchorOK = false
		}
		if s.keyNav {
			if rb := root.LayoutBounds(); rb.W > 0 || rb.H > 0 {
				px, py, over := root.PointerPosition()
				wx, wy := root.LocalToWindow(px, py)
				rootBounds := root.Bounds()
				if !s.pointerAnchorOK {
					s.pointerAnchorX, s.pointerAnchorY = wx, wy
					s.pointerAnchorIn = over
					s.pointerRootBounds = rootBounds
					s.pointerAnchorOK = true
				} else {
					dx := wx - s.pointerAnchorX
					dy := wy - s.pointerAnchorY
					moved := dx > 0.25 || dx < -0.25 || dy > 0.25 || dy < -0.25
					enteredAtOrigin := !s.pointerAnchorIn && over && wx == 0 && wy == 0 && rootBounds == s.pointerRootBounds
					if moved || enteredAtOrigin {
						s.keyNav = false
						s.pointerAnchorOK = false
					} else {
						s.pointerAnchorIn = over
						s.pointerRootBounds = rootBounds
					}
				}
			}
		}
	}

	dayGrid := o.Mode < CalendarMonth && !s.zoom
	var slotDays [84]time.Time
	var slotHidden [84]bool
	var slotAllowed [84]bool
	if dayGrid {
		for m := range months {
			month := ShiftMonth(s.month, m)
			start := addCivilDays(month, -weekOffset(month, first))
			for row := range calendarDayRows {
				for col := range 7 {
					slot := m*42 + row*7 + col
					day := addCivilDays(start, row*7+col)
					slotDays[slot] = day
					if months == 2 && day.Month() != month.Month() {
						slotHidden[slot] = true
						continue
					}
					slotAllowed[slot] = calendarAllows(o, first, day)
				}
			}
		}
	}

	pickingEnd := dayGrid && o.Mode == CalendarRange && !o.Disabled && !o.ReadOnly && !o.Value.Start.IsZero() && o.Value.End.IsZero()
	var previewRange DateRange
	var previewEnd time.Time
	if pickingEnd {
		var candidate time.Time
		if s.keyNav {
			if s.focus || hasFocusedDay(c, s) {
				matched := false
				for slot := range months * 42 {
					if !slotHidden[slot] && sameDate(slotDays[slot], s.cursor) {
						matched = true
						if slotAllowed[slot] {
							candidate = slotDays[slot]
						}
						break
					}
				}
				if !matched && calendarAllows(o, first, s.cursor) {
					candidate = s.cursor
				}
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
						base := m * 42
						for i := range 42 {
							slot := base + i
							if slotHidden[slot] {
								continue
							}
							if s.days[slot].Bounds(c).Contains(lx, ly) {
								if slotAllowed[slot] {
									candidate = slotDays[slot]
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
		if !candidate.IsZero() && !sameDate(candidate, o.Value.Start) {
			previewEnd = candidate
			previewRange = orderedRange(o.Value.Start, candidate)
		}
	}

	confirmedSpan := !o.Value.End.IsZero() && dateNumber(o.Value.Start) < dateNumber(o.Value.End)
	previewSpan := !previewRange.End.IsZero() && dateNumber(previewRange.Start) < dateNumber(previewRange.End)
	rtl := c.Direction() == ui.RightToLeft

	root.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceSection).Children(func() {
			for m := range months {
				c.Key(m)
				ui.Column(c).Width(calendarMonthWidth).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
					month := ShiftMonth(s.month, m)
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
									ui.Text(c, names[(int(first)+j)%7]).Width(calendarDayCellWidth).MinWidth(0).Height(theme.ControlHeightCompact).TextAlign(ui.Center).FontSize(theme.FontCaption).TextColor(tok.Text.Secondary).Role(ui.RoleColumnHeader)
								}
							})
						}
					})
					if !dayGrid {
						calendarUnits(c, s, o, month, today, pick)
						return
					}
					ui.Column(c).FillWidth().Gap(theme.SpaceHairline).Children(func() {
						for row := range calendarDayRows {
							c.Key(row)
							ui.Row(c).Role(ui.RoleRow).Children(func() {
								for col := range 7 {
									slot := m*42 + row*7 + col
									day := slotDays[slot]
									c.Key(col)
									if slotHidden[slot] {
										ui.Box(c).Size(calendarDayCellWidth, calendarDayCellHeight).MinWidth(0)
										continue
									}
									disabled := !slotAllowed[slot]
									selected := chosenDate(o.Value, day, o.Mode)
									role, previewStart := resolveCalendarCellRole(o.Value, day, selected, confirmedSpan, previewSpan, previewRange, previewEnd)
									// A single calendar shows adjacent dates. Two-month views omit
									// duplicates, and only the cursor is a native Tab stop.
									stop := sameDate(day, s.cursor) && day.Month() == month.Month()
									number, label := s.labels.dayText(slot, day)
									cell := calendarCell(c, tok, number, label, calendarCellConfig{
										role:         role,
										previewStart: previewStart,
										today:        sameDate(day, today),
										outside:      day.Month() != month.Month(),
										disabled:     disabled || o.Disabled,
										readOnly:     o.ReadOnly,
										keyNav:       s.keyNav,
										col:          col,
										rtl:          rtl,
									}).Bind(&s.days[slot]).TabStop(stop)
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
				})
			}
		})
	})
	return root
}

type calendarCellRole uint8

const (
	cellNormal calendarCellRole = iota
	cellSelectedSingle
	cellRangeStart
	cellRangeEnd
	cellRangeMiddle
	cellPreviewMiddle
	cellPreviewEnd
)

type calendarCellConfig struct {
	role         calendarCellRole
	previewStart bool
	today        bool
	outside      bool
	disabled     bool
	readOnly     bool
	keyNav       bool
	col          int
	rtl          bool
}

func resolveCalendarCellRole(v CalendarValue, day time.Time, selected, confirmedSpan, previewSpan bool, previewRange DateRange, previewEnd time.Time) (calendarCellRole, bool) {
	if confirmedSpan {
		switch {
		case sameDate(day, v.Start):
			return cellRangeStart, false
		case sameDate(day, v.End):
			return cellRangeEnd, false
		case dateNumber(day) > dateNumber(v.Start) && dateNumber(day) < dateNumber(v.End):
			return cellRangeMiddle, false
		}
	}
	if previewSpan {
		switch {
		case sameDate(day, v.Start):
			if sameDate(day, previewRange.Start) {
				return cellRangeStart, false
			}
			return cellRangeEnd, false
		case sameDate(day, previewEnd):
			return cellPreviewEnd, sameDate(day, previewRange.Start)
		case dateNumber(day) > dateNumber(previewRange.Start) && dateNumber(day) < dateNumber(previewRange.End):
			return cellPreviewMiddle, false
		}
	}
	if selected {
		return cellSelectedSingle, false
	}
	return cellNormal, false
}

func calendarCellRadii(base float32, role calendarCellRole, previewStart bool, col int, rtl bool) [4]float32 {
	roundAll := [4]float32{base, base, base, base}
	roundLeft := [4]float32{base, 0, 0, base}
	roundRight := [4]float32{0, base, base, 0}
	if rtl {
		roundLeft, roundRight = roundRight, roundLeft
	}
	switch role {
	case cellRangeStart:
		if col == 6 {
			return roundAll
		}
		return roundLeft
	case cellRangeEnd:
		if col == 0 {
			return roundAll
		}
		return roundRight
	case cellPreviewEnd:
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
	case cellRangeMiddle, cellPreviewMiddle:
		return [4]float32{0, 0, 0, 0}
	default:
		return roundAll
	}
}

func paintCalendarFocusRing(p *ui.Painter, tok theme.Tokens, r ui.Rect, radius float32, solid bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	width := tok.Focus.Width
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	p.Stroke(r, tok.Focus.Ring, radius, width)
	if solid {
		sep := tok.Action.OnPrimary
		if tok.Mode != theme.AppearanceLight {
			sep = tok.Surface.Canvas
		}
		inner := ui.Rect{X: r.X + width, Y: r.Y + width, W: r.W - 2*width, H: r.H - 2*width}
		if inner.W > 0 && inner.H > 0 {
			p.Stroke(inner, sep, max(0, radius-width), 1.5)
		}
	}
}

func paintCalendarTodayDot(p *ui.Painter, r ui.Rect, dotColor ui.Color) {
	if r.W <= 0 || r.H <= 0 || dotColor.A == 0 {
		return
	}
	const dot = float32(3.5)
	p.Fill(ui.Rect{
		X: r.X + (r.W-dot)/2,
		Y: r.Y + r.H - dot - 4,
		W: dot,
		H: dot,
	}, dotColor, dot/2)
}

func calendarCell(c *ui.Context, tok theme.Tokens, text, label string, cfg calendarCellConfig) ui.Element {
	accessSelected := cfg.role == cellSelectedSingle || cfg.role == cellRangeStart || cfg.role == cellRangeEnd || cfg.role == cellRangeMiddle
	baseRadius := c.Theme().Radius
	radii := calendarCellRadii(baseRadius, cfg.role, cfg.previewStart, cfg.col, cfg.rtl)
	b := ui.ButtonBase(c).Size(calendarDayCellWidth, calendarDayCellHeight).MinWidth(0).Shrink(1).Padding(0).Center().
		Radius(radii[0], radii[1], radii[2], radii[3]).
		Label(label).AccessSelected(accessSelected).Disabled(cfg.disabled).ReadOnly(cfg.readOnly).
		FocusRing(false)

	hovered := !cfg.readOnly && !cfg.keyNav && b.Hovered()
	pressed := !cfg.readOnly && b.Pressed()
	fg, bg := tok.Text.Primary, ui.Transparent
	weight := 500
	solid := false
	var todayDot ui.Color

	switch {
	case b.IsDisabled():
		fg = tok.Disabled.Text
		if cfg.today {
			todayDot = tok.Disabled.Icon
		}
	case cfg.role == cellSelectedSingle || cfg.role == cellRangeStart || cfg.role == cellRangeEnd:
		solid = true
		weight = 600
		fg = tok.Action.OnPrimary
		switch {
		case pressed:
			bg = tok.Action.PrimaryPressed
		case hovered:
			bg = tok.Action.PrimaryHover
		default:
			bg = tok.Action.Primary
		}
		if cfg.today {
			todayDot = tok.Action.OnPrimary
		}
	case cfg.role == cellRangeMiddle:
		bg = calendarSelectionFace(tok, hovered, pressed)
		fg = tok.Selection.Text
		if cfg.today {
			fg = tok.Action.InlineText
			weight = 600
			todayDot = tok.Action.InlineText
		}
		if tok.HighContrast {
			b.BorderColor(tok.Selection.Border).BorderWidth(1, 0, 1, 0)
		} else if tok.Mode == theme.AppearanceBlack {
			b.BorderColor(tok.Border.Subtle).BorderWidth(1, 0, 1, 0)
		}
	case cfg.role == cellPreviewMiddle:
		bg = tok.Selection.Surface
		if cfg.outside {
			fg = tok.Text.Tertiary
		}
		if cfg.today {
			fg = tok.Action.InlineText
			weight = 600
			todayDot = tok.Action.InlineText
		}
		if tok.HighContrast {
			b.BorderColor(tok.Border.Subtle).BorderWidth(1, 0, 1, 0)
		}
	case cfg.role == cellPreviewEnd:
		bg = tok.Selection.SurfaceHover
		if pressed {
			bg = tok.Selection.SurfacePressed
		}
		fg = tok.Selection.Text
		b.Border(1, tok.Selection.Border)
		if cfg.today {
			fg = tok.Action.InlineText
			weight = 600
			todayDot = tok.Action.InlineText
		}
	default:
		if cfg.today {
			fg = tok.Action.InlineText
			weight = 600
			todayDot = tok.Action.InlineText
		} else if cfg.outside {
			fg = tok.Text.Tertiary
		}
		switch {
		case pressed:
			bg = tok.Surface.Pressed
		case hovered:
			bg = tok.Surface.Hover
		}
	}

	b.Background(bg).TextColor(fg)
	if todayDot.A != 0 {
		b.Draw(func(p *ui.Painter, r ui.Rect) {
			paintCalendarTodayDot(p, r, todayDot)
		})
	}
	if !b.IsDisabled() && b.Focused() && (b.FocusVisible() || cfg.keyNav) {
		ringRadius := max(radii[0], radii[1], radii[2], radii[3])
		b.DrawOver(func(p *ui.Painter, r ui.Rect) {
			paintCalendarFocusRing(p, tok, r, ringRadius, solid)
		})
	}
	b.Children(func() {
		ui.Text(c, text).FontSize(theme.FontBody).FontWeight(weight).FontFeatures("tnum").TextColor(fg)
	})
	return b
}

func calendarSelectionFace(tok theme.Tokens, hovered, pressed bool) ui.Color {
	switch {
	case pressed:
		return tok.Selection.SurfacePressed
	case hovered:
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
		s.enterKeyNav()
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
func calendarUnits(c *ui.Context, s *State, o Options, month, today time.Time, pick func(time.Time)) {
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
	unitReadOnly := o.ReadOnly && !s.zoom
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
				currentUnit := !today.IsZero() && dateNumber(today) >= dateNumber(r.Start) && dateNumber(today) <= dateNumber(r.End)
				c.Key(col)
				b := button.Button(c, label, button.Options{Style: button.Style{Variant: button.Quiet, Disabled: o.Disabled || !enabled[n]}}).
					Width((calendarMonthWidth - float32(columns-1)*theme.SpaceMicro) / float32(columns)).MinWidth(0).Shrink(1).Height(calendarUnitRowHeight).
					AccessSelected(selected).Bind(&s.units[n]).TabStop(n == s.unitCursor).ReadOnly(unitReadOnly).
					FocusRing(false)
				solid := false
				if !b.IsDisabled() {
					hovered := !unitReadOnly && !s.keyNav && b.Hovered()
					pressed := !unitReadOnly && b.Pressed()
					if selected {
						solid = true
						bg := tok.Action.Primary
						switch {
						case pressed:
							bg = tok.Action.PrimaryPressed
						case hovered:
							bg = tok.Action.PrimaryHover
						}
						b.Background(bg).TextColor(tok.Action.OnPrimary).FontWeight(600).Border(theme.BorderWidthBase, bg)
					} else if s.keyNav && !pressed {
						b.Background(ui.Transparent).Border(theme.BorderWidthBase, ui.Transparent)
					}
					if currentUnit {
						ink := tok.Action.InlineText
						if solid {
							ink = tok.Action.OnPrimary
						}
						b.TextColor(ink).FontWeight(600).Draw(func(p *ui.Painter, rect ui.Rect) {
							paintCalendarTodayDot(p, rect, ink)
						})
					}
					if b.Focused() && (b.FocusVisible() || s.keyNav) {
						b.DrawOver(func(p *ui.Painter, rect ui.Rect) {
							paintCalendarFocusRing(p, tok, rect, c.Theme().Radius, solid)
						})
					}
				} else if currentUnit {
					b.Draw(func(p *ui.Painter, rect ui.Rect) {
						paintCalendarTodayDot(p, rect, tok.Disabled.Icon)
					})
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
								s.enterKeyNav()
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
						s.enterKeyNav()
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
