package meter

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
	"time"
)

func contextWindowCategories(c *ui.Context, v ContextSnapshot, rows []contextUsageRow, items []usageTrackItem, o ContextWindowOptions, s *contextWindowLocal, hovered, focused *int, reduced bool) {
	tok := theme.TokensFor(c.Theme())
	if len(v.Categories) == 0 {
		active := s.inspection.active(items, *hovered, *focused)
		s.hasActive = active >= 0
		if s.hasActive {
			s.active = items[active].key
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
			AlignItems(ui.Center).Radius(c.Theme().Radius).Cursor(ui.CursorPointer).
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
			inner.Children(func() { contextWindowLegend(c, rows, items, s, hovered, focused, reduced) })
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

func contextWindowCategoryCaption(c *ui.Context, v ContextSnapshot, rows []contextUsageRow, items []usageTrackItem, o ContextWindowOptions, s *contextWindowLocal) {
	tok := theme.TokensFor(c.Theme())
	label := i18n.Text(c, "windowCellUnknown", nil)
	if contextWindowAmountValid(v.Window) && v.Window.Amount > 0 {
		label = i18n.Text(c, "windowCell", map[string]any{"amount": contextUsageAmount(ContextAmount{Known: true, Amount: v.Window.Amount / contextWindowCells})})
	}
	if s.hasActive {
		for _, item := range items {
			if item.key != s.active {
				continue
			}
			value := v.Used
			for _, row := range rows {
				if row.key == item.key {
					value = row.value
					break
				}
			}
			label = item.label + " · " + contextUsageAmount(value)
			break
		}
	}
	ui.Text(c, label).MinWidth(0).FontSize(theme.FontCaption).TextColor(tok.Text.Tertiary)
	if contextWindowThreshold(o.Threshold) {
		ui.Text(c, i18n.Text(c, "windowThreshold", map[string]any{"percent": strings.TrimSuffix(fmt.Sprintf("%.1f", o.Threshold*100), ".0")})).
			Grow(1).MinWidth(0).TextAlign(ui.End).FontSize(theme.FontCaption).TextColor(tok.Text.Tertiary)
	}
}

func contextWindowLegend(c *ui.Context, rows []contextUsageRow, items []usageTrackItem, s *contextWindowLocal, hovered, focused *int, reduced bool) {
	tok := theme.TokensFor(c.Theme())
	var roots, backgrounds []ui.Element
	var indices []int
	ui.Column(c).FillWidth().MinWidth(0).Gap(2).FocusGroup(ui.Vertical | ui.Horizontal).Children(func() {
		for _, row := range rows {
			if row.key.kind == 1 || row.key.kind == 3 {
				continue
			}
			index := -1
			for i, item := range items {
				if item.key == row.key {
					index = i
					break
				}
			}
			c.Key(row.key)
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
				var root ui.Element
				if index >= 0 {
					chosen := s.inspection.hasPinned && s.inspection.pinned == row.key
					root = ui.ToggleBase(c, &chosen).OnClick(func() { s.inspection.toggle(row.key) })
				} else {
					root = ui.Row(c)
				}
				root.FillWidth().MinWidth(0).Padding(0).Radius(c.Theme().Radius).Label(row.label + ", " + contextUsageAmount(row.value) + ", " + row.percent)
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
					bg := ui.Box(c).Absolute().Left(0).Top(0).WidthPercent(100).HeightPercent(100).Radius(c.Theme().Radius).Background(tok.Surface.Hover).AccessHidden(true)
					backgrounds = append(backgrounds, bg)
					if index < 0 {
						bg.Opacity(0)
					}
					ui.Row(c).FillWidth().MinWidth(0).MinHeight(27).Gap(theme.SpaceInline).AlignItems(ui.Center).ZIndex(1).Children(func() {
						ui.Box(c).Size(7, 7).Radius(2).Background(row.color).Shrink(0)
						ui.Row(c).Grow(1).MinWidth(0).Gap(2).AlignItems(ui.Center).Children(func() {
							ui.Text(c, row.label).MinWidth(0).FontSize(theme.FontCaption).TextColor(tok.Text.Tertiary)
						})
						contextUsageNumbers(c, row.value, row.percent)
					})
				})
				roots = append(roots, root)
				indices = append(indices, index)
			})
		}
	})
	// Resolve after constructing every native row so keyboard inspection is current.
	active := s.inspection.active(items, *hovered, *focused)
	s.hasActive = active >= 0
	if s.hasActive {
		s.active = items[active].key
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
