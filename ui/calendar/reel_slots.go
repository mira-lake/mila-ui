package calendar

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
)

func reelEntry(c *ui.Context, p calendarcore.ReelDomain, sp calendarcore.ReelColSpec, m *reelMetricsCache, draft time.Time, idx int) (text string, dimmed bool) {
	switch sp.Kind {
	case calendarcore.ReelColRelativeDay:
		day := calendarcore.AddCivilDays(p.MinDay, idx)
		dimmed = !calendarcore.DayAllowed(day, p.MinDay, p.MaxDay, p.Constraints)
		label := &m.dayLabels[idx%len(m.dayLabels)]
		return label.forDay(reelLocale(c), day, p.Today), dimmed
	case calendarcore.ReelColMonth:
		return m.monthsShort[idx], p.MonthDimmed(draft, idx)
	case calendarcore.ReelColCalendarDay:
		return p.CalendarDayEntry(draft, idx)
	case calendarcore.ReelColYear:
		yr := p.MinDay.Year() + idx
		return m.yearText(yr), false
	case calendarcore.ReelColHour:
		return p.HourText(idx), false
	case calendarcore.ReelColMinute:
		return p.MinuteText(idx), false
	case calendarcore.ReelColPeriod:
		if idx == 0 {
			return m.amText, false
		}
		return m.pmText, false
	}
	return "", false
}

type reelYearLabel struct {
	year  int
	valid bool
	text  string
}

func (m *reelMetricsCache) yearText(year int) string {
	slot := &m.yearLabels[year&15]
	if slot.valid && slot.year == year {
		return slot.text
	}
	slot.year = year
	slot.valid = true
	slot.text = strconv.Itoa(year)
	return slot.text
}

type reelDayLabel struct {
	day, today   int
	locale, text string
}

func (l *reelDayLabel) forDay(locale string, day, today time.Time) string {
	dayNum, todayNum := calendarcore.DateNumber(day), calendarcore.DateNumber(today)
	if l.locale == locale && l.day == dayNum && l.today == todayNum {
		return l.text
	}
	var label string
	if dayNum == todayNum {
		label, _ = formatRelativeDayWord(locale, day, today)
	}
	if label == "" {
		label = formatReelDate(locale, day, calendarcore.ReelRelativeDaySkeleton(day, today))
	}
	*l = reelDayLabel{day: dayNum, today: todayNum, locale: locale, text: label}
	return label
}
