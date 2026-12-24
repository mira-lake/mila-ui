package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func renderCompactReorder(index int, d *reorderListDemo, preview bool) {
	c := ui.Current()
	d.ensure(index)
	lang := c.Locale()
	items := make(map[string]reorderlist.Item, 5)
	for slot := range 5 {
		title := reorderListCopy(lang, reorderCommandSpecs[slot].key+"Title")
		if slot == 0 {
			title = reorderListCopy(lang, "LongCommand")
		}
		items[reorderCommandSpecs[slot].id] = reorderlist.Item{ID: reorderCommandSpecs[slot].id, Revision: 1, Title: title, Disabled: reorderCommandSpecs[slot].locked, Actions: func() {
			toggle.Switch(d.Enabled[slot], toggle.SwitchOptions{Label: prop.Str(reorderListCopy(lang, "ToggleAction", map[string]any{"name": title}))})
		}}
	}
	frame := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	frame.Style(d.limitWidth(440))
	if index == 2 && !preview {
		// Center each surface in the space of five compact cards (including
		// gaps and tray edges) so changing surfaces keeps settings in place.
		frame.Style(s.MinHeight(266), s.Justify(s.Center))
	}
	if !preview {
		// Canceled and disallowed drops never reach the move callbacks.
		ui.Watch(d.State.Dragging, func(dragging, _ bool) {
			if dragging {
				d.LastReceipt.Set("")
			}
		})
	}
	frame.Children(func() {
		maxHeight := float32(420)
		if index == 3 {
			maxHeight = 444
		}
		key := func() uint64 {
			k := uint64(d.surface())<<2 | uint64(d.dragHandle())<<1
			if index == 3 && d.ShowGroupNumbers.Get() {
				k |= 1
			}
			return k
		}
		galleryWithReduced(d.ReduceMotion, func() {
			ui.DynamicOn(key, func(k uint64) {
				opts := reorderlist.Options{
					Surface:     reorderlist.Surface(k >> 2),
					DragHandle:  reorderlist.DragHandle((k >> 1) & 1),
					Compact:     true,
					HideNumbers: true,
					MaxHeight:   maxHeight,
					Label:       prop.Str(reorderListCopy(lang, "Section2")),
				}

				if index == 2 {
					opts.OnReorder = func(m reorderlist.Move) { d.applyMove(lang, m, preview) }
					reorderlist.List(&d.State, func() []reorderlist.Item {
						order := *d.Order.Get()
						out := make([]reorderlist.Item, len(order))
						for i, slot := range order {
							out[i] = items[reorderCommandSpecs[slot].id]
						}
						return out
					}, opts).Disabled(d.Disabled.Get)
					return
				}
				groups := func() []reorderlist.Group {
					out := d.groupItems(items)
					for i, key := range []string{"Favorites", "Available", "Later"} {
						out[i].Title = reorderListCopy(lang, key)
						out[i].Collapsed = d.Collapsed.Has(out[i].ID)
					}
					out[0].RejectIncoming = d.RejectIncoming.Get()
					out[2].EmptyMessage = reorderListCopy(lang, "LaterEmpty")
					return out
				}
				opts.Label = prop.Str(reorderListCopy(lang, "Section3"))
				reorderlist.Groups(&d.State, groups, reorderlist.GroupOptions{
					List:        opts,
					ShowNumbers: k&1 != 0,
					OnToggleCollapse: func(groupID string, collapsed bool) {
						d.Collapsed.Set(groupID, collapsed)
					},
					OnMove: func(m reorderlist.GroupMove) {
						if d.GuardTop.Get() {
							declined := reorderListCopy(lang, "GroupDeclined")
							d.LastReceipt.Set(declined)
							if !preview {
								c.Announce(declined)
							}
							return
						}
						d.Groups.Set(new(reorderlist.ApplyGroupMove(*d.Groups.Peek(), m)))
						d.LastReceipt.Set(reorderListCopy(lang, "GroupMoved"))
					},
				}).Disabled(d.Disabled.Get)
			})
		}, s.Width(s.Fill), s.MinWidth(0))
	})
}

// Keep each row's action closures across moves. Only the group membership
// changes when the host accepts an intent.
func (d *reorderListDemo) groupItems(items map[string]reorderlist.Item) []reorderlist.Group {
	src := *d.Groups.Get()
	var groups []reorderlist.Group
	if src != nil {
		groups = make([]reorderlist.Group, len(src))
		copy(groups, src)
	}
	for i, g := range groups {
		groupItems := make([]reorderlist.Item, len(g.Items))
		for j, it := range g.Items {
			groupItems[j] = items[it.ID]
		}
		groups[i].Items = groupItems
	}
	return groups
}
