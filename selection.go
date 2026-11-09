package mila

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// SearchOption is a local directory entry. ID must be nonempty and unique;
// labels may repeat. Contiguous Group values get a nonselectable heading.
type SearchOption struct{ ID, Label, Group string }

// SearchOptions describes availability independently from the current value.
// Loading and Error suppress stale candidates but never change the selection.
type SearchOptions struct {
	Label             string
	Disabled, Loading bool
	Error             string
}

// SearchSelect builds a native combobox editing query, returning an ID only on
// explicit confirmation. The caller owns the selected ID and its display label,
// even if absent from options. Escape/blur close candidates without committing;
// query remains available until the caller clears it. Native parts own candidate
// highlight, keyboard navigation and focus. Key the control before calling.
func SearchSelect(c *ui.Context, query *string, selectedID string, options []SearchOption, o SearchOptions) (ui.Element, string, bool) {
	cb := ui.ComboboxBase(c, query)
	in := StyleInput(c, cb.Input).Label(o.Label).Placeholder("搜索候选…").AutoComplete(ui.AutoCompleteList).Disabled(o.Disabled).Busy(o.Loading)
	t := c.Theme()
	width, height := c.Size()
	cb.Popup(func(panel ui.Element) {
		panel.Width(min(480, width-40)).Padding(4).Radius(t.Radius).Background(t.Background).Border(1, t.Border)
		ui.Scroll(c).MaxHeight(min(280, height-24)).Children(func() {
			switch {
			case o.Loading:
				ui.Text(c, "正在读取目录…").Padding(8, 12).TextColor(t.TextMuted)
			case o.Error != "":
				ui.Text(c, "目录读取失败："+o.Error).Padding(8, 12).TextColor(t.Danger)
			default:
				count, group := 0, ""
				for _, option := range options {
					if cb.Filtering() && !strings.Contains(strings.ToLower(option.Label+" "+option.Group), strings.ToLower(*query)) {
						continue
					}
					if option.Group != group {
						group = option.Group
						if group != "" {
							ui.Text(c, group).Padding(6, 12).FontSize(FontCaption).TextColor(t.TextMuted)
						}
					}
					c.Key(option.ID)
					item := cb.Item(option.ID).Padding(8, 12).Radius(t.Radius).Label(option.Label)
					if item.Highlighted() {
						item.Background(t.Accent).TextColor(t.AccentText)
					}
					item.Children(func() {
						ui.Text(c, option.Label).MinWidth(0).Grow(1)
						if option.ID == selectedID {
							ui.Text(c, "✓").Shrink(0)
						}
					})
					count++
				}
				if count == 0 {
					ui.Text(c, "没有匹配项").Padding(8, 12).TextColor(t.TextMuted)
				}
			}
		})
	})
	id, chosen := cb.Chosen()
	return in, id, chosen
}

// StyleChoice styles one native SegmentedBase segment or TabsBase tab.
// It preserves the primitive's distinct radio/tab semantics and keyboard model.
// Wrap the native track/list for narrow containers; labels can wrap within items.
func StyleChoice(c *ui.Context, item ui.Element, selected bool) ui.Element {
	t := c.Theme()
	item.MinHeight(Medium.Height()).Padding(8, 12).Radius(t.Radius).MinWidth(0).MaxWidthPercent(100)
	if selected {
		item.Background(t.Accent.Alpha(.14)).TextColor(t.Text).FontWeight(600).Border(1, t.Accent)
	} else {
		item.Background(ui.Transparent).TextColor(t.TextMuted).Border(1, ui.Transparent)
	}
	return item
}

// StyleMenuPanel styles a native MenuBase or ContextMenuBase panel. In narrow
// windows each level uses at most half the available width, leaving room for a
// submenu on either side. MyGo owns positioning, scrolling, keys and focus.
func StyleMenuPanel(c *ui.Context, panel ui.Element) ui.Element {
	w, _ := c.Size()
	return panel.Width(min(280, (w-48)/2)).Padding(4).Radius(c.Theme().Radius+2).Background(c.Theme().Background).Border(1, c.Theme().Border)
}

// StyleMenuItem styles an item created by native menu parts. Label supplies its
// accessible name and typeahead text even when visible content is truncated.
func StyleMenuItem(c *ui.Context, item ui.Element) ui.Element {
	t := c.Theme()
	item.Padding(8, 10).Radius(t.Radius).MinWidth(0)
	if item.Highlighted() {
		item.Background(t.Accent).TextColor(t.AccentText)
	}
	return item
}
