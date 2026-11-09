package mila

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// SearchOption is a local directory entry. ID must be nonempty and unique;
// labels may repeat. Contiguous Group values get a nonselectable heading.
type SearchOption struct{ ID, Label, Group string }

// SearchOptions describes availability independently from the current value.
// Loading and Error suppress candidates unless RetainOptions is explicit;
// neither changes the selection.
type SearchOptions struct {
	Appearance        *Appearance
	Label             string
	Disabled, Loading bool
	Error             string
	// Empty copy fields retain the original Chinese defaults.
	Placeholder, LoadingText, ErrorPrefix, EmptyText string
	// RetainOptions allows a known catalog during background refresh. The
	// caller remains responsible for authoritative availability.
	RetainOptions bool
	// Detail and BlockedReason are keyed by original ID. Blocked rows are
	// readable but cannot be confirmed, including with the keyboard.
	Detail, BlockedReason map[string]string
}

// SearchSelect builds a native combobox editing query, returning an ID only on
// explicit confirmation. The caller owns the selected ID and its display label,
// even if absent from options. Escape/blur close candidates without committing;
// query remains available until the caller clears it. Native parts own candidate
// highlight, keyboard navigation and focus. Key the control before calling.
func SearchSelect(c *ui.Context, query *string, selectedID string, options []SearchOption, o SearchOptions) (ui.Element, string, bool) {
	copyOr := func(s, fallback string) string {
		if s != "" {
			return s
		}
		return fallback
	}
	cb := ui.ComboboxBase(c, query)
	in := StyleInput(c, cb.Input).Label(o.Label).Placeholder(copyOr(o.Placeholder, "搜索候选…")).AutoComplete(ui.AutoCompleteList).Disabled(o.Disabled).Busy(o.Loading)
	t := c.Theme()
	width, height := c.Size()
	cb.Popup(func(panel ui.Element) {
		styleOverlaySurface(panel, t.Background, []*Appearance{o.Appearance}).Width(min(480, width-40)).Padding(4).Radius(t.Radius).Border(1, t.Border)
		ui.Scroll(c).MaxHeight(min(280, height-24)).Children(func() {
			switch {
			case o.Loading && !o.RetainOptions:
				ui.Text(c, copyOr(o.LoadingText, "正在读取目录…")).Padding(8, 12).TextColor(t.TextMuted)
			case o.Error != "" && !o.RetainOptions:
				ui.Text(c, copyOr(o.ErrorPrefix, "目录读取失败：")+o.Error).Padding(8, 12).TextColor(t.Danger)
			default:
				if o.RetainOptions && o.Loading {
					ui.Text(c, copyOr(o.LoadingText, "正在读取目录…")).Padding(8, 12).TextColor(t.TextMuted)
				}
				if o.RetainOptions && o.Error != "" {
					ui.Text(c, copyOr(o.ErrorPrefix, "目录读取失败：")+o.Error).Padding(8, 12).TextColor(t.Danger)
				}
				count, group := 0, ""
				filtering := cb.Filtering()
				needle := ""
				if filtering {
					needle = strings.ToLower(*query)
				}
				for _, option := range options {
					if filtering && !strings.Contains(strings.ToLower(option.ID+" "+option.Label+" "+option.Group+" "+o.Detail[option.ID]), needle) {
						continue
					}
					if option.Group != group {
						group = option.Group
						if group != "" {
							ui.Text(c, group).Padding(6, 12).FontSize(FontCaption).TextColor(t.TextMuted)
						}
					}
					c.Key(option.ID)
					if reason := o.BlockedReason[option.ID]; reason != "" {
						ui.Column(c).Padding(8, 12).Gap(SpaceMicro).Children(func() {
							ui.Text(c, option.Label).TextColor(t.TextMuted)
							if detail := o.Detail[option.ID]; detail != "" {
								ui.Text(c, detail).FontSize(FontCaption).TextColor(t.TextMuted)
							}
							ui.Text(c, reason).FontSize(FontCaption).TextColor(t.TextMuted)
						})
						count++
						continue
					}
					item := cb.Item(option.ID).Padding(8, 12).Radius(t.Radius).Label(option.Label)
					if item.Highlighted() {
						item.Background(t.Accent).TextColor(t.AccentText)
					}
					item.Children(func() {
						ui.Column(c).MinWidth(0).Grow(1).Gap(SpaceMicro).Children(func() {
							ui.Text(c, option.Label)
							if detail := o.Detail[option.ID]; detail != "" {
								ui.Text(c, detail).FontSize(FontCaption)
							}
						})
						if option.ID == selectedID {
							ui.Text(c, "✓").Shrink(0)
						}
					})
					count++
				}
				if count == 0 {
					ui.Text(c, copyOr(o.EmptyText, "没有匹配项")).Padding(8, 12).TextColor(t.TextMuted)
				}
			}
		})
	})
	id, chosen := cb.Chosen()
	if chosen {
		valid := false
		for _, option := range options {
			if option.ID == id {
				valid = true
				break
			}
		}
		chosen = valid && !o.Disabled && (!o.Loading && o.Error == "" || o.RetainOptions) && o.BlockedReason[id] == ""
	}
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
func StyleMenuPanel(c *ui.Context, panel ui.Element, appearance ...*Appearance) ui.Element {
	w, _ := c.Size()
	return styleOverlaySurface(panel, c.Theme().Background, appearance).Width(min(280, (w-48)/2)).Padding(4).Radius(c.Theme().Radius+2).Border(1, c.Theme().Border)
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
