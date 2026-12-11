package meter

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// UsageSegment is a non-overlapping part in the same unit as Used and Limit.
// Give each segment a unique, nonempty ID and keep it stable when reordering.
// A transparent Color uses the shared sequence.
type UsageSegment struct {
	ID, Label string
	Value     float64
	Color     ui.Color
}

// UsageMeterOptions describes capacity, not task completion. Unknown preserves
// missing observations separately from an actual zero. Segments must sum to Used;
// independent estimates belong in ContextUsage instead. Compact hides legends.
type UsageMeterOptions struct {
	Label, Unit                    string
	Used, Limit                    float64
	Unknown, Compact, ReduceMotion bool
	Segments                       []UsageSegment
	// WarnAt defaults to 0.9; it is a fraction of Limit.
	WarnAt float64
	// Layout optionally places the overview and breakdown in separate regions.
	// Build overview once and breakdown at most once, synchronously in this call;
	// retain neither function. Both share hover, focus and pinned inspection.
	// Compact still omits breakdown content. A custom layout also keeps track
	// inspection keyboard-reachable when its breakdown is folded or omitted.
	// Nil preserves the default layout and keyboard order.
	Layout func(overview, breakdown func())
}

var defaultUsageAccent = theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens().Accent

// UsageColor returns a categorical slot from the Light appearance.
// Use UsageColorFor to resolve the same slot for the current theme.
func UsageColor(index int) ui.Color {
	return usageColor(defaultUsageAccent, index)
}

// UsageColorFor returns the categorical slot shared by usage tracks and legends
// for t. Resolve a stable index with c.Theme() while building the view so the
// slot follows appearance changes. Like UsageColor, negative indices use the
// first slot and indices beyond the palette wrap. A nil theme uses Light.
func UsageColorFor(t *ui.Theme, index int) ui.Color {
	if t == nil {
		return UsageColor(index)
	}
	return usageColor(theme.TokensFor(t).Accent, index)
}

func usageColor(accent theme.AccentTokens, index int) ui.Color {
	colors := usageColors(accent)
	return colors[metercore.ColorSlotIndex(index, len(colors))]
}

func usageColors(accent theme.AccentTokens) [7]ui.Color {
	return [...]ui.Color{accent.Brand.Mark, accent.Amber.Mark, accent.Blue.Mark, accent.Green.Mark, accent.Purple.Mark, accent.Teal.Mark, accent.Indigo.Mark}
}

type usageMeterLocal struct {
	inspection metercore.InspectionState
	segBuf     []metercore.UsageSegmentInput
	itemBuf    []metercore.TrackItem
	colorBuf   []ui.Color
	seen       map[string]struct{}
}

// UsageMeter shows the actual used/limit pair with optional colored categories.
// Overage uses a total-sized track and a visible limit marker, preserving amounts
// above 100%. Invalid breakdowns fall back to the total with an explicit notice.
func UsageMeter(c *ui.Context, o UsageMeterOptions) ui.Element {
	tok := theme.TokensOf(c)
	muted, caption := tok.Text.Tertiary, tok.Typography.Caption
	ink, radius := tok.Border.Control, tok.Radius.Control
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl)
	local := ui.Local(root, "usage-inspection", func() usageMeterLocal {
		return usageMeterLocal{seen: make(map[string]struct{})}
	})
	return root.Children(func() {
		label := func() {
			if o.Label != "" {
				ui.Text(c, o.Label).FontWeight(500).MinWidth(0)
			}
		}
		local.segBuf = local.segBuf[:0]
		for i := range o.Segments {
			s := o.Segments[i]
			local.segBuf = append(local.segBuf, metercore.UsageSegmentInput{ID: s.ID, Label: s.Label, Value: s.Value})
		}
		plan := metercore.PlanUsageMeter(
			local.itemBuf, local.seen, o.Used, o.Limit, o.WarnAt, o.Unknown,
			local.segBuf, i18n.Text(c, "usageUsed", nil), i18n.Text(c, "usageFree", nil),
		)
		local.itemBuf = plan.Items
		if !plan.Classification.Valid {
			overview := func() {
				label()
				ui.Text(c, i18n.Text(c, "usageUnknown", nil)).TextColor(muted)
				capacityTrack(c, usageTrackHeight).Draw(func(p *ui.Painter, r ui.Rect) {
					paintUnknownTrack(p, r, ink, radius)
				})
			}
			if o.Layout == nil {
				overview()
			} else {
				o.Layout(overview, func() {})
			}
			return
		}
		cls := plan.Classification
		status := i18n.Text(c, "usageRemaining", map[string]any{"amount": metercore.FormatUsageQuantity(cls.Remaining, o.Unit)})
		tone := tok.Text.Tertiary
		switch cls.Severity {
		case metercore.UsageOver:
			status = i18n.Text(c, "usageOver", map[string]any{"amount": metercore.FormatUsageQuantity(cls.Overage, o.Unit)})
			tone = tok.Status.Danger.Text
		case metercore.UsageNear:
			status = i18n.Text(c, "usageNear", nil)
			tone = tok.Status.Warning.Text
		}
		comparable := plan.Validation.Comparable
		items := plan.Items
		local.colorBuf = resolveUsageTrackColors(local.colorBuf, tok, o.Segments, items)
		itemColors := local.colorBuf
		state := &local.inspection
		state.Reconcile(items)
		disabled, observe := watchDisabled(c, root)
		defer observe()
		reduced := motion.Reduced(c, o.ReduceMotion) || disabled || motionPaused(c, root)
		clearInspection := func() {
			if o.Layout != nil && !state.HasPinned() {
				return
			}
			c.OnShortcut(0, ui.KeyEscape, func() { state.ClearPinned() })
		}
		hovered, focused := -1, -1
		// Both regions build in this pass; apply inspection after both queried input.
		// No element or slot function enters retained state.
		var headline ui.Element
		var cells, legends, backgrounds []ui.Element
		overview := func() {
			clearInspection()
			if o.Label != "" {
				ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
					label()
					headline = ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Baseline).Gap(theme.SpaceInline)
				})
			} else {
				headline = ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Baseline).Gap(theme.SpaceInline)
			}
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
				_, cells = usageTrack(c, items, itemColors, plan.Denominator, state, &hovered, &focused, usageTrackOptions{
					Height: usageTrackHeight, Gap: usageTrackGap, Used: o.Used, Limit: o.Limit,
					Label: o.Label + " · " + fmt.Sprintf("%.1f%%", cls.Ratio*100) + " · " + status,
					Unit:  o.Unit, Keyboard: o.Compact || o.Layout != nil || len(o.Segments) == 0 || !comparable,
					WatchWidth: true, ReduceMotion: reduced,
				})
				ui.Text(c, status).FontSize(caption).TextColor(tone).Role(ui.RoleStatus)
				if len(o.Segments) > 0 && !comparable {
					key := "usageMismatch"
					if plan.Validation.Aligned {
						key = "usageUnidentifiedSegments"
					}
					ui.Text(c, i18n.Text(c, key, nil)).FontSize(caption).TextColor(muted)
				}
			})
		}
		colors := usageColors(tok.Accent)
		breakdown := func() {
			if o.Compact || len(o.Segments) == 0 {
				return
			}
			if o.Layout != nil {
				clearInspection()
			}
			if comparable {
				legends, backgrounds = usageInteractiveLegend(c, items, itemColors, o, state, &hovered, &focused)
			} else {
				// Invalid estimates stay readable; they cannot select fabricated geometry.
				for i, segment := range o.Segments {
					c.Key(itemKeyString(metercore.ItemKey{Fallback: i + 1}))
					value := i18n.Text(c, "usageUnknown", nil)
					if metercore.IsFinite(segment.Value) && segment.Value >= 0 {
						value = metercore.FormatUsageQuantity(segment.Value, o.Unit)
					}
					color := segment.Color
					if color == ui.Transparent {
						color = colors[i%len(colors)]
					}
					usageLegend(c, segment.Label, value, color)
				}
			}
		}
		if o.Layout == nil {
			overview()
			breakdown()
		} else {
			o.Layout(overview, breakdown)
		}
		active := state.Active(items, hovered, focused)
		usageInspectionHeadline(c, headline, o, items, active, reduced)
		for i, cell := range cells {
			usageHighlight(cell, active >= 0 && i != active, reduced)
		}
		for i, legend := range legends {
			usageHighlight(legend, active >= 0 && i != active, reduced)
			fade := float32(1)
			if i == active {
				fade = 0
			}
			usageFade(backgrounds[i], fade, reduced)
		}
	})
}

func resolveUsageTrackColors(dst []ui.Color, tok theme.Tokens, segments []UsageSegment, items []metercore.TrackItem) []ui.Color {
	dst = dst[:0]
	for i := range items {
		item := items[i]
		switch item.Key.Kind {
		case metercore.ItemUsed:
			dst = append(dst, tok.Accent.Blue.Mark)
		case metercore.ItemFree:
			dst = append(dst, meterEmptyTrackColor(tok, false))
		default:
			color := ui.Transparent
			if item.SourceIndex >= 0 && item.SourceIndex < len(segments) {
				color = segments[item.SourceIndex].Color
			}
			if color == ui.Transparent {
				color = usageColor(tok.Accent, item.ColorSlot)
			}
			dst = append(dst, color)
		}
	}
	return dst
}

func usageLegend(c *ui.Context, label, value string, color ui.Color) {
	tok := theme.TokensOf(c)
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
		ui.Box(c).Size(7, 7).Radius(tok.Radius.Micro).Background(color).Shrink(0)
		ui.Text(c, label).MinWidth(0).Grow(1).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
		ui.Text(c, value).MinWidth(0).MaxWidth(140).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Tertiary)
	})
}
