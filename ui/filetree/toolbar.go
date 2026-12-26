package filetree

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func (s *State) fileRefreshRef() FileRef {
	if s == nil {
		return FileRef{}
	}
	ref := s.Ref
	ref.Path = s.CWD
	if ref.Path == "" {
		ref.Path = ref.Root
	}
	return ref
}

func (rt *treeRuntime) triggerRefresh(expectedModel *fileTreeModel, ref FileRef) {
	st, m := rt.st, rt.boundModel
	if !rt.alive || expectedModel == nil || m != expectedModel || !rt.canActFor(st, m) {
		return
	}
	if rt.o.OnRefresh != nil && !st.refreshing && st.fileRefreshRef() == ref {
		rt.o.OnRefresh(ref)
	}
}

func (rt *treeRuntime) bindToolbarButton(b ui.Element, target func() Item, onActivate func(pressModel *fileTreeModel)) {
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		if !rt.alive || !rt.isAvailableNow() || rt.boundModel == nil || rt.st == nil {
			return readers.False
		}
		pressModel := rt.boundModel.instanceID
		seq := rt.gestureSeq
		var item Item
		if target != nil {
			item = target()
		}
		pressRef := rt.st.Ref
		return func() bool {
			return rt.alive &&
				rt.isAvailableNow() &&
				rt.gestureSeq == seq && rt.winActive.Peek() && rt.boundModel != nil && rt.boundModel.instanceID == pressModel &&
				rt.st != nil &&
				rt.st.Ref == pressRef && (target == nil || target() == item)
		}
	})
	b.OnClick(func() {
		if blocked() || !rt.alive || !rt.isAvailableNow() {
			return
		}
		onActivate(rt.boundModel)
	})
}

func (rt *treeRuntime) createParent() Item {
	m := rt.boundModel
	if m == nil {
		return Item{}
	}
	parent := m.Directory(m.current())
	if parent == "" {
		if ak, ok := m.keys.lookup(rt.st.active); ok {
			parent = m.Directory(ak)
		}
	}
	return m.keys.item(parent)
}

func (rt *treeRuntime) mountHeader() {
	ui.Row().Style(
		s.Width(s.Fill), s.MinWidth(0), s.Height(34),
		s.Padding(0, fileTreeEdge), s.Gap(2), s.Align(s.Center),
		s.NoShrink(true),
	).Children(func() {
		ui.Icon(icons.FolderTree()).Style(
			s.Width(16), s.Height(16), s.NoShrink(true),
			s.Margin(0, 5, 0, 0),
			paintutil.MutedText(rt.tokensReader),
		).AccessHidden(true)

		ui.Text(func() string { return rt.resolvedLabel() }).Style(
			paintutil.BodySize(rt.tokensReader),
			s.FontWeight(s.Medium),
			s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Grow(1),
		)

		makeBtn := func(nameKey string, glyph *ui.SVG, extraDisabled func() bool, busyFn func() bool, target func() Item, action func(*fileTreeModel)) {
			st := buttonpkg.Style{
				Variant: buttonpkg.Quiet,
				Size:    buttonpkg.Small,
				Busy:    busyFn,
			}
			b := buttonpkg.IconButton(func() string { return rt.text(nameKey) }, glyph, st).Disabled(func() bool {
				if rt.offscreenOrHidden() {
					return true
				}
				return extraDisabled != nil && extraDisabled()
			}).
				Style(s.Width(fileTreeSlot), s.Height(fileTreeSlot), s.NoShrink(true))
			rt.bindToolbarButton(b, target, action)
		}

		if rt.o.OnAction != nil {
			parentTarget := func() Item { return rt.createParent() }
			createDisabled := func() bool {
				_ = rt.viewTick.Get()
				m := rt.boundModel
				if m == nil || prop.ReadBool(rt.o.ReadOnly) || m.pending != nil {
					return true
				}
				n := m.nodeForItem(rt.createParent())
				return n == nil || n.ReadOnly
			}
			createAction := func(act FileTreeAction) func(*fileTreeModel) {
				return func(expected *fileTreeModel) {
					st, m := rt.st, rt.boundModel
					if m != expected || !rt.canActFor(st, m) || rt.o.OnAction == nil || readers.PeekBool(rt.o.ReadOnly) {
						return
					}
					st.Edit(rt.createParent(), act)
				}
			}
			makeBtn("NewFile", icons.FilePlus(), createDisabled, nil, parentTarget, createAction(FileTreeNewFile))
			makeBtn("NewDirectory", icons.FolderPlus(), createDisabled, nil, parentTarget, createAction(FileTreeNewDirectory))
		}

		if rt.o.OnRefresh != nil {
			makeBtn("Refresh", icons.RefreshCw(), nil, func() bool { return rt.st.Refreshing() }, func() Item { return Item{Ref: rt.st.fileRefreshRef()} }, func(expected *fileTreeModel) {
				if rt.st != nil {
					rt.triggerRefresh(expected, rt.st.fileRefreshRef())
				}
			})
		}

		makeBtn("Reveal", icons.LocateFixed(), func() bool {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			if m == nil {
				return true
			}
			ak, ok := m.keys.lookup(rt.st.Active())
			return !ok || !m.Revealable(ak)
		}, nil, func() Item { return rt.st.active }, func(expected *fileTreeModel) {
			st, m := rt.st, rt.boundModel
			if m != expected || !rt.canActFor(st, m) {
				return
			}
			if active := st.active; active != (Item{}) {
				st.Reveal(active)
			}
		})

		makeBtn("CollapseAll", icons.ListCollapse(), func() bool {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			return m == nil || len(m.Roots) == 0
		}, nil, nil, func(expected *fileTreeModel) {
			st, m := rt.st, rt.boundModel
			if m != expected || !rt.canActFor(st, m) {
				return
			}
			st.CollapseAll()
		})

		// Keep the menu trigger on the exact same 24x24 centerline as the other
		// toolbar buttons and row accessories.
		ui.Box().Style(s.Width(fileTreeSlot), s.Height(fileTreeSlot), s.NoShrink(true)).Children(func() {
			menu.DropdownMenu(
				rt.actionsOpenSig,
				func() []menu.MenuGroup {
					return rt.fileMenuGroups(rt.actionsTarget())
				},
				menu.Options{
					Label: func() string { return rt.text("Actions") },
					Title: func() string {
						_ = rt.viewTick.Get()
						return rt.st.fileName(rt.actionsTarget())
					},
					Trigger: buttonpkg.Options{
						Style: buttonpkg.Style{
							Variant:  buttonpkg.Quiet,
							Size:     buttonpkg.Small,
							IconOnly: true,
						},
						Icon: icons.Ellipsis,
					},
					OnAction: func(action string) {
						rt.applyMenuAction(rt.actionsOpenModel, rt.actionsTarget(), action)
					},
				},
			).Disabled(func() bool { return rt.offscreenOrHidden() }).Style(s.Width(fileTreeSlot), s.Height(fileTreeSlot))
		})
	})
}
