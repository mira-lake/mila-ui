package threadpanel

import (
	"strings"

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
	if relPath == "" {
		return ""
	}
	if rootPath == "" || pathcore.IsAbsolute(relPath, pathcore.StyleAuto) {
		return relPath
	}
	return pathcore.Join(rootPath, relPath, pathcore.StyleAuto)
}

func relativeToRootPath(rootPath, rawPath string) string {
	if rawPath == "" || rootPath == "" || !pathcore.IsAbsolute(rawPath, pathcore.StyleAuto) {
		return rawPath
	}
	style := pathcore.ResolveStyle(pathcore.StyleAuto, rootPath, rawPath)
	normRoot := pathcore.Normalize(rootPath, style)
	normRaw := pathcore.Normalize(rawPath, style)
	if normRoot == "" || normRaw == "" {
		return rawPath
	}
	prefix := pathcore.WithTrailingSep(normRoot, style)
	if len(normRaw) <= len(prefix) {
		return rawPath
	}
	if style == pathcore.StyleWindows {
		if strings.EqualFold(normRaw[:len(prefix)], prefix) {
			return normRaw[len(prefix):]
		}
		return rawPath
	}
	if strings.HasPrefix(normRaw, prefix) {
		return normRaw[len(prefix):]
	}
	return rawPath
}

func copyPathFileName(rawPath string) string {
	if rawPath == "" {
		return ""
	}
	return pathcore.LiteralBase(rawPath)
}

func copyPathValue(services ui.Services, value string, onCopy func(string)) {
	if value == "" {
		return
	}
	services.WriteClipboard(value)
	if onCopy != nil {
		onCopy(value)
	}
}

func handleCopyPathAction(services ui.Services, actionID, rootPath, filePath string, onCopy func(string)) bool {
	switch actionID {
	case copyPathAbsID:
		copyPathValue(services, joinRootPath(rootPath, filePath), onCopy)
		return true
	case copyPathRelID, "copy-path":
		copyPathValue(services, relativeToRootPath(rootPath, filePath), onCopy)
		return true
	case copyPathNameID:
		copyPathValue(services, copyPathFileName(filePath), onCopy)
		return true
	default:
		return false
	}
}

func copyPathMenuEntry(c *ui.Context, filePath string, includeShortcuts bool) menu.Entry {
	absEntry := menu.Entry{
		ID:    copyPathAbsID,
		Label: panelText(c, "threadPanelCopyAbsPath", nil),
	}
	relEntry := menu.Entry{
		ID:    copyPathRelID,
		Label: panelText(c, "threadPanelCopyRelPath", nil),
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
		Label:    panelText(c, "threadPanelCopyMenu", nil),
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
						Label: panelText(c, "threadPanelCopyFileName", nil),
					},
				},
			},
		},
	}
}
