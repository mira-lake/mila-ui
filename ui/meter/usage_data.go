package meter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"math"
)

func contextUsageData(c *ui.Context, v ContextSnapshot, o ContextUsageOptions) ([]contextUsageRow, []usageTrackItem, string) {
	return contextUsageDataFor(c, v, o, "usageContextMismatch", "usageContextOver")
}

func contextUsageDataFor(c *ui.Context, v ContextSnapshot, o ContextUsageOptions, mismatchKey, overKey string) ([]contextUsageRow, []usageTrackItem, string) {
	rows := make([]contextUsageRow, 0, len(v.Categories)+2)
	var parts []usageTrackItem
	sum := 0.0
	comparable := v.CategoriesComparable && len(v.Categories) > 0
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
		key := usageItemKey{ID: cat.ID}
		rows = append(rows, contextUsageRow{key, cat.Name, cat.Value, color, percent})
		if !cat.Value.Known || !contextFinite(cat.Value.Amount) || cat.Value.Amount < 0 {
			comparable = false
		}
		sum += cat.Value.Amount
		parts = append(parts, usageTrackItem{key, cat.Name, cat.Value.Amount, color})
	}
	if v.CategoriesEstimated {
		// Readable estimates are a separate scope from native occupancy and its
		// budget. The difference is not an observed unclassified token count.
		if !comparable || !v.Window.Known || !usageValid(sum, v.Window.Amount) || sum > v.Window.Amount {
			return rows, nil, i18n.Text(c, "usageReadableUnavailable", nil)
		}
		if !v.Used.Known || !contextFinite(v.Used.Amount) || v.Used.Amount < 0 {
			return rows, parts, i18n.Text(c, "usageContextUnknown", nil)
		}
		if v.Used.Amount > v.Window.Amount {
			return rows, parts, i18n.Text(c, overKey, nil)
		}
		return rows, parts, ""
	}
	rows = appendContextUsageBudgetRows(c, rows, v, o)
	if !v.Used.Known || !v.Window.Known || !usageValid(v.Used.Amount, v.Window.Amount) {
		return rows, nil, i18n.Text(c, "usageContextUnknown", nil)
	}
	if v.Used.Amount > v.Window.Amount {
		return rows, []usageTrackItem{{usageItemKey{kind: 2}, i18n.Text(c, "usageUsed", nil), v.Used.Amount, c.Theme().Accent}}, i18n.Text(c, overKey, nil)
	}
	aligned := comparable && contextFinite(sum) && math.Abs(sum-v.Used.Amount) <= 1e-9*v.Used.Amount
	note := ""
	if !aligned {
		parts = []usageTrackItem{{usageItemKey{kind: 2}, i18n.Text(c, "usageUsed", nil), v.Used.Amount, c.Theme().Accent}}
		if len(v.Categories) > 0 {
			note = i18n.Text(c, mismatchKey, nil)
		}
	}
	buffer := 0.0
	budgetValid := true
	if o.Buffer != nil {
		buffer = o.Buffer.Amount
		// Use the complete partition's rounding tolerance here too; a strict
		// comparison rejects .1 used plus .2 reserved in a .3 window.
		budgetValid = o.Buffer.Known && contextFinite(buffer) && buffer >= 0 && v.Used.Amount+buffer-v.Window.Amount <= 1e-9*v.Window.Amount
		if budgetValid {
			parts = append(parts, usageTrackItem{usageItemKey{kind: 3}, i18n.Text(c, "usageBuffer", nil), buffer, c.Theme().TextMuted})
		}
	}
	if !budgetValid || !v.Remaining.Known || !contextFinite(v.Remaining.Amount) || v.Remaining.Amount < 0 || math.Abs(v.Used.Amount+buffer+v.Remaining.Amount-v.Window.Amount) > 1e-9*v.Window.Amount {
		if note != "" {
			note += " "
		}
		note += i18n.Text(c, "usageContextBudgetUnknown", nil)
		return rows, parts, note
	}
	parts = append(parts, usageTrackItem{usageItemKey{kind: 1}, i18n.Text(c, "usageFree", nil), v.Remaining.Amount, c.Theme().Border})
	if o.Buffer != nil {
		// Complete budgets use the same used / available / reserved order as
		// the expanded map. Partial budgets still never invent a free amount.
		parts[len(parts)-2], parts[len(parts)-1] = parts[len(parts)-1], parts[len(parts)-2]
	}
	return rows, parts, note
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
		return used, v.Window.Amount, len(items) > 0 && v.Window.Known && usageValid(used, v.Window.Amount)
	}
	return v.Used.Amount, math.Max(v.Window.Amount, v.Used.Amount), v.Used.Known && v.Window.Known && usageValid(v.Used.Amount, v.Window.Amount)
}
