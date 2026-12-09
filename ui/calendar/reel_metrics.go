package calendar

import (
	"math"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type reelColKind uint8

const (
	reelColRelativeDay reelColKind = iota
	reelColMonth
	reelColCalendarDay
	reelColYear
	reelColHour
	reelColMinute
	reelColPeriod
)

type reelColSpec struct {
	kind     reelColKind
	key      string
	label    string
	count    int
	cyclic   bool
	align    ui.Align
	pageStep int
	width    float32
	padL     float32
	padR     float32
}

const (
	reelColonWidth  float32 = 10
	reelDateTimeGap float32 = 16
)

type reelMetricsCache struct {
	layoutKey   reelLayoutKey
	specs       []reelColSpec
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

// columns defines the logical slots used to render and synchronize the draft.
func (p reelDomain) columns() ([maxReelColumns]reelColSpec, int) {
	var columns [maxReelColumns]reelColSpec
	specs := columns[:0]
	switch p.layout {
	case DateReelCalendar:
		if p.ymdOrder {
			specs = append(specs,
				reelColSpec{kind: reelColYear, key: "year", label: "Year", count: max(1, p.maxDay.Year()-p.minDay.Year()+1), align: ui.Center, pageStep: 10},
				reelColSpec{kind: reelColMonth, key: "month", label: "Month", count: 12, cyclic: true, align: ui.Center, pageStep: 3},
				reelColSpec{kind: reelColCalendarDay, key: "day", label: "Day", count: 31, align: ui.Center, pageStep: 7},
			)
		} else {
			specs = append(specs,
				reelColSpec{kind: reelColMonth, key: "month", label: "Month", count: 12, cyclic: true, align: ui.Center, pageStep: 3},
				reelColSpec{kind: reelColCalendarDay, key: "day", label: "Day", count: 31, align: ui.Center, pageStep: 7},
				reelColSpec{kind: reelColYear, key: "year", label: "Year", count: max(1, p.maxDay.Year()-p.minDay.Year()+1), align: ui.Center, pageStep: 10},
			)
		}
	case DateReelTime:
	default:
		specs = append(specs, reelColSpec{kind: reelColRelativeDay, key: "day", label: "Day", count: max(1, dateDays(p.minDay, p.maxDay)), align: ui.End, pageStep: 7})
	}
	hours, hourPage := 12, 3
	if p.twentyFour {
		hours, hourPage = 24, 6
	}
	minutes := 60 / p.minuteStep
	specs = append(specs,
		reelColSpec{kind: reelColHour, key: "hour", label: "Hour", count: hours, cyclic: true, align: ui.End, pageStep: hourPage},
		reelColSpec{kind: reelColMinute, key: "minute", label: "Minute", count: minutes, cyclic: minutes >= 6, align: ui.Start, pageStep: max(1, 15/p.minuteStep)},
	)
	if !p.twentyFour {
		specs = append(specs, reelColSpec{kind: reelColPeriod, key: "period", label: "Period", count: 2, align: ui.Start, pageStep: 1})
	}
	return columns, len(specs)
}

type reelLayoutKey struct {
	locale, family       string
	fontSize, available  float32
	minDay, maxDay, step int
	layout               DateReelLayout
	twentyFour           bool
}

func (m *reelMetricsCache) measureColumns(c *ui.Context, p reelDomain, availableWidth, fontSize float32) ([]reelColSpec, float32, float32, float32) {
	key := reelLayoutKey{
		locale: reelLocale(c), family: theme.TokensOf(c).Typography.UIFont, fontSize: fontSize, available: availableWidth,
		minDay: dateNumber(p.minDay), maxDay: dateNumber(p.maxDay), step: p.minuteStep,
		layout: p.layout, twentyFour: p.twentyFour,
	}
	if m.specs != nil && m.layoutKey == key {
		return m.specs, m.fontSize, m.dateTimeGap, m.colonW
	}
	columns, n := p.columns()
	specs := columns[:n]
	hasDateCols := reelDateColumnCount(p.layout) > 0
	var dateGap, colonW float32
	for {
		m.ensure(c, key, fontSize)
		dateGap = 0
		if hasDateCols {
			dateGap = reelDateTimeGap
		}
		colonW = reelColonWidth
		total := dateGap + colonW
		for i := range specs {
			sp := &specs[i]
			switch sp.kind {
			case reelColRelativeDay:
				sp.width, sp.padL, sp.padR = m.relDayW+24, 10, 14
			case reelColMonth:
				sp.width, sp.padL, sp.padR = m.monthW+20, 10, 10
			case reelColCalendarDay:
				sp.width, sp.padL, sp.padR = m.calDayW+18, 9, 9
			case reelColYear:
				sp.width, sp.padL, sp.padR = m.yearW+22, 11, 11
			case reelColHour:
				sp.width, sp.padL, sp.padR = m.num2W+16, 12, 4
			case reelColMinute:
				sp.width, sp.padL, sp.padR = m.num2W+16, 4, 12
			case reelColPeriod:
				sp.width, sp.padL, sp.padR = m.periodW+22, 10, 12
			}
			total += sp.width
		}
		if total <= availableWidth || availableWidth <= 0 {
			break
		}
		if fontSize > 14.5 {
			// Quantized text widths can exceed the available width by a fraction of a pixel.
			fontSize = max(float32(14), min(fontSize-0.25, fontSize*availableWidth/total))
			continue
		}
		scale := availableWidth / total
		dateGap = float32(math.Floor(float64(dateGap * scale)))
		colonW = max(float32(6), float32(math.Floor(float64(colonW*scale))))
		for i := range specs {
			specs[i].width = float32(math.Floor(float64(specs[i].width * scale)))
			specs[i].padL *= scale
			specs[i].padR *= scale
		}
		break
	}
	for i := range specs {
		specs[i].label = reelText(c, specs[i].label, nil)
	}
	m.layoutKey, m.specs, m.dateTimeGap, m.colonW = key, specs, dateGap, colonW
	return specs, fontSize, dateGap, colonW
}

func reelDateColumnCount(layout DateReelLayout) int {
	switch layout {
	case DateReelCalendar:
		return 3
	case DateReelTime:
		return 0
	default:
		return 1
	}
}
