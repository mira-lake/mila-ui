package meter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ContextUsageOptions supplies optional budget and disclosure presentation.
// Buffer reserves capacity; it is never added to observed Used. Nil omits it;
// a nonnil unknown amount remains unknown. Expanded belongs to the original
// object/window; nil keeps the details visible.
type ContextUsageOptions struct {
	Expanded     *bool
	Buffer       *ContextAmount
	ReduceMotion bool
}

type contextUsageLocal struct {
	inspection metercore.InspectionState
	scratch    contextUsageViewScratch
	budgetRows []metercore.ContextUsageRow
	budgetCols []ui.Color
}

// ContextUsage preserves the simple panel entry. Use ContextUsagePanel to also
// supply reserved capacity. A nil expanded keeps details
// visible; a nonnil pointer belongs to the original object/window.
func ContextUsage(c *ui.Context, v ContextSnapshot, expanded *bool) ui.Element {
	return ContextUsagePanel(c, v, ContextUsageOptions{Expanded: expanded})
}

// ContextUsagePanel builds a compact capacity panel with aligned category,
// amount and window-share columns and optional reserve. Its independently
// interactive summary strip stays visible while
// details fold. Data and updates belong to the caller. Inspection and disclosure
// perform no I/O, model request, compression or file read.
func ContextUsagePanel(c *ui.Context, v ContextSnapshot, o ContextUsageOptions) ui.Element {
	tok := theme.TokensOf(c)
	emptyTrack, trackRadius := meterEmptyTrackColor(tok, false), metercore.TrackRadius(theme.CapacityTrackCompactHeight, tok.Radius.Control)
	panel := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline)
	local := ui.Local(panel, "context-usage", func() contextUsageLocal { return contextUsageLocal{} })
	disabled, observe := watchDisabled(c, panel)
	defer observe()
	reduced := motion.Reduced(c, o.ReduceMotion) || disabled || motionPaused(c, panel)
	return panel.Children(func() {
		title := i18n.Text(c, "usageContext", nil)
		plan, itemColors, rowColors, notices := contextUsagePlanFor(c, &local.scratch, v, o, "", "usageContextMismatch", "usageContextOver")
		rows, items := plan.Rows, plan.Items
		local.inspection.Reconcile(items)
		used, limit, known := plan.Used, plan.Limit, plan.Known
		hovered, focused := -1, -1
		var estimate ui.Element
		var cells, marks, backgrounds []ui.Element
		var indices []int
		clearInspection := func() {
			if local.inspection.HasPinned() {
				c.OnShortcut(0, ui.KeyEscape, func() { local.inspection.ClearPinned() })
			}
		}
		card.ExpandableCard(c, o.Expanded, card.ExpandableCardOptions{Title: title, Icon: icons.CircleDot(), OverviewStyle: card.OverviewStrip, Overview: func() {
			clearInspection()
			contextUsageSummary(c, v, reduced)
			if v.CategoriesEstimated {
				estimate = ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center)
			}
			if known {
				label := title + " · " + metercore.FormatContextPercent(toCoreAmount(v.Used), toCoreAmount(v.Window)) + " · " + metercore.FormatContextUsageAmount(toCoreAmount(v.Used)) + " / " + metercore.FormatContextUsageAmount(toCoreAmount(v.Window))
				if v.CategoriesEstimated {
					label = i18n.Text(c, "usageReadableComposition", nil) + " · " + metercore.FormatContextUsageAmount(metercore.Amount{Known: true, Amount: used, Quality: "≈"}) + " / " + metercore.FormatContextUsageAmount(toCoreAmount(v.Window))
				}
				track, parts := usageTrack(c, items, itemColors, limit, &local.inspection, &hovered, &focused, usageTrackOptions{
					Height: theme.CapacityTrackCompactHeight, Gap: 1, Used: used, Limit: v.Window.Amount, Label: label, Keyboard: true, ReduceMotion: reduced,
				})
				if v.CategoriesEstimated {
					track.Background(emptyTrack).Radius(trackRadius)
				}
				cells = parts
			} else {
				capacityTrack(c, theme.CapacityTrackCompactHeight).Background(emptyTrack).Label(i18n.Text(c, "usageUnknown", nil))
			}
			notices.render(c)
		}}, func() {
			clearInspection()
			marks, backgrounds, indices = contextUsageTable(c, rows, rowColors, &local.inspection, &hovered, &focused)
			if v.CategoriesEstimated && (v.Remaining.Known || o.Buffer != nil) {
				ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Padding(theme.SpaceInline, 0, 0).Children(func() {
					ui.Text(c, i18n.Text(c, "usageObservedBudget", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
					local.budgetRows = metercore.AppendContextBudgetRows(local.budgetRows[:0], toCoreAmount(v.Remaining), toCoreAmount(v.Window), toCoreAmountPtr(o.Buffer), metercore.ContextUsageLabels{
						Free:    i18n.Text(c, "usageFree", nil),
						Reserve: i18n.Text(c, "usageBuffer", nil),
					})
					local.budgetCols = resolveContextRowColors(local.budgetCols, tok, v.Categories, local.budgetRows)
					contextUsageTable(c, local.budgetRows, local.budgetCols, &local.inspection, &hovered, &focused)
				})
			}
		})
		active := local.inspection.Active(items, hovered, focused)
		if v.CategoriesEstimated {
			label := i18n.Text(c, "usageReadableCompositionCaption", nil)
			value := i18n.Text(c, "usageUnknownValue", nil)
			if active >= 0 {
				// The estimated track and its rows have the same category order.
				label, value = rows[active].Label, metercore.FormatContextUsageAmount(rows[active].Value)
			} else if known {
				share := metercore.FormatContextPercent(metercore.Amount{Known: true, Amount: used}, toCoreAmount(v.Window))
				value = i18n.Text(c, "usageReadableWindowShare", map[string]any{"percent": share})
			}
			contextUsageInspectionCaption(c, estimate, label, value)
		}
		for i, e := range cells {
			contextUsageDim(e, active >= 0 && i != active, reduced)
		}
		for i, mark := range marks {
			index := indices[i]
			if index < 0 {
				continue
			}
			contextUsageDim(mark, active >= 0 && active != index, reduced)
			fade := float32(1)
			if active == index {
				fade = 0
			}
			usageFade(backgrounds[i], fade, reduced)
		}
		if meta := metercore.JoinNonEmpty(" · ", v.Scope, v.Basis, v.At, v.SourceLabel, v.Detail); meta != "" {
			ui.Text(c, meta).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).Selectable()
		}
	})
}

func (n contextUsageNotices) render(c *ui.Context) {
	tok := theme.TokensOf(c)
	if n.overflow != "" {
		ui.Text(c, n.overflow).FontSize(tok.Typography.Caption).TextColor(tok.Status.Danger.Text).Role(ui.RoleStatus)
	}
	if n.detail != "" {
		ui.Text(c, n.detail).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).Role(ui.RoleStatus)
	}
}

func contextUsageEstimateCaption(c *ui.Context) {
	tok := theme.TokensOf(c)
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceInline).Children(func() {
		ui.Text(c, i18n.Text(c, "usageReadableComposition", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
		ui.Text(c, i18n.Text(c, "usageWindowShare", nil)).Grow(1).MinWidth(0).TextAlign(ui.End).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
	})
}

func contextUsageInspectionCaption(c *ui.Context, slot ui.Element, label, value string) {
	tok := theme.TokensOf(c)
	slot.Children(func() {
		ui.Text(c, label).Grow(1).MinWidth(0).SingleLine().FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
		ui.Text(c, value).MinWidth(0).Shrink(1).SingleLine().TextAlign(ui.End).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Tertiary)
	})
}

func contextUsageDim(e ui.Element, dim, reduced bool) {
	fade := float32(0)
	if dim {
		fade = .45
	}
	usageFade(e, fade, reduced)
}

func contextUsageSummary(c *ui.Context, v ContextSnapshot, reduced bool) {
	tok := theme.TokensOf(c)
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
		contextPercent(c, v, !reduced).Shrink(0).FontSize(tok.Typography.Section).FontWeight(600)
		ui.Text(c, i18n.Text(c, "usageUsed", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
		ui.Text(c, metercore.FormatContextUsageAmount(toCoreAmount(v.Used))+" / "+metercore.FormatContextUsageAmount(toCoreAmount(v.Window))).Grow(1).MinWidth(0).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextAlign(ui.End).TextColor(tok.Text.Tertiary)
	})
}

func contextUsageNumbers(c *ui.Context, value metercore.Amount, percent string) {
	tok := theme.TokensOf(c)
	ui.Text(c, metercore.FormatContextUsageAmount(value)).Width(64).MinWidth(0).Shrink(0).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextAlign(ui.End).TextColor(tok.Text.Tertiary)
	ui.Text(c, percent).Width(50).MinWidth(0).Shrink(0).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextAlign(ui.End)
}

func contextUsageTable(c *ui.Context, rows []metercore.ContextUsageRow, rowColors []ui.Color, s *metercore.InspectionState, hovered, focused *int) ([]ui.Element, []ui.Element, []int) {
	tok := theme.TokensOf(c)
	var marks, backgrounds []ui.Element
	var indices []int
	ui.Column(c).FillWidth().MinWidth(0).Gap(2).FocusGroup(ui.Vertical | ui.Horizontal).Children(func() {
		for i, row := range rows {
			index := row.TrackIndex
			color := rowColors[i]
			c.Key(itemKeyString(row.Key))
			var root ui.Element
			if index >= 0 {
				chosen := s.IsPinned(row.Key)
				root = ui.ToggleBase(c, &chosen).Padding(0).Radius(tok.Radius.Control).Label(row.Label + ", " + metercore.FormatContextUsageAmount(row.Value) + ", " + row.Percent).
					Cursor(ui.CursorPointer).OnClick(func() { s.Toggle(row.Key) })
				if root.Hovered() {
					*hovered = index
				}
				if root.Focused() {
					*focused = index
				}
			} else {
				root = ui.Row(c)
			}
			root.FillWidth().MinWidth(0).Children(func() {
				bg := ui.Box(c).Absolute().Left(0).Top(0).WidthPercent(100).HeightPercent(100).Radius(tok.Radius.Control).Background(tok.Surface.Hover).AccessHidden(true)
				backgrounds = append(backgrounds, bg)
				if index < 0 {
					bg.Opacity(0)
				}
				ui.Row(c).FillWidth().MinWidth(0).MinHeight(22).Gap(theme.SpaceInline).AlignItems(ui.Center).ZIndex(1).Children(func() {
					mark := ui.Box(c).Size(7, 7).Radius(tok.Radius.Micro).Shrink(0)
					marks = append(marks, mark)
					if row.Key.Kind == metercore.ItemReserve {
						surface := tok.Surface.Subtle
						mark.Draw(func(p *ui.Painter, r ui.Rect) { usageReservePaint(p, r, color, surface, 2) })
					} else {
						mark.Background(color)
					}
					ui.Text(c, row.Label).Grow(1).MinWidth(0).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
					contextUsageNumbers(c, row.Value, row.Percent)
				})
			})
			indices = append(indices, index)
		}
	})
	return marks, backgrounds, indices
}
