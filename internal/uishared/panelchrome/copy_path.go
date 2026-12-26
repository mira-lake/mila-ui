package panelchrome

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
)

const (
	copyPathMenuID = "copy-menu"
	copyPathAbsID  = "copy-abs-path"
	copyPathRelID  = "copy-rel-path"
	copyPathNameID = "copy-file-name"
)

// JoinRootPath resolves a workspace-relative path against rootPath using clean
// POSIX or Windows separators inferred from the supplied paths.
func JoinRootPath(rootPath, relPath string) string {
	return pathcore.JoinRoot(rootPath, relPath, pathcore.StyleAuto)
}

// RelativeToRootPath normalizes rawPath relative to rootPath when possible.
func RelativeToRootPath(rootPath, rawPath string) string {
	return pathcore.RelativeToRoot(rootPath, rawPath, pathcore.StyleAuto)
}

func copyPathFileName(rawPath string) string {
	if rawPath == "" {
		return ""
	}
	return pathcore.LiteralBase(rawPath)
}

// CopyPathValue writes value to the current window clipboard and reports it via onCopy.
func CopyPathValue(value string, onCopy func(string)) {
	if value == "" {
		return
	}
	ui.Current().WriteClipboard(value)
	if onCopy != nil {
		onCopy(value)
	}
}

// HandleCopyPathAction handles a menu action from CopyPathMenuEntry.
func HandleCopyPathAction(actionID, rootPath, filePath string, onCopy func(string)) bool {
	switch actionID {
	case copyPathAbsID:
		CopyPathValue(JoinRootPath(rootPath, filePath), onCopy)
		return true
	case copyPathRelID, "copy-path":
		CopyPathValue(RelativeToRootPath(rootPath, filePath), onCopy)
		return true
	case copyPathNameID:
		CopyPathValue(copyPathFileName(filePath), onCopy)
		return true
	default:
		return false
	}
}

// CopyPathMenuEntry builds the shared Copy > Absolute Path / Relative Path / File Name submenu.
func CopyPathMenuEntry(c *ui.Context, filePath string, includeShortcuts bool) menu.Entry {
	absEntry := menu.Entry{
		ID:    copyPathAbsID,
		Label: TextIn(c, "threadPanelCopyAbsPath", nil),
	}
	relEntry := menu.Entry{
		ID:    copyPathRelID,
		Label: TextIn(c, "threadPanelCopyRelPath", nil),
	}
	if includeShortcuts {
		absEntry.Shortcut = &menu.MenuShortcut{
			Hint:      ShortcutHint("⌥⌘C", "Ctrl+Alt+C"),
			Modifiers: ui.Cmd | ui.Alt,
			Key:       ui.KeyC,
		}
		relEntry.Shortcut = &menu.MenuShortcut{
			Hint:      ShortcutHint("⇧⌥⌘C", "Ctrl+Shift+Alt+C"),
			Modifiers: ui.Cmd | ui.Shift | ui.Alt,
			Key:       ui.KeyC,
		}
	}
	return menu.Entry{
		ID:       copyPathMenuID,
		Label:    TextIn(c, "threadPanelCopyMenu", nil),
		Icon:     icons.Copy(),
		Disabled: filePath == "",
		Children: []menu.MenuGroup{
			{
				ID: "copy-path-options",
				Items: []menu.Entry{
					absEntry,
					relEntry,
					{
						ID:    copyPathNameID,
						Label: TextIn(c, "threadPanelCopyFileName", nil),
					},
				},
			},
		},
	}
}
