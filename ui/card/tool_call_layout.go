package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveAvailableWidth(c *ui.Context, el ui.Element) float32 {
	winW, _ := c.Size()
	return cardcore.ResolveAvailableWidth(el.LayoutBounds().W, winW)
}

func cachedToolCallRowPlan(
	c *ui.Context,
	owner ui.Element,
	tok theme.Tokens,
	availW float32,
	o ToolCallOptions,
	summary string,
	showStatusPill bool,
	hasDiffStats bool,
	showFailure bool,
	failureText string,
	metadataWidth float32,
) cardcore.RowPlan {
	key := cardcore.RowPlanKey{
		AvailW:            availW,
		Font:              tok.Typography.UIFont,
		MonoFont:          tok.Typography.MonoFont,
		LabelSize:         tok.Typography.Label,
		CaptionSize:       tok.Typography.Caption,
		MicroSize:         tok.Typography.Micro,
		Locale:            c.Locale(),
		Name:              o.Name,
		NameWidth:         o.NameWidth,
		HasIcon:           o.Icon != nil,
		HasSummary:        summary != "",
		Status:            o.Status,
		CompactStatus:     o.CompactStatus,
		Elapsed:           o.Elapsed,
		ShowStatusPill:    showStatusPill,
		HasHeaderMetadata: o.HeaderMetadata != nil,
		MetadataWidth:     metadataWidth,
		HasDiffStats:      hasDiffStats,
		ShowFailure:       showFailure,
	}
	if hasDiffStats && o.DiffStats != nil {
		key.DiffAdded = o.DiffStats.Added
		key.DiffDeleted = o.DiffStats.Deleted
	}
	if showFailure {
		key.FailureText = failureText
	}
	cache := ui.Local(owner, "tool-call-row-plan", func() cardcore.RowPlanCache { return cardcore.RowPlanCache{} })
	if plan, ok := cache.Lookup(key); ok {
		return plan
	}
	plan := cardcore.PlanRowLayout(key, func(span cardcore.TextSpan) float32 {
		w, _ := c.MeasureText(0, ui.Span{
			Text:     span.Text,
			Font:     span.Font,
			Size:     span.Size,
			Weight:   span.Weight,
			Features: span.Features,
		})
		return w
	})
	cache.Store(key, plan)
	return plan
}
