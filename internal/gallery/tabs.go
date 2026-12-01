package gallery

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var tabsIDs = []string{
	"tabs-basic",
	"tabs-icons",
	"tabs-accent",
	"tabs-closable",
	"tabs-scrollable",
	"tabs-controlled",
	"tabs-draggable",
	"tabs-plucked",
}

func tabsIndex(id string) int { return slices.Index(tabsIDs, id) }

func tabsCatalogIndex(index int) int {
	switch index {
	case 6:
		return 452
	case 7:
		return 817
	default:
		return 168 + index
	}
}

func tabsCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "tabs"+key, args...)
}

type tabsPage struct {
	ID, Key, Draft string
	Number         int
}

type tabsCodeKey struct {
	index                  int
	language               string
	disabled, last, notice bool
	reduceMotion           bool
	compareLine            bool
	customAccent           bool
}

type tabsDemo struct {
	Pages                                       []*tabsPage
	Selected                                    string
	Disabled, DisableLast, Notice, ReduceMotion bool
	CompareLine, CustomAccent                   bool
	next                                        int
	code                                        exampleCodeCache[tabsCodeKey]
}

type tabsFamily struct {
	Forms, Previews [8]tabsDemo
	Modules         [8]*tabsDemo
}

func defaultTabsKeys(index int) []string {
	keys := []string{"Overview", "Plan", "Notes"}
	switch index {
	case 4:
		keys = append(keys, "Files", "Activity", "Settings", "History", "Search", "Resources", "Models", "Members", "Permissions", "Integrations", "Reports", "Notifications", "Audit", "Versions", "Branches", "Changes", "Console")
	case 6:
		keys = append(keys, "Files", "History")
	case 7:
		keys = append(keys, "PluckedIntegrations", "PluckedReleaseNotes", "History")
	}
	return keys
}

func newTabsDemo(index int) tabsDemo {
	d := tabsDemo{Selected: "overview", next: 1}
	for _, key := range defaultTabsKeys(index) {
		d.Pages = append(d.Pages, &tabsPage{ID: strings.ToLower(key), Key: key})
	}
	return d
}

func newTabsFamily() tabsFamily {
	var f tabsFamily
	for i := range f.Forms {
		f.Forms[i] = newTabsDemo(i)
		f.Previews[i] = newTabsDemo(i)
	}
	return f
}

func tabsPageLabel(p *tabsPage, language string) string {
	if p.Number > 0 {
		return tabsCopy(language, "NewPage", map[string]any{"number": p.Number})
	}
	return tabsCopy(language, p.Key)
}

func tabsPageIcon(id string) *ui.SVG {
	switch id {
	case "overview":
		return icons.House()
	case "plan":
		return icons.ListChecks()
	case "files":
		return icons.Folder()
	case "history":
		return icons.History()
	default:
		return icons.FileText()
	}
}

func (d *tabsDemo) close(id string) {
	for i, p := range d.Pages {
		if p.ID == id {
			d.Pages = slices.Delete(d.Pages, i, i+1)
			return
		}
	}
}

func (d *tabsDemo) add() {
	p := &tabsPage{ID: fmt.Sprintf("extra-%d", d.next), Number: d.next}
	d.next++
	d.Pages = append(d.Pages, p)
	d.Selected = p.ID
}

func (d *tabsDemo) reorder(id string, toIndex int) {
	from := -1
	for i, p := range d.Pages {
		if p.ID == id {
			from = i
			break
		}
	}
	if from < 0 || toIndex < 0 || toIndex >= len(d.Pages) || from == toIndex {
		return
	}
	page := d.Pages[from]
	d.Pages = slices.Delete(d.Pages, from, from+1)
	d.Pages = slices.Insert(d.Pages, toIndex, page)
}

func (d *tabsDemo) resetOrder(index int) {
	keys := defaultTabsKeys(index)
	slices.SortFunc(d.Pages, func(a, b *tabsPage) int {
		// The original pages have number zero. Added pages follow in creation order.
		if a.Number != b.Number {
			return cmp.Compare(a.Number, b.Number)
		}
		return cmp.Compare(slices.Index(keys, a.Key), slices.Index(keys, b.Key))
	})
}

func tabsOrderSummaryText(d *tabsDemo, language string) string {
	labels := make([]string, len(d.Pages))
	for i, p := range d.Pages {
		labels[i] = tabsPageLabel(p, language)
	}
	return tabsCopy(language, "OrderSummary", map[string]any{"order": strings.Join(labels, " → ")})
}

func tabsDemoOptions(c *ui.Context, index int, d *tabsDemo) tabs.Options {
	o := tabs.Options{Label: tabsCopy(c.Locale(), "Navigation"), Disabled: d.Disabled}
	switch index {
	case 2:
		o.Accent = theme.TokensOf(c).Brand.Primary
	case 3:
		o.Variant = tabs.TabsCard
		o.OnClose = d.close
		o.OnAdd = d.add
	case 6:
		o.Variant = tabs.TabsDeck
		o.ReduceMotion = d.ReduceMotion
		o.OnClose = d.close
		o.OnAdd = d.add
		o.OnReorder = d.reorder
	case 7:
		if d.CompareLine {
			o.Variant = tabs.TabsLine
		} else {
			o.Variant = tabs.TabsPlucked
		}
		o.ReduceMotion = d.ReduceMotion
		if d.CustomAccent {
			o.Accent = theme.TokensOf(c).Brand.Primary
		}
	}
	return o
}

func renderTabs(c *ui.Context, index int, d *tabsDemo, preview bool) {
	items := make([]tabs.TabItem, len(d.Pages))
	for i, p := range d.Pages {
		p := p
		label := tabsPageLabel(p, c.Locale())
		items[i] = tabs.TabItem{
			ID:       p.ID,
			Label:    label,
			Disabled: d.DisableLast && i == len(d.Pages)-1,
			Closable: index == 3 || index == 6,
			Content: func(c *ui.Context) {
				ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
					bodyKey := "Body"
					if preview {
						bodyKey = "PreviewBody"
					}
					ui.Text(c, tabsCopy(c.Locale(), bodyKey, map[string]any{"label": tabsPageLabel(p, c.Locale())})).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted)
					if !preview {
						c.Key("draft")
						input.Input(c, &p.Draft, input.Options{Label: tabsCopy(c.Locale(), "Draft"), Placeholder: tabsCopy(c.Locale(), "DraftHint")}).FillWidth()
					}
				})
			},
		}
		if index == 1 {
			items[i].Icon = []*ui.SVG{icons.House(), icons.ListChecks(), icons.FileText()}[i%3]
		}
		if index == 6 {
			items[i].Icon = tabsPageIcon(p.ID)
		}
		if index == 5 && p.ID == "plan" && d.Notice {
			items[i].Attention = tabsCopy(c.Locale(), "PlanNotice")
		}
	}
	c.Key("tabs")
	tabs.Tabs(c, &d.Selected, items, tabsDemoOptions(c, index, d))
	if len(d.Pages) == 0 {
		ui.Text(c, tabsCopy(c.Locale(), "Empty")).TextColor(c.Theme().TextMuted)
	}
	if !preview && index == 6 && len(d.Pages) > 0 {
		ui.Column(c).FillWidth().MinWidth(0).Gap(4).Margin(8, 0, 0, 0).Children(func() {
			ui.Text(c, tabsOrderSummaryText(d, c.Locale())).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().Text)
			ui.Text(c, tabsCopy(c.Locale(), "ReorderHint")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		})
	}
	if !preview && index == 7 && len(d.Pages) > 0 {
		ui.Text(c, tabsCopy(c.Locale(), "PluckedHint")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).Margin(8, 0, 0, 0)
	}
}

func tabsCode(index int, d *tabsDemo, language string) string {
	key := tabsCodeKey{index, language, d.Disabled, d.DisableLast, d.Notice, d.ReduceMotion, d.CompareLine, d.CustomAccent}
	return d.code.get(key, func() string {
		var b strings.Builder
		if index == 4 {
			b.WriteString("// Supply enough pages to overflow the strip; this example uses 20.\n")
		}
		b.WriteString("// Retain model.Pages (stable IDs, localized labels, drafts) and SelectedID with the window.\nitems := make([]tabs.TabItem, len(model.Pages))\nfor i := range model.Pages {\n    page := &model.Pages[i]\n    items[i] = tabs.TabItem{ID: page.ID, Label: page.Label,\n")
		if d.DisableLast {
			b.WriteString("        Disabled: i == len(model.Pages)-1,\n")
		}
		if index == 3 || index == 6 {
			b.WriteString("        Closable: true,\n")
		}
		fmt.Fprintf(&b, "        Content: func(c *ui.Context) {\n            ui.Text(c, page.Description)\n            c.Key(\"draft\")\n            input.Input(c, &page.Draft, input.Options{Label: %q, Placeholder: %q}).FillWidth()\n        },\n    }\n", tabsCopy(language, "Draft"), tabsCopy(language, "DraftHint"))
		if index == 1 {
			b.WriteString("    items[i].Icon = []*ui.SVG{icons.House(), icons.ListChecks(), icons.FileText()}[i%3]\n")
		}
		if index == 6 {
			b.WriteString("    items[i].Icon = page.Icon\n")
		}
		if index == 5 && d.Notice {
			fmt.Fprintf(&b, "    if page.ID == \"plan\" { items[i].Attention = %q }\n", tabsCopy(language, "PlanNotice"))
		}
		b.WriteString("}\n")
		fmt.Fprintf(&b, "options := tabs.Options{Label: %q, Disabled: %t}\n", tabsCopy(language, "Navigation"), d.Disabled)
		switch index {
		case 2:
			b.WriteString("options.Accent = theme.TokensOf(c).Brand.Primary\n")
		case 3:
			b.WriteString("options.Variant = tabs.TabsCard\noptions.OnClose = model.RequestClose // Host removes an approved page by original ID.\noptions.OnAdd = model.AddPage // Host appends a fresh ID and selects it.\n")
		case 6:
			fmt.Fprintf(&b, "options.Variant = tabs.TabsDeck\noptions.ReduceMotion = %t\noptions.OnClose = model.RequestClose // Host removes an approved page by original ID.\noptions.OnAdd = model.AddPage // Host appends a fresh ID and selects it.\noptions.OnReorder = model.MovePage // Host moves page ID to toIndex, keeping drafts and undo.\n", d.ReduceMotion)
		case 7:
			variantName := "tabs.TabsPlucked"
			if d.CompareLine {
				variantName = "tabs.TabsLine"
			}
			fmt.Fprintf(&b, "options.Variant = %s\noptions.ReduceMotion = %t\n", variantName, d.ReduceMotion)
			if d.CustomAccent {
				b.WriteString("options.Accent = theme.TokensOf(c).Brand.Primary\n")
			}
		}
		b.WriteString("c.Key(\"tabs\")\ntabs.Tabs(c, &model.SelectedID, items, options)")
		if index == 5 {
			b.WriteString("\n// On the UI thread, host actions may update item.Attention without switching.\n// model.SelectedID = \"plan\" // Explicitly reveal the existing plan page.")
		}
		return b.String()
	})
}

func (s *State) tabsSections(index int) []documentSection {
	d := &s.Tabs.Forms[index]
	if s.Browser.ModuleStageOnly {
		slot := &s.Tabs.Modules[index]
		if *slot == nil {
			value := newTabsDemo(index)
			*slot = &value
		}
		d = *slot
	}
	return []documentSection{{ID: "usage", Title: tabsCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		s.documentExample(c, documentExampleOptions{ID: tabsIDs[index], Label: tabsCopy(c.Locale(), "Usage"), Code: tabsCode(index, d, c.Locale()), Preview: func() {
			ui.Column(c).FillWidth().MinWidth(0).MaxWidth(640).Children(func() { renderTabs(c, index, d, false) })
		}, Settings: func() {
			ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
				ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
					checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: tabsCopy(c.Locale(), "Disabled")})
					checkbox.Checkbox(c, &d.DisableLast, checkbox.Options{Label: tabsCopy(c.Locale(), "DisableLast")})
					if index == 6 || index == 7 {
						checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: tabsCopy(c.Locale(), "ReduceMotion")})
					}
					if index == 7 {
						checkbox.Checkbox(c, &d.CompareLine, checkbox.Options{Label: tabsCopy(c.Locale(), "CompareLine")})
						checkbox.Checkbox(c, &d.CustomAccent, checkbox.Options{Label: tabsCopy(c.Locale(), "CustomAccent")})
					}
				})
				if index == 5 {
					ui.Row(c).Wrap().Gap(8).Children(func() {
						button.Button(c, tabsCopy(c.Locale(), "MarkPlan"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.Notice = true })
						button.Button(c, tabsCopy(c.Locale(), "OpenPlan"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.Selected = "plan"; d.Notice = false })
						button.Button(c, tabsCopy(c.Locale(), "ClearNotice"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.Notice = false })
					})
				}
				if index == 6 {
					ui.Row(c).Wrap().Gap(8).Children(func() {
						button.Button(c, tabsCopy(c.Locale(), "ResetOrder"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.resetOrder(index) })
					})
				}
			})
		}})
	}}, {ID: "contract", Title: tabsCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, tabsCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
	}}}
}

func tabsCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	navOrder := 0
	switch index {
	case 6:
		navOrder = 174
	case 7:
		navOrder = 175
	}
	return CatalogEntry{
		Index:            tabsCatalogIndex(index),
		ID:               id,
		Name:             galleryText("zh-Hans", key+"_name"),
		ShortName:        galleryText("zh-Hans", key+"_name"),
		Purpose:          galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "标签页",
		NavigationOrder:  navOrder,
		Category:         "导航与组织",
		Topic:            "tabs",
		sourceFile:       "tabs.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.tabsSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.tabsSections(index) },
	}
}
