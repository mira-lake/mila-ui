package mila

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
)

// ContextUsage presents a compact inline context summary and optional native
// disclosure. Pass the same host snapshot/ref as the responsible context reader.
// Total usage and readable estimates remain independent; estimates never stretch
// to the observed Used. expanded belongs to the original object/window.
// A nil expanded pointer keeps all details visible.
func ContextUsage(c *ui.Context, v ContextSnapshot, expanded *bool) ui.Element {
	return InfoCard(c).FillWidth().MinWidth(0).Children(func() {
		title := componentText(c, "usageContext", nil)
		ui.Text(c, title).FontWeight(500)
		ratio, known := contextRatio(v)
		known = known && contextFinite(ratio*100)
		ui.Row(c).FillWidth().Wrap().Gap(SpaceInline).AlignItems(ui.Center).Children(func() {
			percent := componentText(c, "usageUnknown", nil)
			if known {
				percent = fmt.Sprintf("%.1f%%", ratio*100)
			}
			ui.Text(c, percent).FontSize(FontSection).FontWeight(600).FontFeatures("tnum")
			ui.Text(c, componentText(c, "usageUsed", nil)).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
			used, limit := componentText(c, "usageUnknown", nil), componentText(c, "usageUnknown", nil)
			if v.Used.Known && contextFinite(v.Used.Amount) && v.Used.Amount >= 0 {
				used = v.Used.Text
			}
			if v.Window.Known && contextFinite(v.Window.Amount) && v.Window.Amount > 0 {
				limit = v.Window.Text
			}
			ui.Text(c, used+" / "+limit).FontSize(FontCaption).FontFeatures("tnum").TextColor(c.Theme().TextMuted)
		})
		// A separate observed track remains honest when category estimates differ.
		if known {
			parts := []CompositionPart{{Amount: v.Used.Amount, Color: c.Theme().Accent}}
			CompositionTrack(c, math.Max(v.Window.Amount, v.Used.Amount), parts, "").Role(ui.RoleMeter).Range(0, math.Max(v.Window.Amount, v.Used.Amount), v.Used.Amount).Label(title)
			if ratio > 1 {
				ui.Text(c, componentText(c, "usageContextOver", nil)).FontSize(FontCaption).TextColor(c.Theme().Danger)
			}
		}
		details := func() {
			ui.Text(c, componentText(c, "usageEstimates", nil)).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
			parts := make([]CompositionPart, 0, len(v.Categories))
			comparable := v.CategoriesComparable && v.Window.Known && contextFinite(v.Window.Amount) && v.Window.Amount > 0 && len(v.Categories) > 0
			sum := 0.0
			for i, cat := range v.Categories {
				amount := cat.Value.Amount
				if !cat.Value.Known || !contextFinite(amount) || amount < 0 {
					comparable = false
				}
				sum += amount
				color := cat.Color
				if color == ui.Transparent {
					color = UsageColor(i)
				}
				parts = append(parts, CompositionPart{Amount: amount, Color: color})
			}
			comparable = comparable && contextFinite(sum) && sum <= v.Window.Amount
			if comparable {
				CompositionTrack(c, v.Window.Amount, parts, "").Role(ui.RoleGroup).Label(componentText(c, "usageEstimates", nil))
				ui.Text(c, componentText(c, "usageEstimateScope", nil)).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
			} else {
				ui.Text(c, componentText(c, "usageNotComparable", nil)).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
			}
			for i, cat := range v.Categories {
				c.Key(cat.ID)
				color := cat.Color
				if color == ui.Transparent {
					color = UsageColor(i)
				}
				value := componentText(c, "usageUnknown", nil)
				if cat.Value.Known && contextFinite(cat.Value.Amount) && cat.Value.Amount >= 0 {
					value = cat.Value.Text
					if cat.Value.Quality != "" {
						value = cat.Value.Quality + " " + value
					}
				}
				usageLegend(c, cat.Name, value, color)
			}
		}
		if expanded != nil {
			ui.Collapsible(c, componentText(c, "usageBreakdown", nil), expanded, details).FillWidth()
		} else {
			details()
		}
		meta := []string{}
		for _, text := range []string{v.Scope, v.Basis, v.At, v.SourceLabel, v.Detail} {
			if text != "" {
				meta = append(meta, text)
			}
		}
		if len(meta) > 0 {
			ui.Text(c, strings.Join(meta, " · ")).FontSize(FontCaption).TextColor(c.Theme().TextMuted).Selectable()
		}
	})
}
