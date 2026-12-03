package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func renderCompactReorder(c *ui.Context, index int, d *reorderListDemo, preview bool) {
	d.ensure(index)
	lang := c.Locale()
	items := make([]reorderlist.Item, 0, len(d.Order))
	for _, slot := range d.Order {
		title := reorderListCopy(lang, reorderCommandSpecs[slot].key+"Title")
		if slot == 0 {
			title = reorderListCopy(lang, "LongCommand")
		}
		items = append(items, reorderlist.Item{ID: reorderCommandSpecs[slot].id, Title: title, Disabled: reorderCommandSpecs[slot].locked, Actions: func(c *ui.Context) {
			toggle.Switch(c, &d.Enabled[slot], toggle.SwitchOptions{Label: reorderListCopy(lang, "ToggleAction", map[string]any{"name": title}), ReduceMotion: d.ReduceMotion})
		}})
	}
	frame := ui.Column(c).FillWidth().MinWidth(0)
	if !d.Wide {
		frame.MaxWidth(440)
		if d.Narrow {
			frame.MaxWidth(280)
		}
	}
	frame.Children(func() {
		maxHeight := float32(420)
		if index == 3 {
			maxHeight = 444
		}
		opts := reorderlist.Options{
			Surface:      d.surface(),
			DragHandle:   d.dragHandle(),
			Compact:      true,
			HideNumbers:  true,
			Disabled:     d.Disabled,
			ReduceMotion: d.ReduceMotion,
			MaxHeight:    maxHeight,
			Label:        reorderListCopy(lang, "Section2"),
		}
		c.Key(reorderListIDs[index])
		if index == 2 {
			opts.OnReorder = func(m reorderlist.Move) { d.Order = reorderlist.MoveSlice(d.Order, m.From, m.To) }
			reorderlist.List(c, &d.State, items, opts)
			return
		}
		if d.Groups == nil {
			d.Groups = []reorderlist.Group{{ID: "favorites", Items: items[:3]}, {ID: "available", Items: items[3:]}, {ID: "later"}}
		}
		for i, key := range []string{"Favorites", "Available", "Later"} {
			d.Groups[i].Title = reorderListCopy(lang, key)
			d.Groups[i].Collapsed = d.Collapsed[d.Groups[i].ID]
		}
		d.Groups[0].RejectIncoming = d.RejectIncoming
		d.Groups[2].EmptyMessage = reorderListCopy(lang, "LaterEmpty")
		// Rebuild text and callbacks from stable domain IDs without replacing membership.
		for gi := range d.Groups {
			for ii, it := range d.Groups[gi].Items {
				for _, fresh := range items {
					if fresh.ID == it.ID {
						d.Groups[gi].Items[ii] = fresh
						break
					}
				}
			}
		}
		opts.Label = reorderListCopy(lang, "Section3")
		reorderlist.Groups(c, &d.State, d.Groups, reorderlist.GroupOptions{
			List:        opts,
			ShowNumbers: d.ShowGroupNumbers,
			OnToggleCollapse: func(groupID string, collapsed bool) {
				if d.Collapsed == nil {
					d.Collapsed = map[string]bool{}
				}
				d.Collapsed[groupID] = collapsed
			},
			OnMove: func(m reorderlist.GroupMove) {
				if d.GuardTop {
					d.LastReceipt = reorderListCopy(lang, "GroupDeclined")
					return
				}
				d.Groups = reorderlist.ApplyGroupMove(d.Groups, m)
				d.LastReceipt = reorderListCopy(lang, "GroupMoved")
			},
		})
	})
}

func compactReorderSource(index int, d *reorderListDemo) string {
	width := 440
	if d.Narrow {
		width = 280
	}
	suffix := ""
	if !d.Wide {
		suffix = fmt.Sprintf(".MaxWidth(%d)", width)
	}
	if index == 2 {
		return fmt.Sprintf(`// Retain state and items in the host model.
c.Key("quick-access")
reorderlist.List(c, &state, items, reorderlist.Options{
    %s%sCompact: true, HideNumbers: true, MaxHeight: 420,
    Disabled: %t, ReduceMotion: %t,
    OnReorder: func(m reorderlist.Move) {
        items = reorderlist.MoveSlice(items, m.From, m.To)
    },
})%s`, d.surfaceCode(), d.handleCode(), d.Disabled, d.ReduceMotion, suffix)
	}
	policy := ""
	if d.GuardTop {
		policy = "return // Host policy keeps membership and order unchanged.\n        "
	}
	showNums := ""
	if d.ShowGroupNumbers {
		showNums = "\n    ShowNumbers: true,"
	}
	return fmt.Sprintf(`// Retain state and groups in the host model. Item IDs are globally unique.
groups[0].RejectIncoming = %t
c.Key("personal-commands")
reorderlist.Groups(c, &state, groups, reorderlist.GroupOptions{
    List: reorderlist.Options{
        %s%sCompact: true, MaxHeight: 444, Disabled: %t, ReduceMotion: %t,
    },%s
    OnMove: func(m reorderlist.GroupMove) {
        %sgroups = reorderlist.ApplyGroupMove(groups, m)
    },
})%s`, d.RejectIncoming, d.surfaceCode(), d.handleCode(), d.Disabled, d.ReduceMotion, showNums, policy, suffix)
}
