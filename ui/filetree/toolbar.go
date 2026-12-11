package filetree

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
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

func (rt *treeRuntime) triggerRefresh(expectedGen uint64, ref FileRef) {
	if !rt.alive || rt.ownerGen.Peek() != expectedGen {
		return
	}
	st, m := rt.boundState, rt.boundModel
	if !rt.canActFor(st, m) {
		return
	}
	if rt.o.OnRefresh != nil && !rt.liveRefreshing() && st.fileRefreshRef() == ref {
		rt.o.OnRefresh(ref)
	}
}

func (rt *treeRuntime) bindToolbarButton(b ui.Element, onActivate func(pressGen uint64)) {
	var (
		pressed    bool
		pressGen   uint64
		pressState *State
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
				pressState = nil
				hasRelease = false
				allowRel = false
			}
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			pressed = true
			pressGen = rt.ownerGen.Peek()
			pressState = rt.liveState()
			if pressState != nil {
				pressRef = pressState.Ref
			} else {
				pressRef = FileRef{}
			}
			hasRelease = false
			allowRel = false
		case ui.PointerCancel:
			pressed = false
			pressState = nil
			hasRelease = false
			allowRel = false
		case ui.PointerRelease:
			// Every primary release records a pointer receipt so a release after
			// secondary/middle capture steal never falls through to keyboard activation.
			hasRelease = true
			live := rt.liveState()
			allowRel = pressed &&
				pressGen == rt.ownerGen.Peek() &&
				pressState != nil &&
				live == pressState &&
				pressState.Ref == pressRef
			pressed = false
			pressState = nil
		}
	}).OnClick(func() {
		if !rt.alive || !rt.isAvailableNow() {
			hasRelease = false
			allowRel = false
			return
		}
		gen := rt.ownerGen.Peek()
		if hasRelease {
			ok := allowRel && pressGen == gen
			hasRelease = false
			allowRel = false
			if !ok {
				return
			}
		}
		onActivate(gen)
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
			s.TextColor(func() s.Color { return rt.tokens().Text.Muted }),
		).AccessHidden(true)

		ui.Text(rt.resolvedLabel).Style(
			s.Dynamic(func() s.Attr {
				tok := rt.tokens()
				return s.Of(s.FontSize(tok.Typography.Body), s.FontWeight(s.Medium))
			}),
			s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Grow(1),
		)

		makeBtn := func(nameKey string, glyph *ui.SVG, extraDisabled func() bool, busyFn func() bool, action func(uint64)) {
			st := buttonpkg.Style{
				Variant: buttonpkg.Quiet,
				Size:    buttonpkg.Small,
				DisabledFunc: func() bool {
					if rt.visualDisabled() {
						return true
					}
					return extraDisabled != nil && extraDisabled()
				},
				BusyFunc:         busyFn,
				ReduceMotionFunc: rt.reduced.Get,
			}
			b := buttonpkg.IconButton(func() string { return rt.text(nameKey) }, glyph, st).
				Style(s.Width(fileTreeSlot), s.Height(fileTreeSlot), s.NoShrink(true))
			rt.bindToolbarButton(b, action)
		}

		if rt.o.OnAction != nil {
			createDisabled := func() bool {
				_ = rt.viewTick.Get()
				m := rt.boundModel
				if m == nil || rt.readReadOnly() || m.pending != nil {
					return true
				}
				parent := m.Directory(m.current())
				if parent == (Item{}) {
					parent = m.Directory(rt.readActive())
				}
				n := m.Nodes[parent]
				return n == nil || n.ReadOnly
			}
			createAction := func(act FileTreeAction) func(uint64) {
				return func(gen uint64) {
					if rt.ownerGen.Peek() != gen {
						return
					}
					st, m := rt.boundState, rt.boundModel
					if !rt.canActFor(st, m) || rt.o.OnAction == nil || rt.liveReadOnly() {
						return
					}
					parent := m.Directory(m.current())
					if parent == (Item{}) {
						parent = m.Directory(ui.Untrack(rt.readActive))
					}
					st.Edit(parent, act)
				}
			}
			makeBtn("NewFile", icons.FilePlus(), createDisabled, nil, createAction(FileTreeNewFile))
			makeBtn("NewDirectory", icons.FolderPlus(), createDisabled, nil, createAction(FileTreeNewDirectory))
		}

		if rt.o.OnRefresh != nil {
			makeBtn("Refresh", icons.RefreshCw(), nil, rt.readRefreshing, func(gen uint64) {
				if st := rt.boundState; st != nil {
					rt.triggerRefresh(gen, st.fileRefreshRef())
				}
			})
		}

		makeBtn("Reveal", icons.LocateFixed(), func() bool {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			return m == nil || !m.Revealable(rt.readActive())
		}, nil, func(gen uint64) {
			if rt.ownerGen.Peek() != gen {
				return
			}
			st, m := rt.boundState, rt.boundModel
			if !rt.canActFor(st, m) {
				return
			}
			active := ui.Untrack(rt.readActive)
			if active != (Item{}) {
				st.Reveal(active)
			}
		})

		makeBtn("CollapseAll", icons.ListCollapse(), func() bool {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			return m == nil || len(m.Roots) == 0
		}, nil, func(gen uint64) {
			if rt.ownerGen.Peek() != gen {
				return
			}
			st, m := rt.boundState, rt.boundModel
			if !rt.canActFor(st, m) {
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
					key := rt.actionsTarget()
					return rt.fileMenuGroups(key)
				},
				menu.Options{
					LabelFunc: func() string { return rt.text("Actions") },
					TitleFunc: func() string {
						_ = rt.viewTick.Get()
						return rt.boundState.fileName(rt.actionsTarget())
					},
					Trigger: buttonpkg.Options{
						Style: buttonpkg.Style{
							Variant:          buttonpkg.Quiet,
							Size:             buttonpkg.Small,
							IconOnly:         true,
							DisabledFunc:     rt.visualDisabled,
							ReduceMotionFunc: rt.reduced.Get,
						},
						Icon: icons.Ellipsis(),
					},
					ReduceMotionFunc: rt.reduced.Get,
					OnAction: func(action string) {
						rt.applyMenuAction(rt.actionsOpenGen, rt.actionsTarget(), action)
					},
				},
			).Style(s.Width(fileTreeSlot), s.Height(fileTreeSlot))
		})
	})
}
