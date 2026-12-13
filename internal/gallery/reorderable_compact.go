package gallery

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
		items[reorderCommandSpecs[slot].id] = reorderlist.Item{ID: reorderCommandSpecs[slot].id, Title: title, Disabled: reorderCommandSpecs[slot].locked, Actions: func() {
			toggle.Switch(d.Enabled[slot], toggle.SwitchOptions{Label: reorderListCopy(lang, "ToggleAction", map[string]any{"name": title}), ReduceMotionFunc: d.ReduceMotion.Get})
		}}
	}
	frame := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	frame.Style(d.limitWidth(440))
	frame.Children(func() {
		maxHeight := float32(420)
		if index == 3 {
			maxHeight = 444
		}
		opts := reorderlist.Options{
			SurfaceFunc:      d.surface,
			DragHandleFunc:   d.dragHandle,
			Compact:          true,
			HideNumbers:      true,
			DisabledFunc:     d.Disabled.Get,
			ReduceMotionFunc: d.ReduceMotion.Get,
			MaxHeight:        maxHeight,
			Label:            reorderListCopy(lang, "Section2"),
		}

		if index == 2 {
			opts.OnReorder = func(m reorderlist.Move) { d.Order.Set(new(reorderlist.MoveSlice(*d.Order.Peek(), m.From, m.To))) }
			reorderlist.List(&d.State, func() []reorderlist.Item {
				order := *d.Order.Get()
				out := make([]reorderlist.Item, len(order))
				for i, slot := range order {
					out[i] = items[reorderCommandSpecs[slot].id]
				}
				return out
			}, opts)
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
		opts.Label = reorderListCopy(lang, "Section3")
		reorderlist.Groups(&d.State, groups, reorderlist.GroupOptions{
			List:            opts,
			ShowNumbersFunc: d.ShowGroupNumbers.Get,
			OnToggleCollapse: func(groupID string, collapsed bool) {
				d.Collapsed.Set(groupID, collapsed)
			},
			OnMove: func(m reorderlist.GroupMove) {
				if d.GuardTop.Get() {
					d.LastReceipt.Set(reorderListCopy(lang, "GroupDeclined"))
					return
				}
				d.Groups.Set(new(reorderlist.ApplyGroupMove(*d.Groups.Peek(), m)))
				d.LastReceipt.Set(reorderListCopy(lang, "GroupMoved"))
			},
		})
	})
}

// Keep each row's action closures across moves. Only the group membership
// changes when the host accepts an intent.
func (d *reorderListDemo) groupItems(items map[string]reorderlist.Item) []reorderlist.Group {
	groups := slices.Clone(*d.Groups.Get())
	for i, g := range groups {
		groupItems := make([]reorderlist.Item, len(g.Items))
		for j, it := range g.Items {
			groupItems[j] = items[it.ID]
		}
		groups[i].Items = groupItems
	}
	return groups
}

func compactReorderSource(index int, d *reorderListDemo) string {
	width := 440
	if d.Narrow.Get() {
		width = 280
	}
	suffix := ""
	if !d.Wide.Get() {
		suffix = fmt.Sprintf(".Style(style.MaxWidth(%d))", width)
	}
	if index == 2 {
		return fmt.Sprintf(`// Retain state and items in the host model.
items := ui.NewSignalFunc(initialItems, nil)
reorderlist.List(&state, items, reorderlist.Options{
    %s%sCompact: true, HideNumbers: true, MaxHeight: 420,
    Disabled: %t, ReduceMotion: %t,
    OnReorder: func(m reorderlist.Move) {
        items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
    },
})%s`, d.surfaceCode(), d.handleCode(), d.Disabled.Get(), d.ReduceMotion.Get(), suffix)
	}
	policy := "groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), m))"
	if d.GuardTop.Get() {
		policy = "return // Host policy keeps membership and order unchanged."
	}
	showNums := ""
	if d.ShowGroupNumbers.Get() {
		showNums = "\n    ShowNumbers: true,"
	}
	return fmt.Sprintf(`// Retain state and groups in the host model. Item IDs are globally unique.
snapshot := slices.Clone(initialGroups)
if len(snapshot) > 0 { snapshot[0].RejectIncoming = %t }
groups := ui.NewSignalFunc(snapshot, nil)
reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
    List: reorderlist.Options{
        %s%sCompact: true, MaxHeight: 444, Disabled: %t, ReduceMotion: %t,
    },%s
    OnToggleCollapse: func(id string, collapsed bool) {
        next := slices.Clone(groups.Peek())
        for i := range next {
            if next[i].ID == id { next[i].Collapsed = collapsed }
        }
        groups.Set(next)
    },
    OnMove: func(m reorderlist.GroupMove) {
        %s
    },
})%s`, d.RejectIncoming.Get(), d.surfaceCode(), d.handleCode(), d.Disabled.Get(), d.ReduceMotion.Get(), showNums, policy, suffix)
}
