package filetree

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	inputpkg "github.com/mira-lake/mila-ui/ui/input"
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

func (rt *treeRuntime) triggerRefresh() {
	if rt.o.OnRefresh != nil && !rt.st.refreshing {
		rt.o.OnRefresh(rt.st.fileRefreshRef())
	}
}

func (rt *treeRuntime) bindToolbarButton(b ui.Element, target func() Item, onActivate func()) {
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		if !rt.canActFor(rt.st, rt.boundModel) {
			return readers.False
		}
		pressModel := rt.boundModel.instanceID
		seq := rt.gestureSeq
		var item Item
		if target != nil {
			item = target()
		}
		return func() bool {
			return rt.gestureSeq == seq && rt.winActive.Peek() &&
				rt.canActFor(rt.st, rt.boundModel) && rt.boundModel.instanceID == pressModel &&
				(target == nil || target() == item)
		}
	})
	b.OnClick(func() {
		if blocked() || !rt.canActFor(rt.st, rt.boundModel) {
			return
		}
		onActivate()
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
			s.MarginEnd(5),
			paintutil.MutedText(rt.tokensReader),
		).AccessHidden(true)

		ui.Text(func() string { return rt.resolvedLabel() }).Style(
			paintutil.BodySize(rt.tokensReader),
			s.FontWeight(s.Medium),
			s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Grow(1),
		)

		makeBtn := func(nameKey string, glyph *ui.SVG, extraDisabled func() bool, busyFn func() bool, target func() Item, action func()) {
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
			createAction := func(act FileTreeAction) func() {
				return func() {
					if rt.canWrite() {
						rt.st.edit(rt.createParent(), act, rt)
					}
				}
			}
			makeBtn("NewFile", icons.FilePlus(), createDisabled, nil, parentTarget, createAction(FileTreeNewFile))
			makeBtn("NewDirectory", icons.FolderPlus(), createDisabled, nil, parentTarget, createAction(FileTreeNewDirectory))
		}

		if rt.o.OnRefresh != nil {
			makeBtn("Refresh", icons.RefreshCw(), nil, func() bool { return rt.st.Refreshing() }, func() Item { return Item{Ref: rt.st.fileRefreshRef()} }, func() { rt.triggerRefresh() })
		}

		changeSelection := func(action func()) func() {
			return func() {
				if rt.o.OnSelection == nil {
					action()
					return
				}
				before := rt.st.Selection()
				action()
				if after := rt.st.Selection(); !slices.Equal(before, after) {
					rt.o.OnSelection(after)
				}
			}
		}
		makeBtn("Reveal", icons.LocateFixed(), func() bool {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			if m == nil {
				return true
			}
			ak, ok := m.keys.lookup(rt.st.Active())
			return !ok || !m.Revealable(ak)
		}, nil, func() Item { return rt.st.active }, changeSelection(func() { rt.st.Reveal(rt.st.active) }))

		makeBtn("CollapseAll", icons.ListCollapse(), func() bool {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			return m == nil || len(m.Roots) == 0
		}, nil, nil, changeSelection(func() { rt.st.CollapseAll() }))

		// Keep the menu trigger on the exact same 24x24 centerline as the other
		// toolbar buttons and row accessories.
		ui.Box().Style(s.Width(fileTreeSlot), s.Height(fileTreeSlot), s.NoShrink(true)).Children(func() {
			menu.DropdownMenu(
				rt.actionsOpenSig,
				func() []menu.MenuGroup { return rt.actionsMenuGroups() },
				menu.Options{
					Label: func() string { return rt.text("Actions") },
					Title: func() string { return rt.actionsMenuTitle() },
					Trigger: buttonpkg.Options{
						Style: buttonpkg.Style{
							Variant:  buttonpkg.Quiet,
							Size:     buttonpkg.Small,
							IconOnly: true,
						},
						Icon: icons.Ellipsis,
					},
					OnAction: func(action string) { rt.runActionsMenu(action) },
				},
			).Disabled(func() bool { return rt.offscreenOrHidden() }).Style(s.Width(fileTreeSlot), s.Height(fileTreeSlot))
		})
	})
}

func (rt *treeRuntime) mountSearchBar() {
	// Keyed by model instance ID so source Ref swaps mount a fresh SearchInput
	// with an isolated undo stack and zero cross-source writes.
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, 10, 8), s.NoShrink(true)).
		Disabled(func() bool { return rt.offscreenOrHidden() }).
		DimDisabled(false).
		Children(func() {
			ui.DynamicOn(rt.modelIDSig.Get, func(modelID uint64) {
				st := rt.st
				initQuery := st.Query
				querySig := ui.NewSignal(initQuery).OwnedWrite()

				var ed *ui.TextInputElement
				searchOwnerValid := func() bool {
					return rt.modelIDSig.Peek() == modelID && rt.canActFor(st, rt.boundModel)
				}

				ed = inputpkg.SearchInput(querySig, inputpkg.SearchOptions{
					Label:       func() string { return rt.text("Search") },
					Placeholder: func() string { return rt.text("Search") },
					OnClear: func() {
						if !searchOwnerValid() {
							if ed != nil && ed.Valid() {
								ed.SetTextSelection(0, 0)
							}
							return
						}
						if st.Query != "" {
							st.SetQuery("")
						}
					},
				})
				ed.OnKey(func(k ui.KeyEvent) bool {
					if k.Mods != 0 || k.Key != ui.KeyDown && k.Key != ui.KeyEnter || !ed.Focused() || ed.Composing() || !searchOwnerValid() {
						return false
					}
					return st.enterResults(rt.root.ID(), k.Key == ui.KeyEnter, k.Repeat)
				})
				ed.Disabled(func() bool { return rt.offscreenOrHidden() })
				rt.activeSearchInput = ed

				rt.bindTextEdits(ed, querySig, &st.Query, searchOwnerValid, func(q string) { st.SetQuery(q) })

				// Sync external s.Query changes (Reveal, CollapseAll, SetQuery) into querySig.
				ui.Watch(func() string {
					_ = rt.viewTick.Get()
					if rt.modelIDSig.Get() != modelID {
						return ""
					}
					return st.Query
				}, func(next, _ string) {
					if !rt.alive || rt.modelIDSig.Peek() != modelID || querySig.Peek() == next {
						return
					}
					querySig.Set(next)
				})

				ui.OnCleanup(func() {
					if ed != nil && ed.Valid() {
						ed.SetTextSelection(0, 0)
					}
					if rt.activeSearchInput == ed {
						rt.activeSearchInput = nil
					}
				})
			})
		})
}
