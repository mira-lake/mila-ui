package toolbar

import (
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func buildInlinePopup(c *ui.Context, parts ui.MenuParts, item Item, o Options, available func() bool) {
	actions := inlineMenuActions{dispatch: o.OnAction}
	groups, children := actions.level(item.Children)
	if children != nil {
		slot := overlay.SubmenuSourceFor[menu.MenuGroup](parts.Trigger)
		previous := *slot
		*slot = children
		defer func() { *slot = previous }()
	}
	width := o.MenuWidth
	if width <= 0 {
		width, _ = childMenuDimensions(c, item.Children, o, theme.TokensOf(c).Typography.Body)
	}
	menu.BuildPopup(c, parts, groups, menu.Options{
		Label: item.Label, Width: width, MaxHeight: o.MenuMaxHeight,
		OnAction: func(id string) {
			if !available() {
				return
			}
			if binding, ok := actions.checks[id]; ok {
				*binding.checked = !*binding.checked
				id = binding.id
			} else if strings.HasPrefix(id, "\x00\x00") {
				id = id[1:]
			}
			if actions.dispatch != nil {
				actions.dispatch(id)
			}
		},
	}, true)
}

type inlineMenuActions struct {
	dispatch    func(string)
	checks      map[string]inlineCheckBinding
	occurrences map[string]int
}

type inlineCheckBinding struct {
	id      string
	checked *bool
}

// A check row has a private action ID so a same-named command or another
// binding cannot commit its value. Preserve literal IDs in that namespace.
func (a *inlineMenuActions) project(entry menu.Entry) (menu.Entry, bool) {
	if len(entry.Children) == 0 && entry.Checked != nil {
		if a.checks == nil {
			a.checks = make(map[string]inlineCheckBinding)
			a.occurrences = make(map[string]int)
		}
		id := entry.ID
		entry.ID = "\x00" + strconv.Itoa(a.occurrences[id]) + ":" + id
		a.occurrences[id]++
		a.checks[entry.ID] = inlineCheckBinding{id: id, checked: entry.Checked}
		value := *entry.Checked
		entry.Checked = &value
		return entry, true
	}
	changed := false
	if strings.HasPrefix(entry.ID, "\x00") {
		entry.ID = "\x00" + entry.ID
		changed = true
	}
	if len(entry.Children) == 0 && !entry.Disabled && a.dispatch == nil {
		entry.Disabled = true
		changed = true
	}
	return entry, changed
}

// The native menu flips Checked before OnAction. Let it flip a display copy
// so the anchor guard can reject both the write and the host callback.
// Project only opened levels and share groups that need no binding changes.
func (a *inlineMenuActions) level(groups []menu.MenuGroup) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup]) {
	var projected []menu.MenuGroup
	var nested bool
	for gi, group := range groups {
		var items []menu.Entry
		for i, entry := range group.Items {
			nested = nested || len(entry.Children) != 0
			replacement, changed := a.project(entry)
			if !changed {
				continue
			}
			if items == nil {
				items = slices.Clone(group.Items)
			}
			items[i] = replacement
		}
		if items != nil {
			if projected == nil {
				projected = slices.Clone(groups)
			}
			projected[gi].Items = items
		}
	}
	if projected == nil {
		projected = groups
	}
	if !nested {
		return projected, nil
	}
	return projected, func(group, row int) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup]) {
		return a.level(groups[group].Items[row].Children)
	}
}
