package filetree

import (
	"github.com/egoist/mygo/ui"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *FileTreeState) fileRefreshRef() FileRef {
	ref := s.Ref
	ref.Path = s.CWD
	if ref.Path == "" {
		ref.Path = ref.Root
	}
	return ref
}

// The keyboard and toolbar share one menu session for the mounted view.
type fileTreeMenu struct {
	model    *fileTreeModel
	target   FileTreeItem
	open     bool
	embedded bool
}

func (s *FileTreeState) fileTreeHeader(c *ui.Context, label string, o FileTreeOptions, actions *fileTreeMenu, hidden bool) {
	m, t := s.model(), c.Theme()
	services := c.Services()
	ref := s.fileRefreshRef()
	ui.Row(c).FillWidth().MinWidth(0).Height(34).Padding(0, fileTreeEdge).Gap(2).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icons.FolderTree()).Size(16, 16).TextColor(t.TextMuted).AccessHidden(true).Margin(0, 5, 0, 0)
		ui.Text(c, label).FontSize(theme.FontBody).FontWeight(500).SingleLine().Ellipsis("…").MinWidth(0).Grow(1)
		button := func(key, name string, glyph *ui.SVG, disabled bool, action func()) {
			c.Key(key)
			buttonpkg.IconButton(c, fileTreeText(c, name), glyph, buttonpkg.ButtonStyle{Variant: buttonpkg.Quiet, Size: buttonpkg.Small, Disabled: disabled}).Size(fileTreeSlot, fileTreeSlot).OnClick(action)
		}
		if o.Action != nil {
			parent := m.directory(m.current())
			if parent == (FileTreeItem{}) {
				parent = m.directory(o.Active)
			}
			n := m.index[parent]
			disabled := n == nil || n.ReadOnly || o.ReadOnly || m.pending != nil
			button("new-file", "NewFile", icons.FilePlus(), disabled, func() { s.Edit(parent, FileTreeNewFile) })
			button("new-directory", "NewDirectory", icons.FolderPlus(), disabled, func() { s.Edit(parent, FileTreeNewDirectory) })
		}
		if o.Refresh != nil {
			c.Key("refresh")
			buttonpkg.IconButton(c, fileTreeText(c, "Refresh"), icons.RefreshCw(), buttonpkg.ButtonStyle{Variant: buttonpkg.Quiet, Size: buttonpkg.Small, Busy: o.Refreshing}).Size(fileTreeSlot, fileTreeSlot).OnClick(func() { o.Refresh(ref) })
		}
		active := o.Active
		button("reveal", "Reveal", icons.LocateFixed(), !m.revealable(active), func() { s.Reveal(active) })
		button("collapse", "CollapseAll", icons.ListCollapse(), len(m.Roots) == 0, func() {
			s.CollapseAll()
		})
		if !actions.open {
			actions.target = m.current()
		}
		key := actions.target
		c.Key("actions")
		// The menu's own root aligns to Start. Give it the toolbar's slot so
		// both its trigger and its parent share the neighboring controls' center.
		ui.Box(c).Size(fileTreeSlot, fileTreeSlot).Shrink(0).Children(func() {
			menu.DropdownMenu(c, &actions.open, s.fileMenu(c, key, o), menu.MenuOptions{
				Label: fileTreeText(c, "Actions"), Title: s.fileName(key),
				Trigger:  buttonpkg.ButtonOptions{Style: buttonpkg.ButtonStyle{Variant: buttonpkg.Quiet, Size: buttonpkg.Small, IconOnly: true, Disabled: hidden}, Icon: icons.Ellipsis()},
				OnAction: func(action string) { s.fileAction(services, key, action, o) },
			}).Size(fileTreeSlot, fileTreeSlot)
		})
	})
}
