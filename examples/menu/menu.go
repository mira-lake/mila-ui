// Package menuexamples contains canonical, compilable Mila UI menu usage examples.
package menuexamples

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned state for menu examples.
type Model struct {
	Open        *ui.Signal[bool]
	Checked     *ui.Signal[bool]
	AccountID   *ui.Signal[string]
	BarOpen     *ui.Signal[string]
	Current     *ui.Signal[string]
	Menus       map[string]*menu.ActionMenuState
	SessionMenu menu.ActionMenuState
	Worktrees   map[string]*menu.ActionMenuState
}

// WorktreeMenuState returns the retained ActionMenuState for id.
func (m *Model) WorktreeMenuState(id string) *menu.ActionMenuState {
	if m.Worktrees == nil {
		m.Worktrees = map[string]*menu.ActionMenuState{}
	}
	if m.Worktrees[id] == nil {
		m.Worktrees[id] = &menu.ActionMenuState{}
	}
	return m.Worktrees[id]
}

// Menu01 demonstrates a basic grouped dropdown menu with icons and a disabled item.
//
//mila:example Menu-01
func Menu01(model *Model, onAction func(string)) {
	// Initialize model.Open with ui.NewSignal(false) on the owning model.
	groups := []menu.MenuGroup{{
		ID: "actions",
		Items: []menu.Entry{
			{ID: "new", Label: "New session", Icon: icons.Plus()},
			{ID: "rename", Label: "Rename", Icon: icons.Pencil()},
			{ID: "export", Label: "Export session", Icon: icons.Download()},
			{
				ID:          "unavailable",
				Label:       "Unavailable",
				Icon:        icons.Lock(),
				Disabled:    true,
				Description: "Current object lacks permission for this action.",
			},
		},
	}}
	menu.DropdownMenu(model.Open, groups, menu.Options{
		Label:    prop.Str("Open menu"),
		OnAction: onAction,
	})
}

// Menu02 demonstrates a multi-group menu with a persistent checkable item and a danger action.
//
//mila:example Menu-02
func Menu02(model *Model, onAction func(string)) {
	// Initialize model.Open and model.Checked with ui.NewSignal(false) on the owning model.
	groups := []menu.MenuGroup{
		{
			ID:    "edit",
			Label: "Session actions",
			Items: []menu.Entry{
				{ID: "new", Label: "New session", Icon: icons.Plus()},
				{ID: "rename", Label: "Rename", Icon: icons.Pencil()},
			},
		},
		{
			ID:    "view",
			Label: "Display",
			Items: []menu.Entry{
				{ID: "timestamps", Label: "Show timestamps", Checked: model.Checked, KeepOpen: true},
			},
		},
		{
			ID: "lifecycle",
			Items: []menu.Entry{
				{ID: "delete", Label: "Delete session", Icon: icons.Trash2(), Danger: true},
			},
		},
	}
	menu.DropdownMenu(model.Open, groups, menu.Options{
		Label:    prop.Str("Open menu"),
		OnAction: onAction,
	})
}

// Menu03 demonstrates a dropdown menu opened on pointer hover as well as click and keyboard.
//
//mila:example Menu-03
func Menu03(model *Model, onAction func(string)) {
	// Initialize model.Open with ui.NewSignal(false) on the owning model.
	groups := []menu.MenuGroup{{
		ID: "actions",
		Items: []menu.Entry{
			{ID: "new", Label: "New session", Icon: icons.Plus()},
			{ID: "rename", Label: "Rename", Icon: icons.Pencil()},
			{ID: "export", Label: "Export session", Icon: icons.Download()},
			{
				ID:          "unavailable",
				Label:       "Unavailable",
				Icon:        icons.Lock(),
				Disabled:    true,
				Description: "Current object lacks permission for this action.",
			},
		},
	}}
	menu.DropdownMenu(model.Open, groups, menu.Options{
		Label:    prop.Str("Open menu"),
		Hover:    true,
		OnAction: onAction,
	})
}

// Menu04 demonstrates explicit menu popup placement relative to its trigger.
//
//mila:example Menu-04
func Menu04(model *Model, onAction func(string)) {
	// Initialize model.Open with ui.NewSignal(false) on the owning model.
	groups := []menu.MenuGroup{{
		ID: "actions",
		Items: []menu.Entry{
			{ID: "new", Label: "New session", Icon: icons.Plus()},
			{ID: "rename", Label: "Rename", Icon: icons.Pencil()},
			{ID: "export", Label: "Export session", Icon: icons.Download()},
			{
				ID:          "unavailable",
				Label:       "Unavailable",
				Icon:        icons.Lock(),
				Disabled:    true,
				Description: "Current object lacks permission for this action.",
			},
		},
	}}
	menu.DropdownMenu(model.Open, groups, menu.Options{
		Label:     prop.Str("Open menu"),
		Placement: menu.BelowStart,
		OnAction:  onAction,
	})
}

// Menu05 demonstrates custom highlight emphasis and danger styling in a menu.
//
//mila:example Menu-05
func Menu05(model *Model, onAction func(string)) {
	// Initialize model.Open with ui.NewSignal(false) on the owning model.
	tok := theme.TokensOf().Get()
	groups := []menu.MenuGroup{
		{
			ID: "profile",
			Items: []menu.Entry{
				{ID: "details", Label: "Session details", Icon: icons.Info()},
				{
					ID:    "settings",
					Label: "Settings",
					Icon:  icons.Settings(),
					Highlight: &menu.MenuHighlight{
						Background: tok.Brand.Primary.Alpha(0.2),
						Text:       tok.Text.Primary,
					},
				},
			},
		},
		{
			ID: "lifecycle",
			Items: []menu.Entry{
				{ID: "delete", Label: "Delete session", Icon: icons.Trash2(), Danger: true},
			},
		},
	}
	menu.DropdownMenu(model.Open, groups, menu.Options{
		Label:    prop.Str("Open menu"),
		OnAction: onAction,
	})
}

// Menu06 demonstrates a scrollable menu constrained by MaxHeight.
//
//mila:example Menu-06
func Menu06(model *Model, onAction func(string)) {
	// Initialize model.Open with ui.NewSignal(false) on the owning model.
	items := make([]menu.Entry, 24)
	for i := range items {
		items[i] = menu.Entry{
			ID:    fmt.Sprintf("candidate-%02d", i+1),
			Label: fmt.Sprintf("Candidate %d", i+1),
		}
	}
	groups := []menu.MenuGroup{{ID: "candidates", Items: items}}
	menu.DropdownMenu(model.Open, groups, menu.Options{
		Label:     prop.Str("Open menu"),
		MaxHeight: 224,
		OnAction:  onAction,
	})
}

// Menu07 demonstrates prefixes, shortcut hints, trailing icons, and real shortcut bindings.
//
//mila:example Menu-07
func Menu07(model *Model, onAction func(string)) {
	// Initialize model.Open with ui.NewSignal(false) on the owning model.
	groups := []menu.MenuGroup{{
		ID: "actions",
		Items: []menu.Entry{
			{
				ID:           "new",
				Label:        "New session",
				Prefix:       "/new",
				Icon:         icons.Plus(),
				TrailingIcon: icons.AppWindow(),
			},
			{
				ID:           "rename",
				Label:        "Rename",
				Prefix:       "/rename",
				Icon:         icons.Pencil(),
				Shortcut:     &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2},
				TrailingIcon: brands.OpenAI(),
			},
			{
				ID:           "export",
				Label:        "Export session",
				Prefix:       "/export",
				Icon:         icons.Download(),
				Shortcut:     &menu.MenuShortcut{Hint: "Alt+E", Modifiers: ui.Alt, Key: ui.KeyE},
				TrailingIcon: brands.OpenAI(),
			},
		},
	}}
	trigger := menu.DropdownMenu(model.Open, groups, menu.Options{
		Label:    prop.Str("Open menu"),
		OnAction: onAction,
	})
	trigger.OnShortcut(0, ui.KeyF2, func() { onAction("rename") })
	trigger.OnShortcut(ui.Alt, ui.KeyE, func() { onAction("export") })
}

// Menu08 demonstrates nested cascading submenus.
//
//mila:example Menu-08
func Menu08(model *Model, onAction func(string)) {
	// Initialize model.Open with ui.NewSignal(false) on the owning model.
	// Under Move to project, onAction receives a destination ID.
	// For example, "archive" requests a move to the project named Archive.
	groups := []menu.MenuGroup{{
		ID: "actions",
		Items: []menu.Entry{
			{ID: "rename", Label: "Rename", Icon: icons.Pencil()},
			{
				ID:    "move",
				Label: "Move to project",
				Icon:  icons.Folder(),
				Children: []menu.MenuGroup{{
					ID:    "projects",
					Label: "Recent projects",
					Items: []menu.Entry{
						{ID: "ui", Label: "Mila UI"},
						{ID: "code", Label: "Editor"},
						{
							ID:    "more",
							Label: "More projects",
							Icon:  icons.FolderOpen(),
							Children: []menu.MenuGroup{{
								ID: "other",
								Items: []menu.Entry{
									{ID: "sandbox", Label: "Sandbox"},
									{ID: "archive", Label: "Archive"},
								},
							}},
						},
					},
				}},
			},
			{ID: "export", Label: "Export session", Icon: icons.Download()},
		},
	}}
	menu.DropdownMenu(model.Open, groups, menu.Options{
		Label:    prop.Str("Open menu"),
		Width:    224,
		OnAction: onAction,
	})
}
