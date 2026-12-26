package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func (state *State) reorderCardSections(index int, d *reorderListDemo) documentDetail {
	return documentDetail{Stages: []documentStage{{
		ID: "usage", Title: reorderListCopy(state.locale, fmt.Sprintf("Section%d", index)),
		Preview: func(float32) { renderReorderCards(index, d, false) },
		Settings: func() {
			ui.Row().Style(s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
				for _, a := range []struct {
					key string
					run func()
				}{{"Reverse", d.reverse}, {"Reset", func() { d.reset(index) }}} {
					button.Button(reorderListCopy(state.locale, a.key), button.Options{Style: button.Style{Size: button.Small}}).OnClick(a.run)
				}
			})
		},
	}}, Code: compiledExample(reorderListCodes[index])}
}

func renderReorderCards(index int, d *reorderListDemo, compact bool) {
	c := ui.Current()
	d.ensure(index)
	move := func(m reorderlist.Move) { d.Order.Set(new(reorderlist.MoveSlice(*d.Order.Peek(), m.From, m.To))) }
	if index == 5 {
		tiles := []reorderlist.GridItem{
			{ID: "aurora", Label: "Aurora", Detail: "$128.50", Icon: icons.Sparkles()},
			{ID: "atlas", Label: "Atlas", Detail: "$86.00", Icon: icons.Compass()},
			{ID: "orbit", Label: "Orbit", Detail: "$240.16", Icon: icons.Orbit()},
			{ID: "relay", Label: "Relay", Detail: "$42.75", Icon: icons.Zap()},
			{ID: "prism", Label: "Prism", Detail: "$15.20", Icon: icons.Layers()},
			{ID: "edge", Label: "Edge", Detail: "$103.40", Icon: icons.Cpu()},
		}
		selected := ui.NewSignal("")
		open := ui.NewSignal(false)
		items := func() []reorderlist.GridItem {
			order := *d.Order.Get()
			out := make([]reorderlist.GridItem, len(order))
			for j, i := range order {
				out[j] = tiles[i]
			}
			return out
		}
		height := float32(170)
		if compact {
			height = 166
		}
		reorderlist.Grid(items, reorderlist.GridOptions{SelectedID: selected, Label: func() string { return reorderListCopy(c.Locale(), "Section5") }, OnReorder: move,
			OnActivate: func(id string) { selected.Set(id); open.Set(true) },
		}).Style(s.Width(s.Fill), s.MaxWidth(596), s.Height(height))
		surface.Dialog(open, surface.DialogOptions{Title: selectedLabel(tiles, selected), Description: func() string { return reorderListCopy(c.Locale(), "Section5") }}, func() {
			for _, tile := range tiles {
				if tile.ID == selected.Peek() {
					ui.Text(tile.Detail).Style(theme.TextRoleStyle(theme.TextSubheading))
				}
			}
		}, nil, nil)
		return
	}
	rows := func() []reorderlist.Item {
		locale := c.Locale()
		var list []reorderlist.Item
		for _, slot := range *d.Order.Get() {
			slot := slot
			spec := reorderModelSpecs[slot]
			title := reorderListCopy(locale, spec.key+"Title")
			used := []int{42, 68, 29}[slot]
			list = append(list, reorderlist.Item{ID: spec.id, Revision: 1, Title: title, Icon: spec.icon(),
				Body: func() {
					meter.CapacityBar(used, 100, meter.CapacityBarOptions{Size: meter.CapacityBarCompact, Label: func() string { return reorderListCopy(c.Locale(), spec.key+"Title") }})
				},
				Actions: func() {
					toggle.Switch(d.Enabled[slot], toggle.SwitchOptions{Label: func() string {
						loc := c.Locale()
						return reorderListCopy(loc, "ToggleAction", map[string]any{"name": reorderListCopy(loc, spec.key+"Title")})
					}})
				},
			})
		}
		return list
	}
	reorderlist.List(&d.State, rows, reorderlist.Options{Label: func() string { return reorderListCopy(c.Locale(), "Section6") }, DragHandle: reorderlist.HandleHeader, OnReorder: move, HideNumbers: true}).Style(s.Width(s.Fill), s.MaxWidth(560))
}

func selectedLabel(tiles []reorderlist.GridItem, selected *ui.Signal[string]) prop.Text {
	return func() string {
		id := selected.Get()
		for _, tile := range tiles {
			if tile.ID == id {
				return tile.Label
			}
		}
		return ""
	}
}
