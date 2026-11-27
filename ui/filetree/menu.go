package filetree

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func (s *State) fileName(key Item) string {
	if n := s.model().index[key]; n != nil {
		return n.Name
	}
	return ""
}

func (v *treeView) contextMenu(c *ui.Context, target ui.Element, open *bool, key Item) {
	if !v.canAct() || target.IsDisabled() || !target.InView() || v.m.index[key] == nil {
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
	n := m.index[key]
	writable := n != nil && !n.ReadOnly && !o.ReadOnly && o.Action != nil && m.pending == nil
	parent := m.index[m.directory(key)]
	create := parent != nil && !parent.ReadOnly && !o.ReadOnly && o.Action != nil && m.pending == nil
	return []menu.MenuGroup{{ID: "files", Items: []menu.Entry{
		{ID: string(FileTreeNewFile), Label: fileTreeText(c, "NewFile"), Icon: icons.FilePlus(), Disabled: !create},
		{ID: string(FileTreeNewDirectory), Label: fileTreeText(c, "NewDirectory"), Icon: icons.FolderPlus(), Disabled: !create},
		{ID: string(FileTreeRename), Label: fileTreeText(c, "Rename"), Icon: icons.Pencil(), Shortcut: &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2}, Disabled: !writable},
		{ID: "copy-path", Label: fileTreeText(c, "CopyPath"), Icon: icons.Copy(), Disabled: n == nil},
		{ID: string(FileTreeDelete), Label: fileTreeText(c, "Delete"), Icon: icons.Trash2(), Danger: true, Disabled: !writable},
	}}}
}

func (v *treeView) fileAction(services ui.Services, key Item, action string) {
	v.queueInput(func(current *treeView) { current.applyMenuAction(services, key, action) })
}

func (v *treeView) applyMenuAction(services ui.Services, key Item, action string) {
	s, o := v.s, v.o
	if !v.canAct() || s.prepare(o.Compact).index[key] == nil {
		return
	}
	if action == "copy-path" {
		services.WriteClipboard(key.Ref.Path)
		return
	}
	if o.ReadOnly || o.Action == nil {
		return
	}
	if FileTreeAction(action) != FileTreeDelete {
		if FileTreeAction(action) == FileTreeNewFile || FileTreeAction(action) == FileTreeNewDirectory {
			key = s.model().directory(key)
		}
		s.Edit(key, FileTreeAction(action))
		return
	}
	items := []Item{key}
	if s.model().Chosen.Has(key) {
		items = s.model().topItems(s.Selection())
	}
	if q, ok := s.Request(FileTreeDelete, key, items, ""); ok {
		o.Action(q)
	}
}
