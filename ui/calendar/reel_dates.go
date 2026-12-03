package calendar

import (
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	sharedi18n "github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

func reelLocale(c *ui.Context) string {
	if loc := c.Locale(); loc != "" {
		return loc
	}
	return "zh-Hans"
}

func isReelYMDLocale(locale string) bool {
	l := strings.ToLower(strings.TrimSpace(locale))
	return l == "zh" || strings.HasPrefix(l, "zh-") || strings.HasPrefix(l, "zh_") ||
		l == "ja" || strings.HasPrefix(l, "ja-") || strings.HasPrefix(l, "ja_") ||
		l == "ko" || strings.HasPrefix(l, "ko-") || strings.HasPrefix(l, "ko_")
}

func reelText(c *ui.Context, key string, args map[string]any) string {
	return sharedi18n.Text(c, "calendarReel"+key, args)
}

func normalizeMinuteStep(step int) int {
	switch {
	case step == 0:
		return 5
	case step <= 1:
		return 1
	case step <= 5:
		return 5
	case step <= 10:
		return 10
	case step <= 15:
		return 15
	case step <= 20:
		return 20
	default:
		return 30
	}
}

func resolveTwentyFourHour(c *ui.Context, clock DateReelClock) bool {
	switch clock {
	case DateReelClock12:
		return false
	case DateReelClock24:
		return true
	default:
		switch c.Region().HourCycle {
		case 12:
			return false
		case 24:
			return true
		}
		sample := time.Date(2026, time.January, 1, 15, 0, 0, 0, time.UTC)
		formatted := i18n.FormatDate(reelLocale(c), sample, i18n.DateOptions{Skeleton: "jm"})
		return strings.Contains(formatted, "15")
	}
}

func reelReferenceNow(c *ui.Context, value, today time.Time) time.Time {
	ref := today
	if ref.IsZero() {
		ref = c.Now()
	}
	if !value.IsZero() {
		return ref.In(value.Location())
	}
	return ref
}

func sameWallMoment(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return a.IsZero() && b.IsZero()
	}
	return a.Year() == b.Year() &&
		a.Month() == b.Month() &&
		a.Day() == b.Day() &&
		a.Hour() == b.Hour() &&
		a.Minute() == b.Minute() &&
		a.Second() == b.Second() &&
		a.Nanosecond() == b.Nanosecond() &&
		a.Location().String() == b.Location().String() &&
		a.Equal(b)
}

func snapMomentToStep(t time.Time, step int) time.Time {
	totalMin := t.Hour()*60 + t.Minute()
	snapped := nearestMinuteSlot(totalMin, step, 24*60/step) * step
	return time.Date(t.Year(), t.Month(), t.Day(), snapped/60, snapped%60, 0, 0, t.Location())
}

func nearestMinuteSlot(minutes, step, count int) int {
	return min(count-1, (minutes+step/2)/step)
}

func reelBounds(today time.Time, layout DateReelLayout, cons DateConstraints) (minDay, maxDay time.Time) {
	loc := today.Location()
	base := civil(today)
	if layout == DateReelCalendar {
		minDay = civilDate(base.Year()-100, time.January, 1, loc)
		maxDay = civilDate(base.Year()+10, time.December, 31, loc)
	} else {
		minDay = addCivilDays(base, -30)
		maxDay = civilDate(base.Year()+1, base.Month(), base.Day(), loc)
	}
	if !cons.Min.IsZero() {
		minDay = civilDate(cons.Min.Year(), cons.Min.Month(), cons.Min.Day(), loc)
	}
	if !cons.Max.IsZero() {
		maxDay = civilDate(cons.Max.Year(), cons.Max.Month(), cons.Max.Day(), loc)
	}
	if dateNumber(maxDay) < dateNumber(minDay) {
		// Supply a renderable drum even for an empty explicit interval.
		// dayAllowed still checks the original constraints before adoption.
		if cons.Min.IsZero() {
			minDay = maxDay
		} else {
			maxDay = minDay
		}
	}
	return minDay, maxDay
}

func dayAllowed(d time.Time, minDay, maxDay time.Time, cons DateConstraints) bool {
	dn := dateNumber(d)
	if dn < dateNumber(minDay) || dn > dateNumber(maxDay) {
		return false
	}
	return cons.allows(civil(d))
}

func clampMomentToValidDay(candidate, minDay, maxDay time.Time, cons DateConstraints) (time.Time, bool) {
	loc := candidate.Location()
	hr, mn := candidate.Hour(), candidate.Minute()
	d := civil(candidate)
	if dateNumber(d) < dateNumber(minDay) {
		d = minDay
	}
	if dateNumber(d) > dateNumber(maxDay) {
		d = maxDay
	}
	if dayAllowed(d, minDay, maxDay, cons) {
		return time.Date(d.Year(), d.Month(), d.Day(), hr, mn, 0, 0, loc), true
	}
	// Search outward symmetrically within bounded window for nearest allowed civil day.
	totalSpan := min(dateDays(minDay, maxDay), maxReelDateSearchDays)
	for offset := 1; offset <= totalSpan; offset++ {
		fwd := addCivilDays(d, offset)
		if dateNumber(fwd) <= dateNumber(maxDay) && dayAllowed(fwd, minDay, maxDay, cons) {
			return time.Date(fwd.Year(), fwd.Month(), fwd.Day(), hr, mn, 0, 0, loc), true
		}
		back := addCivilDays(d, -offset)
		if dateNumber(back) >= dateNumber(minDay) && dayAllowed(back, minDay, maxDay, cons) {
			return time.Date(back.Year(), back.Month(), back.Day(), hr, mn, 0, 0, loc), true
		}
	}
	return time.Date(d.Year(), d.Month(), d.Day(), hr, mn, 0, 0, loc), false
}

func formatReelTime(c *ui.Context, t time.Time, twentyFour bool) string {
	hc := 12
	skel := "jm"
	if twentyFour {
		hc = 24
		skel = "Hm"
	}
	return i18n.FormatDate(reelLocale(c), t, i18n.DateOptions{Skeleton: skel, HourCycle: hc})
}

func formatRelativeDayWord(locale string, target, today time.Time) (string, bool) {
	diff := dateDays(today, target) - 1
	if diff >= -1 && diff <= 1 {
		word := i18n.FormatRelativeTime(locale, float64(diff), i18n.RelativeDay, i18n.RelativeTimeOptions{Auto: true})
		if word != "" {
			r := []rune(word)
			if r[0] >= 'a' && r[0] <= 'z' {
				r[0] -= 'a' - 'A'
				word = string(r)
			}
			return word, true
		}
	}
	return "", false
}

func formatReelHeadline(c *ui.Context, t, today time.Time, twentyFour bool) string {
	locale := reelLocale(c)
	dayPart, ok := formatRelativeDayWord(locale, t, today)
	if !ok {
		skel := "MMMEd"
		if t.Year() != today.Year() {
			skel = "yMMMEd"
		}
		dayPart = formatReelDate(locale, t, skel)
	}
	timePart := formatReelTime(c, t, twentyFour)
	return reelText(c, "At", map[string]any{"day": dayPart, "time": timePart})
}

func formatReelDetail(c *ui.Context, t time.Time) string {
	return formatReelDate(reelLocale(c), t, "yMMMMEEEEd")
}

// Chinese CLDR patterns join dates and weekdays without whitespace. Separate
// those reading groups consistently in the summary, drum and width measurement.
func formatReelDate(locale string, t time.Time, skeleton string) string {
	if strings.EqualFold(locale, "zh") || strings.HasPrefix(strings.ToLower(locale), "zh-") {
		weekday := "EEE"
		if strings.Contains(skeleton, "EEEE") {
			weekday = "EEEE"
		}
		if strings.Contains(skeleton, "E") {
			date := i18n.FormatDate(locale, t, i18n.DateOptions{Skeleton: strings.ReplaceAll(skeleton, "E", "")})
			return date + " · " + i18n.FormatDate(locale, t, i18n.DateOptions{Skeleton: weekday})
		}
	}
	return i18n.FormatDate(locale, t, i18n.DateOptions{Skeleton: skeleton})
}

func formatReelFieldText(c *ui.Context, t time.Time, twentyFour bool) string {
	if t.IsZero() {
		return ""
	}
	datePart := i18n.FormatDate(reelLocale(c), t, i18n.DateOptions{Skeleton: "yMMMd"})
	timePart := formatReelTime(c, t, twentyFour)
	return datePart + " · " + timePart
}

func reelModeText(c *ui.Context, layout DateReelLayout, key string) string {
	if layout == DateReelTime {
		key = "Time" + key
	}
	return reelText(c, key, nil)
}
