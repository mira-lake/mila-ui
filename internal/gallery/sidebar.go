package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	sidebarIconTreeFormIndex = 8
	sidebarIconTreeCode      = "Sidebar-09"
	compactSidebarRowHeight  = 34
	compactSidebarGroupGap   = 6
)

var ordinarySidebarIDs = [...]string{
	"sidebar-navigation",
	"sidebar-icons",
	"navigation-nested",
	"navigation-accordion",
	"navigation-decorated",
	"navigation-scroll",
	"sidebar-collapsible",
	"sidebar-arrowless",
	"sidebar-icon-tree",
}

var sidebarFormIDs = append(ordinarySidebarIDs[:], projectNavigationID)

var sidebarFormIndices = [...]int{85, 95, 182, 183, 184, 185, 421, 422, 429, 423}

func sidebarIndex(id string) int { return slices.Index(sidebarFormIDs[:], id) }

func navCopy(lang, key string) string {
	return galleryText(lang, "navDemo"+strings.ReplaceAll(key, "-", "_"))
}

type sidebarCodeKey struct {
	index     int
	language  string
	disabled  bool
	withIcons bool
}

type sidebarForm struct {
	Nodes                    []sidebar.SidebarNode
	Scroll                   ui.ScrollState
	Selected, Last, language string
	Changes                  int
	Disabled, WithIcons      bool
	code                     exampleCodeCache[sidebarCodeKey]
}

type sidebarDemo struct {
	Forms, Modules, Previews [len(ordinarySidebarIDs)]sidebarForm
}

// sidebarExamples owns the fixtures for this window once a sidebar example is used.
func (s *State) sidebarExamples() *sidebarDemo {
	if s.sidebarForms == nil {
		demo := newSidebarDemo()
		s.sidebarForms = &demo
	}
	return s.sidebarForms
}

func newSidebarDemo() sidebarDemo {
	var d sidebarDemo
	for i := range d.Forms {
		d.Forms[i] = newSidebarForm(i)
		d.Modules[i] = newSidebarForm(i)
		d.Previews[i] = newSidebarForm(i)
	}
	return d
}

func newSidebarForm(index int) sidebarForm {
	d := sidebarForm{
		Selected:  "buttons",
		WithIcons: index != 0,
	}
	switch index {
	case 0, 1:
		d.Nodes = []sidebar.SidebarNode{
			{ID: "overview"},
			{ID: "basic", Section: true, Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "actions", Expanded: true, Children: []sidebar.SidebarNode{
					{ID: "buttons"},
					{ID: "fields"},
				}},
			}},
			{ID: "reading", Section: true, Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "markdown"},
				{ID: "code"},
			}},
		}
		d.syncIcons(index)
	case 3:
		d.Selected = "production"
		d.Nodes = []sidebar.SidebarNode{
			{ID: "overview", Icon: icons.LayoutDashboard()},
			{ID: "deployments", Icon: icons.GitBranch(), Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "production"},
				{ID: "preview"},
			}},
			{ID: "observability", Icon: icons.Activity(), Children: []sidebar.SidebarNode{
				{ID: "metrics"},
				{ID: "traces"},
			}},
			{ID: "storage", Icon: icons.Database(), Children: []sidebar.SidebarNode{
				{ID: "buckets"},
				{ID: "backups"},
			}},
			{ID: "security", Icon: icons.Shield(), Children: []sidebar.SidebarNode{
				{ID: "tokens"},
				{ID: "audit"},
			}},
		}
	case 4:
		d.Nodes = []sidebar.SidebarNode{
			{ID: "overview", Icon: icons.LayoutDashboard(), Badge: "12"},
			{ID: "components", Icon: icons.Boxes(), Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "buttons", Icon: icons.MousePointer()},
				{ID: "menus", Icon: icons.Layers(), Status: "new"},
				{ID: "inputs", Icon: icons.TextCursorInput()},
			}},
			{ID: "resources", Icon: icons.Folder(), Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "files", Icon: icons.FileText()},
				{ID: "archive", Icon: icons.Archive(), Disabled: true},
				{ID: "trash", Icon: icons.Trash(), Danger: true},
			}},
		}
	case 5:
		d.Nodes = []sidebar.SidebarNode{
			{ID: "overview", Icon: icons.LayoutDashboard()},
			{ID: "components", Icon: icons.Boxes(), Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "buttons"},
				{ID: "fields"},
				{ID: "menus"},
				{ID: "selects"},
			}},
			{ID: "deployments", Icon: icons.GitBranch(), Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "production"},
				{ID: "preview"},
			}},
			{ID: "observability", Icon: icons.Activity(), Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "metrics"},
				{ID: "traces"},
			}},
			{ID: "storage", Icon: icons.Database(), Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "buckets"},
				{ID: "backups"},
			}},
			{ID: "security", Icon: icons.Shield(), Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "tokens"},
				{ID: "audit"},
			}},
			{ID: "resources", Icon: icons.Folder(), Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "files"},
				{ID: "archive", Disabled: true},
			}},
		}
	case 6, 7:
		d.WithIcons = true
		d.Nodes = []sidebar.SidebarNode{
			{ID: "overview", Icon: icons.LayoutDashboard()},
			{ID: "components", Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "buttons", Icon: icons.MousePointer()}, {ID: "fields", Icon: icons.TextCursorInput()},
			}},
			{ID: "resources", Children: []sidebar.SidebarNode{
				{ID: "files", Icon: icons.FileText()}, {ID: "archive", Icon: icons.Archive(), Disabled: true},
			}},
		}
	case sidebarIconTreeFormIndex:
		d.Nodes = []sidebar.SidebarNode{
			{ID: "components", Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "buttons", Icon: icons.MousePointer()},
				{ID: "fields", Icon: icons.TextCursorInput()},
			}},
			{ID: "resources", Children: []sidebar.SidebarNode{
				{ID: "files", Icon: icons.FileText()},
				{ID: "guides", Icon: icons.BookOpen()},
			}},
		}
	case projectNavigationFormIndex:
		return newProjectNavigationSidebar()
	default:
		d.Nodes = []sidebar.SidebarNode{
			{ID: "overview", Icon: icons.LayoutDashboard()},
			{ID: "components", Icon: icons.Boxes(), Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "actions", Icon: icons.MousePointer(), Expanded: true, Children: []sidebar.SidebarNode{{ID: "buttons"}, {ID: "menus"}}},
				{ID: "inputs", Icon: icons.TextCursorInput(), Children: []sidebar.SidebarNode{{ID: "fields"}, {ID: "selects"}}},
			}},
			{ID: "resources", Icon: icons.Folder(), Children: []sidebar.SidebarNode{{ID: "files"}, {ID: "archive", Disabled: true}}},
		}
	}
	return d
}

func (d *sidebarForm) syncIcons(index int) {
	if index > 1 {
		return
	}
	var walk func([]sidebar.SidebarNode)
	walk = func(items []sidebar.SidebarNode) {
		for i := range items {
			n := &items[i]
			if d.WithIcons && !n.Section {
				n.Icon = sidebarNodeIcon(index, n.ID)
			} else {
				n.Icon = nil
			}
			walk(n.Children)
		}
	}
	walk(d.Nodes)
}

func sidebarNodeIcon(index int, id string) *ui.SVG {
	if index <= 1 {
		switch id {
		case "overview":
			return icons.LayoutGrid()
		case "actions":
			return icons.MousePointerClick()
		case "buttons":
			return icons.Type()
		case "fields":
			return icons.Layers()
		case "markdown":
			return icons.BookOpen()
		case "code":
			return icons.Code()
		}
		return nil
	}
	switch id {
	case "overview":
		return icons.LayoutDashboard()
	case "components":
		return icons.Boxes()
	case "actions", "buttons":
		return icons.MousePointer()
	case "menus":
		return icons.Layers()
	case "inputs":
		return icons.TextCursorInput()
	case "deployments":
		return icons.GitBranch()
	case "observability":
		return icons.Activity()
	case "storage":
		return icons.Database()
	case "security":
		return icons.Shield()
	case "resources":
		return icons.Folder()
	case "archive":
		return icons.Archive()
	case "trash":
		return icons.Trash()
	default:
		if strings.HasPrefix(id, "resource-") {
			return icons.FileText()
		}
		return nil
	}
}

func sidebarNodeIconExpr(index int, id string) string {
	if index <= 1 {
		switch id {
		case "overview":
			return "LayoutGrid"
		case "actions":
			return "MousePointerClick"
		case "buttons":
			return "Type"
		case "fields":
			return "Layers"
		case "markdown":
			return "BookOpen"
		case "code":
			return "Code"
		}
		return "FileText"
	}
	switch id {
	case "overview":
		return "LayoutDashboard"
	case "components":
		return "Boxes"
	case "actions":
		return "MousePointer"
	case "menus":
		return "Layers"
	case "inputs":
		return "TextCursorInput"
	case "deployments":
		return "GitBranch"
	case "observability":
		return "Activity"
	case "storage":
		return "Database"
	case "security":
		return "Shield"
	case "resources":
		return "Folder"
	case "buttons":
		return "MousePointer"
	case "fields":
		return "TextCursorInput"
	case "guides":
		return "BookOpen"
	case "archive":
		return "Archive"
	case "trash":
		return "Trash"
	default:
		return "FileText"
	}
}

func sidebarNodeLabel(index int, language, id string) string {
	if index <= 1 {
		switch id {
		case "overview":
			return galleryText(language, "sidebarOptions02")
		case "basic":
			return galleryText(language, "sidebarOptions03")
		case "actions":
			return galleryText(language, "sidebarOptions04")
		case "buttons":
			return galleryText(language, "sidebarOptions05")
		case "fields":
			return galleryText(language, "sidebarOptions06")
		case "reading":
			return galleryText(language, "sidebarOptions07")
		case "markdown":
			return galleryText(language, "sidebarOptions08")
		case "code":
			return galleryText(language, "sidebarOptions09")
		}
	}
	if strings.HasPrefix(id, "resource-") {
		return navCopy(language, "Resource") + " " + strings.TrimPrefix(id, "resource-")
	}
	return navCopy(language, id)
}

func sidebarFormLabel(index int, language string) string {
	switch index {
	case 0:
		return galleryText(language, "sidebarSections02")
	case 1:
		return galleryText(language, "sidebarSections04")
	case 6:
		return galleryText(language, "catalog_sidebar_collapsible_name")
	case 7:
		return galleryText(language, "catalog_sidebar_arrowless_name")
	case sidebarIconTreeFormIndex:
		return galleryText(language, "catalog_sidebar_icon_tree_name")
	case projectNavigationFormIndex:
		return galleryText(language, "catalog_project_session_navigation_name")
	default:
		return navCopy(language, "Label")
	}
}

func sidebarFormHeight(index int, compact bool) float32 {
	if compact {
		if index == sidebarIconTreeFormIndex {
			// Fit both groups and the two initially visible destinations.
			return 196
		}
		return 148
	}
	switch index {
	case 0, 1:
		return 344
	case 2:
		return 304
	case 3:
		return 316
	case 4:
		return 364
	case 5:
		return 384
	case 6, 7:
		// Both groups fit when opened; keep the controls below the preview steady.
		return 380
	case sidebarIconTreeFormIndex:
		return 280
	case projectNavigationFormIndex:
		return 360
	default:
		return 348
	}
}

func sidebarFormWidth(index int) int {
	switch index {
	case 6, 7:
		return 384
	case sidebarIconTreeFormIndex, projectNavigationFormIndex:
		return 340
	default:
		return 344
	}
}

func (d *sidebarForm) localize(index int, language string) {
	language = exampleLocale([]string{language})
	if d.language == language {
		return
	}
	d.language = language
	var walk func([]sidebar.SidebarNode)
	walk = func(nodes []sidebar.SidebarNode) {
		for i := range nodes {
			n := &nodes[i]
			n.Label = sidebarNodeLabel(index, language, n.ID)
			if n.Status != "" {
				switch n.ID {
				case "menus":
					n.Status = navCopy(language, "New")
				}
			}
			walk(n.Children)
		}
	}
	walk(d.Nodes)
}

func renderSidebarForm(c *ui.Context, index int, d *sidebarForm, compact bool) {
	d.localize(index, c.Locale())
	d.syncIcons(index)
	o := sidebar.Options{
		TreeGuides:       index >= 6,
		HideDisclosure:   index == 7,
		AnimateChanges:   index >= 6,
		NeutralSelection: index >= 6,
		Accordion:        index == 3,
		SelectOnFocus:    index <= 1,
	}
	if index == sidebarIconTreeFormIndex {
		o = compactSidebarOptions(compact)
	} else if !compact {
		if index >= 6 {
			o.ContentPadding = [4]float32{26, 24, 26, 24}
		} else if index == 5 {
			o.ContentPadding = [4]float32{10, 14, 10, 14}
		} else {
			o.ContentPadding = [4]float32{16, 14, 16, 14}
		}
	}
	o.Label = sidebarFormLabel(index, c.Locale())
	o.SelectedID, o.Disabled, o.OnSelect = d.Selected, d.Disabled, d.selectNode
	if index == 5 {
		o.Scroll = &d.Scroll
		if !compact {
			t := c.Theme()
			p := theme.PaletteFor(t)
			o.Header = func(c *ui.Context) {
				ui.Row(c).FillWidth().Padding(12, 16).Gap(8).AlignItems(ui.Center).
					BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.45)).Children(func() {
					ui.Icon(c, icons.Layers()).Size(15, 15).Shrink(0).TextColor(p.Secondary).AccessHidden(true)
					ui.Text(c, navCopy(c.Locale(), "WorkspaceTitle")).FontSize(13.5).FontWeight(600).TextColor(t.Text)
				})
			}
			o.Footer = func(c *ui.Context) {
				ui.Row(c).FillWidth().Padding(10, 16).AlignItems(ui.Center).Justify(ui.SpaceBetween).
					BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.45)).Children(func() {
					ui.Text(c, navCopy(c.Locale(), "ScrollSummary")).FontSize(theme.FontCaption).TextColor(t.TextMuted)
					ui.Text(c, "v0.8").FontSize(11.5).FontFeatures("tnum").TextColor(t.TextMuted)
				})
			}
		}
	}
	if index == sidebarIconTreeFormIndex {
		for i := range d.Nodes {
			node := &d.Nodes[i]
			node.Icon = sidebarFolderIcon(node.Expanded)
		}
		o.Trailing = func(_ *ui.Context, id string, row ui.Element) {
			for _, group := range d.Nodes[1:] {
				if group.ID == id {
					row.Margin(compactSidebarGroupGap, 0, 0, 0)
					break
				}
			}
		}
	}
	pane := renderSidebarPane(c, d.Nodes, o, index, compact)
	if !compact && (index == 6 || index == 7) {
		pane.Radius(16)
	}
}

func compactSidebarOptions(compact bool) sidebar.Options {
	o := sidebar.Options{
		TreeGuides: true, HideDisclosure: true, AnimateChanges: true, NeutralSelection: true,
		GuideRowHeight: compactSidebarRowHeight,
	}
	if !compact {
		o.ContentPadding = [4]float32{18, 16, 18, 16}
	}
	return o
}

func sidebarFolderIcon(open bool) *ui.SVG {
	if open {
		return icons.FolderOpen()
	}
	return icons.Folder()
}

func (d *sidebarForm) selectNode(id string) {
	d.Selected = id
	d.Changes++
	d.Last = "view · " + id
}

func renderSidebarPane(c *ui.Context, nodes []sidebar.SidebarNode, o sidebar.Options, index int, compact bool) ui.Element {
	c.Key("sidebar")
	pane := sidebar.Sidebar(c, nodes, o).Width(float32(sidebarFormWidth(index))).MaxWidthPercent(100).Height(sidebarFormHeight(index, compact))
	if !compact {
		t := c.Theme()
		pane.Background(t.Background).Radius(14).BorderWidth(1).BorderColor(t.Border.Alpha(.45))
	}
	return pane
}

func writeSidebarNodeCode(b *strings.Builder, nodes []sidebar.SidebarNode, iconExpr func(string) string) {
	b.WriteString("// Retain model.Nodes ([]sidebar.SidebarNode) with this original window;\n// initialize once so Expanded values persist across builds.\nif model.Nodes == nil {\n    model.Nodes = []sidebar.SidebarNode{\n")
	var writeNodes func([]sidebar.SidebarNode, int)
	writeNodes = func(items []sidebar.SidebarNode, depth int) {
		for _, n := range items {
			pad := strings.Repeat("    ", depth)
			fmt.Fprintf(b, "%s{ID: %q, Label: %q", pad, n.ID, n.Label)
			if n.Section {
				b.WriteString(", Section: true")
			}
			if n.Badge != "" {
				fmt.Fprintf(b, ", Badge: %q", n.Badge)
			}
			if n.Status != "" {
				fmt.Fprintf(b, ", Status: %q", n.Status)
			}
			if n.Expanded {
				b.WriteString(", Expanded: true")
			}
			if n.Disabled {
				b.WriteString(", Disabled: true")
			}
			if n.Danger {
				b.WriteString(", Danger: true")
			}
			if n.Icon != nil {
				fmt.Fprintf(b, ", Icon: %s()", iconExpr(n.ID))
			}
			if n.Children != nil {
				b.WriteString(", Children: []sidebar.SidebarNode{\n")
				writeNodes(n.Children, depth+1)
				b.WriteString(pad + "}")
			}
			b.WriteString("},\n")
		}
	}
	writeNodes(nodes, 2)
	b.WriteString("    }\n")
}

func sidebarFormCode(index int, d *sidebarForm, language string) string {
	language = exampleLocale([]string{language})
	return d.code.get(sidebarCodeKey{index, language, d.Disabled, d.WithIcons}, func() string {
		if index == projectNavigationFormIndex {
			return projectNavigationUsage(language, d.Disabled)
		}
		var b strings.Builder
		initial := newSidebarForm(index)
		initial.WithIcons = d.WithIcons
		initial.syncIcons(index)
		initial.localize(index, language)
		writeSidebarNodeCode(&b, initial.Nodes, func(id string) string { return "icons." + sidebarNodeIconExpr(index, id) })
		b.WriteString("}\n\n")
		if index == sidebarIconTreeFormIndex {
			b.WriteString(`for i := range model.Nodes {
    group := &model.Nodes[i]
    group.Icon = icons.Folder()
    if group.Expanded {
        group.Icon = icons.FolderOpen()
    }
}

`)
		}
		if index == 5 {
			fmt.Fprintf(&b, "header := func(c *ui.Context) {\n    ui.Row(c).FillWidth().Padding(12, 16).Gap(8).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.45)).Children(func() {\n        ui.Icon(c, icons.Layers()).Size(15, 15).AccessHidden(true)\n        ui.Text(c, %q).FontSize(13.5).FontWeight(600)\n    })\n}\nfooter := func(c *ui.Context) {\n    ui.Row(c).FillWidth().Padding(10, 16).AlignItems(ui.Center).Justify(ui.SpaceBetween).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.45)).Children(func() {\n        ui.Text(c, %q).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)\n        ui.Text(c, \"v0.8\").FontSize(11.5).FontFeatures(\"tnum\").TextColor(c.Theme().TextMuted)\n    })\n}\n\n", navCopy(language, "WorkspaceTitle"), navCopy(language, "ScrollSummary"))
		}
		fmt.Fprintf(&b, "sidebar.Sidebar(c, model.Nodes, sidebar.Options{\n    Label: %q, SelectedID: selectedID, Disabled: %t", sidebarFormLabel(index, language), d.Disabled)
		if index == sidebarIconTreeFormIndex {
			writeCompactSidebarOptionsCode(&b)
			fmt.Fprintf(&b, `,
    Trailing: func(_ *ui.Context, id string, row ui.Element) {
        for _, group := range model.Nodes[1:] {
            if group.ID == id {
                row.Margin(%d, 0, 0, 0)
                break
            }
        }
    }`, compactSidebarGroupGap)
		} else if index >= 6 {
			b.WriteString(", TreeGuides: true, AnimateChanges: true, NeutralSelection: true, ContentPadding: [4]float32{26, 24, 26, 24}")
		} else if index == 5 {
			b.WriteString(", ContentPadding: [4]float32{10, 14, 10, 14}, Scroll: &model.Scroll, Header: header, Footer: footer")
		} else {
			b.WriteString(", ContentPadding: [4]float32{16, 14, 16, 14}")
		}
		if index == 7 {
			b.WriteString(", HideDisclosure: true")
		}
		if index == 3 {
			b.WriteString(", Accordion: true")
		}
		if index <= 1 {
			b.WriteString(", SelectOnFocus: true")
		}
		b.WriteString(",\n    OnSelect: navigateOriginalDestination,\n")
		fmt.Fprintf(&b, "}).Width(%d).MaxWidthPercent(100).Height(%d)\n", sidebarFormWidth(index), int(sidebarFormHeight(index, false)))
		return b.String()
	})
}

func writeCompactSidebarOptionsCode(b *strings.Builder) {
	o := compactSidebarOptions(false)
	p := o.ContentPadding
	fmt.Fprintf(b, ", TreeGuides: true, AnimateChanges: true, NeutralSelection: true, ContentPadding: [4]float32{%g, %g, %g, %g}, HideDisclosure: true, GuideRowHeight: %g",
		p[0], p[1], p[2], p[3], o.GuideRowHeight)
}

func (s *State) sidebarSections(index int) []documentSection {
	if index == projectNavigationFormIndex {
		return s.projectNavigationSections()
	}
	d := &s.sidebarExamples().Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.sidebarExamples().Modules[index]
	}
	return []documentSection{
		{ID: "usage", Title: navCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			var feedback func()
			if index >= 2 && index != sidebarIconTreeFormIndex && d.Last != "" {
				feedback = func() {
					label := navCopy(c.Locale(), "Intent") + " · " + d.Last
					ui.Text(c, label).FontSize(theme.FontCaption)
				}
			}
			s.documentExample(c, documentExampleOptions{
				ID:      "usage",
				Label:   navCopy(c.Locale(), "Usage"),
				Code:    sidebarFormCode(index, d, c.Locale()),
				Preview: func() { renderSidebarForm(c, index, d, false) },
				Settings: func() {
					ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
						if index == 1 {
							c.Key("with-icons")
							checkbox.Checkbox(c, &d.WithIcons, checkbox.Options{Label: galleryText(c.Locale(), "sidebarSections06")})
						}
						c.Key("disabled")
						checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: navCopy(c.Locale(), "Disabled")})
					})
				},
				Feedback: feedback,
			})
		}},
		s.sidebarAPISection(),
	}
}

func (s *State) sidebarAPISection() documentSection {
	return documentSection{ID: "api", Title: "API", Body: func(c *ui.Context, width float32) {
		ui.Text(c, navCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		sig := "Sidebar(c, nodes, options) ui.Element"
		rows := [][2]string{
			{"nodes · []SidebarNode", galleryText(c.Locale(), "sidebarSections16")},
			{"sidebar.Options", galleryText(c.Locale(), "sidebarSections18")},
			{"SelectOnFocus · bool", galleryText(c.Locale(), "sidebarSections15")},
			{"StyleNavigationRow", galleryText(c.Locale(), "sidebarSections17")},
		}

		ui.Text(c, sig).Font("monospace").FontSize(13).Selectable()
		for i, row := range rows {
			item := ui.Column(c).FillWidth().Gap(6).Padding(12, 0)
			if i < len(rows)-1 {
				item.BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.4))
			}
			item.Children(func() {
				ui.Text(c, row[0]).Font("monospace").FontSize(13)
				ui.Text(c, row[1]).FontSize(theme.FontBody).LineHeight(1.5).TextColor(theme.Colors(s.Dark).Secondary)
			})
		}
	}}
}

func sidebarCatalogEntry(index int) CatalogEntry {
	id := sidebarFormIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	purpose := galleryText("zh-Hans", key+"_purpose")
	if index <= 1 {
		purpose = galleryText("zh-Hans", "sidebarCatalogEntry01")
	}
	group, module := "基础控件", "侧边栏"
	if index == projectNavigationFormIndex {
		group, module = "AI 组件", "项目与会话导航"
	}
	name := galleryText("zh-Hans", key+"_name")
	doc := "docs/components/sidebar.md"
	if index == projectNavigationFormIndex {
		doc = "docs/components/project-navigation.md"
	}
	return CatalogEntry{
		Index: sidebarFormIndices[index], ID: id,
		Name: name, ShortName: name, Purpose: purpose,
		NavigationGroup: group, NavigationModule: module, Category: "导航与组织",
		Doc: doc, Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.sidebarSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.sidebarSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
