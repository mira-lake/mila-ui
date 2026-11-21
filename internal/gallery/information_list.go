package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var listIDs = []string{"information-list", "information-list-actions", "information-list-window", "information-timeline"}

var listContexts = [...]string{"docs/design", "guides/i18n", "services/import", "reviews/layout", "assets/export", "tests/layout", "assets/icons", "releases/notes"}

var listRevisions = [...]string{"v2.4", "v1.8", "v3.1", "v1.5", "v2.0", "v1.2", "v0.9", "v2.6"}

func listItemIcon(n int) (*ui.SVG, string) {
	switch n {
	case 1:
		return icons.Globe(), "icons.Globe()"
	case 2:
		return icons.Database(), "icons.Database()"
	case 3:
		return icons.GitCompare(), "icons.GitCompare()"
	case 4:
		return icons.Package(), "icons.Package()"
	case 5:
		return icons.Layers(), "icons.Layers()"
	case 6:
		return icons.Images(), "icons.Images()"
	case 7:
		return icons.BookOpen(), "icons.BookOpen()"
	default:
		return icons.FileText(), "icons.FileText()"
	}
}

func listIndex(id string) int              { return slices.Index(listIDs, id) }
func listCopy(language, key string) string { return galleryText(language, "list"+key) }

type listDemo struct {
	State                             list.State
	Order                             []int
	Selected, Activated, Pinned       string
	Expanded, Disabled, Wide, Renamed bool
}
type listFamily struct{ Forms, Modules, Previews [4]listDemo }

func (d *listDemo) ensure() {
	if d.Order == nil {
		d.Order = []int{0, 1, 2, 3, 4, 5, 6, 7}
	}
}

func (d *listDemo) items(index int, language string, compact bool) []list.Item {
	d.ensure()
	order := d.Order
	if index != 2 {
		order = order[:min(len(order), 4)]
	}
	if compact {
		order = order[:min(len(order), 3)]
	}
	items := make([]list.Item, 0, len(order))
	for _, n := range order {
		id := fmt.Sprintf("item-%d", n)
		title := listCopy(language, fmt.Sprintf("Name%d", n))
		if n == 0 && d.Renamed {
			title = listCopy(language, "Renamed")
		}
		glyph, _ := listItemIcon(n)
		item := list.Item{ID: id, Title: title, Context: listContexts[n], Icon: glyph, Time: fmt.Sprintf("%dm", (n+1)*3), Disabled: n == 6}
		if index == 0 {
			item.Time = ""
		}
		if index == 1 || index == 3 {
			item.Actions = func(c *ui.Context) {
				label := listCopy(language, "Action")
				if d.Pinned == id {
					label = listCopy(language, "Unpin")
				}
				action := button.IconButton(c, label+" · "+title, icons.Pin(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small})
				palette := theme.PaletteFor(c.Theme())
				ink := palette.Muted.Alpha(.55)
				if d.Pinned == id {
					ink = palette.Brand
				} else if action.Hovered() || action.FocusVisible() {
					ink = c.Theme().Text
				}
				togglePin := func() {
					if d.Pinned == id {
						d.Pinned = ""
					} else {
						d.Pinned = id
					}
				}
				action.TextColor(ink).OnClick(togglePin).OnShortcut(0, ui.KeyEnter, togglePin)
			}
		}
		if index == 1 {
			revision := listRevisions[n]
			item.Trailing = func(c *ui.Context) {
				ui.Text(c, revision).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(c.Theme().TextMuted)
			}
		}
		items = append(items, item)
	}
	return items
}

func renderInformationList(c *ui.Context, index int, d *listDemo, compact bool) {
	language := c.Locale()
	items := d.items(index, language, compact)
	ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Children(func() {
		frame := ui.Column(c).FillWidth().MinWidth(0)
		if !d.Wide && !compact {
			frame.MaxWidth(380)
		}
		frame.Children(func() {
			o := list.Options{Label: listCopy(language, fmt.Sprintf("Title%d", index)), SelectedID: d.Selected, Disabled: d.Disabled, Bordered: index < 3, Timeline: index == 3,
				EmptyMessage: listCopy(language, "Empty"), OnSelect: func(id string) { d.Selected = id }, OnActivate: func(id string) { d.Activated = id },
				Expanded: d.Expanded, OnExpandedChange: func(open bool) { d.Expanded = open }}
			if index == 2 {
				o.Limit = 5
			}
			list.List(c, &d.State, items, o)
		})
	})
}

func (d *listDemo) feedback(language, id string) string {
	if id == "" {
		return listCopy(language, "None")
	}
	for n := range 8 {
		if id == fmt.Sprintf("item-%d", n) {
			if n == 0 && d.Renamed {
				return listCopy(language, "Renamed")
			}
			return listCopy(language, fmt.Sprintf("Name%d", n))
		}
	}
	return id
}

func (s *State) listSections(index int) []documentSection {
	d := &s.Lists.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Lists.Modules[index]
	}
	d.ensure()
	return []documentSection{{ID: "usage", Title: listCopy(s.locale, fmt.Sprintf("Title%d", index)), Body: func(c *ui.Context, width float32) {
		example := documentExampleOptions{ID: listIDs[index], Label: listCopy(c.Locale(), fmt.Sprintf("Title%d", index)), Code: listSource(index, c.Locale(), d), Preview: func() { renderInformationList(c, index, d, false) }, Settings: func() {
			ui.Column(c).Gap(8).Children(func() {
				ui.Row(c).Wrap().Gap(12).Children(func() {
					checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: listCopy(c.Locale(), "Disabled")})
					checkbox.Checkbox(c, &d.Wide, checkbox.CheckboxOptions{Label: listCopy(c.Locale(), "Wide")})
				})
				button.ActionGroup(c).Children(func() {
					for _, key := range []string{"Reverse", "Rename", "Remove", "Clear", "Reset"} {
						c.Key(key)
						button.Button(c, listCopy(c.Locale(), key), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
							switch key {
							case "Reverse":
								slices.Reverse(d.Order)
							case "Rename":
								d.Renamed = !d.Renamed
							case "Remove":
								d.Order = slices.DeleteFunc(d.Order, func(n int) bool { return d.Selected == fmt.Sprintf("item-%d", n) })
							case "Clear":
								d.Order = []int{}
							case "Reset":
								d.Order = nil
								d.Selected = ""
								d.ensure()
							}
						})
					}
					if index == 2 {
						button.Button(c, listCopy(c.Locale(), "Locate"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).OnClick(func() {
							if len(d.Order) > 0 {
								d.Expanded = true
								d.State.Reveal(fmt.Sprintf("item-%d", d.Order[len(d.Order)-1]))
							}
						})
					}
				})
			})
		}}
		if d.Selected != "" || d.Activated != "" || d.Pinned != "" {
			example.Feedback = func() {
				for _, v := range []struct{ key, id string }{{"Selected", d.Selected}, {"Activated", d.Activated}, {"Pinned", d.Pinned}} {
					if v.id != "" {
						ui.Text(c, listCopy(c.Locale(), v.key)+": "+d.feedback(c.Locale(), v.id)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
					}
				}
			}
		}
		s.documentExample(c, example)
	}}, {ID: "contract", Title: listCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, listCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
	}}}
}

func listCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 500 + index, ID: listIDs[index], Name: listCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: listCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: listCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "信息列表", Category: "数据展示", Doc: "docs/components/list.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.listSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.listSections(index) }}
}

func listSource(index int, language string, d *listDemo) string {
	var b strings.Builder
	b.WriteString("// Retain one Example per instance/window.\n// Imports: MyGo ui; Mila ui/list, ui/icons, ui/button.\ntype Example struct {\n    List list.State\n    Selected, Activated, Pinned string\n    Expanded bool\n}\nfunc (m *Example) View(c *ui.Context) {\n    items := []list.Item{\n")
	items := d.items(index, language, false)
	order := d.Order
	if index != 2 {
		order = order[:min(len(order), 4)]
	}
	for i, item := range items {
		_, iconExpr := listItemIcon(order[i])
		fmt.Fprintf(&b, "        {ID: %q, Title: %q, Context: %q, Time: %q, Icon: %s, Disabled: %t},\n", item.ID, item.Title, item.Context, item.Time, iconExpr, item.Disabled)
	}
	b.WriteString("    }\n")
	if index == 1 || index == 3 {
		fmt.Fprintf(&b, "    // Also import ui/theme.\n    for i := range items {\n        id, title := items[i].ID, items[i].Title\n        items[i].Actions = func(c *ui.Context) {\n            label := %q\n            if m.Pinned == id { label = %q }\n            action := button.IconButton(c, label+\" · \"+title, icons.Pin(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small})\n            palette := theme.PaletteFor(c.Theme())\n            ink := palette.Muted.Alpha(.55)\n            if m.Pinned == id { ink = palette.Brand } else if action.Hovered() || action.FocusVisible() { ink = c.Theme().Text }\n            togglePin := func() { if m.Pinned == id { m.Pinned = \"\" } else { m.Pinned = id } }\n            action.TextColor(ink).OnClick(togglePin).OnShortcut(0, ui.KeyEnter, togglePin)\n        }\n    }\n", listCopy(language, "Action"), listCopy(language, "Unpin"))
	}
	if index == 1 {
		b.WriteString("    // Also import ui/theme for shared caption tokens.\n")
		for i, n := range order {
			fmt.Fprintf(&b, "    items[%d].Trailing = func(c *ui.Context) { ui.Text(c, %q).FontSize(theme.FontCaption).FontFeatures(\"tnum\").TextColor(c.Theme().TextMuted) }\n", i, listRevisions[n])
		}
	}
	fmt.Fprintf(&b, "    o := list.Options{\n        Label: %q, SelectedID: m.Selected, Disabled: %t, Bordered: %t, Timeline: %t,\n        EmptyMessage: %q,\n        Expanded: m.Expanded, OnExpandedChange: func(open bool) { m.Expanded = open },\n        OnSelect: func(id string) { m.Selected = id },\n        OnActivate: func(id string) { m.Activated = id },\n    }\n", listCopy(language, fmt.Sprintf("Title%d", index)), d.Disabled, index < 3, index == 3, listCopy(language, "Empty"))
	if index == 2 {
		b.WriteString("    o.Limit = 5 // This example's policy, not a library default.\n")
	}
	b.WriteString("    list.List(c, &m.List, items, o)")
	if !d.Wide {
		b.WriteString(".MaxWidth(380)")
	}
	b.WriteString("\n}\n")
	if index == 2 {
		b.WriteString("// To locate a supplied hidden item in an event handler:\n// m.Expanded = true\n// m.List.Reveal(\"item-7\")\n")
	}
	return b.String()
}
