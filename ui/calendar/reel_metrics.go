package calendar

import (
	"math"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func reelAlignToUI(a calendarcore.ReelAlign) ui.Align {
	switch a {
	case calendarcore.ReelAlignStart:
		return ui.Start
	case calendarcore.ReelAlignEnd:
		return ui.End
	default:
		return ui.Center
	}
}

type reelMetricsCache struct {
	layoutKey   reelLayoutKey
	colBuf      [calendarcore.MaxReelColumns]calendarcore.ReelColSpec
	colCount    int
	fontSize    float32
	dateTimeGap float32
	colonW      float32
	monthsShort [12]string
	monthsLong  [12]string
	dayLabels   [16]reelDayLabel
	amText      string
	pmText      string
	relDayW     float32
	monthW      float32
	calDayW     float32
	yearW       float32
	num2W       float32
	periodW     float32
}

func (m *reelMetricsCache) ensure(c *ui.Context, key reelLayoutKey, fontSize float32) {
	if m.layoutKey.locale == key.locale && m.layoutKey.family == key.family && m.fontSize == fontSize && m.num2W > 0 {
		return
	}
	locale := key.locale
	m.fontSize = fontSize

	measure := func(txt string) float32 {
		w, _ := c.MeasureText(0, ui.Span{Text: txt, Size: fontSize, Weight: 500, Features: "tnum"})
		return float32(math.Ceil(float64(w)))
	}

	m.monthW = 0
	for i := range 12 {
		sample := time.Date(2026, time.Month(i+1), 15, 12, 0, 0, 0, time.UTC)
		short := i18n.FormatDate(locale, sample, i18n.DateOptions{Skeleton: "MMM"})
		long := i18n.FormatDate(locale, sample, i18n.DateOptions{Skeleton: "MMMM"})
		m.monthsShort[i] = short
		m.monthsLong[i] = long
		m.monthW = max(m.monthW, measure(short))
	}

	m.amText = reelText(c, "AM", nil)
	m.pmText = reelText(c, "PM", nil)
	m.periodW = max(measure(m.amText), measure(m.pmText))

	m.num2W = max(measure("00"), measure("28"))
	m.calDayW = max(measure("30"), measure("31"))
	m.yearW = max(measure("2026"), measure("1999"))

	m.relDayW = 0
	for _, d := range []int{-1, 0, 1} {
		w := i18n.FormatRelativeTime(locale, float64(d), i18n.RelativeDay, i18n.RelativeTimeOptions{Auto: true})
		m.relDayW = max(m.relDayW, measure(w))
	}
	for _, sample := range []time.Time{
		time.Date(2026, time.September, 30, 12, 0, 0, 0, time.UTC),
		time.Date(2026, time.November, 28, 12, 0, 0, 0, time.UTC),
		time.Date(2026, time.December, 23, 12, 0, 0, 0, time.UTC),
	} {
		s := formatReelDate(locale, sample, "MMMEd")
		m.relDayW = max(m.relDayW, measure(s))
	}
}

type reelLayoutKey struct {
	locale, family       string
	fontSize, available  float32
	minDay, maxDay, step int
	layout               calendarcore.ReelLayout
	twentyFour           bool
}

func (m *reelMetricsCache) measureColumns(c *ui.Context, p calendarcore.ReelDomain, availableWidth, fontSize float32) ([]calendarcore.ReelColSpec, float32, float32, float32) {
	key := reelLayoutKey{
		locale: reelLocale(c), family: theme.TokensOf(c).Typography.UIFont, fontSize: fontSize, available: availableWidth,
		minDay: calendarcore.DateNumber(p.MinDay), maxDay: calendarcore.DateNumber(p.MaxDay), step: p.MinuteStep,
		layout: p.Layout, twentyFour: p.TwentyFour,
	}
	if m.colCount > 0 && m.layoutKey == key {
		return m.colBuf[:m.colCount], m.fontSize, m.dateTimeGap, m.colonW
	}
	columns, n := p.Columns()
	m.colBuf = columns
	specs := m.colBuf[:n]
	hasDateCols := calendarcore.ReelDateColumnCount(p.Layout) > 0
	fontSize, dateGap, colonW := calendarcore.FitColumnWidths(specs, hasDateCols, availableWidth, fontSize, func(fs float32) calendarcore.ReelTextWidths {
		m.ensure(c, key, fs)
		return calendarcore.ReelTextWidths{
			RelDay: m.relDayW,
			Month:  m.monthW,
			CalDay: m.calDayW,
			Year:   m.yearW,
			Num2:   m.num2W,
			Period: m.periodW,
		}
	})
	for i := range specs {
		specs[i].Label = reelText(c, specs[i].Label, nil)
	}
	m.layoutKey, m.colCount, m.dateTimeGap, m.colonW = key, n, dateGap, colonW
	return m.colBuf[:n], fontSize, dateGap, colonW
}
