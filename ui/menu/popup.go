package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type popupLevelEnv struct {
	rootReadGroups  func() []MenuGroup
	rootLiveGroups  func() []MenuGroup
	rootSource      overlay.SubmenuSource[MenuGroup]
	prefixSteps     []menucore.PathStep
	onAction        func(string)
	onItemClose     func()
	anchorAvail     func() bool
	onAnchorRetired func()
	search          *submenuSearch
}

type submenuSearch struct {
	query   *ui.Signal[string]
	focus   menucore.SubmenuSearchState
	scratch menucore.SearchScratch
}

// The input and the filtered rows can observe a new placeholder in either
// order. Both use the same query for the lifetime of this panel.
func (e *popupLevelEnv) ensureSearch() *submenuSearch {
	if e.search == nil {
		e.search = &submenuSearch{query: ui.NewSignal("").OwnedWrite()}
	}
	return e.search
}

type menuGroupSlice []MenuGroup

// GroupCount returns the number of menu groups.
func (s menuGroupSlice) GroupCount() int { return len(s) }

// GroupID returns the identifier of group gi.
func (s menuGroupSlice) GroupID(gi int) string { return s[gi].ID }

// EntryCount returns the number of items in group gi.
func (s menuGroupSlice) EntryCount(gi int) int { return len(s[gi].Items) }

// EntryID returns the identifier of entry ii in group gi.
func (s menuGroupSlice) EntryID(gi, ii int) string { return s[gi].Items[ii].ID }

// EntryDisabled reports whether entry ii in group gi is disabled.
func (s menuGroupSlice) EntryDisabled(gi, ii int) bool { return s[gi].Items[ii].Disabled }

// EntryChildren returns the submenu groups of entry ii in group gi, or nil.
func (s menuGroupSlice) EntryChildren(gi, ii int) menucore.GroupList {
	ch := s[gi].Items[ii].Children
	if len(ch) == 0 {
		return nil
	}
	return menuGroupSlice(ch)
}

// SliceKey returns the backing array pointer for cycle detection.
func (s menuGroupSlice) SliceKey() any {
	if len(s) == 0 {
		return nil
	}
	return &s[0]
}

func resolveMenuEntry(groups []MenuGroup, path menucore.EntryPath) (*Entry, bool) {
	gl, gi, ii, ancDis := menucore.ResolveEntryPath(menuGroupSlice(groups), path)
	if gi < 0 || ii < 0 {
		return nil, ancDis
	}
	return &gl.(menuGroupSlice)[gi].Items[ii], ancDis
}

func resolveMenuEntryWithIndex(groups []MenuGroup, step menucore.PathStep) (*Entry, int, int, bool) {
	gi := menucore.FindOccurrenceIndex(len(groups), step.Group, func(i int) string { return groups[i].ID })
	if gi < 0 {
		return nil, -1, -1, false
	}
	items := groups[gi].Items
	ii := menucore.FindOccurrenceIndex(len(items), step.Entry, func(i int) string { return items[i].ID })
	if ii < 0 {
		return nil, -1, -1, false
	}
	return &groups[gi].Items[ii], gi, ii, true
}

func resolveMenuGroup(groups []MenuGroup, ancestors []menucore.PathStep, targetGroup menucore.IdentityKey) *MenuGroup {
	gl, gi := menucore.ResolveGroupPath(menuGroupSlice(groups), ancestors, targetGroup)
	if gi < 0 {
		return nil
	}
	return &gl.(menuGroupSlice)[gi]
}

// resolveLiveLevel walks prefixSteps from the live root groups and root
// SubmenuSource, resolving every ancestor by identity and CURRENT live (gi, ii)
// indices so parent insertions or reorders never route to a sibling branch.
func (e *popupLevelEnv) resolveLiveLevel(tracked bool) ([]MenuGroup, overlay.SubmenuSource[MenuGroup], bool) {
	var curGroups []MenuGroup
	if tracked {
		curGroups = e.rootReadGroups()
	} else {
		curGroups = readers.UntrackValue(e.rootLiveGroups)
	}
	curSrc := e.rootSource
	for _, step := range e.prefixSteps {
		anc, gi, ii, ok := resolveMenuEntryWithIndex(curGroups, step)
		if !ok || anc == nil || anc.Disabled || len(anc.Children) == 0 {
			return nil, nil, false
		}
		if curSrc != nil {
			curGroups, curSrc = curSrc(gi, ii)
		} else {
			curGroups = anc.Children
		}
		if len(curGroups) == 0 {
			return nil, nil, false
		}
	}
	return curGroups, curSrc, true
}

func resolveMenuPathLive(
	rootGroups []MenuGroup,
	rootSrc overlay.SubmenuSource[MenuGroup],
	path menucore.EntryPath,
) (*Entry, bool) {
	if rootSrc == nil {
		return resolveMenuEntry(rootGroups, path)
	}
	curGroups := rootGroups
	curSrc := rootSrc
	if len(path.Deep) == 0 {
		ent, _, _, ok := resolveMenuEntryWithIndex(curGroups, path.Root)
		if !ok {
			return nil, false
		}
		return ent, false
	}
	ancDisabled := false
	step := path.Root
	for i := range len(path.Deep) {
		anc, gi, ii, ok := resolveMenuEntryWithIndex(curGroups, step)
		if !ok || anc == nil || len(anc.Children) == 0 {
			return nil, ancDisabled
		}
		if anc.Disabled {
			ancDisabled = true
		}
		if curSrc != nil {
			curGroups, curSrc = curSrc(gi, ii)
		} else {
			curGroups = anc.Children
		}
		if len(curGroups) == 0 {
			return nil, ancDisabled
		}
		step = path.Deep[i]
	}
	ent, _, _, ok := resolveMenuEntryWithIndex(curGroups, step)
	if !ok {
		return nil, ancDisabled
	}
	return ent, ancDisabled
}

func (e *popupLevelEnv) dispatchEntry(path menucore.EntryPath, checked ui.Reader[bool], keepOpen bool) {
	if e.anchorAvail != nil && !e.anchorAvail() {
		if e.onAnchorRetired != nil {
			e.onAnchorRetired()
		}
		return
	}
	fullPath := menucore.PrependEntryPath(e.prefixSteps, path)
	cur, ancestorDisabled := resolveMenuPathLive(readers.UntrackValue(e.rootLiveGroups), e.rootSource, fullPath)
	if !keepOpen && e.onItemClose != nil {
		e.onItemClose()
	}
	if cur == nil {
		return
	}
	hasWritableChk := readers.Writable(cur.Checked)
	// A live reader may rebuild transient check signals. A plain action
	// must never acquire a writable binding at dispatch, or vice versa.
	if hasWritableChk != readers.Writable(checked) {
		return
	}
	toggle, invoke := menucore.CanDispatchEntry(ancestorDisabled, cur.Disabled, len(cur.Children) > 0, hasWritableChk, e.onAction != nil)
	if toggle {
		toggleBoolReader(cur.Checked)
	}
	if invoke {
		e.onAction(cur.ID)
	}
}

func (e *popupLevelEnv) dispatchGroupAction(groupKey menucore.IdentityKey, label string) {
	if e.anchorAvail != nil && !e.anchorAvail() {
		if e.onAnchorRetired != nil {
			e.onAnchorRetired()
		}
		return
	}
	liveGroups, _, ok := e.resolveLiveLevel(false)
	if !ok {
		return
	}
	g := resolveMenuGroup(liveGroups, nil, groupKey)
	if g == nil || len(g.Items) == 0 || g.ActionLabel != label {
		return
	}
	if menucore.CanDispatchGroupAction(g.ActionLabel != "", g.OnAction != nil) {
		g.OnAction()
	}
}

const menuEdgeMargin = 12

// MenuBase first gives focus to its panel. Hand it to the first available
// command in the same event, or when the host supplies the initial content.
type initialMenuFocus struct {
	panel ui.Element
	first ui.Element
	done  bool
}

func startMenuFocus(panel ui.Element) *initialMenuFocus {
	f := &initialMenuFocus{panel: panel}
	ui.Watch(panel.FocusWithin, func(within, prev bool) {
		if within && panel.Focused() {
			f.take()
		} else if within || prev {
			f.done = true
		}
	})
	return f
}

func (f *initialMenuFocus) offer(item ui.Element, disabled *ui.Memo[bool]) {
	if f == nil || f.done || f.first.Valid() {
		return
	}
	if disabled != nil && disabled.Peek() {
		ui.Watch(func() bool { return !f.done && !disabled.Get() }, func(ready, _ bool) {
			if ready {
				f.offer(item, nil)
			}
		})
		return
	}
	f.first = item
	f.take()
}

func (f *initialMenuFocus) take() {
	if !f.done && f.first.Valid() && f.panel.Focused() {
		f.done = true
		f.first.Focus(ui.FocusOptions{FocusVisible: true})
	}
}

func buildPopupInternal(
	c *ui.Context,
	m *ui.MenuParts,
	source readers.List[MenuGroup],
	o Options,
	nav popupNavigation,
	hover *menuHoverState,
	dirReader ui.Reader[ui.Direction],
	onItemClose func(),
	anchorAvail func() bool,
	onAnchorRetired func(),
) {
	register := overlay.CardPanelRegistration()
	isButton := nav.isButton
	o.Width = kernelbase.FiniteOrZero32(o.Width)
	o.MaxHeight = kernelbase.PosFiniteOrDefault32(o.MaxHeight, 360)
	liveGroups := readers.Live(source.Static, source.Live)
	readTitle := func() string { return prop.ReadText(o.Title) }
	readDetail := func() string { return prop.ReadText(o.Detail) }
	readHeaderIcon := func() *ui.SVG {
		if o.HeaderIcon == nil {
			return nil
		}
		return o.HeaderIcon()
	}
	readHeaderID := func() *MenuIdentity {
		if o.HeaderIdentity == nil {
			return nil
		}
		return o.HeaderIdentity()
	}
	readFooter := func() []MenuFooterAction {
		if o.Footer == nil {
			return nil
		}
		return o.Footer()
	}
	reduced := motion.Reduced()

	captured := *overlay.SubmenuSourceFor[MenuGroup](m.Trigger)
	if nav.drag == nil {
		nav.drag = captured.Drag
	}
	if nav.drag == nil {
		nav.drag = overlay.BindMenuDrag(m.Trigger, isButton)
	}
	if nav.escape == nil {
		nav.escape = new(mount.EscapePress)
		nav.escape.Bind(m.Trigger)
	}

	offset := float32(0)
	if isButton {
		offset = 4
	}

	mountPopup := func(place ui.Placement) {
		m.Popup(func(panel ui.Element) {
			nav.escape.Panel(panel)
			readGroups := readers.Replacement(source.Static, source.Live)
			slot := captured
			if m.Trigger.Valid() {
				if live := overlay.SubmenuSourceFor[MenuGroup](m.Trigger); live.Source != nil {
					slot = *live
				}
			}
			rootSource := slot.Source
			panel.FocusRing(false)
			panel.Direction(dirReader.Peek())
			readers.WatchInt(func() int { return int(dirReader.Get()) }, func(raw, _ int) {
				if panel.Valid() {
					panel.Direction(ui.Direction(raw))
				}
			})

			panelTokens := paintutil.ObserveTheme(panel)
			sizeReader := c.Size()
			var sideDir ui.Reader[ui.Direction]
			if isButton && (o.Placement == Before || o.Placement == After) {
				sideDir = dirReader
				if o.Placement == Before {
					sideDir = ui.NewMemo(func() ui.Direction {
						if dirReader.Get() == ui.RightToLeft {
							return ui.LeftToRight
						}
						return ui.RightToLeft
					})
				}
			}
			sideClampDX := attachSideClamp(c, panel, menuEdgeMargin, m.Trigger, sideDir, offset)
			var anchorLayout *overlay.AnchorLayout
			if isButton && m.Trigger.Valid() {
				anchorLayout = overlay.WatchAnchorLayout(m.Trigger)
			}

			panel.MaterialFunc(func() ui.Material {
				return panelTokens.Get().FloatingMaterial()
			})

			measure := &menuMeasure{ctx: c}
			type panelContentLayout struct {
				prefix    float32
				reqW      float32
				minFloor  float32
				nested    bool
				hasHeader bool
			}
			var curLayout panelContentLayout
			var hasLayout bool
			contentLayoutVer := readers.VersionMemo(func() bool {
				_ = c.Locale()
				_ = c.Zoom()
				tok := panelTokens.Get()
				groups := readGroups()
				hasHeaderID := readHeaderID() != nil
				hasTitle := readTitle() != ""
				hasDetail := readDetail() != ""
				var rootPrefixW float32
				reqW := o.Width
				switch {
				case reqW > 0:
					rootPrefixW = menuPrefixWidth(measure, tok, groups)
				case slot.Measure != nil:
					reqW, rootPrefixW = slot.Measure(groups)
				default:
					var commandPanelW float32
					rootPrefixW, commandPanelW = menuCommandLayout(measure, tok, groups, o.TrailingIconMode)
					if !simpleMenu(groups, hasTitle, hasDetail, readHeaderIcon() != nil, hasHeaderID, len(readFooter()) > 0, o.Placement) {
						reqW = max(float32(280), commandPanelW)
					}
				}
				var minFloor float32
				if reqW > 0 {
					minFloor = menucore.CommandMinPanelWidth(rootPrefixW, menuHasLeadingSlot(groups))
					if slot.Measure != nil && o.Width <= 0 {
						reqW = max(reqW, minFloor)
					}
				}
				next := panelContentLayout{
					prefix:    rootPrefixW,
					reqW:      reqW,
					minFloor:  minFloor,
					nested:    reqW > 0 && menuHasChildren(groups),
					hasHeader: hasHeaderID || hasTitle || hasDetail,
				}
				if !hasLayout || next != curLayout {
					curLayout = next
					hasLayout = true
					return true
				}
				return false
			})

			panel.Style(s.Dynamic(func() s.Attr {
				tok := panelTokens.Get()
				sz := sizeReader.Get()
				contentLayoutVer.Get()
				cl := curLayout
				pl := o.Placement
				reqH := o.MaxHeight
				width := cl.reqW
				if width > 0 {
					width = menucore.PanelWidthWithFloor(sz.Width, width, cl.minFloor, cl.nested)
				}
				var trigRect ui.Rect
				if isButton && pl != After && pl != Before {
					if anchorLayout != nil {
						trigRect = anchorLayout.Bounds().Get()
					}
					if trigRect == (ui.Rect{}) && m.Trigger.Valid() {
						trigRect = m.Trigger.Bounds()
					}
				}
				maxH := menucore.PopupMaxHeight(sz.Height, toCoreRect(trigRect), isButton, toCorePlacement(pl), reqH)
				clampedW, minW, maxHClamped := menucore.ClampPopupBounds(sz.Width, sz.Height, width, maxH)
				defMinW, defMaxW := menucore.StylePanelWidthLimits(sz.Width)

				pad := s.Padding(6)
				if cl.hasHeader {
					pad = s.Padding(0, 6, 6, 6)
				}
				attrs := []s.Attr{
					tok.FloatingStyle(),
					pad,
					s.Overflow(s.Scroll),
					s.MaxHeight(maxHClamped),
				}
				if clampedW > 0 {
					attrs = append(attrs, s.Width(clampedW), s.MinWidth(minW), s.MaxWidth(clampedW))
				} else {
					attrs = append(attrs, s.MinWidth(defMinW), s.MaxWidth(defMaxW))
				}
				dx := sideClampDX.Get()
				if dx == 0 && (place.Side == ui.SideRight || place.Side == ui.SideLeft) && m.Trigger.Valid() {
					wEst := clampedW
					if wEst <= 0 {
						wEst = defMinW
					}
					side := toUIPlacement(pl, dirReader.Get() == ui.RightToLeft, offset, menuEdgeMargin).Side
					anchor := m.Trigger.Bounds()
					dx = overlay.SideClampShift(sz.Width, menuEdgeMargin, offset, wEst, anchor, place.Side)
					// When both sides fit, native placement honors the side
					// registered at mount even if direction changed while closed.
					left, right := anchor.X-offset-wEst, anchor.X+anchor.W+offset
					if side != place.Side && left >= menuEdgeMargin && right+wEst <= sz.Width-menuEdgeMargin {
						dx = right - left
						if side == ui.SideLeft {
							dx = -dx
						}
					}
				}
				if dx != 0 {
					attrs = append(attrs, s.X(dx))
				}
				return s.Of(attrs...)
			}))

			bindPropLabel(panel, o.Label)
			hover.observePanel(panel)
			press := entryPress{drag: nav.drag}
			var rootGuard *kbRevealGuard

			// Sticky header identity or title/detail header.
			ui.Show(func() bool { return readHeaderID() != nil }, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.NoShrink(true),
					s.Position(s.Sticky),
					s.Top(0),
					s.Padding(6, 0, 0, 0),
					menuStickyHeaderStyle(panelTokens),
				).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(10), s.Gap(10), s.Align(s.Center)).Children(func() {
						menuIdentityContent(panelTokens, func() MenuIdentity {
							if id := readHeaderID(); id != nil {
								return *id
							}
							return MenuIdentity{}
						}, 36, nil, func() s.Color { return panelTokens.Get().Surface.Overlay })
					})
					menuSeparator()
				})
			}, func() {
				menuHeader(panelTokens, readTitle, readDetail, readHeaderIcon)
			})

			var buildLevel func(
				parts *ui.MenuParts,
				levelPanel ui.Element,
				restoreParent func(),
				levelTokens ui.Reader[*theme.Tokens],
				root bool,
				readSearchPlaceholder func() string,
				prefixWidth func() float32,
				prefixSteps []menucore.PathStep,
			)

			buildLevel = func(
				parts *ui.MenuParts,
				levelPanel ui.Element,
				restoreParent func(),
				levelTokens ui.Reader[*theme.Tokens],
				root bool,
				readSearchPlaceholder func() string,
				prefixWidth func() float32,
				prefixSteps []menucore.PathStep,
			) {
				if root {
					nav.drag.Panel(levelPanel)
				} else {
					nav.drag.ChildPanel(levelPanel)
				}
				if register != nil {
					register(levelPanel)
				}
				env := &popupLevelEnv{
					rootReadGroups:  readGroups,
					rootLiveGroups:  liveGroups,
					rootSource:      rootSource,
					prefixSteps:     prefixSteps,
					onAction:        o.OnAction,
					onItemClose:     onItemClose,
					anchorAvail:     anchorAvail,
					onAnchorRetired: onAnchorRetired,
				}

				var hasSearch *ui.Memo[bool]
				var level ui.Reader[*menuLevelSnapshot]
				var groupFocus map[rowSlot]func() bool
				if !root {
					groupFocus = make(map[rowSlot]func() bool)
					hasSearch = ui.NewMemo(func() bool { return readSearchPlaceholder() != "" })
					initialSearch := hasSearch.Peek()
					levelPanel.OnKey(func(k ui.KeyEvent) bool {
						if env.search != nil && hasSearch.Peek() {
							env.search.focus.OnPanelNavKey(toCoreNavKey(k.Key), k.Mods == 0)
						}
						return false
					})
					ui.Show(hasSearch, func() {
						search := env.ensureSearch()
						search.focus.SyncAnchor(parts.Trigger.ID())
						focus := search.focus.ShouldFocusInput(initialSearch, false, parts.Trigger.Valid(), false, false)
						query := search.query
						renderSubmenuSearchBar(c, levelPanel, parts.Trigger, m.Trigger, hover, &search.focus, query, focus, levelTokens, readSearchPlaceholder, func() {
							for _, group := range level.Peek().groups.order {
								if focus := groupFocus[group]; focus != nil && focus() {
									return
								}
							}
						})
						ui.Watch(query.Get, func(next, previous string) {
							if next != previous {
								hover.clearSession()
							}
						})
						ui.OnCleanup(func() {
							query.Set("")
							search.scratch.Reset()
						})
					})
				}

				var initial *initialMenuFocus
				if root && (nav.focusFirst || slot.TakeFocusFirst != nil && slot.TakeFocusFirst()) {
					initial = startMenuFocus(levelPanel)
				}
				showMenuReturnFocus(c, levelPanel, parts.Trigger, m.Trigger)
				kbGuard := attachKBRevealGuard(levelPanel, panel, parts)
				if root {
					rootGuard = kbGuard
				}
				level = readers.Memo(func() *menuLevelSnapshot {
					gs, source, _ := env.resolveLiveLevel(true)
					q := ""
					var scratch *menucore.SearchScratch
					if hasSearch != nil && hasSearch.Get() {
						search := env.ensureSearch()
						q = kernelbase.NormalizeQuery(search.query.Get())
						scratch = &search.scratch
					}
					snapshot := buildMenuLevel(gs, source, scratch, q, prefixWidth())
					if q != "" {
						for _, group := range snapshot.groups.data {
							for _, d := range group.items.data {
								if len(d.path.Deep) > 0 && d.entry.Prefix != "" {
									snapshot.prefixWidth = max(snapshot.prefixWidth, menuCommandWidth(measure, levelTokens.Get(), d.entry.Prefix))
								}
							}
						}
					}
					return snapshot
				})

				ui.Show(func() bool { return level.Get().noMatches }, func() {
					ui.Text(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "menuNoMatches", nil)
					}).Style(
						s.Padding(8, 10),
						paintutil.Caption(levelTokens),
					)
				})

				readers.WatchChange(func() any { return level.Get() }, func() { kbGuard.reveal.Refresh() })
				mountRows(kbGuard, func() []rowSlot { return level.Get().groups.order }, func(gs rowSlot) ui.Element {
					group := func() menuGroupData { return level.Get().groups.data[gs] }
					groupBox := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2))
					readHeader := func() groupHeaderSnap { return group().header }
					ui.Watch(func() string { return readHeader().label }, func(lbl, _ string) {
						if !groupBox.Valid() {
							return
						}
						if lbl != "" {
							groupBox.Role(ui.RoleGroup).Label(lbl)
						} else {
							groupBox.Role(ui.RoleNone).Label("")
						}
					})

					groupBox.Children(func() {
						ui.Show(func() bool { return group().separator }, menuSeparator)
						renderMenuGroupHeader(parts, levelTokens, readHeader, func() {
							env.dispatchGroupAction(gs.key, ui.Untrack(readHeader).actionLabel)
						}, initial, &press, kbGuard)

						focus := mountRows(kbGuard, func() []rowSlot { return group().items.order }, func(sl rowSlot) ui.Element {
							data := func() menuItemData { return group().items.data[sl] }
							isDisabled := ui.NewMemo(func() bool {
								d := data()
								hasChildren := len(d.entry.Children) > 0
								hasWritableChk := readers.Writable(d.entry.Checked)
								return menucore.EntryDisabled(d.entry.Disabled, hasChildren, hasWritableChk, o.OnAction != nil)
							})

							item, subParts := sl.item(parts, isDisabled)
							initial.offer(item, isDisabled)
							switch sl.kind {
							case menucore.KindCheck:
								item.Role(ui.RoleMenuItemCheckBox).Checked(func() bool {
									return readers.Flag(data().entry.Checked)
								})
							case menucore.KindRadio:
								item.Role(ui.RoleMenuItemRadio).Checked(func() bool {
									return readers.Flag(data().entry.Selected)
								})
							}
							kbGuard.watchItem(item, isDisabled)
							pressedSig := ui.NewSignal(false).OwnedWrite()

							var subOpen *ui.Signal[bool]
							var side *ui.Signal[ui.Side]
							if subParts != nil {
								subOpen = ui.NewSignal(false).OwnedWrite()
								side = ui.NewSignal(ui.Side(0)).OwnedWrite()
							}
							renderSnap := readers.MemoFunc(func() *entryRenderSnap {
								snapshot := level.Get()
								d := snapshot.groups.data[gs].items.data[sl]
								return &entryRenderSnap{
									entry:          d.entry,
									subSide:        side,
									submenu:        sl.kind == menucore.KindSubmenu,
									leadingSlot:    snapshot.leadingSlot,
									prefixWidth:    snapshot.prefixWidth,
									searchCategory: d.searchCategory,
									trailingMode:   o.TrailingIconMode,
									disabled:       isDisabled.Get(),
								}
							}, nil)

							menuEntryContent(c, item, renderSnap, levelTokens, dirReader, pressedSig, subOpen, reduced, nil)
							if subParts != nil || !root && sl.kind == menucore.KindAction {
								item.FocusRing(true)
								readers.WatchFunc(func() theme.FocusTokens { return levelTokens.Get().Focus }, func(focus, _ theme.FocusTokens) {
									item.FocusRingColor(focus.Ring).FocusRingOffset(-max(focus.Width, theme.BorderWidthStrong))
								}, func(a, b theme.FocusTokens) bool { return a == b })
							}

							click := func() {}
							if subParts != nil {
								placement := ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: 2, EdgeMargin: 12}
								mountSubmenu(subParts, levelPanel, restoreParent, isDisabled, subOpen, placement, func(subPanel ui.Element, restore func()) {
									// Resolve live child groups from root by identity and CURRENT
									// indices at every level so parent reorders never route to siblings.
									initD := readers.UntrackValue(data)
									nextPrefix := append(prefixSteps[:len(prefixSteps):len(prefixSteps)], initD.path.Root)
									subStyleEnv := &popupLevelEnv{
										rootReadGroups: readGroups,
										rootLiveGroups: liveGroups,
										rootSource:     rootSource,
										prefixSteps:    nextPrefix,
									}
									if rootSource != nil && initD.entry.ID == "" {
										if _, _, ok := subStyleEnv.resolveLiveLevel(false); !ok {
											c.Post(func() {
												if subPanel.Valid() {
													subParts.Close()
												}
											})
											return
										}
									}
									subPanel.Direction(dirReader.Peek())
									readers.WatchInt(func() int { return int(dirReader.Get()) }, func(raw, _ int) {
										if subPanel.Valid() {
											subPanel.Direction(ui.Direction(raw))
										}
									})

									subTokens := paintutil.ObserveTheme(subPanel)
									subClampDX := attachSideClamp(c, subPanel, 12, item, dirReader, 2)
									subPlaceholderFn := func() string { return data().entry.SearchPlaceholder }

									trackSubmenuSide(item, subPanel, side)
									subGroupsFn := func() []MenuGroup {
										gs, _, ok := subStyleEnv.resolveLiveLevel(true)
										if !ok {
											return nil
										}
										return gs
									}

									subPanel.MaterialFunc(func() ui.Material {
										return subTokens.Get().FloatingMaterial()
									})
									var panelWidth, commandPrefix float32
									metrics := readers.VersionMemo(func() bool {
										tok := subTokens.Get()
										sz := sizeReader.Get()
										sgs := subGroupsFn()
										sp := subPlaceholderFn()
										var requested, minFloor, pw float32
										if isControlSubmenu(sgs, sp) {
											pw = menuPrefixWidth(measure, tok, sgs)
											capW := menucore.PanelWidthWithFloor(sz.Width, 1e6, 0, true)
											requested = menuControlSubmenuWidth(measure, tok, sgs, pw, sp, capW, o.TrailingIconMode)
										} else {
											requested = o.Width
											if requested > 0 {
												pw = menuPrefixWidth(measure, tok, sgs)
											} else {
												var cmdW float32
												pw, cmdW = menuCommandLayout(measure, tok, sgs, o.TrailingIconMode)
												requested = max(float32(280), cmdW)
											}
											minFloor = menucore.CommandMinPanelWidth(pw, menuHasLeadingSlot(sgs))
										}
										w := menucore.PanelWidthWithFloor(sz.Width, requested, minFloor, true)
										changed := panelWidth != w || commandPrefix != pw
										panelWidth, commandPrefix = w, pw
										return changed
									})
									subPanel.Style(s.Dynamic(func() s.Attr {
										tok := subTokens.Get()
										sz := sizeReader.Get()
										sp := subPlaceholderFn()
										reqH := o.MaxHeight
										metrics.Get()
										w := panelWidth
										clampedW, minW, maxHClamped := menucore.ClampPopupBounds(sz.Width, sz.Height, w, reqH)
										pad := s.Padding(6)
										if sp != "" {
											pad = s.Padding(0, 6, 6, 6)
										}
										attrs := []s.Attr{
											tok.FloatingStyle(),
											pad,
											s.Overflow(s.Scroll),
											s.MaxHeight(maxHClamped),
										}
										if clampedW > 0 {
											attrs = append(attrs, s.Width(clampedW), s.MinWidth(minW), s.MaxWidth(clampedW))
										}
										dx := subClampDX.Get()
										if dx == 0 && clampedW > 0 && item.Valid() {
											side := ui.SideRight
											if dirReader.Get() == ui.RightToLeft {
												side = ui.SideLeft
											}
											dx = overlay.SideClampShift(sz.Width, 12, 2, clampedW, item.Bounds(), side)
										}
										if dx != 0 {
											attrs = append(attrs, s.X(dx))
										}
										return s.Of(attrs...)
									}))

									hover.observePanel(subPanel)
									buildLevel(
										subParts, subPanel, restore, subTokens,
										false, subPlaceholderFn, func() float32 { metrics.Get(); return commandPrefix }, nextPrefix,
									)
								})
							} else {
								click = func() {
									if env.anchorAvail != nil && !env.anchorAvail() {
										if env.onAnchorRetired != nil {
											env.onAnchorRetired()
										}
										return
									}
									d := readers.UntrackValue(data)
									env.dispatchEntry(d.path, d.entry.Checked, sl.keepOpen)
								}
							}
							if subParts == nil && captured.Drag != nil {
								mount.ObserveInput(item, func(ev ui.InputEvent) {
									if !nav.drag.TakePeerRelease(ev) || isDisabled.Peek() {
										return
									}
									if !sl.keepOpen {
										m.Close()
									}
									click()
								})
							}
							press.bind(item, pressedSig, isDisabled, click)
							if env.rootSource != nil && sl.kind == menucore.KindCheck {
								press.watchTarget(pressedSig, func() any { return data().entry.Checked })
							} else if !root && sl.kind == menucore.KindAction && slot.ReadTarget != nil {
								press.watchTarget(pressedSig, func() any { return slot.ReadTarget(data().entry.ID) })
							}
							return item
						})
						if !root {
							groupFocus[gs] = focus
							ui.OnCleanup(func() { delete(groupFocus, gs) })
						}
					})
					return ui.Element{}
				})
			}

			buildLevel(
				m, panel, func() { restorePanelFocus(c, panel) }, panelTokens,
				true, func() string { return "" }, func() float32 { contentLayoutVer.Get(); return curLayout.prefix }, nil,
			)
			menuFooter(panelTokens, m, readFooter, o.OnAction, anchorAvail, onAnchorRetired, &press, onItemClose, rootGuard)
			if nav.navigate != nil {
				nav.navigate(panel, false)
			}
		}, place)
	}

	// The native side is fixed at registration. Reposition the mounted
	// panel in attachSideClamp so direction changes keep the editor alive.
	mountPopup(toUIPlacement(o.Placement, dirReader.Peek() == ui.RightToLeft, offset, menuEdgeMargin))
}

func simpleMenu(groups []MenuGroup, hasTitle, hasDetail, hasHeaderIcon, hasHeaderIdentity, hasFooter bool, placement Placement) bool {
	if !menucore.IsSimpleMenuHeader(menucore.SimpleMenuHeader{
		HasTitle:          hasTitle,
		HasDetail:         hasDetail,
		HasHeaderIcon:     hasHeaderIcon,
		HasHeaderIdentity: hasHeaderIdentity,
		HasFooter:         hasFooter,
		Placement:         toCorePlacement(placement),
	}) {
		return false
	}
	for _, group := range groups {
		if group.Label != "" || group.ActionLabel != "" {
			return false
		}
		for _, item := range group.Items {
			if !menucore.IsSimpleEntry(
				item.Description != "",
				item.Value != "",
				toCoreControl(item.Control),
				item.SearchPlaceholder != "",
				item.Avatar != nil,
				item.Prefix != "",
				item.Shortcut != nil,
				item.Badge != nil,
				item.IconBadge != nil,
				len(item.Children) > 0,
			) {
				return false
			}
		}
	}
	return true
}

func menuHasLeadingSlot(groups []MenuGroup) bool {
	for _, group := range groups {
		for _, item := range group.Items {
			if menuEntryHasLeadingSlot(item) {
				return true
			}
		}
	}
	return false
}

func menuHasChildren(groups []MenuGroup) bool {
	for _, g := range groups {
		for _, e := range g.Items {
			if len(e.Children) > 0 {
				return true
			}
		}
	}
	return false
}

func menuStickySurface(tok *theme.Tokens) s.Color {
	return tok.RestingSurface(tok.Surface.Overlay)
}

func menuHeader(
	tokens ui.Reader[*theme.Tokens],
	readTitle func() string,
	readDetail func() string,
	readIcon func() *ui.SVG,
) {
	iconMemo := memoIcon(readIcon)
	ui.Show(func() bool {
		return readTitle() != "" || readDetail() != ""
	}, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Position(s.Sticky),
			s.Top(0),
			s.Padding(6, 0, 0, 0),
			menuStickyHeaderStyle(tokens),
		).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(8, 10),
				s.Align(s.Center),
				s.Gap(menucore.ItemGap),
			).Children(func() {
				ui.Show(func() bool { return iconMemo.Get() != nil }, func() {
					ui.Dynamic(func() {
						svg := iconMemo.Get()
						if svg == nil {
							return
						}
						ui.Icon(svg).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true)).AccessHidden(true)
					})
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
					ui.Show(func() bool { return readTitle() != "" }, func() {
						// Keep both ends of the target name, including file extensions.
						ui.Text(readTitle).TruncateMiddle().Style(
							s.FontWeight(s.Semibold),
							s.SingleLine(true),
							s.MinWidth(0),
							paintutil.BodySize(tokens),
						)
					})
					hasDetail := ui.NewMemo(func() bool { return readDetail() != "" })
					ui.Show(hasDetail, func() {
						ui.Text(readDetail).Style(
							s.LineHeight(1.5),
							paintutil.Caption(tokens),
						)
					})
				})
			})
			menuSeparator()
		})
	})
}

func menuSeparator() {
	ui.Column().Style(s.Margin(6, 4), s.NoShrink(true)).Children(func() {
		divider.Divider(divider.Options{Hairline: true})
	})
}
