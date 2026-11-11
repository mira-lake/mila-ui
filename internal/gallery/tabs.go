package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

var tabsIDs = []string{"tabs-basic", "tabs-icons", "tabs-accent", "tabs-closable", "tabs-scrollable", "tabs-controlled"}

func tabsIndex(id string) int { return slices.Index(tabsIDs, id) }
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
}
type tabsDemo struct {
	Pages                         []*tabsPage
	Selected                      string
	Disabled, DisableLast, Notice bool
	next                          int
	code                          exampleCodeCache[tabsCodeKey]
}
type tabsFamily struct{ Forms, Previews [6]tabsDemo }

func newTabsDemo(index int) tabsDemo {
	d := tabsDemo{Selected: "overview", next: 1}
	keys := []string{"Overview", "Plan", "Notes"}
	if index == 4 {
		keys = append(keys, "Files", "Activity", "Settings", "History", "Search", "Resources", "Models", "Members", "Permissions", "Integrations", "Reports", "Notifications", "Audit", "Versions", "Branches", "Changes", "Console")
	}
	for _, key := range keys {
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
func tabsDemoOptions(c *ui.Context, index int, d *tabsDemo) mila.TabsOptions {
	o := mila.TabsOptions{Label: tabsCopy(c.Locale(), "Navigation"), Disabled: d.Disabled}
	if index == 2 {
		if c.Theme().Dark {
			o.Accent = ui.Hex("#d8a0e5")
		} else {
			o.Accent = ui.Hex("#854694")
		}
	}
	if index == 3 {
		o.Variant = mila.TabsCard
		o.OnClose = d.close
		o.OnAdd = d.add
	}
	return o
}
func renderTabs(c *ui.Context, index int, d *tabsDemo, preview bool) {
	items := make([]mila.TabItem, len(d.Pages))
	for i, p := range d.Pages {
		label := tabsPageLabel(p, c.Locale())
		items[i] = mila.TabItem{ID: p.ID, Label: label, Disabled: d.DisableLast && i == len(d.Pages)-1, Closable: index == 3, Content: func(c *ui.Context) {
			ui.Column(c).FillWidth().MinWidth(0).Gap(mila.SpaceControl).Children(func() {
				bodyKey := "Body"
				if preview {
					bodyKey = "PreviewBody"
				}
				ui.Text(c, tabsCopy(c.Locale(), bodyKey, map[string]any{"label": tabsPageLabel(p, c.Locale())})).FontSize(mila.FontBody).TextColor(c.Theme().TextMuted)
				if !preview {
					c.Key("draft")
					mila.Input(c, &p.Draft, mila.InputOptions{Label: tabsCopy(c.Locale(), "Draft"), Placeholder: tabsCopy(c.Locale(), "DraftHint")}).FillWidth()
				}
			})
		}}
		if index == 1 {
			items[i].Icon = []*ui.SVG{icons.House(), icons.ListChecks(), icons.FileText()}[i%3]
		}
		if index == 5 && p.ID == "plan" && d.Notice {
			items[i].Attention = tabsCopy(c.Locale(), "PlanNotice")
		}
	}
	c.Key("tabs")
	mila.Tabs(c, &d.Selected, items, tabsDemoOptions(c, index, d))
	if len(d.Pages) == 0 {
		ui.Text(c, tabsCopy(c.Locale(), "Empty")).TextColor(c.Theme().TextMuted)
	}
}
func tabsCode(index int, d *tabsDemo, language string) string {
	key := tabsCodeKey{index, language, d.Disabled, d.DisableLast, d.Notice}
	return d.code.get(key, func() string {
		var b strings.Builder
		if index == 4 {
			b.WriteString("// Supply enough pages to overflow the strip; this example uses 20.\n")
		}
		b.WriteString("// Retain model.Pages (stable IDs, localized labels, drafts) and SelectedID with the window.\nitems := make([]mila.TabItem, len(model.Pages))\nfor i := range model.Pages {\n    page := &model.Pages[i]\n    items[i] = mila.TabItem{ID: page.ID, Label: page.Label,\n")
		if d.DisableLast {
			b.WriteString("        Disabled: i == len(model.Pages)-1,\n")
		}
		if index == 3 {
			b.WriteString("        Closable: true,\n")
		}
		fmt.Fprintf(&b, "        Content: func(c *ui.Context) {\n            ui.Text(c, page.Description)\n            c.Key(\"draft\")\n            mila.Input(c, &page.Draft, mila.InputOptions{Label: %q, Placeholder: %q}).FillWidth()\n        },\n    }\n", tabsCopy(language, "Draft"), tabsCopy(language, "DraftHint"))
		if index == 1 {
			b.WriteString("    items[i].Icon = []*ui.SVG{icons.House(), icons.ListChecks(), icons.FileText()}[i%3]\n")
		}
		if index == 5 && d.Notice {
			fmt.Fprintf(&b, "    if page.ID == \"plan\" { items[i].Attention = %q }\n", tabsCopy(language, "PlanNotice"))
		}
		b.WriteString("}\n")
		fmt.Fprintf(&b, "options := mila.TabsOptions{Label: %q, Disabled: %t}\n", tabsCopy(language, "Navigation"), d.Disabled)
		if index == 2 {
			b.WriteString("options.Accent = ui.Hex(\"#854694\")\nif c.Theme().Dark { options.Accent = ui.Hex(\"#d8a0e5\") }\n")
		}
		if index == 3 {
			b.WriteString("options.Variant = mila.TabsCard\noptions.OnClose = model.RequestClose // Host removes an approved page by original ID.\noptions.OnAdd = model.AddPage // Host appends a fresh ID and selects it.\n")
		}
		b.WriteString("c.Key(\"tabs\")\nmila.Tabs(c, &model.SelectedID, items, options)")
		if index == 5 {
			b.WriteString("\n// On the UI thread, host actions may update item.Attention without switching.\n// model.SelectedID = \"plan\" // Explicitly reveal the existing plan page.")
		}
		return b.String()
	})
}
func (s *State) tabsSections(index int) []documentSection {
	d := &s.Tabs.Forms[index]
	return []documentSection{{ID: "usage", Title: tabsCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		s.documentExample(c, documentExampleOptions{ID: "usage", Label: tabsCopy(c.Locale(), "Usage"), Code: tabsCode(index, d, c.Locale()), Preview: func() {
			ui.Column(c).FillWidth().MinWidth(0).MaxWidth(640).Children(func() { renderTabs(c, index, d, false) })
		}, Settings: func() {
			ui.Column(c).FillWidth().Gap(mila.SpaceControl).Children(func() {
				mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: tabsCopy(c.Locale(), "Disabled")})
				mila.Checkbox(c, &d.DisableLast, mila.CheckboxOptions{Label: tabsCopy(c.Locale(), "DisableLast")})
				if index == 5 {
					ui.Row(c).Wrap().Gap(mila.SpaceControl).Children(func() {
						mila.Button(c, tabsCopy(c.Locale(), "MarkPlan"), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small}}).OnClick(func() { d.Notice = true })
						mila.Button(c, tabsCopy(c.Locale(), "OpenPlan"), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small}}).OnClick(func() { d.Selected = "plan"; d.Notice = false })
						mila.Button(c, tabsCopy(c.Locale(), "ClearNotice"), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small, Variant: mila.Quiet}}).OnClick(func() { d.Notice = false })
					})
				}
			})
		}})
	}}, {ID: "contract", Title: tabsCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, tabsCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
	}}}
}
func tabsCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 168 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "标签页", Category: "导航与组织", Doc: "docs/tabs.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.tabsSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.tabsSections(index) }}
}
