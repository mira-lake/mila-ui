package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

type sidebarSectionCodeKey struct {
	extended  bool
	language  string
	label     string
	withIcons bool
	height    int
}

type sidebarExample struct {
	Selected                string
	Basic, Reading, Buttons bool
	Changes                 int
	WithIcons               bool
	code                    exampleCodeCache[sidebarSectionCodeKey]
}

var sidebarTreeIDs = []string{"navigation-nested", "navigation-accordion", "navigation-decorated", "navigation-scroll", "session-sidebar"}

func sidebarTreeIndex(id string) int { return slices.Index(sidebarTreeIDs, id) }
func navCopy(lang, key string) string {
	return galleryText(lang, "navDemo"+strings.ReplaceAll(key, "-", "_"))
}

type sidebarTreeCodeKey struct {
	index    int
	language string
	disabled bool
}

type sidebarTreeDemo struct {
	Nodes                    []mila.SidebarNode
	Selected, Last, language string
	Disabled                 bool
	Menus                    map[string]*mila.ObjectMenuState
	labels                   map[string]string
	code                     exampleCodeCache[sidebarTreeCodeKey]
}

type sidebarDemo struct {
	sidebarExample
	Text            sidebarExample
	Forms, Previews [5]sidebarTreeDemo
}

func newSidebarDemo() sidebarDemo {
	var d sidebarDemo
	for i := range d.Forms {
		d.Forms[i] = newSidebarTreeDemo(i)
		d.Previews[i] = newSidebarTreeDemo(i)
	}
	return d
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
	out := make([]*ui.SVG, len(paths))
	for i, path := range paths {
		out[i] = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">` + path + `</svg>`))
	}
	return out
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

func sidebarNodesAndOptions(d *sidebarExample, extended bool, lang ...string) ([]mila.SidebarNode, mila.SidebarOptions) {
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
	nodes := []mila.SidebarNode{
		{ID: "overview", Label: galleryText(language, "sidebarOptions02"), Icon: icon(0)},
		{ID: "basic", Label: galleryText(language, "sidebarOptions03"), Section: true, Open: &d.Basic, Children: []mila.SidebarNode{
			{ID: "actions", Label: galleryText(language, "sidebarOptions04"), Section: true, Open: &d.Buttons, Children: []mila.SidebarNode{
				{ID: "buttons", Label: galleryText(language, "sidebarOptions05"), Icon: icon(1)},
				{ID: "fields", Label: galleryText(language, "sidebarOptions06"), Icon: icon(2)},
			}},
		}},
	}
	if extended {
		nodes = append(nodes, mila.SidebarNode{
			ID: "reading", Label: galleryText(language, "sidebarOptions07"), Section: true, Open: &d.Reading,
			Children: []mila.SidebarNode{
				{ID: "markdown", Label: galleryText(language, "sidebarOptions08"), Icon: icon(3)},
				{ID: "code", Label: galleryText(language, "sidebarOptions09"), Icon: icon(4)},
			},
		})
	}
	o := mila.SidebarOptions{
		Label:         galleryText(language, "sidebarOptions01"),
		SelectedID:    d.Selected,
		SelectOnFocus: true,
		OnSelect: func(id string) {
			d.Selected = id
			d.Changes++
		},
	}
	return nodes, o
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
			nodes, o := sidebarNodesAndOptions(d, withIcons, c.Locale())
			o.Label = label
			if withIcons {
				ui.Text(c, galleryText(c.Locale(), "sidebarSections05")).FontSize(mila.FontBody).TextColor(mila.Colors(s.Dark).Secondary)
			}
			code := d.code.get(sidebarSectionCodeKey{withIcons, c.Locale(), label, d.WithIcons, height}, func() string {
				return sidebarCode(nodes, o, height)
			})
			example := documentExampleOptions{ID: "sidebar-" + id, Label: title, Code: code, Preview: func() {
				ui.Column(c).FillWidth().AlignItems(ui.Center).Children(func() {
					mila.Sidebar(c, nodes, o).Background(c.Theme().Background).Padding(20, 12).
						Width(min(float32(280), max(float32(0), width-48))).Height(float32(height))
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
			for _, row := range [][2]string{
				{"Tab / Shift+Tab", galleryText(c.Locale(), "sidebarSections11")},
				{"↑ / ↓", galleryText(c.Locale(), "sidebarSections12")},
				{"← / →", galleryText(c.Locale(), "sidebarSections14")},
				{"Home / End", galleryText(c.Locale(), "sidebarSections13")},
			} {
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, row[0]).FontSize(mila.FontBody).FontWeight(600)
					ui.Text(c, row[1]).FontSize(mila.FontBody).TextColor(mila.Colors(s.Dark).Secondary)
				})
			}
		}},
		{ID: "api", Title: "API", Body: func(c *ui.Context, width float32) {
			ui.Text(c, "Sidebar(c, nodes, options) ui.Element").Font("monospace").FontSize(13).Selectable()
			for _, row := range [][2]string{
				{"nodes · []SidebarNode", galleryText(c.Locale(), "sidebarSections16")},
				{"SidebarOptions", galleryText(c.Locale(), "sidebarSections18")},
				{"SelectOnFocus · bool", galleryText(c.Locale(), "sidebarSections15")},
				{"StyleNavigationRow", galleryText(c.Locale(), "sidebarSections17")},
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

// The preview and its usage share the same node data. Demo settings and
// observation counters are deliberately absent from the component usage.
func sidebarCode(nodes []mila.SidebarNode, o mila.SidebarOptions, height int) string {
	var out strings.Builder
	out.WriteString("// Retain model.Nodes ([]mila.SidebarNode) and selectedID with this window.\n")
	out.WriteString("// availableWidth is the actual container width.\n")
	if len(nodes) > 0 && nodes[0].Icon != nil {
		out.WriteString("// icons contains the host's loaded SVG assets.\n")
	}
	out.WriteString("if model.Nodes == nil {\n    model.Nodes = []mila.SidebarNode{\n")
	var writeNode func(mila.SidebarNode, int)
	writeNode = func(n mila.SidebarNode, depth int) {
		indent := strings.Repeat("    ", depth)
		fmt.Fprintf(&out, "%s{ID: %q, Label: %q", indent, n.ID, n.Label)
		if n.Section {
			out.WriteString(", Section: true, Expanded: true")
		}
		if n.Icon != nil {
			fmt.Fprintf(&out, ", Icon: icons[%q]", n.ID)
		}
		if n.Children != nil {
			out.WriteString(", Children: []mila.SidebarNode{\n")
			for _, child := range n.Children {
				writeNode(child, depth+1)
			}
			fmt.Fprintf(&out, "%s}", indent)
		}
		out.WriteString("},\n")
	}
	for _, n := range nodes {
		writeNode(n, 2)
	}
	out.WriteString("    }\n}\n")
	fmt.Fprintf(&out, "mila.Sidebar(c, model.Nodes, mila.SidebarOptions{\n    Label: %q,\n    SelectedID: selectedID,\n    SelectOnFocus: true,\n    OnSelect: navigate, // optional host action\n}).Background(c.Theme().Background).Padding(20, 12).Width(min(float32(280), availableWidth)).Height(%d)", o.Label, height)
	return out.String()
}

func sidebarCatalogEntry(index int, id, name string, withIcons bool) CatalogEntry {
	return CatalogEntry{
		Index: index, ID: id, Name: name, ShortName: name,
		NavigationGroup: "基础控件", NavigationModule: "侧边栏", Category: "导航与组织",
		Purpose: galleryText("zh-Hans", "sidebarCatalogEntry01"),
		Doc:     "docs/sidebar.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render:   func(s *State, c *ui.Context, d demoSize) { s.sidebar(c, d.ContentWidth, withIcons) },
		sections: func(s *State) []documentSection { return s.sidebarSections(withIcons) },
	}
}

func newSidebarTreeDemo(index int) sidebarTreeDemo {
	d := sidebarTreeDemo{Selected: "buttons", Menus: map[string]*mila.ObjectMenuState{}}
	d.Nodes = []mila.SidebarNode{
		{ID: "overview", Icon: icons.LayoutDashboard()},
		{ID: "components", Icon: icons.Boxes(), Expanded: true, Children: []mila.SidebarNode{
			{ID: "actions", Icon: icons.MousePointer(), Expanded: true, Children: []mila.SidebarNode{{ID: "buttons"}, {ID: "menus"}}},
			{ID: "inputs", Icon: icons.TextCursorInput(), Children: []mila.SidebarNode{{ID: "fields"}, {ID: "selects"}}},
		}},
		{ID: "resources", Icon: icons.Folder(), Children: []mila.SidebarNode{{ID: "files"}, {ID: "archive", Disabled: true}}},
	}
	if index == 2 {
		d.Nodes[0].Badge = "12"
		d.Nodes[1].Children[0].Children[1].Status = "new"
		d.Nodes[2].Children = append(d.Nodes[2].Children, mila.SidebarNode{ID: "trash", Danger: true})
	}
	if index == 3 {
		for i := 0; i < 24; i++ {
			d.Nodes = append(d.Nodes, mila.SidebarNode{ID: fmt.Sprintf("resource-%02d", i+1), Icon: icons.FileText()})
		}
	}
	if index == 4 {
		d.Selected = "session-ui"
		d.Nodes = []mila.SidebarNode{
			{ID: "project-workbench", Icon: icons.Folder(), Badge: "3", Expanded: true, Children: []mila.SidebarNode{
				{ID: "session-ui", Icon: icons.Bot(), Status: "active"},
				{ID: "session-review", Icon: icons.Bot(), Status: "unread"},
				{ID: "session-plan", Icon: icons.Bot()},
			}},
			{ID: "project-runtime", Icon: icons.Folder(), Badge: "2", Expanded: true, Children: []mila.SidebarNode{
				{ID: "session-build", Icon: icons.Bot(), Status: "running"},
				{ID: "session-tests", Icon: icons.Bot()},
			}},
			{ID: "project-empty", Icon: icons.Folder(), Badge: "0", Expanded: true, Children: []mila.SidebarNode{}},
		}
	}
	return d
}

func (d *sidebarTreeDemo) localize(language string) {
	language = exampleLocale([]string{language})
	if d.language == language {
		return
	}
	d.language = language
	d.labels = make(map[string]string)
	var walk func([]mila.SidebarNode)
	walk = func(nodes []mila.SidebarNode) {
		for i := range nodes {
			n := &nodes[i]
			n.Label = navCopy(language, n.ID)
			if strings.HasPrefix(n.ID, "resource-") {
				n.Label = navCopy(language, "Resource") + " " + strings.TrimPrefix(n.ID, "resource-")
			}
			if n.Status != "" {
				switch n.ID {
				case "menus":
					n.Status = navCopy(language, "New")
				case "session-ui":
					n.Status = navCopy(language, "Updated")
				case "session-review":
					n.Status = navCopy(language, "Unread")
				case "session-build":
					n.Status = navCopy(language, "Running")
				}
			}
			d.labels[n.ID] = n.Label
			walk(n.Children)
		}
	}
	walk(d.Nodes)
}

func (d *sidebarTreeDemo) trailing(c *ui.Context, id string, row ui.Element) {
	language := c.Locale()
	if strings.HasPrefix(id, "project-") {
		c.Key("create")
		mila.Button(c, navCopy(language, "Create"), mila.ButtonOptions{Icon: icons.Plus(), Style: mila.ButtonStyle{IconOnly: true, Variant: mila.Quiet, Size: mila.Small}}).
			Label(navCopy(language, "Create") + " · " + d.labels[id]).OnClick(func() { d.Last = "create · " + id })
	}
	if d.Menus[id] == nil {
		d.Menus[id] = new(mila.ObjectMenuState)
	}
	c.Key("actions")
	actions := []mila.ObjectAction{
		{ID: "rename", Label: navCopy(language, "Rename"), Invoke: func(original string) { d.Last = "rename · " + original }},
		{ID: "pin", Label: navCopy(language, "Pin"), Invoke: func(original string) { d.Last = "pin · " + original }},
		{ID: "delete", Label: navCopy(language, "Delete"), Section: 1, Danger: true, ConfirmLabel: navCopy(language, "ConfirmDelete"), Invoke: func(original string) { d.Last = "delete · " + original }},
	}
	mila.ObjectMenu(c, d.Menus[id], mila.ObjectMenuOptions{
		ObjectID: id, Title: d.labels[id],
		TriggerLabel: navCopy(language, "Actions") + " · " + d.labels[id],
		CancelLabel:  navCopy(language, "Cancel"),
		Actions:      actions,
	}, row)
}

func renderSidebarTree(c *ui.Context, index int, d *sidebarTreeDemo, compact bool) {
	d.localize(c.Locale())
	o := mila.SidebarOptions{
		Label: navCopy(c.Locale(), "Label"), SelectedID: d.Selected,
		Disabled: d.Disabled, Accordion: index == 1,
		OnSelect: func(id string) { d.Selected = id; d.Last = "view · " + id },
	}
	height := float32(360)
	if index == 4 {
		height = 576
		o.Trailing = d.trailing
		if !compact {
			o.Header = func(c *ui.Context) {
				ui.Column(c).FillWidth().Gap(8).Padding(8).Children(func() {
					ui.Text(c, "mila workbench").FontSize(20).FontWeight(600)
					ui.Text(c, navCopy(c.Locale(), "LocalSample")).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
					ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
						ui.Text(c, navCopy(c.Locale(), "Projects")).Grow(1).FontSize(mila.FontCaption)
						mila.Button(c, navCopy(c.Locale(), "NewProject"), mila.ButtonOptions{Icon: icons.Plus(), Style: mila.ButtonStyle{IconOnly: true, Variant: mila.Quiet, Size: mila.Small}}).OnClick(func() { d.Last = "new-project" })
					})
				})
			}
			o.Footer = func(c *ui.Context) {
				ui.Column(c).FillWidth().Gap(8).Padding(8).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border).Children(func() {
					mila.Button(c, navCopy(c.Locale(), "Archive"), mila.ButtonOptions{Icon: icons.Archive(), Style: mila.ButtonStyle{Variant: mila.Quiet}}).OnClick(func() { d.Last = "archive" })
					ui.Text(c, navCopy(c.Locale(), "Account")).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
				})
			}
		}
	}
	if compact {
		height = 148
	}
	c.Key("navigation")
	mila.Sidebar(c, d.Nodes, o).Width(320).MaxWidthPercent(100).Height(height)
}

func sidebarTreeCode(index int, d *sidebarTreeDemo, language string) string {
	language = exampleLocale([]string{language})
	return d.code.get(sidebarTreeCodeKey{index, language, d.Disabled}, func() string {
		var b strings.Builder
		b.WriteString("// Retain model.Nodes ([]mila.SidebarNode) with this original window;\n// initialize once so Expanded values persist across builds.\nif model.Nodes == nil {\n    model.Nodes = []mila.SidebarNode{\n")
		var nodes func([]mila.SidebarNode, int)
		nodes = func(items []mila.SidebarNode, depth int) {
			for _, n := range items {
				pad := strings.Repeat("    ", depth)
				fmt.Fprintf(&b, "%s{ID: %q, Label: %q, Badge: %q, Status: %q, Expanded: %t, Disabled: %t, Danger: %t", pad, n.ID, n.Label, n.Badge, n.Status, n.Expanded, n.Disabled, n.Danger)
				if n.Icon != nil {
					name := sidebarTreeIconName(n.ID)
					fmt.Fprintf(&b, ", Icon: icons.%s()", name)
				}
				if n.Children != nil {
					b.WriteString(", Children: []mila.SidebarNode{\n")
					nodes(n.Children, depth+1)
					b.WriteString(pad + "}")
				}
				b.WriteString("},\n")
			}
		}
		initial := newSidebarTreeDemo(index)
		initial.localize(language)
		nodes(initial.Nodes, 2)
		b.WriteString("    }\n}\n\n")
		if index == 4 {
			sidebarSlotCode(&b, language)
		}
		b.WriteString("// View: selectedID is the host's current destination, not keyboard focus.\n")
		fmt.Fprintf(&b, "mila.Sidebar(c, model.Nodes, mila.SidebarOptions{\n    Label: %q, SelectedID: selectedID, Disabled: %t, Accordion: %t,\n    OnSelect: navigateOriginalDestination,\n", navCopy(language, "Label"), d.Disabled, index == 1)
		if index == 4 {
			b.WriteString("    Header: buildProjectHeader, Footer: buildAccountFooter,\n    Trailing: buildOriginalObjectActions,\n")
		}
		b.WriteString("}).Width(320).MaxWidthPercent(100).Height(")
		if index == 4 {
			b.WriteString("576")
		} else {
			b.WriteString("360")
		}
		b.WriteString(")\n")
		if index == 4 {
			b.WriteString("\n// Slots build real UI immediately; never retain row or Context.\n// func buildOriginalObjectActions(c *ui.Context, id string, row ui.Element) {\n//     // Key menu state by the original ID. Opening it does not navigate.\n//     mila.ObjectMenu(c, menus[id], optionsForOriginal(id), row) // button + context, one owner\n// }\n// Snapshot updates run on the original UI thread; preserve expansion by ID.\n")
		}
		return b.String()
	})
}

func (s *State) sidebarTreeSections(index int) []documentSection {
	d := &s.Sidebar.Forms[index]
	return []documentSection{
		{ID: "usage", Title: navCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			var feedback func()
			if d.Last != "" {
				feedback = func() { ui.Text(c, navCopy(c.Locale(), "Intent")+" · "+d.Last).FontSize(mila.FontCaption) }
			}
			s.documentExample(c, documentExampleOptions{
				ID: "usage", Label: navCopy(c.Locale(), "Usage"),
				Code:     sidebarTreeCode(index, d, c.Locale()),
				Preview:  func() { renderSidebarTree(c, index, d, false) },
				Settings: func() { mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: navCopy(c.Locale(), "Disabled")}) },
				Feedback: feedback,
			})
		}},
		{ID: "contract", Title: navCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, navCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
		}},
	}
}

func sidebarTreeCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	group, module := "基础控件", "侧边栏"
	if index == 4 {
		group, module = "场景组合", "项目与会话导航"
	}
	return CatalogEntry{
		Index: 182 + index, ID: id,
		Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"),
		Purpose:         galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup: group, NavigationModule: module, Category: "导航与组织",
		Doc: "docs/sidebar.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.sidebarTreeSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.sidebarTreeSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}

func sidebarTreeIconName(id string) string {
	switch id {
	case "overview":
		return "LayoutDashboard"
	case "components":
		return "Boxes"
	case "actions":
		return "MousePointer"
	case "inputs":
		return "TextCursorInput"
	case "resources":
		return "Folder"
	}
	if strings.HasPrefix(id, "project-") {
		return "Folder"
	}
	if strings.HasPrefix(id, "session-") {
		return "Bot"
	}
	return "FileText"
}

func sidebarSlotCode(b *strings.Builder, language string) {
	b.WriteString(`// Retain menu owners and label index with this window; use the same object for button/context.
if model.Menus == nil {
    model.Menus = map[string]*mila.ObjectMenuState{}
}
if model.Labels == nil {
    model.Labels = map[string]string{}
    var collectLabels func([]mila.SidebarNode)
    collectLabels = func(nodes []mila.SidebarNode) {
        for _, node := range nodes { model.Labels[node.ID] = node.Label; collectLabels(node.Children) }
    }
    collectLabels(model.Nodes)
}
buildOriginalObjectActions := func(c *ui.Context, id string, row ui.Element) {
    if strings.HasPrefix(id, "project-") {
        c.Key("create")
`)
	fmt.Fprintf(b, "        mila.Button(c, %q, mila.ButtonOptions{Icon: icons.Plus(), Style: mila.ButtonStyle{IconOnly: true, Variant: mila.Quiet, Size: mila.Small}}).Label(%q + model.Labels[id]).OnClick(func() { requestOriginalObject(id, \"create\") })\n    }\n", navCopy(language, "Create"), navCopy(language, "Create")+" · ")
	b.WriteString("    if model.Menus[id] == nil { model.Menus[id] = new(mila.ObjectMenuState) }\n    c.Key(\"actions\")\n    mila.ObjectMenu(c, model.Menus[id], mila.ObjectMenuOptions{ObjectID: id, Title: model.Labels[id],\n")
	fmt.Fprintf(b, "        TriggerLabel: %q + model.Labels[id], CancelLabel: %q,\n        Actions: []mila.ObjectAction{\n", navCopy(language, "Actions")+" · ", navCopy(language, "Cancel"))
	for _, spec := range []struct {
		id, key string
		section int
	}{{"rename", "Rename", 0}, {"pin", "Pin", 0}, {"delete", "Delete", 1}} {
		fmt.Fprintf(b, "            {ID: %q, Label: %q, Section: %d, ", spec.id, navCopy(language, spec.key), spec.section)
		if spec.id == "delete" {
			fmt.Fprintf(b, "Danger: true, ConfirmLabel: %q, ", navCopy(language, "ConfirmDelete"))
		}
		fmt.Fprintf(b, "Invoke: func(original string) { requestOriginalObject(original, %q) }},\n", spec.id)
	}
	b.WriteString("        },\n    }, row)\n}\n")
	fmt.Fprintf(b, `buildProjectHeader := func(c *ui.Context) {
    ui.Column(c).FillWidth().Gap(8).Padding(8).Children(func() {
        ui.Text(c, "mila workbench").FontSize(20).FontWeight(600)
        ui.Text(c, %q).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
        ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
            ui.Text(c, %q).Grow(1).FontSize(mila.FontCaption)
            mila.Button(c, %q, mila.ButtonOptions{Icon: icons.Plus(), Style: mila.ButtonStyle{IconOnly: true, Variant: mila.Quiet, Size: mila.Small}}).OnClick(func() { requestOriginalObject("projects", "new-project") })
        })
    })
}
buildAccountFooter := func(c *ui.Context) {
    ui.Column(c).FillWidth().Gap(8).Padding(8).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border).Children(func() {
        mila.Button(c, %q, mila.ButtonOptions{Icon: icons.Archive(), Style: mila.ButtonStyle{Variant: mila.Quiet}}).OnClick(func() { requestOriginalObject("archive", "open") })
        ui.Text(c, %q).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
    })
}

`, navCopy(language, "LocalSample"), navCopy(language, "Projects"), navCopy(language, "NewProject"), navCopy(language, "Archive"), navCopy(language, "Account"))
}
