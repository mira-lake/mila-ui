package filetree

import (
	"github.com/egoist/mygo/ui"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) fileRefreshRef() FileRef {
	ref := s.Ref
	ref.Path = s.CWD
	if ref.Path == "" {
		ref.Path = ref.Root
	}
	return ref
}

func (v *treeView) refresh(ref FileRef) {
	if v.o.OnRefresh != nil && !v.o.Refreshing && v.s.fileRefreshRef() == ref {
		v.o.OnRefresh(ref)
	}
}

// The keyboard and toolbar share one menu session for the mounted view.
type fileTreeMenu struct {
	model    *fileTreeModel
	target   Item
	open     bool
	embedded bool
}

func (v *treeView) header(c *ui.Context, label string, actions *fileTreeMenu) {
	tok := theme.TokensOf(c)
	m, s, o := v.m, v.s, v.o
	t := c.Theme()
	services := c.Services()
	ref := s.fileRefreshRef()
	ui.Row(c).FillWidth().MinWidth(0).Height(34).Padding(0, fileTreeEdge).Gap(2).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icons.FolderTree()).Size(16, 16).TextColor(t.TextMuted).AccessHidden(true).Margin(0, 5, 0, 0)
		ui.Text(c, label).FontSize(tok.Typography.Body).FontWeight(500).SingleLine().Ellipsis("…").MinWidth(0).Grow(1)
		button := func(key, name string, glyph *ui.SVG, style buttonpkg.Style, action func(*treeView)) {
			c.Key(key)
			style.Variant, style.Size = buttonpkg.Quiet, buttonpkg.Small
			style.Disabled = style.Disabled || !m.available
			buttonpkg.IconButton(c, fileTreeText(c, name), glyph, style).Size(fileTreeSlot, fileTreeSlot).OnClick(func() {
				v.queueInput(action)
			})
		}
		if o.OnAction != nil {
			parent := m.directory(m.current())
			if parent == (Item{}) {
				parent = m.directory(o.Active)
			}
			n := m.index[parent]
			style := buttonpkg.Style{Disabled: n == nil || n.ReadOnly || o.ReadOnly || m.pending != nil}
			create := func(action FileTreeAction) func(*treeView) {
				return func(live *treeView) {
					if live.o.OnAction != nil && !live.o.ReadOnly {
						live.s.Edit(parent, action)
					}
				}
			}
			button("new-file", "NewFile", icons.FilePlus(), style, create(FileTreeNewFile))
			button("new-directory", "NewDirectory", icons.FolderPlus(), style, create(FileTreeNewDirectory))
		}
		if o.OnRefresh != nil {
			button("refresh", "Refresh", icons.RefreshCw(), buttonpkg.Style{Busy: o.Refreshing}, func(live *treeView) { live.refresh(ref) })
		}
		active := o.Active
		button("reveal", "Reveal", icons.LocateFixed(), buttonpkg.Style{Disabled: !m.revealable(active)}, func(live *treeView) {
			if live.o.Active == active {
				live.s.Reveal(active)
			}
		})
		button("collapse", "CollapseAll", icons.ListCollapse(), buttonpkg.Style{Disabled: len(m.Roots) == 0}, func(live *treeView) {
			live.s.CollapseAll()
		})
		if !actions.open {
			actions.target = m.current()
		}
		key := actions.target
		c.Key("actions")
		// The menu's own root aligns to Start. Give it the toolbar's slot so
		// both its trigger and its parent share the neighboring controls' center.
		ui.Box(c).Size(fileTreeSlot, fileTreeSlot).Shrink(0).Children(func() {
			menu.DropdownMenu(c, &actions.open, v.fileMenu(c, key), menu.Options{
				Label: fileTreeText(c, "Actions"), Title: s.fileName(key),
				Trigger:  buttonpkg.Options{Style: buttonpkg.Style{Variant: buttonpkg.Quiet, Size: buttonpkg.Small, IconOnly: true, Disabled: !m.available}, Icon: icons.Ellipsis()},
				OnAction: func(action string) { v.fileAction(services, key, action) },
			}).Size(fileTreeSlot, fileTreeSlot)
		})
	})
}
