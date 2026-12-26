package contextmeter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type contextUsageNotices struct {
	detail, overflow string
}

type contextUsagePlanResult struct {
	plan     metercore.ContextUsagePlan
	itemCols []s.Color
	rowCols  []s.Color
	notices  contextUsageNotices
}

func computeContextUsagePlan(
	c *ui.Context,
	tok theme.Tokens,
	v ContextSnapshot,
	reserveLabel, mismatchKey, overKey string,
) contextUsagePlanResult {
	loc := i18n.ResolveLocaleIn(c)
	snap, _ := toCoreSnapshot(v, nil)
	resLabel := reserveLabel
	if resLabel == "" {
		resLabel = i18n.TextFor(loc, "usageBuffer", nil)
	}
	var scratch metercore.ContextUsageScratch
	plan := metercore.PlanContextUsage(&scratch, snap, toCoreAmountPtr(v.Buffer), metercore.ContextUsageLabels{
		Used:    i18n.TextFor(loc, "usageUsed", nil),
		Free:    i18n.TextFor(loc, "usageFree", nil),
		Reserve: resLabel,
	})
	itemCols := resolveContextItemColors(nil, tok, v.Categories, plan.Items, tok.Accent.Blue.Mark, false)
	rowCols := resolveContextRowColors(nil, tok, v.Categories, plan.Rows)
	return contextUsagePlanResult{
		plan:     plan,
		itemCols: itemCols,
		rowCols:  rowCols,
		notices:  localizeContextNotices(c, plan.Notices, mismatchKey, overKey),
	}
}

func resolveContextItemColors(dst []s.Color, tok theme.Tokens, cats []ContextCategory, items []metercore.TrackItem, usedColor s.Color, subtleEmpty bool) []s.Color {
	dst = dst[:0]
	for i := range items {
		item := items[i]
		switch item.Key.Kind {
		case metercore.ItemUsed:
			dst = append(dst, usedColor)
		case metercore.ItemFree:
			dst = append(dst, metertrack.EmptyColor(tok, subtleEmpty))
		case metercore.ItemReserve:
			dst = append(dst, tok.Text.Tertiary)
		default:
			if item.SourceIndex >= 0 && item.SourceIndex < len(cats) {
				dst = append(dst, contextCapacityCategoryColor(tok, item.ColorSlot, cats[item.SourceIndex]))
			} else {
				dst = append(dst, metertrack.UsageColor(tok.Accent, item.ColorSlot))
			}
		}
	}
	return dst
}

func resolveContextRowColors(dst []s.Color, tok theme.Tokens, cats []ContextCategory, rows []metercore.ContextUsageRow) []s.Color {
	dst = dst[:0]
	for i := range rows {
		row := rows[i]
		switch row.Key.Kind {
		case metercore.ItemFree:
			dst = append(dst, metertrack.EmptyColor(tok, false))
		case metercore.ItemReserve:
			dst = append(dst, tok.Text.Tertiary)
		default:
			if row.SourceIndex >= 0 && row.SourceIndex < len(cats) {
				dst = append(dst, contextCapacityCategoryColor(tok, row.ColorSlot, cats[row.SourceIndex]))
			} else {
				dst = append(dst, metertrack.UsageColor(tok.Accent, row.ColorSlot))
			}
		}
	}
	return dst
}

func localizeContextNotices(c *ui.Context, n metercore.ContextUsageNotices, mismatchKey, overKey string) contextUsageNotices {
	loc := i18n.ResolveLocaleIn(c)
	var out contextUsageNotices
	switch n.Overflow {
	case metercore.NoticeObservedOver:
		out.overflow = i18n.TextFor(loc, "usageObservedOver", nil)
	case metercore.NoticeOver:
		out.overflow = i18n.TextFor(loc, overKey, nil)
	}
	switch n.Detail {
	case metercore.NoticeReadableUnavailable:
		out.detail = i18n.TextFor(loc, "usageReadableUnavailable", nil)
	case metercore.NoticeContextUnknown:
		out.detail = i18n.TextFor(loc, "usageContextUnknown", nil)
	case metercore.NoticeMismatch:
		out.detail = i18n.TextFor(loc, mismatchKey, nil)
	}
	if n.BudgetUnknown {
		if out.detail != "" {
			out.detail += " "
		}
		out.detail += i18n.TextFor(loc, "usageContextBudgetUnknown", nil)
	}
	return out
}
