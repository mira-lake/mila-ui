package calendar

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

func (d reelDrum) bindInput(c *ui.Context, e ui.Element) {
	// Preedit belongs to the focused native column across build passes.
	marked := ui.Local(e, "reel-preedit", func() bool { return false })
	if d.unavailable || e.FocusLeft() {
		*marked = false
		d.col.clearTypeahead()
	}
	if d.options.ReadOnly {
		d.col.clearTypeahead()
		d.col.wheelAcc = 0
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
				d.col.clearTypeahead()
				if !d.options.ReadOnly {
					d.beginDrag(ev.Y)
				}
				d.state.focusCol = d.index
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
		next := d.index - 1
		if (ev.Key == ui.KeyRight) != d.rtl {
			next = d.index + 1
		}
		if next >= 0 && next < len(d.specs) {
			d.state.focusCol = next
			d.state.handles[next].Focus(c)
		}
	case ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown:
		if !d.options.ReadOnly {
			delta := 1
			if ev.Key == ui.KeyPageUp || ev.Key == ui.KeyPageDown {
				delta = d.spec.pageStep
			}
			if ev.Key == ui.KeyUp || ev.Key == ui.KeyPageUp {
				delta = -delta
			}
			d.step(delta)
		}
	case ui.KeyHome, ui.KeyEnd:
		if !d.options.ReadOnly {
			d.col.clearTypeahead()
			lo, hi := columnBoundsRange(d.spec, d.state.draft)
			slot := lo
			if ev.Key == ui.KeyEnd {
				slot = hi
			}
			if d.spec.cyclic {
				turn := int(math.Round(float64(d.inputAnchor())))
				slot += turn - modFloor(turn, d.spec.count)
			}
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
	if d.options.ReadOnly || !d.col.appendTypeahead(ev.Text, ev.Time) {
		return false
	}
	matched, ok := matchTypeahead(c, &d.state.metrics, d.spec, string(d.col.typeBuf), d.state.draft, d.reelDomain)
	if ok {
		d.applySlot(nearestReelSlot(d.inputAnchor(), matched, d.spec), true)
	}
	return ok
}

func (c *reelColumnState) clearTypeahead() {
	c.typeBuf = c.typeBuf[:0]
}

func (c *reelColumnState) appendTypeahead(text string, at time.Time) bool {
	const limit = 6
	if at.Sub(c.typeAt) > 750*time.Millisecond {
		c.clearTypeahead()
	}
	accepted := false
	for _, r := range text {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			continue
		}
		if len(c.typeBuf) == limit {
			copy(c.typeBuf, c.typeBuf[1:])
			c.typeBuf = c.typeBuf[:limit-1]
		}
		c.typeBuf = append(c.typeBuf, foldReelRune(r))
		accepted = true
	}
	if accepted {
		c.typeAt = at
	}
	return accepted
}

// foldReelRune gives typed text and localized slot labels the same spelling.
func foldReelRune(r rune) rune {
	if r <= unicode.MaxASCII || !unicode.IsDigit(r) {
		return unicode.ToLower(r)
	}
	// Decimal digits occur in consecutive sets of ten. Some sets are adjacent.
	first := r
	for unicode.IsDigit(first - 1) {
		first--
	}
	return '0' + (r-first)%10
}

func matchTypeahead(c *ui.Context, m *reelMetricsCache, sp reelColSpec, query string, draft time.Time, p reelDomain) (int, bool) {
	if n, err := strconv.Atoi(query); err == nil {
		switch sp.kind {
		case reelColHour:
			if p.twentyFour {
				if n >= 0 && n <= 23 {
					return n, true
				}
			} else {
				if n == 12 {
					return 0, true
				}
				if n >= 1 && n <= 11 {
					return n, true
				}
				if n == 0 && len(query) == 2 {
					return 0, true
				}
			}
		case reelColMinute:
			if n >= 0 && n <= 59 {
				return nearestMinuteSlot(n, p.minuteStep, sp.count), true
			}
		case reelColCalendarDay:
			maxD := daysInMonth(draft.Year(), draft.Month())
			if n >= 1 && n <= maxD {
				return n - 1, true
			}
		case reelColMonth:
			if n >= 1 && n <= 12 {
				return n - 1, true
			}
		case reelColYear:
			for i := range sp.count {
				yrStr := strconv.Itoa(p.minDay.Year() + i)
				if yrStr == query || (len(query) >= 3 && strings.HasPrefix(yrStr, query)) {
					return i, true
				}
			}
		case reelColRelativeDay:
			// Match day-of-month near current draft first.
			curIdx := p.indexFor(draft, reelColRelativeDay)
			for dist := 0; dist < min(sp.count, 40); dist++ {
				cand := (curIdx + dist) % sp.count
				d := addCivilDays(p.minDay, cand)
				if d.Day() == n && dayAllowed(d, p.minDay, p.maxDay, p.constraints) {
					return cand, true
				}
			}
		}
		if len(query) > 1 {
			return matchTypeahead(c, m, sp, strconv.Itoa(n%10), draft, p)
		}
		return 0, false
	}

	matches := func(label string) bool {
		return strings.HasPrefix(strings.Map(foldReelRune, label), query)
	}
	switch sp.kind {
	case reelColPeriod:
		if matches(m.amText) || matches("am") {
			return 0, true
		}
		if matches(m.pmText) || matches("pm") {
			return 1, true
		}
	case reelColMonth:
		for i := range 12 {
			if matches(m.monthsShort[i]) || matches(m.monthsLong[i]) {
				return i, true
			}
		}
	case reelColRelativeDay:
		locale := reelLocale(c)
		for _, off := range []int{0, 1, -1} {
			d := addCivilDays(p.today, off)
			idx := dateDays(p.minDay, d) - 1
			if idx >= 0 && idx < sp.count && dayAllowed(d, p.minDay, p.maxDay, p.constraints) {
				word, _ := formatRelativeDayWord(locale, d, p.today)
				if word != "" && matches(word) {
					return idx, true
				}
			}
		}
		curIdx := p.indexFor(draft, reelColRelativeDay)
		for dist := 1; dist <= min(14, sp.count); dist++ {
			cand := curIdx + dist
			if cand >= sp.count {
				break
			}
			d := addCivilDays(p.minDay, cand)
			if !dayAllowed(d, p.minDay, p.maxDay, p.constraints) {
				continue
			}
			if matches(i18n.FormatDate(locale, d, i18n.DateOptions{Skeleton: "MMMEd"})) {
				return cand, true
			}
		}
	}
	return 0, false
}
