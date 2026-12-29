package toolbar

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func groupSliceKey(groups []menu.MenuGroup) any {
	if len(groups) == 0 {
		return nil
	}
	return struct {
		first  *menu.MenuGroup
		length int
	}{&groups[0], len(groups)}
}

type menuGroupLevel struct {
	groups []menu.MenuGroup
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

// EntryTarget identifies writable checks and anonymous commands.
func (l *menuGroupLevel) EntryTarget(gi, ei int) (binding any, label string) {
	e := &l.groups[gi].Items[ei]
	if e.ID == "" {
		label = e.Label
	}
	if sig, ok := e.Checked.(*ui.Signal[bool]); ok && sig != nil {
		binding = sig
	}
	return binding, label
}

// IsolateChecked keeps the view live while reserving writes for dispatch.
func (l *menuGroupLevel) IsolateChecked(gi, ei int) {
	e := &l.groups[gi].Items[ei]
	e.Checked = readOnlyBoolReader{src: e.Checked.(*ui.Signal[bool])}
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
	return &menuGroupLevel{groups: ch}
}

// clonedSubmenuMarker preserves non-empty Children presence on cloned entries
// whose children load through SubmenuSource. Search panels also measure
// descendants directly, so their rows need the actual child slices.
var clonedSubmenuMarker = [1]menu.MenuGroup{{}}

// CloneGroups freezes branch coordinates even if the host reuses its
// slices. All siblings share one allocation with disjoint capacities.
func (l *menuGroupLevel) CloneGroups() toolbarcore.SubmenuLevel {
	groups := slices.Clone(l.groups)
	total := 0
	for i := range groups {
		total += len(groups[i].Items)
	}
	entries := make([]menu.Entry, total)
	for i := range groups {
		n := copy(entries, groups[i].Items)
		items := entries[:n:n]
		groups[i].Items = items
		entries = entries[n:]
	}
	return &menuGroupLevel{groups: groups}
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

type unclonedGroupSnap struct {
	id    string
	count int
}

type unclonedEntrySnap struct {
	id    string
	label string
}

// cachedUnclonedLevel caches branch routing for a branch-only level whose
// projected slice is groups itself (never cloned). Because projected aliases
// groups, live field edits stay visible; any structural, ID, action, or
// anonymous-label edit invalidates the entry.
type cachedUnclonedLevel struct {
	srcGroups []menu.MenuGroup
	groups    []unclonedGroupSnap
	entries   []unclonedEntrySnap
	source    overlay.SubmenuSource[menu.MenuGroup]
}

func makeCachedUnclonedLevel(groups []menu.MenuGroup, src overlay.SubmenuSource[menu.MenuGroup]) *cachedUnclonedLevel {
	total := 0
	for i := range groups {
		total += len(groups[i].Items)
	}
	c := &cachedUnclonedLevel{
		srcGroups: groups,
		groups:    make([]unclonedGroupSnap, len(groups)),
		entries:   make([]unclonedEntrySnap, 0, total),
		source:    src,
	}
	for gi := range groups {
		g := &groups[gi]
		c.groups[gi] = unclonedGroupSnap{id: g.ID, count: len(g.Items)}
		for ei := range g.Items {
			e := &g.Items[ei]
			lbl := ""
			if e.ID == "" {
				lbl = e.Label
			}
			c.entries = append(c.entries, unclonedEntrySnap{id: e.ID, label: lbl})
		}
	}
	return c
}

func (c *cachedUnclonedLevel) matches(groups []menu.MenuGroup) bool {
	if len(c.srcGroups) != len(groups) || (len(groups) > 0 && &c.srcGroups[0] != &groups[0]) {
		return false
	}
	idx := 0
	for gi := range groups {
		g := &groups[gi]
		snap := c.groups[gi]
		if g.ID != snap.id || (g.ActionLabel != "" && g.OnAction != nil) || len(g.Items) != snap.count {
			return false
		}
		for ei := range g.Items {
			e := &g.Items[ei]
			es := c.entries[idx]
			idx++
			if len(e.Children) == 0 || e.ID != es.id || (e.ID == "" && e.Label != es.label) {
				return false
			}
		}
	}
	return true
}

func buildItemPopup(
	c *ui.Context,
	mt *textmeasure.Table,
	parts *ui.MenuParts,
	openSig *ui.Signal[bool],
	readItem func() Item,
	menuWidth float32,
	menuMaxHeight float32,
	onAction func(string),
	tokens ui.Reader[*theme.Tokens],
	available func() bool,
	panels *overlay.AttachedPanels,
	drag *overlay.MenuDrag,
) {
	var (
		proj           toolbarcore.SubmenuActionProjection
		latestSource   overlay.SubmenuSource[menu.MenuGroup]
		alive          = true
		secondarySteal bool
		blockAction    bool
	)
	ui.OnCleanup(func() {
		alive = false
		// Native selection closes More before calling the chosen leaf.
		// Keep its projection alive for that callback only.
		if openSig == nil {
			c.Post(func() { proj.Reset(); latestSource = nil })
		} else {
			proj.Reset()
			latestSource = nil
		}
		secondarySteal = false
		blockAction = false
	})
	rootSourceProxy := func(group, row int) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup]) {
		if latestSource == nil {
			return nil, nil
		}
		return latestSource(group, row)
	}

	hasDispatch := onAction != nil
	readProjectedGroups := func() []menu.MenuGroup {
		item := readItem()
		rootChildren := item.Children
		rootLvl := &menuGroupLevel{groups: rootChildren}

		var level func(groups []menu.MenuGroup, levelID uint64, prefix toolbarcore.MenuPath, ancestors *toolbarcore.AncestorChain, searchable bool) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup], bool)
		level = func(groups []menu.MenuGroup, levelID uint64, prefix toolbarcore.MenuPath, ancestors *toolbarcore.AncestorChain, searchable bool) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup], bool) {
			curLvl := &menuGroupLevel{groups: groups}
			// Even the first level crosses a native close before dispatch, so
			// every leaf needs its path and binding preserved for validation.
			projectedLvl, branches, levelCloned := toolbarcore.ProjectSubmenuLevel(
				&proj, levelID, rootLvl, curLvl, prefix, true, hasDispatch, available,
			)
			projected := projectedLvl.(*menuGroupLevel).groups
			if levelCloned {
				for _, g := range projected {
					for i := range g.Items {
						e := &g.Items[i]
						if len(e.Children) == 0 {
							e.Children = nil
						} else if !searchable {
							e.Children = clonedSubmenuMarker[:]
						}
					}
				}
			}
			branchCount := branches.Len()
			if branchCount == 0 {
				return projected, nil, levelCloned
			}
			curAnc := toolbarcore.PushAncestor(ancestors, groupSliceKey(groups))
			var unclonedCache []*cachedUnclonedLevel
			return projected, func(group, row int) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup]) {
				step, branchIdx, ok := branches.Lookup(group, row)
				if !ok {
					return nil, nil
				}
				// A lazy open can follow an in-place reorder. Coordinates
				// describe the projection, not necessarily the host slice.
				gi, ei := group, row
				if gi >= len(groups) || groups[gi].ID != step.Group.ID ||
					ei >= len(groups[gi].Items) || groups[gi].Items[ei].ID != step.Entry.ID ||
					(step.BranchLabel != nil && groups[gi].Items[ei].Label != *step.BranchLabel) {
					_, gi, ei, _ = toolbarcore.ResolveMenuPath(curLvl, toolbarcore.AppendMenuPath(toolbarcore.MenuPath{}, step))
					if gi < 0 || ei < 0 {
						return nil, nil
					}
				}
				parent := &groups[gi].Items[ei]
				childGroups := parent.Children
				if parent.Disabled || len(childGroups) == 0 {
					return nil, nil
				}
				if branchIdx < len(unclonedCache) {
					if hit := unclonedCache[branchIdx]; hit != nil && hit.matches(childGroups) {
						return childGroups, hit.source
					}
				}
				if toolbarcore.HasAncestor(curAnc, groupSliceKey(childGroups)) {
					return nil, nil
				}
				childLevelID := proj.ChildLevel(levelID, step)
				pg, cs, cloned := level(childGroups, childLevelID, toolbarcore.AppendMenuPath(prefix, step), curAnc, parent.SearchPlaceholder != "")
				if !cloned && cs != nil {
					if unclonedCache == nil {
						unclonedCache = make([]*cachedUnclonedLevel, branchCount)
					}
					unclonedCache[branchIdx] = makeCachedUnclonedLevel(childGroups, cs)
				} else if branchIdx < len(unclonedCache) {
					unclonedCache[branchIdx] = nil
				}
				return pg, cs
			}, levelCloned
		}

		projected, childrenSrc, _ := level(rootChildren, 0, toolbarcore.MenuPath{}, nil, false)
		latestSource = childrenSrc
		return projected
	}

	mountPopup := func(placement menu.Placement) {
		projectedGroups := readers.MemoFunc(readProjectedGroups, nil).Get

		explicitMenuW := toolbarcore.SanitizePositiveWidth(menuWidth)

		overlay.WithSubmenuSource[menu.MenuGroup](parts.Trigger, rootSourceProxy, func() {
			overlay.SubmenuSourceFor[menu.MenuGroup](parts.Trigger).Drag = drag
			menu.BuildPopupNavigation(parts, projectedGroups, menu.Options{
				Label:     func() string { return readItem().Label },
				Placement: placement,
				Width:     explicitMenuW,
				MaxHeight: menuMaxHeight,
				OnAction: func(dispatchedID string) {
					if blockAction {
						blockAction = false
						return
					}
					if !available() {
						return
					}
					liveItem := readers.UntrackValue(readItem)
					if itemMeta(liveItem).Unavailable() {
						return
					}
					liveID, toggle, binding, invoke := toolbarcore.ResolveProjectedAction(&proj, &menuGroupLevel{groups: liveItem.Children}, dispatchedID, hasDispatch)
					if toggle || invoke {
						sig, _ := binding.(*ui.Signal[bool])
						commitItem(liveID, sig, ui.Element{}, nil, onAction)
					}
				},
			}, true, func(panel ui.Element, _ bool) {
				mount.ObserveInput(panel, func(ev ui.InputEvent) {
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
		}, func(groups []menu.MenuGroup) (float32, float32) {
			tok := tokens.Get()
			w, prefix := childMenuDimensions(c, mt, tok, groups, 0, tok.Typography.Body)
			if prefix > 0 {
				prefix = menucore.CommandPrefixWidth(prefix)
			}
			return w, prefix
		})
	}
	// A folded command is mounted with More. Its native submenu owns
	// opening and closing, while inline triggers have an explicit signal.
	if openSig == nil {
		overlay.WithCardPanels(func(panel ui.Element) { panels.Register(panel) }, func() { mountPopup(menu.After) })
		return
	}
	ui.Watch(openSig.Get, func(open, prev bool) {
		if open {
			mountPopup(menu.BelowStart)
		} else if prev {
			c.Post(func() {
				if alive && !openSig.Peek() {
					proj.Reset()
					latestSource = nil
				}
			})
		}
	})
}
