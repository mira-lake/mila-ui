package filetree

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

func (rt *treeRuntime) bindToolbarButton(b ui.Element, onActivate func(pressModel *fileTreeModel)) {
	var (
		pressed    bool
		pressModel *fileTreeModel
		pressRef   FileRef
		hasRelease bool
		allowRel   bool
	)
	b.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown {
			hasRelease = false
			allowRel = false
		}
	}).OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			if ev.Kind == ui.PointerPress {
				pressed = false
				pressModel = nil
				hasRelease = false
				allowRel = false
			}
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			pressed = true
			pressModel = rt.boundModel
			if rt.st != nil {
				pressRef = rt.st.Ref
			} else {
				pressRef = FileRef{}
			}
			hasRelease = false
			allowRel = false
		case ui.PointerCancel:
			pressed = false
			pressModel = nil
			hasRelease = false
			allowRel = false
		case ui.PointerRelease:
			// Every primary release records a pointer receipt so a release after
			// secondary/middle capture steal never falls through to keyboard activation.
			hasRelease = true
			allowRel = pressed &&
				pressModel != nil &&
				rt.boundModel == pressModel &&
				rt.st != nil &&
				rt.st.Ref == pressRef
			pressed = false
			pressModel = nil
		}
	}).OnClick(func() {
		if !rt.alive || !rt.isAvailableNow() {
			hasRelease = false
			allowRel = false
			return
		}
		if hasRelease {
			ok := allowRel
			hasRelease = false
			allowRel = false
			if !ok {
				return
			}
		}
		onActivate(rt.boundModel)
	})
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

		makeBtn := func(nameKey string, glyph *ui.SVG, extraDisabled func() bool, busyFn func() bool, action func(*fileTreeModel)) {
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
			rt.bindToolbarButton(b, action)
		}

		if rt.o.OnAction != nil {
			createDisabled := func() bool {
				_ = rt.viewTick.Get()
				m := rt.boundModel
				if m == nil || prop.ReadBool(rt.o.ReadOnly) || m.pending != nil {
					return true
				}
				parent := m.Directory(m.current())
				if parent == "" {
					if ak, ok := m.keys.lookup(rt.st.Active()); ok {
						parent = m.Directory(ak)
					}
				}
				n := m.node(parent)
				return n == nil || n.ReadOnly
			}
			createAction := func(act FileTreeAction) func(*fileTreeModel) {
				return func(expected *fileTreeModel) {
					st, m := rt.st, rt.boundModel
					if m != expected || !rt.canActFor(st, m) || rt.o.OnAction == nil || readers.PeekBool(rt.o.ReadOnly) {
						return
					}
					parent := m.Directory(m.current())
					if parent == "" {
						if ak, ok := m.keys.lookup(st.active); ok {
							parent = m.Directory(ak)
						}
					}
					if parent != "" {
						st.Edit(m.keys.item(parent), act)
					}
				}
			}
			makeBtn("NewFile", icons.FilePlus(), createDisabled, nil, createAction(FileTreeNewFile))
			makeBtn("NewDirectory", icons.FolderPlus(), createDisabled, nil, createAction(FileTreeNewDirectory))
		}

		if rt.o.OnRefresh != nil {
			makeBtn("Refresh", icons.RefreshCw(), nil, func() bool { return rt.st.Refreshing() }, func(expected *fileTreeModel) {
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
		}, nil, func(expected *fileTreeModel) {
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
		}, nil, func(expected *fileTreeModel) {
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
					LabelFunc: func() string { return rt.text("Actions") },
					TitleFunc: func() string {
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
					ReduceMotionFunc: rt.reduced.Get,
					OnAction: func(action string) {
						rt.applyMenuAction(rt.actionsOpenModel, rt.actionsTarget(), action)
					},
				},
			).Disabled(func() bool { return rt.offscreenOrHidden() }).Style(s.Width(fileTreeSlot), s.Height(fileTreeSlot))
		})
	})
}
