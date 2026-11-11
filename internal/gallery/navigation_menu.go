package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
	"slices"
	"strings"
)

var navigationMenuIDs = []string{"navigation-nested", "navigation-accordion", "navigation-decorated", "navigation-scroll", "session-sidebar"}

func navigationMenuIndex(id string) int { return slices.Index(navigationMenuIDs, id) }
func navCopy(lang, key string) string {
	return galleryText(lang, "navDemo"+strings.ReplaceAll(key, "-", "_"))
}

type navigationDemo struct {
	Nodes                    []mila.NavigationNode
	Selected, Last, language string
	Disabled                 bool
	Menus                    map[string]*mila.ObjectMenuState
	labels                   map[string]string
	code                     exampleCodeCache[navigationCodeKey]
}
type navigationCodeKey struct {
	index    int
	language string
	disabled bool
}
type navigationFamily struct{ Forms, Previews [5]navigationDemo }

func newNavigationDemo(index int) navigationDemo {
	d := navigationDemo{Selected: "buttons", Menus: map[string]*mila.ObjectMenuState{}}
	d.Nodes = []mila.NavigationNode{
		{ID: "overview", Icon: icons.LayoutDashboard()},
		{ID: "components", Icon: icons.Boxes(), Expanded: true, Children: []mila.NavigationNode{
			{ID: "actions", Icon: icons.MousePointer(), Expanded: true, Children: []mila.NavigationNode{{ID: "buttons"}, {ID: "menus"}}},
			{ID: "inputs", Icon: icons.TextCursorInput(), Children: []mila.NavigationNode{{ID: "fields"}, {ID: "selects"}}},
		}},
		{ID: "resources", Icon: icons.Folder(), Children: []mila.NavigationNode{{ID: "files"}, {ID: "archive", Disabled: true}}},
	}
	if index == 2 {
		d.Nodes[0].Badge = "12"
		d.Nodes[1].Children[0].Children[1].Status = "new"
		d.Nodes[2].Children = append(d.Nodes[2].Children, mila.NavigationNode{ID: "trash", Danger: true})
	}
	if index == 3 {
		for i := 0; i < 24; i++ {
			d.Nodes = append(d.Nodes, mila.NavigationNode{ID: fmt.Sprintf("resource-%02d", i+1), Icon: icons.FileText()})
		}
	}
	if index == 4 {
		d.Selected = "session-ui"
		d.Nodes = []mila.NavigationNode{
			{ID: "project-workbench", Icon: icons.Folder(), Badge: "3", Expanded: true, Children: []mila.NavigationNode{
				{ID: "session-ui", Icon: icons.Bot(), Status: "active"},
				{ID: "session-review", Icon: icons.Bot(), Status: "unread"},
				{ID: "session-plan", Icon: icons.Bot()},
			}},
			{ID: "project-runtime", Icon: icons.Folder(), Badge: "2", Expanded: true, Children: []mila.NavigationNode{
				{ID: "session-build", Icon: icons.Bot(), Status: "running"},
				{ID: "session-tests", Icon: icons.Bot()},
			}},
			{ID: "project-empty", Icon: icons.Folder(), Badge: "0", Expanded: true, Children: []mila.NavigationNode{}},
		}
	}
	return d
}
func newNavigationFamily() navigationFamily {
	var f navigationFamily
	for i := range f.Forms {
		f.Forms[i] = newNavigationDemo(i)
		f.Previews[i] = newNavigationDemo(i)
	}
	return f
}
func (d *navigationDemo) localize(language string) {
	language = exampleLocale([]string{language})
	if d.language == language {
		return
	}
	d.language = language
	d.labels = make(map[string]string)
	var walk func([]mila.NavigationNode)
	walk = func(nodes []mila.NavigationNode) {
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
func (d *navigationDemo) trailing(c *ui.Context, id string, row ui.Element) {
	language := c.Locale()
	if strings.HasPrefix(id, "project-") {
		c.Key("create")
		mila.Button(c, navCopy(language, "Create"), mila.ButtonOptions{Icon: icons.Plus(), Style: mila.ButtonStyle{IconOnly: true, Variant: mila.Quiet, Size: mila.Small}}).Label(navCopy(language, "Create") + " · " + d.labels[id]).OnClick(func() { d.Last = "create · " + id })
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
	mila.ObjectMenu(c, d.Menus[id], mila.ObjectMenuOptions{ObjectID: id, Title: d.labels[id], TriggerLabel: navCopy(language, "Actions") + " · " + d.labels[id], CancelLabel: navCopy(language, "Cancel"), Actions: actions}, row)
}
func renderNavigationMenu(c *ui.Context, index int, d *navigationDemo, compact bool) {
	d.localize(c.Locale())
	o := mila.NavigationMenuOptions{Label: navCopy(c.Locale(), "Label"), SelectedID: d.Selected, Disabled: d.Disabled, Accordion: index == 1, OnSelect: func(id string) { d.Selected = id; d.Last = "view · " + id }}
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
		height = 152
	}
	c.Key("navigation")
	mila.NavigationMenu(c, d.Nodes, o).Width(320).MaxWidthPercent(100).Height(height)
}
func navigationMenuCode(index int, d *navigationDemo, language string) string {
	d.localize(language)
	return d.code.get(navigationCodeKey{index, language, d.Disabled}, func() string {
		var b strings.Builder
		b.WriteString("// Retain model.Nodes ([]mila.NavigationNode) with this original window;\n// initialize once so Expanded values persist across builds.\nif model.Nodes == nil {\n    model.Nodes = []mila.NavigationNode{\n")
		var nodes func([]mila.NavigationNode, int)
		nodes = func(items []mila.NavigationNode, depth int) {
			for _, n := range items {
				pad := strings.Repeat("    ", depth)
				fmt.Fprintf(&b, "%s{ID: %q, Label: %q, Badge: %q, Status: %q, Expanded: %t, Disabled: %t, Danger: %t", pad, n.ID, n.Label, n.Badge, n.Status, n.Expanded, n.Disabled, n.Danger)
				if n.Icon != nil {
					name := navigationIconName(n.ID)
					fmt.Fprintf(&b, ", Icon: icons.%s()", name)
				}
				if n.Children != nil {
					b.WriteString(", Children: []mila.NavigationNode{\n")
					nodes(n.Children, depth+1)
					b.WriteString(pad + "}")
				}
				b.WriteString("},\n")
			}
		}
		// The initialization example is a fresh model; live expansion is retained by the host.
		initial := newNavigationDemo(index)
		initial.localize(language)
		nodes(initial.Nodes, 2)
		b.WriteString("    }\n}\n\n")
		if index == 4 {
			navigationSlotCode(&b, language)
		}
		b.WriteString("// View: selectedID is the host's current destination, not keyboard focus.\n")
		fmt.Fprintf(&b, "mila.NavigationMenu(c, model.Nodes, mila.NavigationMenuOptions{\n    Label: %q, SelectedID: selectedID, Disabled: %t, Accordion: %t,\n    OnSelect: navigateOriginalDestination,\n", navCopy(language, "Label"), d.Disabled, index == 1)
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
func (s *State) navigationMenuSections(index int) []documentSection {
	d := &s.NavigationMenus.Forms[index]
	return []documentSection{{ID: "usage", Title: navCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		var feedback func()
		if d.Last != "" {
			feedback = func() { ui.Text(c, navCopy(c.Locale(), "Intent")+" · "+d.Last).FontSize(mila.FontCaption) }
		}
		s.documentExample(c, documentExampleOptions{ID: "usage", Label: navCopy(c.Locale(), "Usage"), Code: navigationMenuCode(index, d, c.Locale()), Preview: func() { renderNavigationMenu(c, index, d, false) }, Settings: func() { mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: navCopy(c.Locale(), "Disabled")}) }, Feedback: feedback})
	}}, {ID: "contract", Title: navCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, navCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
	}}}
}
func navigationMenuCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	group, module := "基础控件", "导航菜单"
	if index == 4 {
		group, module = "场景组合", "项目与会话导航"
	}
	return CatalogEntry{Index: 182 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: group, NavigationModule: module, Category: "导航与组织", Doc: "docs/navigation-menu.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) []documentSection { return s.navigationMenuSections(index) }, render: func(s *State, c *ui.Context, d demoSize) {
		for _, section := range s.navigationMenuSections(index) {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(14).Children(func() {
				ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
				section.Body(c, d.ContentWidth)
			})
		}
	}}
}

func navigationIconName(id string) string {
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

// Slot source is derived only when this demo's configuration changes.
func navigationSlotCode(b *strings.Builder, language string) {
	b.WriteString(`// Retain menu owners and label index with this window; use the same object for button/context.
if model.Menus == nil {
    model.Menus = map[string]*mila.ObjectMenuState{}
}
if model.Labels == nil {
    model.Labels = map[string]string{}
    var collectLabels func([]mila.NavigationNode)
    collectLabels = func(nodes []mila.NavigationNode) {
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
    ui.Column(c).FillWidth().Gap(8).Padding(8).BorderWidth(1,0,0,0).BorderColor(c.Theme().Border).Children(func() {
        mila.Button(c, %q, mila.ButtonOptions{Icon: icons.Archive(), Style: mila.ButtonStyle{Variant: mila.Quiet}}).OnClick(func() { requestOriginalObject("archive", "view") })
        ui.Text(c, %q).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
    })
}

`, navCopy(language, "LocalSample"), navCopy(language, "Projects"), navCopy(language, "NewProject"), navCopy(language, "Archive"), navCopy(language, "Account"))
}
