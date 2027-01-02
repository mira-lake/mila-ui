package breadcrumb

import (
	"net/url"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Item is a host-provided location with a stable, nonempty, unique ID. Children
// turn an ancestor into a menu of destinations instead of a link to URL. The
// final item is always the noninteractive current page, regardless of its URL.
// IDs in a destination menu must be unique throughout that menu.
type Item struct {
	// ID is a stable, nonempty identifier unique within the path or menu.
	ID string
	// Label is the caller-localized display text for the location.
	Label string
	// URL is the navigation destination when Children is empty and the item is not current.
	URL string
	// Icon optionally renders a leading vector icon beside Label.
	Icon *ui.SVG
	// Disabled prevents activating this item's link or destination menu.
	Disabled bool
	// Children turns an ancestor into a destination menu instead of a link to URL.
	Children []Item
}

// Options configures a path, not browsing history. Separator defaults to a
// directional chevron; nonempty text (for example "/" or "·") replaces it.
// MaxItems >= 3 folds middle ancestors into one menu when the path exceeds that
// count, preserving its first item and final MaxItems-2 items. Zero shows all.
// Label names the navigation landmark; a nil or empty label uses a localized
// default.
//
// Router optionally routes relative path destinations to that *ui.Router while
// non-path URLs continue opening through Context.OpenURL. When Router is nil,
// inline relative links still route automatically inside an enclosing
// Router.View via native ui.Link, whereas destination menu popups render in an
// overlay layer outside Router.View and require Router to push relative paths
// instead of calling Context.OpenURL.
//
// Chain .Disabled(...) directly on the returned Element to disable the entire
// breadcrumb navigation.
type Options struct {
	// Label names the navigation landmark; nil or empty uses a localized default.
	Label prop.Text
	// Separator replaces the default directional chevron when nonempty.
	Separator string
	// MaxItems folds middle ancestors when >= 3 and the path exceeds that count; zero shows all.
	MaxItems int
	// Router routes relative path destinations instead of opening them via Context.OpenURL.
	Router *ui.Router
}

type breadcrumbKey struct {
	ID   string
	Fold bool
	Occ  int
}

func (k breadcrumbKey) keyString() string {
	prefix := "bc:item:"
	if k.Fold {
		prefix = "bc:fold:"
	}
	if k.Occ > 0 {
		return prefix + k.ID + "\x00" + strconv.Itoa(k.Occ)
	}
	return prefix + k.ID
}

type visibleEntry struct {
	item    Item
	fold    bool
	current bool
	index   int
}

type visibleSnapshot struct {
	keys  []string
	byKey map[string]visibleEntry
}

type itemKind int

const (
	itemKindCurrent itemKind = iota
	itemKindMenu
	itemKindNativeLink
	itemKindRowLink
	itemKindText
)

// Breadcrumb renders native links, current-page text and optional native menus.
// Paths wrap within the host; each separator stays with the following location.
// Only the active open menu state is retained locally, never host data.
func Breadcrumb[V ui.ListValue[Item]](items V, o Options) ui.Element {
	return mountBreadcrumb(readers.ListOf[Item](items).Getter(), o)
}

func mountBreadcrumb(readItems func() []Item, o Options) ui.Element {
	c := ui.Current()
	alive := true

	var readLabel prop.Text
	if o.Label != nil {
		readLabel = func() string {
			if l := o.Label(); l != "" {
				return l
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "breadcrumbLabel", nil)
		}
	} else {
		readLabel = i18n.Live(c, "breadcrumbLabel")
	}

	root := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Align(s.Center),
		s.Gap(theme.SpaceMicro),
	).Role(ui.RoleNavigation).Label(readLabel)

	tokens := paintutil.ObserveTheme(root)
	rootDisabled := paintutil.EffectiveDisabled(root)
	rootSentinel := paintutil.DisabledProbe(root)
	isRootDisabledSync := func() bool {
		return paintutil.DisabledNow(root, rootSentinel)
	}
	dirReader := mount.WatchDirection(c, root)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	var winHideEpoch uint64

	// Build only the visible path positions (bounded by MaxItems when folding)
	// so closed/collapsed branches do not allocate proportional to hidden depth.
	maxItems := o.MaxItems
	snapMemo := ui.NewMemoFunc(func() *visibleSnapshot {
		raw := readItems()
		if len(raw) == 0 {
			return &visibleSnapshot{}
		}
		capEst := len(raw)
		if maxItems >= 3 && capEst > maxItems {
			capEst = maxItems
		}
		keys := make([]string, 0, capEst)
		byKey := make(map[string]visibleEntry, capEst)
		counts := make(map[breadcrumbKey]int, capEst)

		for i := 0; i < len(raw); i++ {
			item := raw[i]
			fold := i == 1 && maxItems >= 3 && len(raw) > maxItems
			if fold {
				end := len(raw) - maxItems + 2
				item = Item{
					ID:       "folded",
					Label:    i18n.TextFor(i18n.ResolveLocaleIn(c), "breadcrumbMore", nil),
					Children: raw[1:end],
				}
				i = end - 1
			}
			baseKey := breadcrumbKey{ID: item.ID, Fold: fold}
			occ := counts[baseKey]
			counts[baseKey] = occ + 1
			key := breadcrumbKey{ID: item.ID, Fold: fold, Occ: occ}
			ks := key.keyString()
			ve := visibleEntry{
				item:    item,
				fold:    fold,
				current: i == len(raw)-1,
				index:   len(keys),
			}
			keys = append(keys, ks)
			byKey[ks] = ve
		}
		return &visibleSnapshot{keys: keys, byKey: byKey}
	}, nil)

	// Track mounted menu open signals so opening one ancestor menu closes any
	// other open menu and hiding or disabling the path retires open popups.
	openMenus := map[string]*ui.Signal[bool]{}
	// A pointer can leave a menu and release over the trail. Observe the
	// trail before returning it without replacing the window's input handler.
	trailInput := overlay.NewInputHub()
	mount.ObserveInput(root, func(ev ui.InputEvent) { trailInput.Dispatch(ev) })
	closeOthers := func(keep string) {
		for k, sig := range openMenus {
			if k != keep && sig.Peek() {
				sig.Set(false)
			}
		}
	}
	closeAll := func() {
		for _, sig := range openMenus {
			if sig.Peek() {
				sig.Set(false)
			}
		}
	}
	readers.WatchBool(winHidden.Get, func(hid, _ bool) {
		if hid {
			winHideEpoch++
			closeAll()
		}
	})
	readers.WatchBool(rootDisabled.Get, func(dis, _ bool) {
		if dis && isRootDisabledSync() {
			closeAll()
		}
	})
	entryKind := func(ve visibleEntry) itemKind {
		switch {
		case ve.current:
			return itemKindCurrent
		case len(ve.item.Children) > 0:
			return itemKindMenu
		case ve.item.URL != "":
			if o.Router == nil && isPathURL(ve.item.URL) {
				return itemKindNativeLink
			}
			return itemKindRowLink
		default:
			return itemKindText
		}
	}
	isInteractiveKind := func(k itemKind) bool {
		return k == itemKindMenu || k == itemKindNativeLink || k == itemKindRowLink
	}
	type slotTarget struct {
		el       ui.Element
		kind     itemKind
		disabled bool
	}
	type slotFocusReq struct {
		el           ui.Element
		current      bool
		focusVisible bool
		disabled     func() bool
	}
	slotTargets := make(map[string]slotTarget)
	var parkAnchor ui.Element
	occupied := func() bool {
		return !winActive.Peek() || winHidden.Peek() || c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin)
	}
	ownsHandoff := func() bool {
		return parkAnchor.Valid() && ui.Untrack(parkAnchor.Focused)
	}
	clearPark := func() {
		if parkAnchor.Valid() && ui.Untrack(parkAnchor.Focused) {
			mount.Blur(parkAnchor)
		}
	}
	slotNeedsUpdate := func(ck string, ve visibleEntry) bool {
		st, ok := slotTargets[ck]
		if !ok {
			return true
		}
		if st.kind != entryKind(ve) {
			return true
		}
		return isInteractiveKind(st.kind) && st.disabled != ve.item.Disabled
	}
	var (
		pendingSlot    *slotFocusReq
		pendingHandoff *int
		waitKey        string
	)
	applyPendingSlot := func() {
		req := pendingSlot
		if req == nil {
			return
		}
		pendingSlot = nil
		if alive && !occupied() && !isRootDisabledSync() && req.el.Valid() && (req.disabled == nil || !req.disabled()) {
			if req.current {
				req.el.TabStop(false).KeepFocus().FocusRing(false)
			}
			req.el.Focus(ui.FocusOptions{PreventScroll: true, FocusVisible: req.focusVisible})
		}
	}
	tryHandoff := func(pos int) {
		waitKey = ""
		if !alive || !winActive.Peek() || winHidden.Peek() || !ownsHandoff() || isRootDisabledSync() {
			pendingHandoff = nil
			clearPark()
			return
		}
		sn := snapMemo.Peek()
		if sn == nil || len(sn.keys) == 0 {
			pendingHandoff = nil
			clearPark()
			return
		}
		handed := walkNearestBreadcrumbIndices(len(sn.keys), pos, func(idx int) bool {
			ck := sn.keys[idx]
			ve := sn.byKey[ck]
			if !isInteractiveKind(entryKind(ve)) || ve.item.Disabled {
				return false
			}
			if slotNeedsUpdate(ck, ve) {
				waitKey = ck
				return true
			}
			st := slotTargets[ck]
			if !st.el.Valid() {
				return false
			}
			st.el.Focus(ui.FocusOptions{PreventScroll: true})
			if ui.Untrack(st.el.Focused) || !ownsHandoff() {
				pendingHandoff = nil
				return true
			}
			return false
		})
		if handed {
			if waitKey == "" {
				pendingHandoff = nil
			}
			return
		}
		for i := len(sn.keys) - 1; i >= 0; i-- {
			ck := sn.keys[i]
			ve := sn.byKey[ck]
			if !ve.current {
				continue
			}
			if slotNeedsUpdate(ck, ve) {
				waitKey = ck
				return
			}
			st := slotTargets[ck]
			if st.el.Valid() {
				st.el.TabStop(false).KeepFocus().FocusRing(false).Focus(ui.FocusOptions{PreventScroll: true})
				if ui.Untrack(st.el.Focused) || !ownsHandoff() {
					pendingHandoff = nil
					return
				}
			}
			break
		}
		pendingHandoff = nil
		clearPark()
	}
	notifySlotReady := func(ck string) {
		applyPendingSlot()
		if pendingHandoff != nil && waitKey == ck {
			tryHandoff(*pendingHandoff)
		}
	}

	ui.OnCleanup(func() {
		alive = false
		pendingSlot = nil
		pendingHandoff = nil
		waitKey = ""
		closeAll()
		clear(openMenus)
		clear(slotTargets)
		rootSentinel = ui.Element{}
		parkAnchor = ui.Element{}
	})

	root.Children(func() {
		parkAnchor = mount.FocusAnchor(ui.Box().Style(s.Position(s.Absolute), s.Size(0)).AccessHidden(true))
		mount.IgnoreInheritedRepeat(parkAnchor)
		mount.ForStrings(func() []string { return snapMemo.Get().keys }, func(rowKey string) {
			lastPos := 0
			if ve, ok := snapMemo.Peek().byKey[rowKey]; ok {
				lastPos = ve.index
			}
			readEntry := ui.NewMemoFunc(func() *visibleEntry {
				if ve, ok := snapMemo.Get().byKey[rowKey]; ok {
					lastPos = ve.index
					return &ve
				}
				return &visibleEntry{}
			}, sameVisibleEntry)

			readKind := func() int {
				return int(entryKind(*readEntry.Get()))
			}

			var (
				link        ui.Element
				slotFocused bool
			)
			ui.OnCleanup(func() {
				delete(slotTargets, rowKey)
				link = ui.Element{}
				_, stillInSnap := snapMemo.Peek().byKey[rowKey]
				if slotFocused && !stillInSnap && alive && winActive.Peek() && !winHidden.Peek() &&
					!isRootDisabledSync() && !occupied() && parkAnchor.Valid() {
					parkAnchor.Focus(ui.FocusOptions{PreventScroll: true})
					if ui.Untrack(parkAnchor.Focused) {
						p := lastPos
						pendingHandoff = &p
						waitKey = ""
					}
				}
			})
			onDisabledReady := func(dis bool) {
				if st, ok := slotTargets[rowKey]; ok {
					st.disabled = dis
					slotTargets[rowKey] = st
					notifySlotReady(rowKey)
				}
			}

			slotRow := ui.Row().Style(
				s.MinWidth(0),
				s.MaxWidth(s.Percent(100)),
				s.Align(s.Center),
			)
			slotRow.Children(func() {
				ui.Show(func() bool { return readEntry.Get().index > 0 }, func() {
					breadcrumbSeparator(o.Separator, tokens, dirReader)
				})

				// MyGo builds the replacement before retiring the focused link.
				// Track it on the stable slot across both kind and URL changes.
				bindLink := func(el ui.Element) {
					el.OnKey(mount.RepeatEnter)
					mount.IgnoreInheritedRepeat(el)
					old := link
					wasFocused := old.Valid() && ui.Untrack(old.Focused)
					wasFocusVisible := wasFocused && ui.Untrack(old.FocusVisible)
					link = el
					ve := readEntry.Peek()
					isDis := func() bool { return readEntry.Peek().item.Disabled }
					slotTargets[rowKey] = slotTarget{
						el:       el,
						kind:     entryKind(*ve),
						disabled: ve.item.Disabled,
					}
					el.OnFocus(func(on bool) {
						if link == el {
							slotFocused = on
						}
					})
					if wasFocused && !isDis() && !isRootDisabledSync() && !winHidden.Peek() {
						pendingSlot = &slotFocusReq{
							el:           el,
							focusVisible: wasFocusVisible,
							disabled:     isDis,
						}
					}
					slotFocused = ui.Untrack(el.Focused)
				}
				kindMemo := ui.NewMemo(readKind)
				ui.DynamicOn(kindMemo.Get, func(kind int) {
					switch itemKind(kind) {
					case itemKindCurrent:
						page := breadcrumbText(readEntry, true, tokens)
						prev := link
						wasFocused := prev.Valid() && ui.Untrack(prev.Focused)
						wasFocusVisible := wasFocused && ui.Untrack(prev.FocusVisible)
						link = page
						mount.IgnoreInheritedRepeat(page)
						slotTargets[rowKey] = slotTarget{el: page, kind: itemKindCurrent}
						page.OnFocus(func(on bool) {
							if link == page {
								slotFocused = on
							}
						})
						// Anchor traversal on the named page, never its separator.
						if wasFocused && !isRootDisabledSync() && !winHidden.Peek() {
							pendingSlot = &slotFocusReq{
								el:           page,
								current:      true,
								focusVisible: wasFocusVisible,
							}
						}
						slotFocused = ui.Untrack(page.Focused)
					case itemKindMenu:
						breadcrumbMenuSlot(
							c,
							trailInput,
							rowKey,
							readEntry,
							rootDisabled,
							isRootDisabledSync,
							o.Router,
							tokens,
							winHidden,
							&winHideEpoch,
							openMenus,
							closeOthers,
							&alive,
							bindLink,
							onDisabledReady,
						)
					case itemKindNativeLink:
						breadcrumbNativeLink(c, readEntry, rootDisabled, isRootDisabledSync, winHidden, &winHideEpoch, tokens, dirReader, &alive, bindLink, applyPendingSlot, onDisabledReady)
					case itemKindRowLink:
						breadcrumbRowLink(c, readEntry, isRootDisabledSync, winHidden, &winHideEpoch, o.Router, tokens, &alive, bindLink, onDisabledReady)
					default:
						textEl := breadcrumbText(readEntry, false, tokens)
						link = ui.Element{}
						slotFocused = false
						slotTargets[rowKey] = slotTarget{el: textEl, kind: itemKindText}
					}
				})
				kindAfter := ui.NewMemo(kindMemo.Get)
				kindMounted := false
				ui.Watch(kindAfter.Get, func(_, _ int) {
					if !kindMounted {
						kindMounted = true
						return
					}
					notifySlotReady(rowKey)
				})
			})
		})
		ui.Watch(snapMemo.Get, func(_, _ *visibleSnapshot) {
			applyPendingSlot()
			if pendingHandoff != nil {
				tryHandoff(*pendingHandoff)
			}
		})
	})

	return root
}

func walkNearestBreadcrumbIndices(n, pos int, visit func(idx int) bool) bool {
	if n <= 0 {
		return false
	}
	start := min(max(pos, 0), n-1)
	if visit(start) {
		return true
	}
	for d := 1; d < n; d++ {
		if start+d < n && visit(start+d) {
			return true
		}
		if start-d >= 0 && visit(start-d) {
			return true
		}
	}
	return false
}

func sameVisibleEntry(a, b *visibleEntry) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil || len(a.item.Children) > 0 || len(b.item.Children) > 0 {
		return false
	}
	return a.fold == b.fold &&
		a.current == b.current &&
		a.index == b.index &&
		a.item.ID == b.item.ID &&
		a.item.Label == b.item.Label &&
		a.item.URL == b.item.URL &&
		a.item.Icon == b.item.Icon &&
		a.item.Disabled == b.item.Disabled
}

type linkPressCheck struct {
	alive              *bool
	winHidden          ui.Reader[bool]
	winHideEpoch       *uint64
	isRootDisabledSync func() bool
	itemDisabled       ui.Reader[bool]
	readEntry          *ui.Memo[*visibleEntry]
}

func (g linkPressCheck) ready() bool {
	return *g.alive && !g.winHidden.Peek() && !g.isRootDisabledSync() && !g.itemDisabled.Peek()
}

func (g linkPressCheck) readySync() bool {
	ui.Flush()
	return g.ready()
}

func (g linkPressCheck) capture() func() bool {
	if !g.readySync() {
		return readers.False
	}
	startURL := g.readEntry.Peek().item.URL
	startHideEpoch := *g.winHideEpoch
	return func() bool {
		return g.readySync() && *g.winHideEpoch == startHideEpoch && g.readEntry.Peek().item.URL == startURL
	}
}

func breadcrumbIcon(entry *ui.Memo[*visibleEntry], attrs ...s.Attr) {
	ui.DynamicOn(func() *ui.SVG { return entry.Get().item.Icon }, func(svg *ui.SVG) {
		if svg != nil {
			ui.Icon(svg).Style(s.Size(theme.IconSmall), s.NoShrink(true), s.Of(attrs...)).AccessHidden(true)
		}
	})
}

func applyBreadcrumbFace(el ui.Element, open ui.Reader[bool], disabled ui.Reader[bool], tokens ui.Reader[*theme.Tokens]) {
	el.DimDisabled(false).Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		dis := disabled != nil && disabled.Get()
		isOpen := open != nil && open.Get() && !dis

		bg := s.Transparent
		fg := tok.Text.Secondary
		if isOpen {
			bg = tok.Surface.Hover
			fg = tok.Text.Primary
		}
		cursor := s.CursorPointer
		if dis {
			cursor = s.CursorDefault
		}
		return s.Of(
			s.Background(bg),
			s.BorderWidth(0),
			s.BorderColor(s.Transparent),
			s.TextColor(fg),
			s.FontSize(tok.Typography.Body),
			s.FontWeight(400),
			s.Radius(tok.Radius.Control),
			s.Cursor(cursor),
			s.Hover(s.Background(tok.Surface.Hover), s.BorderColor(s.Transparent), s.TextColor(tok.Text.Primary)),
			s.Pressed(s.Background(tok.Surface.Pressed), s.BorderColor(s.Transparent), s.TextColor(tok.Text.Primary)),
			s.FocusVisible(s.Background(tok.Surface.Hover), s.BorderColor(s.Transparent), s.TextColor(tok.Text.Primary)),
			s.Disabled(
				s.Background(s.Transparent),
				s.BorderColor(s.Transparent),
				s.TextColor(tok.Disabled.Text),
				s.Cursor(s.CursorDefault),
			),
		)
	}))
}

func watchBreadcrumbDisabledReady(itemDisabled *ui.Memo[bool], onDisabledReady func(bool)) {
	if onDisabledReady == nil {
		return
	}
	disAfter := ui.NewMemo(itemDisabled.Get)
	mounted := false
	ui.Watch(disAfter.Get, func(dis, _ bool) {
		if !mounted {
			mounted = true
			return
		}
		onDisabledReady(dis)
	})
}

func breadcrumbRowLink(
	c *ui.Context,
	readEntry *ui.Memo[*visibleEntry],
	isRootDisabledSync func() bool,
	winHidden ui.Reader[bool],
	winHideEpoch *uint64,
	router *ui.Router,
	tokens ui.Reader[*theme.Tokens],
	alive *bool,
	bindLink func(ui.Element),
	onDisabledReady func(bool),
) {
	readItemLabel := func() string { return readEntry.Get().item.Label }
	itemDisabled := ui.NewMemo(func() bool { return readEntry.Get().item.Disabled })

	// Native row with RoleLink retains Enter activation and Space scrolling
	// while sharing the exact pill face and wrapped multi-line target geometry.
	el := ui.Row().
		Role(ui.RoleLink).
		Label(readItemLabel).
		Focusable().
		Disabled(itemDisabled.Get).
		Style(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.MinHeight(button.Small.Height()),
			s.PaddingX(theme.SpaceInline),
			s.Gap(theme.SpaceInline),
			s.Align(s.Center),
			s.Overflow(s.Clip),
		)
	watchBreadcrumbDisabledReady(itemDisabled, onDisabledReady)
	applyBreadcrumbFace(el, nil, itemDisabled, tokens)

	check := linkPressCheck{
		alive:              alive,
		winHidden:          winHidden,
		winHideEpoch:       winHideEpoch,
		isRootDisabledSync: isRootDisabledSync,
		itemDisabled:       itemDisabled,
		readEntry:          readEntry,
	}
	blocked := mount.GuardTargetRelease(el, func() func() bool {
		return check.capture()
	})
	el.OnClick(func() {
		if blocked() || !check.readySync() {
			return
		}
		target := readEntry.Peek().item.URL
		if target == "" {
			return
		}
		breadcrumbOpenURL(c, router, target)
	})

	el.Children(func() {
		breadcrumbIcon(readEntry)
		ui.Text(readItemLabel).Style(s.MinWidth(0))
	})
	bindLink(el)
}

func breadcrumbNativeLink(
	c *ui.Context,
	readEntry *ui.Memo[*visibleEntry],
	rootDisabled ui.Reader[bool],
	isRootDisabledSync func() bool,
	winHidden ui.Reader[bool],
	winHideEpoch *uint64,
	tokens ui.Reader[*theme.Tokens],
	dirReader ui.Reader[ui.Direction],
	alive *bool,
	bindLink func(ui.Element),
	onReplaced func(),
	onDisabledReady func(bool),
) {
	readURL := ui.NewMemo(func() string { return readEntry.Get().item.URL })
	readItemLabel := func() string { return readEntry.Get().item.Label }
	itemDisabled := ui.NewMemo(func() bool { return readEntry.Get().item.Disabled })
	check := linkPressCheck{
		alive:              alive,
		winHidden:          winHidden,
		winHideEpoch:       winHideEpoch,
		isRootDisabledSync: isRootDisabledSync,
		itemDisabled:       itemDisabled,
		readEntry:          readEntry,
	}

	ui.DynamicOn(readURL.Get, func(target string) {
		suppressRelease := ui.NewSignal(false).OwnedWrite()
		el := ui.Link(readItemLabel, target).
			Label(readItemLabel).
			Disabled(func() bool { return itemDisabled.Get() || suppressRelease.Get() }).
			DimDisabled(false)
		watchBreadcrumbDisabledReady(itemDisabled, onDisabledReady)

		el.Style(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.MinHeight(button.Small.Height()),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				padStart := theme.SpaceInline
				if readEntry.Get().item.Icon != nil {
					padStart += theme.IconSmall + theme.SpaceInline
				}
				padV := max(float32(0), (button.Small.Height()-tok.Typography.Body*1.4)/2)
				return s.Of(
					s.PaddingTop(padV),
					s.PaddingBottom(padV),
					s.PaddingStart(padStart),
					s.PaddingEnd(theme.SpaceInline),
					s.Background(s.Transparent),
					s.TextColor(tok.Text.Secondary),
					s.FontSize(tok.Typography.Body),
					s.FontWeight(400),
					s.Radius(tok.Radius.Control),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Underline(false), s.Background(tok.Surface.Hover), s.TextColor(tok.Text.Primary)),
					s.Pressed(s.Background(tok.Surface.Pressed), s.TextColor(tok.Text.Primary)),
					s.FocusVisible(s.Background(tok.Surface.Hover), s.TextColor(tok.Text.Primary)),
					s.Disabled(
						s.Underline(false),
						s.Background(s.Transparent),
						s.TextColor(tok.Disabled.Text),
						s.Cursor(s.CursorDefault),
					),
				)
			}),
		)

		var (
			pressValid   func() bool
			pressFocused bool
			suppressSeq  uint64
		)
		readers.WatchBool(func() bool {
			return itemDisabled.Get() || rootDisabled.Get() || winHidden.Get()
		}, func(unavail, _ bool) {
			if unavail {
				pressValid = nil
				pressFocused = false
			}
		})
		el.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					pressValid = nil
					pressFocused = false
					return
				}
				pressValid = check.capture()
				pressFocused = ui.Untrack(el.Focused)
			case ui.PointerRelease:
				if ev.Button == 0 {
					valid := pressValid != nil && pressValid() && (!pressFocused || ui.Untrack(el.Focused))
					pressValid = nil
					pressFocused = false
					if !valid {
						wasFocused := ui.Untrack(el.Focused)
						wasFocusVisible := ui.Untrack(el.FocusVisible)
						suppressSeq++
						seq := suppressSeq
						suppressRelease.Set(true)
						c.Post(func() {
							if *alive && suppressSeq == seq && el.Valid() {
								suppressRelease.Set(false)
								if wasFocused && check.readySync() && !c.FocusInOverlay() && !ui.Untrack(c.Root().FocusWithin) {
									el.Focus(ui.FocusOptions{PreventScroll: true, FocusVisible: wasFocusVisible})
								}
							}
						})
					}
				}
			case ui.PointerCancel:
				pressValid = nil
				pressFocused = false
			}
		})

		readers.WatchBool(func() bool { return readEntry.Get().item.Icon != nil }, func(hasIcon, prev bool) {
			if !hasIcon {
				if prev && el.Valid() {
					el.DrawOver(nil)
					el.Repaint()
				}
				return
			}
			ui.OnCleanup(func() {
				if el.Valid() {
					el.DrawOver(nil)
				}
			})

			type nativeLinkIconKey struct {
				stamp uint64
				dir   ui.Direction
				icon  *ui.SVG
				focus bool
				dis   bool
			}
			paintutil.RepaintOn(func() any {
				return nativeLinkIconKey{
					stamp: paintutil.TokenStamp(tokens.Get()),
					dir:   dirReader.Get(),
					icon:  readEntry.Get().item.Icon,
					focus: el.FocusVisible(),
					dis:   itemDisabled.Get(),
				}
			}, el)

			el.DrawOver(func(p *ui.Painter, r ui.Rect) {
				svg := readEntry.Peek().item.Icon
				if svg == nil || r.W <= 0 || r.H <= 0 {
					return
				}
				tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
				ink := tok.Text.Secondary
				if p.Disabled() {
					ink = tok.Disabled.Text
				} else if p.Hovered() || p.Pressed() || ui.Untrack(el.FocusVisible) {
					ink = tok.Text.Primary
				}
				x := r.X + theme.SpaceInline
				if dirReader.Peek() == ui.RightToLeft {
					x = r.X + r.W - theme.SpaceInline - theme.IconSmall
				}
				y := r.Y + (r.H-theme.IconSmall)/2
				p.Icon(svg, ui.Rect{X: x, Y: y, W: theme.IconSmall, H: theme.IconSmall}, ink)
			})
			if !prev && el.Valid() {
				el.Repaint()
			}
		})

		bindLink(el)
	})
	if onReplaced != nil {
		urlAfter := ui.NewMemo(readURL.Get)
		mounted := false
		ui.Watch(urlAfter.Get, func(_, _ string) {
			if !mounted {
				mounted = true
				return
			}
			onReplaced()
		})
	}
}

func breadcrumbText(readEntry *ui.Memo[*visibleEntry], current bool, tokens ui.Reader[*theme.Tokens]) ui.Element {
	readItemLabel := func() string { return readEntry.Get().item.Label }

	row := ui.Row().Style(
		s.MinWidth(0),
		s.MinHeight(button.Small.Height()),
		s.PaddingX(theme.SpaceInline),
		s.Gap(theme.SpaceInline),
		s.Align(s.Center),
		s.Overflow(s.Clip),
	).Role(ui.RoleGroup).Label(readItemLabel)
	if current {
		row.Current(ui.CurrentPage)
	}
	row.Children(func() {
		if current {
			breadcrumbIcon(readEntry, paintutil.PrimaryText(tokens))
			ui.Text(readItemLabel).Style(
				s.MinWidth(0),
				s.FontWeight(500),
				paintutil.PrimaryBody(tokens),
			)
		} else {
			breadcrumbIcon(readEntry, paintutil.SecondaryText(tokens))
			ui.Text(readItemLabel).Style(
				s.MinWidth(0),
				s.FontWeight(400),
				paintutil.SecondaryBody(tokens),
			)
		}
	})
	return row
}

func breadcrumbSeparator(sep string, tokens ui.Reader[*theme.Tokens], dirReader ui.Reader[ui.Direction]) {
	// Put spacing inside the separator slot so it yields width before pushing
	// controls out of a narrow breadcrumb row while keeping focus rings clear
	// of adjacent separators at normal widths.
	ui.Row().Style(
		s.MinWidth(0),
		s.Shrink(1),
		s.Overflow(s.Clip),
	).AccessHidden(true).Children(func() {
		if sep != "" {
			ui.Text(sep).Style(
				s.NoShrink(true),
				s.MarginStart(theme.SpaceMicro),
				s.MarginEnd(theme.SpaceTight),
				paintutil.MutedText(tokens),
			)
			return
		}
		ui.DynamicOn(dirReader.Get, func(dir ui.Direction) {
			icon := icons.ChevronRight()
			if dir == ui.RightToLeft {
				icon = icons.ChevronLeft()
			}
			ui.Icon(icon).Style(
				s.Width(theme.IconSmall),
				s.Height(theme.IconSmall),
				s.NoShrink(true),
				s.MarginStart(theme.SpaceMicro),
				s.MarginEnd(theme.SpaceTight),
				paintutil.MutedText(tokens),
			)
		})
	})
}

func isPathURL(target string) bool {
	u, err := url.Parse(target)
	return err == nil && u.Scheme == "" && u.Host == "" && u.Opaque == ""
}

func breadcrumbOpenURL(c *ui.Context, router *ui.Router, target string) {
	if router != nil && isPathURL(target) {
		router.Push(target)
	} else {
		c.OpenURL(target)
	}
}
