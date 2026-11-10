package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type sidebarExample struct {
	Selected                string
	Basic, Reading, Buttons bool
	Changes                 int
	WithIcons               bool
}

type sidebarDemo struct {
	sidebarExample
	Text sidebarExample
}

// All glyphs share a 24-unit grid and one quiet line treatment.
var sidebarIcons = func() []*ui.SVG {
	paths := []string{
		`<rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/>`,
		`<rect x="3" y="6" width="18" height="12" rx="3"/><path d="m10 10 4 2-4 2z"/>`,
		`<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M7 10h10M7 14h5"/>`,
		`<path d="M12 5c-3-2-6-2-9-1v15c3-1 6-1 9 1 3-2 6-2 9-1V4c-3-1-6-1-9 1Z M12 5v15"/>`,
		`<path d="m8 7-5 5 5 5m8-10 5 5-5 5m-3-14-2 18"/>`,
	}
	icons := make([]*ui.SVG, len(paths))
	for i, path := range paths {
		icons[i] = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">` + path + `</svg>`))
	}
	return icons
}()

var sidebarHeadingIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M9 4v16M5.5 8h1M5.5 12h1M5.5 16h1"/></svg>`))

func (s *State) sidebar(c *ui.Context, width float32, withIcons bool) {
	for _, section := range s.sidebarSections(withIcons) {
		c.Key(section.ID)
		ui.Column(c).FillWidth().Gap(14).Children(func() {
			ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
			section.Body(c, width)
		})
	}
}

func sidebarOptions(d *sidebarExample, extended bool, lang ...string) mila.SidebarOptions {
	language := exampleLocale(lang)
	if d.Selected == "" {
		d.Selected, d.Basic, d.Reading, d.Buttons, d.WithIcons = "buttons", true, true, true, extended
	}
	icon := func(i int) *ui.SVG {
		if d.WithIcons {
			return sidebarIcons[i]
		}
		return nil
	}
	o := mila.SidebarOptions{
		Label: galleryText(language, "sidebarOptions01"),
		Items: []mila.SidebarEntry{{ID: "overview", Label: galleryText(language, "sidebarOptions02"), Icon: icon(0)}},
		Groups: []mila.SidebarGroup{{ID: "basic", Label: galleryText(language, "sidebarOptions03"), Open: &d.Basic, Groups: []mila.SidebarGroup{
			{ID: "actions", Label: galleryText(language, "sidebarOptions04"), Open: &d.Buttons, Entries: []mila.SidebarEntry{
				{ID: "buttons", Label: galleryText(language, "sidebarOptions05"), Icon: icon(1)},
				{ID: "fields", Label: galleryText(language, "sidebarOptions06"), Icon: icon(2)},
			}},
		}}},
		Select: func(string) { d.Changes++ },
	}
	if extended {
		o.Groups = append(o.Groups, mila.SidebarGroup{ID: "reading", Label: galleryText(language, "sidebarOptions07"), Open: &d.Reading, Entries: []mila.SidebarEntry{
			{ID: "markdown", Label: galleryText(language, "sidebarOptions08"), Icon: icon(3)},
			{ID: "code", Label: galleryText(language, "sidebarOptions09"), Icon: icon(4)},
		}})
	}
	return o
}

func (s *State) sidebarSections(withIcons bool) []documentSection {
	id, title, label, height := "basic", galleryText(s.locale, "sidebarSections01"), galleryText(s.locale, "sidebarSections02"), 352
	if withIcons {
		id, title, label, height = "icons", galleryText(s.locale, "sidebarSections03"), galleryText(s.locale, "sidebarSections04"), 480
	}
	sections := []documentSection{
		{ID: id, Title: title, Body: func(c *ui.Context, width float32) {
			d := &s.Sidebar.Text
			if withIcons {
				d = &s.Sidebar.sidebarExample
			}
			o := sidebarOptions(d, withIcons, c.Locale())
			o.Label = label
			if withIcons {
				ui.Text(c, galleryText(c.Locale(), "sidebarSections05")).FontSize(mila.FontBody).TextColor(mila.Colors(s.Dark).Secondary)
			}
			example := documentExampleOptions{ID: "sidebar-" + id, Label: title, Code: sidebarCode(o, height), Preview: func() {
				ui.Column(c).FillWidth().AlignItems(ui.Center).Children(func() {
					mila.Sidebar(c, &d.Selected, o).Width(min(float32(280), max(float32(0), width-48))).Height(float32(height))
				})
			}}
			if withIcons {
				example.Settings = func() {
					mila.Checkbox(c, &d.WithIcons, mila.CheckboxOptions{Label: galleryText(c.Locale(), "sidebarSections06")})
				}
			}
			s.documentExample(c, example)
		}},
		{ID: "selection", Title: galleryText(s.locale, "sidebarSections07"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, galleryText(c.Locale(), "sidebarSections08")).FontSize(mila.FontBody).LineHeight(1.6)
			ui.Text(c, galleryText(c.Locale(), "sidebarSections09")).FontSize(mila.FontBody).LineHeight(1.6)
		}},
		{ID: "keyboard", Title: galleryText(s.locale, "sidebarSections10"), Body: func(c *ui.Context, width float32) {
			for _, row := range [][2]string{{"Tab / Shift+Tab", galleryText(c.Locale(), "sidebarSections11")}, {"↑ / ↓", galleryText(c.Locale(), "sidebarSections12")}, {"Home / End", galleryText(c.Locale(), "sidebarSections13")}} {
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, row[0]).FontSize(mila.FontBody).FontWeight(600)
					ui.Text(c, row[1]).FontSize(mila.FontBody).TextColor(mila.Colors(s.Dark).Secondary)
				})
			}
			ui.Text(c, galleryText(c.Locale(), "sidebarSections14")).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
		}},
		{ID: "api", Title: "API", Body: func(c *ui.Context, width float32) {
			ui.Text(c, "Sidebar(c, selected, options) ui.Element").Font("monospace").FontSize(13).Selectable()
			for _, row := range [][2]string{
				{"selected · *string", galleryText(c.Locale(), "sidebarSections15")},
				{"SidebarEntry", galleryText(c.Locale(), "sidebarSections16")},
				{"SidebarGroup", galleryText(c.Locale(), "sidebarSections17")},
				{"SidebarOptions", galleryText(c.Locale(), "sidebarSections18")},
			} {
				ui.Column(c).FillWidth().Gap(6).Padding(12, 0).BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.4)).Children(func() {
					ui.Text(c, row[0]).Font("monospace").FontSize(13)
					ui.Text(c, row[1]).FontSize(mila.FontBody).LineHeight(1.5).TextColor(mila.Colors(s.Dark).Secondary)
				})
			}
		}},
	}
	return sections
}

// The preview and its usage share the same entry/group data. Demo settings and
// observation counters are deliberately absent from the component usage.
func sidebarCode(o mila.SidebarOptions, height int) string {
	var out strings.Builder
	out.WriteString("// Persistent host state: selected string; group-open bools.\n")
	out.WriteString("// availableWidth is the actual container width.\n")
	if o.Items[0].Icon != nil {
		out.WriteString("// icons contains the host's loaded SVG assets.\n")
	}
	fmt.Fprintf(&out, "mila.Sidebar(c, &selected, mila.SidebarOptions{\n    Label: %q,\n    Items: []mila.SidebarEntry{\n", o.Label)
	entry := func(e mila.SidebarEntry, depth int) {
		fmt.Fprintf(&out, "%s{ID: %q, Label: %q", strings.Repeat("    ", depth), e.ID, e.Label)
		if e.Icon != nil {
			fmt.Fprintf(&out, ", Icon: icons[%q]", e.ID)
		}
		out.WriteString("},\n")
	}
	for _, e := range o.Items {
		entry(e, 2)
	}
	out.WriteString("    },\n    Groups: []mila.SidebarGroup{\n")
	var group func(mila.SidebarGroup, int)
	group = func(g mila.SidebarGroup, depth int) {
		indent := strings.Repeat("    ", depth)
		fmt.Fprintf(&out, "%s{ID: %q, Label: %q", indent, g.ID, g.Label)
		if g.Icon != nil {
			fmt.Fprintf(&out, ", Icon: icons[%q]", g.ID)
		}
		if g.Open != nil {
			fmt.Fprintf(&out, ", Open: &%sOpen", g.ID)
		}
		out.WriteString(",\n")
		if len(g.Entries) > 0 {
			fmt.Fprintf(&out, "%s    Entries: []mila.SidebarEntry{\n", indent)
			for _, e := range g.Entries {
				entry(e, depth+2)
			}
			fmt.Fprintf(&out, "%s    },\n", indent)
		}
		if len(g.Groups) > 0 {
			fmt.Fprintf(&out, "%s    Groups: []mila.SidebarGroup{\n", indent)
			for _, child := range g.Groups {
				group(child, depth+2)
			}
			fmt.Fprintf(&out, "%s    },\n", indent)
		}
		fmt.Fprintf(&out, "%s},\n", indent)
	}
	for _, g := range o.Groups {
		group(g, 2)
	}
	fmt.Fprintf(&out, "    },\n    Select: navigate, // optional host action\n}).Width(min(float32(280), availableWidth)).Height(%d)", height)
	return out.String()
}

func sidebarCatalogEntry(index int, id, name string, withIcons bool) CatalogEntry {
	return CatalogEntry{Index: index, ID: id, Name: name, ShortName: name,
		NavigationGroup: "基础控件", NavigationModule: "分组侧栏", Category: "导航与组织",
		Purpose: galleryText("zh-Hans", "sidebarCatalogEntry01"),
		Doc:     "docs/sidebar.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render:   func(s *State, c *ui.Context, d demoSize) { s.sidebar(c, d.ContentWidth, withIcons) },
		sections: func(s *State) []documentSection { return s.sidebarSections(withIcons) },
	}
}
