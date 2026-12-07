package calendar

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
	tok := theme.TokensOf(c)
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
						ringStyle := resolveCalendarFocusRingStyle(tok)
						ringRadius := tok.Radius.Control
						b.DrawOver(func(p *ui.Painter, rect ui.Rect) {
							paintCalendarFocusRing(p, ringStyle, rect, ringRadius, solid)
						})
					}
				} else if currentUnit {
					disabledDot := tok.Disabled.Icon
					b.Draw(func(p *ui.Painter, rect ui.Rect) {
						paintCalendarTodayDot(p, rect, disabledDot)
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
						if !calendarCanStepPage(s, o, 1, key.delta) {
							return
						}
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
