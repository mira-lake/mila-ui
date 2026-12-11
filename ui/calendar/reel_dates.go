package calendar

import (
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	sharedi18n "github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

func reelLocale(c *ui.Context) string {
	return sharedi18n.ResolveLocaleIn(c)
}

func isReelYMDLocale(locale string) bool {
	if sharedi18n.IsChineseLocale(locale) {
		return true
	}
	l := strings.ToLower(strings.TrimSpace(locale))
	return l == "ja" || strings.HasPrefix(l, "ja-") || strings.HasPrefix(l, "ja_") ||
		l == "ko" || strings.HasPrefix(l, "ko-") || strings.HasPrefix(l, "ko_")
}

func reelText(c *ui.Context, key string, args map[string]any) string {
	return sharedi18n.TextFor(reelLocale(c), "calendarReel"+key, args)
}

func resolveTwentyFourHour(c *ui.Context, clock DateReelClock) bool {
	coreClock := calendarcore.ReelClock(clock)
	hourCycle := c.Region().Get().HourCycle
	sampleHas15 := false
	if coreClock == calendarcore.ReelClockAuto && hourCycle != 12 && hourCycle != 24 {
		sample := time.Date(2026, time.January, 1, 15, 0, 0, 0, time.UTC)
		formatted := i18n.FormatDate(reelLocale(c), sample, i18n.DateOptions{Skeleton: "jm"})
		sampleHas15 = strings.Contains(formatted, "15")
	}
	return calendarcore.ResolveTwentyFourHour(coreClock, hourCycle, sampleHas15)
}

func reelReferenceNow(c *ui.Context, value, today time.Time) time.Time {
	var clockNow time.Time
	if today.IsZero() {
		clockNow = c.Now()
	}
	return calendarcore.ReelReferenceNow(value, today, clockNow)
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
	if diff, ok := calendarcore.RelativeDayOffset(target, today); ok {
		word := i18n.FormatRelativeTime(locale, float64(diff), i18n.RelativeDay, i18n.RelativeTimeOptions{Auto: true})
		if word != "" {
			return calendarcore.CapitalizeASCIIFirst(word), true
		}
	}
	return "", false
}

func formatReelHeadline(c *ui.Context, t, today time.Time, twentyFour bool) string {
	locale := reelLocale(c)
	dayPart, ok := formatRelativeDayWord(locale, t, today)
	if !ok {
		dayPart = formatReelDate(locale, t, calendarcore.ReelHeadlineSkeleton(t, today))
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
	if sharedi18n.IsChineseLocale(locale) {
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
