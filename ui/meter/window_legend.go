package meter

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func contextWindowCategories(c *ui.Context, v ContextSnapshot, rows []metercore.ContextUsageRow, rowColors []ui.Color, items []metercore.TrackItem, o ContextWindowOptions, s *contextWindowLocal, hovered, focused *int, reduced bool) {
	tok := theme.TokensOf(c)
	if len(v.Categories) == 0 {
		active := s.inspection.Active(items, *hovered, *focused)
		s.hasActive = active >= 0
		if s.hasActive {
			s.active = items[active].Key
		}
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceInline).Justify(ui.SpaceBetween).Children(func() {
			contextWindowCategoryCaption(c, v, rows, items, o, s)
		})
		return
	}
	expanded := o.CategoriesExpanded
	if expanded == nil {
		expanded = &s.categoriesOpen
	}
	c.Key("categories")
	group := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	reduced = reduced || motionPaused(c, group)
	group.Children(func() {
		c.Key("trigger")
		trigger := ui.ButtonBase(c).Bind(s.categoryTrigger).Role(ui.RoleDisclosure).
			Label(i18n.Text(c, "windowCategories", nil)).Expanded(*expanded).
			FillWidth().MinWidth(0).MinHeight(24).Padding(3, 0).Gap(theme.SpaceInline).
			AlignItems(ui.Center).Radius(tok.Radius.Control).Cursor(ui.CursorPointer).
			OnClick(func() { *expanded = !*expanded })
		target := float32(0)
		if *expanded {
			target = 1
		}
		progress := target
		if reduced {
			trigger.Jump("categories-open", target)
		} else {
			progress = trigger.Animate("categories-open", target, 200*time.Millisecond)
		}
		if trigger.Pressed() {
			trigger.Background(tok.Action.GhostPressed)
		} else if trigger.Hovered() {
			trigger.Background(tok.Action.GhostHover)
		}
		if !reduced {
			trigger.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: theme.DurationFast}})
		}
		c.Key("list")
		clip := ui.Column(c).Bind(s.categoryPanel).FillWidth().MinWidth(0).Shrink(0).ClipY().
			Disabled(!*expanded).DimDisabled(false).AccessHidden(!*expanded).
			Hidden(!*expanded && progress == 0)
		var inner ui.Element
		clip.Children(func() {
			inner = ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Padding(theme.SpaceInline, 0, 0)
			inner.Children(func() { contextWindowLegend(c, rows, rowColors, items, s, hovered, focused, reduced) })
		})
		if progress < 1 {
			clip.Height(progress * inner.LayoutBounds().H)
		}
		inner.Opacity(.7 + .3*progress)
		if !*expanded && s.categoryPanel.FocusWithin(c) && (o.Usage.Expanded == nil || *o.Usage.Expanded) {
			s.categoryTrigger.Focus(c)
		}
		// Build the caption after the legend so this frame's category inspection
		// reaches the existing reading. The trigger itself stays before the list.
		trigger.Children(func() {
			ui.Row(c).Grow(1).MinWidth(0).Wrap().Gap(theme.SpaceInline).Justify(ui.SpaceBetween).Children(func() {
				contextWindowCategoryCaption(c, v, rows, items, o, s)
			})
			ui.Icon(c, icons.ChevronRight()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).
				TextColor(tok.Text.Tertiary).Rotate(90 * progress).AccessHidden(true)
		})
	})
}

func contextWindowCategoryCaption(c *ui.Context, v ContextSnapshot, rows []metercore.ContextUsageRow, items []metercore.TrackItem, o ContextWindowOptions, s *contextWindowLocal) {
	tok := theme.TokensOf(c)
	label := i18n.Text(c, "windowCellUnknown", nil)
	winCore := toCoreAmount(v.Window)
	if metercore.AmountValid(winCore) && winCore.Amount > 0 {
		label = i18n.Text(c, "windowCell", map[string]any{"amount": metercore.FormatContextUsageAmount(metercore.Amount{Known: true, Amount: winCore.Amount / metercore.WindowCells})})
	}
	if s.hasActive {
		for _, item := range items {
			if item.Key != s.active {
				continue
			}
			value := toCoreAmount(v.Used)
			for _, row := range rows {
				if row.Key == item.Key {
					value = row.Value
					break
				}
			}
			label = item.Label + " · " + metercore.FormatContextUsageAmount(value)
			break
		}
	}
	ui.Text(c, label).MinWidth(0).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
	if metercore.ThresholdValid(o.Threshold) {
		ui.Text(c, i18n.Text(c, "windowThreshold", map[string]any{"percent": metercore.FormatThresholdPercent(o.Threshold)})).
			Grow(1).MinWidth(0).TextAlign(ui.End).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
	}
}

func contextWindowLegend(c *ui.Context, rows []metercore.ContextUsageRow, rowColors []ui.Color, items []metercore.TrackItem, s *contextWindowLocal, hovered, focused *int, reduced bool) {
	tok := theme.TokensOf(c)
	var roots, backgrounds []ui.Element
	var indices []int
	ui.Column(c).FillWidth().MinWidth(0).Gap(2).FocusGroup(ui.Vertical | ui.Horizontal).Children(func() {
		for i, row := range rows {
			if row.Key.Kind == metercore.ItemFree || row.Key.Kind == metercore.ItemReserve {
				continue
			}
			index := row.TrackIndex
			color := rowColors[i]
			c.Key(itemKeyString(row.Key))
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
				var root ui.Element
				if index >= 0 {
					chosen := s.inspection.IsPinned(row.Key)
					root = ui.ToggleBase(c, &chosen).OnClick(func() { s.inspection.Toggle(row.Key) })
				} else {
					root = ui.Row(c)
				}
				root.FillWidth().MinWidth(0).Padding(0).Radius(tok.Radius.Control).Label(row.Label + ", " + metercore.FormatContextUsageAmount(row.Value) + ", " + row.Percent)
				if index >= 0 && !root.IsDisabled() {
					root.Cursor(ui.CursorPointer)
					if root.Hovered() {
						*hovered = index
					}
					if root.Focused() {
						*focused = index
					}
				}
				root.Children(func() {
					bg := ui.Box(c).Absolute().Left(0).Top(0).WidthPercent(100).HeightPercent(100).Radius(tok.Radius.Control).Background(tok.Surface.Hover).AccessHidden(true)
					backgrounds = append(backgrounds, bg)
					if index < 0 {
						bg.Opacity(0)
					}
					ui.Row(c).FillWidth().MinWidth(0).MinHeight(27).Gap(theme.SpaceInline).AlignItems(ui.Center).ZIndex(1).Children(func() {
						ui.Box(c).Size(7, 7).Radius(tok.Radius.Micro).Background(color).Shrink(0)
						ui.Row(c).Grow(1).MinWidth(0).Gap(2).AlignItems(ui.Center).Children(func() {
							ui.Text(c, row.Label).MinWidth(0).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
						})
						contextUsageNumbers(c, row.Value, row.Percent)
					})
				})
				roots = append(roots, root)
				indices = append(indices, index)
			})
		}
	})
	// Resolve after constructing every native row so keyboard inspection is current.
	active := s.inspection.Active(items, *hovered, *focused)
	s.hasActive = active >= 0
	if s.hasActive {
		s.active = items[active].Key
	}
	for i, e := range roots {
		index := indices[i]
		if index < 0 {
			continue
		}
		usageHighlight(e, active >= 0 && active != index, reduced)
		fade := float32(1)
		if active == index {
			fade = 0
		}
		usageFade(backgrounds[i], fade, reduced)
	}
}
