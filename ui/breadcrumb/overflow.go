package breadcrumb

import (
	"strconv"
	"strings"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	menupkg "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func breadcrumbMenuSlot(
	c *ui.Context,
	trailInput *overlay.InputHub,
	rowKey string,
	readEntry *ui.Memo[*visibleEntry],
	rootDisabled ui.Reader[bool],
	isRootDisabledSync func() bool,
	router *ui.Router,
	tokens ui.Reader[*theme.Tokens],
	winHidden ui.Reader[bool],
	winHideEpoch *uint64,
	openMenus map[string]*ui.Signal[bool],
	closeOthers func(keep string),
	alive *bool,
	bindLink func(ui.Element),
	onDisabledReady func(bool),
) {
	openSig := ui.NewSignal(false).OwnedWrite()
	openMenus[rowKey] = openSig
	ui.OnCleanup(func() {
		if openMenus[rowKey] == openSig {
			delete(openMenus, rowKey)
		}
		if openSig.Peek() {
			openSig.Set(false)
		}
	})

	fold := readEntry.Peek().fold

	itemDisabled := ui.NewMemo(func() bool {
		return readEntry.Get().item.Disabled
	})
	slotDisabled := ui.NewMemo(func() bool {
		return rootDisabled.Get() || itemDisabled.Get()
	})

	var branchCache openBranchCache
	menuDataVer := readers.VersionMemo(func() bool {
		if !openSig.Get() {
			return false
		}
		ve := readEntry.Get()
		dis := rootDisabled.Get() || ve.item.Disabled
		return branchCache.sync(ve.item.Children, dis)
	})

	readers.WatchBool(slotDisabled.Get, func(dis, _ bool) {
		if dis && openSig.Peek() && (itemDisabled.Peek() || isRootDisabledSync()) {
			openSig.Set(false)
		}
	})
	readers.WatchBool(openSig.Get, func(open, _ bool) {
		if !open {
			branchCache = openBranchCache{}
			// Detach readEntry/rootDisabled subscriptions immediately while closed.
			readers.Untrack(func() { _ = menuDataVer.Get() })
			return
		}
		if winHidden.Peek() || itemDisabled.Peek() || isRootDisabledSync() {
			openSig.Set(false)
			return
		}
		closeOthers(rowKey)
	})

	readItemLabel := func() string { return readEntry.Get().item.Label }

	var parts *ui.MenuParts
	if fold {
		parts = button.MenuButton(openSig, readItemLabel, button.Options{
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Small,
				IconOnly: true,
			},
			Icon: icons.Ellipsis,
		})
		parts.Trigger.Disabled(itemDisabled.Get).Style(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.NoShrink(true),
			s.Overflow(s.Clip),
		)
	} else {
		// Keep insets inside clipped content so a narrow host never overflows.
		parts = button.MenuButton(openSig, readItemLabel, button.Options{
			Style: button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			},
			Content: func() {
				breadcrumbIcon(readEntry, s.MarginStart(theme.SpaceInline))
				ui.Text(readItemLabel).Style(
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.Shrink(1),
					s.Dynamic(func() s.Attr {
						if readEntry.Get().item.Icon != nil {
							return s.MarginStart(0)
						}
						return s.MarginStart(theme.SpaceInline)
					}),
				)
				ui.Icon(icons.ChevronDown()).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.NoShrink(true),
					s.MarginEnd(theme.SpaceInline),
				).AccessHidden(true)
			},
		})
		parts.Trigger.Disabled(itemDisabled.Get).Style(
			s.Padding(0),
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.Shrink(1),
			s.Overflow(s.Clip),
		)
		parts.Trigger.Tooltip(readItemLabel)
	}

	applyBreadcrumbFace(parts.Trigger, openSig, slotDisabled, tokens)
	if bindLink != nil {
		bindLink(parts.Trigger)
	}
	watchBreadcrumbDisabledReady(itemDisabled, onDisabledReady)

	// Dynamic destination projection: project only the visible level, track
	// active slice ancestors to reject back-edges without breaking shared DAG
	// subtrees, and encode each entry's stable path for iterative resolution
	// with O(1) call-stack depth on dispatch.
	rootGroups := func() []menupkg.MenuGroup {
		_ = menuDataVer.Get()
		ve := readEntry.Peek()
		if len(ve.item.Children) == 0 {
			return nil
		}
		dis := rootDisabled.Peek() || ve.item.Disabled
		rootAnc := pushItemAncestor(nil, ve.item.Children)
		entries, _ := projectLevelEntries(ve.item.Children, dis, nil, rootAnc)
		return []menupkg.MenuGroup{{ID: "destinations", Items: entries}}
	}

	var rootSubmenu overlay.SubmenuSource[menupkg.MenuGroup]
	rootSubmenu = func(_, row int) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
		ve := readEntry.Peek()
		if row < 0 || row >= len(ve.item.Children) {
			return nil, nil
		}
		baseDis := rootDisabled.Peek() || ve.item.Disabled
		parent := ve.item.Children[row]
		rootAnc := pushItemAncestor(nil, ve.item.Children)
		if len(parent.Children) == 0 || hasItemAncestor(rootAnc, parent.Children) {
			return nil, nil
		}
		occ := occurrenceBefore(ve.item.Children, row, parent.ID)
		prefix := []destStep{{id: parent.ID, occ: occ}}
		if openSig.Peek() {
			branchCache.trackSubmenu(prefix, parent.Children)
		}
		return projectBranch(parent.Children, baseDis || parent.Disabled, prefix, rootAnc, openSig, &branchCache)
	}

	resolve := func(encodedPath string) (string, []destStep) {
		ve := readEntry.Peek()
		if ve.item.Disabled {
			return "", nil
		}
		steps, ok := decodeDestPath(encodedPath)
		if !ok {
			return "", nil
		}
		target, ok := resolveBreadcrumbDestinationSteps(ve.item.Children, steps)
		if !ok {
			return "", nil
		}
		return target, steps
	}
	// Submenus live in separate overlays, outside the root panel's input observer.
	readTarget := func(encodedPath string) any {
		_ = menuDataVer.Get()
		target, _ := resolve(encodedPath)
		return target
	}

	var pending *menuPressState
	overlay.WithSubmenuSourceAndTarget(parts.Trigger, rootSubmenu, readTarget, func() {
		menupkg.BuildPopupNavigation(parts, rootGroups, menupkg.Options{
			Label: readItemLabel,
			Width: 240,
			OnAction: func(encodedPath string) {
				// A clipped row can receive a native click even when the
				// release missed the panel. Consume the press on dispatch.
				press := pending
				pending = nil
				ui.Flush()
				if !*alive || winHidden.Peek() || isRootDisabledSync() {
					return
				}
				target, steps := resolve(encodedPath)
				if target == "" {
					return
				}
				if press != nil && !press.keyboard && len(steps) == 1 {
					if press.canceled || press.hideEpoch != *winHideEpoch {
						return
					}
					if snapURL, snapOK := resolvePressSnapshotStep(press.items, steps[0]); !snapOK || snapURL != target {
						return
					}
				}
				breadcrumbOpenURL(c, router, target)
			},
		}, true, func(panel ui.Element, _ bool) {
			panelAlive := true
			focusPending := false
			pending = nil
			if !branchCache.has {
				ve := readEntry.Peek()
				branchCache.sync(ve.item.Children, rootDisabled.Peek() || ve.item.Disabled)
			}

			// Release and popup teardown may both precede the synchronous
			// action. A posted cleanup must never clear a newer press.
			clearAfterDispatch := func() {
				if press := pending; press != nil {
					c.Post(func() {
						if pending == press {
							pending = nil
						}
					})
				}
			}
			release := func(ev ui.InputEvent) {
				if pending != nil && ev.Kind == ui.InputPointerUp && (ev.Button == 0 || ev.Canceled) {
					pending.keyboard = false
					pending.canceled = pending.canceled || ev.Canceled
					clearAfterDispatch()
				}
			}
			trailInput.Observe(release)
			mount.ObserveInput(panel, func(ev ui.InputEvent) {
				switch ev.Kind {
				case ui.InputPointerDown:
					if ev.Button != 0 {
						if pending != nil {
							pending.canceled = true
						}
						return
					}
					items := readEntry.Peek().item.Children
					// Digests are immutable. If live data is ahead of the
					// cache, leave its change detection intact.
					snap := branchCache.root
					if !branchCache.has || !sameLevelDigest(snap, items) {
						snap = buildLevelDigest(items)
					}
					pending = &menuPressState{hideEpoch: *winHideEpoch, items: snap}
				case ui.InputPointerUp:
					release(ev)
				case ui.InputKeyDown, ui.InputKeyUp:
					// Enter activates on press, Space on release. A key
					// that did not activate must leave the pointer guard intact.
					press := pending
					if press != nil && (ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEnter && ev.Mods == 0 ||
						ev.Kind == ui.InputKeyUp && ev.Key == ui.KeySpace) {
						press.keyboard = true
						c.Post(func() { press.keyboard = false })
					}
				}
			})

			scheduleFocusRecovery := func() {
				if focusPending || !panelAlive || !openSig.Peek() {
					return
				}
				focusPending = true
				c.Post(func() {
					focusPending = false
					if !*alive || !panelAlive || !openSig.Peek() || !panel.Valid() || winHidden.Peek() || isRootDisabledSync() || itemDisabled.Peek() {
						return
					}
					if !c.FocusInOverlay() && !ui.Untrack(c.Root().FocusWithin) {
						panel.Focus(ui.FocusOptions{PreventScroll: true})
					}
				})
			}

			readers.WatchBool(panel.FocusWithin, func(within, prev bool) {
				if prev && !within {
					scheduleFocusRecovery()
				}
			})
			ui.Watch(menuDataVer.Get, func(_, _ uint64) {
				scheduleFocusRecovery()
			})

			ui.OnCleanup(func() {
				panelAlive = false
				branchCache = openBranchCache{}
				clearAfterDispatch()
			})
		})
	})
}

// A nonempty placeholder group marks an expandable row; its live entries are
// projected lazily by the SubmenuSource only while that submenu is open.
var destinationSubmenu = []menupkg.MenuGroup{{ID: "destinations"}}

type itemDigest struct {
	id        string
	label     string
	url       string
	icon      *ui.SVG
	disabled  bool
	childLen  int
	childWeak weak.Pointer[Item]
}

func buildLevelDigest(items []Item) []itemDigest {
	if len(items) == 0 {
		return nil
	}
	out := make([]itemDigest, len(items))
	for i, it := range items {
		d := itemDigest{
			id:       it.ID,
			label:    it.Label,
			url:      it.URL,
			icon:     it.Icon,
			disabled: it.Disabled,
			childLen: len(it.Children),
		}
		if len(it.Children) > 0 {
			d.childWeak = weak.Make(&it.Children[0])
		}
		out[i] = d
	}
	return out
}

func sameLevelDigest(prev []itemDigest, items []Item) bool {
	if len(prev) != len(items) {
		return false
	}
	for i, it := range items {
		d := prev[i]
		if d.id != it.ID ||
			d.label != it.Label ||
			d.url != it.URL ||
			d.icon != it.Icon ||
			d.disabled != it.Disabled ||
			d.childLen != len(it.Children) {
			return false
		}
		if len(it.Children) > 0 && d.childWeak.Value() != &it.Children[0] {
			return false
		}
	}
	return true
}

type openBranchCache struct {
	has      bool
	disabled bool
	root     []itemDigest
	path     []destStep
	sub      [][]itemDigest
}

func (bc *openBranchCache) truncate(keep int) {
	if keep < len(bc.path) {
		clear(bc.path[keep:])
		bc.path = bc.path[:keep]
	}
	if keep < len(bc.sub) {
		clear(bc.sub[keep:])
		bc.sub = bc.sub[:keep]
	}
}

func (bc *openBranchCache) sync(root []Item, disabled bool) bool {
	dirty := !bc.has || bc.disabled != disabled
	if !bc.has || !sameLevelDigest(bc.root, root) {
		bc.root = buildLevelDigest(root)
		dirty = true
	}
	bc.has = true
	bc.disabled = disabled

	cur := root
	anc := pushItemAncestor(nil, cur)
	keep := 0
	for d, st := range bc.path {
		idx := findOccurrence(cur, st)
		if idx < 0 {
			break
		}
		it := cur[idx]
		if it.Disabled || len(it.Children) == 0 || hasItemAncestor(anc, it.Children) {
			break
		}
		cur = it.Children
		anc = pushItemAncestor(anc, cur)
		if !sameLevelDigest(bc.sub[d], cur) {
			bc.sub[d] = buildLevelDigest(cur)
			dirty = true
		}
		keep = d + 1
	}
	if keep < len(bc.path) {
		bc.truncate(keep)
		dirty = true
	}
	return dirty
}

func (bc *openBranchCache) trackSubmenu(prefix []destStep, items []Item) {
	depth := len(prefix) - 1
	if depth < 0 || depth > len(bc.path) {
		return
	}
	if depth < len(bc.path) && sameDestSteps(bc.path[:depth+1], prefix) {
		if !sameLevelDigest(bc.sub[depth], items) {
			bc.sub[depth] = buildLevelDigest(items)
		}
		return
	}
	bc.truncate(depth)
	bc.path = append(bc.path, prefix[depth])
	bc.sub = append(bc.sub, buildLevelDigest(items))
}

func sameDestSteps(a, b []destStep) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

type menuPressState struct {
	keyboard  bool
	canceled  bool
	hideEpoch uint64
	items     []itemDigest
}

func resolvePressSnapshotStep(items []itemDigest, st destStep) (string, bool) {
	seen := 0
	for i := range items {
		if items[i].id == st.id {
			if seen == st.occ {
				if items[i].disabled || items[i].childLen > 0 {
					return "", false
				}
				return items[i].url, true
			}
			seen++
		}
	}
	return "", false
}

type itemAncestor struct {
	ptr    *Item
	length int
	prev   *itemAncestor
}

func pushItemAncestor(prev *itemAncestor, items []Item) *itemAncestor {
	if len(items) == 0 {
		return prev
	}
	return &itemAncestor{ptr: &items[0], length: len(items), prev: prev}
}

func hasItemAncestor(anc *itemAncestor, items []Item) bool {
	if len(items) == 0 {
		return false
	}
	target := &items[0]
	n := len(items)
	for a := anc; a != nil; a = a.prev {
		if a.ptr == target && a.length == n {
			return true
		}
	}
	return false
}

type destStep struct {
	id  string
	occ int
}

func findOccurrence(items []Item, st destStep) int {
	seen := 0
	for i := range items {
		if items[i].ID == st.id {
			if seen == st.occ {
				return i
			}
			seen++
		}
	}
	return -1
}

func occurrenceBefore(items []Item, idx int, id string) int {
	occ := 0
	for i := 0; i < idx && i < len(items); i++ {
		if items[i].ID == id {
			occ++
		}
	}
	return occ
}

func writeDestStep(b *strings.Builder, st destStep) {
	var buf [20]byte
	b.Write(strconv.AppendInt(buf[:0], int64(st.occ), 10))
	b.WriteByte(':')
	b.Write(strconv.AppendInt(buf[:0], int64(len(st.id)), 10))
	b.WriteByte(':')
	b.WriteString(st.id)
	b.WriteByte(';')
}

func encodeDestPath(prefix []destStep, step destStep) string {
	var b strings.Builder
	for _, st := range prefix {
		writeDestStep(&b, st)
	}
	writeDestStep(&b, step)
	return b.String()
}

func decodeDestPath(encoded string) ([]destStep, bool) {
	if encoded == "" {
		return nil, false
	}
	var steps []destStep
	pos := 0
	for pos < len(encoded) {
		c1 := strings.IndexByte(encoded[pos:], ':')
		if c1 <= 0 {
			return nil, false
		}
		occ, err := strconv.Atoi(encoded[pos : pos+c1])
		if err != nil || occ < 0 {
			return nil, false
		}
		pos += c1 + 1

		c2 := strings.IndexByte(encoded[pos:], ':')
		if c2 <= 0 {
			return nil, false
		}
		n, err := strconv.Atoi(encoded[pos : pos+c2])
		if err != nil || n < 0 {
			return nil, false
		}
		pos += c2 + 1

		if pos+n >= len(encoded) || encoded[pos+n] != ';' {
			return nil, false
		}
		id := encoded[pos : pos+n]
		pos += n + 1
		steps = append(steps, destStep{id: id, occ: occ})
	}
	return steps, len(steps) > 0
}

func projectLevelEntries(items []Item, disabled bool, prefix []destStep, curAnc *itemAncestor) ([]menupkg.Entry, bool) {
	entries := make([]menupkg.Entry, len(items))
	counts := make(map[string]int, len(items))
	nested := false
	for i, item := range items {
		occ := counts[item.ID]
		counts[item.ID] = occ + 1
		hasChildren := len(item.Children) > 0
		isCycle := hasChildren && hasItemAncestor(curAnc, item.Children)
		entries[i] = menupkg.Entry{
			ID:       encodeDestPath(prefix, destStep{id: item.ID, occ: occ}),
			Label:    item.Label,
			Icon:     item.Icon,
			Disabled: disabled || item.Disabled || isCycle || (item.URL == "" && !hasChildren),
		}
		if hasChildren && !isCycle {
			entries[i].Children = destinationSubmenu
			nested = true
		}
	}
	return entries, nested
}

func projectBranch(
	items []Item,
	disabled bool,
	prefix []destStep,
	prevAnc *itemAncestor,
	openSig ui.Reader[bool],
	branchCache *openBranchCache,
) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
	curAnc := pushItemAncestor(prevAnc, items)
	entries, nested := projectLevelEntries(items, disabled, prefix, curAnc)
	groups := []menupkg.MenuGroup{{ID: "destinations", Items: entries}}
	if !nested {
		return groups, nil
	}
	return groups, func(_, row int) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
		if row < 0 || row >= len(items) {
			return nil, nil
		}
		parent := items[row]
		if len(parent.Children) == 0 || hasItemAncestor(curAnc, parent.Children) {
			return nil, nil
		}
		occ := occurrenceBefore(items, row, parent.ID)
		nextPrefix := make([]destStep, len(prefix)+1)
		copy(nextPrefix, prefix)
		nextPrefix[len(prefix)] = destStep{id: parent.ID, occ: occ}
		if openSig.Peek() {
			branchCache.trackSubmenu(nextPrefix, parent.Children)
		}
		return projectBranch(parent.Children, disabled || parent.Disabled, nextPrefix, curAnc, openSig, branchCache)
	}
}

// resolveBreadcrumbDestinationSteps walks the live destination tree iteratively
// along decoded steps, rejecting cycles, disabled ancestors, and non-leaf items
// in O(scanned siblings + depth^2) time with O(1) call-stack depth.
func resolveBreadcrumbDestinationSteps(items []Item, steps []destStep) (string, bool) {
	if len(steps) == 0 {
		return "", false
	}
	cur := items
	anc := pushItemAncestor(nil, cur)
	for i, st := range steps {
		foundIdx := findOccurrence(cur, st)
		if foundIdx < 0 {
			return "", false
		}
		item := cur[foundIdx]
		if item.Disabled {
			return "", false
		}
		if i == len(steps)-1 {
			if len(item.Children) > 0 {
				return "", false
			}
			return item.URL, true
		}
		if len(item.Children) == 0 || hasItemAncestor(anc, item.Children) {
			return "", false
		}
		cur = item.Children
		anc = pushItemAncestor(anc, cur)
	}
	return "", false
}
