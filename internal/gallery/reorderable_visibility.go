package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func renderVisibilityReorder(c *ui.Context, d *reorderListDemo, preview bool) {
	d.ensure(4)
	lang := c.Locale()
	for gi := range d.Groups {
		group := &d.Groups[gi]
		switch group.ID {
		case "visible":
			group.Title = reorderListCopy(lang, "VisibilityVisibleGroup")
		case "hidden":
			group.Title = reorderListCopy(lang, "VisibilityHiddenGroup")
		}
		for ii, item := range group.Items {
			group.Items[ii] = d.visibilityItem(lang, item.ID)
		}
	}
	total, hidden := 0, 0
	for _, group := range d.Groups {
		total += len(group.Items)
		if group.ID == "hidden" {
			hidden = len(group.Items)
		}
	}

	ui.Column(c).FillWidth().MinWidth(0).Children(func() {
		frame := ui.Column(c).FillWidth().MinWidth(0)
		if !d.Wide && !preview {
			frame.MaxWidth(600)
		}
		frame.Children(func() {
			ui.Text(c, reorderListCopy(lang, "VisibilitySummary", map[string]any{
				"total":  total,
				"hidden": hidden,
			})).
				FontSize(theme.FontCaption).
				TextColor(c.Theme().TextMuted)
			opts := reorderlist.Options{
				Label:        reorderListCopy(lang, "Section4"),
				EmptyMessage: reorderListCopy(lang, "Empty"),
				Disabled:     d.Disabled,
				ReduceMotion: d.ReduceMotion,
				MaxHeight:    420,
			}
			c.Key(reorderListIDs[4])
			reorderlist.Groups(c, &d.State, d.Groups, reorderlist.GroupOptions{
				List: opts,
				OnMove: func(m reorderlist.GroupMove) {
					beforeGroup := d.visibilityGroupOf(m.ID)
					d.Groups = reorderlist.ApplyGroupMove(d.Groups, m)
					d.syncVisibility()
					afterGroup := d.visibilityGroupOf(m.ID)
					if slot := visibilityModelSlot(m.ID); slot >= 0 && beforeGroup != afterGroup {
						d.setVisibilityReceipt(lang, slot, afterGroup == "visible")
					} else {
						d.LastReceipt = reorderListCopy(lang, "VisibilityMovedReceipt")
					}
				},
			})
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
		ID:     spec.id,
		Title:  title,
		Detail: spec.slug,
		Icon:   spec.icon(),
	}
	item.Trailing = func(c *ui.Context) {
		tag.Tag(c, reorderListCopy(language, "VisibilityMode"), tag.TagOptions{
			Tone:    tag.TagNeutral,
			Variant: tag.TagSubtle,
		})
	}
	item.Actions = func(c *ui.Context) {
		c.Key("visible")
		label := reorderListCopy(language, "VisibilityShowAction", map[string]any{"name": title})
		if d.Visible[slot] {
			label = reorderListCopy(language, "VisibilityHideAction", map[string]any{"name": title})
		}
		toggle.Switch(c, &d.Visible[slot], toggle.SwitchOptions{
			Label:        label,
			Disabled:     d.Disabled,
			ReduceMotion: d.ReduceMotion,
		}).AlignSelf(ui.Center).OnChange(func() {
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
	d.LastReceipt = reorderListCopy(language, key, map[string]any{
		"name": reorderListCopy(language, reorderModelSpecs[slot].key+"Title"),
	})
}

func (d *reorderListDemo) moveVisibility(id, target string) bool {
	if target != "visible" && target != "hidden" {
		return false
	}
	fromGroup, fromIndex, toIndex := "", -1, 0
	for _, group := range d.Groups {
		if group.ID == target {
			toIndex = len(group.Items)
		}
		for i, item := range group.Items {
			if item.ID == id {
				fromGroup, fromIndex = group.ID, i
			}
		}
	}
	if fromGroup == "" || fromGroup == target {
		return false
	}
	d.Groups = reorderlist.ApplyGroupMove(d.Groups, reorderlist.GroupMove{
		ID:        id,
		FromGroup: fromGroup,
		ToGroup:   target,
		From:      fromIndex,
		To:        toIndex,
	})
	d.syncVisibility()
	return d.visibilityGroupOf(id) == target
}

func (d *reorderListDemo) syncVisibility() {
	for i := range d.Visible {
		d.Visible[i] = false
	}
	for _, group := range d.Groups {
		if group.ID != "visible" {
			continue
		}
		for _, item := range group.Items {
			if slot := visibilityModelSlot(item.ID); slot >= 0 {
				d.Visible[slot] = true
			}
		}
	}
}

func (d *reorderListDemo) visibilityGroupOf(id string) string {
	for _, group := range d.Groups {
		for _, item := range group.Items {
			if item.ID == id {
				return group.ID
			}
		}
	}
	return ""
}

func (d *reorderListDemo) firstVisibilityID() string {
	for _, group := range d.Groups {
		if len(group.Items) > 0 {
			return group.Items[0].ID
		}
	}
	return ""
}

func (d *reorderListDemo) setAllVisible(visible bool) {
	var ids []string
	for _, group := range d.Groups {
		for _, item := range group.Items {
			ids = append(ids, item.ID)
		}
	}
	d.Groups = []reorderlist.Group{{ID: "visible"}, {ID: "hidden"}}
	target := 1
	if visible {
		target = 0
	}
	for _, id := range ids {
		d.Groups[target].Items = append(d.Groups[target].Items, reorderlist.Item{ID: id})
	}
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
	var b strings.Builder
	b.WriteString("// Imports: MyGo ui; Mila ui/reorderlist, ui/tag, ui/toggle.\n")
	b.WriteString("type ModelPrefs struct {\n    List   reorderlist.State\n    Groups []reorderlist.Group\n}\n\n")
	b.WriteString("func (m *ModelPrefs) MoveToGroup(id string, visible bool) {\n")
	b.WriteString("    target := \"hidden\"\n    if visible {\n        target = \"visible\"\n    }\n")
	b.WriteString("    fromGroup, from, to := \"\", 0, 0\n")
	b.WriteString("    for _, group := range m.Groups {\n")
	b.WriteString("        if group.ID == target {\n            to = len(group.Items)\n        }\n")
	b.WriteString("        for i, item := range group.Items {\n            if item.ID == id {\n                fromGroup, from = group.ID, i\n            }\n        }\n    }\n")
	b.WriteString("    if fromGroup == \"\" || fromGroup == target {\n        return\n    }\n")
	b.WriteString("    m.Groups = reorderlist.ApplyGroupMove(m.Groups, reorderlist.GroupMove{\n")
	b.WriteString("        ID: id, FromGroup: fromGroup, ToGroup: target, From: from, To: to,\n    })\n")
	b.WriteString("    m.SyncVisible()\n}\n\n")
	b.WriteString("func (m *ModelPrefs) SyncVisible() {\n")
	b.WriteString("    for _, group := range m.Groups {\n")
	b.WriteString("        for _, item := range group.Items {\n")
	b.WriteString("            m.Model(item.ID).Visible = group.ID == \"visible\"\n")
	b.WriteString("        }\n    }\n}\n\n")
	b.WriteString("func (m *ModelPrefs) View(c *ui.Context) {\n")
	b.WriteString("    for gi := range m.Groups {\n")
	b.WriteString("        for ii := range m.Groups[gi].Items {\n")
	b.WriteString("            item := &m.Groups[gi].Items[ii]\n")
	b.WriteString("            model := m.Model(item.ID)\n")
	b.WriteString("            item.Trailing = func(c *ui.Context) {\n")
	b.WriteString("                tag.Tag(c, model.Mode, tag.TagOptions{Tone: tag.TagNeutral, Variant: tag.TagSubtle})\n")
	b.WriteString("            }\n")
	b.WriteString("            item.Actions = func(c *ui.Context) {\n")
	b.WriteString("                c.Key(\"visible\")\n")
	b.WriteString("                label := \"Show \" + model.Name + \" in picker\"\n")
	b.WriteString("                if model.Visible {\n                    label = \"Hide \" + model.Name + \" from picker\"\n                }\n")
	b.WriteString("                toggle.Switch(c, &model.Visible, toggle.SwitchOptions{Label: label}).OnChange(func() {\n")
	b.WriteString("                    m.MoveToGroup(model.ID, model.Visible)\n                })\n")
	b.WriteString("            }\n        }\n    }\n")
	b.WriteString("    c.Key(\"model-visibility\")\n")
	fmt.Fprintf(&b, "    reorderlist.Groups(c, &m.List, m.Groups, reorderlist.GroupOptions{\n        List: reorderlist.Options{\n            Label: %q, MaxHeight: 420, Disabled: %t, ReduceMotion: %t,\n        },\n", reorderListCopy(language, "Section4"), d.Disabled, d.ReduceMotion)
	b.WriteString("        OnMove: func(mv reorderlist.GroupMove) {\n")
	b.WriteString("            m.Groups = reorderlist.ApplyGroupMove(m.Groups, mv)\n")
	b.WriteString("            m.SyncVisible()\n")
	b.WriteString("        },\n    })")
	if !d.Wide {
		b.WriteString(".MaxWidth(600)")
	}
	b.WriteString("\n}\n")
	fmt.Fprintf(&b, "// The gallery keeps %d models; labels and modes are caller-owned.\n", len(reorderModelSpecs))
	return b.String()
}
