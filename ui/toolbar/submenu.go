package toolbar

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func groupSliceKey(groups []menu.MenuGroup) any {
	if len(groups) == 0 {
		return nil
	}
	return &groups[0]
}

type menuGroupLevel struct {
	groups       []menu.MenuGroup
	readChecked  func(e *menu.Entry) *bool
	writeChecked func(e *menu.Entry, b *bool)
}

// GroupCount returns the number of submenu groups.
func (l *menuGroupLevel) GroupCount() int { return len(l.groups) }

// GroupID returns the identifier of group gi.
func (l *menuGroupLevel) GroupID(gi int) string { return l.groups[gi].ID }

// GroupActionLabel returns the header action label of group gi.
func (l *menuGroupLevel) GroupActionLabel(gi int) string { return l.groups[gi].ActionLabel }

// GroupOnAction returns the header action callback of group gi.
func (l *menuGroupLevel) GroupOnAction(gi int) func() { return l.groups[gi].OnAction }

// SetGroupOnAction replaces the header action callback of group gi.
func (l *menuGroupLevel) SetGroupOnAction(gi int, f func()) { l.groups[gi].OnAction = f }

// EntryCount returns the number of entries in group gi.
func (l *menuGroupLevel) EntryCount(gi int) int { return len(l.groups[gi].Items) }

// EntryID returns the identifier of entry ei in group gi.
func (l *menuGroupLevel) EntryID(gi, ei int) string { return l.groups[gi].Items[ei].ID }

// SetEntryID replaces the identifier of entry ei in group gi.
func (l *menuGroupLevel) SetEntryID(gi, ei int, id string) { l.groups[gi].Items[ei].ID = id }

// EntryDisabled reports whether entry ei in group gi is disabled.
func (l *menuGroupLevel) EntryDisabled(gi, ei int) bool { return l.groups[gi].Items[ei].Disabled }

// SetEntryDisabled updates the disabled state of entry ei in group gi.
func (l *menuGroupLevel) SetEntryDisabled(gi, ei int, d bool) {
	l.groups[gi].Items[ei].Disabled = d
}

// EntryChecked reads the checked state of entry ei in group gi.
func (l *menuGroupLevel) EntryChecked(gi, ei int) *bool {
	e := &l.groups[gi].Items[ei]
	if l.readChecked != nil {
		return l.readChecked(e)
	}
	sig, ok := e.Checked.(*ui.Signal[bool])
	if !ok || sig == nil {
		return nil
	}
	v := sig.Peek()
	return &v
}

// SetEntryChecked writes the checked state of entry ei in group gi.
func (l *menuGroupLevel) SetEntryChecked(gi, ei int, b *bool) {
	e := &l.groups[gi].Items[ei]
	if l.writeChecked != nil {
		l.writeChecked(e, b)
		return
	}
	if b == nil {
		e.Checked = nil
		return
	}
	e.Checked = ui.NewSignal(*b)
}

// EntryHasChildren reports whether entry ei in group gi has submenu groups.
func (l *menuGroupLevel) EntryHasChildren(gi, ei int) bool {
	return len(l.groups[gi].Items[ei].Children) > 0
}

// EntryChildren returns the submenu level for entry ei in group gi, or nil.
func (l *menuGroupLevel) EntryChildren(gi, ei int) toolbarcore.SubmenuLevel {
	ch := l.groups[gi].Items[ei].Children
	if len(ch) == 0 {
		return nil
	}
	return &menuGroupLevel{groups: ch, readChecked: l.readChecked, writeChecked: l.writeChecked}
}

// CloneGroups shallow-copies the groups slice into a new submenu level.
func (l *menuGroupLevel) CloneGroups() toolbarcore.SubmenuLevel {
	cp := make([]menu.MenuGroup, len(l.groups))
	copy(cp, l.groups)
	return &menuGroupLevel{groups: cp, readChecked: l.readChecked, writeChecked: l.writeChecked}
}

// CloneGroupItems shallow-copies the items slice of group gi.
func (l *menuGroupLevel) CloneGroupItems(gi int) {
	src := l.groups[gi].Items
	cp := make([]menu.Entry, len(src))
	copy(cp, src)
	l.groups[gi].Items = cp
}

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

		var level func(groups []menu.MenuGroup, prefix toolbarcore.MenuPath, ancestors *toolbarcore.AncestorChain, ancestorCloned bool) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup])
		level = func(groups []menu.MenuGroup, prefix toolbarcore.MenuPath, ancestors *toolbarcore.AncestorChain, ancestorCloned bool) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup]) {
			var pendingOrig *ui.Signal[bool]
			readChecked := func(e *menu.Entry) *bool {
				sig, ok := e.Checked.(*ui.Signal[bool])
				if !ok || sig == nil {
					pendingOrig = nil
					return nil
				}
				pendingOrig = sig
				v := sig.Peek()
				return &v
			}
			writeChecked := func(e *menu.Entry, b *bool) {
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

			rootLvl := &menuGroupLevel{groups: rootChildren, readChecked: readChecked, writeChecked: writeChecked}
			curLvl := &menuGroupLevel{groups: groups, readChecked: readChecked, writeChecked: writeChecked}
			projectedLvl, branches, levelCloned := toolbarcore.ProjectSubmenuLevel(
				&proj, rootLvl, curLvl, prefix, ancestorCloned, hasDispatch, available,
			)
			projected := projectedLvl.(*menuGroupLevel).groups
			if branches.Empty() {
				return projected, nil
			}
			curAnc := toolbarcore.PushAncestor(ancestors, groupSliceKey(groups))
			childCloned := ancestorCloned || levelCloned
			type branchCoord struct{ g, r int }
			cache := map[branchCoord]*cachedSubmenuLevel{}
			return projected, func(group, row int) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup]) {
				if group < 0 || group >= len(groups) || row < 0 || row >= len(groups[group].Items) {
					return nil, nil
				}
				childGroups := groups[group].Items[row].Children
				if len(childGroups) == 0 || toolbarcore.HasAncestor(curAnc, groupSliceKey(childGroups)) {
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

	projectedGroupsMemo := ui.NewMemoFunc(readProjectedGroups, nil)
	projectedGroups := func() []menu.MenuGroup { return projectedGroupsMemo.Get() }

	readWidth := func() float32 {
		if w := toolbarcore.SanitizePositiveWidth(readMenuWidth()); w > 0 {
			return w
		}
		tok := tokens.Get()
		cw, _ := childMenuDimensions(c, mt, tok, readItem().Children, 0, tok.Typography.Body)
		return cw
	}

	theme.WithReducedMotion(reduced, func() {
		ui.DynamicOn(func() uint64 {
			return (uint64(math.Float32bits(readWidth())) << 32) | uint64(math.Float32bits(readMenuMaxHeight()))
		}, func(bits uint64) {
			w := math.Float32frombits(uint32(bits >> 32))
			mh := math.Float32frombits(uint32(bits))
			overlay.WithSubmenuSource[menu.MenuGroup](parts.Trigger, rootSourceProxy, func() {
				menu.BuildPopupNavigation(parts, projectedGroups, menu.Options{
					Label:     func() string { return readItem().Label },
					Width:     w,
					MaxHeight: mh,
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
						resolveLvl := &menuGroupLevel{
							groups: liveRoot,
							readChecked: func(e *menu.Entry) *bool {
								sig, ok := e.Checked.(*ui.Signal[bool])
								if !ok || sig == nil {
									liveSig = nil
									return nil
								}
								liveSig = sig
								v := sig.Peek()
								return &v
							},
						}
						liveID, toggle, _, invoke := toolbarcore.ResolveProjectedAction(&proj, resolveLvl, dispatchedID, dispatch != nil)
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
		})
	}).Style(paintutil.AnchorStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
}
