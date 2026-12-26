package calendar

import (
	"math"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func reelAlignToStyle(a calendarcore.ReelAlign) s.Alignment {
	switch a {
	case calendarcore.ReelAlignStart:
		return s.Start
	case calendarcore.ReelAlignEnd:
		return s.End
	default:
		return s.Center
	}
}

func reelFontFamily(tok *theme.Tokens) string {
	if tok == nil {
		return ""
	}
	if tok.Native != nil && tok.Native.Font != "" {
		return tok.Native.Font
	}
	return tok.Typography.UIFont
}

type reelMetricsCache struct {
	layoutKey   reelLayoutKey
	colBuf      [calendarcore.MaxReelColumns]calendarcore.ReelColSpec
	colCount    int
	fontSize    float32
	dateTimeGap float32
	colonW      float32

	strLocale     string
	monthsReady   bool
	periodReady   bool
	relDayReady   bool
	monthsShort   [12]string
	monthsLong    [12]string
	relDaySamples [6]string
	amText        string
	pmText        string

	dayLabels  [16]reelDayLabel
	yearLabels [16]reelYearLabel

	tableHasSys  bool
	tableTextGen uint64
	textTable    textmeasure.Table
}

func measureReelTextWidth(c *ui.Context, table *textmeasure.Table, font string, txt string, fontSize float32, weight s.Weight, tabular bool) float32 {
	if txt == "" || c == nil {
		return 0
	}
	features := ""
	if tabular {
		features = "tnum"
	}
	w := textmeasure.WidthIn(c, table, txt, font, fontSize, weight, features)
	return float32(math.Ceil(float64(w)))
}

func (m *reelMetricsCache) ensureStrings(c *ui.Context, locale string, layout calendarcore.ReelLayout, twentyFour bool) {
	if m.strLocale != locale {
		m.strLocale = locale
		m.monthsReady = false
		m.periodReady = false
		m.relDayReady = false
	}
	if !twentyFour && !m.periodReady {
		m.amText = reelText(c, "AM", nil)
		m.pmText = reelText(c, "PM", nil)
		m.periodReady = true
	}
	if layout == calendarcore.ReelCalendar && !m.monthsReady {
		for i := range 12 {
			sample := time.Date(2026, time.Month(i+1), 15, 12, 0, 0, 0, time.UTC)
			m.monthsShort[i] = i18n.FormatDate(locale, sample, i18n.DateOptions{Skeleton: "MMM"})
			m.monthsLong[i] = i18n.FormatDate(locale, sample, i18n.DateOptions{Skeleton: "MMMM"})
		}
		m.monthsReady = true
	}
	if layout != calendarcore.ReelCalendar && layout != calendarcore.ReelTime && !m.relDayReady {
		for i, d := range []int{-1, 0, 1} {
			m.relDaySamples[i] = i18n.FormatRelativeTime(locale, float64(d), i18n.RelativeDay, i18n.RelativeTimeOptions{Auto: true})
		}
		for i, sample := range []time.Time{
			time.Date(2026, time.September, 30, 12, 0, 0, 0, time.UTC),
			time.Date(2026, time.November, 28, 12, 0, 0, 0, time.UTC),
			time.Date(2026, time.December, 23, 12, 0, 0, 0, time.UTC),
		} {
			m.relDaySamples[3+i] = formatReelDate(locale, sample, "MMMEd")
		}
		m.relDayReady = true
	}
}

func (m *reelMetricsCache) measureGroupWidths(c *ui.Context, key reelLayoutKey, fontSize float32) calendarcore.ReelTextWidths {
	if m.tableHasSys != key.hasSys || m.tableTextGen != key.textGen {
		m.textTable.Clear()
		m.tableHasSys = key.hasSys
		m.tableTextGen = key.textGen
	}
	if m.textTable.Cap == 0 {
		m.textTable.Cap = 128
	}
	m.ensureStrings(c, key.locale, key.layout, key.twentyFour)
	measure := func(txt string) float32 {
		return measureReelTextWidth(c, &m.textTable, key.family, txt, fontSize, s.Medium, true)
	}

	var w calendarcore.ReelTextWidths
	w.Num2 = max(measure("00"), measure("28"))
	if !key.twentyFour {
		w.Period = max(measure(m.amText), measure(m.pmText))
	}
	switch key.layout {
	case calendarcore.ReelCalendar:
		for i := range 12 {
			w.Month = max(w.Month, measure(m.monthsShort[i]))
		}
		w.CalDay = max(measure("30"), measure("31"))
		w.Year = max(measure("2026"), measure("1999"))
	case calendarcore.ReelTime:
	default:
		for _, sample := range m.relDaySamples {
			w.RelDay = max(w.RelDay, measure(sample))
		}
	}
	return w
}

type reelLayoutKey struct {
	locale, family       string
	fontSize, available  float32
	minDay, maxDay, step int
	layout               calendarcore.ReelLayout
	twentyFour           bool
	hasSys               bool
	textGen              uint64
}

func (m *reelMetricsCache) measureColumns(c *ui.Context, tok *theme.Tokens, p calendarcore.ReelDomain, availableWidth, fontSize float32) ([]calendarcore.ReelColSpec, float32, float32, float32) {
	font := reelFontFamily(tok)
	var (
		hasSys  bool
		textGen uint64
	)
	if c != nil {
		if sys := c.TextSystem(); sys != nil {
			hasSys = true
			textGen = sys.Generation()
		}
	}
	key := reelLayoutKey{
		locale: reelLocale(c), family: font, fontSize: fontSize, available: availableWidth,
		minDay: calendarcore.DateNumber(p.MinDay), maxDay: calendarcore.DateNumber(p.MaxDay), step: p.MinuteStep,
		layout: p.Layout, twentyFour: p.TwentyFour,
		hasSys: hasSys, textGen: textGen,
	}
	if m.colCount > 0 && m.layoutKey == key {
		return m.colBuf[:m.colCount], m.fontSize, m.dateTimeGap, m.colonW
	}
	columns, n := p.Columns()
	m.colBuf = columns
	specs := m.colBuf[:n]
	hasDateCols := calendarcore.ReelDateColumnCount(p.Layout) > 0
	fittedFontSize, dateGap, colonW := calendarcore.FitColumnWidths(specs, hasDateCols, availableWidth, fontSize, func(fs float32) calendarcore.ReelTextWidths {
		return m.measureGroupWidths(c, key, fs)
	})
	for i := range specs {
		specs[i].Label = reelText(c, specs[i].Label, nil)
	}
	m.layoutKey, m.colCount, m.fontSize, m.dateTimeGap, m.colonW = key, n, fittedFontSize, dateGap, colonW
	return m.colBuf[:n], fittedFontSize, dateGap, colonW
}
