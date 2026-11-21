package picker

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SearchOption is a local directory entry. ID must be nonempty and unique;
// labels may repeat. Contiguous Group values get a nonselectable heading.
type SearchOption struct{ ID, Label, Group string }

// SearchOptions describes availability independently from the current value.
// Loading and Error suppress candidates unless RetainOptions is explicit;
// neither changes the selection.
type SearchOptions struct {
	Appearance        *theme.Appearance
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

type searchEditorKey struct {
	owner uint64
	query *string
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
	owner := ui.Box(c).Absolute().Size(0, 0).PassThrough().AccessHidden(true)
	cb := ui.ComboboxBase(c.Key(searchEditorKey{owner.ID(), query}), query)
	in := input.StyleInput(c, cb.Input).Label(o.Label).Placeholder(copyOr(o.Placeholder, "搜索候选…")).AutoComplete(ui.AutoCompleteList).Disabled(o.Disabled).Busy(o.Loading)
	composition := ui.Local(in, "search-composition", func() comboComposition { return comboComposition{} })
	suppress := composition.prepare(cb)
	unavailable := selectUnavailable(c, in)
	if unavailable {
		cb.SetOpen(false)
	}
	t := c.Theme()
	if theme.ModeOf(t) == theme.AppearanceBlack {
		in.Background(t.Background).FocusRing(false)
		if !in.IsDisabled() {
			if in.Focused() {
				in.BorderColor(t.Text)
			} else if in.Hovered() {
				in.BorderColor(t.TextMuted)
			}
		}
	}
	width, height := c.Size()
	firstEnabled := ""
	cb.Popup(func(panel ui.Element) {
		surface.StyleFloating(c, panel, []*theme.Appearance{o.Appearance}).Width(min(480, max(0, width-40))).Padding(4).Radius(t.Radius).Border(1, t.Border)
		ui.Scroll(c).MaxHeight(min(280, max(0, height-24))).Children(func() {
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
				filtering := cb.Filtering() || composition.filterOnReopen
				needle := ""
				if filtering {
					needle = strings.ToLower(*query)
				}
				for _, option := range uniqueChoices(options, func(o SearchOption) string { return o.ID }) {
					if filtering && !strings.Contains(strings.ToLower(option.ID+" "+option.Label+" "+option.Group+" "+o.Detail[option.ID]), needle) {
						continue
					}
					if option.Group != group {
						group = option.Group
						if group != "" {
							ui.Text(c, group).Padding(6, 12).FontSize(theme.FontCaption).TextColor(t.TextMuted)
						}
					}
					c.Key(option.ID)
					if reason := o.BlockedReason[option.ID]; reason != "" {
						ui.Column(c).Padding(8, 12).Gap(theme.SpaceMicro).Children(func() {
							ui.Text(c, option.Label).TextColor(t.TextMuted)
							if detail := o.Detail[option.ID]; detail != "" {
								ui.Text(c, detail).FontSize(theme.FontCaption).TextColor(t.TextMuted)
							}
							ui.Text(c, reason).FontSize(theme.FontCaption).TextColor(t.TextMuted)
						})
						count++
						continue
					}
					if firstEnabled == "" {
						firstEnabled = option.ID
					}
					item := cb.Item(option.ID).Padding(8, 12).Radius(t.Radius).Label(option.Label)
					if item.Highlighted() {
						selectAccentHighlight(t, item)
					}
					item.Children(func() {
						ui.Column(c).MinWidth(0).Grow(1).Gap(theme.SpaceMicro).Children(func() {
							ui.Text(c, option.Label)
							if detail := o.Detail[option.ID]; detail != "" {
								ui.Text(c, detail).FontSize(theme.FontCaption)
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
	id, chosen := composition.chosen(cb, firstEnabled)
	if chosen {
		valid := false
		for _, option := range options {
			if option.ID == id {
				valid = true
				break
			}
		}
		chosen = valid && !suppress && !unavailable && (!o.Loading && o.Error == "" || o.RetainOptions) && o.BlockedReason[id] == ""
	}
	return in, id, chosen
}
