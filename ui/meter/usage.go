package meter

import (
	"fmt"
	"github.com/mira-lake/mila-ui/ui/motion"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	inspection usageInspection
}

type contextUsageRow struct {
	key        usageItemKey
	label      string
	value      ContextAmount
	color      ui.Color
	percent    string
	trackIndex int // -1 when this reading has no matching track segment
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
	emptyTrack, trackRadius := meterEmptyTrackColor(tok, false), capacityTrackRadius(theme.CapacityTrackCompactHeight, tok.Radius.Control)
	panel := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline)
	local := ui.Local(panel, "context-usage", func() contextUsageLocal { return contextUsageLocal{} })
	disabled, observe := watchDisabled(c, panel)
	defer observe()
	reduced := motion.Reduced(c, o.ReduceMotion) || disabled || motionPaused(c, panel)
	return panel.Children(func() {
		title := i18n.Text(c, "usageContext", nil)
		rows, items, notices := contextUsageData(c, v, o)
		local.inspection.reconcile(items)
		used, limit, known := contextUsageTrackReading(v, items)
		hovered, focused := -1, -1
		var estimate ui.Element
		var cells, marks, backgrounds []ui.Element
		var indices []int
		clearInspection := func() {
			if local.inspection.hasPinned {
				c.OnShortcut(0, ui.KeyEscape, func() {
					local.inspection.hasPinned = false
					local.inspection.suppressFocus = true
				})
			}
		}
		card.ExpandableCard(c, o.Expanded, card.ExpandableCardOptions{Title: title, Icon: icons.CircleDot(), OverviewStyle: card.OverviewStrip, Overview: func() {
			clearInspection()
			contextUsageSummary(c, v, reduced)
			if v.CategoriesEstimated {
				estimate = ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center)
			}
			if known {
				label := title + " · " + contextUsagePercent(v.Used, v.Window) + " · " + contextUsageAmount(v.Used) + " / " + contextUsageAmount(v.Window)
				if v.CategoriesEstimated {
					label = i18n.Text(c, "usageReadableComposition", nil) + " · " + contextUsageAmount(ContextAmount{Known: true, Amount: used, Quality: "≈"}) + " / " + contextUsageAmount(v.Window)
				}
				track, parts := usageTrack(c, items, limit, &local.inspection, &hovered, &focused, usageTrackOptions{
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
			marks, backgrounds, indices = contextUsageTable(c, rows, &local.inspection, &hovered, &focused)
			if v.CategoriesEstimated && (v.Remaining.Known || o.Buffer != nil) {
				ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Padding(theme.SpaceInline, 0, 0).Children(func() {
					ui.Text(c, i18n.Text(c, "usageObservedBudget", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
					contextUsageTable(c, appendContextUsageBudgetRows(c, nil, v, o), &local.inspection, &hovered, &focused)
				})
			}
		})
		active := local.inspection.active(items, hovered, focused)
		if v.CategoriesEstimated {
			label := i18n.Text(c, "usageReadableCompositionCaption", nil)
			value := i18n.Text(c, "usageUnknownValue", nil)
			if active >= 0 {
				// The estimated track and its rows have the same category order.
				label, value = rows[active].label, contextUsageAmount(rows[active].value)
			} else if known {
				share := contextUsagePercent(ContextAmount{Known: true, Amount: used}, v.Window)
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
		meta := nonemptyStrings(v.Scope, v.Basis, v.At, v.SourceLabel, v.Detail)
		if len(meta) > 0 {
			ui.Text(c, strings.Join(meta, " · ")).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).Selectable()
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
		ui.Text(c, contextUsageAmount(v.Used)+" / "+contextUsageAmount(v.Window)).Grow(1).MinWidth(0).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextAlign(ui.End).TextColor(tok.Text.Tertiary)
	})
}

func contextUsageAmount(v ContextAmount) string {
	if !v.Known || !contextFinite(v.Amount) || v.Amount < 0 {
		return "—"
	}
	value := v.Text
	if value == "" {
		if v.Amount >= 1000 {
			value = fmt.Sprintf("%.1fk", v.Amount/1000)
		} else {
			value = fmt.Sprintf("%.0f", v.Amount)
		}
	}
	if v.Quality != "" {
		value = v.Quality + " " + value
	}
	return value
}
func contextUsagePercent(v, window ContextAmount) string {
	if !v.Known || !window.Known || !usageValid(v.Amount, window.Amount) {
		return "—"
	}
	p := v.Amount / window.Amount * 100
	if p > 0 && p < .05 {
		return "<0.1%"
	}
	return fmt.Sprintf("%.1f%%", p)
}
func contextUsageNumbers(c *ui.Context, value ContextAmount, percent string) {
	tok := theme.TokensOf(c)
	ui.Text(c, contextUsageAmount(value)).Width(64).MinWidth(0).Shrink(0).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextAlign(ui.End).TextColor(tok.Text.Tertiary)
	ui.Text(c, percent).Width(50).MinWidth(0).Shrink(0).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextAlign(ui.End)
}

func contextUsageTable(c *ui.Context, rows []contextUsageRow, s *usageInspection, hovered, focused *int) ([]ui.Element, []ui.Element, []int) {
	tok := theme.TokensOf(c)
	var marks, backgrounds []ui.Element
	var indices []int
	ui.Column(c).FillWidth().MinWidth(0).Gap(2).FocusGroup(ui.Vertical | ui.Horizontal).Children(func() {
		for _, row := range rows {
			index := row.trackIndex
			c.Key(row.key.String())
			var root ui.Element
			if index >= 0 {
				chosen := s.hasPinned && s.pinned == row.key
				root = ui.ToggleBase(c, &chosen).Padding(0).Radius(tok.Radius.Control).Label(row.label + ", " + contextUsageAmount(row.value) + ", " + row.percent).
					Cursor(ui.CursorPointer).OnClick(func() { s.toggle(row.key) })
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
					if row.key.kind == 3 {
						surface := tok.Surface.Subtle
						mark.Draw(func(p *ui.Painter, r ui.Rect) { usageReservePaint(p, r, row.color, surface, 2) })
					} else {
						mark.Background(row.color)
					}
					ui.Text(c, row.label).Grow(1).MinWidth(0).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
					contextUsageNumbers(c, row.value, row.percent)
				})
			})
			indices = append(indices, index)
		}
	})
	return marks, backgrounds, indices
}

func nonemptyStrings(items ...string) []string {
	var out []string
	for _, s := range items {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}
