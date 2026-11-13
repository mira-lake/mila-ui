package meter

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
				if index >= 0 {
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
