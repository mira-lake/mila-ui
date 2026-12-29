package menu

import (
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// For rebuilds a retained key if its value changes. Only identity and
// properties fixed at mount belong here. Positions, callbacks and labels
// on named entries follow the current data without replacing the row.
type rowSlot struct {
	key                    menucore.IdentityKey
	objectID               string
	shortcut               uint64
	section                int
	kind                   menucore.EntryKind
	action, hold, keepOpen bool
}

// String keeps host IDs out of the automation tree.
func (sl rowSlot) String() string {
	prefix := "menu-item-"
	if sl.action {
		prefix = "menu-action-"
	}
	return keyutil.HashKey(prefix, sl.key.ID, strconv.Itoa(sl.key.Occurrence),
		sl.objectID, strconv.Itoa(sl.section), strconv.Itoa(int(sl.kind)),
		strconv.FormatBool(sl.hold), strconv.FormatBool(sl.keepOpen), strconv.FormatUint(sl.shortcut, 10))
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

type rowOrder struct {
	list  []rowSlot
	keys  []string
	slots map[string]rowSlot
}

// Keep the compact automation key while comparing full identities. A hash
// collision must never transfer a mounted action to another target.
func mountRows(guard *kbRevealGuard, order func() []rowSlot, build func(rowSlot) ui.Element) {
	var previous *rowOrder
	rows := readers.Memo(func() *rowOrder {
		list := order()
		if previous != nil && slices.Equal(list, previous.list) {
			return previous
		}
		next := &rowOrder{list: list, keys: make([]string, len(list)), slots: make(map[string]rowSlot, len(list))}
		for i, sl := range list {
			key := sl.String()
			for {
				_, used := next.slots[key]
				if !used && (previous == nil || previous.matches(key, sl)) {
					break
				}
				key += "-"
			}
			next.keys[i] = key
			next.slots[key] = sl
		}
		previous = next
		return next
	})
	c := ui.Current()
	items := make(map[string]ui.Element)
	readers.WatchSnapshot(rows.Get, func(next, old *rowOrder) {
		if old == nil || old == next {
			return
		}
		for i, key := range old.keys {
			if _, ok := next.slots[key]; ok || !items[key].Focused() {
				continue
			}
			away := guard.reveal.ScrolledAway(items[key])
			c.Post(func() {
				if !guard.panel.Valid() || (!guard.panel.Focused() && (c.FocusInOverlay() || c.Root().FocusWithin())) {
					return
				}
				if away {
					guard.panel.Focus()
					return
				}
				list := rows.Peek().keys
				for d := 0; d < len(list); d++ {
					at := min(i, len(list)-1)
					for _, idx := range []int{at + d, at - d} {
						if idx < 0 || idx >= len(list) {
							continue
						}
						el := items[list[idx]]
						if el.Valid() {
							el.Focus(ui.FocusOptions{FocusVisible: true})
							if el.Focused() {
								return
							}
						}
					}
				}
				guard.panel.Focus()
			})
			break
		}
		// Newly mounted items already invalidate the native order.
		if len(next.keys) > 1 {
			for _, key := range next.keys {
				if _, ok := old.slots[key]; !ok {
					return
				}
			}
			guard.order.Set(guard.order.Peek() + 1)
		}
	})
	ui.For(func() []string { return rows.Get().keys }, func(key string) string { return key }, func(key string) {
		sl := rows.Peek().slots[key]
		item := build(sl)
		if !item.Valid() {
			return
		}
		items[key] = item
		ui.OnCleanup(func() { delete(items, key) })
	})
}

func (r *rowOrder) matches(key string, slot rowSlot) bool {
	old, ok := r.slots[key]
	return !ok || old == slot
}

func shortcutKey(sc *MenuShortcut) uint64 {
	if sc == nil || sc.Key == 0 {
		return 0
	}
	return uint64(sc.Modifiers)<<32 | uint64(sc.Key)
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
	if sl.shortcut != 0 {
		item.KeyShortcuts(ui.Modifiers(sl.shortcut>>32), ui.Key(sl.shortcut))
	}
	if sl.keepOpen {
		item.KeepOpen()
	}
	return item.Disabled(disabled), sub
}

func restorePanelFocus(c *ui.Context, panel ui.Element) {
	if panel.Valid() && !c.FocusInOverlay() && !c.Root().FocusWithin() {
		panel.Focus()
	}
}

func mountSubmenu(sub *ui.MenuParts, parent ui.Element, restoreParent func(), disabled ui.Reader[bool], open *ui.Signal[bool], placement ui.Placement, build func(ui.Element, func())) {
	c := ui.Current()
	open = open.OwnedWrite()
	ui.Watch(disabled.Get, func(dis, _ bool) {
		if dis && open.Peek() {
			sub.Close()
			c.Post(restoreParent)
		}
	})
	sub.Trigger.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || !sub.Trigger.Shown().Empty() {
			return false
		}
		into := ui.KeyRight
		if mount.PeekDirection(c, parent) == ui.RightToLeft {
			into = ui.KeyLeft
		}
		if k.Key != into && k.Key != ui.KeyEnter && k.Key != ui.KeySpace {
			return false
		}
		sub.Trigger.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		return true
	})
	shown := sub.Trigger.InView(ui.InViewOptions{})
	sub.Popup(func(panel ui.Element) {
		ui.Watch(shown.Get, func(in, was bool) {
			if was && !in {
				if panel.FocusWithin() {
					parent.Focus(ui.FocusOptions{PreventScroll: true})
				}
				sub.Close()
			}
		})
		panel.FocusRing(false)
		open.Set(true)
		// Native hover opens a branch without entering it. When
		// keys move to a sibling, retire that branch as hover would.
		ui.Watch(sub.Trigger.Focused, func(focused, wasFocused bool) {
			if wasFocused && !focused && parent.FocusWithin() && !parent.Focused() {
				sub.Close()
			}
		})
		// A live update can retire several levels together. Try each
		// opener and its panel until a surviving ancestor takes focus.
		restore := func() {
			if !sub.Trigger.Shown().Empty() {
				restorePanelFocus(c, sub.Trigger)
			}
			restoreParent()
		}
		ui.OnCleanup(func() {
			open.Set(false)
			if panel.FocusWithin() {
				c.Post(restore)
			}
		})
		build(panel, func() {
			restorePanelFocus(c, panel)
			restore()
		})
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
			d.entry = normalizeEntry(d.entry)
			out.leadingSlot = out.leadingSlot || menuEntryHasLeadingSlot(d.entry)
			e := &d.entry
			checked := !readers.IsNil(e.Checked)
			sl := rowSlot{
				key:      items.Next(e.ID),
				shortcut: shortcutKey(e.Shortcut),
				kind:     menucore.ClassifyEntry(len(e.Children) > 0, checked, !readers.IsNil(e.Selected)),
				keepOpen: len(e.Children) == 0 && menucore.EntryKeepOpen(e.KeepOpen, checked, toCoreControl(e.Control)),
			}
			// Search occurrences belong to the visible list. Dispatch still
			// follows the original occurrence and any promoted ancestors.
			if query == "" {
				d.path.Root = menucore.PathStep{Group: key, Entry: sl.key}
			}
			// An anonymous parent at the same position can represent a
			// different branch. Retire its open descendants with the row.
			if e.ID == "" {
				sl.objectID = e.Label
			}
			g.items.add(sl, d)
		}
		out.groups.add(rowSlot{key: key}, g)
	}
	return out
}
