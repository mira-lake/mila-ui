package meter

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type contextUsageNotices struct {
	detail, overflow string
}

func contextCategoryIDCounts(categories []ContextCategory) map[string]int {
	counts := make(map[string]int, len(categories))
	for _, cat := range categories {
		counts[cat.ID]++
	}
	return counts
}

func contextCategoryKey(index int, id string, counts map[string]int) (usageItemKey, bool) {
	if id == "" || counts[id] != 1 {
		return usageItemKey{fallback: index + 1}, false
	}
	return usageItemKey{ID: id}, true
}

func contextTrackItem(key usageItemKey, label string, value ContextAmount, color ui.Color) usageTrackItem {
	return usageTrackItem{key: key, label: label, value: value.Amount, color: color, amountLabel: contextUsageAmount(value)}
}

func contextUsageData(c *ui.Context, v ContextSnapshot, o ContextUsageOptions) ([]contextUsageRow, []usageTrackItem, contextUsageNotices) {
	return contextUsageDataFor(c, v, o, "usageContextMismatch", "usageContextOver")
}

func contextUsageDataFor(c *ui.Context, v ContextSnapshot, o ContextUsageOptions, mismatchKey, overKey string) ([]contextUsageRow, []usageTrackItem, contextUsageNotices) {
	tok := theme.TokensOf(c)
	rows := make([]contextUsageRow, 0, len(v.Categories)+2)
	var parts []usageTrackItem
	sum := 0.0
	comparable := v.CategoriesComparable && len(v.Categories) > 0
	counts := contextCategoryIDCounts(v.Categories)
	for i, cat := range v.Categories {
		if v.CategoriesEstimated && cat.Value.Quality == "" {
			cat.Value.Quality = "≈"
		}
		color := contextCapacityCategoryColor(tok.Accent, i, cat)
		percent := "—"
		if v.CategoriesComparable {
			percent = contextUsagePercent(cat.Value, v.Window)
			if percent != "—" && cat.Percent != "" {
				percent = cat.Percent
			}
		}
		key, addressable := contextCategoryKey(i, cat.ID, counts)
		rows = append(rows, contextUsageRow{key: key, label: cat.Name, value: cat.Value, color: color, percent: percent, trackIndex: -1})
		if !addressable || !contextWindowAmountValid(cat.Value) {
			comparable = false
		}
		sum += cat.Value.Amount
		parts = append(parts, contextTrackItem(key, cat.Name, cat.Value, color))
	}
	var notices contextUsageNotices
	if v.CategoriesEstimated {
		// Readable estimates are a separate scope from native occupancy and its
		// budget. The difference is not an observed unclassified token count.
		ratio, known := ContextRatio(v)
		if known && ratio > 1 {
			notices.overflow = i18n.Text(c, "usageObservedOver", nil)
		}
		if !comparable || !v.Window.Known || !usageValid(sum, v.Window.Amount) || sum-v.Window.Amount > usageRelativeTolerance*v.Window.Amount {
			notices.detail = i18n.Text(c, "usageReadableUnavailable", nil)
			return rows, nil, notices
		}
		if !known {
			notices.detail = i18n.Text(c, "usageContextUnknown", nil)
		}
		indexContextUsageCategories(rows)
		return rows, parts, notices
	}
	rows = appendContextUsageBudgetRows(c, rows, v, o)
	if !v.Used.Known || !v.Window.Known || !usageValid(v.Used.Amount, v.Window.Amount) {
		notices.detail = i18n.Text(c, "usageContextUnknown", nil)
		return rows, nil, notices
	}
	if v.Used.Amount > v.Window.Amount {
		notices.overflow = i18n.Text(c, overKey, nil)
		return rows, []usageTrackItem{contextTrackItem(usageItemKey{kind: 2}, i18n.Text(c, "usageUsed", nil), v.Used, tok.Accent.Blue.Mark)}, notices
	}
	aligned := comparable && contextUsageMatches(sum, v.Used.Amount)
	if aligned {
		indexContextUsageCategories(rows[:len(v.Categories)])
	} else {
		parts = []usageTrackItem{contextTrackItem(usageItemKey{kind: 2}, i18n.Text(c, "usageUsed", nil), v.Used, tok.Accent.Blue.Mark)}
		if len(v.Categories) > 0 {
			notices.detail = i18n.Text(c, mismatchKey, nil)
		}
	}
	reserveValid, complete := contextUsageBudget(v, o.Buffer)
	if complete {
		rows[len(v.Categories)].trackIndex = len(parts)
		parts = append(parts, contextTrackItem(usageItemKey{kind: 1}, i18n.Text(c, "usageFree", nil), v.Remaining, meterEmptyTrackColor(tok, false)))
	}
	if reserveValid && o.Buffer != nil {
		rows[len(rows)-1].trackIndex = len(parts)
		parts = append(parts, contextTrackItem(usageItemKey{kind: 3}, i18n.Text(c, "usageBuffer", nil), *o.Buffer, tok.Text.Tertiary))
	}
	if !complete {
		if notices.detail != "" {
			notices.detail += " "
		}
		notices.detail += i18n.Text(c, "usageContextBudgetUnknown", nil)
	}
	return rows, parts, notices
}

func indexContextUsageCategories(rows []contextUsageRow) {
	for i := range rows {
		rows[i].trackIndex = i
	}
}

func contextUsageMatches(sum, observed float64) bool {
	return contextFinite(sum) && math.Abs(sum-observed) <= usageRelativeTolerance*observed
}

// The used observation and window must already be valid and within capacity.
func contextUsageBudget(v ContextSnapshot, reserve *ContextAmount) (reserveValid, complete bool) {
	total := v.Used.Amount
	if reserve != nil {
		total += reserve.Amount
		// Allow roundoff such as .1 used and .2 reserved in a .3 window.
		if !contextWindowAmountValid(*reserve) || total-v.Window.Amount > usageRelativeTolerance*v.Window.Amount {
			return false, false
		}
	}
	return true, contextWindowAmountValid(v.Remaining) && contextUsageMatches(total+v.Remaining.Amount, v.Window.Amount)
}

func appendContextUsageBudgetRows(c *ui.Context, rows []contextUsageRow, v ContextSnapshot, o ContextUsageOptions) []contextUsageRow {
	tok := theme.TokensOf(c)
	rows = append(rows, contextUsageRow{
		key: usageItemKey{kind: 1}, label: i18n.Text(c, "usageFree", nil), value: v.Remaining,
		color: meterEmptyTrackColor(tok, false), percent: contextUsagePercent(v.Remaining, v.Window), trackIndex: -1,
	})
	if o.Buffer != nil {
		rows = append(rows, contextUsageRow{
			key: usageItemKey{kind: 3}, label: i18n.Text(c, "usageBuffer", nil), value: *o.Buffer,
			color: tok.Text.Tertiary, percent: contextUsagePercent(*o.Buffer, v.Window), trackIndex: -1,
		})
	}
	return rows
}

func contextUsageTrackReading(v ContextSnapshot, items []usageTrackItem) (used, limit float64, known bool) {
	if v.CategoriesEstimated {
		for _, item := range items {
			used += item.value
		}
		// Validation admitted only rounding-sized excess. Keep the public
		// reading within its range without inflating or scaling any category.
		return min(used, v.Window.Amount), v.Window.Amount, len(items) > 0
	}
	return v.Used.Amount, math.Max(v.Window.Amount, v.Used.Amount), v.Used.Known && v.Window.Known && usageValid(v.Used.Amount, v.Window.Amount)
}
