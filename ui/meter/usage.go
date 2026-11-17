package meter

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"strings"
)

// ContextUsageFile is caller-supplied metadata for one loaded file. Name is
// display text, not a path to read. IDs must be stable and unique in Files.
// Values share the snapshot's unit and window.
type ContextUsageFile struct {
	ID, Name string
	Value    ContextAmount
}

// ContextUsageOptions supplies optional budget and loaded-file presentation.
// Buffer reserves capacity; it is never added to observed Used. Nil omits it;
// a nonnil unknown amount remains unknown. FilesExpanded belongs to the original
// object/window. If nil, the keyed panel retains its own disclosure preference.
type ContextUsageOptions struct {
	Expanded      *bool
	Buffer        *ContextAmount
	Files         []ContextUsageFile
	FilesExpanded *bool
}

type contextUsageLocal struct {
	inspection usageInspection
	filesOpen  bool
}

type contextUsageRow struct {
	key     usageItemKey
	label   string
	value   ContextAmount
	color   ui.Color
	percent string
}

// ContextUsage preserves the simple panel entry. Use ContextUsagePanel to also
// supply reserved capacity and loaded-file metadata. A nil expanded keeps details
// visible; a nonnil pointer belongs to the original object/window.
func ContextUsage(c *ui.Context, v ContextSnapshot, expanded *bool) ui.Element {
	return ContextUsagePanel(c, v, ContextUsageOptions{Expanded: expanded})
}

// ContextUsagePanel builds a compact capacity panel with aligned category,
// amount and window-share columns, optional reserve and independent file
// disclosure. Its independently interactive summary strip stays visible while
// details fold. Data and updates belong to the caller. Inspection and disclosure
// perform no I/O, model request, compression or file read.
func ContextUsagePanel(c *ui.Context, v ContextSnapshot, o ContextUsageOptions) ui.Element {
	panel := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline)
	local := ui.Local(panel, "context-usage", func() contextUsageLocal { return contextUsageLocal{} })
	filesOpen := o.FilesExpanded
	if filesOpen == nil {
		filesOpen = &local.filesOpen
	}
	return panel.Children(func() {
		title := i18n.Text(c, "usageContext", nil)
		rows, items, note := contextUsageData(c, v, o)
		local.inspection.reconcile(items)
		hovered, focused := -1, -1
		var cells, roots, backgrounds []ui.Element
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
			contextUsageSummary(c, v, o.Expanded == nil || *o.Expanded)
			known := v.Used.Known && v.Window.Known && usageValid(v.Used.Amount, v.Window.Amount)
			if known {
				track, parts := usageTrack(c, items, math.Max(v.Window.Amount, v.Used.Amount), UsageMeterOptions{Used: v.Used.Amount, Limit: v.Window.Amount, Compact: true}, &local.inspection, &hovered, &focused, usageTrackGeometry{Height: theme.CapacityTrackCompactHeight, Gap: 1})
				track.Role(ui.RoleMeter).Range(0, math.Max(v.Window.Amount, v.Used.Amount), v.Used.Amount).
					Label(title + " · " + contextUsagePercent(v.Used, v.Window) + " · " + contextUsageAmount(v.Used) + " / " + contextUsageAmount(v.Window))
				cells = parts
			} else {
				capacityTrack(c, theme.CapacityTrackCompactHeight).Background(c.Theme().Border).Label(i18n.Text(c, "usageUnknown", nil))
			}
			if note != "" {
				tone := c.Theme().TextMuted
				if known && v.Used.Amount > v.Window.Amount {
					tone = c.Theme().Danger
				}
				ui.Text(c, note).FontSize(theme.FontCaption).TextColor(tone).Role(ui.RoleStatus)
			}
		}}, func() {
			clearInspection()
			roots, backgrounds, indices = contextUsageTable(c, rows, items, &local.inspection, &hovered, &focused)
			if len(o.Files) > 0 {
				c.Key("context-files")
				files := ui.CollapsibleBase(c, filesOpen)
				contextUsageDisclosure(c, files, i18n.Text(c, "usageLoadedFiles", nil)+fmt.Sprintf(" · %d", len(o.Files)), true)
				files.Panel(func() {
					ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Padding(0, 0, 0, theme.IconSmall+theme.SpaceInline).Children(func() {
						for _, file := range o.Files {
							c.Key(file.ID)
							ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Start).Children(func() {
								ui.Icon(c, icons.FileText()).Size(theme.IconSmall, theme.IconSmall).TextColor(c.Theme().TextMuted).Shrink(0)
								ui.Text(c, file.Name).Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Selectable()
								contextUsageNumbers(c, file.Value, contextUsagePercent(file.Value, v.Window))
							})
						}
					})
				}).Gap(theme.SpaceMicro).MinWidth(0)
			}
		})
		active := local.inspection.active(items, hovered, focused)
		for i, e := range cells {
			usageHighlight(e, active >= 0 && i != active)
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
		meta := nonemptyStrings(v.Scope, v.Basis, v.At, v.SourceLabel, v.Detail)
		if len(meta) > 0 {
			ui.Text(c, strings.Join(meta, " · ")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Selectable()
		}
	})
}

func contextUsageDisclosure(c *ui.Context, p ui.CollapsibleParts, label string, secondary bool) {
	t := p.Trigger.FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Padding(2, 0).Radius(c.Theme().Radius).Label(label).Cursor(ui.CursorPointer)
	if t.Hovered() {
		t.Background(c.Theme().SurfaceHover)
	}
	t.Children(func() {
		ui.Icon(c, icons.ChevronRight()).Size(theme.IconSmall, theme.IconSmall).Rotate(90 * p.Progress()).TextColor(c.Theme().TextMuted).Shrink(0)
		text := ui.Text(c, label).FontSize(theme.FontBody).FontWeight(500).MinWidth(0)
		if secondary {
			text.FontSize(theme.FontCaption).FontWeight(400).TextColor(c.Theme().TextMuted)
		}
	})
}

func contextUsageSummary(c *ui.Context, v ContextSnapshot, expanded bool) {
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
		percent := ContextPercent(c, v).Shrink(0)
		if !expanded {
			percent.FontSize(theme.FontSection).FontWeight(600)
		}
		ui.Text(c, i18n.Text(c, "usageUsed", nil)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
		ui.Text(c, contextUsageAmount(v.Used)+" / "+contextUsageAmount(v.Window)).Grow(1).MinWidth(0).FontSize(theme.FontCaption).FontFeatures("tnum").TextAlign(ui.End).TextColor(c.Theme().TextMuted)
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
	ui.Text(c, contextUsageAmount(value)).Width(64).MinWidth(0).Shrink(0).FontSize(theme.FontCaption).FontFeatures("tnum").TextAlign(ui.End).TextColor(c.Theme().TextMuted)
	ui.Text(c, percent).Width(50).MinWidth(0).Shrink(0).FontSize(theme.FontCaption).FontFeatures("tnum").TextAlign(ui.End)
}

func contextUsageTable(c *ui.Context, rows []contextUsageRow, items []usageTrackItem, s *usageInspection, hovered, focused *int) ([]ui.Element, []ui.Element, []int) {
	var roots, backgrounds []ui.Element
	var indices []int
	ui.Column(c).FillWidth().MinWidth(0).Gap(2).FocusGroup(ui.Vertical | ui.Horizontal).Children(func() {
		for _, row := range rows {
			index := -1
			for i, item := range items {
				if item.key == row.key {
					index = i
					break
				}
			}
			c.Key(row.key)
			var root ui.Element
			if index >= 0 {
				chosen := s.hasPinned && s.pinned == row.key
				root = ui.ToggleBase(c, &chosen).Padding(0).Radius(c.Theme().Radius).Label(row.label + ", " + contextUsageAmount(row.value) + ", " + row.percent).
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
				bg := ui.Box(c).Absolute().Left(0).Top(0).WidthPercent(100).HeightPercent(100).Radius(c.Theme().Radius).Background(c.Theme().SurfaceHover).AccessHidden(true)
				backgrounds = append(backgrounds, bg)
				if index < 0 {
					bg.Opacity(0)
				}
				ui.Row(c).FillWidth().MinWidth(0).MinHeight(22).Gap(theme.SpaceInline).AlignItems(ui.Center).ZIndex(1).Children(func() {
					mark := ui.Box(c).Size(7, 7).Radius(2).Shrink(0)
					if row.key.kind == 3 {
						surface := c.Theme().Surface.Mix(c.Theme().Background, .5)
						mark.Draw(func(p *ui.Painter, r ui.Rect) { usageReservePaint(p, r, row.color, surface, 2) })
					} else {
						mark.Background(row.color)
					}
					ui.Text(c, row.label).Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
					contextUsageNumbers(c, row.value, row.percent)
				})
			})
			roots = append(roots, root)
			indices = append(indices, index)
		}
	})
	return roots, backgrounds, indices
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
