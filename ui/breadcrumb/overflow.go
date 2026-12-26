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

	readers.WatchBool(slotDisabled.Get, func(dis, _ bool) {
		if dis && openSig.Peek() && (itemDisabled.Peek() || isRootDisabledSync()) {
			openSig.Set(false)
		}
	})
	readers.WatchBool(openSig.Get, func(open, _ bool) {
		if !open {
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

	var branchCache openBranchCache
	menuDataVer := readers.VersionMemo(func() bool {
		ve := readEntry.Get()
		dis := rootDisabled.Get() || ve.item.Disabled
		return branchCache.changed(ve.item.Children, dis)
	})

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
		if !branchCache.has {
			branchCache.rebuild(ve.item.Children, dis)
		}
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
		branchCache.trackSubmenu(prefix, parent.Children)
		return projectBranch(parent.Children, baseDis || parent.Disabled, prefix, rootAnc, &branchCache)
	}

	var (
		pressState menuPressState
		pressSeq   uint64
	)

	overlay.WithSubmenuSource(parts.Trigger, rootSubmenu, func() {
		menupkg.BuildPopupNavigation(parts, rootGroups, menupkg.Options{
			Label: readItemLabel,
			Width: 240,
			OnAction: func(encodedPath string) {
				press := pressState
				pressState = menuPressState{}
				ui.Flush()
				if !*alive || winHidden.Peek() || isRootDisabledSync() {
					return
				}
				ve := readEntry.Peek()
				if ve.item.Disabled {
					return
				}
				target, ok := resolveBreadcrumbDestination(ve.item.Children, encodedPath)
				if !ok || target == "" {
					return
				}
				if press.active {
					if press.canceled || press.hideEpoch != *winHideEpoch {
						return
					}
					if snapURL, snapOK := resolvePressSnapshot(press.items, encodedPath); !snapOK || snapURL != target {
						return
					}
				}
				breadcrumbOpenURL(c, router, target)
			},
		}, true, func(panel ui.Element, _ bool) {
			panelAlive := true
			focusPending := false
			pressSeq++
			pressState = menuPressState{}

			mount.ObserveInput(panel, func(ev ui.InputEvent) {
				switch ev.Kind {
				case ui.InputPointerDown:
					if ev.Button == 0 {
						ve := readEntry.Peek()
						pressSeq++
						pressState = menuPressState{
							active:    true,
							hideEpoch: *winHideEpoch,
							items:     snapshotPressItems(ve.item.Children),
						}
					} else if pressState.active {
						pressState.canceled = true
					}
				case ui.InputPointerUp:
					if ev.Canceled && pressState.active {
						pressState.canceled = true
					}
					if ev.Button == 0 && pressState.active {
						pressSeq++
						seq := pressSeq
						c.Post(func() {
							if *alive && pressSeq == seq {
								pressState = menuPressState{}
							}
						})
					}
				case ui.InputKeyDown:
					if pressState.active {
						pressSeq++
						pressState = menuPressState{}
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
				pressSeq++
				seq := pressSeq
				c.Post(func() {
					if *alive && pressSeq == seq {
						pressState = menuPressState{}
					}
				})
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
	prefixes [][]destStep
	sub      [][]itemDigest
}

func (bc *openBranchCache) rebuild(root []Item, disabled bool) {
	bc.has = true
	bc.disabled = disabled
	bc.root = buildLevelDigest(root)
	keep := 0
	for d, prefix := range bc.prefixes {
		subItems, ok := resolveStepSlice(root, prefix)
		if !ok {
			break
		}
		bc.sub[d] = buildLevelDigest(subItems)
		keep = d + 1
	}
	if keep < len(bc.prefixes) {
		bc.prefixes = bc.prefixes[:keep]
		bc.sub = bc.sub[:keep]
	}
}

func (bc *openBranchCache) changed(root []Item, disabled bool) bool {
	if !bc.has || bc.disabled != disabled || !sameLevelDigest(bc.root, root) {
		bc.rebuild(root, disabled)
		return true
	}
	for d, prefix := range bc.prefixes {
		subItems, ok := resolveStepSlice(root, prefix)
		if !ok || !sameLevelDigest(bc.sub[d], subItems) {
			bc.rebuild(root, disabled)
			return true
		}
	}
	return false
}

func (bc *openBranchCache) trackSubmenu(prefix []destStep, items []Item) {
	depth := len(prefix) - 1
	if depth < 0 || depth > len(bc.prefixes) {
		return
	}
	if depth < len(bc.prefixes) && sameDestSteps(bc.prefixes[depth], prefix) {
		bc.sub[depth] = buildLevelDigest(items)
		return
	}
	cp := make([]destStep, len(prefix))
	copy(cp, prefix)
	bc.prefixes = append(bc.prefixes[:depth], cp)
	bc.sub = append(bc.sub[:depth], buildLevelDigest(items))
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

type menuPressItem struct {
	id          string
	url         string
	disabled    bool
	hasChildren bool
}

type menuPressState struct {
	active    bool
	canceled  bool
	hideEpoch uint64
	items     []menuPressItem
}

func snapshotPressItems(items []Item) []menuPressItem {
	if len(items) == 0 {
		return nil
	}
	out := make([]menuPressItem, len(items))
	for i, it := range items {
		out[i] = menuPressItem{
			id:          it.ID,
			url:         it.URL,
			disabled:    it.Disabled,
			hasChildren: len(it.Children) > 0,
		}
	}
	return out
}

func resolvePressSnapshot(items []menuPressItem, encodedPath string) (string, bool) {
	steps, ok := decodeDestPath(encodedPath)
	if !ok || len(steps) != 1 {
		return "", false
	}
	st := steps[0]
	seen := 0
	for i := range items {
		if items[i].id == st.id {
			if seen == st.occ {
				if items[i].disabled || items[i].hasChildren {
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
		branchCache.trackSubmenu(nextPrefix, parent.Children)
		return projectBranch(parent.Children, disabled || parent.Disabled, nextPrefix, curAnc, branchCache)
	}
}

func resolveStepSlice(items []Item, steps []destStep) ([]Item, bool) {
	cur := items
	anc := pushItemAncestor(nil, cur)
	for _, st := range steps {
		seen := 0
		foundIdx := -1
		for idx := range cur {
			if cur[idx].ID == st.id {
				if seen == st.occ {
					foundIdx = idx
					break
				}
				seen++
			}
		}
		if foundIdx < 0 {
			return nil, false
		}
		item := cur[foundIdx]
		if item.Disabled || len(item.Children) == 0 || hasItemAncestor(anc, item.Children) {
			return nil, false
		}
		cur = item.Children
		anc = pushItemAncestor(anc, cur)
	}
	return cur, true
}

// resolveBreadcrumbDestination walks the live destination tree iteratively
// along an encoded step path, rejecting cycles, disabled ancestors, and
// non-leaf items in O(path bytes + scanned siblings + depth^2) time with O(1)
// call-stack depth (O(depth) heap space for decoded steps and ancestor links).
func resolveBreadcrumbDestination(items []Item, encodedPath string) (string, bool) {
	steps, ok := decodeDestPath(encodedPath)
	if !ok {
		return "", false
	}
	cur := items
	anc := pushItemAncestor(nil, cur)
	for i, st := range steps {
		seen := 0
		foundIdx := -1
		for idx := range cur {
			if cur[idx].ID == st.id {
				if seen == st.occ {
					foundIdx = idx
					break
				}
				seen++
			}
		}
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
