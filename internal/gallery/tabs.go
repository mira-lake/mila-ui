package gallery

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	ID, Key          string
	Draft            *ui.Signal[string]
	content, preview func()
	Number           int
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
	Pages, Closed                                                        *ui.Signal[*[]*tabsPage]
	Selected                                                             *ui.Signal[string]
	Disabled, DisableLast, Notice, ReduceMotion                          *ui.Signal[bool]
	CompareLine, CustomAccent, ShowIcons, OverflowTabs, CompressOverflow *ui.Signal[bool]
	next                                                                 int
	code                                                                 exampleCodeCache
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

func newTabsPage(id, key string, number int) *tabsPage {
	p := &tabsPage{ID: id, Key: key, Number: number, Draft: ui.NewSignal("")}
	// Tabs uses the content function's identity to keep the editor mounted on reorder.
	p.content = func() { p.render(false) }
	p.preview = func() { p.render(true) }
	return p
}

func (p *tabsPage) render(preview bool) {
	c := ui.Current()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
		bodyKey := "Body"
		if preview {
			bodyKey = "PreviewBody"
		}
		ui.Text(func() string {
			language := c.Locale()
			return tabsCopy(language, bodyKey, map[string]any{"label": tabsPageLabel(p, language)})
		}).Style(paintutil.BodySize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
		if !preview {
			input.Input(p.Draft, input.Options{
				Label:       func() string { return tabsCopy(c.Locale(), "Draft") },
				Placeholder: func() string { return tabsCopy(c.Locale(), "DraftHint") },
			}).Style(style.Width(style.Fill))
		}
	})
}

func (d *tabsDemo) syncBasicOverflow() {
	pages := slices.Clone(*d.Pages.Peek())
	if d.OverflowTabs.Peek() || d.CompressOverflow.Peek() {
		for _, key := range tabsOverflowExtraKeys {
			id := strings.ToLower(key)
			if !slices.ContainsFunc(pages, func(p *tabsPage) bool { return p.ID == id }) {
				pages = append(pages, newTabsPage(id, key, 0))
			}
		}
		d.Pages.Set(new(pages))
		return
	}
	pages = slices.DeleteFunc(pages, func(p *tabsPage) bool { return p.Number > 0 || slices.Contains(tabsOverflowExtraKeys, p.Key) })
	d.Pages.Set(new(pages))
	d.Closed.Set(new([]*tabsPage))
	if len(pages) > 0 && !slices.ContainsFunc(pages, func(p *tabsPage) bool { return p.ID == d.Selected.Peek() }) {
		d.Selected.Set(pages[0].ID)
	}
}

func newTabsDemo(index int) tabsDemo {
	var pages []*tabsPage
	for _, key := range defaultTabsKeys(index) {
		pages = append(pages, newTabsPage(strings.ToLower(key), key, 0))
	}
	return tabsDemo{
		Pages:    ui.NewSignalFunc(new(pages), func(a, b *[]*tabsPage) bool { return slices.Equal(*a, *b) }),
		Closed:   ui.NewSignalFunc(new([]*tabsPage), func(a, b *[]*tabsPage) bool { return slices.Equal(*a, *b) }),
		Selected: ui.NewSignal("overview"), next: 1,
		Disabled: ui.NewSignal(false), DisableLast: ui.NewSignal(false), Notice: ui.NewSignal(false),
		ReduceMotion: ui.NewSignal(false), CompareLine: ui.NewSignal(false), CustomAccent: ui.NewSignal(false),
		ShowIcons: ui.NewSignal(false), OverflowTabs: ui.NewSignal(false), CompressOverflow: ui.NewSignal(false),
	}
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
	pages := *d.Pages.Peek()
	for i, p := range pages {
		if p.ID == id {
			d.Pages.Set(new(slices.Delete(slices.Clone(pages), i, i+1)))
			closed := slices.DeleteFunc(slices.Clone(*d.Closed.Peek()), func(c *tabsPage) bool { return c.ID == id })
			meta := &tabsPage{ID: p.ID, Key: p.Key, Number: p.Number}
			d.Closed.Set(new(append([]*tabsPage{meta}, closed[:min(len(closed), 15)]...)))
			return
		}
	}
}

func (d *tabsDemo) restoreClosed(id string) {
	closed := *d.Closed.Peek()
	for i, p := range closed {
		if p.ID == id {
			d.Closed.Set(new(slices.Delete(slices.Clone(closed), i, i+1)))
			pages := *d.Pages.Peek()
			if !slices.ContainsFunc(pages, func(open *tabsPage) bool { return open.ID == id }) {
				d.Pages.Set(new(append(slices.Clone(pages), newTabsPage(p.ID, p.Key, p.Number))))
			}
			d.Selected.Set(id)
			return
		}
	}
}

func (d *tabsDemo) add() {
	p := newTabsPage(fmt.Sprintf("extra-%d", d.next), "", d.next)
	d.next++
	d.Pages.Set(new(append(slices.Clone(*d.Pages.Peek()), p)))
	d.Selected.Set(p.ID)
}

func (d *tabsDemo) reorder(id string, toIndex int) {
	pages := *d.Pages.Peek()
	from := slices.IndexFunc(pages, func(p *tabsPage) bool { return p.ID == id })
	if from < 0 || toIndex < 0 || toIndex >= len(pages) || from == toIndex {
		return
	}
	page := pages[from]
	pages = slices.Delete(slices.Clone(pages), from, from+1)
	d.Pages.Set(new(slices.Insert(pages, toIndex, page)))
}

func (d *tabsDemo) resetOrder(index int) {
	keys := defaultTabsKeys(index)
	pages := slices.Clone(*d.Pages.Peek())
	slices.SortFunc(pages, func(a, b *tabsPage) int {
		if a.Number != b.Number {
			return cmp.Compare(a.Number, b.Number)
		}
		return cmp.Compare(slices.Index(keys, a.Key), slices.Index(keys, b.Key))
	})
	d.Pages.Set(new(pages))
}

func tabsOrderSummaryText(d *tabsDemo, language string) string {
	pages := *d.Pages.Get()
	labels := make([]string, len(pages))
	for i, p := range pages {
		labels[i] = tabsPageLabel(p, language)
	}
	return tabsCopy(language, "OrderSummary", map[string]any{"order": strings.Join(labels, " → ")})
}

func tabsDemoOptions(index int, d *tabsDemo) tabs.Options {
	c := ui.Current()
	o := tabs.Options{LabelFunc: func() string { return tabsCopy(c.Locale(), "Navigation") }, DisabledFunc: d.Disabled.Get}
	if index == 0 || index == 3 {
		tok := theme.TokensOf()
		o.AccentFunc = func() style.Color {
			if d.CustomAccent.Get() {
				return tok.Get().Brand.Primary
			}
			return style.Color{}
		}
	}
	if index == 0 || index == 1 || index == 2 {
		o.OnClose = d.close
		o.OnAdd = d.add
	}
	switch index {
	case 0:
		o.HideAddButtonFunc = inverted(d.CompressOverflow)
		o.VariantFunc = func() tabs.Variant {
			if d.CompressOverflow.Get() {
				return tabs.Deck
			}
			return tabs.Line
		}
		o.OverflowFunc = func() tabs.TabOverflowMode {
			if d.CompressOverflow.Get() {
				return tabs.TabOverflowCompress
			}
			return tabs.TabOverflowScroll
		}
		o.CompactFunc = d.CompressOverflow.Get
		o.MaxTabWidthFunc = func() float32 {
			if d.CompressOverflow.Get() {
				return 200
			}
			return 0
		}
		search := &tabs.TabSearchOptions{
			EnableShortcut: true, ShortcutHint: "Ctrl+Shift+A", OnRestoreClosed: d.restoreClosed,
			RecentlyClosedFunc: func() []tabs.TabSearchEntry {
				closed := *d.Closed.Get()
				recent := make([]tabs.TabSearchEntry, len(closed))
				for i, p := range closed {
					recent[i] = tabs.TabSearchEntry{ID: p.ID, Label: tabsPageLabel(p, c.Locale()), Subtitle: "workspace/" + p.ID, Icon: tabsPageIcon(p.ID)}
				}
				return recent
			},
		}
		o.SearchFunc = func() *tabs.TabSearchOptions {
			if d.CompressOverflow.Get() {
				return search
			}
			return nil
		}
	case 1:
		o.Variant = tabs.Card
	case 2:
		o.Variant = tabs.Deck
		o.ReduceMotionFunc = d.ReduceMotion.Get
		o.OnReorder = d.reorder
	case 3:
		o.VariantFunc = func() tabs.Variant {
			if d.CompareLine.Get() {
				return tabs.Line
			}
			return tabs.Plucked
		}
		o.ReduceMotionFunc = d.ReduceMotion.Get
	}
	return o
}

func renderTabs(index int, d *tabsDemo, preview bool) {
	c := ui.Current()
	items := func() []tabs.Item {
		compressed := index == 0 && d.CompressOverflow.Get()
		pages := *d.Pages.Get()
		language := c.Locale()
		result := make([]tabs.Item, len(pages))
		for i, p := range pages {
			item := tabs.Item{ID: p.ID, Label: tabsPageLabel(p, language), Disabled: d.DisableLast.Get() && i == len(pages)-1, Closable: index == 1 || index == 2 || compressed, Content: p.content}
			if preview {
				item.Content = p.preview
			}
			if index == 2 || (index == 0 && (d.ShowIcons.Get() || compressed)) {
				item.Icon = tabsPageIcon(p.ID)
			}
			if compressed {
				item.Subtitle = "workspace/" + p.ID
			}
			if index == 0 && p.ID == "plan" && d.Notice.Get() {
				item.Attention = tabsCopy(language, "PlanNotice")
			}
			result[i] = item
		}
		return result
	}
	tabs.Tabs(d.Selected, items, tabsDemoOptions(index, d))
	ui.Show(func() bool { return len(*d.Pages.Get()) == 0 }, func() {
		minH := float32(72)
		if preview {
			minH = 24
		}
		ui.Box().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(minH), style.Align(style.Start), style.Justify(style.Center)).Children(func() {
			ui.Text(func() string { return tabsCopy(c.Locale(), "Empty") }).Style(paintutil.BodySize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
		})
	})
	if preview || (index != 2 && index != 3) {
		return
	}
	caption := paintutil.CaptionSize(theme.TokensOf())
	ui.Show(func() bool { return len(*d.Pages.Get()) > 0 }, func() {
		if index == 3 {
			ui.Text(func() string { return tabsCopy(c.Locale(), "PluckedHint") }).Style(caption, style.TextColor(style.Palette.TextMuted), style.Margin(8, 0, 0, 0))
			return
		}
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4), style.Margin(8, 0, 0, 0)).Children(func() {
			ui.Text(func() string { return tabsOrderSummaryText(d, c.Locale()) }).Style(caption, style.TextColor(style.Palette.Text))
			ui.Text(func() string { return tabsCopy(c.Locale(), "ReorderHint") }).Style(caption, style.TextColor(style.Palette.TextMuted))
		})
	})
}

func tabsCode(index int, d *tabsDemo, language string) string {
	key := tabsCodeKey{index, language, d.Disabled.Get(), d.DisableLast.Get(), d.Notice.Get(), d.ReduceMotion.Get(), d.CompareLine.Get(), d.CustomAccent.Get(), d.ShowIcons.Get(), d.OverflowTabs.Get(), d.CompressOverflow.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		var b strings.Builder
		if index == 0 && (d.OverflowTabs.Get() || d.CompressOverflow.Get()) {
			b.WriteString("// Supply enough pages to overflow the strip; this example uses 20.\n")
		}

		b.WriteString(`// model.Pages holds pages with stable IDs and a Draft signal per editor.
// Bind the body to the latest page without replacing an existing editor.
descriptions := ui.NewMemoFunc(func() map[string]string {
    pages := model.Pages.Get()
    byID := make(map[string]string, len(pages))
    for _, page := range pages {
        byID[page.ID] = page.Description
    }
    return byID
}, nil)
type editorKey struct {
    id string
    draft *ui.Signal[string]
}
content := make(map[editorKey]func())
items := func() []tabs.Item {
    pages := model.Pages.Get()
    items := make([]tabs.Item, len(pages))
    next := make(map[editorKey]func(), len(pages))
    for i, page := range pages {
        key := editorKey{page.ID, page.Draft}
        build := content[key]
        if build == nil {
            build = func() {
                ui.Text(func() string { return descriptions.Get()[key.id] })
`)
		fmt.Fprintf(&b, "                input.Input(key.draft, input.Options{Label: prop.Str(%q), Placeholder: prop.Str(%q)}).Style(style.Width(style.Fill))\n", tabsCopy(language, "Draft"), tabsCopy(language, "DraftHint"))
		b.WriteString(`            }
        }
        next[key] = build
        items[i] = tabs.Item{
            ID: page.ID, Label: page.Label, Content: build,
`)
		if d.DisableLast.Get() {
			b.WriteString("            Disabled: i == len(pages)-1,\n")
		}
		if index == 1 || index == 2 || (index == 0 && d.CompressOverflow.Get()) {
			b.WriteString("            Closable: true,\n")
		}
		b.WriteString("        }\n")
		if index == 2 || (index == 0 && (d.ShowIcons.Get() || d.CompressOverflow.Get())) {
			b.WriteString("        items[i].Icon = page.Icon\n")
		}
		if index == 0 && d.CompressOverflow.Get() {
			b.WriteString("        items[i].Subtitle = \"workspace/\" + page.ID\n")
		}
		if index == 0 && d.Notice.Get() {
			fmt.Fprintf(&b, "        if page.ID == \"plan\" { items[i].Attention = %q }\n", tabsCopy(language, "PlanNotice"))
		}
		b.WriteString("    }\n    content = next\n    return items\n}\n")
		fmt.Fprintf(&b, "options := tabs.Options{Label: %q, Disabled: %t}\n", tabsCopy(language, "Navigation"), d.Disabled.Get())
		switch index {
		case 0:
			if d.CustomAccent.Get() {
				b.WriteString("tokens := theme.TokensOf()\noptions.AccentFunc = func() style.Color { return tokens.Get().Brand.Primary }\n")
			}
			if d.CompressOverflow.Get() {
				b.WriteString("options.Variant = tabs.Deck\noptions.Overflow = tabs.TabOverflowCompress\noptions.Compact = true\noptions.MaxTabWidth = 200\noptions.OnClose = model.RequestClose\noptions.OnAdd = model.AddPage\noptions.Search = &tabs.TabSearchOptions{EnableShortcut: true, ShortcutHint: \"Ctrl+Shift+A\", RecentlyClosedFunc: model.RecentlyClosed, OnRestoreClosed: model.RestoreClosed}\n")
			}
		case 1:
			b.WriteString("options.Variant = tabs.Card\noptions.OnClose = model.RequestClose // Host removes an approved page by original ID.\noptions.OnAdd = model.AddPage // Host appends a fresh ID and selects it.\n")
		case 2:
			fmt.Fprintf(&b, "options.Variant = tabs.Deck\noptions.ReduceMotion = %t\noptions.OnClose = model.RequestClose // Host removes an approved page by original ID.\noptions.OnAdd = model.AddPage // Host appends a fresh ID and selects it.\noptions.OnReorder = model.MovePage // Host moves page ID to toIndex, keeping drafts and undo.\n", d.ReduceMotion.Get())
		case 3:
			variantName := "tabs.Plucked"
			if d.CompareLine.Get() {
				variantName = "tabs.Line"
			}
			fmt.Fprintf(&b, "options.Variant = %s\noptions.ReduceMotion = %t\n", variantName, d.ReduceMotion.Get())
			if d.CustomAccent.Get() {
				b.WriteString("tokens := theme.TokensOf()\noptions.AccentFunc = func() style.Color { return tokens.Get().Brand.Primary }\n")
			}
		}
		b.WriteString("tabs.Tabs(model.SelectedID, items, options)")
		if index == 0 && d.Notice.Get() {
			b.WriteString("\n// On the UI thread, host actions may update item.Attention without switching.\n// model.SelectedID.Set(\"plan\") // Explicitly reveal the existing plan page.")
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
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(640)).Children(func() { renderTabs(index, d, false) })
			},
			Settings: func() {
				c := ui.Current()
				label := func(key string) func() string {
					return func() string { return tabsCopy(c.Locale(), key) }
				}
				ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceControl)).Children(func() {
					ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
						checkbox.Checkbox(d.Disabled, checkbox.Options{LabelFunc: label("Disabled")})
						checkbox.Checkbox(d.DisableLast, checkbox.Options{LabelFunc: label("DisableLast")})
						if index == 0 {
							checkbox.Checkbox(d.ShowIcons, checkbox.Options{LabelFunc: label("ShowIcons")})
							checkbox.Checkbox(d.CustomAccent, checkbox.Options{LabelFunc: label("CustomAccent")})
							checkbox.Checkbox(d.OverflowTabs, checkbox.Options{
								LabelFunc: label("OverflowTabs"),
							}).OnChange(func() {
								d.syncBasicOverflow()
							})
							checkbox.Checkbox(d.CompressOverflow, checkbox.Options{
								LabelFunc: label("CompressOverflow"),
							}).OnChange(func() {
								if d.CompressOverflow.Peek() {
									d.OverflowTabs.Set(true)
								}
								d.syncBasicOverflow()
							})
						}
						if index == 2 || index == 3 {
							checkbox.Checkbox(d.ReduceMotion, checkbox.Options{LabelFunc: label("ReduceMotion")})
						}
						if index == 3 {
							checkbox.Checkbox(d.CompareLine, checkbox.Options{LabelFunc: label("CompareLine")})
							checkbox.Checkbox(d.CustomAccent, checkbox.Options{LabelFunc: label("CustomAccent")})
						}
					})
					if index == 0 {
						ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
							button.Button(label("MarkPlan"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(setFlag(d.Notice, true))
							button.Button(label("OpenPlan"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.Selected.Set("plan"); d.Notice.Set(false) })
							button.Button(label("ClearNotice"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(setFlag(d.Notice, false))
						})
					}
					if index == 2 {
						ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
							button.Button(label("ResetOrder"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.resetOrder(index) })
						})
					}
				})
			},
		}},
		BuildCode: func() string { return tabsCode(index, d, s.locale) },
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
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.tabsSections(index), d.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.tabsSections(index) },
	}
}
