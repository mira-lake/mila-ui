package filepanel

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func (state *State) bindMenuOpen(field *bool, gate *overlay.AvailabilityGate) *ui.Signal[bool] {
	open := state.updates.BindBool(field)
	readers.WatchBool(func() bool { return gate.Get().Hidden }, func(hidden, _ bool) {
		if hidden {
			open.Set(false)
		}
	})
	return open
}

func renderFilesOptionsMenu(
	state *State,
	prefs *Prefs,
	snapReader ui.Reader[*filesViewSnap],
	gate *overlay.AvailabilityGate,
	o Options,
) {
	c := ui.Current()
	openSig := state.bindMenuOpen(&state.optionsMenuOpen, gate)

	groups := func() []menu.MenuGroup {
		_ = c.Locale()
		snap := snapReader.Get()

		posLeft := prefs.EffectiveTreePosition() == TreeLeft
		posRight := !posLeft
		posValue := panelchrome.TextIn(c, "threadPanelFilesMenuPosRight", nil)
		if posLeft {
			posValue = panelchrome.TextIn(c, "threadPanelFilesMenuPosLeft", nil)
		}

		navItems := []menu.Entry{
			{
				ID: "go-to-file", Disabled: snap.treeToggleDisabled() && !snap.treeVisible,
				Label: panelchrome.TextIn(c, "threadPanelFilesMenuGoToFile", nil),
				Icon:  icons.Search(),
				Shortcut: &menu.MenuShortcut{
					Hint:      panelchrome.ShortcutHint("⌘P", "Ctrl+P"),
					Modifiers: ui.Cmd,
					Key:       ui.KeyP,
				},
			},
			{
				ID:       "toggle-tree",
				Label:    panelchrome.TextIn(c, "threadPanelFilesMenuShowTree", nil),
				Icon:     icons.FolderTree(),
				Control:  menu.ControlSwitch,
				Checked:  ui.NewSignal(snap.treeVisible),
				Disabled: snap.treeToggleDisabled(),
				Shortcut: &menu.MenuShortcut{
					Hint:      panelchrome.ShortcutHint("⇧⌘Y", "Ctrl+Shift+Y"),
					Modifiers: ui.Cmd | ui.Shift,
					Key:       ui.KeyY,
				},
			},
			{
				ID:    "tree-position",
				Label: panelchrome.TextIn(c, "threadPanelFilesMenuTreePosition", nil),
				Value: posValue,
				Children: []menu.MenuGroup{
					{
						ID: "tree-position-options",
						Items: []menu.Entry{
							{
								ID:       "tree-pos-right",
								Label:    panelchrome.TextIn(c, "threadPanelFilesMenuPosRight", nil),
								Selected: ui.NewSignal(posRight),
							},
							{
								ID:       "tree-pos-left",
								Label:    panelchrome.TextIn(c, "threadPanelFilesMenuPosLeft", nil),
								Selected: ui.NewSignal(posLeft),
							},
						},
					},
				},
			},
			{
				ID:      "preview-tab",
				Label:   panelchrome.TextIn(c, "threadPanelFilesMenuPreviewTab", nil),
				Control: menu.ControlSwitch,
				Checked: ui.NewSignal(state.PreviewTab),
			},
			{
				ID:       "collapse-all",
				Label:    panelchrome.TextIn(c, "threadPanelFilesMenuCollapseAll", nil),
				Icon:     icons.ChevronsDownUp(),
				Disabled: !snap.treeVisible || len(snap.data.Tree) == 0,
			},
		}
		if snap.data.Document != nil && snap.data.Document.Path != "" {
			navItems = append(navItems, panelchrome.CopyPathMenuEntry(c, snap.data.Document.Path, true))
		}

		out := []menu.MenuGroup{
			{
				ID:    "navigation",
				Label: panelchrome.TextIn(c, "threadPanelFilesMenuNav", nil),
				Items: navItems,
			},
		}
		return append(out, buildFilesEditorOptionGroups(c, &prefs.AutoSave, &prefs.Editor, !snap.readOnly && o.OnSave != nil)...)
	}

	optionsLabel := i18n.Live(c, "threadPanelFilesOptions")
	menu.DropdownMenu(openSig, groups, menu.Options{
		Label:     optionsLabel,
		Placement: menu.BelowEnd,
		MaxHeight: 600,
		Trigger: button.Options{
			Icon: icons.Ellipsis,
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			},
		},
		OnAction: func(id string) {
			snap := snapReader.Peek()
			defer state.Refresh()
			switch id {
			case "auto-save", "word-wrap", "line-numbers", "indent-guides", "show-whitespace", "preview-tab", "toggle-tree":
				openSig.Set(true)
			default:
				openSig.Set(false)
			}
			activeDocPath := ""
			if snap.data.Document != nil {
				activeDocPath = snap.data.Document.Path
			}
			if activeDocPath != "" && panelchrome.HandleCopyPathAction(id, snap.data.RootPath, activeDocPath, o.OnCopyPath) {
				return
			}
			switch id {
			case "go-to-file":
				requestFilesSearchFocus(state, prefs, o.OnPrefsChange, snap.wide, snap.inlineNarrowTree, snap.treeVisible)
			case "toggle-tree":
				if !snap.treeToggleDisabled() {
					toggleFilesTree(state, prefs, o.OnPrefsChange, snap.wide, snap.treeVisible)
				}
			case "tree-pos-right":
				if prefs.EffectiveTreePosition() != TreeRight {
					prefs.TreePosition = TreeRight
					notifyPrefsChange(o.OnPrefsChange, prefs)
				}
			case "tree-pos-left":
				if prefs.EffectiveTreePosition() != TreeLeft {
					prefs.TreePosition = TreeLeft
					notifyPrefsChange(o.OnPrefsChange, prefs)
				}
			case "preview-tab":
				state.PreviewTab = !state.PreviewTab
				if !state.PreviewTab {
					state.PreviewPath = ""
				}
			case "collapse-all":
				state.Tree.CollapseAll()
			default:
				if handleFilesEditorOptionAction(id, &prefs.AutoSave, &prefs.Editor, func() { state.cancelAutoSave() }, func() {
					state.applyEditorPrefs(prefs)
				}) {
					notifyPrefsChange(o.OnPrefsChange, prefs)
				}
			}
		},
	}).Key("options-menu").Tooltip(optionsLabel)
}

func buildFilesEditorOptionGroups(c *ui.Context, autoSave *bool, prefs *EditorPrefs, showAutoSave bool) []menu.MenuGroup {
	tabSize := normalizeFilesTabSize(prefs.TabSize)
	tabAuto := tabSize == 0
	tab2 := tabSize == 2
	tab4 := tabSize == 4
	tab8 := tabSize == 8
	tabValue := panelchrome.TextIn(c, "threadPanelFilesMenuTabAuto", nil)
	if tabSize > 0 {
		tabValue = strconv.Itoa(tabSize)
	}

	var groups []menu.MenuGroup
	if showAutoSave && autoSave != nil {
		groups = append(groups, menu.MenuGroup{
			ID:    "saving",
			Label: panelchrome.TextIn(c, "threadPanelFilesMenuSaving", nil),
			Items: []menu.Entry{
				{
					ID:      "auto-save",
					Label:   panelchrome.TextIn(c, "threadPanelFilesMenuAutoSave", nil),
					Control: menu.ControlSwitch,
					Checked: ui.NewSignal(*autoSave),
				},
			},
		})
	}
	groups = append(groups, menu.MenuGroup{
		ID:    "editor-view",
		Label: panelchrome.TextIn(c, "threadPanelFilesMenuEditorView", nil),
		Items: []menu.Entry{
			{
				ID:      "word-wrap",
				Label:   panelchrome.TextIn(c, "threadPanelFilesMenuWordWrap", nil),
				Control: menu.ControlSwitch,
				Checked: ui.NewSignal(prefs.SoftWrap()),
			},
			{
				ID:      "line-numbers",
				Label:   panelchrome.TextIn(c, "threadPanelFilesMenuLineNumbers", nil),
				Control: menu.ControlSwitch,
				Checked: ui.NewSignal(prefs.LineNumbers()),
			},
			{
				ID:      "indent-guides",
				Label:   panelchrome.TextIn(c, "threadPanelFilesMenuIndentGuides", nil),
				Control: menu.ControlSwitch,
				Checked: ui.NewSignal(prefs.IndentGuides()),
			},
			{
				ID:      "show-whitespace",
				Label:   panelchrome.TextIn(c, "threadPanelFilesMenuShowWhitespace", nil),
				Control: menu.ControlSwitch,
				Checked: ui.NewSignal(prefs.ShowWhitespace),
			},
			{
				ID:    "tab-size",
				Label: panelchrome.TextIn(c, "threadPanelFilesMenuTabSize", nil),
				Value: tabValue,
				Children: []menu.MenuGroup{
					{
						ID: "tab-size-options",
						Items: []menu.Entry{
							{ID: "tab-size-0", Label: panelchrome.TextIn(c, "threadPanelFilesMenuTabAuto", nil), Selected: ui.NewSignal(tabAuto)},
							{ID: "tab-size-2", Label: "2", Selected: ui.NewSignal(tab2)},
							{ID: "tab-size-4", Label: "4", Selected: ui.NewSignal(tab4)},
							{ID: "tab-size-8", Label: "8", Selected: ui.NewSignal(tab8)},
						},
					},
				},
			},
		},
	})
	return groups
}

func handleFilesEditorOptionAction(id string, autoSave *bool, prefs *EditorPrefs, onCancelAutoSave, onApplyPrefs func()) bool {
	switch id {
	case "auto-save":
		if autoSave != nil {
			*autoSave = !*autoSave
		}
		if autoSave != nil && !*autoSave && onCancelAutoSave != nil {
			onCancelAutoSave()
		}
		return true
	case "word-wrap":
		prefs.SetSoftWrap(!prefs.SoftWrap())
	case "line-numbers":
		prefs.SetLineNumbers(!prefs.LineNumbers())
	case "indent-guides":
		prefs.SetIndentGuides(!prefs.IndentGuides())
	case "show-whitespace":
		prefs.ShowWhitespace = !prefs.ShowWhitespace
	case "tab-size-0", "tab-size-2", "tab-size-4", "tab-size-8":
		size := int(id[len(id)-1] - '0')
		if prefs.TabSize == size {
			return false
		}
		prefs.TabSize = size
	default:
		return false
	}
	if onApplyPrefs != nil {
		onApplyPrefs()
	}
	return true
}

func requestFilesSearchFocus(state *State, prefs *Prefs, onPrefsChange func(Prefs), wide, inlineNarrowTree, treeVisible bool) {
	c := ui.Current()
	if !inlineNarrowTree && !treeVisible {
		if wide {
			if prefs.TreeClosed {
				prefs.TreeClosed = false
				notifyPrefsChange(onPrefsChange, prefs)
			}
		} else {
			state.narrowTreeView = true
			state.narrowTreeJustOpened = true
		}
	}
	state.focusSearchPending = true
	if c != nil {
		state.Refresh()
	}
}
