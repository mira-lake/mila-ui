package menuexamples

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

// ObjectItem describes a selectable row with an independent action menu.
type ObjectItem struct {
	ID          string
	Title       string
	ActionLabel string
}

// WorktreeItem identifies a workspace worktree row for WorktreeActionMenu-01.
type WorktreeItem struct {
	ID string
}

// ContextMenu01 demonstrates a context menu attached to a focusable region.
//
//mila:example ContextMenu-01
func ContextMenu01(model *Model, onAction func(string)) {
	// Initialize model.Open and model.Checked with ui.NewSignal(false).
	// The target is focusable for the context-menu key and Shift+F10.
	target := surface.InfoCard().
		Style(style.Width(style.Fill), style.MinHeight(120)).
		Focusable().
		Role(ui.RoleGroup).
		Label("Context menu target area")
	target.Children(func() {
		ui.Text("Right-click this area, or press Tab then Shift+F10 to open the context menu.")
	})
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
	menu.ContextMenu(target, model.Open, groups, menu.ContextMenuOptions{
		Label:    prop.Str("Region actions"),
		OnAction: onAction,
	})
}

// ActionMenu01 demonstrates per-row action menus shared between button clicks and right-clicks.
//
//mila:example ActionMenu-01
func ActionMenu01(model *Model, objects []ObjectItem, requestOriginal func(string, string)) {
	// model.Menus maps stable object IDs to retained *menu.ActionMenuState (call Dismiss() to close active popups).
	// model.Current is separate; opening a menu never changes selection.
	for _, object := range objects {
		row := button.StyleButton(ui.ButtonBase(), button.Style{Variant: button.Quiet}).
			Style(style.Width(style.Fill), style.Height(48)).
			Role(ui.RoleListItem).
			Label(object.Title).
			OnClick(func() { model.Current.Set(object.ID) })
		row.Children(func() {
			ui.Text(object.Title).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true))
			actions := []menu.ActionItem{
				{
					ID:           "rename",
					Label:        "Rename",
					Command:      "/rename",
					Section:      0,
					Shortcut:     &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2},
					TrailingIcon: brands.OpenAI(),
					Icon:         icons.Pencil(),
					OnInvoke:     func(originalID string) { requestOriginal(originalID, "rename") },
				},
				{
					ID:           "export",
					Label:        "Export session",
					Command:      "/export",
					Section:      1,
					Shortcut:     &menu.MenuShortcut{Hint: "Alt+E", Modifiers: ui.Alt, Key: ui.KeyE},
					TrailingIcon: brands.OpenAI(),
					Icon:         icons.Download(),
					OnInvoke:     func(originalID string) { requestOriginal(originalID, "export") },
				},
				{
					ID:           "delete",
					Label:        "Delete session",
					Command:      "/delete",
					Section:      2,
					Danger:       true,
					ConfirmLabel: "Confirm deleting this sample session",
					TrailingIcon: brands.OpenAI(),
					Icon:         icons.Trash2(),
					OnInvoke:     func(originalID string) { requestOriginal(originalID, "delete") },
				},
				{
					ID:           "details",
					Label:        "Session details",
					Command:      "/info",
					Section:      3,
					TrailingIcon: icons.AppWindow(),
					Icon:         icons.Info(),
					OnInvoke:     func(originalID string) { requestOriginal(originalID, "details") },
				},
			}
			for _, action := range actions {
				if action.Shortcut != nil && !action.Disabled && action.OnInvoke != nil {
					row.OnShortcut(action.Shortcut.Modifiers, action.Shortcut.Key, func() { action.OnInvoke(object.ID) })
				}
			}
			menu.ActionMenu(model.Menus[object.ID], menu.ActionMenuOptions{
				ObjectID:     prop.Str(object.ID),
				Title:        prop.Str(object.Title),
				HeaderIcon:   brands.OpenAI,
				TriggerLabel: prop.Str(object.ActionLabel),
				CancelLabel:  prop.Str("Cancel confirmation"),
				Actions:      func() []menu.ActionItem { return actions },
			}, row)
		})
	}
}

// ActionMenu02 demonstrates an action menu with a hold-to-confirm destructive item.
//
//mila:example ActionMenu-02
func ActionMenu02(model *Model, object ObjectItem, row ui.Element, requestRename, requestPin, requestDelete func(string)) {
	// model.Menus holds one *menu.ActionMenuState per original object and window (call Dismiss() to close active popups).
	// row is the mounted session row; right-click opens this menu without selecting it.
	menu.ActionMenu(model.Menus[object.ID], menu.ActionMenuOptions{
		ObjectID:     prop.Str(object.ID),
		Title:        prop.Str(object.Title),
		TriggerLabel: prop.Str(object.ActionLabel),
		Actions: func() []menu.ActionItem {
			return []menu.ActionItem{
				{ID: "rename", Label: "Rename", OnInvoke: requestRename},
				{ID: "pin", Label: "Pin", OnInvoke: requestPin},
				{
					ID:           "delete",
					Label:        "Hold to delete",
					Danger:       true,
					Section:      2,
					HoldDuration: 600 * time.Millisecond,
					OnInvoke:     requestDelete,
				},
			}
		},
	}, row)
}

// SessionMenu01 demonstrates a session command menu with sections, shortcuts,
// trailing source icons, and hold-to-confirm lifecycle actions.
//
//mila:example ActionMenu-03
func SessionMenu01(model *Model, originalObjectID string, requestOriginal func(string, string)) {
	// Retain model.SessionMenu (menu.ActionMenuState) per original object and window; call Dismiss() to close active popups.
	actions := []menu.ActionItem{
		{ID: "label", Label: "Session marker", Command: "/tag", Section: 0, Icon: icons.Smile(), TrailingIcon: icons.AppWindow(), OnInvoke: func(id string) { requestOriginal(id, "label") }},
		{ID: "pin", Label: "Pin", Command: "/pin", Section: 0, Icon: icons.Pin(), TrailingIcon: icons.AppWindow(), OnInvoke: func(id string) { requestOriginal(id, "pin") }},
		{ID: "rename", Label: "Rename", Command: "/rename", Section: 0, Icon: icons.Pencil(), Shortcut: &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2}, TrailingIcon: brands.OpenAI(), OnInvoke: func(id string) { requestOriginal(id, "rename") }},
		{ID: "move", Label: "Move to project", Command: "/move", Section: 0, Icon: icons.Folder(), TrailingIcon: icons.AppWindow(), OnInvoke: func(id string) { requestOriginal(id, "move") }},
		{ID: "cwd", Label: "Change working directory", Command: "/cd", Section: 1, Icon: icons.FolderOpen(), TrailingIcon: brands.OpenAI(), OnInvoke: func(id string) { requestOriginal(id, "cwd") }},
		{ID: "add-dir", Label: "Attach directory", Command: "--add-dir", Section: 1, Icon: icons.Folder(), TrailingIcon: brands.OpenAI(), OnInvoke: func(id string) { requestOriginal(id, "add-dir") }},
		{ID: "fork", Label: "Fork session", Command: "/fork", Section: 1, Icon: icons.GitBranch(), TrailingIcon: brands.OpenAI(), OnInvoke: func(id string) { requestOriginal(id, "fork") }},
		{ID: "config", Label: "Session preferences", Command: "--config", Section: 1, Icon: icons.SlidersHorizontal(), TrailingIcon: brands.OpenAI(), OnInvoke: func(id string) { requestOriginal(id, "config") }},
		{ID: "queue", Label: "Native queue", Command: "/queue", Section: 1, Icon: icons.ListOrdered(), TrailingIcon: brands.OpenAI(), OnInvoke: func(id string) { requestOriginal(id, "queue") }},
		{ID: "export", Label: "Export session", Command: "/export", Section: 1, Icon: icons.Download(), Shortcut: &menu.MenuShortcut{Hint: "Alt+E", Modifiers: ui.Alt, Key: ui.KeyE}, TrailingIcon: brands.OpenAI(), OnInvoke: func(id string) { requestOriginal(id, "export") }},
		{ID: "resume", Label: "Resume session", Command: "/resume", Section: 2, Icon: icons.RotateCcw(), TrailingIcon: brands.OpenAI(), OnInvoke: func(id string) { requestOriginal(id, "resume") }},
		{ID: "quit", Label: "Release runtime resources", Command: "/quit", Section: 2, Icon: icons.Square(), TrailingIcon: brands.OpenAI(), OnInvoke: func(id string) { requestOriginal(id, "quit") }},
		{ID: "archive", Label: "Hold to archive", Command: "/archive", Section: 2, Icon: icons.Archive(), TrailingIcon: brands.OpenAI(), HoldDuration: 600 * time.Millisecond, OnInvoke: func(id string) { requestOriginal(id, "archive") }},
		{ID: "delete", Label: "Hold to delete", Command: "/delete", Section: 2, Danger: true, Icon: icons.Trash2(), TrailingIcon: brands.OpenAI(), HoldDuration: 600 * time.Millisecond, OnInvoke: func(id string) { requestOriginal(id, "delete") }},
		{ID: "details", Label: "Session details", Command: "/info", Section: 3, Icon: icons.Info(), TrailingIcon: icons.AppWindow(), OnInvoke: func(id string) { requestOriginal(id, "details") }},
	}
	row := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(48), style.Align(style.Center), style.Gap(theme.SpaceControl))
	row.OnShortcut(0, ui.KeyF2, func() { requestOriginal(originalObjectID, "rename") })
	row.OnShortcut(ui.Alt, ui.KeyE, func() { requestOriginal(originalObjectID, "export") })
	row.Children(func() {
		ui.Box().Style(
			style.Size(36),
			style.NoShrink(true),
			theme.Style(func(tok *theme.Tokens) style.Attr { return style.Radius(tok.Radius.Card) }),
			style.Background(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Text.Muted.Alpha(0.1) })),
			style.Align(style.Center),
			style.Justify(style.Center),
		).Children(func() {
			ui.Icon(brands.OpenAI()).Style(
				style.Size(20),
				style.TextColor(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Text.Muted })),
			).AccessHidden(true)
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
			ui.Text("Component and menu layout design").Style(
				theme.TextRoleStyle(theme.TextBody),
				style.FontWeight(600),
				style.SingleLine(true),
				style.MinWidth(0),
			)
			ui.Text("Workspace · mila-ui").Style(
				theme.TextRoleStyle(theme.TextCaption),
				style.TextColor(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Text.Muted })),
				style.SingleLine(true),
				style.MinWidth(0),
			)
		})
		menu.ActionMenu(&model.SessionMenu, menu.ActionMenuOptions{
			ObjectID:     prop.Str(originalObjectID),
			Title:        prop.Str("Component and menu layout design"),
			Detail:       prop.Str("Workspace · mila-ui"),
			HeaderIcon:   brands.OpenAI,
			TriggerLabel: prop.Str("Session actions"),
			Actions:      func() []menu.ActionItem { return actions },
		}, ui.Element{})
	})
}

// WorktreeMenu01 demonstrates a Git worktree action menu bound to a worktree row.
//
//mila:example WorktreeActionMenu-01
func WorktreeMenu01(
	model *Model,
	wt WorktreeItem,
	worktreeRow ui.Element,
	externalTargets []sidebar.WorktreeExternalApp,
	openExternal func(string, string),
	dispatchAction func(string, sidebar.WorktreeMenuActionID),
) {
	// Retain one *menu.ActionMenuState per worktree ID and window; call Dismiss() to close active popups.
	sidebar.WorktreeActionMenu(model.WorktreeMenuState(wt.ID), sidebar.WorktreeMenuOptions{
		ObjectID:       wt.ID,
		Branch:         prop.Str("feat/session-nav"),
		BaseBranch:     prop.Str("main"),
		Ahead:          prop.IntVal(0),
		Behind:         prop.IntVal(1),
		HasRemote:      prop.True,
		HasUpstream:    prop.True,
		ExternalApps:   func() []sidebar.WorktreeExternalApp { return externalTargets },
		OnOpenExternal: openExternal,
		OnAction:       dispatchAction,
	}, worktreeRow)
}
