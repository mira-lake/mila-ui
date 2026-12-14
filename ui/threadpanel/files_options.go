package threadpanel

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
)

type filesEditorMenuBools struct {
	softWrap     bool
	lineNumbers  bool
	indentGuides bool
}

func renderFilesOptionsMenu(
	state *FilesState,
	prefs *FilesPrefs,
	snapReader ui.Reader[*filesViewSnap],
	o FilesOptions,
) {
	c := ui.Current()
	openSig := state.bindBool(&state.optionsMenuOpen)
	readers.WatchUint64(func() uint64 { return state.changes() }, func(_, _ uint64) {
		openSig.Set(state.optionsMenuOpen)
	})
	readers.WatchBool(c.WindowHidden().Get, func(hidden, _ bool) {
		if hidden {
			openSig.Set(false)
		}
	})

	groups := func() []menu.MenuGroup {
		_ = c.Locale()
		snap := snapReader.Get()
		state.treeMenuChecked = snap.treeVisible || snap.inlineNarrowTree
		posLeft := prefs.EffectiveTreePosition() == FilesTreeLeft
		posRight := !posLeft
		posValue := panelTextIn(c, "threadPanelFilesMenuPosRight", nil)
		if posLeft {
			posValue = panelTextIn(c, "threadPanelFilesMenuPosLeft", nil)
		}

		navItems := []menu.Entry{
			{
				ID:    "go-to-file",
				Label: panelTextIn(c, "threadPanelFilesMenuGoToFile", nil),
				Icon:  icons.Search(),
				Shortcut: &menu.MenuShortcut{
					Hint:      filesShortcutHint("⌘P", "Ctrl+P"),
					Modifiers: ui.Cmd,
					Key:       ui.KeyP,
				},
			},
			{
				ID:       "toggle-tree",
				Label:    panelTextIn(c, "threadPanelFilesMenuShowTree", nil),
				Icon:     icons.FolderTree(),
				Control:  menu.MenuControlSwitch,
				Checked:  ui.NewSignal(state.treeMenuChecked),
				Disabled: snap.inlineNarrowTree,
				Shortcut: &menu.MenuShortcut{
					Hint:      filesShortcutHint("⇧⌘Y", "Ctrl+Shift+Y"),
					Modifiers: ui.Cmd | ui.Shift,
					Key:       ui.KeyY,
				},
			},
			{
				ID:    "tree-position",
				Label: panelTextIn(c, "threadPanelFilesMenuTreePosition", nil),
				Value: posValue,
				Children: []menu.MenuGroup{
					{
						ID: "tree-position-options",
						Items: []menu.Entry{
							{
								ID:       "tree-pos-right",
								Label:    panelTextIn(c, "threadPanelFilesMenuPosRight", nil),
								Selected: ui.NewSignal(posRight),
							},
							{
								ID:       "tree-pos-left",
								Label:    panelTextIn(c, "threadPanelFilesMenuPosLeft", nil),
								Selected: ui.NewSignal(posLeft),
							},
						},
					},
				},
			},
			{
				ID:      "preview-tab",
				Label:   panelTextIn(c, "threadPanelFilesMenuPreviewTab", nil),
				Control: menu.MenuControlSwitch,
				Checked: ui.NewSignal(state.PreviewTab),
			},
			{
				ID:       "collapse-all",
				Label:    panelTextIn(c, "threadPanelFilesMenuCollapseAll", nil),
				Icon:     icons.ChevronsDownUp(),
				Disabled: len(snap.data.Tree) == 0,
			},
		}
		if snap.data.Document != nil && snap.data.Document.Path != "" {
			navItems = append(navItems, copyPathMenuEntry(c, snap.data.Document.Path, true))
		}

		out := []menu.MenuGroup{
			{
				ID:    "navigation",
				Label: panelTextIn(c, "threadPanelFilesMenuNav", nil),
				Items: navItems,
			},
		}
		return append(out, buildFilesEditorOptionGroups(c, &prefs.AutoSave, &prefs.Editor, &state.editorMenu, !snap.readOnly && o.OnSave != nil)...)
	}

	optionsLabel := i18n.Live(c, "threadPanelFilesOptions")
	menu.DropdownMenu(openSig, groups, menu.Options{
		Label:     optionsLabel,
		Placement: menu.MenuBelowEnd,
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
			if activeDocPath != "" && handleCopyPathAction(id, snap.data.RootPath, activeDocPath, o.OnCopyPath) {
				return
			}
			switch id {
			case "go-to-file":
				requestFilesSearchFocus(state, prefs, o.OnPrefsChange, snap.wide, snap.inlineNarrowTree, snap.treeVisible)
			case "toggle-tree":
				state.treeMenuChecked = !state.treeMenuChecked
				if snap.inlineNarrowTree {
					return
				}
				if snap.wide {
					if !state.treeMenuChecked && c != nil && (state.dockedTreeHandle.FocusWithin() || state.treeDividerHandle.FocusWithin()) {
						state.treeFocusPending = true
					}
					nextClosed := !state.treeMenuChecked
					if prefs.TreeClosed != nextClosed {
						prefs.TreeClosed = nextClosed
						notifyFilesPrefsChange(o.OnPrefsChange, prefs)
					}
				} else if state.treeMenuChecked {
					state.narrowTreeView = true
					state.narrowTreeJustOpened = true
				} else {
					closeNarrowFilesTree(state, true)
				}
			case "tree-pos-right":
				if prefs.EffectiveTreePosition() != FilesTreeRight {
					prefs.TreePosition = FilesTreeRight
					notifyFilesPrefsChange(o.OnPrefsChange, prefs)
				}
			case "tree-pos-left":
				if prefs.EffectiveTreePosition() != FilesTreeLeft {
					prefs.TreePosition = FilesTreeLeft
					notifyFilesPrefsChange(o.OnPrefsChange, prefs)
				}
			case "preview-tab":
				state.PreviewTab = !state.PreviewTab
				if !state.PreviewTab {
					state.PreviewPath = ""
				}
			case "collapse-all":
				state.Tree.CollapseAll()
			default:
				if handleFilesEditorOptionAction(id, &prefs.AutoSave, &prefs.Editor, &state.editorMenu, func() { state.cancelAutoSave() }, func() {
					state.applyEditorPrefs(prefs)
				}) {
					notifyFilesPrefsChange(o.OnPrefsChange, prefs)
				}
			}
		},
	}).Key("options-menu").Tooltip(optionsLabel)
}

func buildFilesEditorOptionGroups(c *ui.Context, autoSave *bool, prefs *FilesEditorPrefs, flags *filesEditorMenuBools, showAutoSave bool) []menu.MenuGroup {
	flags.softWrap = prefs.SoftWrap()
	flags.lineNumbers = prefs.LineNumbers()
	flags.indentGuides = prefs.IndentGuides()

	tabSize := normalizeFilesTabSize(prefs.TabSize)
	tabAuto := tabSize == 0
	tab2 := tabSize == 2
	tab4 := tabSize == 4
	tab8 := tabSize == 8
	tabValue := panelTextIn(c, "threadPanelFilesMenuTabAuto", nil)
	if tabSize > 0 {
		tabValue = strconv.Itoa(tabSize)
	}

	var groups []menu.MenuGroup
	if showAutoSave && autoSave != nil {
		groups = append(groups, menu.MenuGroup{
			ID:    "saving",
			Label: panelTextIn(c, "threadPanelFilesMenuSaving", nil),
			Items: []menu.Entry{
				{
					ID:      "auto-save",
					Label:   panelTextIn(c, "threadPanelFilesMenuAutoSave", nil),
					Control: menu.MenuControlSwitch,
					Checked: ui.NewSignal(*autoSave),
				},
			},
		})
	}
	groups = append(groups, menu.MenuGroup{
		ID:    "editor-view",
		Label: panelTextIn(c, "threadPanelFilesMenuEditorView", nil),
		Items: []menu.Entry{
			{
				ID:      "word-wrap",
				Label:   panelTextIn(c, "threadPanelFilesMenuWordWrap", nil),
				Control: menu.MenuControlSwitch,
				Checked: ui.NewSignal(flags.softWrap),
			},
			{
				ID:      "line-numbers",
				Label:   panelTextIn(c, "threadPanelFilesMenuLineNumbers", nil),
				Control: menu.MenuControlSwitch,
				Checked: ui.NewSignal(flags.lineNumbers),
			},
			{
				ID:      "indent-guides",
				Label:   panelTextIn(c, "threadPanelFilesMenuIndentGuides", nil),
				Control: menu.MenuControlSwitch,
				Checked: ui.NewSignal(flags.indentGuides),
			},
			{
				ID:      "show-whitespace",
				Label:   panelTextIn(c, "threadPanelFilesMenuShowWhitespace", nil),
				Control: menu.MenuControlSwitch,
				Checked: ui.NewSignal(prefs.ShowWhitespace),
			},
			{
				ID:    "tab-size",
				Label: panelTextIn(c, "threadPanelFilesMenuTabSize", nil),
				Value: tabValue,
				Children: []menu.MenuGroup{
					{
						ID: "tab-size-options",
						Items: []menu.Entry{
							{ID: "tab-size-0", Label: panelTextIn(c, "threadPanelFilesMenuTabAuto", nil), Selected: ui.NewSignal(tabAuto)},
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

func handleFilesEditorOptionAction(id string, autoSave *bool, prefs *FilesEditorPrefs, flags *filesEditorMenuBools, onCancelAutoSave, onApplyPrefs func()) bool {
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
		prefs.SetSoftWrap(!flags.softWrap)
		if onApplyPrefs != nil {
			onApplyPrefs()
		}
		return true
	case "line-numbers":
		prefs.SetLineNumbers(!flags.lineNumbers)
		if onApplyPrefs != nil {
			onApplyPrefs()
		}
		return true
	case "indent-guides":
		prefs.SetIndentGuides(!flags.indentGuides)
		if onApplyPrefs != nil {
			onApplyPrefs()
		}
		return true
	case "show-whitespace":
		prefs.ShowWhitespace = !prefs.ShowWhitespace
		if onApplyPrefs != nil {
			onApplyPrefs()
		}
		return true
	case "tab-size-0":
		if normalizeFilesTabSize(prefs.TabSize) == 0 && prefs.TabSize == 0 {
			return false
		}
		prefs.TabSize = 0
		if onApplyPrefs != nil {
			onApplyPrefs()
		}
		return true
	case "tab-size-2":
		if prefs.TabSize == 2 {
			return false
		}
		prefs.TabSize = 2
		if onApplyPrefs != nil {
			onApplyPrefs()
		}
		return true
	case "tab-size-4":
		if prefs.TabSize == 4 {
			return false
		}
		prefs.TabSize = 4
		if onApplyPrefs != nil {
			onApplyPrefs()
		}
		return true
	case "tab-size-8":
		if prefs.TabSize == 8 {
			return false
		}
		prefs.TabSize = 8
		if onApplyPrefs != nil {
			onApplyPrefs()
		}
		return true
	default:
		return false
	}
}

func requestFilesSearchFocus(state *FilesState, prefs *FilesPrefs, onPrefsChange func(FilesPrefs), wide, inlineNarrowTree, treeVisible bool) {
	c := ui.Current()
	if !inlineNarrowTree && !treeVisible {
		if wide {
			if prefs.TreeClosed {
				prefs.TreeClosed = false
				notifyFilesPrefsChange(onPrefsChange, prefs)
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
