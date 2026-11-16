package calendar

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"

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

type reelColumnState struct {
	target           float32
	shown            float32
	flingVel         float32
	useFlingVel      bool
	forceJump        bool
	dragging         bool
	dragMoved        bool
	pointerDown      bool
	suppressHold     bool
	dragAccum        float32
	dragRaw          float32
	dragOriginTarget float32
	wheelAcc         float32
	wheelAt          time.Time
	typeBuf          string
	typeAt           time.Time
}

func (c *reelColumnState) halt() {
	if c.dragging || c.pointerDown {
		c.suppressHold = true
	}
	c.flingVel = 0
	c.useFlingVel = false
	c.dragging = false
	c.dragMoved = false
	c.dragAccum = 0
	c.wheelAcc = 0
	c.typeBuf = ""
	c.shown = c.target
	c.forceJump = true
}

type reelMetricsCache struct {
	locale      string
	fontSize    float32
	monthsShort [12]string
	monthsLong  [12]string
	amText      string
	pmText      string
	relDayW     float32
	monthW      float32
	calDayW     float32
	yearW       float32
	num2W       float32
	periodW     float32
}

func (m *reelMetricsCache) ensure(c *ui.Context, fontSize float32) {
	locale := reelLocale(c)
	if m.locale == locale && m.fontSize == fontSize && m.num2W > 0 {
		return
	}
	m.locale = locale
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
		s := i18n.FormatDate(locale, sample, i18n.DateOptions{Skeleton: "MMMEd"})
		m.relDayW = max(m.relDayW, measure(s))
	}
}

type reelStageParams struct {
	today          time.Time
	minDay         time.Time
	maxDay         time.Time
	constraints    DateConstraints
	layout         DateReelLayout
	twentyFour     bool
	minuteStep     int
	accent         ui.Color
	disabled       bool
	readOnly       bool
	reduced        bool
	compact        bool
	shortViewport  bool
	availableWidth float32
	onConfirmKey   func()
}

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

func buildReelSpecs(c *ui.Context, s *DateReelState, p reelStageParams, fontSize float32) ([]reelColSpec, float32) {
	s.metrics.ensure(c, fontSize)
	m := &s.metrics
	hourCount := 12
	hourPage := 3
	if p.twentyFour {
		hourCount = 24
		hourPage = 6
	}
	minCount := 60 / p.minuteStep
	minPage := max(1, 15/p.minuteStep)

	specs := make([]reelColSpec, 0, maxReelColumns)
	if p.layout == DateReelCalendar {
		yearCount := max(1, p.maxDay.Year()-p.minDay.Year()+1)
		specs = append(specs,
			reelColSpec{
				kind: reelColMonth, key: "month", label: reelText(c, "Month", nil),
				count: 12, cyclic: true, align: ui.Center, pageStep: 3,
				width: m.monthW + 20, padL: 10, padR: 10,
			},
			reelColSpec{
				kind: reelColCalendarDay, key: "day", label: reelText(c, "Day", nil),
				count: 31, cyclic: false, align: ui.Center, pageStep: 7,
				width: m.calDayW + 18, padL: 9, padR: 9,
			},
			reelColSpec{
				kind: reelColYear, key: "year", label: reelText(c, "Year", nil),
				count: yearCount, cyclic: false, align: ui.Center, pageStep: 10,
				width: m.yearW + 22, padL: 11, padR: 11,
			},
		)
	} else if p.layout != DateReelTime {
		dayCount := max(1, dateDays(p.minDay, p.maxDay))
		specs = append(specs, reelColSpec{
			kind: reelColRelativeDay, key: "day", label: reelText(c, "Day", nil),
			count: dayCount, cyclic: false, align: ui.End, pageStep: 7,
			width: m.relDayW + 28, padL: 10, padR: 18,
		})
	}

	specs = append(specs,
		reelColSpec{
			kind: reelColHour, key: "hour", label: reelText(c, "Hour", nil),
			count: hourCount, cyclic: true, align: ui.End, pageStep: hourPage,
			width: m.num2W + 22, padL: 12, padR: 10,
		},
		reelColSpec{
			kind: reelColMinute, key: "minute", label: reelText(c, "Minute", nil),
			count: minCount, cyclic: minCount >= 6, align: ui.Start, pageStep: minPage,
			width: m.num2W + 22, padL: 10, padR: 12,
		},
	)
	if !p.twentyFour {
		specs = append(specs, reelColSpec{
			kind: reelColPeriod, key: "period", label: reelText(c, "Period", nil),
			count: 2, cyclic: false, align: ui.Start, pageStep: 1,
			width: m.periodW + 22, padL: 10, padR: 12,
		})
	}

	var total float32
	for _, sp := range specs {
		total += sp.width
	}
	if total > p.availableWidth && p.availableWidth > 0 {
		// Try smaller font first when cramped (such as 6 calendar drums in a 320 DIP phone).
		if fontSize > 14.5 {
			smaller := max(float32(14), fontSize*p.availableWidth/total)
			return buildReelSpecs(c, s, p, smaller)
		}
		scale := p.availableWidth / total
		for i := range specs {
			specs[i].width = float32(math.Floor(float64(specs[i].width * scale)))
			specs[i].padL *= scale
			specs[i].padR *= scale
		}
	}
	return specs, fontSize
}

func draftIndexForColumn(draft, minDay time.Time, kind reelColKind, twentyFour bool, step int) int {
	switch kind {
	case reelColRelativeDay:
		return max(0, dateDays(minDay, draft)-1)
	case reelColMonth:
		return int(draft.Month()) - 1
	case reelColCalendarDay:
		return draft.Day() - 1
	case reelColYear:
		return max(0, draft.Year()-minDay.Year())
	case reelColHour:
		if twentyFour {
			return draft.Hour()
		}
		return draft.Hour() % 12
	case reelColMinute:
		return (draft.Minute() / step) % (60 / step)
	case reelColPeriod:
		if draft.Hour() >= 12 {
			return 1
		}
		return 0
	default:
		return 0
	}
}

func (s *DateReelState) syncColumns(today, minDay, maxDay time.Time, layout DateReelLayout, twentyFour bool, step int, direct bool) {
	_ = today
	var kinds [maxReelColumns]struct {
		kind   reelColKind
		count  int
		cyclic bool
	}
	n := 0
	if layout == DateReelCalendar {
		yearCount := max(1, maxDay.Year()-minDay.Year()+1)
		kinds[0] = struct {
			kind   reelColKind
			count  int
			cyclic bool
		}{reelColMonth, 12, true}
		kinds[1] = struct {
			kind   reelColKind
			count  int
			cyclic bool
		}{reelColCalendarDay, 31, false}
		kinds[2] = struct {
			kind   reelColKind
			count  int
			cyclic bool
		}{reelColYear, yearCount, false}
		n = 3
	} else if layout != DateReelTime {
		dayCount := max(1, dateDays(minDay, maxDay))
		kinds[0] = struct {
			kind   reelColKind
			count  int
			cyclic bool
		}{reelColRelativeDay, dayCount, false}
		n = 1
	}
	hourCount := 12
	if twentyFour {
		hourCount = 24
	}
	minCount := 60 / step
	kinds[n] = struct {
		kind   reelColKind
		count  int
		cyclic bool
	}{reelColHour, hourCount, true}
	n++
	kinds[n] = struct {
		kind   reelColKind
		count  int
		cyclic bool
	}{reelColMinute, minCount, minCount >= 6}
	n++
	if !twentyFour {
		kinds[n] = struct {
			kind   reelColKind
			count  int
			cyclic bool
		}{reelColPeriod, 2, false}
		n++
	}

	shapeChanged := s.lastColCount != n || s.lastLayout != layout || s.lastTwentyFour != twentyFour || s.lastStep != step
	if shapeChanged {
		oldDateCols := reelDateColumnCount(s.lastLayout)
		newDateCols := reelDateColumnCount(layout)
		if s.focusCol >= oldDateCols {
			s.focusCol = newDateCols + s.focusCol - oldDateCols
		} else if layout != s.lastLayout {
			s.focusCol = 0
		}
		for i := range s.cols {
			s.cols[i].halt()
		}
	}

	s.lastColCount = n
	s.lastLayout = layout
	s.lastTwentyFour = twentyFour
	s.lastStep = step
	s.lastTodayNum = dateNumber(today)
	s.lastMinDayNum = dateNumber(minDay)
	s.lastMaxDayNum = dateNumber(maxDay)
	if shapeChanged {
		direct = true
		if s.focusCol >= n {
			s.focusCol = max(0, n-1)
		}
	}

	for i := 0; i < n; i++ {
		col := &s.cols[i]
		info := kinds[i]
		want := draftIndexForColumn(s.draft, minDay, info.kind, twentyFour, step)
		want = max(0, min(info.count-1, want))
		if direct {
			col.target = float32(want)
			col.shown = float32(want)
			col.forceJump = true
			col.flingVel = 0
			col.useFlingVel = false
			col.dragging = false
			continue
		}
		if info.cyclic && info.count > 0 {
			curRound := int(math.Round(float64(col.target)))
			curMod := modFloor(curRound, info.count)
			diff := want - curMod
			if diff > info.count/2 {
				diff -= info.count
			} else if diff < -info.count/2 {
				diff += info.count
			}
			col.target = float32(curRound + diff)
		} else {
			col.target = float32(want)
		}
	}
}

func (s *DateReelState) applySlotTarget(colIdx int, specs []reelColSpec, rawSlot int, p reelStageParams, snapActive bool) {
	if colIdx < 0 || colIdx >= len(specs) {
		return
	}
	sp := specs[colIdx]
	col := &s.cols[colIdx]

	var discrete int
	if sp.cyclic {
		discrete = modFloor(rawSlot, sp.count)
		if snapActive {
			col.target = float32(rawSlot)
		}
	} else {
		maxIdx := sp.count - 1
		if sp.kind == reelColCalendarDay {
			maxIdx = daysInMonth(s.draft.Year(), s.draft.Month()) - 1
		}
		clampedSlot := max(0, min(maxIdx, rawSlot))
		discrete = clampedSlot
		if snapActive {
			col.target = float32(clampedSlot)
		}
	}

	loc := s.draft.Location()
	yr, mo, dy := s.draft.Year(), s.draft.Month(), s.draft.Day()
	hr, mn := s.draft.Hour(), s.draft.Minute()

	switch sp.kind {
	case reelColRelativeDay:
		d := p.minDay.AddDate(0, 0, discrete)
		yr, mo, dy = d.Year(), d.Month(), d.Day()
	case reelColMonth:
		mo = time.Month(discrete + 1)
		dy = min(dy, daysInMonth(yr, mo))
	case reelColCalendarDay:
		dy = min(discrete+1, daysInMonth(yr, mo))
	case reelColYear:
		yr = p.minDay.Year() + discrete
		dy = min(dy, daysInMonth(yr, mo))
	case reelColHour:
		if p.twentyFour {
			hr = discrete
		} else {
			period := hr / 12
			hr = period*12 + discrete
		}
	case reelColMinute:
		mn = discrete * p.minuteStep
	case reelColPeriod:
		hr = discrete*12 + (hr % 12)
	}

	candidate := time.Date(yr, mo, dy, hr, mn, 0, 0, loc)
	resolved, _ := resolveReelMoment(candidate, p.minDay, p.maxDay, p.constraints, p.layout)
	changed := !sameWallMoment(s.draft, resolved)
	s.draft = resolved
	if changed {
		s.pendingSpeak = true
	}

	// Sync sibling columns (e.g. clamping Feb 30 -> Feb 28/29 or constrained bounds)
	// without overwriting the active cyclic column's unwrapped turn count.
	for i := range specs {
		if i == colIdx && sp.cyclic && snapActive {
			// Only adjust if clampMomentToValidDay actually altered this column's value.
			actual := draftIndexForColumn(s.draft, p.minDay, sp.kind, p.twentyFour, p.minuteStep)
			if actual != discrete {
				s.cols[i].target = float32(actual)
			}
			continue
		}
		if i == colIdx && !snapActive {
			continue
		}
		other := specs[i]
		want := draftIndexForColumn(s.draft, p.minDay, other.kind, p.twentyFour, p.minuteStep)
		if other.cyclic {
			curRound := int(math.Round(float64(s.cols[i].target)))
			diff := want - modFloor(curRound, other.count)
			if diff > other.count/2 {
				diff -= other.count
			} else if diff < -other.count/2 {
				diff += other.count
			}
			s.cols[i].target = float32(curRound + diff)
		} else {
			s.cols[i].target = float32(want)
		}
	}
}

func formatSlotEntry(c *ui.Context, m *reelMetricsCache, sp reelColSpec, idx int, draft time.Time, p reelStageParams) (text string, dimmed bool) {
	locale := reelLocale(c)
	switch sp.kind {
	case reelColRelativeDay:
		d := p.minDay.AddDate(0, 0, idx)
		dimmed = !dayAllowed(d, p.minDay, p.maxDay, p.constraints)
		if word, ok := formatRelativeDayWord(locale, d, p.today); ok && diffAbsDays(p.today, d) <= 0 {
			// Show "Today" in the drum, while Tomorrow/other days show "Fri, Sep 25"
			// on the drum so weekday + date remain scannable, and "Tomorrow" reads in Headline!
			return word, dimmed
		}
		skel := "MMMEd"
		if d.Year() != p.today.Year() && diffAbsDays(p.today, d) > 300 {
			skel = "yMMMd"
		}
		return i18n.FormatDate(locale, d, i18n.DateOptions{Skeleton: skel}), dimmed
	case reelColMonth:
		mo := time.Month(idx + 1)
		text = m.monthsShort[idx]
		lastDay := daysInMonth(draft.Year(), mo)
		monthFirst := time.Date(draft.Year(), mo, 1, 0, 0, 0, 0, draft.Location())
		monthLast := time.Date(draft.Year(), mo, lastDay, 0, 0, 0, 0, draft.Location())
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
		d := time.Date(draft.Year(), draft.Month(), dayNum, 0, 0, 0, 0, draft.Location())
		dimmed = !dayAllowed(d, p.minDay, p.maxDay, p.constraints)
		return text, dimmed
	case reelColYear:
		yr := p.minDay.Year() + idx
		text = strconv.Itoa(yr)
		yrStart := time.Date(yr, time.January, 1, 0, 0, 0, 0, draft.Location())
		yrEnd := time.Date(yr, time.December, 31, 0, 0, 0, 0, draft.Location())
		if dateNumber(yrEnd) < dateNumber(p.minDay) || dateNumber(yrStart) > dateNumber(p.maxDay) {
			dimmed = true
		}
		return text, dimmed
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

func diffAbsDays(a, b time.Time) int {
	d := dateDays(a, b) - 1
	if d < 0 {
		return -d
	}
	return d
}

func columnBoundsRange(sp reelColSpec, draft time.Time, p reelStageParams) (lo, hi int) {
	switch sp.kind {
	case reelColCalendarDay:
		return 0, max(0, daysInMonth(draft.Year(), draft.Month())-1)
	default:
		return 0, max(0, sp.count-1)
	}
}

func matchTypeahead(c *ui.Context, m *reelMetricsCache, sp reelColSpec, buf string, draft time.Time, p reelStageParams) (int, bool) {
	q := strings.TrimSpace(strings.ToLower(buf))
	if q == "" {
		return 0, false
	}

	allDigits := true
	for _, r := range q {
		if !unicode.IsDigit(r) {
			allDigits = false
			break
		}
	}

	if allDigits {
		n, err := strconv.Atoi(q)
		if err == nil {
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
					if n == 0 && len(q) == 2 {
						return 0, true
					}
				}
			case reelColMinute:
				if n >= 0 && n <= 59 {
					slot := int(math.Round(float64(n)/float64(p.minuteStep))) % sp.count
					return slot, true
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
					if yrStr == q || (len(q) >= 3 && strings.HasPrefix(yrStr, q)) {
						return i, true
					}
				}
			case reelColRelativeDay:
				// Match day-of-month near current draft first.
				curIdx := draftIndexForColumn(draft, p.minDay, reelColRelativeDay, p.twentyFour, p.minuteStep)
				for dist := 0; dist < min(sp.count, 40); dist++ {
					cand := (curIdx + dist) % sp.count
					d := p.minDay.AddDate(0, 0, cand)
					if d.Day() == n && dayAllowed(d, p.minDay, p.maxDay, p.constraints) {
						return cand, true
					}
				}
			}
		}
		if len(q) > 1 {
			return matchTypeahead(c, m, sp, q[len(q)-1:], draft, p)
		}
		return 0, false
	}

	switch sp.kind {
	case reelColPeriod:
		amLower := strings.ToLower(m.amText)
		pmLower := strings.ToLower(m.pmText)
		if strings.HasPrefix(amLower, q) || strings.HasPrefix("am", q) {
			return 0, true
		}
		if strings.HasPrefix(pmLower, q) || strings.HasPrefix("pm", q) {
			return 1, true
		}
	case reelColMonth:
		for i := range 12 {
			if strings.HasPrefix(strings.ToLower(m.monthsShort[i]), q) ||
				strings.HasPrefix(strings.ToLower(m.monthsLong[i]), q) {
				return i, true
			}
		}
	case reelColRelativeDay:
		locale := reelLocale(c)
		for _, off := range []int{0, 1, -1} {
			d := p.today.AddDate(0, 0, off)
			idx := dateDays(p.minDay, d) - 1
			if idx >= 0 && idx < sp.count && dayAllowed(d, p.minDay, p.maxDay, p.constraints) {
				word, _ := formatRelativeDayWord(locale, d, p.today)
				if word != "" && strings.HasPrefix(strings.ToLower(word), q) {
					return idx, true
				}
			}
		}
		curIdx := draftIndexForColumn(draft, p.minDay, reelColRelativeDay, p.twentyFour, p.minuteStep)
		for dist := 1; dist <= min(14, sp.count); dist++ {
			cand := curIdx + dist
			if cand >= sp.count {
				break
			}
			d := p.minDay.AddDate(0, 0, cand)
			if !dayAllowed(d, p.minDay, p.maxDay, p.constraints) {
				continue
			}
			lbl := strings.ToLower(i18n.FormatDate(locale, d, i18n.DateOptions{Skeleton: "MMMEd"}))
			if strings.HasPrefix(lbl, q) {
				return cand, true
			}
		}
	}
	return 0, false
}

const (
	reelPitchRad = math.Pi / 9.0 // 20 degrees per slot -> 9 slots across [-80°, +80°]
)

var reelSnapSpring = ui.Animation{
	Spring: ui.SpringOptions{
		Duration:  320 * time.Millisecond,
		Bounce:    0,
		Precision: 0.001,
	},
}

func renderReelStage(c *ui.Context, s *DateReelState, p reelStageParams) (anyMoving bool) {
	t := c.Theme()
	pal := theme.Colors(t.Dark)

	rowH := float32(42)
	fontSize := float32(20)
	stageRows := float32(5.6) // ~235.2 DIP matching the reel
	if p.compact {
		rowH = 36
		fontSize = 17
	}
	if p.shortViewport {
		rowH = 34
		fontSize = 16
		stageRows = 4.6 // ~156 DIP so short windows never clip lens or Confirm
	}
	stageH := float32(math.Round(float64(rowH * stageRows)))
	cylRadius := rowH / float32(math.Sin(reelPitchRad))

	specs, resolvedFont := buildReelSpecs(c, s, p, fontSize)
	fontSize = resolvedFont
	m := &s.metrics
	rtl := c.Direction() == ui.RightToLeft

	stage := ui.Box(c).FillWidth().Height(stageH).Clip()
	dark := t.Dark
	borderColor := t.Border
	lensFill := t.Text.Alpha(0.035)
	lensTopGlow := ui.RGBA(255, 255, 255, 0.68)
	lensShadow := ui.RGBA(0, 0, 0, 0.035)
	if dark {
		lensFill = ui.RGBA(255, 255, 255, 0.055)
		borderColor = ui.RGBA(255, 255, 255, 0.11)
		lensTopGlow = ui.RGBA(255, 255, 255, 0.06)
		lensShadow = ui.RGBA(0, 0, 0, 0.22)
	}

	stage.Draw(func(painter *ui.Painter, r ui.Rect) {
		lens := ui.Rect{
			X: r.X,
			Y: r.Y + (r.H-rowH)/2,
			W: r.W,
			H: rowH,
		}
		const lensRadius = 10
		painter.Shadow(lens, lensRadius, 0, 1, 2, 0, lensShadow)
		painter.Fill(lens, lensFill, lensRadius)
		painter.Stroke(lens, borderColor, lensRadius, 1)
		if lens.W > 20 {
			painter.Line(lens.X+lensRadius, lens.Y+1, lens.X+lens.W-lensRadius, lens.Y+1, 1, lensTopGlow)
		}
	})

	stage.Children(func() {
		c.Key("reels")
		ui.Row(c).Fill().Justify(ui.Center).AlignItems(ui.Center).Gap(0).Children(func() {
			for colIdx, sp := range specs {
				c.Key(sp.key)
				col := &s.cols[colIdx]
				idxCopy := colIdx
				specCopy := sp

				curDiscrete := draftIndexForColumn(s.draft, p.minDay, specCopy.kind, p.twentyFour, p.minuteStep)
				valText, _ := formatSlotEntry(c, m, specCopy, curDiscrete, s.draft, p)
				loBound, hiBound := columnBoundsRange(specCopy, s.draft, p)

				elem := ui.Box(c).
					Size(specCopy.width, stageH).
					Shrink(0).
					Radius(8).
					Focusable().
					FocusRing(true).
					FocusRingOffset(-2).
					Role(ui.RoleStepper).
					Label(specCopy.label).
					Value(valText).
					Range(float64(loBound), float64(hiBound), float64(curDiscrete)).
					Step(1).
					Disabled(p.disabled).
					ReadOnly(p.readOnly).
					Bind(&s.handles[idxCopy])

				if !p.disabled && !p.readOnly {
					elem.Cursor(ui.CursorPointer)
				}

				if s.requestFocus && s.focusCol == idxCopy && !p.disabled {
					s.handles[idxCopy].Focus(c)
					s.requestFocus = false
				}

				// 1. Pointer drag, rubber-band, fling inertia, and press cancel.
				_, dy, held := elem.Dragged()
				if !held {
					col.pointerDown = false
				}
				if !p.disabled && !p.readOnly {
					if col.suppressHold {
						if !held {
							col.suppressHold = false
						}
					} else if held {
						if !col.dragging {
							col.dragging = true
							col.dragMoved = false
							col.dragAccum = 0
							col.dragOriginTarget = col.target
							col.dragRaw = col.shown
							col.wheelAcc = 0
							s.dragOriginDraft = s.draft
						}
						if dy != 0 {
							col.dragAccum += float32(math.Abs(float64(dy)))
							if col.dragAccum > 2.5 {
								col.dragMoved = true
							}
							col.dragRaw -= dy / rowH
							nearest := int(math.Round(float64(col.dragRaw)))
							s.applySlotTarget(idxCopy, specs, nearest, p, false)
						}
					} else if col.dragging {
						switch {
						case elem.PressCanceled():
							s.abortDrag(p.today, p.minDay, p.maxDay, p.constraints, p.layout, p.twentyFour, p.minuteStep)
						default:
							col.dragging = false
							if col.dragMoved {
								_, vy, ended := elem.DragEnded()
								if ended {
									vRows := float32(0)
									if !p.reduced {
										vRows = max(-48, min(48, -vy/rowH))
									}
									projected := col.dragRaw
									if !p.reduced && math.Abs(float64(vRows)) > 1.2 {
										projected = ui.Project(col.dragRaw, vRows)
										projected = max(col.dragRaw-24, min(col.dragRaw+24, projected))
									}
									snapped := int(math.Round(float64(projected)))
									s.applySlotTarget(idxCopy, specs, snapped, p, true)
									col.flingVel = vRows
									col.useFlingVel = !p.reduced && math.Abs(float64(vRows)) > 0.5
								} else {
									snapped := int(math.Round(float64(col.dragRaw)))
									s.applySlotTarget(idxCopy, specs, snapped, p, true)
								}
							}
						}
					} else if elem.PressCanceled() {
						col.wheelAcc = 0
					}
				} else {
					if !held {
						col.suppressHold = false
					}
					if col.dragging {
						s.abortDrag(p.today, p.minDay, p.maxDay, p.constraints, p.layout, p.twentyFour, p.minuteStep)
					}
				}

				// 2. Keyboard navigation, typeahead, wheel/trackpad scrolling, and slot tap.
				elem.HandleInput(func(ev ui.InputEvent) bool {
					if ev.Kind == ui.InputPointerUp && ev.Canceled {
						col.pointerDown = false
						col.suppressHold = false
						if col.dragging {
							s.abortDrag(p.today, p.minDay, p.maxDay, p.constraints, p.layout, p.twentyFour, p.minuteStep)
						}
						col.wheelAcc = 0
						return false
					}
					if ev.Kind == ui.InputPointerUp && ev.Button == 0 {
						col.pointerDown = false
						if p.disabled || p.readOnly || col.dragMoved || col.suppressHold {
							return false
						}
						dy := ev.Y - stageH/2
						if float32(math.Abs(float64(dy))) < rowH*0.45 {
							return false
						}
						centerSlot := int(math.Floor(float64(col.shown) + 0.5))
						bestK := 0
						bestDist := float32(1e9)
						for k := -4; k <= 4; k++ {
							if k == 0 {
								continue
							}
							slot := centerSlot + k
							if !specCopy.cyclic && (slot < 0 || slot >= specCopy.count) {
								continue
							}
							delta := float32(slot) - col.shown
							theta := float64(delta) * reelPitchRad
							if math.Abs(theta) >= math.Pi/2-0.02 {
								continue
							}
							ySlot := cylRadius * float32(math.Sin(theta))
							dist := float32(math.Abs(float64(dy - ySlot)))
							if dist < bestDist && dist <= rowH*0.85 {
								bestDist = dist
								bestK = k
							}
						}
						if bestK != 0 {
							s.applySlotTarget(idxCopy, specs, centerSlot+bestK, p, true)
							return true
						}
						return false
					}
					if p.disabled {
						return false
					}
					switch ev.Kind {
					case ui.InputPointerDown:
						if ev.Button == 0 {
							col.pointerDown = true
							col.suppressHold = false
							col.dragMoved = false
							s.focusCol = idxCopy
							s.handles[idxCopy].Focus(c)
						}
						return false

					case ui.InputScroll:
						// Always consume vertical wheel/trackpad over an enabled reel so the
						// behind page or outer scroll container never scrolls while spinning.
						if ev.DY == 0 {
							return false
						}
						if p.readOnly {
							return true
						}
						if !ev.Precise {
							col.wheelAcc = 0
							steps := int(math.Round(float64(ev.DY) / 40.0))
							if steps == 0 {
								if ev.DY > 0 {
									steps = 1
								} else {
									steps = -1
								}
							}
							steps = max(-4, min(4, steps))
							curTarget := int(math.Round(float64(col.target)))
							s.applySlotTarget(idxCopy, specs, curTarget+steps, p, true)
							return true
						}
						if ev.Time.Sub(col.wheelAt) > 260*time.Millisecond || (col.wheelAcc != 0 && (ev.DY > 0) != (col.wheelAcc > 0)) {
							col.wheelAcc = 0
						}
						col.wheelAt = ev.Time
						col.wheelAcc += ev.DY
						threshold := rowH * 0.62
						steps := int(col.wheelAcc / threshold)
						if steps != 0 {
							col.wheelAcc -= float32(steps) * threshold
							curTarget := int(math.Round(float64(col.target)))
							s.applySlotTarget(idxCopy, specs, curTarget+steps, p, true)
						}
						return true

					case ui.InputKeyDown:
						if ev.Mods&(ui.Ctrl|ui.Alt|ui.Super) != 0 {
							return false
						}
						leftKey, rightKey := ui.KeyLeft, ui.KeyRight
						if rtl {
							leftKey, rightKey = ui.KeyRight, ui.KeyLeft
						}
						switch ev.Key {
						case leftKey:
							if idxCopy > 0 {
								s.focusCol = idxCopy - 1
								s.handles[idxCopy-1].Focus(c)
							}
							return true
						case rightKey:
							if idxCopy+1 < len(specs) {
								s.focusCol = idxCopy + 1
								s.handles[idxCopy+1].Focus(c)
							}
							return true
						case ui.KeyUp:
							if !p.readOnly {
								curTarget := int(math.Round(float64(col.target)))
								s.applySlotTarget(idxCopy, specs, curTarget-1, p, true)
							}
							return true
						case ui.KeyDown:
							if !p.readOnly {
								curTarget := int(math.Round(float64(col.target)))
								s.applySlotTarget(idxCopy, specs, curTarget+1, p, true)
							}
							return true
						case ui.KeyPageUp:
							if !p.readOnly {
								curTarget := int(math.Round(float64(col.target)))
								s.applySlotTarget(idxCopy, specs, curTarget-specCopy.pageStep, p, true)
							}
							return true
						case ui.KeyPageDown:
							if !p.readOnly {
								curTarget := int(math.Round(float64(col.target)))
								s.applySlotTarget(idxCopy, specs, curTarget+specCopy.pageStep, p, true)
							}
							return true
						case ui.KeyHome:
							if !p.readOnly {
								lo, _ := columnBoundsRange(specCopy, s.draft, p)
								if specCopy.cyclic {
									curRound := int(math.Round(float64(col.target)))
									base := curRound - modFloor(curRound, specCopy.count)
									s.applySlotTarget(idxCopy, specs, base+lo, p, true)
								} else {
									s.applySlotTarget(idxCopy, specs, lo, p, true)
								}
							}
							return true
						case ui.KeyEnd:
							if !p.readOnly {
								_, hi := columnBoundsRange(specCopy, s.draft, p)
								if specCopy.cyclic {
									curRound := int(math.Round(float64(col.target)))
									base := curRound - modFloor(curRound, specCopy.count)
									s.applySlotTarget(idxCopy, specs, base+hi, p, true)
								} else {
									s.applySlotTarget(idxCopy, specs, hi, p, true)
								}
							}
							return true
						case ui.KeyEnter:
							if !p.readOnly && p.onConfirmKey != nil {
								p.onConfirmKey()
								return true
							}
						}
						return false

					case ui.InputText:
						if p.readOnly || ev.Text == "" {
							return false
						}
						if ev.Time.Sub(col.typeAt) > 750*time.Millisecond {
							col.typeBuf = ""
						}
						col.typeAt = ev.Time
						for _, r := range ev.Text {
							if unicode.IsLetter(r) || unicode.IsDigit(r) {
								col.typeBuf += string(r)
							}
						}
						if runes := []rune(col.typeBuf); len(runes) > 6 {
							col.typeBuf = string(runes[len(runes)-6:])
						}
						if col.typeBuf == "" {
							return false
						}
						if matched, ok := matchTypeahead(c, m, specCopy, col.typeBuf, s.draft, p); ok {
							if specCopy.cyclic {
								curRound := int(math.Round(float64(col.target)))
								diff := matched - modFloor(curRound, specCopy.count)
								if diff > specCopy.count/2 {
									diff -= specCopy.count
								} else if diff < -specCopy.count/2 {
									diff += specCopy.count
								}
								s.applySlotTarget(idxCopy, specs, curRound+diff, p, true)
							} else {
								s.applySlotTarget(idxCopy, specs, matched, p, true)
							}
							return true
						}
						return false
					}
					return false
				})

				// 3. Resolve visual shown position (rubber-band while dragged, spring at rest).
				var shown float32
				switch {
				case p.disabled || p.reduced || col.forceJump:
					col.forceJump = false
					col.useFlingVel = false
					shown = elem.Jump("pos", col.target)
				case col.dragging && col.dragMoved:
					vis := col.dragRaw
					if !specCopy.cyclic {
						_, hi := columnBoundsRange(specCopy, s.draft, p)
						vis = ui.Rubberband(vis, 0, float32(hi), 2.1)
					}
					shown = elem.Jump("pos", vis)
				default:
					anim := reelSnapSpring
					if col.useFlingVel {
						anim.Spring.Velocity = col.flingVel
						col.useFlingVel = false
					}
					shown = elem.AnimateTo("pos", col.target, anim)
					if specCopy.cyclic && elem.Settled("pos") && math.Abs(float64(shown-col.target)) < 0.002 {
						canonInt := modFloor(int(math.Round(float64(col.target))), specCopy.count)
						canon := float32(canonInt)
						if col.target != canon {
							col.target = canon
							shown = elem.Jump("pos", canon)
						}
					}
				}
				col.shown = shown
				if col.dragging || (!elem.Settled("pos") && math.Abs(float64(shown-col.target)) >= 0.002) {
					anyMoving = true
				}

				// 4. Paint bounded 11-slot cylindrical drum + crisp lens window.
				focusColored := elem.FocusVisible() && !p.disabled
				drumBaseColor := pal.Secondary
				lensTextColor := t.Text
				if focusColored {
					lensTextColor = p.accent
				}
				if p.disabled {
					drumBaseColor = t.TextMuted
					lensTextColor = t.TextMuted
				}
				draftSnap := s.draft

				type slotDraw struct {
					text   string
					yOff   float32
					scaleX float32
					scaleY float32
					alpha  float32
					dimmed bool
					inLens bool
				}
				var slots [11]slotDraw
				slotCount := 0
				centerSlot := int(math.Floor(float64(shown) + 0.5))

				for k := -5; k <= 5; k++ {
					slot := centerSlot + k
					var entryIdx int
					if specCopy.cyclic {
						entryIdx = modFloor(slot, specCopy.count)
					} else {
						if slot < 0 || slot >= specCopy.count {
							continue
						}
						entryIdx = slot
					}
					delta := float32(slot) - shown
					theta := float64(delta) * reelPitchRad
					if math.Abs(theta) >= math.Pi/2-0.02 {
						continue
					}
					txt, dimmed := formatSlotEntry(c, m, specCopy, entryIdx, draftSnap, p)
					if txt == "" {
						continue
					}
					sinT, cosT := math.Sin(theta), math.Cos(theta)
					persp := float32(4.0 / (5.0 - cosT))
					yOff := cylRadius * float32(sinT)
					scaleX := persp
					scaleY := persp * float32(cosT)
					alpha := float32(math.Pow(cosT, 1.5))
					if dimmed {
						alpha *= 0.34
					}
					slots[slotCount] = slotDraw{
						text:   txt,
						yOff:   yOff,
						scaleX: scaleX,
						scaleY: scaleY,
						alpha:  alpha,
						dimmed: dimmed,
						inLens: math.Abs(float64(delta)) < 1.18,
					}
					slotCount++
				}

				elem.Draw(func(painter *ui.Painter, r ui.Rect) {
					centerY := r.Y + r.H/2
					lensTop := centerY - rowH/2
					lensBot := centerY + rowH/2

					drawSlots := func(lensPass bool) {
						weight := 400
						if lensPass {
							weight = 500
						}
						for i := range slotCount {
							sl := slots[i]
							if lensPass && !sl.inLens {
								continue
							}
							var clr ui.Color
							if lensPass {
								clr = lensTextColor
								if sl.dimmed {
									clr = lensTextColor.Alpha(0.38)
								}
							} else {
								clr = drumBaseColor.Alpha(sl.alpha * (float32(drumBaseColor.A) / 255.0))
							}
							if clr.A == 0 {
								continue
							}
							spn := ui.Span{
								Text:     sl.text,
								Size:     fontSize,
								Weight:   weight,
								Color:    clr,
								Features: "tnum",
							}
							tw, th := painter.MeasureText(0, spn)
							var tx, originX float32
							effectiveAlign := specCopy.align
							if rtl {
								if effectiveAlign == ui.Start {
									effectiveAlign = ui.End
								} else if effectiveAlign == ui.End {
									effectiveAlign = ui.Start
								}
							}
							switch effectiveAlign {
							case ui.Start:
								tx = r.X + specCopy.padL
								originX = tx
							case ui.End:
								tx = r.X + r.W - specCopy.padR - tw
								originX = r.X + r.W - specCopy.padR
							default:
								tx = r.X + (r.W-tw)/2
								originX = r.X + r.W/2
							}
							slotCY := centerY + sl.yOff
							ty := slotCY - th/2
							painter.Transform(ui.Scaling(sl.scaleX, sl.scaleY), originX, slotCY, func() {
								painter.RichText(tx, ty, 0, spn)
							})
						}
					}

					// Pass 1: Curved muted drum outside the center lens (upper & lower bands).
					if lensTop > r.Y {
						painter.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: lensTop - r.Y}, 0, func() {
							drawSlots(false)
						})
					}
					if r.Y+r.H > lensBot {
						painter.Clip(ui.Rect{X: r.X, Y: lensBot, W: r.W, H: r.Y + r.H - lensBot}, 0, func() {
							drawSlots(false)
						})
					}

					// Pass 2: Crisp high-contrast text clipped inside the center lens.
					painter.Clip(ui.Rect{X: r.X, Y: lensTop, W: r.W, H: rowH}, 0, func() {
						drawSlots(true)
					})
				})
			}
		})
	})

	return anyMoving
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
