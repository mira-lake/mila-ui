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
	"tabs-closable",
	"tabs-draggable",
	"tabs-plucked",
}

func tabsIndex(id string) int { return slices.Index(tabsIDs, id) }

func tabsCatalogIndex(index int) int {
	switch index {
	case 0:
		return 168
	case 1:
		return 171
	case 2:
		return 452
	case 3:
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
	showIcons              bool
	overflowTabs           bool
	compressOverflow       bool
}

type tabsDemo struct {
	Pages                                       []*tabsPage
	Closed                                      []*tabsPage
	Selected                                    string
	Disabled, DisableLast, Notice, ReduceMotion bool
	CompareLine, CustomAccent                   bool
	ShowIcons, OverflowTabs, CompressOverflow   bool
	next                                        int
	code                                        exampleCodeCache[tabsCodeKey]
}

type tabsFamily struct {
	Forms, Previews [4]tabsDemo
	Modules         [4]*tabsDemo
}

var tabsOverflowExtraKeys = []string{
	"Files", "Activity", "Settings", "History", "Search", "Resources",
	"Models", "Members", "Permissions", "Integrations", "Reports",
	"Notifications", "Audit", "Versions", "Branches", "Changes", "Console",
}

func defaultTabsKeys(index int) []string {
	keys := []string{"Overview", "Plan", "Notes"}
	switch index {
	case 2:
		keys = append(keys, "Files", "History")
	case 3:
		keys = append(keys, "PluckedIntegrations", "PluckedReleaseNotes", "History")
	}
	return keys
}

func (d *tabsDemo) syncBasicOverflow() {
	wantOverflow := d.OverflowTabs || d.CompressOverflow
	if wantOverflow {
		existing := make(map[string]bool, len(d.Pages))
		for _, p := range d.Pages {
			existing[p.ID] = true
		}
		for _, key := range tabsOverflowExtraKeys {
			id := strings.ToLower(key)
			if !existing[id] {
				d.Pages = append(d.Pages, &tabsPage{ID: id, Key: key})
			}
		}
		return
	}
	extraSet := make(map[string]bool, len(tabsOverflowExtraKeys))
	for _, key := range tabsOverflowExtraKeys {
		extraSet[strings.ToLower(key)] = true
	}
	kept := d.Pages[:0]
	for _, p := range d.Pages {
		if !extraSet[p.ID] && p.Number == 0 {
			kept = append(kept, p)
		}
	}
	d.Pages = kept
	d.Closed = nil
	if !slices.ContainsFunc(d.Pages, func(p *tabsPage) bool { return p.ID == d.Selected }) && len(d.Pages) > 0 {
		d.Selected = d.Pages[0].ID
	}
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
			d.Closed = slices.DeleteFunc(d.Closed, func(c *tabsPage) bool { return c.ID == id })
			closedMeta := &tabsPage{ID: p.ID, Key: p.Key, Number: p.Number}
			d.Closed = append([]*tabsPage{closedMeta}, d.Closed...)
			if len(d.Closed) > 16 {
				d.Closed = d.Closed[:16]
			}
			return
		}
	}
}

func (d *tabsDemo) restoreClosed(id string) {
	for i, p := range d.Closed {
		if p.ID == id {
			d.Closed = slices.Delete(d.Closed, i, i+1)
			for _, open := range d.Pages {
				if open.ID == id {
					d.Selected = id
					return
				}
			}
			d.Pages = append(d.Pages, &tabsPage{ID: p.ID, Key: p.Key, Number: p.Number})
			d.Selected = id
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
	case 0:
		if d.CustomAccent {
			o.Accent = theme.TokensOf(c).Brand.Primary
		}
		if d.CompressOverflow {
			o.Variant = tabs.TabsDeck
			o.Overflow = tabs.TabOverflowCompress
			o.Compact = true
			o.MaxTabWidth = 200
			o.OnClose = d.close
			o.OnAdd = d.add
			recent := make([]tabs.TabSearchEntry, len(d.Closed))
			for i, p := range d.Closed {
				recent[i] = tabs.TabSearchEntry{
					ID:       p.ID,
					Label:    tabsPageLabel(p, c.Locale()),
					Subtitle: "workspace/" + p.ID,
					Icon:     tabsPageIcon(p.ID),
				}
			}
			o.Search = &tabs.TabSearchOptions{
				EnableShortcut:  true,
				ShortcutHint:    "Ctrl+Shift+A",
				RecentlyClosed:  recent,
				OnRestoreClosed: d.restoreClosed,
			}
		}
	case 1:
		o.Variant = tabs.TabsCard
		o.OnClose = d.close
		o.OnAdd = d.add
	case 2:
		o.Variant = tabs.TabsDeck
		o.ReduceMotion = d.ReduceMotion
		o.OnClose = d.close
		o.OnAdd = d.add
		o.OnReorder = d.reorder
	case 3:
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
			Closable: index == 1 || index == 2 || (index == 0 && d.CompressOverflow),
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
		if index == 0 && (d.ShowIcons || d.CompressOverflow) {
			items[i].Icon = tabsPageIcon(p.ID)
		}
		if index == 0 && d.CompressOverflow {
			items[i].Subtitle = "workspace/" + p.ID
		}
		if index == 2 {
			items[i].Icon = tabsPageIcon(p.ID)
		}
		if index == 0 && p.ID == "plan" && d.Notice {
			items[i].Attention = tabsCopy(c.Locale(), "PlanNotice")
		}
	}
	c.Key("tabs")
	tabs.Tabs(c, &d.Selected, items, tabsDemoOptions(c, index, d))
	if len(d.Pages) == 0 {
		minH := float32(72)
		if preview {
			minH = 24
		}
		ui.Box(c).FillWidth().MinWidth(0).MinHeight(minH).AlignItems(ui.Start).Justify(ui.Center).Children(func() {
			ui.Text(c, tabsCopy(c.Locale(), "Empty")).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted)
		})
	}
	if !preview && index == 2 && len(d.Pages) > 0 {
		ui.Column(c).FillWidth().MinWidth(0).Gap(4).Margin(8, 0, 0, 0).Children(func() {
			ui.Text(c, tabsOrderSummaryText(d, c.Locale())).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().Text)
			ui.Text(c, tabsCopy(c.Locale(), "ReorderHint")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		})
	}
	if !preview && index == 3 && len(d.Pages) > 0 {
		ui.Text(c, tabsCopy(c.Locale(), "PluckedHint")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).Margin(8, 0, 0, 0)
	}
}

func tabsCode(index int, d *tabsDemo, language string) string {
	key := tabsCodeKey{index, language, d.Disabled, d.DisableLast, d.Notice, d.ReduceMotion, d.CompareLine, d.CustomAccent, d.ShowIcons, d.OverflowTabs, d.CompressOverflow}
	return d.code.get(key, func() string {
		var b strings.Builder
		if index == 0 && (d.OverflowTabs || d.CompressOverflow) {
			b.WriteString("// Supply enough pages to overflow the strip; this example uses 20.\n")
		}
		b.WriteString("// Retain model.Pages (stable IDs, localized labels, drafts) and SelectedID with the window.\nitems := make([]tabs.TabItem, len(model.Pages))\nfor i := range model.Pages {\n    page := &model.Pages[i]\n    items[i] = tabs.TabItem{ID: page.ID, Label: page.Label,\n")
		if d.DisableLast {
			b.WriteString("        Disabled: i == len(model.Pages)-1,\n")
		}
		if index == 1 || index == 2 || (index == 0 && d.CompressOverflow) {
			b.WriteString("        Closable: true,\n")
		}
		fmt.Fprintf(&b, "        Content: func(c *ui.Context) {\n            ui.Text(c, page.Description)\n            c.Key(\"draft\")\n            input.Input(c, &page.Draft, input.Options{Label: %q, Placeholder: %q}).FillWidth()\n        },\n    }\n", tabsCopy(language, "Draft"), tabsCopy(language, "DraftHint"))
		if index == 0 && (d.ShowIcons || d.CompressOverflow) {
			b.WriteString("    items[i].Icon = page.Icon\n")
		}
		if index == 0 && d.CompressOverflow {
			b.WriteString("    items[i].Subtitle = \"workspace/\" + page.ID\n")
		}
		if index == 2 {
			b.WriteString("    items[i].Icon = page.Icon\n")
		}
		if index == 0 && d.Notice {
			fmt.Fprintf(&b, "    if page.ID == \"plan\" { items[i].Attention = %q }\n", tabsCopy(language, "PlanNotice"))
		}
		b.WriteString("}\n")
		fmt.Fprintf(&b, "options := tabs.Options{Label: %q, Disabled: %t}\n", tabsCopy(language, "Navigation"), d.Disabled)
		switch index {
		case 0:
			if d.CustomAccent {
				b.WriteString("options.Accent = theme.TokensOf(c).Brand.Primary\n")
			}
			if d.CompressOverflow {
				b.WriteString("options.Variant = tabs.TabsDeck\noptions.Overflow = tabs.TabOverflowCompress\noptions.Compact = true\noptions.MaxTabWidth = 200\noptions.OnClose = model.RequestClose\noptions.OnAdd = model.AddPage\noptions.Search = &tabs.TabSearchOptions{EnableShortcut: true, ShortcutHint: \"Ctrl+Shift+A\", RecentlyClosed: model.RecentlyClosed(), OnRestoreClosed: model.RestoreClosed}\n")
			}
		case 1:
			b.WriteString("options.Variant = tabs.TabsCard\noptions.OnClose = model.RequestClose // Host removes an approved page by original ID.\noptions.OnAdd = model.AddPage // Host appends a fresh ID and selects it.\n")
		case 2:
			fmt.Fprintf(&b, "options.Variant = tabs.TabsDeck\noptions.ReduceMotion = %t\noptions.OnClose = model.RequestClose // Host removes an approved page by original ID.\noptions.OnAdd = model.AddPage // Host appends a fresh ID and selects it.\noptions.OnReorder = model.MovePage // Host moves page ID to toIndex, keeping drafts and undo.\n", d.ReduceMotion)
		case 3:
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
		if index == 0 && d.Notice {
			b.WriteString("\n// On the UI thread, host actions may update item.Attention without switching.\n// model.SelectedID = \"plan\" // Explicitly reveal the existing plan page.")
		}
		return b.String()
	})
}

func (s *State) tabsSections(index int) documentDetail {
	d := &s.Tabs.Forms[index]
	if s.Browser.ModuleStageOnly {
		slot := &s.Tabs.Modules[index]
		if *slot == nil {
			value := newTabsDemo(index)
			*slot = &value
		}
		d = *slot
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: tabsCopy(s.locale, "Usage"),
			Preview: func(c *ui.Context, _ float32) {
				ui.Column(c).FillWidth().MinWidth(0).MaxWidth(640).Children(func() { renderTabs(c, index, d, false) })
			},
			Settings: func(c *ui.Context) {
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
						checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: tabsCopy(c.Locale(), "Disabled")})
						checkbox.Checkbox(c, &d.DisableLast, checkbox.Options{Label: tabsCopy(c.Locale(), "DisableLast")})
						if index == 0 {
							checkbox.Checkbox(c, &d.ShowIcons, checkbox.Options{Label: tabsCopy(c.Locale(), "ShowIcons")})
							checkbox.Checkbox(c, &d.CustomAccent, checkbox.Options{Label: tabsCopy(c.Locale(), "CustomAccent")})
							checkbox.Checkbox(c, &d.OverflowTabs, checkbox.Options{
								Label: tabsCopy(c.Locale(), "OverflowTabs"),
							}).OnChange(func() {
								d.syncBasicOverflow()
							})
							checkbox.Checkbox(c, &d.CompressOverflow, checkbox.Options{
								Label: tabsCopy(c.Locale(), "CompressOverflow"),
							}).OnChange(func() {
								if d.CompressOverflow {
									d.OverflowTabs = true
								}
								d.syncBasicOverflow()
							})
						}
						if index == 2 || index == 3 {
							checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: tabsCopy(c.Locale(), "ReduceMotion")})
						}
						if index == 3 {
							checkbox.Checkbox(c, &d.CompareLine, checkbox.Options{Label: tabsCopy(c.Locale(), "CompareLine")})
							checkbox.Checkbox(c, &d.CustomAccent, checkbox.Options{Label: tabsCopy(c.Locale(), "CustomAccent")})
						}
					})
					if index == 0 {
						ui.Row(c).Wrap().Gap(8).Children(func() {
							button.Button(c, tabsCopy(c.Locale(), "MarkPlan"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.Notice = true })
							button.Button(c, tabsCopy(c.Locale(), "OpenPlan"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.Selected = "plan"; d.Notice = false })
							button.Button(c, tabsCopy(c.Locale(), "ClearNotice"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.Notice = false })
						})
					}
					if index == 2 {
						ui.Row(c).Wrap().Gap(8).Children(func() {
							button.Button(c, tabsCopy(c.Locale(), "ResetOrder"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.resetOrder(index) })
						})
					}
				})
			},
		}},
		Code: tabsCode(index, d, s.locale),
	}
}

func tabsCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{
		Index:            tabsCatalogIndex(index),
		ID:               id,
		Name:             galleryText("zh-Hans", key+"_name"),
		ShortName:        galleryText("zh-Hans", key+"_name"),
		Purpose:          galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "标签页",
		NavigationOrder:  index + 1,
		Category:         "导航与组织",
		Topic:            "tabs", Guide: "tabs",
		sourceFile:  "tabs.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.tabsSections(index), d.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.tabsSections(index) },
	}
}
