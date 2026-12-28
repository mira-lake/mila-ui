package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Additional actions in the four-section session command menu.
const (
	// SessionActionLabel edits the session marker.
	SessionActionLabel SessionMenuActionID = "label"
	// SessionActionPin pins the session.
	SessionActionPin SessionMenuActionID = "pin"
	// SessionActionRename changes the session title.
	SessionActionRename SessionMenuActionID = "rename"
	// SessionActionMove moves the session to a project.
	SessionActionMove SessionMenuActionID = "move"
	// SessionActionCwd changes the working directory.
	SessionActionCwd SessionMenuActionID = "cwd"
	// SessionActionAddDir attaches another directory.
	SessionActionAddDir SessionMenuActionID = "add-dir"
	// SessionActionConfig opens provider preferences.
	SessionActionConfig SessionMenuActionID = "config"
	// SessionActionQueue opens the native queue.
	SessionActionQueue SessionMenuActionID = "queue"
	// SessionActionExport exports the session.
	SessionActionExport SessionMenuActionID = "export"
	// SessionActionResume reconnects to the session.
	SessionActionResume SessionMenuActionID = "resume"
	// SessionActionQuit releases runtime resources.
	SessionActionQuit SessionMenuActionID = "quit"
	// SessionActionDetails opens session information.
	SessionActionDetails SessionMenuActionID = "details"
)

type sessionCommand struct {
	id           SessionMenuActionID
	key, command string
	icon         func() *ui.SVG
	section      int
	host         bool
}

var sessionCommands = [...]sessionCommand{
	{SessionActionLabel, "sessionCommandLabel", "/tag", icons.Smile, 0, true},
	{SessionActionPin, "sessionCommandPin", "/pin", icons.Pin, 0, true},
	{SessionActionRename, "sessionCommandRename", "/rename", icons.Pencil, 0, false},
	{SessionActionMove, "sessionCommandMove", "/move", icons.Folder, 0, true},
	{SessionActionCwd, "sessionCommandCwd", "/cd", icons.FolderOpen, 1, false},
	{SessionActionAddDir, "sessionCommandAddDir", "--add-dir", icons.Folder, 1, false},
	{SessionActionFork, "sessionMenuFork", "/fork", icons.GitBranch, 1, false},
	{SessionActionConfig, "sessionCommandConfig", "--config", icons.SlidersHorizontal, 1, false},
	{SessionActionQueue, "sessionCommandQueue", "", icons.ListOrdered, 1, false},
	{SessionActionExport, "sessionCommandExport", "/export", icons.Download, 1, false},
	{SessionActionResume, "sessionCommandResume", "/resume", icons.RotateCcw, 2, false},
	{SessionActionQuit, "sessionCommandQuit", "/quit", icons.Square, 2, false},
	{SessionActionArchive, "sessionMenuHoldArchive", "/archive", icons.Archive, 2, false},
	{SessionActionDelete, "sessionMenuHoldDelete", "/delete", icons.Trash2, 2, false},
	{SessionActionDetails, "sessionCommandDetails", "/info", icons.Info, 3, true},
}

// CommandLabel returns the localized label for a session command, or an
// empty string for actions outside the command menu.
func (id SessionMenuActionID) CommandLabel() string {
	for _, spec := range sessionCommands {
		if spec.id == id {
			return i18n.TextFor(i18n.ResolveLocaleIn(mount.CurrentOrNil()), spec.key, nil)
		}
	}
	return ""
}

func sessionCommandItems(loc string, o SessionMenuOptions, extra int) []menu.ActionItem {
	var provider *ui.SVG
	if o.HeaderIcon != nil {
		provider = o.HeaderIcon()
	}
	pinned := prop.ReadBool(o.Pinned)
	items := make([]menu.ActionItem, 0, len(sessionCommands)+extra)
	for _, spec := range sessionCommands {
		labelKey := spec.key
		if spec.id == SessionActionPin && pinned {
			labelKey = "sessionCommandUnpin"
		}
		item := menu.ActionItem{
			ID: string(spec.id), Label: i18n.TextFor(loc, labelKey, nil),
			Command: spec.command, Icon: spec.icon(), Section: spec.section, TrailingIcon: provider,
		}
		if spec.host {
			item.TrailingIcon = icons.AppWindow()
		}
		switch spec.id {
		case SessionActionRename:
			item.Shortcut = &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2}
		case SessionActionQueue:
			item.Command = prop.ReadText(o.QueueCommand)
		case SessionActionExport:
			item.Shortcut = &menu.MenuShortcut{Hint: "Alt+E", Modifiers: ui.Alt, Key: ui.KeyE}
		case SessionActionArchive:
			item.HoldDuration = DefaultSessionDeleteHoldDuration
		case SessionActionDelete:
			item.Danger = true
			item.HoldDuration = o.HoldDuration
		}
		items = append(items, item)
	}
	return items
}
