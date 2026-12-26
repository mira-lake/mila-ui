package filetree

import (
	"strconv"
	"strings"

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

func (s *State) fileName(key string) string {
	if s == nil || key == "" {
		return ""
	}
	if m := s.model(); m != nil {
		if n := m.node(key); n != nil {
			return n.Name
		}
	}
	return ""
}

func (rt *treeRuntime) fileMenuGroups(key string) []menu.MenuGroup {
	_ = rt.viewTick.Get()
	s, m := rt.st, rt.boundModel
	readOnly := prop.ReadBool(rt.o.ReadOnly)
	if s == nil || m == nil {
		return nil
	}
	n := m.node(key)
	writable := n != nil && !n.ReadOnly && !readOnly && rt.o.OnAction != nil && m.pending == nil
	parent := m.node(m.Directory(key))
	create := parent != nil && !parent.ReadOnly && !readOnly && rt.o.OnAction != nil && m.pending == nil
	targets := m.deleteItems(key)
	deleteCount := ""
	if len(targets) > 1 {
		deleteCount = strconv.Itoa(len(targets))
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
		{ID: string(FileTreeDelete), Label: rt.text("Delete"), Icon: icons.Trash2(), Danger: true, Value: deleteCount, Disabled: !writable || len(targets) == 0},
	}})
	return groups
}

func (rt *treeRuntime) applyMenuAction(expectedModel uint64, key string, action string) {
	rt.applyMenuActionForItem(expectedModel, key, Item{}, action)
}

func (rt *treeRuntime) applyMenuActionForItem(expectedModel uint64, key string, expectedItem Item, action string) {
	s, m := rt.st, rt.boundModel
	if !rt.alive || m == nil || m.instanceID != expectedModel || !rt.canActFor(s, m) {
		return
	}
	if s.prepare().node(key) == nil {
		return
	}
	item := m.keys.item(key)
	if expectedItem != (Item{}) && item != expectedItem {
		return
	}
	rootPath := readers.PeekText(rt.o.RootPath)
	switch action {
	case fileTreeOpenInTabID:
		if rt.o.OnOpenInTab != nil && !m.node(key).Directory {
			rt.o.OnOpenInTab(item)
		}
		return
	case fileTreeCopyAbsID:
		rt.c.Clipboard().SetText(joinFileTreeRootPath(rootPath, item.Ref.Path))
		return
	case fileTreeCopyRelID:
		rt.c.Clipboard().SetText(relativeFileTreePath(rootPath, item.Ref.Path))
		return
	case fileTreeCopyNameID:
		if name := copyName(m.node(key)); name != "" {
			rt.c.Clipboard().SetText(name)
		}
		return
	case "copy-path":
		rt.c.Clipboard().SetText(item.Ref.Path)
		return
	}
	if readers.PeekBool(rt.o.ReadOnly) || rt.o.OnAction == nil {
		return
	}
	if FileTreeAction(action) != FileTreeDelete {
		targetKey := key
		if FileTreeAction(action) == FileTreeNewFile || FileTreeAction(action) == FileTreeNewDirectory {
			targetKey = m.Directory(key)
		}
		s.Edit(m.keys.item(targetKey), FileTreeAction(action))
		return
	}
	items := m.deleteItems(key)
	if len(items) == 0 {
		return
	}
	if q, ok := s.Request(FileTreeDelete, item, items, ""); ok {
		rt.o.OnAction(q)
	}
}

func copyName(n *FileNode) string {
	if n.Path != "" {
		return pathcore.LiteralBase(n.Path)
	}
	return n.Name
}

func (m *fileTreeModel) deleteItems(key string) []Item {
	if n := m.node(key); n == nil || n.ReadOnly {
		return nil
	}
	if !m.chosen.Has(key) || m.chosen.Len() == 1 {
		return []Item{m.keys.item(key)}
	}
	keys := m.TopItems(m.Tree.Selection(&m.chosen))
	items := make([]Item, len(keys))
	for i, k := range keys {
		if n := m.node(k); n == nil || n.ReadOnly {
			return nil
		}
		items[i] = m.keys.item(k)
	}
	return items
}

func joinFileTreeRootPath(rootPath, rawPath string) string {
	if rawPath == "" || rootPath == "" || pathcore.IsAbsolute(rawPath, pathcore.StyleAuto) {
		return rawPath
	}
	return pathcore.Join(rootPath, rawPath, pathcore.StyleAuto)
}

func relativeFileTreePath(rootPath, rawPath string) string {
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
