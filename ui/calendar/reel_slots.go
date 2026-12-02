package calendar

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
)

func modFloor(a, n int) int {
	if n <= 0 {
		return 0
	}
	r := a % n
	if r < 0 {
		r += n
	}
	return r
}

func nearestReelSlot(target float32, want int, spec reelColSpec) int {
	if !spec.cyclic {
		return want
	}
	current := int(math.Round(float64(target)))
	delta := want - modFloor(current, spec.count)
	if delta > spec.count/2 {
		delta -= spec.count
	} else if delta < -spec.count/2 {
		delta += spec.count
	}
	return current + delta
}

func (p reelDomain) indexFor(draft time.Time, kind reelColKind) int {
	switch kind {
	case reelColRelativeDay:
		return max(0, dateDays(p.minDay, draft)-1)
	case reelColMonth:
		return int(draft.Month()) - 1
	case reelColCalendarDay:
		return draft.Day() - 1
	case reelColYear:
		return max(0, draft.Year()-p.minDay.Year())
	case reelColHour:
		if p.twentyFour {
			return draft.Hour()
		}
		return draft.Hour() % 12
	case reelColMinute:
		return (draft.Minute() / p.minuteStep) % (60 / p.minuteStep)
	case reelColPeriod:
		if draft.Hour() >= 12 {
			return 1
		}
		return 0
	default:
		return 0
	}
}

func (d reelDrum) applySlot(rawSlot int, snapActive bool) {
	s, sp, col := d.state, d.spec, d.col

	var discrete int
	if sp.cyclic {
		discrete = modFloor(rawSlot, sp.count)
	} else {
		maxIdx := sp.count - 1
		if sp.kind == reelColCalendarDay {
			maxIdx = daysInMonth(s.draft.Year(), s.draft.Month()) - 1
		}
		rawSlot = max(0, min(maxIdx, rawSlot))
		discrete = rawSlot
	}

	loc := s.draft.Location()
	yr, mo, dy := s.draft.Year(), s.draft.Month(), s.draft.Day()
	hr, mn := s.draft.Hour(), s.draft.Minute()

	switch sp.kind {
	case reelColRelativeDay:
		day := addCivilDays(d.minDay, discrete)
		yr, mo, dy = day.Year(), day.Month(), day.Day()
	case reelColMonth:
		mo = time.Month(discrete + 1)
		dy = min(dy, daysInMonth(yr, mo))
	case reelColCalendarDay:
		dy = min(discrete+1, daysInMonth(yr, mo))
	case reelColYear:
		yr = d.minDay.Year() + discrete
		dy = min(dy, daysInMonth(yr, mo))
	case reelColHour:
		if d.twentyFour {
			hr = discrete
		} else {
			period := hr / 12
			hr = period*12 + discrete
		}
	case reelColMinute:
		mn = discrete * d.minuteStep
	case reelColPeriod:
		hr = discrete*12 + (hr % 12)
	}

	candidate := time.Date(yr, mo, dy, hr, mn, 0, 0, loc)
	resolved, _ := d.resolve(candidate)
	changed := !sameWallMoment(s.draft, resolved)
	if snapActive {
		for i := range d.specs {
			active := &s.cols[i]
			if !active.dragging {
				continue
			}
			if !changed {
				return
			}
			// A discrete edit takes over the preview on its displayed turn.
			// This may be another column, for example a day after a month drag.
			active.target = active.shown
			active.dragging, active.dragMoved, active.useFlingVel = false, false, false
			break
		}
		col.target = float32(rawSlot)
	}
	s.draft = resolved
	if changed {
		s.pendingSpeak = true
	}

	// Keep cyclic targets on the nearest turn when constraints move a column.
	for i, other := range d.specs {
		if i == d.index && !snapActive {
			continue
		}
		want := d.indexFor(s.draft, other.kind)
		s.cols[i].target = float32(nearestReelSlot(s.cols[i].target, want, other))
	}
}

func (d reelDrum) inputAnchor() float32 {
	if d.col.dragging {
		return float32(nearestReelSlot(d.col.shown, d.indexFor(d.state.draft, d.spec.kind), d.spec))
	}
	return d.col.target
}

// Step inputs must make progress in the requested direction. Resolving a
// blocked day by absolute proximity can snap back to the current slot on
// every key press. Direct taps and month/year changes still use nearest-date
// resolution without a direction.
func (d reelDrum) step(delta int) {
	sp := d.spec
	d.col.clearTypeahead()
	current := int(math.Round(float64(d.inputAnchor())))
	target := current + delta
	if d.constraints.DisabledDate == nil || (sp.kind != reelColRelativeDay && sp.kind != reelColCalendarDay) {
		d.applySlot(target, true)
		return
	}
	lo, hi := columnBoundsRange(sp, d.state.draft)
	direction := 1
	if delta > 0 {
		lo = current + 1
	} else {
		direction = -1
		hi = current - 1
	}
	target = max(lo, min(hi, target))
	for offset := 0; offset <= min(maxReelDateSearchDays, hi-lo); offset++ {
		for _, slot := range [...]int{target + direction*offset, target - direction*offset} {
			if slot < lo || slot > hi {
				continue
			}
			day := addCivilDays(d.minDay, slot)
			if sp.kind == reelColCalendarDay {
				day = civilDate(d.state.draft.Year(), d.state.draft.Month(), slot+1, d.state.draft.Location())
			}
			if dayAllowed(day, d.minDay, d.maxDay, d.constraints) {
				d.applySlot(slot, true)
				return
			}
		}
	}
}

func (d reelDrum) entry(c *ui.Context, idx int) (text string, dimmed bool) {
	p, sp, m, draft := d.reelDomain, d.spec, &d.state.metrics, d.state.draft
	switch sp.kind {
	case reelColRelativeDay:
		d := addCivilDays(p.minDay, idx)
		dimmed = !dayAllowed(d, p.minDay, p.maxDay, p.constraints)
		label := &m.dayLabels[idx%len(m.dayLabels)]
		return label.forDay(reelLocale(c), d, p.today), dimmed
	case reelColMonth:
		mo := time.Month(idx + 1)
		text = m.monthsShort[idx]
		lastDay := daysInMonth(draft.Year(), mo)
		monthFirst := civilDate(draft.Year(), mo, 1, draft.Location())
		monthLast := civilDate(draft.Year(), mo, lastDay, draft.Location())
		if dateNumber(monthLast) < dateNumber(p.minDay) || dateNumber(monthFirst) > dateNumber(p.maxDay) {
			dimmed = true
		}
		return text, dimmed
	case reelColCalendarDay:
		dayNum := idx + 1
		text = strconv.Itoa(dayNum)
		maxInMonth := daysInMonth(draft.Year(), draft.Month())
		if dayNum > maxInMonth {
			return text, true
		}
		d := civilDate(draft.Year(), draft.Month(), dayNum, draft.Location())
		dimmed = !dayAllowed(d, p.minDay, p.maxDay, p.constraints)
		return text, dimmed
	case reelColYear:
		yr := p.minDay.Year() + idx
		text = strconv.Itoa(yr)
		return text, false
	case reelColHour:
		if p.twentyFour {
			return fmt.Sprintf("%02d", idx), false
		}
		if idx == 0 {
			return "12", false
		}
		return strconv.Itoa(idx), false
	case reelColMinute:
		return fmt.Sprintf("%02d", idx*p.minuteStep), false
	case reelColPeriod:
		if idx == 0 {
			return m.amText, false
		}
		return m.pmText, false
	}
	return "", false
}

type reelDayLabel struct {
	day, today   int
	locale, text string
}

func (l *reelDayLabel) forDay(locale string, day, today time.Time) string {
	dayNum, todayNum := dateNumber(day), dateNumber(today)
	if l.locale == locale && l.day == dayNum && l.today == todayNum {
		return l.text
	}
	var label string
	if dayNum == todayNum {
		label, _ = formatRelativeDayWord(locale, day, today)
	}
	if label == "" {
		skeleton := "MMMEd"
		if day.Year() != today.Year() && diffAbsDays(today, day) > 300 {
			skeleton = "yMMMd"
		}
		label = formatReelDate(locale, day, skeleton)
	}
	*l = reelDayLabel{day: dayNum, today: todayNum, locale: locale, text: label}
	return label
}

func diffAbsDays(a, b time.Time) int {
	d := dateDays(a, b) - 1
	if d < 0 {
		return -d
	}
	return d
}

func columnBoundsRange(sp reelColSpec, draft time.Time) (lo, hi int) {
	switch sp.kind {
	case reelColCalendarDay:
		return 0, max(0, daysInMonth(draft.Year(), draft.Month())-1)
	default:
		return 0, max(0, sp.count-1)
	}
}
