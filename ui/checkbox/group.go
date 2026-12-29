package checkbox

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Item is a finite choice or a group. IDs must be nonempty and unique
// among siblings. A branch uses Children and ignores Checked; a leaf edits its
// caller-owned Checked signal. A nil or read-only leaf value is unavailable for
// batch edits, and nil leaves are shown unchecked. Disabled branches make all
// descendants unavailable without changing values.
type Item struct {
	// ID uniquely identifies this item among siblings within the group.
	ID string
	// Label supplies the caller-localized choice or branch label.
	Label prop.Text
	// Description provides optional supporting copy associated with the item.
	Description prop.Text
	// Checked binds a leaf item's caller-owned boolean state (ignored on branches with Children).
	Checked ui.Reader[bool]
	// Disabled makes this item (and any descendants) unavailable without mutating Checked values.
	Disabled prop.Bool
	// Children defines nested sub-items, turning this Item into a derived select-all branch.
	Children []Item
}

// CheckboxGroupOptions supplies an all-selector and its finite choice hierarchy.
// Only enabled, writable leaves participate in aggregate state and batch changes;
// disabled choices remain visible with their real values. OnChange runs once
// after a leaf or a batch changes values. It never runs just from rendering.
// Disable the group by chaining Disabled on the returned element or an ancestor,
// and configure reduced motion via theme.WithReducedMotion or motion.Adopt.
type CheckboxGroupOptions struct {
	// Inline wraps immediate choices horizontally; nested groups keep their own layout.
	Inline bool
	// Label names the group and its top-level select-all checkbox.
	Label prop.Text
	// Description provides optional supporting copy below the group's select-all control.
	Description prop.Text
	// Color returns an optional selection fill color applied to checkboxes in the group.
	Color func() s.Color
	// OnChange runs once after a leaf or select-all batch interaction updates values.
	OnChange func()
}

// Group composes the shared native checkbox faces in a named group.
// Parent selection is derived, not stored separately: some eligible leaves mean
// mixed; a mixed parent selects all eligible leaves. Zero eligible leaves disable
// the parent. The returned element is a layout group; observe options.OnChange,
// not its Changed notice. This is finite nested selection, not an expandable
// tree with arrow-key navigation. Keep leaf signals and stable item IDs with
// the caller across reorder, locale, and appearance changes.
func Group[V ui.ListValue[Item]](items V, o CheckboxGroupOptions) ui.Element {
	list := readers.SplitList[Item](items)
	list.Static = cloneItems(list.Static)
	if read := list.Live; read != nil {
		// Rows and selection share one tree per publication. Disabled
		// predicates on that tree can still expire between publications.
		list.Live = ui.NewMemoFunc(func() []Item { return cloneItems(read()) }, nil).Get
	}
	return mountCheckboxGroup(list, o, nil)
}

func cloneItems(items []Item) []Item {
	out := slices.Clone(items)
	for i := range out {
		out[i].Children = cloneItems(out[i].Children)
	}
	return out
}

type groupLeaf struct {
	path   string
	signal *ui.Signal[bool]
}

func sameTargets(a, b []groupLeaf) bool {
	if len(a) != len(b) {
		return false
	}
	if slices.Equal(a, b) {
		return true
	}
	counts := make(map[groupLeaf]int, len(a))
	for _, leaf := range a {
		counts[leaf]++
	}
	for _, leaf := range b {
		if counts[leaf] == 0 {
			return false
		}
		counts[leaf]--
	}
	return true
}

func appendEligibleLeaves(dst []groupLeaf, items []Item, prefix string) []groupLeaf {
	for _, item := range items {
		if prop.ReadBool(item.Disabled) {
			continue
		}
		// Length prefixes keep IDs containing separators unambiguous.
		path := prefix + strconv.Itoa(len(item.ID)) + ":" + item.ID
		if len(item.Children) > 0 {
			dst = appendEligibleLeaves(dst, item.Children, path)
		} else if sig, ok := item.Checked.(*ui.Signal[bool]); ok && sig != nil {
			dst = append(dst, groupLeaf{path, sig})
		}
	}
	return dst
}

func hasLiveItemDisabled(items []Item) bool {
	for _, item := range items {
		if item.Disabled != nil {
			return true
		}
		if len(item.Children) > 0 && hasLiveItemDisabled(item.Children) {
			return true
		}
	}
	return false
}

func mountCheckboxGroup(list readers.List[Item], o CheckboxGroupOptions, revision *ui.Signal[uint64]) ui.Element {
	readItems := list.Getter()
	itemsDynamic := list.Live != nil || hasLiveItemDisabled(list.Static)
	var (
		staticLeaves []groupLeaf
		leavesMemo   *ui.Memo[[]groupLeaf]
	)
	current := func() []groupLeaf { return staticLeaves }
	if itemsDynamic {
		if revision == nil {
			revision = ui.NewSignal(uint64(0)).OwnedWrite()
		}
		eligible := func() []groupLeaf { return appendEligibleLeaves(nil, readItems(), "") }
		leavesMemo = ui.NewMemoFunc(func() []groupLeaf {
			revision.Get()
			return eligible()
		}, nil)
		// A time-dependent Disabled predicate can change without notifying
		// the group. Refresh the whole hierarchy only on an actual mismatch.
		current = func() []groupLeaf {
			if !sameTargets(leavesMemo.Peek(), eligible()) {
				revision.Set(revision.Peek() + 1)
			}
			return leavesMemo.Peek()
		}
	} else {
		staticLeaves = appendEligibleLeaves(nil, list.Static, "")
	}

	// Disabling this group gates input without changing its aggregate display.
	var aggregateReader ui.Reader[ui.CheckState]
	if itemsDynamic || len(staticLeaves) > 0 {
		aggregate := ui.NewMemo(func() uint8 {
			leaves := staticLeaves
			if leavesMemo != nil {
				leaves = leavesMemo.Get()
			}
			if len(leaves) == 0 {
				return uint8(ui.CheckOff)
			}
			count := 0
			for _, leaf := range leaves {
				if leaf.signal.Get() {
					count++
				}
			}
			switch {
			case count == 0:
				return uint8(ui.CheckOff)
			case count == len(leaves):
				return uint8(ui.CheckOn)
			default:
				return uint8(ui.CheckMixed)
			}
		})
		aggregateReader = readers.Pair[ui.CheckState]{
			Read:   func() ui.CheckState { return ui.CheckState(aggregate.Get()) },
			Sample: func() ui.CheckState { return ui.CheckState(aggregate.Peek()) },
		}
	}

	group := ui.Column().Role(ui.RoleGroup).DimDisabled(false).Style(s.MinWidth(0), s.Gap(theme.SpaceMicro))
	if o.Label != nil {
		group.Label(o.Label)
	}

	if leavesMemo != nil {
		// Disabled rows receive no press. The group still observes a tap
		// when the first eligible choice has just become available.
		mount.ObserveInput(group, func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown && ev.Button == 0 && len(leavesMemo.Peek()) == 0 {
				current()
			}
		})
	}
	group.Children(func() {
		mountSelectAllBox(aggregateReader, leavesMemo, current, o)
		mountGroupChoices(list, o, revision)
	})

	return group
}

func mountSelectAllBox(
	aggregateReader ui.Reader[ui.CheckState],
	leavesMemo *ui.Memo[[]groupLeaf],
	current func() []groupLeaf,
	o CheckboxGroupOptions,
) {
	var targets []groupLeaf
	var capture func() func() bool
	if leavesMemo != nil {
		capture = func() func() bool {
			held := current()
			// Hand the matched press to OnClick. Check its leaves after
			// the release guard finishes processing pending updates.
			return func() bool {
				targets = held
				return len(held) > 0
			}
		}
	}
	allBox, allUnavailable := buildCheckboxState(aggregateReader, false, Options{
		Label:       o.Label,
		Description: o.Description,
		Color:       o.Color,
	}, capture)
	if leavesMemo != nil {
		allBox.Disabled(func() bool { return len(leavesMemo.Get()) == 0 })
	} else if len(current()) == 0 {
		allBox.Disabled(true)
	}
	allBox.OnClick(func() {
		defer func() { targets = nil }()
		if allUnavailable() || aggregateReader == nil {
			return
		}
		leaves := current()
		if len(leaves) == 0 || targets != nil && !sameTargets(targets, leaves) {
			return
		}
		nextChecked := aggregateReader.Peek() != ui.CheckOn
		for _, leaf := range leaves {
			leaf.signal.Set(nextChecked)
		}
		if o.OnChange != nil {
			o.OnChange()
		}
	})
}

func mountGroupChoices(list readers.List[Item], o CheckboxGroupOptions, revision *ui.Signal[uint64]) {
	var choices ui.Element
	if o.Inline {
		choices = ui.Row().Style(
			s.Direction(s.Horizontal),
			s.Wrap(true),
			s.GapX(theme.SpaceSection),
			s.GapY(theme.SpaceTight),
			s.MinWidth(0),
			s.Width(s.Fill),
			s.PaddingStart(30),
		)
	} else {
		choices = ui.Column().Style(
			s.Gap(theme.SpaceMicro),
			s.MinWidth(0),
			s.Width(s.Fill),
			s.PaddingStart(30),
		)
	}

	choices.Children(func() {
		if list.Live != nil {
			mountLiveItems(list.Live, o, revision)
			return
		}
		for _, item := range list.Static {
			renderStaticItem(item, o, revision)
		}
	})
}

func renderStaticItem(item Item, o CheckboxGroupOptions, revision *ui.Signal[uint64]) {
	if disabled := item.Disabled; disabled != nil {
		item.Disabled = func() bool {
			revision.Get()
			return prop.ReadBool(disabled)
		}
	}
	if len(item.Children) > 0 {
		el := mountCheckboxGroup(readers.List[Item]{Static: item.Children}, CheckboxGroupOptions{
			Label:       item.Label,
			Description: item.Description,
			Color:       o.Color,
			OnChange:    o.OnChange,
		}, revision)
		if item.Disabled != nil {
			el.Disabled(item.Disabled)
		}
		return
	}
	el, _ := buildCheckboxBool(item.Checked, Options{
		Label:       item.Label,
		Description: item.Description,
		Color:       o.Color,
	}, nil)
	if item.Disabled != nil {
		el.Disabled(item.Disabled)
	}
	if o.OnChange != nil {
		el.OnChange(o.OnChange)
	}
}

func mountLiveItems(readItems func() []Item, o CheckboxGroupOptions, revision *ui.Signal[uint64]) {
	// Index dynamic items by collision-safe sibling key so reorder
	// and text updates preserve checkbox identity and focus, while
	// leaf/branch or signal-identity changes rebuild the inner control.
	type itemSnapshot struct {
		keys  []string
		byKey map[string]Item
	}
	itemIndex := ui.NewMemoFunc(func() *itemSnapshot {
		list := readItems()
		idx := &itemSnapshot{make([]string, len(list)), make(map[string]Item, len(list))}
		for i, it := range list {
			k := keyutil.SafeKey("item-", it.ID)
			idx.keys[i] = k
			if _, exists := idx.byKey[k]; !exists {
				idx.byKey[k] = it
			}
		}
		return idx
	}, nil)

	type itemShape struct {
		branch  bool
		checked ui.Reader[bool]
	}

	ui.For(func() []string { return itemIndex.Get().keys }, func(k string) string { return k }, func(k string) {
		readItem := func() Item { return itemIndex.Get().byKey[k] }
		lastShape := &itemShape{}
		shapeMemo := ui.NewMemoFunc(func() *itemShape {
			if it, ok := itemIndex.Get().byKey[k]; ok {
				lastShape = &itemShape{branch: len(it.Children) > 0, checked: it.Checked}
			}
			return lastShape
		}, func(a, b *itemShape) bool {
			if a.branch != b.branch {
				return false
			}
			if a.branch {
				return true
			}
			return readers.Same(a.checked, b.checked)
		})
		itemDis := func() bool {
			revision.Get()
			return prop.ReadBool(readItem().Disabled)
		}
		itemLabel := func() string { return prop.ReadText(readItem().Label) }
		itemDesc := func() string { return prop.ReadText(readItem().Description) }

		ui.DynamicOn(shapeMemo.Get, func(*itemShape) {
			cur, ok := itemIndex.Peek().byKey[k]
			if !ok {
				return
			}
			if len(cur.Children) > 0 {
				el := mountCheckboxGroup(readers.List[Item]{
					Live: func() []Item { return readItem().Children },
				}, CheckboxGroupOptions{
					Label:       itemLabel,
					Description: itemDesc,
					Color:       o.Color,
					OnChange:    o.OnChange,
				}, revision)
				el.Disabled(itemDis)
				return
			}
			el, _ := buildCheckboxBool(cur.Checked, Options{
				Label:       itemLabel,
				Description: itemDesc,
				Color:       o.Color,
			}, nil)
			el.Disabled(itemDis)
			if o.OnChange != nil {
				el.OnChange(o.OnChange)
			}
		})
	})
}
