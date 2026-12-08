package threadpanel

import (
	"strconv"

	"github.com/egoist/mygo/ui"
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
	c *ui.Context,
	state *FilesState,
	prefs *FilesPrefs,
	data FilesData,
	o FilesOptions,
	readOnly, wide, inlineNarrowTree, treeVisible, reduced bool,
) {
	state.treeMenuChecked = treeVisible || inlineNarrowTree
	posLeft := prefs.EffectiveTreePosition() == FilesTreeLeft
	posRight := !posLeft
	posValue := panelText(c, "threadPanelFilesMenuPosRight", nil)
	if posLeft {
		posValue = panelText(c, "threadPanelFilesMenuPosLeft", nil)
	}

	navItems := []menu.Entry{
		{
			ID:    "go-to-file",
			Label: panelText(c, "threadPanelFilesMenuGoToFile", nil),
			Icon:  icons.Search(),
			Shortcut: &menu.MenuShortcut{
				Hint:      filesShortcutHint("⌘P", "Ctrl+P"),
				Modifiers: ui.Cmd,
				Key:       ui.KeyP,
			},
		},
		{
			ID:       "toggle-tree",
			Label:    panelText(c, "threadPanelFilesMenuShowTree", nil),
			Icon:     icons.FolderTree(),
			Control:  menu.MenuControlSwitch,
			Checked:  &state.treeMenuChecked,
			Disabled: inlineNarrowTree,
			Shortcut: &menu.MenuShortcut{
				Hint:      filesShortcutHint("⇧⌘Y", "Ctrl+Shift+Y"),
				Modifiers: ui.Cmd | ui.Shift,
				Key:       ui.KeyY,
			},
		},
		{
			ID:    "tree-position",
			Label: panelText(c, "threadPanelFilesMenuTreePosition", nil),
			Value: posValue,
			Children: []menu.MenuGroup{
				{
					ID: "tree-position-options",
					Items: []menu.Entry{
						{
							ID:       "tree-pos-right",
							Label:    panelText(c, "threadPanelFilesMenuPosRight", nil),
							Selected: &posRight,
						},
						{
							ID:       "tree-pos-left",
							Label:    panelText(c, "threadPanelFilesMenuPosLeft", nil),
							Selected: &posLeft,
						},
					},
				},
			},
		},
		{
			ID:      "preview-tab",
			Label:   panelText(c, "threadPanelFilesMenuPreviewTab", nil),
			Control: menu.MenuControlSwitch,
			Checked: &state.PreviewTab,
		},
		{
			ID:       "collapse-all",
			Label:    panelText(c, "threadPanelFilesMenuCollapseAll", nil),
			Icon:     icons.ChevronsDownUp(),
			Disabled: len(data.Tree) == 0,
		},
	}
	if data.Document != nil && data.Document.Path != "" {
		navItems = append(navItems, copyPathMenuEntry(c, data.Document.Path, true))
	}

	groups := []menu.MenuGroup{
		{
			ID:    "navigation",
			Label: panelText(c, "threadPanelFilesMenuNav", nil),
			Items: navItems,
		},
	}
	groups = append(groups, buildFilesEditorOptionGroups(c, &prefs.AutoSave, &prefs.Editor, &state.editorMenu, !readOnly && o.OnSave != nil)...)

	services := c.Services()
	activeDocPath := ""
	if data.Document != nil {
		activeDocPath = data.Document.Path
	}
	rootPath := data.RootPath
	optionsLabel := panelText(c, "threadPanelFilesOptions", nil)
	menu.DropdownMenu(c.Key("options-menu"), &state.optionsMenuOpen, groups, menu.Options{
		Label:     optionsLabel,
		Placement: menu.MenuBelowEnd,
		MaxHeight: 600,
		Trigger: button.Options{
			Icon: icons.Ellipsis(),
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				IconOnly:     true,
				ReduceMotion: reduced,
			},
		},
		OnAction: func(id string) {
			if activeDocPath != "" && handleCopyPathAction(services, id, rootPath, activeDocPath, o.OnCopyPath) {
				return
			}
			switch id {
			case "go-to-file":
				requestFilesSearchFocus(c, state, prefs, o.OnPrefsChange, wide, inlineNarrowTree, treeVisible)
			case "toggle-tree":
				if inlineNarrowTree {
					return
				}
				if wide {
					if !state.treeMenuChecked && c != nil && (state.dockedTreeHandle.FocusWithin(c) || state.treeDividerHandle.FocusWithin(c)) {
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
					closeNarrowFilesTree(c, state, true)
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
				if !state.PreviewTab {
					state.PreviewPath = ""
				}
			case "collapse-all":
				state.Tree.CollapseAll()
			default:
				if handleFilesEditorOptionAction(id, &prefs.AutoSave, &prefs.Editor, &state.editorMenu, state.cancelAutoSave, func() {
					state.applyEditorPrefs(prefs)
				}) {
					notifyFilesPrefsChange(o.OnPrefsChange, prefs)
				}
			}
		},
	}).Tooltip(optionsLabel)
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
	tabValue := panelText(c, "threadPanelFilesMenuTabAuto", nil)
	if tabSize > 0 {
		tabValue = strconv.Itoa(tabSize)
	}

	var groups []menu.MenuGroup
	if showAutoSave && autoSave != nil {
		groups = append(groups, menu.MenuGroup{
			ID:    "saving",
			Label: panelText(c, "threadPanelFilesMenuSaving", nil),
			Items: []menu.Entry{
				{
					ID:      "auto-save",
					Label:   panelText(c, "threadPanelFilesMenuAutoSave", nil),
					Control: menu.MenuControlSwitch,
					Checked: autoSave,
				},
			},
		})
	}
	groups = append(groups, menu.MenuGroup{
		ID:    "editor-view",
		Label: panelText(c, "threadPanelFilesMenuEditorView", nil),
		Items: []menu.Entry{
			{
				ID:      "word-wrap",
				Label:   panelText(c, "threadPanelFilesMenuWordWrap", nil),
				Control: menu.MenuControlSwitch,
				Checked: &flags.softWrap,
			},
			{
				ID:      "line-numbers",
				Label:   panelText(c, "threadPanelFilesMenuLineNumbers", nil),
				Control: menu.MenuControlSwitch,
				Checked: &flags.lineNumbers,
			},
			{
				ID:      "indent-guides",
				Label:   panelText(c, "threadPanelFilesMenuIndentGuides", nil),
				Control: menu.MenuControlSwitch,
				Checked: &flags.indentGuides,
			},
			{
				ID:      "show-whitespace",
				Label:   panelText(c, "threadPanelFilesMenuShowWhitespace", nil),
				Control: menu.MenuControlSwitch,
				Checked: &prefs.ShowWhitespace,
			},
			{
				ID:    "tab-size",
				Label: panelText(c, "threadPanelFilesMenuTabSize", nil),
				Value: tabValue,
				Children: []menu.MenuGroup{
					{
						ID: "tab-size-options",
						Items: []menu.Entry{
							{ID: "tab-size-0", Label: panelText(c, "threadPanelFilesMenuTabAuto", nil), Selected: &tabAuto},
							{ID: "tab-size-2", Label: "2", Selected: &tab2},
							{ID: "tab-size-4", Label: "4", Selected: &tab4},
							{ID: "tab-size-8", Label: "8", Selected: &tab8},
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
		if autoSave != nil && !*autoSave && onCancelAutoSave != nil {
			onCancelAutoSave()
		}
		return true
	case "word-wrap":
		prefs.SetSoftWrap(flags.softWrap)
		if onApplyPrefs != nil {
			onApplyPrefs()
		}
		return true
	case "line-numbers":
		prefs.SetLineNumbers(flags.lineNumbers)
		if onApplyPrefs != nil {
			onApplyPrefs()
		}
		return true
	case "indent-guides":
		prefs.SetIndentGuides(flags.indentGuides)
		if onApplyPrefs != nil {
			onApplyPrefs()
		}
		return true
	case "show-whitespace":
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

func requestFilesSearchFocus(c *ui.Context, state *FilesState, prefs *FilesPrefs, onPrefsChange func(FilesPrefs), wide, inlineNarrowTree, treeVisible bool) {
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
		c.Invalidate()
	}
}
