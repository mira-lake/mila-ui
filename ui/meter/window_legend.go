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

func contextWindowCategories(c *ui.Context, v ContextSnapshot, rows []contextUsageRow, items []usageTrackItem, o ContextWindowOptions, s *contextWindowLocal, filesOpen *bool, hovered, focused *int, reduced bool) {
	if len(v.Categories) == 0 && len(o.Usage.Files) == 0 {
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
	ui.Column(c).FillWidth().MinWidth(0).Gap(0).Children(func() {
		c.Key("trigger")
		trigger := ui.ButtonBase(c).Bind(&s.categoryTrigger).Role(ui.RoleDisclosure).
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
			trigger.Background(c.Theme().Text.Alpha(.06))
		} else if trigger.Hovered() {
			trigger.Background(c.Theme().Text.Alpha(.035))
		}
		trigger.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: 120 * time.Millisecond}})
		c.Key("list")
		clip := ui.Column(c).Bind(&s.categoryPanel).FillWidth().MinWidth(0).Shrink(0).ClipY().
			Disabled(!*expanded).DimDisabled(false).AccessHidden(!*expanded).
			Hidden(!*expanded && progress == 0)
		var inner ui.Element
		clip.Children(func() {
			inner = ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Padding(theme.SpaceInline, 0, 0)
			inner.Children(func() { contextWindowLegend(c, rows, items, o, s, filesOpen, hovered, focused) })
		})
		if progress < 1 {
			clip.Height(progress * inner.Bounds().H)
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
				TextColor(c.Theme().TextMuted).Rotate(90 * progress).AccessHidden(true)
		})
	})
}

func contextWindowCategoryCaption(c *ui.Context, v ContextSnapshot, rows []contextUsageRow, items []usageTrackItem, o ContextWindowOptions, s *contextWindowLocal) {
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
	ui.Text(c, label).MinWidth(0).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
	if contextWindowThreshold(o.Threshold) {
		ui.Text(c, i18n.Text(c, "windowThreshold", map[string]any{"percent": strings.TrimSuffix(fmt.Sprintf("%.1f", o.Threshold*100), ".0")})).
			Grow(1).MinWidth(0).TextAlign(ui.End).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
	}
}

func contextWindowLegend(c *ui.Context, rows []contextUsageRow, items []usageTrackItem, o ContextWindowOptions, s *contextWindowLocal, filesOpen *bool, hovered, focused *int) {
	var roots, backgrounds []ui.Element
	var indices []int
	inline := false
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
			fileRow := len(o.Usage.Files) > 0 && o.FilesCategoryID != "" && row.key.kind == 0 && row.key.ID == o.FilesCategoryID
			inline = inline || fileRow
			c.Key(row.key)
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
				var root ui.Element
				var disclosure ui.CollapsibleParts
				if fileRow {
					disclosure = ui.CollapsibleBase(c, filesOpen)
					root = disclosure.Trigger
				} else if index >= 0 {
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
					bg := ui.Box(c).Absolute().Left(0).Top(0).WidthPercent(100).HeightPercent(100).Radius(c.Theme().Radius).Background(c.Theme().SurfaceHover).AccessHidden(true)
					backgrounds = append(backgrounds, bg)
					if index < 0 {
						bg.Opacity(0)
					}
					ui.Row(c).FillWidth().MinWidth(0).MinHeight(27).Gap(theme.SpaceInline).AlignItems(ui.Center).ZIndex(1).Children(func() {
						ui.Box(c).Size(7, 7).Radius(2).Background(row.color).Shrink(0)
						ui.Row(c).Grow(1).MinWidth(0).Gap(2).AlignItems(ui.Center).Children(func() {
							ui.Text(c, row.label).MinWidth(0).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
							if fileRow {
								ui.Icon(c, icons.ChevronRight()).Size(12, 12).Shrink(0).TextColor(c.Theme().TextMuted).Rotate(90 * disclosure.Progress())
							}
						})
						contextUsageNumbers(c, row.value, row.percent)
					})
				})
				roots = append(roots, root)
				indices = append(indices, index)
				if fileRow {
					disclosure.Panel(func() { contextWindowFiles(c, o.Usage.Files) }).FillWidth().MinWidth(0)
				}
			})
		}
		if !inline && len(o.Usage.Files) > 0 {
			c.Key("separate-files")
			parts := ui.CollapsibleBase(c, filesOpen)
			contextUsageDisclosure(c, parts, i18n.Text(c, "usageLoadedFiles", nil)+fmt.Sprintf(" · %d", len(o.Usage.Files)), true)
			parts.Panel(func() { contextWindowFiles(c, o.Usage.Files) }).FillWidth().MinWidth(0)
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
		usageHighlight(e, active >= 0 && active != index)
		fade := float32(1)
		if active == index {
			fade = 0
		}
		backgrounds[i].AnimatePose(ui.Pose{Fade: fade}, ui.Animation{Duration: usageHoverDuration})
	}
}
func contextWindowFiles(c *ui.Context, files []ContextUsageFile) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(2).Padding(0, 0, theme.SpaceMicro, 13).Children(func() {
		for _, file := range files {
			c.Key(file.ID)
			ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Start).Children(func() {
				ui.Text(c, file.Name).Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Selectable()
				ui.Text(c, contextUsageAmount(file.Value)).Width(64).Shrink(0).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).TextAlign(ui.End).FontFeatures("tnum")
			})
		}
	})
}
