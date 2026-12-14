package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func renderVisibilityReorder(d *reorderListDemo, preview bool) {
	c := ui.Current()
	d.ensure(4)
	lang := c.Locale()
	tok := theme.TokensOf()
	items := make(map[string]reorderlist.Item, len(reorderModelSpecs))
	for _, spec := range reorderModelSpecs {
		items[spec.id] = d.visibilityItem(lang, spec.id)
	}
	groups := func() []reorderlist.Group {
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
				return reorderListCopy(lang, "VisibilitySummary", map[string]any{"total": len(g[0].Items) + len(g[1].Items), "hidden": len(g[1].Items)})
			}).Style(paintutil.CaptionSize(tok), s.TextColor(s.Palette.TextMuted))
			key := func() uint64 {
				return uint64(d.surface())<<1 | uint64(d.dragHandle())
			}
			galleryWithReduced(d.ReduceMotion, func() {
				ui.DynamicOn(key, func(k uint64) {
					opts := reorderlist.Options{
						Surface:      reorderlist.Surface(k >> 1),
						DragHandle:   reorderlist.DragHandle(k & 1),
						Label:        prop.Str(reorderListCopy(lang, "Section4")),
						EmptyMessage: prop.Str(reorderListCopy(lang, "Empty")),
						MaxHeight:    420,
					}

					reorderlist.Groups(&d.State, groups, reorderlist.GroupOptions{
						List: opts,
						OnMove: func(m reorderlist.GroupMove) {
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
	title := reorderListCopy(language, spec.key+"Title")
	item := reorderlist.Item{
		ID:       spec.id,
		Revision: 1,
		Title:    title,
		Detail:   spec.slug,
		Icon:     spec.icon(),
	}
	item.Trailing = func() {
		tag.Tag(reorderListCopy(language, "VisibilityMode"), tag.Options{
			Tone:    func() tag.Tone { return tag.TagNeutral },
			Variant: tag.Subtle,
		})
	}
	item.Actions = func() {
		label := reorderListCopy(language, "VisibilityShowAction", map[string]any{"name": title})
		toggle.Switch(d.Visible[slot], toggle.SwitchOptions{
			Label:            label,
			DisabledFunc:     d.Disabled.Get,
			ReduceMotionFunc: d.ReduceMotion.Get,
		}).Style(s.AlignSelf(s.Center)).OnChange(func() {
			d.toggleVisibility(language, slot)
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

func visibilityReorderSource(d *reorderListDemo, language string) string {
	suffix := ""
	if d.Disabled.Get() {
		suffix += ".Disabled(true)"
	}
	if !d.Wide.Get() {
		suffix += ".Style(style.MaxWidth(600))"
	}
	groupsCall := fmt.Sprintf(`    reorderlist.Groups(&m.List, m.Groups, reorderlist.GroupOptions{
        List: reorderlist.Options{
            %s%sLabel: prop.Str(%q), MaxHeight: 420,
        },
        OnMove: func(mv reorderlist.GroupMove) {
            m.Groups.Set(reorderlist.ApplyGroupMove(m.Groups.Peek(), mv))
            m.SyncVisible()
        },
    })%s`, d.surfaceCode(), d.handleCode(), reorderListCopy(language, "Section4"), suffix)
	if d.ReduceMotion.Get() {
		groupsCall = "    theme.WithReducedMotion(ui.NewSignal(true), func() {\n" + groupsCall + "\n    })"
	}
	return fmt.Sprintf(`type ModelPrefs struct {
    List reorderlist.State
    Groups *ui.Signal[[]reorderlist.Group]
    Visible map[string]*ui.Signal[bool]
}

func (m *ModelPrefs) SyncVisible() {
    for _, group := range m.Groups.Peek() {
        for _, item := range group.Items {
            m.Visible[item.ID].Set(group.ID == "visible")
        }
    }
}

// Supply two groups with IDs "visible" and "hidden" and unique item IDs.
func (m *ModelPrefs) View(initial []reorderlist.Group) {
    if m.Groups == nil {
        m.Visible = make(map[string]*ui.Signal[bool])
        groups := slices.Clone(initial)
        for gi, group := range groups {
            groups[gi].Items = slices.Clone(group.Items)
            for i, item := range group.Items {
                visible := ui.NewSignal(group.ID == "visible")
                m.Visible[item.ID] = visible
                groups[gi].Items[i].Trailing = func() {
                    tag.Tag(%q, tag.Options{Tone: func() tag.Tone { return tag.TagNeutral }, Variant: tag.Subtle})
                }
                groups[gi].Items[i].Actions = func() {
                    toggle.Switch(visible, toggle.SwitchOptions{Label: "Show " + item.Title, Disabled: %t, ReduceMotion: %t}).OnChange(func() {
                        target := "hidden"
                        if visible.Peek() { target = "visible" }
                        m.Groups.Set(reorderlist.MoveToGroup(m.Groups.Peek(), item.ID, target, -1))
                        m.SyncVisible()
                        m.List.Reveal(item.ID)
                    })
                }
            }
        }
        m.Groups = ui.NewSignalFunc(groups, nil)
    }
%s
}`, reorderListCopy(language, "VisibilityMode"), d.Disabled.Get(), d.ReduceMotion.Get(), groupsCall)
}
