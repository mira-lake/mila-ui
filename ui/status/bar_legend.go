package status

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BarLegendOptions configures a standalone or shared status legend.
// Pass the same *BarInspection to [BarLegend] and one or more [Bar] controls
// to coordinate hover, keyboard focus, and click-to-pin status spotlighting.
type BarLegendOptions struct {
	Statuses     []BarStatus
	Counts       map[BarStatusID]int
	Style        BarStyle
	ShowCounts   bool
	HideZero     bool
	Inspection   *BarInspection
	Disabled     bool
	ReduceMotion bool
}

type barLegendLocal struct {
	statusCache barStatusCache
	visible     []resolvedBarStatus
	boundInsp   *BarInspection
	localInsp   BarInspection
}

// BarLegend renders a compact horizontal status legend with optional per-status
// counts and bidirectional spotlight highlighting. Hovering or focusing an item
// highlights matching segments across connected [Bar] instances; clicking pins
// that status until clicked again or cleared with Escape.
func BarLegend(c *ui.Context, o BarLegendOptions) ui.Element {
	tok := theme.TokensFor(c.Theme())
	root := ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceMicro).AlignItems(ui.Center).
		Role(ui.RoleGroup).Label(i18n.Text(c, "statusBarLegendLabel", nil)).Disabled(o.Disabled)
	local := ui.Local(root, "bar-legend", func() barLegendLocal { return barLegendLocal{} })
	table := local.statusCache.get(c, tok, o.Statuses)

	disabled := o.Disabled || root.IsDisabled()
	available := !disabled && !c.WindowHidden() && c.WindowActive() && root.InView()
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion || !available

	insp := o.Inspection
	if insp == nil {
		insp = &local.localInsp
	}
	// The legend owns pin reconciliation against its status dictionary so
	// subscribing bars with narrower dictionaries never wipe a valid pin.
	insp.reconcile(table.index)
	ownerID := root.ID()
	if local.boundInsp != nil && local.boundInsp != insp {
		if local.boundInsp.releaseOwner(ownerID) {
			c.Invalidate()
		}
	}
	local.boundInsp = insp
	mount.Bind(c, root, "bar-legend-mount", barInspectionMountKey{insp: insp, ownerID: ownerID}, func(k barInspectionMountKey) {
		k.insp.releaseOwner(k.ownerID)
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
			pill := ui.ToggleBase(c, &pinned).
				MinHeight(theme.ControlHeightCompact).Padding(theme.SpaceMicro, theme.SpaceTight).
				Gap(theme.SpaceInline).AlignItems(ui.Center).
				Radius(theme.RadiusControl).Label(accessible).Disabled(disabled).Cursor(ui.CursorPointer)
			tok.ConfigureFocusRing(pill, false)
			pill.OnClick(func() {
				if disabled {
					return
				}
				insp.togglePin(id)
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
		if insp.hasDismissibleLegendState() {
			root.OnShortcut(0, ui.KeyEscape, func() {
				if insp.clearOnEscape() {
					c.Invalidate()
				}
			})
		}
	}

	activeID, filterActive := insp.legendHighlight()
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
				ui.Box(c).Size(7, 7).Radius(theme.RadiusMicro).Background(swatchColor).Shrink(0).AccessHidden(true)
			} else {
				ui.Box(c).Size(3, 10).Radius(theme.RadiusMicro).Background(swatchColor).Shrink(0).AccessHidden(true)
			}
			ui.Text(c, entry.status.Label).FontSize(theme.FontCaption).FontWeight(500).TextColor(labelInk).NoWrap().AccessHidden(true)
			if hasCount {
				countInk := tok.Text.Tertiary
				if pinned || highlighted {
					countInk = tok.Text.Secondary
				}
				if disabled {
					countInk = tok.Disabled.Text
				}
				ui.Text(c, fmt.Sprintf("%d", count)).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(countInk).NoWrap().AccessHidden(true)
			}
		})

		fade := float32(0)
		if dimmed {
			fade = .66
		}
		if reduced {
			pill.Opacity(1 - fade)
		} else {
			pill.AnimatePose(ui.Pose{Fade: fade}, ui.Animation{Duration: theme.DurationFast})
		}
	}

	return root
}
