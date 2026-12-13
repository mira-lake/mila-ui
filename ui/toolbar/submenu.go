package toolbar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func makeUntrackSubmenuAdapter() toolbarcore.SubmenuAdapter[menu.MenuGroup, menu.Entry] {
	return toolbarcore.SubmenuAdapter[menu.MenuGroup, menu.Entry]{
		GroupID:          func(g *menu.MenuGroup) string { return g.ID },
		GroupItems:       func(g *menu.MenuGroup) []menu.Entry { return g.Items },
		SetGroupItems:    func(g *menu.MenuGroup, items []menu.Entry) { g.Items = items },
		GroupActionLabel: func(g *menu.MenuGroup) string { return g.ActionLabel },
		GroupOnAction:    func(g *menu.MenuGroup) func() { return g.OnAction },
		SetGroupOnAction: func(g *menu.MenuGroup, fn func()) { g.OnAction = fn },
		EntryID:          func(e *menu.Entry) string { return e.ID },
		SetEntryID:       func(e *menu.Entry, id string) { e.ID = id },
		EntryDisabled:    func(e *menu.Entry) bool { return e.Disabled },
		SetDisabled:      func(e *menu.Entry, d bool) { e.Disabled = d },
		EntryChecked: func(e *menu.Entry) *bool {
			sig, ok := e.Checked.(*ui.Signal[bool])
			if !ok || sig == nil {
				return nil
			}
			v := sig.Peek()
			return &v
		},
		SetChecked: func(e *menu.Entry, b *bool) {
			if b == nil {
				e.Checked = nil
				return
			}
			e.Checked = ui.NewSignal(*b)
		},
		EntryChildren: func(e *menu.Entry) []menu.MenuGroup { return e.Children },
	}
}

var untrackSubmenuAdapter = makeUntrackSubmenuAdapter()

// readOnlyBoolReader exposes an external *ui.Signal[bool] as a read-only
// ui.Reader[bool] so ui/menu live-syncs AX Checked and checkmarks whenever the
// host updates the signal externally, while preventing ui/menu from mutating
// the signal directly before toolbar validates host availability and live paths.
type readOnlyBoolReader struct {
	src *ui.Signal[bool]
}

// Get reads the current flag and tracks dependencies.
func (r readOnlyBoolReader) Get() bool {
	if r.src == nil {
		return false
	}
	return r.src.Get()
}

// Peek reads the current flag without subscribing.
func (r readOnlyBoolReader) Peek() bool {
	if r.src == nil {
		return false
	}
	return r.src.Peek()
}

type cachedSubmenuLevel struct {
	srcGroups []menu.MenuGroup
	projected []menu.MenuGroup
	source    overlay.SubmenuSource[menu.MenuGroup]
}

func (c *cachedSubmenuLevel) matchesSlice(groups []menu.MenuGroup) bool {
	if len(c.srcGroups) != len(groups) {
		return false
	}
	if len(groups) > 0 && &c.srcGroups[0] != &groups[0] {
		return false
	}
	return true
}

func buildInlinePopup(
	c *ui.Context,
	mt *textmeasure.Table,
	parts *ui.MenuParts,
	openSig *ui.Signal[bool],
	readItem func() Item,
	readMenuWidth func() float32,
	readMenuMaxHeight func() float32,
	readOnAction func() func(string),
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	available func() bool,
) {
	var (
		proj           toolbarcore.SubmenuActionProjection
		latestSource   overlay.SubmenuSource[menu.MenuGroup]
		openGen        = ui.NewSignal[uint64](0).OwnedWrite()
		alive          = true
		secondarySteal bool
		blockAction    bool
	)
	ui.OnCleanup(func() {
		alive = false
		proj.Reset()
		latestSource = nil
		secondarySteal = false
		blockAction = false
	})
	ui.Watch(openSig.Get, func(open, prev bool) {
		if !alive || open == prev {
			return
		}
		if open {
			openGen.Set(openGen.Peek() + 1)
			return
		}
		c.Post(func() {
			if !alive || openSig.Peek() {
				return
			}
			proj.Reset()
			latestSource = nil
		})
	})

	rootSourceProxy := func(group, row int) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup]) {
		if latestSource == nil {
			return nil, nil
		}
		return latestSource(group, row)
	}

	readProjectedGroups := func() []menu.MenuGroup {
		_ = openGen.Get()
		proj.Reset()
		item := readItem()
		rootChildren := item.Children
		hasDispatch := readOnAction() != nil

		var level func(groups []menu.MenuGroup, prefix toolbarcore.MenuPath, ancestors *toolbarcore.AncestorChain[menu.MenuGroup], ancestorCloned bool) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup])
		level = func(groups []menu.MenuGroup, prefix toolbarcore.MenuPath, ancestors *toolbarcore.AncestorChain[menu.MenuGroup], ancestorCloned bool) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup]) {
			var pendingOrig *ui.Signal[bool]
			adapter := untrackSubmenuAdapter
			adapter.EntryChecked = func(e *menu.Entry) *bool {
				sig, ok := e.Checked.(*ui.Signal[bool])
				if !ok || sig == nil {
					pendingOrig = nil
					return nil
				}
				pendingOrig = sig
				v := sig.Peek()
				return &v
			}
			adapter.SetChecked = func(e *menu.Entry, b *bool) {
				if b == nil {
					e.Checked = nil
					pendingOrig = nil
					return
				}
				if pendingOrig != nil {
					e.Checked = readOnlyBoolReader{src: pendingOrig}
					pendingOrig = nil
					return
				}
				e.Checked = ui.NewSignal(*b).OwnedWrite()
			}

			projected, branches, levelCloned := toolbarcore.ProjectSubmenuLevel(
				&proj, rootChildren, groups, prefix, ancestorCloned, hasDispatch, available, &adapter,
			)
			if branches.Empty() {
				return projected, nil
			}
			curAnc := toolbarcore.PushAncestor(ancestors, groups)
			childCloned := ancestorCloned || levelCloned
			type branchCoord struct{ g, r int }
			cache := map[branchCoord]*cachedSubmenuLevel{}
			return projected, func(group, row int) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup]) {
				if group < 0 || group >= len(groups) || row < 0 || row >= len(groups[group].Items) {
					return nil, nil
				}
				childGroups := groups[group].Items[row].Children
				if len(childGroups) == 0 || toolbarcore.HasAncestor(curAnc, childGroups) {
					return nil, nil
				}
				step, ok := branches.Lookup(group, row)
				if !ok {
					return nil, nil
				}
				coord := branchCoord{g: group, r: row}
				if hit := cache[coord]; hit != nil && hit.matchesSlice(childGroups) {
					return hit.projected, hit.source
				}
				pg, cs := level(childGroups, toolbarcore.AppendMenuPath(prefix, step), curAnc, childCloned)
				cache[coord] = &cachedSubmenuLevel{
					srcGroups: childGroups,
					projected: pg,
					source:    cs,
				}
				return pg, cs
			}
		}

		projected, childrenSrc := level(rootChildren, toolbarcore.MenuPath{}, nil, false)
		latestSource = childrenSrc
		return projected
	}

	overlay.WithSubmenuSource[menu.MenuGroup](parts.Trigger, rootSourceProxy, func() {
		menu.BuildPopupNavigation(parts, readProjectedGroups, menu.Options{
			LabelFunc: func() string { return readItem().Label },
			WidthFunc: func() float32 {
				if w := toolbarcore.SanitizePositiveWidth(readMenuWidth()); w > 0 {
					return w
				}
				tok := tokens.Get()
				cw, _ := childMenuDimensions(c, mt, tok, readItem().Children, 0, tok.Typography.Body)
				return cw
			},
			MaxHeightFunc:    readMenuMaxHeight,
			ReduceMotionFunc: reduced.Get,
			OnAction: func(dispatchedID string) {
				if blockAction {
					blockAction = false
					return
				}
				if !available() {
					return
				}
				liveRoot := readers.UntrackValue(readItem).Children
				dispatch := readers.UntrackValue(readOnAction)
				var liveSig *ui.Signal[bool]
				resolveAdapter := untrackSubmenuAdapter
				resolveAdapter.EntryChecked = func(e *menu.Entry) *bool {
					sig, ok := e.Checked.(*ui.Signal[bool])
					if !ok || sig == nil {
						liveSig = nil
						return nil
					}
					liveSig = sig
					v := sig.Peek()
					return &v
				}
				liveID, toggle, _, invoke := toolbarcore.ResolveProjectedAction(&proj, liveRoot, dispatchedID, dispatch != nil, &resolveAdapter)
				if toggle && liveSig != nil {
					liveSig.Set(!liveSig.Peek())
				}
				if invoke && dispatch != nil {
					dispatch(liveID)
				}
			},
		}, true, func(panel ui.Element, _ bool) {
			panel.ObserveInput(func(ev ui.InputEvent) {
				if !alive {
					return
				}
				switch ev.Kind {
				case ui.InputPointerDown:
					blockAction = false
					secondarySteal = ev.Button != 0
				case ui.InputPointerUp:
					if ev.Button == 0 && secondarySteal {
						secondarySteal = false
						blockAction = true
						c.Post(func() {
							if alive {
								blockAction = false
							}
						})
					}
				case ui.InputKeyDown:
					secondarySteal = false
					blockAction = false
				}
			})
			ui.OnCleanup(func() {
				secondarySteal = false
				blockAction = false
			})
		})
	})
}
