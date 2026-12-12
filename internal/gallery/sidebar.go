package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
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
	changed                  *ui.Signal[struct{}]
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
		changed:   ui.NewSignal(struct{}{}),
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
		d.Scroll = *ui.NewScrollState()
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
				n.Icon = sidebarNodeIcon(n.ID)
			} else {
				n.Icon = nil
			}
			walk(n.Children)
		}
	}
	walk(d.Nodes)
}

func sidebarNodeIcon(id string) *ui.SVG {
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

func renderSidebarForm(index int, d *sidebarForm, compact bool) {
	c := ui.Current()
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
	o.OnSelect = func(id string) { d.selectNode(id); d.changed.Notify() }
	if index == 5 {
		o.Scroll = &d.Scroll
		if !compact {
			p := theme.TokensOf()
			o.Header = func() {
				ui.Row().Style(style.Width(style.Fill), style.Padding(12, 16), style.Gap(8), style.Align(style.Center), style.BorderColor(style.Palette.Border.Alpha(.45)), style.BorderWidth(0, 0, 1, 0)).Children(func() {
					ui.Icon(icons.Layers()).Style(style.Width(15), style.Height(15), style.NoShrink(true), style.TextColor(func() style.Color { return p.Get().Text.Secondary })).AccessHidden(true)
					ui.Text(navCopy(c.Locale(), "WorkspaceTitle")).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(style.Palette.Text))
				})
			}
			o.Footer = func() {
				ui.Row().Style(style.Width(style.Fill), style.Padding(10, 16), style.Align(style.Center), style.Justify(style.SpaceBetween), style.BorderColor(style.Palette.Border.Alpha(.45)), style.BorderWidth(1, 0, 0, 0)).Children(func() {
					ui.Text(navCopy(c.Locale(), "ScrollSummary")).Style(style.FontSize(func() float32 { return p.Get().Typography.Caption }), style.TextColor(style.Palette.TextMuted))
					ui.Text("v0.8").Style(style.FontSize(11.5), style.FontFeatures("tnum"), style.TextColor(style.Palette.TextMuted))
				})
			}
		}
	}
	if index == sidebarIconTreeFormIndex {
		for i := range d.Nodes {
			node := &d.Nodes[i]
			node.Icon = sidebarFolderIcon(node.Expanded)
		}
		o.OnToggle = func(id string, open bool) {
			for i := range d.Nodes {
				if d.Nodes[i].ID == id {
					d.Nodes[i].Icon = sidebarFolderIcon(open)
					break
				}
			}
		}
	}
	pane := styleSidebarPane(sidebar.SidebarFunc(func() ([]sidebar.SidebarNode, sidebar.Options) {
		d.changed.Get()
		opts := o
		opts.SelectedID, opts.Disabled = d.Selected, d.Disabled
		return d.Nodes, opts
	}), index, compact)
	if !compact && (index == 6 || index == 7) {
		pane.Style(style.Radius(16))
	}
}

func compactSidebarOptions(compact bool) sidebar.Options {
	o := sidebar.Options{
		TreeGuides: true, HideDisclosure: true, AnimateChanges: true, NeutralSelection: true,
		GuideRowHeight: compactSidebarRowHeight,
		GuideGroupGap:  compactSidebarGroupGap,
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

func renderSidebarPane(nodes []sidebar.SidebarNode, o sidebar.Options, index int, compact bool) ui.Element {
	return styleSidebarPane(sidebar.Sidebar(nodes, o), index, compact)
}

func styleSidebarPane(pane ui.Element, index int, compact bool) ui.Element {
	pane.Style(style.Width(sidebarFormWidth(index)), style.MaxWidth(style.Percent(100)), style.Height(sidebarFormHeight(index, compact)))
	if !compact {
		pane.Style(style.Background(style.Palette.Background), style.Radius(14), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.45)))
	}
	return pane
}

func writeSidebarNodeCode(b *strings.Builder, nodes []sidebar.SidebarNode) {
	b.WriteString("// Retain model.Nodes ([]sidebar.SidebarNode) with this original window;\n// initialize once so Expanded values persist when the pane reopens.\nif model.Nodes == nil {\n    model.Nodes = []sidebar.SidebarNode{\n")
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
				fmt.Fprintf(b, ", Icon: %s", iconSource(n.Icon))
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
		writeSidebarNodeCode(&b, initial.Nodes)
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
			fmt.Fprintf(&b, `// Initialize model.Scroll once with ui.NewScrollState().
tokens := theme.TokensOf()
header := func() {
    ui.Row().Style(style.Width(style.Fill), style.Padding(12, 16), style.Gap(8), style.Align(style.Center),
        style.BorderWidth(0, 0, 1, 0), style.BorderColor(style.Palette.Border.Alpha(.45))).Children(func() {
        ui.Icon(icons.Layers()).Style(style.Width(15), style.Height(15), style.NoShrink(true),
            style.TextColor(func() style.Color { return tokens.Get().Text.Secondary })).AccessHidden(true)
        ui.Text(%q).Style(style.FontSize(13.5), style.FontWeight(600))
    })
}
footer := func() {
    ui.Row().Style(style.Width(style.Fill), style.Padding(10, 16), style.Align(style.Center), style.Justify(style.SpaceBetween),
        style.BorderWidth(1, 0, 0, 0), style.BorderColor(style.Palette.Border.Alpha(.45))).Children(func() {
        ui.Text(%q).Style(style.FontSize(func() float32 { return tokens.Get().Typography.Caption }), style.TextColor(style.Palette.TextMuted))
        ui.Text("v0.8").Style(style.FontSize(11.5), style.FontFeatures("tnum"), style.TextColor(style.Palette.TextMuted))
    })
}

`, navCopy(language, "WorkspaceTitle"), navCopy(language, "ScrollSummary"))
		}
		fmt.Fprintf(&b, `// The navigation handler updates the window's selectedID signal.
sidebar.SidebarFunc(func() ([]sidebar.SidebarNode, sidebar.Options) {
    return model.Nodes, sidebar.Options{
        Label: %q, SelectedID: selectedID.Get(), Disabled: %t`, sidebarFormLabel(index, language), d.Disabled)
		if index == sidebarIconTreeFormIndex {
			writeCompactSidebarOptionsCode(&b)
			b.WriteString(`,
        OnToggle: func(id string, open bool) {
            for i := range model.Nodes {
                if model.Nodes[i].ID == id {
                    model.Nodes[i].Icon = icons.Folder()
                    if open { model.Nodes[i].Icon = icons.FolderOpen() }
                    break
                }
            }
        }`)
		} else if index >= 6 {
			b.WriteString(", TreeGuides: true, AnimateChanges: true, NeutralSelection: true, ContentPadding: [4]float32{26, 24, 26, 24}")
		} else if index == 5 {
			b.WriteString(", ContentPadding: [4]float32{10, 14, 10, 14}, Scroll: model.Scroll, Header: header, Footer: footer")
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
		b.WriteString(",\n        OnSelect: navigateOriginalDestination,\n    }\n")
		fmt.Fprintf(&b, "}).Style(style.Width(%d), style.MaxWidth(style.Percent(100)), style.Height(%d))\n", sidebarFormWidth(index), int(sidebarFormHeight(index, false)))
		return b.String()
	})
}

func writeCompactSidebarOptionsCode(b *strings.Builder) {
	o := compactSidebarOptions(false)
	p := o.ContentPadding
	fmt.Fprintf(b, ", TreeGuides: true, AnimateChanges: true, NeutralSelection: true, ContentPadding: [4]float32{%g, %g, %g, %g}, HideDisclosure: true, GuideRowHeight: %g, GuideGroupGap: %g",
		p[0], p[1], p[2], p[3], o.GuideRowHeight, o.GuideGroupGap)
}

func (s *State) sidebarDetail(index int) documentDetail {
	if index == projectNavigationFormIndex {
		return s.projectNavigationDetail()
	}
	d := &s.sidebarExamples().Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.sidebarExamples().Modules[index]
	}
	var buildCode func() string
	if !s.Browser.ModuleStageOnly {
		buildCode = func() string { d.changed.Get(); return sidebarFormCode(index, d, s.locale) }
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   navCopy(s.locale, "Usage"),
			Preview: func(_ float32) { renderSidebarForm(index, d, false) },
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					if index == 1 {
						withIcons := ui.NewSignal(d.WithIcons)
						checkbox.Checkbox(withIcons, checkbox.Options{Label: galleryText(c.Locale(), "sidebarSections06")}).OnChange(func() {
							d.WithIcons = withIcons.Peek()
							d.syncIcons(index)
							d.changed.Notify()
						})
					}

					disabled := ui.NewSignal(d.Disabled)
					checkbox.Checkbox(disabled, checkbox.Options{Label: navCopy(c.Locale(), "Disabled")}).OnChange(func() {
						d.Disabled = disabled.Peek()
						d.changed.Notify()
					})
				})
				if index >= 2 && index != sidebarIconTreeFormIndex {
					tokens := theme.TokensOf()
					ui.Show(func() bool { d.changed.Get(); return d.Last != "" }, func() {
						s.renderStageControls("", "", nil, func() {
							ui.Text(func() string { d.changed.Get(); return navCopy(c.Locale(), "Intent") + " · " + d.Last }).Style(style.FontSize(func() float32 { return tokens.Get().Typography.Caption }))
						})
					})
				}
			},
		}},
		BuildCode: buildCode,
	}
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
	topic := "sidebar"
	guide := "sidebar"
	if index == projectNavigationFormIndex {
		topic = "project-navigation"
		guide = "project-navigation"
	}
	return CatalogEntry{
		Index: sidebarFormIndices[index], ID: id,
		Name: name, ShortName: name, Purpose: purpose,
		NavigationGroup: group, NavigationModule: module, Category: "导航与组织",
		Topic:      topic,
		Guide:      guide,
		sourceFile: "sidebar.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.sidebarDetail(index) },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.sidebarDetail(index), d.ContentWidth)
		},
	}
}
