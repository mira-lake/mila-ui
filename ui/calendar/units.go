package calendar

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func calendarUnits(c *ui.Context, s *State, o Options, month, today time.Time, pick func(time.Time)) {
	s.nav.EnterUnitView()
	right := horizontalStep(c)
	mode := calendarcore.Mode(o.Mode)
	first := calendarFirst(c, o.WeekStartsOn)
	cons := toCoreConstraints(o.Constraints)
	var grid calendarcore.UnitGrid
	// This build's enabled units also choose the roving stop. Never retain a
	// predicate result across builds: callers may change its captured inputs.
	calendarcore.BuildUnitGrid(month, today, mode, s.nav.Zoom, toCoreValue(o.Value), cons, first, &grid)
	s.nav.ApplyClampedUnitCursor(grid.Count, &grid.Enabled, func() bool {
		for i := range s.units {
			if s.units[i].Focused(c) {
				return true
			}
		}
		return false
	})
	names := s.labels.months
	tok := theme.TokensOf(c)
	unitReadOnly := o.ReadOnly && !s.nav.Zoom
	for row := 0; row < (grid.Count+grid.Columns-1)/grid.Columns; row++ {
		c.Key(row)
		ui.Row(c).Gap(theme.SpaceMicro).Children(func() {
			for col := range grid.Columns {
				n := row*grid.Columns + col
				if n >= grid.Count {
					break
				}
				d := grid.Dates[n]
				label := names[n]
				if o.Mode == CalendarYear {
					label = fmt.Sprint(d.Year())
				}
				if o.Mode == CalendarQuarter {
					label = fmt.Sprintf("Q%d", n+1)
				}
				selected := grid.Selected[n]
				currentUnit := grid.Current[n]
				c.Key(col)
				b := button.Button(c, label, button.Options{Style: button.Style{Variant: button.Quiet, Disabled: o.Disabled || !grid.Enabled[n]}}).
					Width((calendarMonthWidth - float32(grid.Columns-1)*theme.SpaceMicro) / float32(grid.Columns)).MinWidth(0).Shrink(1).Height(calendarUnitRowHeight).
					AccessSelected(selected).Bind(&s.units[n]).TabStop(n == s.nav.UnitCursor).ReadOnly(unitReadOnly).
					FocusRing(false)
				solid := false
				if !b.IsDisabled() {
					hovered := !unitReadOnly && !s.nav.KeyNav && b.Hovered()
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
					} else if s.nav.KeyNav && !pressed {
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
					if b.Focused() && (b.FocusVisible() || s.nav.KeyNav) {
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
				if s.nav.ConsumeUnitFocus(n) {
					s.units[n].Focus(c)
				}
				for _, key := range [...]struct {
					k     ui.Key
					delta int
				}{{ui.KeyLeft, -right}, {ui.KeyRight, right}, {ui.KeyUp, -grid.Columns}, {ui.KeyDown, grid.Columns}} {
					b.OnShortcut(0, key.k, func() {
						if at, ok := calendarcore.StepUnitCursor(n, key.delta, grid.Count, &grid.Enabled); ok {
							s.nav.FocusUnit(at)
						}
					})
				}
				for _, key := range [...]struct {
					k     ui.Key
					delta int
				}{{ui.KeyPageUp, -1}, {ui.KeyPageDown, 1}} {
					b.OnShortcut(0, key.k, func() {
						s.nav.StepUnitPage(mode, cons, key.delta)
					})
				}
				b.OnClick(func() {
					if s.nav.Zoom {
						s.nav.SelectZoomMonth(n, d)
					} else {
						s.nav.SelectUnit(n)
						pick(d)
					}
				})
			}
		})
	}
}
