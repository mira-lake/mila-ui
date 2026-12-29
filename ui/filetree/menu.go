package filetree

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

const (
	fileTreeOpenInTabID = "open-in-tab"
	fileTreeCopyMenuID  = "copy-menu"
	fileTreeCopyAbsID   = "copy-abs-path"
	fileTreeCopyRelID   = "copy-rel-path"
	fileTreeCopyNameID  = "copy-file-name"
)

// menuOpenSnapshot freezes the target identity, create directory, and top-level
// batch delete list captured when a file menu opens so mid-menu selection,
// hierarchy, or compaction changes never swap the command target or delete set.
type menuOpenSnapshot struct {
	open         bool
	modelID      uint64
	key          string
	item         Item
	createTarget Item
	deleteItems  []Item
}

func (m *fileTreeModel) captureMenuSnapshot(key string) menuOpenSnapshot {
	if m == nil {
		return menuOpenSnapshot{}
	}
	var createTarget Item
	if dirKey := m.Directory(key); dirKey != "" && m.node(dirKey) != nil {
		createTarget = m.keys.item(dirKey)
	}
	return menuOpenSnapshot{
		open:         true,
		modelID:      m.instanceID,
		key:          key,
		item:         m.keys.item(key),
		createTarget: createTarget,
		deleteItems:  m.deleteTargets(key),
	}
}

func (m *fileTreeModel) resolveCreateTarget(snap menuOpenSnapshot) (Item, bool) {
	if m == nil || !snap.open || m.instanceID != snap.modelID || snap.createTarget == (Item{}) {
		return Item{}, false
	}
	if m.nodeForItem(snap.item) == nil {
		return Item{}, false
	}
	key, ok := m.keys.lookup(snap.item)
	if !ok {
		return Item{}, false
	}
	dirKey := m.Directory(key)
	if dirKey == "" || m.keys.item(dirKey) != snap.createTarget {
		return Item{}, false
	}
	parent := m.nodeForItem(snap.createTarget)
	if parent == nil || !parent.Directory || parent.ReadOnly {
		return Item{}, false
	}
	return snap.createTarget, true
}

func (rt *treeRuntime) actionsMenuSnapshot() menuOpenSnapshot {
	_ = rt.actionsOpenSig.Get()
	_ = rt.actionsTargetSig.Get()
	_ = rt.viewTick.Get()
	if rt.actionsMenuSnap.open {
		return rt.actionsMenuSnap
	}
	if m := rt.boundModel; m != nil {
		return m.captureMenuSnapshot(m.current())
	}
	return menuOpenSnapshot{}
}

func (rt *treeRuntime) actionsMenuGroups() []menu.MenuGroup {
	return rt.fileMenuGroupsFor(rt.actionsMenuSnapshot())
}

func (rt *treeRuntime) actionsMenuTitle() string {
	return rt.menuTitleFor(rt.actionsMenuSnapshot())
}

func (rt *treeRuntime) runActionsMenu(action string) {
	snap := rt.actionsMenuSnap
	if !rt.actionsOpenSig.Peek() {
		rt.clearActionsMenuSnapshot()
	}
	rt.applyMenuActionForSnapshot(snap, action)
}

func (rt *treeRuntime) menuTitleFor(snap menuOpenSnapshot) string {
	m := rt.boundModel
	if m == nil || !snap.open || m.instanceID != snap.modelID {
		return ""
	}
	if n := m.nodeForItem(snap.item); n != nil {
		return n.Name
	}
	return ""
}

func (rt *treeRuntime) fileMenuGroupsFor(snap menuOpenSnapshot) []menu.MenuGroup {
	_ = rt.viewTick.Get()
	s, m := rt.st, rt.boundModel
	readOnly := prop.ReadBool(rt.o.ReadOnly)
	if s == nil || m == nil {
		return nil
	}
	var n *FileNode
	if snap.open && m.instanceID == snap.modelID {
		n = m.nodeForItem(snap.item)
	}
	writable := n != nil && !n.ReadOnly && !readOnly && rt.o.OnAction != nil && m.pending == nil
	_, createOK := m.resolveCreateTarget(snap)
	create := createOK && !readOnly && rt.o.OnAction != nil && m.pending == nil
	canDelete := writable && m.canDeleteItems(snap.deleteItems)
	deleteCount := ""
	if canDelete && len(snap.deleteItems) > 1 {
		deleteCount = strconv.Itoa(len(snap.deleteItems))
	}
	var groups []menu.MenuGroup
	if rt.o.OnOpenInTab != nil && n != nil && !n.Directory {
		groups = append(groups, menu.MenuGroup{
			ID: "open",
			Items: []menu.Entry{
				{ID: fileTreeOpenInTabID, Label: rt.text("OpenInTab"), Icon: icons.SquareArrowOutUpLeft()},
			},
		})
	}
	groups = append(groups, menu.MenuGroup{ID: "files", Items: []menu.Entry{
		{ID: string(FileTreeNewFile), Label: rt.text("NewFile"), Icon: icons.FilePlus(), Disabled: !create},
		{ID: string(FileTreeNewDirectory), Label: rt.text("NewDirectory"), Icon: icons.FolderPlus(), Disabled: !create},
		{ID: string(FileTreeRename), Label: rt.text("Rename"), Icon: icons.Pencil(), Shortcut: &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2}, Disabled: !writable},
		{
			ID:       fileTreeCopyMenuID,
			Label:    rt.text("Copy"),
			Icon:     icons.Copy(),
			Disabled: n == nil,
			Children: []menu.MenuGroup{
				{
					ID: "copy-path-options",
					Items: []menu.Entry{
						{ID: fileTreeCopyAbsID, Label: rt.text("CopyAbsPath"), Disabled: n == nil || n.Path == ""},
						{ID: fileTreeCopyRelID, Label: rt.text("CopyRelPath"), Disabled: n == nil || n.Path == ""},
						{ID: fileTreeCopyNameID, Label: rt.text("CopyFileName"), Disabled: n == nil || copyName(n) == ""},
					},
				},
			},
		},
		{ID: string(FileTreeDelete), Label: rt.text("Delete"), Icon: icons.Trash2(), Danger: true, Value: deleteCount, Disabled: !canDelete},
	}})
	return groups
}

func (rt *treeRuntime) applyMenuActionForSnapshot(snap menuOpenSnapshot, action string) {
	s, m := rt.st, rt.boundModel
	if !rt.alive || !snap.open || m == nil || m.instanceID != snap.modelID || !rt.canActFor(s, m) {
		return
	}
	s.prepare()
	n := m.nodeForItem(snap.item)
	if n == nil {
		return
	}
	item := snap.item
	rootPath := readers.PeekText(rt.o.RootPath)
	switch action {
	case fileTreeOpenInTabID:
		if rt.o.OnOpenInTab != nil && !n.Directory {
			rt.o.OnOpenInTab(item)
		}
		return
	case fileTreeCopyAbsID:
		rt.c.Clipboard().SetText(pathcore.JoinRoot(rootPath, item.Ref.Path, pathcore.StyleAuto))
		return
	case fileTreeCopyRelID:
		rt.c.Clipboard().SetText(pathcore.RelativeToRoot(rootPath, item.Ref.Path, pathcore.StyleAuto))
		return
	case fileTreeCopyNameID:
		if name := copyName(n); name != "" {
			rt.c.Clipboard().SetText(name)
		}
		return
	}
	if !rt.canWrite() {
		return
	}
	if FileTreeAction(action) != FileTreeDelete {
		if FileTreeAction(action) == FileTreeNewFile || FileTreeAction(action) == FileTreeNewDirectory {
			if createTarget, ok := m.resolveCreateTarget(snap); ok {
				s.edit(createTarget, FileTreeAction(action), rt)
			}
			return
		}
		s.edit(item, FileTreeAction(action), rt)
		return
	}
	if !m.canDeleteItems(snap.deleteItems) {
		return
	}
	if q, ok := s.Request(FileTreeDelete, item, snap.deleteItems, ""); ok {
		rt.o.OnAction(q)
	}
}

func copyName(n *FileNode) string {
	if n.Path != "" {
		return pathcore.LiteralBase(n.Path)
	}
	return n.Name
}

func (m *fileTreeModel) deleteTargets(key string) []Item {
	if m.node(key) == nil {
		return nil
	}
	if !m.chosen.Has(key) || m.chosen.Len() == 1 {
		return []Item{m.keys.item(key)}
	}
	keys := m.TopItems(m.Tree.Selection(&m.chosen))
	items := make([]Item, 0, len(keys))
	for _, k := range keys {
		if m.node(k) == nil {
			return nil
		}
		items = append(items, m.keys.item(k))
	}
	return items
}

func (m *fileTreeModel) canDeleteItems(items []Item) bool {
	if len(items) == 0 {
		return false
	}
	for _, it := range items {
		if n := m.nodeForItem(it); n == nil || n.ReadOnly {
			return false
		}
	}
	return true
}
