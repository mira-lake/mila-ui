package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func renderVisibilityReorder(d *reorderListDemo, preview bool) {
	c := ui.Current()
	d.ensure(4)
	tok := theme.TokensOf()
	groups := func() []reorderlist.Group {
		lang := c.Locale()
		items := make(map[string]reorderlist.Item, len(reorderModelSpecs))
		for _, spec := range reorderModelSpecs {
			items[spec.id] = d.visibilityItem(lang, spec.id)
		}
		out := d.groupItems(items)
		out[0].Title = reorderListCopy(lang, "VisibilityVisibleGroup")
		out[0].EmptyMessage = reorderListCopy(lang, "VisibilityVisibleEmpty")
		out[1].Title = reorderListCopy(lang, "VisibilityHiddenGroup")
		out[1].EmptyMessage = reorderListCopy(lang, "VisibilityHiddenEmpty")
		return out
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center)).Children(func() {
		frame := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
		if !preview {
			frame.Style(d.limitWidth(600))
		}
		frame.Children(func() {
			ui.Text(func() string {
				g := *d.Groups.Get()
				return reorderListCopy(c.Locale(), "VisibilitySummary", map[string]any{"total": len(g[0].Items) + len(g[1].Items), "hidden": len(g[1].Items)})
			}).Style(paintutil.CaptionSize(tok), s.TextColor(s.Palette.TextMuted))
			key := func() uint64 {
				return uint64(d.surface())<<1 | uint64(d.dragHandle())
			}
			galleryWithReduced(d.ReduceMotion, func() {
				ui.DynamicOn(key, func(k uint64) {
					opts := reorderlist.Options{
						Surface:      reorderlist.Surface(k >> 1),
						DragHandle:   reorderlist.DragHandle(k & 1),
						Label:        func() string { return reorderListCopy(c.Locale(), "Section4") },
						EmptyMessage: func() string { return reorderListCopy(c.Locale(), "Empty") },
						MaxHeight:    420,
					}

					reorderlist.Groups(&d.State, groups, reorderlist.GroupOptions{
						List: opts,
						OnMove: func(m reorderlist.GroupMove) {
							lang := c.Locale()
							beforeGroup := d.visibilityGroupOf(m.ID)
							d.Groups.Set(new(reorderlist.ApplyGroupMove(*d.Groups.Peek(), m)))
							d.syncVisibility()
							afterGroup := d.visibilityGroupOf(m.ID)
							if slot := visibilityModelSlot(m.ID); slot >= 0 && beforeGroup != afterGroup {
								d.setVisibilityReceipt(lang, slot, afterGroup == "visible")
							} else {
								d.LastReceipt.Set(reorderListCopy(lang, "VisibilityMovedReceipt"))
							}
						},
					}).Disabled(d.Disabled.Get)
				})
			}, s.Width(s.Fill), s.MinWidth(0))
		})
	})
}

func (d *reorderListDemo) visibilityItem(language, id string) reorderlist.Item {
	slot := visibilityModelSlot(id)
	if slot < 0 {
		return reorderlist.Item{ID: id}
	}
	spec := reorderModelSpecs[slot]
	specKey := spec.key
	slug := spec.slug
	title := reorderListCopy(language, specKey+"Title")
	item := reorderlist.Item{
		ID:       spec.id,
		Revision: 1,
		Title:    title,
		Detail:   slug,
		Icon:     spec.icon(),
	}
	item.Body = func() {
		c := ui.Current()
		var badge func() string
		if slot == 0 || slot == 2 {
			badge = func() string { return reorderListCopy(c.Locale(), "VisibilityMode") }
		}
		d.renderTaggedRowBody(
			func() string { return reorderListCopy(c.Locale(), specKey+"Title") },
			func() string { return slug },
			badge,
			tag.Subtle,
			false,
		)
	}
	item.Actions = func() {
		c := ui.Current()
		toggle.Switch(d.Visible[slot], toggle.SwitchOptions{
			Label: func() string {
				loc := c.Locale()
				return reorderListCopy(loc, "VisibilityShowAction", map[string]any{"name": reorderListCopy(loc, specKey+"Title")})
			},
		}).Disabled(d.Disabled.Get).Style(s.AlignSelf(s.Center)).OnChange(func() {
			d.toggleVisibility(c.Locale(), slot)
		})
	}
	return item
}

func (d *reorderListDemo) toggleVisibility(language string, slot int) {
	if slot < 0 || slot >= len(d.Visible) {
		return
	}
	id := reorderModelSpecs[slot].id
	target := "visible"
	if d.visibilityGroupOf(id) == "visible" {
		target = "hidden"
	}
	if !d.moveVisibility(id, target) {
		d.syncVisibility()
		return
	}
	d.State.Reveal(id)
	d.setVisibilityReceipt(language, slot, target == "visible")
}

func (d *reorderListDemo) setVisibilityReceipt(language string, slot int, visible bool) {
	key := "VisibilityHiddenReceipt"
	if visible {
		key = "VisibilityShownReceipt"
	}
	d.LastReceipt.Set(reorderListCopy(language, key, map[string]any{
		"name": reorderListCopy(language, reorderModelSpecs[slot].key+"Title"),
	}))
}

func (d *reorderListDemo) moveVisibility(id, target string) bool {
	if target != "visible" && target != "hidden" {
		return false
	}
	if fromGroup := d.visibilityGroupOf(id); fromGroup == "" || fromGroup == target {
		return false
	}
	d.Groups.Set(new(reorderlist.MoveToGroup(*d.Groups.Peek(), id, target, -1)))
	d.syncVisibility()
	return d.visibilityGroupOf(id) == target
}

func (d *reorderListDemo) syncVisibility() {
	for i, spec := range reorderModelSpecs {
		d.Visible[i].Set(d.visibilityGroupOf(spec.id) == "visible")
	}
}

func (d *reorderListDemo) visibilityGroupOf(id string) string {
	for _, group := range *d.Groups.Peek() {
		for _, item := range group.Items {
			if item.ID == id {
				return group.ID
			}
		}
	}
	return ""
}

func (d *reorderListDemo) setAllVisible(visible bool) {
	var ids []string
	for _, group := range *d.Groups.Peek() {
		for _, item := range group.Items {
			ids = append(ids, item.ID)
		}
	}
	groups := []reorderlist.Group{{ID: "visible"}, {ID: "hidden"}}
	target := 1
	if visible {
		target = 0
	}
	for _, id := range ids {
		groups[target].Items = append(groups[target].Items, reorderlist.Item{ID: id})
	}
	d.Groups.Set(new(groups))
	d.syncVisibility()
}

func visibilityModelSlot(id string) int {
	for i := range reorderModelSpecs {
		if reorderModelSpecs[i].id == id {
			return i
		}
	}
	return -1
}
