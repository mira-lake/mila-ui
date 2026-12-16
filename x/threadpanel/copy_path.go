package threadpanel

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

// joinRootPath resolves a workspace-relative path against rootPath using clean
// POSIX or Windows separators inferred from the supplied paths. Already
// absolute paths and empty rootPath fall back gracefully to relPath.
func joinRootPath(rootPath, relPath string) string {
	return pathcore.JoinRoot(rootPath, relPath, pathcore.StyleAuto)
}

func relativeToRootPath(rootPath, rawPath string) string {
	return pathcore.RelativeToRoot(rootPath, rawPath, pathcore.StyleAuto)
}

func copyPathFileName(rawPath string) string {
	if rawPath == "" {
		return ""
	}
	return pathcore.LiteralBase(rawPath)
}

func copyPathValue(value string, onCopy func(string)) {
	if value == "" {
		return
	}
	ui.Current().WriteClipboard(value)
	if onCopy != nil {
		onCopy(value)
	}
}

func handleCopyPathAction(actionID, rootPath, filePath string, onCopy func(string)) bool {
	switch actionID {
	case copyPathAbsID:
		copyPathValue(joinRootPath(rootPath, filePath), onCopy)
		return true
	case copyPathRelID, "copy-path":
		copyPathValue(relativeToRootPath(rootPath, filePath), onCopy)
		return true
	case copyPathNameID:
		copyPathValue(copyPathFileName(filePath), onCopy)
		return true
	default:
		return false
	}
}

func copyPathMenuEntry(c *ui.Context, filePath string, includeShortcuts bool) menu.Entry {
	absEntry := menu.Entry{
		ID:    copyPathAbsID,
		Label: panelTextIn(c, "threadPanelCopyAbsPath", nil),
	}
	relEntry := menu.Entry{
		ID:    copyPathRelID,
		Label: panelTextIn(c, "threadPanelCopyRelPath", nil),
	}
	if includeShortcuts {
		absEntry.Shortcut = &menu.MenuShortcut{
			Hint:      filesShortcutHint("⌥⌘C", "Ctrl+Alt+C"),
			Modifiers: ui.Cmd | ui.Alt,
			Key:       ui.KeyC,
		}
		relEntry.Shortcut = &menu.MenuShortcut{
			Hint:      filesShortcutHint("⇧⌥⌘C", "Ctrl+Shift+Alt+C"),
			Modifiers: ui.Cmd | ui.Shift | ui.Alt,
			Key:       ui.KeyC,
		}
	}
	return menu.Entry{
		ID:       copyPathMenuID,
		Label:    panelTextIn(c, "threadPanelCopyMenu", nil),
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
						Label: panelTextIn(c, "threadPanelCopyFileName", nil),
					},
				},
			},
		},
	}
}
