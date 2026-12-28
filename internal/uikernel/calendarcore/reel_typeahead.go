package calendarcore

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// FoldReelRune normalizes Unicode decimal digits to ASCII '0'..'9' and folds
// letters to lowercase so typed input matches localized drum labels.
func FoldReelRune(r rune) rune {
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

// ReelTypeaheadLabels supplies localized strings and formatters needed by
// text-based typeahead matching without binding calendarcore to an i18n engine.
type ReelTypeaheadLabels struct {
	AMText            string
	PMText            string
	MonthsShort       [12]string
	MonthsLong        [12]string
	RelativeDayWord   func(day, today time.Time) string
	RelativeDayFormat func(day time.Time) string
}

// TypeaheadDraft keeps relative searches anchored across preview edits.
func (c *ReelColumnState) TypeaheadDraft(draft time.Time) time.Time {
	if c.typeOrigin.IsZero() {
		c.typeOrigin = draft
	}
	return c.typeOrigin
}

// MatchTypeahead resolves a folded typeahead query to a discrete slot index
// for column sp.
func MatchTypeahead(sp ReelColSpec, query string, draft time.Time, p ReelDomain, labels ReelTypeaheadLabels) (int, bool) {
	if query == "" || sp.Count <= 0 {
		return 0, false
	}
	if n, err := strconv.Atoi(query); err == nil {
		return matchNumericTypeahead(sp, query, n, draft, p)
	}
	return matchTextTypeahead(sp, query, draft, p, labels)
}

func matchNumericTypeahead(sp ReelColSpec, query string, n int, draft time.Time, p ReelDomain) (int, bool) {
	switch sp.Kind {
	case ReelColHour:
		if p.TwentyFour {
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
	case ReelColMinute:
		if n >= 0 && n <= 59 {
			return NearestMinuteSlot(n, NormalizeMinuteStep(p.MinuteStep), sp.Count), true
		}
	case ReelColCalendarDay:
		maxD := DaysInMonth(draft.Year(), draft.Month())
		if n >= 1 && n <= maxD {
			return n - 1, true
		}
	case ReelColMonth:
		if n >= 1 && n <= 12 {
			return n - 1, true
		}
	case ReelColYear:
		if idx, ok := matchYearPrefix(p.MinDay.Year(), sp.Count, query, n); ok {
			return idx, true
		}
	case ReelColRelativeDay:
		// Match day-of-month near current draft first.
		curIdx := p.IndexFor(draft, ReelColRelativeDay)
		for dist := 0; dist < min(sp.Count, 40); dist++ {
			cand := (curIdx + dist) % sp.Count
			d, exists := p.relativeDayDate(cand)
			if exists && d.Day() == n && DayAllowed(d, p.MinDay, p.MaxDay, p.Constraints) {
				return cand, true
			}
		}
	}
	if len(query) > 1 && n >= 0 {
		last := strconv.Itoa(n % 10)
		if last != query {
			return matchNumericTypeahead(sp, last, n%10, draft, p)
		}
	}
	return 0, false
}

// matchYearPrefix finds the smallest index i in [0, count) whose decimal year
// string equals query or (when len(query) >= 3) has prefix query, in O(1) time
// with zero allocations even across multi-millennium ranges.
func matchYearPrefix(minYear, count int, query string, n int) (int, bool) {
	if count <= 0 || query == "" || query[0] < '0' || query[0] > '9' || n < 0 || (len(query) > 1 && query[0] == '0') {
		return 0, false
	}
	minY := int64(minYear)
	maxY := minY + int64(count) - 1
	target := int64(n)
	if len(query) < 3 {
		if target >= minY && target <= maxY {
			return int(target - minY), true
		}
		return 0, false
	}
	pow := int64(1)
	for {
		if target > math.MaxInt64/pow {
			break
		}
		lo := target * pow
		if lo > maxY {
			break
		}
		var hi int64
		if target+1 <= math.MaxInt64/pow {
			hi = (target+1)*pow - 1
		} else {
			hi = math.MaxInt64
		}
		if hi >= minY {
			yr := max(lo, minY)
			return int(yr - minY), true
		}
		if pow > math.MaxInt64/10 {
			break
		}
		pow *= 10
	}
	return 0, false
}

func matchTextTypeahead(sp ReelColSpec, query string, draft time.Time, p ReelDomain, labels ReelTypeaheadLabels) (int, bool) {
	matches := func(label string) bool {
		if label == "" {
			return false
		}
		return strings.HasPrefix(strings.Map(FoldReelRune, label), query)
	}
	switch sp.Kind {
	case ReelColPeriod:
		if matches(labels.AMText) || matches("am") {
			return 0, true
		}
		if matches(labels.PMText) || matches("pm") {
			return 1, true
		}
	case ReelColMonth:
		for i := range 12 {
			if matches(labels.MonthsShort[i]) || matches(labels.MonthsLong[i]) {
				return i, true
			}
		}
	case ReelColRelativeDay:
		if labels.RelativeDayWord != nil {
			for _, off := range []int{0, 1, -1} {
				d, ok := civilDateExact(p.Today.Year(), p.Today.Month(), p.Today.Day()+off, p.Today.Location())
				if !ok {
					continue
				}
				idx := DateDays(p.MinDay, d) - 1
				if idx >= 0 && idx < sp.Count && DayAllowed(d, p.MinDay, p.MaxDay, p.Constraints) {
					word := labels.RelativeDayWord(d, p.Today)
					if word != "" && matches(word) {
						return idx, true
					}
				}
			}
		}
		if labels.RelativeDayFormat != nil {
			curIdx := p.IndexFor(draft, ReelColRelativeDay)
			for dist := 1; dist <= min(14, sp.Count); dist++ {
				cand := curIdx + dist
				if cand >= sp.Count {
					break
				}
				d, dimmed, ok := p.RelativeDaySlot(cand)
				if !ok || dimmed {
					continue
				}
				if matches(labels.RelativeDayFormat(d)) {
					return cand, true
				}
			}
		}
	}
	return 0, false
}
