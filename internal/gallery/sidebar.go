package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var sidebarFormIDs = [7]string{
	"sidebar-navigation",
	"sidebar-icons",
	"navigation-nested",
	"navigation-accordion",
	"navigation-decorated",
	"navigation-scroll",
	"session-sidebar",
}

var sidebarFormIndices = [7]int{85, 95, 182, 183, 184, 185, 186}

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
	Projects                 []sidebar.SessionProject
	Scope                    sidebar.SessionScope
	SearchOpen               bool
	SearchQuery              string
	Selected, Last, language string
	Changes                  int
	Disabled, WithIcons      bool
	Menus                    map[string]*menu.ActionMenuState
	labels                   map[string]string
	code                     exampleCodeCache[sidebarCodeKey]
}

type sidebarDemo struct {
	Forms, Previews [7]sidebarForm
}

func newSidebarDemo() sidebarDemo {
	var d sidebarDemo
	for i := range d.Forms {
		d.Forms[i] = newSidebarForm(i)
		d.Previews[i] = newSidebarForm(i)
	}
	return d
}

func newSidebarForm(index int) sidebarForm {
	d := sidebarForm{
		Selected:  "buttons",
		WithIcons: index != 0,
		Menus:     map[string]*menu.ActionMenuState{},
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
		}
		if index == 1 {
			d.Nodes = append(d.Nodes, sidebar.SidebarNode{
				ID: "reading", Section: true, Expanded: true,
				Children: []sidebar.SidebarNode{
					{ID: "markdown"},
					{ID: "code"},
				},
			})
		}
		d.syncIcons(index)
	case 6:
		d.Selected = "session-ui"
		d.Scope = sidebar.ScopeAll
		d.Projects = newSessionSidebarProjects()
	default:
		d.Nodes = []sidebar.SidebarNode{
			{ID: "overview", Icon: icons.LayoutDashboard()},
			{ID: "components", Icon: icons.Boxes(), Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "actions", Icon: icons.MousePointer(), Expanded: true, Children: []sidebar.SidebarNode{{ID: "buttons"}, {ID: "menus"}}},
				{ID: "inputs", Icon: icons.TextCursorInput(), Children: []sidebar.SidebarNode{{ID: "fields"}, {ID: "selects"}}},
			}},
			{ID: "resources", Icon: icons.Folder(), Children: []sidebar.SidebarNode{{ID: "files"}, {ID: "archive", Disabled: true}}},
		}
		if index == 4 {
			d.Nodes[0].Badge = "12"
			d.Nodes[1].Children[0].Children[1].Status = "new"
			d.Nodes[2].Children = append(d.Nodes[2].Children, sidebar.SidebarNode{ID: "trash", Danger: true})
		}
		if index == 5 {
			for i := 0; i < 24; i++ {
				d.Nodes = append(d.Nodes, sidebar.SidebarNode{ID: fmt.Sprintf("resource-%02d", i+1), Icon: icons.FileText()})
			}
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
			return icons.MousePointer()
		case "fields":
			return icons.TextCursorInput()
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
	case "actions":
		return icons.MousePointer()
	case "inputs":
		return icons.TextCursorInput()
	case "resources", "project-workbench", "project-runtime", "project-empty":
		return icons.Folder()
	default:
		if strings.HasPrefix(id, "session-") {
			return icons.Bot()
		}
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
			return "MousePointer"
		case "fields":
			return "TextCursorInput"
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
	case "inputs":
		return "TextCursorInput"
	case "resources", "project-workbench", "project-runtime", "project-empty":
		return "Folder"
	default:
		if strings.HasPrefix(id, "session-") {
			return "Bot"
		}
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
	default:
		return navCopy(language, "Label")
	}
}

func sidebarFormHeight(index int, compact bool) float32 {
	if compact {
		return 148
	}
	switch index {
	case 1:
		return 460
	case 6:
		return 890
	default:
		return 360
	}
}

func (d *sidebarForm) localize(index int, language string) {
	language = exampleLocale([]string{language})
	if d.language == language {
		return
	}
	d.language = language
	d.labels = make(map[string]string)
	if index == 6 {
		d.localizeSessionSidebar(language)
		return
	}
	var walk func([]sidebar.SidebarNode)
	walk = func(nodes []sidebar.SidebarNode) {
		for i := range nodes {
			n := &nodes[i]
			n.Label = sidebarNodeLabel(index, language, n.ID)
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

func (d *sidebarForm) trailing(c *ui.Context, id string, row ui.Element) {
	language := c.Locale()
	if strings.HasPrefix(id, "project-") {
		c.Key("create")
		button.Button(c, navCopy(language, "Create"), button.ButtonOptions{Icon: icons.Plus(), Style: button.ButtonStyle{IconOnly: true, Variant: button.Quiet, Size: button.Small}}).
			Label(navCopy(language, "Create") + " · " + d.labels[id]).OnClick(func() { d.Last = "create · " + id })
	}
	if d.Menus[id] == nil {
		d.Menus[id] = new(menu.ActionMenuState)
	}
	c.Key("actions")
	actions := []menu.ActionItem{
		{ID: "rename", Label: navCopy(language, "Rename"), Invoke: func(original string) { d.Last = "rename · " + original }},
		{ID: "pin", Label: navCopy(language, "Pin"), Invoke: func(original string) { d.Last = "pin · " + original }},
		{ID: "delete", Label: navCopy(language, "Delete"), Section: 1, Danger: true, ConfirmLabel: navCopy(language, "ConfirmDelete"), Invoke: func(original string) { d.Last = "delete · " + original }},
	}
	menu.ActionMenu(c, d.Menus[id], menu.ActionMenuOptions{
		ObjectID: id, Title: d.labels[id],
		TriggerLabel: navCopy(language, "Actions") + " · " + d.labels[id],
		CancelLabel:  navCopy(language, "Cancel"),
		Actions:      actions,
		ContextOnly:  true,
	}, row)
}

func renderSidebarForm(c *ui.Context, index int, d *sidebarForm, compact bool) {
	d.localize(index, c.Locale())
	if index == 6 {
		renderSessionSidebarForm(c, d, compact)
		return
	}
	d.syncIcons(index)
	o := sidebar.SidebarOptions{
		Label:         sidebarFormLabel(index, c.Locale()),
		SelectedID:    d.Selected,
		Disabled:      d.Disabled,
		Accordion:     index == 3,
		SelectOnFocus: index <= 1,
		OnSelect: func(id string) {
			d.Selected = id
			d.Changes++
			d.Last = "view · " + id
		},
	}
	if index == 6 {
		o.Trailing = d.trailing
		if !compact {
			o.ContentPadding = [4]float32{8, 12, 12, 12}
			o.Header = func(c *ui.Context) {
				ui.Column(c).FillWidth().Gap(8).Padding(16, 16, 8, 16).Children(func() {
					ui.Text(c, "mila workbench").FontSize(20).FontWeight(600)
					ui.Text(c, navCopy(c.Locale(), "LocalSample")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
					ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
						ui.Text(c, navCopy(c.Locale(), "Projects")).Grow(1).FontSize(theme.FontCaption)
						button.Button(c, navCopy(c.Locale(), "NewProject"), button.ButtonOptions{Icon: icons.Plus(), Style: button.ButtonStyle{IconOnly: true, Variant: button.Quiet, Size: button.Small}}).OnClick(func() { d.Last = "new-project" })
					})
				})
			}
			o.Footer = func(c *ui.Context) {
				ui.Column(c).FillWidth().Gap(8).Padding(10, 12).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border).Children(func() {
					button.Button(c, navCopy(c.Locale(), "Archive"), button.ButtonOptions{Icon: icons.Archive(), Style: button.ButtonStyle{Variant: button.Quiet}}).FillWidth().Justify(ui.Start).OnClick(func() { d.Last = "archive" })
					ui.Text(c, navCopy(c.Locale(), "Account")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				})
			}
		}
	}
	height := sidebarFormHeight(index, compact)
	c.Key("sidebar")
	pane := sidebar.Sidebar(c, d.Nodes, o).Width(320).MaxWidthPercent(100).Height(height)
	if !compact {
		pane.Background(c.Theme().Background).Radius(theme.RadiusPanel).BorderWidth(1).BorderColor(c.Theme().Border.Alpha(.5))
	}
}

func sidebarFormCode(index int, d *sidebarForm, language string) string {
	language = exampleLocale([]string{language})
	return d.code.get(sidebarCodeKey{index, language, d.Disabled, d.WithIcons}, func() string {
		if index == 6 {
			return sessionSidebarCode(d, language)
		}
		var b strings.Builder
		b.WriteString("// Retain model.Nodes ([]sidebar.SidebarNode) with this original window;\n// initialize once so Expanded values persist across builds.\nif model.Nodes == nil {\n    model.Nodes = []sidebar.SidebarNode{\n")
		var writeNodes func([]sidebar.SidebarNode, int)
		writeNodes = func(items []sidebar.SidebarNode, depth int) {
			for _, n := range items {
				pad := strings.Repeat("    ", depth)
				fmt.Fprintf(&b, "%s{ID: %q, Label: %q", pad, n.ID, n.Label)
				if n.Section {
					b.WriteString(", Section: true")
				}
				if n.Badge != "" {
					fmt.Fprintf(&b, ", Badge: %q", n.Badge)
				}
				if n.Status != "" {
					fmt.Fprintf(&b, ", Status: %q", n.Status)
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
					fmt.Fprintf(&b, ", Icon: icons.%s()", sidebarNodeIconExpr(index, n.ID))
				}
				if n.Children != nil {
					b.WriteString(", Children: []sidebar.SidebarNode{\n")
					writeNodes(n.Children, depth+1)
					b.WriteString(pad + "}")
				}
				b.WriteString("},\n")
			}
		}
		initial := newSidebarForm(index)
		initial.WithIcons = d.WithIcons
		initial.syncIcons(index)
		initial.localize(index, language)
		writeNodes(initial.Nodes, 2)
		b.WriteString("    }\n}\n\n")
		if index == 6 {
			sidebarSlotCode(&b, language)
		}
		fmt.Fprintf(&b, "sidebar.Sidebar(c, model.Nodes, sidebar.SidebarOptions{\n    Label: %q, SelectedID: selectedID, Disabled: %t", sidebarFormLabel(index, language), d.Disabled)
		if index == 3 {
			b.WriteString(", Accordion: true")
		}
		if index <= 1 {
			b.WriteString(", SelectOnFocus: true")
		}
		b.WriteString(",\n    OnSelect: navigateOriginalDestination,\n")
		if index == 6 {
			b.WriteString("    Header: buildProjectHeader, Footer: buildAccountFooter,\n    Trailing: buildOriginalObjectActions,\n")
		}
		fmt.Fprintf(&b, "}).Width(320).MaxWidthPercent(100).Height(%d)\n", int(sidebarFormHeight(index, false)))
		return b.String()
	})
}

func sidebarSlotCode(b *strings.Builder, language string) {
	fmt.Fprintf(b, `if model.Menus == nil {
    model.Menus = map[string]*menu.ActionMenuState{}
    model.Labels = map[string]string{}
    var indexLabels func([]sidebar.SidebarNode)
    indexLabels = func(items []sidebar.SidebarNode) {
        for _, item := range items {
            model.Labels[item.ID] = item.Label
            indexLabels(item.Children)
        }
    }
    indexLabels(model.Nodes)
}
buildProjectHeader := func(c *ui.Context) {
    ui.Column(c).FillWidth().Gap(8).Padding(16, 16, 8, 16).Children(func() {
        ui.Text(c, "mila workbench").FontSize(20).FontWeight(600)
        ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
            ui.Text(c, %q).Grow(1).FontSize(theme.FontCaption)
            button.Button(c, %q, button.ButtonOptions{Icon: icons.Plus(), Style: button.ButtonStyle{IconOnly: true, Variant: button.Quiet, Size: button.Small}})
        })
    })
}
buildAccountFooter := func(c *ui.Context) {
    ui.Column(c).FillWidth().Gap(8).Padding(10, 12).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border).Children(func() {
        button.Button(c, %q, button.ButtonOptions{Icon: icons.Archive(), Style: button.ButtonStyle{Variant: button.Quiet}}).FillWidth().Justify(ui.Start)
    })
}
buildOriginalObjectActions := func(c *ui.Context, id string, row ui.Element) {
    if model.Menus[id] == nil {
        model.Menus[id] = new(menu.ActionMenuState)
    }
    c.Key("actions")
    menu.ActionMenu(c, model.Menus[id], menu.ActionMenuOptions{
        ObjectID: id, Title: model.Labels[id], TriggerLabel: %q + " · " + model.Labels[id], CancelLabel: %q,
        ContextOnly: true,
        Actions: []menu.ActionItem{
            {ID: "rename", Label: %q, Invoke: func(original string) { requestOriginalObject(original, "rename") }},
            {ID: "delete", Label: %q, Section: 1, Danger: true, ConfirmLabel: %q, Invoke: func(original string) { requestOriginalObject(original, "delete") }},
        },
    }, row)
}

`, navCopy(language, "Projects"), navCopy(language, "NewProject"), navCopy(language, "Archive"), navCopy(language, "Actions"), navCopy(language, "Cancel"), navCopy(language, "Rename"), navCopy(language, "Delete"), navCopy(language, "ConfirmDelete"))
}

func (s *State) sidebarSections(index int) []documentSection {
	d := &s.Sidebar.Forms[index]
	return []documentSection{
		{ID: "usage", Title: navCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			var feedback func()
			if index >= 2 && d.Last != "" {
				feedback = func() { ui.Text(c, navCopy(c.Locale(), "Intent")+" · "+d.Last).FontSize(theme.FontCaption) }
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
							checkbox.Checkbox(c, &d.WithIcons, checkbox.CheckboxOptions{Label: galleryText(c.Locale(), "sidebarSections06")})
						}
						c.Key("disabled")
						checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: navCopy(c.Locale(), "Disabled")})
					})
				},
				Feedback: feedback,
			})
		}},
		{ID: "api", Title: "API", Body: func(c *ui.Context, width float32) {
			ui.Text(c, navCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
			sig := "Sidebar(c, nodes, options) ui.Element"
			rows := [][2]string{
				{"nodes · []SidebarNode", galleryText(c.Locale(), "sidebarSections16")},
				{"SidebarOptions", galleryText(c.Locale(), "sidebarSections18")},
				{"SelectOnFocus · bool", galleryText(c.Locale(), "sidebarSections15")},
				{"StyleNavigationRow", galleryText(c.Locale(), "sidebarSections17")},
			}
			if index == 6 {
				sig = "SessionSidebar(c, projects, options) ui.Element"
				rows = [][2]string{
					{"projects · []SessionProject", "项目分组切片，宿主自持 Expanded 折叠态与 ShowAll 全量展开态。"},
					{"SessionItem", "单条会话元数据（程序图标、标题、语义状态圆点 Tone、未读态与可选子会话树 Children）。"},
					{"SessionSidebarOptions", "固定品牌与筛选首部、项目组标题快捷动作、右键 ActionMenu 槽位（Trailing）与可选归档入口。"},
				}
			}
			ui.Text(c, sig).Font("monospace").FontSize(13).Selectable()
			for _, row := range rows {
				ui.Column(c).FillWidth().Gap(6).Padding(12, 0).BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.4)).Children(func() {
					ui.Text(c, row[0]).Font("monospace").FontSize(13)
					ui.Text(c, row[1]).FontSize(theme.FontBody).LineHeight(1.5).TextColor(theme.Colors(s.Dark).Secondary)
				})
			}
		}},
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
	if index == 6 {
		group, module = "场景组合", "项目与会话导航"
	}
	name := galleryText("zh-Hans", key+"_name")
	return CatalogEntry{
		Index: sidebarFormIndices[index], ID: id,
		Name: name, ShortName: name, Purpose: purpose,
		NavigationGroup: group, NavigationModule: module, Category: "导航与组织",
		Doc: "docs/components/sidebar.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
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
