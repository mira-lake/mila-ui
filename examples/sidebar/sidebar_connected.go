package sidebarexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Sidebar06 demonstrates a scrollable sidebar with pinned header and footer bars.
//
//mila:example Sidebar-06
func Sidebar06(model *Model, selectedID *ui.Signal[string], navigateOriginalDestination func(string)) {
	// Retain model.Nodes ([]sidebar.SidebarNode) with this original window;
	// initialize once so Expanded values persist when the pane reopens.
	if model.Nodes == nil {
		model.Nodes = []sidebar.SidebarNode{
			{ID: "overview", Label: "Overview", Icon: icons.LayoutDashboard()},
			{ID: "components", Label: "Components", Expanded: true, Icon: icons.Boxes(), Children: []sidebar.SidebarNode{
				{ID: "buttons", Label: "Buttons"},
				{ID: "fields", Label: "Text fields"},
				{ID: "menus", Label: "Menus"},
				{ID: "selects", Label: "Selects"},
			}},
			{ID: "deployments", Label: "Deployments", Expanded: true, Icon: icons.GitBranch(), Children: []sidebar.SidebarNode{
				{ID: "production", Label: "Production"},
				{ID: "preview", Label: "Preview branches"},
			}},
			{ID: "observability", Label: "Observability", Expanded: true, Icon: icons.Activity(), Children: []sidebar.SidebarNode{
				{ID: "metrics", Label: "Live metrics"},
				{ID: "traces", Label: "Traces"},
			}},
			{ID: "storage", Label: "Storage", Expanded: true, Icon: icons.Database(), Children: []sidebar.SidebarNode{
				{ID: "buckets", Label: "Buckets"},
				{ID: "backups", Label: "Backups"},
			}},
			{ID: "security", Label: "Security", Expanded: true, Icon: icons.Shield(), Children: []sidebar.SidebarNode{
				{ID: "tokens", Label: "Access tokens"},
				{ID: "audit", Label: "Audit log"},
			}},
			{ID: "resources", Label: "Resources", Expanded: true, Icon: icons.Folder(), Children: []sidebar.SidebarNode{
				{ID: "files", Label: "Files"},
				{ID: "archive", Label: "Archive", Disabled: true},
			}},
		}
	}

	// Initialize model.Scroll once with ui.NewScrollState().
	tokens := theme.TokensOf()
	header := func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Padding(12, 16),
			style.Gap(8),
			style.Align(style.Center),
			style.BorderWidth(0, 0, 1, 0),
			style.BorderColor(style.Palette.Border.Alpha(.45)),
		).Children(func() {
			ui.Icon(icons.Layers()).Style(
				style.Width(15),
				style.Height(15),
				style.NoShrink(true),
				style.TextColor(func() style.Color { return tokens.Get().Text.Secondary }),
			).AccessHidden(true)
			ui.Text("Mila Studio").Style(style.FontSize(13.5), style.FontWeight(600))
		})
	}
	footer := func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Padding(10, 16),
			style.Align(style.Center),
			style.Justify(style.SpaceBetween),
			style.BorderWidth(1, 0, 0, 0),
			style.BorderColor(style.Palette.Border.Alpha(.45)),
		).Children(func() {
			ui.Text("15 destinations").Style(
				style.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
				style.TextColor(style.Palette.TextMuted),
			)
			ui.Text("v0.8").Style(
				style.FontSize(11.5),
				style.FontFeatures("tnum"),
				style.TextColor(style.Palette.TextMuted),
			)
		})
	}

	// The navigation handler updates the window's selectedID signal.
	sidebar.Sidebar(nil, model.Nodes, sidebar.Options{
		Label:          prop.Str("Sidebar navigation"),
		SelectedID:     selectedID.Get,
		ContentPadding: [4]float32{10, 14, 10, 14},
		Scroll:         model.Scroll,
		Header:         header,
		Footer:         footer,
		OnSelect:       navigateOriginalDestination,
	}).Style(style.Width(344), style.MaxWidth(style.Percent(100)), style.Height(384))
}

// Sidebar07 demonstrates a connected sidebar with vertical tree guides and neutral selection.
//
//mila:example Sidebar-07
func Sidebar07(model *Model, selectedID *ui.Signal[string], navigateOriginalDestination func(string)) {
	// Retain model.Nodes ([]sidebar.SidebarNode) with this original window;
	// initialize once so Expanded values persist when the pane reopens.
	if model.Nodes == nil {
		model.Nodes = []sidebar.SidebarNode{
			{ID: "overview", Label: "Overview", Icon: icons.LayoutDashboard()},
			{ID: "components", Label: "Components", Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "buttons", Label: "Buttons", Icon: icons.MousePointer()},
				{ID: "fields", Label: "Text fields", Icon: icons.TextCursorInput()},
			}},
			{ID: "resources", Label: "Resources", Children: []sidebar.SidebarNode{
				{ID: "files", Label: "Files", Icon: icons.FileText()},
				{ID: "archive", Label: "Archive", Disabled: true, Icon: icons.Archive()},
			}},
		}
	}

	// The navigation handler updates the window's selectedID signal.
	sidebar.Sidebar(nil, model.Nodes, sidebar.Options{
		Label:            prop.Str("Connected Sidebar"),
		SelectedID:       selectedID.Get,
		TreeGuides:       true,
		AnimateChanges:   true,
		NeutralSelection: true,
		ContentPadding:   [4]float32{26, 24, 26, 24},
		OnSelect:         navigateOriginalDestination,
	}).Style(style.Width(384), style.MaxWidth(style.Percent(100)), style.Height(380))
}

// Sidebar08 demonstrates an arrowless connected sidebar where group labels toggle expansion directly.
//
//mila:example Sidebar-08
func Sidebar08(model *Model, selectedID *ui.Signal[string], navigateOriginalDestination func(string)) {
	// Retain model.Nodes ([]sidebar.SidebarNode) with this original window;
	// initialize once so Expanded values persist when the pane reopens.
	if model.Nodes == nil {
		model.Nodes = []sidebar.SidebarNode{
			{ID: "overview", Label: "Overview", Icon: icons.LayoutDashboard()},
			{ID: "components", Label: "Components", Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "buttons", Label: "Buttons", Icon: icons.MousePointer()},
				{ID: "fields", Label: "Text fields", Icon: icons.TextCursorInput()},
			}},
			{ID: "resources", Label: "Resources", Children: []sidebar.SidebarNode{
				{ID: "files", Label: "Files", Icon: icons.FileText()},
				{ID: "archive", Label: "Archive", Disabled: true, Icon: icons.Archive()},
			}},
		}
	}

	// The navigation handler updates the window's selectedID signal.
	sidebar.Sidebar(nil, model.Nodes, sidebar.Options{
		Label:            prop.Str("Arrowless Connected Sidebar"),
		SelectedID:       selectedID.Get,
		TreeGuides:       true,
		AnimateChanges:   true,
		NeutralSelection: true,
		HideDisclosure:   true,
		ContentPadding:   [4]float32{26, 24, 26, 24},
		OnSelect:         navigateOriginalDestination,
	}).Style(style.Width(384), style.MaxWidth(style.Percent(100)), style.Height(380))
}

// Sidebar09 demonstrates a compact connected sidebar whose group rows swap closed and open folder icons.
//
//mila:example Sidebar-09
func Sidebar09(model *Model, selectedID *ui.Signal[string], navigateOriginalDestination func(string)) {
	// Retain model.Nodes ([]sidebar.SidebarNode) with this original window;
	// initialize once so Expanded values persist when the pane reopens.
	if model.Nodes == nil {
		model.Nodes = []sidebar.SidebarNode{
			{ID: "components", Label: "Components", Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "buttons", Label: "Buttons", Icon: icons.MousePointer()},
				{ID: "fields", Label: "Text fields", Icon: icons.TextCursorInput()},
			}},
			{ID: "resources", Label: "Resources", Children: []sidebar.SidebarNode{
				{ID: "files", Label: "Files", Icon: icons.FileText()},
				{ID: "guides", Label: "Guides", Icon: icons.BookOpen()},
			}},
		}
	}

	for i := range model.Nodes {
		group := &model.Nodes[i]
		group.Icon = icons.Folder()
		if group.Expanded {
			group.Icon = icons.FolderOpen()
		}
	}

	// The navigation handler updates the window's selectedID signal.
	sidebar.Sidebar(nil, model.Nodes, sidebar.Options{
		Label:            prop.Str("Connected Sidebar with Leading Icons"),
		SelectedID:       selectedID.Get,
		TreeGuides:       true,
		AnimateChanges:   true,
		NeutralSelection: true,
		HideDisclosure:   true,
		ContentPadding:   [4]float32{18, 16, 18, 16},

		GuideRowHeight: 34,
		GuideGroupGap:  6,

		OnToggle: func(id string, open bool) {
			for i := range model.Nodes {
				if model.Nodes[i].ID == id {
					model.Nodes[i].Icon = icons.Folder()
					if open {
						model.Nodes[i].Icon = icons.FolderOpen()
					}
					break
				}
			}
		},
		OnSelect: navigateOriginalDestination,
	}).Style(style.Width(340), style.MaxWidth(style.Percent(100)), style.Height(280))
}
