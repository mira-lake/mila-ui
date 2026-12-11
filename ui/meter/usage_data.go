package meter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type contextUsageNotices struct {
	detail, overflow string
}

type contextUsageViewScratch struct {
	catBuf   []metercore.ContextCategoryInput
	plan     metercore.ContextUsageScratch
	colors   []ui.Color
	rowColor []ui.Color
}

func contextUsagePlanFor(c *ui.Context, scratch *contextUsageViewScratch, v ContextSnapshot, o ContextUsageOptions, reserveLabel, mismatchKey, overKey string) (metercore.ContextUsagePlan, []ui.Color, []ui.Color, contextUsageNotices) {
	tok := theme.TokensOf(c)
	snap, catBuf := toCoreSnapshot(v, scratch.catBuf)
	scratch.catBuf = catBuf
	resLabel := reserveLabel
	if resLabel == "" {
		resLabel = i18n.Text(c, "usageBuffer", nil)
	}
	plan := metercore.PlanContextUsage(&scratch.plan, snap, toCoreAmountPtr(o.Buffer), metercore.ContextUsageLabels{
		Used:    i18n.Text(c, "usageUsed", nil),
		Free:    i18n.Text(c, "usageFree", nil),
		Reserve: resLabel,
	})
	scratch.colors = resolveContextItemColors(scratch.colors, tok, v.Categories, plan.Items, tok.Accent.Blue.Mark, false)
	scratch.rowColor = resolveContextRowColors(scratch.rowColor, tok, v.Categories, plan.Rows)
	return plan, scratch.colors, scratch.rowColor, localizeContextNotices(c, plan.Notices, mismatchKey, overKey)
}

func resolveContextItemColors(dst []ui.Color, tok theme.Tokens, cats []ContextCategory, items []metercore.TrackItem, usedColor ui.Color, subtleEmpty bool) []ui.Color {
	dst = dst[:0]
	for i := range items {
		item := items[i]
		switch item.Key.Kind {
		case metercore.ItemUsed:
			dst = append(dst, usedColor)
		case metercore.ItemFree:
			dst = append(dst, meterEmptyTrackColor(tok, subtleEmpty))
		case metercore.ItemReserve:
			dst = append(dst, tok.Text.Tertiary)
		default:
			if item.SourceIndex >= 0 && item.SourceIndex < len(cats) {
				dst = append(dst, contextCapacityCategoryColor(tok.Accent, item.ColorSlot, cats[item.SourceIndex]))
			} else {
				dst = append(dst, usageColor(tok.Accent, item.ColorSlot))
			}
		}
	}
	return dst
}

func resolveContextRowColors(dst []ui.Color, tok theme.Tokens, cats []ContextCategory, rows []metercore.ContextUsageRow) []ui.Color {
	dst = dst[:0]
	for i := range rows {
		row := rows[i]
		switch row.Key.Kind {
		case metercore.ItemFree:
			dst = append(dst, meterEmptyTrackColor(tok, false))
		case metercore.ItemReserve:
			dst = append(dst, tok.Text.Tertiary)
		default:
			if row.SourceIndex >= 0 && row.SourceIndex < len(cats) {
				dst = append(dst, contextCapacityCategoryColor(tok.Accent, row.ColorSlot, cats[row.SourceIndex]))
			} else {
				dst = append(dst, usageColor(tok.Accent, row.ColorSlot))
			}
		}
	}
	return dst
}

func localizeContextNotices(c *ui.Context, n metercore.ContextUsageNotices, mismatchKey, overKey string) contextUsageNotices {
	var out contextUsageNotices
	switch n.Overflow {
	case metercore.NoticeObservedOver:
		out.overflow = i18n.Text(c, "usageObservedOver", nil)
	case metercore.NoticeOver:
		out.overflow = i18n.Text(c, overKey, nil)
	}
	switch n.Detail {
	case metercore.NoticeReadableUnavailable:
		out.detail = i18n.Text(c, "usageReadableUnavailable", nil)
	case metercore.NoticeContextUnknown:
		out.detail = i18n.Text(c, "usageContextUnknown", nil)
	case metercore.NoticeMismatch:
		out.detail = i18n.Text(c, mismatchKey, nil)
	}
	if n.BudgetUnknown {
		if out.detail != "" {
			out.detail += " "
		}
		out.detail += i18n.Text(c, "usageContextBudgetUnknown", nil)
	}
	return out
}
