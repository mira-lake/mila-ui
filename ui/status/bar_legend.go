package status

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BarLegendOptions configures a standalone or shared status legend.
// Pass the same *BarInspection to [BarLegend] and one or more [Bar] controls
// to coordinate hover, keyboard focus, and click-to-pin status spotlighting.
type BarLegendOptions struct {
	// Statuses optionally supplies the status vocabulary in display order. When
	// empty, [DefaultBarStatuses] is used.
	Statuses []BarStatus
	// Counts optionally supplies per-status segment totals (for example from
	// [CountBarSegments]). When Counts is nil, both ShowCounts and HideZero have
	// no effect.
	Counts map[BarStatusID]int
	// Style selects slim strip swatches ([BarStyleStrip], default) or square
	// block swatches ([BarStyleBlock]).
	Style BarStyle
	// ShowCounts displays numeric count badges beside each legend item when
	// Counts is non-nil.
	ShowCounts bool
	// HideZero omits legend items whose count is zero when Counts is non-nil.
	HideZero bool
	// Inspection coordinates spotlighting with connected [Bar] controls. When
	// nil, BarLegend falls back to component-local inspection state so hover,
	// focus, and pin highlights still work locally without linking to external
	// bars.
	Inspection *BarInspection
	// Disabled makes legend items non-interactive.
	Disabled bool
	// ReduceMotion snaps item opacity transitions immediately.
	ReduceMotion bool
}

type barLegendLocal struct {
	statusCache barStatusCache
	visible     []resolvedBarStatus
	localInsp   BarInspection
}

// BarLegend renders a compact horizontal status legend with optional per-status
// counts and bidirectional spotlight highlighting. Hovering or focusing an item
// highlights matching segments across connected [Bar] instances; clicking pins
// that status until clicked again, cleared with Escape within the legend's
// scope, or reconciled away if the pinned status is removed from Statuses.
// While legend hover, active legend focus, or pinning is active, reverse
// bar-segment highlighting yields to the legend spotlight. Passing a nil
// Inspection uses component-local state so the legend remains locally
// interactive without affecting external bars.
func BarLegend(c *ui.Context, o BarLegendOptions) ui.Element {
	tok := theme.TokensOf(c)
	root := ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceMicro).AlignItems(ui.Center).
		Role(ui.RoleGroup).Label(i18n.Text(c, "statusBarLegendLabel", nil)).Disabled(o.Disabled)
	local := ui.Local(root, "bar-legend", func() barLegendLocal { return barLegendLocal{} })
	table := local.statusCache.get(c, tok, o.Statuses)

	disabled := o.Disabled || root.IsDisabled()
	available := !disabled && !c.WindowHidden() && c.WindowActive() && root.InView()
	reduced := motion.Reduced(c, o.ReduceMotion) || !available

	insp := o.Inspection
	if insp == nil {
		insp = &local.localInsp
	}
	// The legend owns pin reconciliation against its status dictionary so
	// subscribing bars with narrower dictionaries never wipe a valid pin.
	insp.inspection.Reconcile(table.index)
	ownerID := root.ID()
	services := c.Services()
	mount.Bind(c, root, "bar-legend-mount", barInspectionMountKey{insp: insp, ownerID: ownerID}, func(k barInspectionMountKey) {
		if k.insp.inspection.ReleaseOwner(k.ownerID) {
			services.Invalidate()
		}
	})
	if !available {
		insp.setLegendHover(c, ownerID, "")
		insp.setLegendFocus(c, ownerID, "")
	}

	local.visible = local.visible[:0]
	for _, entry := range table.list {
		if o.HideZero && o.Counts != nil && o.Counts[entry.status.ID] == 0 {
			continue
		}
		local.visible = append(local.visible, entry)
	}

	hoveredID := BarStatusID("")
	focusedID := BarStatusID("")
	pills := make([]ui.Element, 0, len(local.visible))

	root.FocusGroup(ui.Horizontal | ui.Vertical).Children(func() {
		for _, entry := range local.visible {
			id := entry.status.ID
			c.Key(id)
			pinned := insp.Pinned() == id
			count := 0
			hasCount := o.ShowCounts && o.Counts != nil
			if hasCount {
				count = o.Counts[id]
			}
			accessible := entry.status.Label
			if hasCount {
				accessible = fmt.Sprintf("%s %d", entry.status.Label, count)
			}
			pill := button.ToggleButton(c, &pinned, accessible, button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					Disabled:     disabled,
					ReduceMotion: o.ReduceMotion,
				},
				Content: func() {},
			}).Padding(theme.SpaceMicro, theme.SpaceTight).
				Gap(theme.SpaceInline).
				Radius(tok.Radius.Control)
			pill.OnClick(func() {
				if disabled {
					return
				}
				insp.inspection.TogglePin(id)
				c.Invalidate()
			})
			if available {
				if pill.Hovered() {
					hoveredID = id
				}
				if pill.Focused() {
					focusedID = id
				}
			}
			pills = append(pills, pill)
		}
	})

	if available {
		insp.setLegendHover(c, ownerID, hoveredID)
		insp.setLegendFocus(c, ownerID, focusedID)
		// Scope Escape strictly to this legend root and only while a legend
		// spotlight or pin can actually be dismissed, leaving host overlays intact.
		if insp.inspection.Dismissible() {
			root.OnShortcut(0, ui.KeyEscape, func() {
				if insp.inspection.Dismiss() {
					c.Invalidate()
				}
			})
		}
	}

	activeID, filterActive := insp.inspection.Highlight()
	for i, pill := range pills {
		entry := local.visible[i]
		id := entry.status.ID
		pinned := insp.Pinned() == id
		highlighted := activeID == id
		dimmed := filterActive && activeID != "" && activeID != id

		if pinned {
			pill.Background(tok.Selection.Surface).Border(theme.BorderWidthBase, tok.Selection.Border)
		} else if highlighted {
			pill.Background(tok.Surface.Hover)
			if tok.Mode == theme.AppearanceBlack || tok.HighContrast {
				pill.Border(theme.BorderWidthBase, tok.Border.Subtle)
			} else {
				pill.Border(theme.BorderWidthBase, ui.Transparent)
			}
		} else {
			pill.Border(theme.BorderWidthBase, ui.Transparent)
		}

		labelInk := tok.Text.Secondary
		if pinned || highlighted {
			labelInk = tok.Text.Primary
		}
		if disabled {
			labelInk = tok.Disabled.Text
		}

		count := 0
		hasCount := o.ShowCounts && o.Counts != nil
		if hasCount {
			count = o.Counts[id]
		}
		pill.Children(func() {
			swatchColor := entry.tone.Mark
			if disabled {
				swatchColor = tok.Disabled.Icon
			}
			if o.Style == BarStyleBlock {
				ui.Box(c).Size(7, 7).Radius(tok.Radius.Micro).Background(swatchColor).Shrink(0).AccessHidden(true)
			} else {
				ui.Box(c).Size(3, 10).Radius(tok.Radius.Micro).Background(swatchColor).Shrink(0).AccessHidden(true)
			}
			ui.Text(c, entry.status.Label).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(labelInk).NoWrap().AccessHidden(true)
			if hasCount {
				countInk := tok.Text.Tertiary
				if pinned || highlighted {
					countInk = tok.Text.Secondary
				}
				if disabled {
					countInk = tok.Disabled.Text
				}
				ui.Text(c, fmt.Sprintf("%d", count)).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(countInk).NoWrap().AccessHidden(true)
			}
		})

		fade := float32(0)
		if dimmed {
			// Keep unfocused legend choices clearly legible as clickable options
			// while still receding behind the active or pinned spotlight pill.
			fade = .32
		}
		if reduced {
			pill.Opacity(1 - fade)
		} else {
			pill.AnimatePose(ui.Pose{Fade: fade}, ui.Animation{Duration: theme.DurationFast})
		}
	}

	return root
}
