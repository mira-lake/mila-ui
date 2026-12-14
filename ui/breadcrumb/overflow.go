package breadcrumb

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

	// Dynamic destination projection: project only the visible level, track
	// active slice ancestors to reject back-edges without breaking shared DAG
	// subtrees, and encode each entry's stable path for iterative resolution
	// with O(1) call-stack depth on dispatch.
	rootGroups := func() []menupkg.MenuGroup {
		ve := readEntry.Get()
		if len(ve.item.Children) == 0 {
			return nil
		}
		dis := rootDisabled.Get() || ve.item.Disabled
		rootAnc := pushItemAncestor(nil, ve.item.Children)
		entries := projectLevelEntries(ve.item.Children, dis, nil, rootAnc)
		return []menupkg.MenuGroup{{ID: "destinations", Items: entries}}
	}

	var (
		openBranchID   string
		secondarySteal bool
		blockAction    bool
	)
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
		openBranchID = parent.ID
		prefix := []destStep{{id: parent.ID, occ: occ}}
		return projectBranch(parent.Children, baseDis || parent.Disabled, prefix, rootAnc)
	}

	overlay.WithSubmenuSource(parts.Trigger, rootSubmenu, func() {
		menupkg.BuildPopupNavigation(parts, rootGroups, menupkg.Options{
			Label: readItemLabel,
			Width: 240,
			OnAction: func(encodedPath string) {
				if blockAction {
					blockAction = false
					return
				}
				ui.Flush()
				if !*alive || isRootDisabledSync() {
					return
				}
				ve := readEntry.Peek()
				if ve.item.Disabled {
					return
				}
				if target, ok := resolveBreadcrumbDestination(ve.item.Children, encodedPath); ok && target != "" {
					breadcrumbOpenURL(c, router, target)
				}
			},
		}, true, func(panel ui.Element, _ bool) {
			panel.ObserveInput(func(ev ui.InputEvent) {
				if !*alive {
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
							if *alive {
								blockAction = false
							}
						})
					}
				case ui.InputKeyDown:
					secondarySteal = false
					blockAction = false
				}
			})

			// When a host update removes the currently open expandable branch
			// while this root panel stays open, restore keyboard focus to the
			// surviving root panel so keyboard navigation continues cleanly.
			hasBranch := func(items []Item, id string) bool {
				for _, it := range items {
					if it.ID == id && len(it.Children) > 0 && !it.Disabled {
						return true
					}
				}
				return false
			}
			ui.OnCleanup(func() {
				openBranchID = ""
				secondarySteal = false
				blockAction = false
			})
			ui.Effect(func() {
				next := readEntry.Get()
				if openBranchID != "" && !hasBranch(next.item.Children, openBranchID) {
					openBranchID = ""
					if openSig.Peek() && panel.Valid() && !ui.Untrack(panel.FocusWithin) {
						panel.Focus(ui.FocusOptions{PreventScroll: true})
					}
				}
			})
		})
	})
}

// A nonempty placeholder group marks an expandable row; its live entries are
// projected lazily by the SubmenuSource only while that submenu is open.
var destinationSubmenu = []menupkg.MenuGroup{{ID: "destinations"}}

type itemAncestor struct {
	ptr  *Item
	prev *itemAncestor
}

func pushItemAncestor(prev *itemAncestor, items []Item) *itemAncestor {
	if len(items) == 0 {
		return prev
	}
	return &itemAncestor{ptr: &items[0], prev: prev}
}

func hasItemAncestor(anc *itemAncestor, items []Item) bool {
	if len(items) == 0 {
		return false
	}
	target := &items[0]
	for a := anc; a != nil; a = a.prev {
		if a.ptr == target {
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

func encodeDestPath(prefix []destStep, step destStep) string {
	var b strings.Builder
	for _, st := range prefix {
		b.WriteString(strconv.Itoa(st.occ))
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(len(st.id)))
		b.WriteByte(':')
		b.WriteString(st.id)
		b.WriteByte(';')
	}
	b.WriteString(strconv.Itoa(step.occ))
	b.WriteByte(':')
	b.WriteString(strconv.Itoa(len(step.id)))
	b.WriteByte(':')
	b.WriteString(step.id)
	b.WriteByte(';')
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

func projectLevelEntries(items []Item, disabled bool, prefix []destStep, curAnc *itemAncestor) []menupkg.Entry {
	entries := make([]menupkg.Entry, len(items))
	counts := make(map[string]int, len(items))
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
		}
	}
	return entries
}

func projectBranch(items []Item, disabled bool, prefix []destStep, prevAnc *itemAncestor) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
	curAnc := pushItemAncestor(prevAnc, items)
	entries := projectLevelEntries(items, disabled, prefix, curAnc)
	nested := false
	for _, item := range items {
		if len(item.Children) > 0 && !hasItemAncestor(curAnc, item.Children) {
			nested = true
			break
		}
	}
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
		return projectBranch(parent.Children, disabled || parent.Disabled, nextPrefix, curAnc)
	}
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
