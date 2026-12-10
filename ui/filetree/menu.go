package filetree

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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
	if n := s.model().Nodes[key]; n != nil {
		return n.Name
	}
	return ""
}

func (v *treeView) contextMenu(c *ui.Context, target ui.Element, open *bool, key Item) {
	if !v.canAct() || target.IsDisabled() || !target.InView() || v.m.Nodes[key] == nil {
		*open = false
		return
	}
	m := ui.ContextMenuBase(c, target, open)
	if !m.Open() {
		return
	}
	available := overlay.WatchAnchor(c, target, nil, func() { *open = false })
	if available == nil {
		return
	}
	services := c.Services()
	menu.BuildPopup(c, m, v.fileMenu(c, key), menu.Options{
		Title: v.s.fileName(key), Label: fileTreeText(c, "Actions"),
		OnAction: func(action string) {
			if available() {
				v.fileAction(services, key, action)
			}
		},
	}, false)
}

func (v *treeView) fileMenu(c *ui.Context, key Item) []menu.MenuGroup {
	m, o := v.m, v.o
	n := m.Nodes[key]
	writable := n != nil && !n.ReadOnly && !o.ReadOnly && o.OnAction != nil && m.pending == nil
	parent := m.Nodes[m.Directory(key)]
	create := parent != nil && !parent.ReadOnly && !o.ReadOnly && o.OnAction != nil && m.pending == nil
	var groups []menu.MenuGroup
	if o.OnOpenInTab != nil && n != nil && !n.Directory {
		groups = append(groups, menu.MenuGroup{
			ID: "open",
			Items: []menu.Entry{
				{ID: fileTreeOpenInTabID, Label: fileTreeText(c, "OpenInTab"), Icon: icons.SquareArrowOutUpLeft()},
			},
		})
	}
	groups = append(groups, menu.MenuGroup{ID: "files", Items: []menu.Entry{
		{ID: string(FileTreeNewFile), Label: fileTreeText(c, "NewFile"), Icon: icons.FilePlus(), Disabled: !create},
		{ID: string(FileTreeNewDirectory), Label: fileTreeText(c, "NewDirectory"), Icon: icons.FolderPlus(), Disabled: !create},
		{ID: string(FileTreeRename), Label: fileTreeText(c, "Rename"), Icon: icons.Pencil(), Shortcut: &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2}, Disabled: !writable},
		{
			ID:       fileTreeCopyMenuID,
			Label:    fileTreeText(c, "Copy"),
			Icon:     icons.Copy(),
			Disabled: n == nil,
			Children: []menu.MenuGroup{
				{
					ID: "copy-path-options",
					Items: []menu.Entry{
						{ID: fileTreeCopyAbsID, Label: fileTreeText(c, "CopyAbsPath")},
						{ID: fileTreeCopyRelID, Label: fileTreeText(c, "CopyRelPath")},
						{ID: fileTreeCopyNameID, Label: fileTreeText(c, "CopyFileName")},
					},
				},
			},
		},
		{ID: string(FileTreeDelete), Label: fileTreeText(c, "Delete"), Icon: icons.Trash2(), Danger: true, Disabled: !writable},
	}})
	return groups
}

func (v *treeView) fileAction(services ui.Services, key Item, action string) {
	v.queueInput(func(current *treeView) { current.applyMenuAction(services, key, action) })
}

func (v *treeView) applyMenuAction(services ui.Services, key Item, action string) {
	s, o := v.s, v.o
	if !v.canAct() || s.prepare(o.Compact).Nodes[key] == nil {
		return
	}
	switch action {
	case fileTreeOpenInTabID:
		if o.OnOpenInTab != nil && !s.IsDirectory(key) {
			o.OnOpenInTab(key)
		}
		return
	case fileTreeCopyAbsID:
		services.WriteClipboard(joinFileTreeRootPath(o.RootPath, key.Ref.Path))
		return
	case fileTreeCopyRelID:
		services.WriteClipboard(relativeFileTreePath(o.RootPath, key.Ref.Path))
		return
	case fileTreeCopyNameID:
		if key.Ref.Path != "" {
			services.WriteClipboard(pathcore.LiteralBase(key.Ref.Path))
		}
		return
	case "copy-path":
		services.WriteClipboard(key.Ref.Path)
		return
	}
	if o.ReadOnly || o.OnAction == nil {
		return
	}
	if FileTreeAction(action) != FileTreeDelete {
		if FileTreeAction(action) == FileTreeNewFile || FileTreeAction(action) == FileTreeNewDirectory {
			key = s.model().Directory(key)
		}
		s.Edit(key, FileTreeAction(action))
		return
	}
	items := []Item{key}
	if s.model().Chosen.Has(key) {
		items = s.model().TopItems(s.Selection())
	}
	if q, ok := s.Request(FileTreeDelete, key, items, ""); ok {
		o.OnAction(q)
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
