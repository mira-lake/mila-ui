package meter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"math"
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
	rows := make([]contextUsageRow, 0, len(v.Categories)+2)
	var parts []usageTrackItem
	sum := 0.0
	comparable := v.CategoriesComparable && len(v.Categories) > 0
	counts := contextCategoryIDCounts(v.Categories)
	for i, cat := range v.Categories {
		if v.CategoriesEstimated && cat.Value.Quality == "" {
			cat.Value.Quality = "≈"
		}
		color := cat.Color
		if color == ui.Transparent {
			color = UsageColor(i)
		}
		percent := "—"
		if v.CategoriesComparable {
			percent = contextUsagePercent(cat.Value, v.Window)
			if percent != "—" && cat.Percent != "" {
				percent = cat.Percent
			}
		}
		key, addressable := contextCategoryKey(i, cat.ID, counts)
		rows = append(rows, contextUsageRow{key, cat.Name, cat.Value, color, percent})
		if !addressable || !cat.Value.Known || !contextFinite(cat.Value.Amount) || cat.Value.Amount < 0 {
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
		return rows, parts, notices
	}
	rows = appendContextUsageBudgetRows(c, rows, v, o)
	if !v.Used.Known || !v.Window.Known || !usageValid(v.Used.Amount, v.Window.Amount) {
		notices.detail = i18n.Text(c, "usageContextUnknown", nil)
		return rows, nil, notices
	}
	if v.Used.Amount > v.Window.Amount {
		notices.overflow = i18n.Text(c, overKey, nil)
		return rows, []usageTrackItem{contextTrackItem(usageItemKey{kind: 2}, i18n.Text(c, "usageUsed", nil), v.Used, c.Theme().Accent)}, notices
	}
	aligned := comparable && contextFinite(sum) && math.Abs(sum-v.Used.Amount) <= usageRelativeTolerance*v.Used.Amount
	if !aligned {
		parts = []usageTrackItem{contextTrackItem(usageItemKey{kind: 2}, i18n.Text(c, "usageUsed", nil), v.Used, c.Theme().Accent)}
		if len(v.Categories) > 0 {
			notices.detail = i18n.Text(c, mismatchKey, nil)
		}
	}
	buffer := 0.0
	budgetValid := true
	if o.Buffer != nil {
		buffer = o.Buffer.Amount
		// Use the complete partition's rounding tolerance here too; a strict
		// comparison rejects .1 used plus .2 reserved in a .3 window.
		budgetValid = o.Buffer.Known && contextFinite(buffer) && buffer >= 0 && v.Used.Amount+buffer-v.Window.Amount <= usageRelativeTolerance*v.Window.Amount
		if budgetValid {
			parts = append(parts, contextTrackItem(usageItemKey{kind: 3}, i18n.Text(c, "usageBuffer", nil), *o.Buffer, c.Theme().TextMuted))
		}
	}
	if !budgetValid || !v.Remaining.Known || !contextFinite(v.Remaining.Amount) || v.Remaining.Amount < 0 || math.Abs(v.Used.Amount+buffer+v.Remaining.Amount-v.Window.Amount) > usageRelativeTolerance*v.Window.Amount {
		if notices.detail != "" {
			notices.detail += " "
		}
		notices.detail += i18n.Text(c, "usageContextBudgetUnknown", nil)
		return rows, parts, notices
	}
	parts = append(parts, contextTrackItem(usageItemKey{kind: 1}, i18n.Text(c, "usageFree", nil), v.Remaining, c.Theme().Border))
	if o.Buffer != nil {
		// Complete budgets use the same used / available / reserved order as
		// the expanded map. Partial budgets still never invent a free amount.
		parts[len(parts)-2], parts[len(parts)-1] = parts[len(parts)-1], parts[len(parts)-2]
	}
	return rows, parts, notices
}

func appendContextUsageBudgetRows(c *ui.Context, rows []contextUsageRow, v ContextSnapshot, o ContextUsageOptions) []contextUsageRow {
	rows = append(rows, contextUsageRow{usageItemKey{kind: 1}, i18n.Text(c, "usageFree", nil), v.Remaining, c.Theme().Border, contextUsagePercent(v.Remaining, v.Window)})
	if o.Buffer != nil {
		rows = append(rows, contextUsageRow{usageItemKey{kind: 3}, i18n.Text(c, "usageBuffer", nil), *o.Buffer, c.Theme().TextMuted, contextUsagePercent(*o.Buffer, v.Window)})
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
