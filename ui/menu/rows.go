package menu

import (
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// For rebuilds a retained key if its value changes. Only identity and
// properties fixed at mount belong here. In particular, positions, labels
// and callbacks must follow the current data without replacing the row.
type rowSlot struct {
	key                    menucore.IdentityKey
	objectID               string
	section                int
	kind                   menucore.EntryKind
	action, hold, keepOpen bool
}

// String is only the compact display name in the automation tree.
func (sl rowSlot) String() string {
	prefix := "menu-item-"
	if sl.action {
		prefix = "menu-action-"
	}
	return keyutil.HashKey(prefix, sl.key.ID, strconv.Itoa(sl.key.Occurrence),
		sl.objectID, strconv.Itoa(sl.section), strconv.Itoa(int(sl.kind)),
		strconv.FormatBool(sl.hold), strconv.FormatBool(sl.keepOpen))
}

type menuRows[T any] struct {
	order []rowSlot
	data  map[rowSlot]T
}

func newMenuRows[T any](n int) menuRows[T] {
	return menuRows[T]{order: make([]rowSlot, 0, n), data: make(map[rowSlot]T, n)}
}

func (rows *menuRows[T]) add(sl rowSlot, value T) {
	rows.order = append(rows.order, sl)
	rows.data[sl] = value
}

// Compare only the order. Content bindings read the latest map independently.
func mountRows(order func() []rowSlot, build func(rowSlot)) {
	slots := ui.NewMemoFunc(order, slices.Equal[[]rowSlot])
	ui.For(slots, func(sl rowSlot) rowSlot { return sl }, build)
}

func (sl rowSlot) item(parts *ui.MenuParts, disabled *ui.Memo[bool]) (ui.Element, *ui.MenuParts) {
	var item ui.Element
	var sub *ui.MenuParts
	if sl.kind == menucore.KindSubmenu {
		sub = parts.Submenu()
		item = sub.Trigger
	} else {
		item = parts.Item()
	}
	if sl.keepOpen {
		item.KeepOpen()
	}
	return item.Disabled(disabled), sub
}

func mountSubmenu(sub *ui.MenuParts, parent ui.Element, disabled ui.Reader[bool], placement ui.Placement, build func(ui.Element)) {
	open := ui.NewSignal(false).OwnedWrite()
	ui.Watch(disabled.Get, func(dis, _ bool) {
		if dis && open.Peek() {
			sub.Close()
			if parent.Valid() {
				parent.Focus()
			}
		}
	})
	sub.Popup(func(panel ui.Element) {
		panel.FocusRing(false)
		open.Set(true)
		ui.OnCleanup(func() { open.Set(false) })
		build(panel)
	}, placement)
}

type menuItemData struct {
	entry          Entry
	path           menucore.EntryPath
	searchCategory string
}

type menuGroupData struct {
	header    groupHeaderSnap
	separator bool
	items     menuRows[menuItemData]
}

type menuLevelSnapshot struct {
	groups      menuRows[menuGroupData]
	noMatches   bool
	leadingSlot bool
	prefixWidth float32
}

func buildMenuLevel(gs []MenuGroup, source overlay.SubmenuSource[MenuGroup], scratch *menucore.SearchScratch, query string, prefixWidth float32) *menuLevelSnapshot {
	out := &menuLevelSnapshot{prefixWidth: prefixWidth}
	var filtered []menucore.FilteredGroup
	var levels []filteredSubmenuLevel
	count := len(gs)
	if query != "" {
		filtered, levels = filterMenuGroups(scratch, gs, source, query)
		count = len(filtered)
		out.noMatches = count == 0
	} else {
		scratch.Reset()
	}
	out.groups = newMenuRows[menuGroupData](count)
	var groups, items menucore.OccurrenceTracker
	for i := range count {
		var group *MenuGroup
		var key menucore.IdentityKey
		var matches []menucore.FilteredEntry
		var n int
		if query != "" {
			fg := filtered[i]
			group, key = &gs[fg.OrigGroup], fg.GroupKey
			matches = scratch.Items(fg)
			n = len(matches)
		} else {
			group = &gs[i]
			key = groups.Next(group.ID)
			n = len(group.Items)
		}
		if n == 0 {
			continue
		}
		g := menuGroupData{
			header:    groupHeaderSnap{label: group.Label, actionLabel: group.ActionLabel, hasAction: group.OnAction != nil},
			separator: len(out.groups.order) > 0,
			items:     newMenuRows[menuItemData](n),
		}
		items.Reset()
		for j := range n {
			var d menuItemData
			if query != "" {
				match := matches[j]
				d.entry = levels[match.LevelIdx].groups[match.GroupIdx].Items[match.ItemIdx]
				if match.Promoted {
					d.entry.Disabled = match.AncestorDisabled
				}
				d.path = menucore.CloneEntryPath(match.Path)
				d.searchCategory = match.Category
			} else {
				d.entry = group.Items[j]
			}
			out.leadingSlot = out.leadingSlot || menuEntryHasLeadingSlot(d.entry)
			e := &d.entry
			checked := !readers.IsNil(e.Checked)
			sl := rowSlot{
				key:      items.Next(e.ID),
				kind:     menucore.ClassifyEntry(len(e.Children) > 0, checked, !readers.IsNil(e.Selected)),
				keepOpen: menucore.EntryKeepOpen(e.KeepOpen, checked, toCoreControl(e.Control)),
			}
			// Search occurrences belong to the visible list. Dispatch still
			// follows the original occurrence and any promoted ancestors.
			if query == "" {
				d.path.Root = menucore.PathStep{Group: key, Entry: sl.key}
			}
			g.items.add(sl, d)
		}
		out.groups.add(rowSlot{key: key}, g)
	}
	return out
}
