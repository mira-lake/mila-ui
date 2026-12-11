package filetree

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
)

const (
	fileTreeOpenInTabID = "open-in-tab"
	fileTreeCopyMenuID  = "copy-menu"
	fileTreeCopyAbsID   = "copy-abs-path"
	fileTreeCopyRelID   = "copy-rel-path"
	fileTreeCopyNameID  = "copy-file-name"
)

func (s *State) fileName(key Item) string {
	if s == nil || key == (Item{}) {
		return ""
	}
	if m := s.model(); m != nil {
		if n := m.Nodes[key]; n != nil {
			return n.Name
		}
	}
	return ""
}

func (rt *treeRuntime) fileMenuGroups(key Item) []menu.MenuGroup {
	_ = rt.viewTick.Get()
	s, m := rt.boundState, rt.boundModel
	readOnly := rt.readReadOnly()
	if s == nil || m == nil {
		return nil
	}
	n := m.Nodes[key]
	writable := n != nil && !n.ReadOnly && !readOnly && rt.o.OnAction != nil && m.pending == nil
	parent := m.Nodes[m.Directory(key)]
	create := parent != nil && !parent.ReadOnly && !readOnly && rt.o.OnAction != nil && m.pending == nil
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
						{ID: fileTreeCopyAbsID, Label: rt.text("CopyAbsPath")},
						{ID: fileTreeCopyRelID, Label: rt.text("CopyRelPath")},
						{ID: fileTreeCopyNameID, Label: rt.text("CopyFileName")},
					},
				},
			},
		},
		{ID: string(FileTreeDelete), Label: rt.text("Delete"), Icon: icons.Trash2(), Danger: true, Disabled: !writable},
	}})
	return groups
}

func (rt *treeRuntime) applyMenuAction(expectedGen uint64, key Item, action string) {
	if !rt.alive || rt.ownerGen.Peek() != expectedGen {
		return
	}
	s, m := rt.boundState, rt.boundModel
	if !rt.canActFor(s, m) {
		return
	}
	compact := ui.Untrack(rt.readCompact)
	if s.prepare(compact).Nodes[key] == nil {
		return
	}
	rootPath := ui.Untrack(rt.readRootPath)
	switch action {
	case fileTreeOpenInTabID:
		if rt.o.OnOpenInTab != nil && !m.Nodes[key].Directory {
			rt.o.OnOpenInTab(key)
		}
		return
	case fileTreeCopyAbsID:
		rt.c.Clipboard().SetText(joinFileTreeRootPath(rootPath, key.Ref.Path))
		return
	case fileTreeCopyRelID:
		rt.c.Clipboard().SetText(relativeFileTreePath(rootPath, key.Ref.Path))
		return
	case fileTreeCopyNameID:
		if key.Ref.Path != "" {
			rt.c.Clipboard().SetText(pathcore.LiteralBase(key.Ref.Path))
		}
		return
	case "copy-path":
		rt.c.Clipboard().SetText(key.Ref.Path)
		return
	}
	if rt.liveReadOnly() || rt.o.OnAction == nil {
		return
	}
	if FileTreeAction(action) != FileTreeDelete {
		target := key
		if FileTreeAction(action) == FileTreeNewFile || FileTreeAction(action) == FileTreeNewDirectory {
			target = m.Directory(key)
		}
		s.Edit(target, FileTreeAction(action))
		return
	}
	items := []Item{key}
	if m.chosen.Has(key) {
		items = m.TopItems(s.Selection())
	}
	if q, ok := s.Request(FileTreeDelete, key, items, ""); ok {
		rt.o.OnAction(q)
	}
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
