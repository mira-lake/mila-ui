package calendar

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
)

func (d reelDrum) bindInput(c *ui.Context, e ui.Element) {
	// Preedit belongs to the focused native column across build passes.
	marked := ui.Local(e, "reel-preedit", func() bool { return false })
	if d.unavailable || e.FocusLeft() {
		*marked = false
		d.col.ClearTypeahead()
	}
	if d.options.ReadOnly {
		d.col.ClearTypeahead()
		d.col.WheelAcc = 0
	}
	e.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerUp {
			return d.release(ev)
		}
		if d.unavailable {
			return false
		}
		switch ev.Kind {
		case ui.InputCompose:
			*marked = ev.Text != ""
			return true
		case ui.InputText:
			*marked = false
			return d.typeText(c, ev)
		case ui.InputKeyDown:
			return d.keyDown(c, ev, *marked)
		case ui.InputScroll:
			return d.scroll(ev)
		case ui.InputPointerDown:
			if ev.Button == 0 {
				d.col.ClearTypeahead()
				if !d.options.ReadOnly {
					d.beginDrag(ev.Y)
				}
				d.state.core.FocusCol = d.index
				d.state.handles[d.index].Focus(c)
			}
		}
		return false
	})
}

func (d reelDrum) keyDown(c *ui.Context, ev ui.InputEvent, marked bool) bool {
	if ev.Mods&(ui.Ctrl|ui.Alt|ui.Super) != 0 {
		return false
	}
	if marked {
		switch ev.Key {
		case ui.KeyEnter, ui.KeyUp, ui.KeyDown, ui.KeyLeft, ui.KeyRight, ui.KeyPageUp, ui.KeyPageDown, ui.KeyHome, ui.KeyEnd:
			return true
		}
		return false
	}
	switch ev.Key {
	case ui.KeyLeft, ui.KeyRight:
		if next, ok := calendarcore.StepFocusColumn(d.index, len(d.specs), ev.Key == ui.KeyRight, d.rtl); ok {
			d.state.core.FocusCol = next
			d.state.handles[next].Focus(c)
		}
	case ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown:
		if !d.options.ReadOnly {
			delta := calendarcore.ReelKeyDelta(d.spec.PageStep, ev.Key == ui.KeyPageUp || ev.Key == ui.KeyPageDown, ev.Key == ui.KeyUp || ev.Key == ui.KeyPageUp)
			d.step(delta)
		}
	case ui.KeyHome, ui.KeyEnd:
		if !d.options.ReadOnly {
			d.col.ClearTypeahead()
			anchor := d.state.core.InputAnchor(d.index, d.domain, d.spec)
			slot := calendarcore.HomeEndSlot(d.spec, d.state.core.Draft, anchor, ev.Key == ui.KeyEnd)
			d.applySlot(slot, true)
		}
	case ui.KeyEnter:
		if d.options.ReadOnly {
			return false
		}
		d.queueConfirm()
	default:
		return false
	}
	return true
}

func (d reelDrum) typeText(c *ui.Context, ev ui.InputEvent) bool {
	if d.options.ReadOnly || !d.col.AppendTypeahead(ev.Text, ev.Time, 750*time.Millisecond) {
		return false
	}
	locale := reelLocale(c)
	m := &d.state.metrics
	labels := calendarcore.ReelTypeaheadLabels{
		AMText:      m.amText,
		PMText:      m.pmText,
		MonthsShort: m.monthsShort,
		MonthsLong:  m.monthsLong,
		RelativeDayWord: func(day, today time.Time) string {
			word, _ := formatRelativeDayWord(locale, day, today)
			return word
		},
		RelativeDayFormat: func(day time.Time) string {
			return i18n.FormatDate(locale, day, i18n.DateOptions{Skeleton: "MMMEd"})
		},
	}
	matched, ok := calendarcore.MatchTypeahead(d.spec, string(d.col.TypeBuf), d.state.core.Draft, d.domain, labels)
	if ok {
		anchor := d.state.core.InputAnchor(d.index, d.domain, d.spec)
		d.applySlot(calendarcore.NearestReelSlot(anchor, matched, d.spec), true)
	}
	return ok
}
