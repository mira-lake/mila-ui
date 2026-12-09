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
	s.sync(o.Value, today, o.Mode)
	first := calendarFirst(c, o.WeekStartsOn)
	if s.focus && !calendarAllows(o, first, s.cursor) {
		skipSearch := false
		var startSerial, maxDelta int64
		hasRangeUpper := false
		if o.Mode == CalendarRange && !o.Value.Start.IsZero() && o.Value.End.IsZero() {
			start := civil(o.Value.Start)
			if !o.Constraints.allows(start) {
				skipSearch = true
			} else if o.Constraints.MaxDays > 0 || o.Constraints.DisabledDate != nil {
				maxSpan := 3660
				if o.Constraints.MaxDays > 0 && (o.Constraints.DisabledDate == nil || o.Constraints.MaxDays < maxSpan) {
					maxSpan = o.Constraints.MaxDays
				}
				startSerial = civilSerial(start)
				maxDelta = int64(maxSpan - 1)
				hasRangeUpper = true
			}
		}
		if !skipSearch {
			d := s.cursor
			if !o.Constraints.Min.IsZero() && dateNumber(d) < dateNumber(o.Constraints.Min) {
				d = civil(o.Constraints.Min)
			}
			if !o.Constraints.Max.IsZero() && dateNumber(d) > dateNumber(o.Constraints.Max) {
				d = civil(o.Constraints.Max)
			}
			if target, found, handled := findCalendarRangeStep(o, d, 1, 366); handled {
				if found {
					s.cursor = target
					s.month = monthStart(target)
				}
			} else {
				for n := 0; n < 366; n++ {
					if hasRangeUpper {
						ds := civilSerial(d)
						if ds > startSerial && ds-startSerial > maxDelta {
							break
						}
					}
					if calendarAllows(o, first, d) {
						s.cursor = d
						s.month = monthStart(d)
						break
					}
					d = addCivilDays(d, 1)
				}
			}
		}
	}
	s.labels.setLocale(c.Locale())
	months := 1
	w, _ := c.Size()
	if o.Months == 2 && w >= 700 && o.Mode < CalendarMonth && !s.zoom {
		months = 2
	}
	dayGrid := o.Mode < CalendarMonth && !s.zoom
	var slotDays [84]time.Time
	var slotHidden [84]bool
	var slotAllowed [84]bool
	if dayGrid {
		rangeScan := o.Mode == CalendarRange && !o.Value.Start.IsZero() && o.Value.End.IsZero() && o.Constraints.DisabledDate != nil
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
					if !rangeScan {
						slotAllowed[slot] = calendarAllows(o, first, day)
					}
				}
			}
		}
		if rangeScan {
			fillCalendarRangeAllowed(o, first, months, &slotDays, &slotHidden, &slotAllowed)
		}
	}
	if dayGrid && !o.Disabled {
		end := ShiftMonth(s.month, months)
		visible := func(d time.Time) bool {
			return dateNumber(d) >= dateNumber(s.month) && dateNumber(d) < dateNumber(end)
		}
		dayAllowed := func(d time.Time) bool {
			for slot := range months * 42 {
				if !slotHidden[slot] && sameDate(slotDays[slot], d) {
					return slotAllowed[slot]
				}
			}
			return calendarAllows(o, first, d)
		}
		if !visible(s.cursor) || !dayAllowed(s.cursor) {
			d := s.cursor
			for range dateDays(s.month, end) - 1 {
				if !visible(d) {
					d = s.month
				}
				if dayAllowed(d) {
					s.cursor = civil(d)
					s.focus = s.focus || hasFocusedDay(c, s)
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

func civilSerial(d time.Time) int64 {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400
}

// rangeReachableBounds scans outward once from an already-validated Start over
// a verified contiguous same-location civil subdomain covering [winMin, winMax]
// for CalendarRange end selection when DisabledDate is set. It returns
// empty=true when no day in the window can be allowed, or ok=false on any
// location mismatch, zero-time crossing, or calendar discontinuity so callers
// can fall back to calendarAllows.
func rangeReachableBounds(o Options, start time.Time, winMin, winMax int64, loc *time.Location) (minReachable, maxReachable int64, empty, ok bool) {
	if start.Location() != loc {
		return 0, 0, false, false
	}

	startSerial := civilSerial(start)
	maxSpan := 3660
	if o.Constraints.MaxDays > 0 && o.Constraints.MaxDays < maxSpan {
		maxSpan = o.Constraints.MaxDays
	}
	maxDelta := int64(maxSpan - 1)
	if (winMin > startSerial && winMin-startSerial > maxDelta) ||
		(startSerial > winMax && startSerial-winMax > maxDelta) {
		return 0, 0, true, true
	}
	lowerBound := startSerial - maxDelta
	upperBound := startSerial + maxDelta
	if !o.Constraints.Min.IsZero() {
		lowerBound = max(lowerBound, civilSerial(o.Constraints.Min))
	}
	if !o.Constraints.Max.IsZero() {
		upperBound = min(upperBound, civilSerial(o.Constraints.Max))
	}
	if winMax < lowerBound || winMin > upperBound {
		return 0, 0, true, true
	}

	needMin := max(winMin, lowerBound)
	needMax := min(winMax, upperBound)

	minReachable = startSerial
	maxReachable = startSerial

	if needMax > startSerial {
		cur := start
		curSerial := startSerial
		curNum := dateNumber(cur)
		for curSerial < needMax {
			next := addCivilDays(cur, 1)
			nextSerial := civilSerial(next)
			nextNum := dateNumber(next)
			if next.IsZero() || next.Location() != loc || nextSerial != curSerial+1 || nextNum <= curNum || !civil(next).Equal(next) {
				return 0, 0, false, false
			}
			if o.Constraints.DisabledDate(next) {
				break
			}
			cur = next
			curSerial = nextSerial
			curNum = nextNum
			maxReachable = curSerial
		}
	}

	if needMin < startSerial {
		cur := start
		curSerial := startSerial
		curNum := dateNumber(cur)
		for curSerial > needMin {
			prev := addCivilDays(cur, -1)
			prevSerial := civilSerial(prev)
			prevNum := dateNumber(prev)
			if prev.IsZero() || prev.Location() != loc || prevSerial != curSerial-1 || prevNum >= curNum || !civil(prev).Equal(prev) {
				return 0, 0, false, false
			}
			fwd := addCivilDays(prev, 1)
			if fwd.IsZero() || fwd.Location() != loc || civilSerial(fwd) != curSerial || dateNumber(fwd) <= prevNum || !fwd.Equal(cur) {
				return 0, 0, false, false
			}
			if o.Constraints.DisabledDate(prev) {
				break
			}
			cur = prev
			curSerial = prevSerial
			curNum = prevNum
			minReachable = curSerial
		}
	}

	return minReachable, maxReachable, false, true
}

// fillCalendarRangeAllowed computes slotAllowed for CalendarRange end selection
// when DisabledDate is set. Inside a verified contiguous same-location civil
// subdomain it scans once outward from Start to bound reachable days in O(1)
// per slot; any location mismatch, zero-time crossing, or calendar
// discontinuity falls back to the exact per-slot calendarAllows check.
func fillCalendarRangeAllowed(
	o Options,
	first time.Weekday,
	months int,
	slotDays *[84]time.Time,
	slotHidden *[84]bool,
	slotAllowed *[84]bool,
) {
	total := months * 42
	fallback := func() {
		for slot := range total {
			if slotHidden[slot] {
				continue
			}
			slotAllowed[slot] = calendarAllows(o, first, slotDays[slot])
		}
	}

	start := civil(o.Value.Start)
	if !o.Constraints.allows(start) {
		return
	}

	var visMin, visMax int64
	hasVisible := false
	prevSerial := int64(0)
	prevNum := 0
	loc := start.Location()
	for slot := range total {
		if slotHidden[slot] {
			continue
		}
		day := slotDays[slot]
		if day.IsZero() || day.Location() != loc || !civil(day).Equal(day) {
			fallback()
			return
		}
		s := civilSerial(day)
		num := dateNumber(day)
		if !hasVisible {
			visMin, visMax = s, s
			hasVisible = true
		} else {
			if s != prevSerial+1 || num <= prevNum {
				fallback()
				return
			}
			visMax = s
		}
		prevSerial = s
		prevNum = num
	}
	if !hasVisible {
		return
	}

	minReachable, maxReachable, empty, ok := rangeReachableBounds(o, start, visMin, visMax, loc)
	if !ok {
		fallback()
		return
	}
	if empty {
		return
	}

	for slot := range total {
		if slotHidden[slot] {
			continue
		}
		s := civilSerial(slotDays[slot])
		slotAllowed[slot] = s >= minReachable && s <= maxReachable
	}
}

// findCalendarRangeStep accelerates bounded linear day scans (such as keyboard
// navigation) in CalendarRange mode with DisabledDate by reusing
// rangeReachableBounds. It returns handled=false on any anomalous calendar
// domain so callers can fall back to exact per-candidate calendarAllows checks.
func findCalendarRangeStep(o Options, d time.Time, direction, maxTries int) (target time.Time, found, handled bool) {
	if o.Mode != CalendarRange || o.Value.Start.IsZero() || !o.Value.End.IsZero() || o.Constraints.DisabledDate == nil || maxTries <= 0 {
		return time.Time{}, false, false
	}
	if direction != 1 && direction != -1 {
		return time.Time{}, false, false
	}
	start := civil(o.Value.Start)
	if !o.Constraints.allows(start) {
		return time.Time{}, false, true
	}
	if d.IsZero() || d.Location() != start.Location() || !civil(d).Equal(d) {
		return time.Time{}, false, false
	}
	loc := start.Location()
	dSerial := civilSerial(d)
	winMin, winMax := dSerial, dSerial+int64(maxTries-1)
	if direction < 0 {
		winMin, winMax = dSerial-int64(maxTries-1), dSerial
	}
	minReachable, maxReachable, empty, ok := rangeReachableBounds(o, start, winMin, winMax, loc)
	if !ok {
		return time.Time{}, false, false
	}
	if empty {
		return time.Time{}, false, true
	}

	var targetSerial int64
	if direction > 0 {
		if dSerial > maxReachable {
			return time.Time{}, false, true
		}
		targetSerial = max(dSerial, minReachable)
		if targetSerial-dSerial >= int64(maxTries) {
			return time.Time{}, false, true
		}
	} else {
		if dSerial < minReachable {
			return time.Time{}, false, true
		}
		targetSerial = min(dSerial, maxReachable)
		if dSerial-targetSerial >= int64(maxTries) {
			return time.Time{}, false, true
		}
	}

	// Step along the candidate trajectory from d to targetSerial with zero
	// predicate calls, falling back if the trajectory hits any discontinuity.
	cur := d
	curSerial := dSerial
	curNum := dateNumber(cur)
	for curSerial != targetSerial {
		next := addCivilDays(cur, direction)
		nextSerial := civilSerial(next)
		nextNum := dateNumber(next)
		monotonic := nextNum > curNum
		if direction < 0 {
			monotonic = nextNum < curNum
		}
		if next.IsZero() || next.Location() != loc || nextSerial != curSerial+int64(direction) || !monotonic || !civil(next).Equal(next) {
			return time.Time{}, false, false
		}
		cur = next
		curSerial = nextSerial
		curNum = nextNum
	}
	return cur, true, true
}

func calendarMonthIndex(d time.Time) int {
	return d.Year()*12 + int(d.Month())
}

func calendarCanStepPage(s *State, o Options, months, delta int) bool {
	if delta < 0 && !o.Constraints.Min.IsZero() {
		minDate := civil(o.Constraints.Min)
		switch {
		case o.Mode == CalendarYear:
			return yearGridStart(s.month.Year())-1 >= minDate.Year()
		case o.Mode >= CalendarMonth || s.zoom:
			return s.month.Year()-1 >= minDate.Year()
		default:
			prev := ShiftMonth(s.month, -1)
			return calendarMonthIndex(prev) >= calendarMonthIndex(minDate)
		}
	}
	if delta > 0 && !o.Constraints.Max.IsZero() {
		maxDate := civil(o.Constraints.Max)
		switch {
		case o.Mode == CalendarYear:
			return yearGridStart(s.month.Year())+12 <= maxDate.Year()
		case o.Mode >= CalendarMonth || s.zoom:
			return s.month.Year()+1 <= maxDate.Year()
		default:
			nextEnd := ShiftMonth(s.month, months)
			return calendarMonthIndex(nextEnd) <= calendarMonthIndex(maxDate)
		}
	}
	return true
}

func calendarHeader(c *ui.Context, s *State, o Options, month time.Time, index, months int, pick func(time.Time)) {
	tok := theme.TokensOf(c)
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
			disabled := o.Disabled || !calendarCanStepPage(s, o, months, delta)
			c.Key(key)
			button.Button(c, label, button.Options{Icon: icon, Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, Disabled: disabled}}).OnClick(func() {
				if disabled {
					return
				}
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
			ui.Text(c, title).Grow(1).FontSize(tok.Typography.Body).FontWeight(600)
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
	action := button.Button(c, calendarText(c, key), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: disabled}}).FontSize(tok.Typography.Caption).Padding(0, theme.SpaceMicro).TextColor(theme.TokensOf(c).Text.Muted)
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
		if target, found, handled := findCalendarRangeStep(o, d, direction, 366); handled {
			if !found {
				return
			}
			d = target
		} else {
			for tries := 0; !calendarAllows(o, first, d); tries++ {
				if tries >= 366 {
					return
				}
				d = addCivilDays(d, direction)
			}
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
