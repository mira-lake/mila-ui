// Package sidebarexamples contains canonical, compilable Mila UI sidebar and
// project navigation usage examples.
package sidebarexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

// Model holds host-owned navigation tree nodes and scroll state for sidebar examples.
type Model struct {
	Nodes  []sidebar.SidebarNode
	Scroll *ui.ScrollState
}

// Sidebar01 demonstrates a grouped sidebar with section headers and focus selection.
//
//mila:example Sidebar-01
func Sidebar01(model *Model, selectedID *ui.Signal[string], navigateOriginalDestination func(string)) {
	// Retain model.Nodes ([]sidebar.SidebarNode) with this original window;
	// initialize once so Expanded values persist when the pane reopens.
	if model.Nodes == nil {
		model.Nodes = []sidebar.SidebarNode{
			{ID: "overview", Label: "All components"},
			{ID: "basic", Label: "Foundation", Section: true, Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "actions", Label: "Buttons", Expanded: true, Children: []sidebar.SidebarNode{
					{ID: "buttons", Label: "Text button"},
					{ID: "fields", Label: "Icon and text button"},
				}},
			}},
			{ID: "reading", Label: "Specialized", Section: true, Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "markdown", Label: "Markdown reader"},
				{ID: "code", Label: "Code display"},
			}},
		}
	}

	// The navigation handler updates the window's selectedID signal.
	sidebar.Sidebar(nil, model.Nodes, sidebar.Options{
		Label:          prop.Str("Grouped sidebar example"),
		SelectedID:     selectedID.Get,
		ContentPadding: [4]float32{16, 14, 16, 14},
		SelectOnFocus:  true,
		OnSelect:       navigateOriginalDestination,
	}).Style(style.Width(344), style.MaxWidth(style.Percent(100)), style.Height(344))
}

// Sidebar02 demonstrates a grouped sidebar with leading icons on navigable items.
//
//mila:example Sidebar-02
func Sidebar02(model *Model, selectedID *ui.Signal[string], navigateOriginalDestination func(string)) {
	// Retain model.Nodes ([]sidebar.SidebarNode) with this original window;
	// initialize once so Expanded values persist when the pane reopens.
	if model.Nodes == nil {
		model.Nodes = []sidebar.SidebarNode{
			{ID: "overview", Label: "All components", Icon: icons.LayoutGrid()},
			{ID: "basic", Label: "Foundation", Section: true, Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "actions", Label: "Buttons", Expanded: true, Icon: icons.MousePointerClick(), Children: []sidebar.SidebarNode{
					{ID: "buttons", Label: "Text button", Icon: icons.Type()},
					{ID: "fields", Label: "Icon and text button", Icon: icons.Layers()},
				}},
			}},
			{ID: "reading", Label: "Specialized", Section: true, Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "markdown", Label: "Markdown reader", Icon: icons.BookOpen()},
				{ID: "code", Label: "Code display", Icon: icons.Code()},
			}},
		}
	}

	// The navigation handler updates the window's selectedID signal.
	sidebar.Sidebar(nil, model.Nodes, sidebar.Options{
		Label:          prop.Str("Icon sidebar example"),
		SelectedID:     selectedID.Get,
		ContentPadding: [4]float32{16, 14, 16, 14},
		SelectOnFocus:  true,
		OnSelect:       navigateOriginalDestination,
	}).Style(style.Width(344), style.MaxWidth(style.Percent(100)), style.Height(344))
}

// Sidebar03 demonstrates a multi-level nested tree sidebar with a disabled leaf item.
//
//mila:example Sidebar-03
func Sidebar03(model *Model, selectedID *ui.Signal[string], navigateOriginalDestination func(string)) {
	// Retain model.Nodes ([]sidebar.SidebarNode) with this original window;
	// initialize once so Expanded values persist when the pane reopens.
	if model.Nodes == nil {
		model.Nodes = []sidebar.SidebarNode{
			{ID: "overview", Label: "Overview", Icon: icons.LayoutDashboard()},
			{ID: "components", Label: "Components", Expanded: true, Icon: icons.Boxes(), Children: []sidebar.SidebarNode{
				{ID: "actions", Label: "Actions", Expanded: true, Icon: icons.MousePointer(), Children: []sidebar.SidebarNode{
					{ID: "buttons", Label: "Buttons"},
					{ID: "menus", Label: "Menus"},
				}},
				{ID: "inputs", Label: "Inputs", Icon: icons.TextCursorInput(), Children: []sidebar.SidebarNode{
					{ID: "fields", Label: "Text fields"},
					{ID: "selects", Label: "Selects"},
				}},
			}},
			{ID: "resources", Label: "Resources", Icon: icons.Folder(), Children: []sidebar.SidebarNode{
				{ID: "files", Label: "Files"},
				{ID: "archive", Label: "Archive", Disabled: true},
			}},
		}
	}

	// The navigation handler updates the window's selectedID signal.
	sidebar.Sidebar(nil, model.Nodes, sidebar.Options{
		Label:          prop.Str("Sidebar navigation"),
		SelectedID:     selectedID.Get,
		ContentPadding: [4]float32{16, 14, 16, 14},
		OnSelect:       navigateOriginalDestination,
	}).Style(style.Width(344), style.MaxWidth(style.Percent(100)), style.Height(304))
}

// Sidebar04 demonstrates an accordion sidebar that keeps only one top-level branch expanded at a time.
//
//mila:example Sidebar-04
func Sidebar04(model *Model, selectedID *ui.Signal[string], navigateOriginalDestination func(string)) {
	// Retain model.Nodes ([]sidebar.SidebarNode) with this original window;
	// initialize once so Expanded values persist when the pane reopens.
	if model.Nodes == nil {
		model.Nodes = []sidebar.SidebarNode{
			{ID: "overview", Label: "Overview", Icon: icons.LayoutDashboard()},
			{ID: "deployments", Label: "Deployments", Expanded: true, Icon: icons.GitBranch(), Children: []sidebar.SidebarNode{
				{ID: "production", Label: "Production"},
				{ID: "preview", Label: "Preview branches"},
			}},
			{ID: "observability", Label: "Observability", Icon: icons.Activity(), Children: []sidebar.SidebarNode{
				{ID: "metrics", Label: "Live metrics"},
				{ID: "traces", Label: "Traces"},
			}},
			{ID: "storage", Label: "Storage", Icon: icons.Database(), Children: []sidebar.SidebarNode{
				{ID: "buckets", Label: "Buckets"},
				{ID: "backups", Label: "Backups"},
			}},
			{ID: "security", Label: "Security", Icon: icons.Shield(), Children: []sidebar.SidebarNode{
				{ID: "tokens", Label: "Access tokens"},
				{ID: "audit", Label: "Audit log"},
			}},
		}
	}

	// The navigation handler updates the window's selectedID signal.
	sidebar.Sidebar(nil, model.Nodes, sidebar.Options{
		Label:          prop.Str("Sidebar navigation"),
		SelectedID:     selectedID.Get,
		ContentPadding: [4]float32{16, 14, 16, 14},
		AnimateChanges: true,
		Accordion:      true,
		OnSelect:       navigateOriginalDestination,
	}).Style(style.Width(344), style.MaxWidth(style.Percent(100)), style.Height(316))
}

// Sidebar05 demonstrates decorated sidebar items with counts, status labels, disabled items, and a tinted icon.
//
//mila:example Sidebar-05
func Sidebar05(model *Model, selectedID *ui.Signal[string], navigateOriginalDestination func(string)) {
	// Retain model.Nodes ([]sidebar.SidebarNode) with this original window;
	// initialize once so Expanded values persist when the pane reopens.
	if model.Nodes == nil {
		model.Nodes = []sidebar.SidebarNode{
			{ID: "overview", Label: "Overview", Badge: "12", Icon: icons.LayoutDashboard()},
			{ID: "components", Label: "Components", Expanded: true, Icon: icons.Boxes(), Children: []sidebar.SidebarNode{
				{ID: "buttons", Label: "Buttons", Icon: icons.MousePointer()},
				{ID: "menus", Label: "Menus", Status: "New", Icon: icons.Layers()},
				{ID: "inputs", Label: "Inputs", Icon: icons.TextCursorInput()},
			}},
			{ID: "resources", Label: "Resources", Expanded: true, Icon: icons.Folder(), Children: []sidebar.SidebarNode{
				{ID: "files", Label: "Files", Icon: icons.FileText()},
				{ID: "archive", Label: "Archive", Disabled: true, Icon: icons.Archive()},
				{ID: "trash", Label: "Trash", Icon: icons.Trash()},
			}},
		}
	}

	tokens := theme.TokensOf()
	nodes := func() []sidebar.SidebarNode {
		for _, group := range model.Nodes {
			for i := range group.Children {
				if group.Children[i].ID == "trash" {
					group.Children[i].IconColor = tokens.Get().Status.Danger.Mark
				}
			}
		}
		return model.Nodes
	}

	// The navigation handler updates the window's selectedID signal.
	sidebar.Sidebar(nil, nodes, sidebar.Options{
		Label:          prop.Str("Sidebar navigation"),
		SelectedID:     selectedID.Get,
		ContentPadding: [4]float32{16, 14, 16, 14},
		OnSelect:       navigateOriginalDestination,
	}).Style(style.Width(344), style.MaxWidth(style.Percent(100)), style.Height(364))
}
