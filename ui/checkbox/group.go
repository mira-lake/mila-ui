package checkbox

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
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
	return mountCheckboxGroup(list, o)
}

func cloneItems(items []Item) []Item {
	out := slices.Clone(items)
	for i := range out {
		out[i].Children = cloneItems(out[i].Children)
	}
	return out
}

func itemDisabled(item Item, tracked bool) bool {
	if item.Disabled == nil {
		return false
	}
	if tracked {
		return item.Disabled()
	}
	return ui.Untrack(item.Disabled)
}

func appendEligibleLeaves(dst []*ui.Signal[bool], items []Item, tracked bool) []*ui.Signal[bool] {
	for _, item := range items {
		if itemDisabled(item, tracked) {
			continue
		}
		if len(item.Children) > 0 {
			dst = appendEligibleLeaves(dst, item.Children, tracked)
		} else if sig, ok := item.Checked.(*ui.Signal[bool]); ok && sig != nil {
			dst = append(dst, sig)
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

func mountCheckboxGroup(list readers.List[Item], o CheckboxGroupOptions) ui.Element {
	liveList := list.Live != nil
	readItems := func() []Item {
		if liveList {
			return list.Live()
		}
		return list.Static
	}
	peekItems := func() []Item {
		if liveList {
			return readers.UntrackValue(list.Live)
		}
		return list.Static
	}

	itemsDynamic := liveList || hasLiveItemDisabled(list.Static)
	var (
		staticLeaves []*ui.Signal[bool]
		leavesMemo   *ui.Memo[[]*ui.Signal[bool]]
	)
	if itemsDynamic {
		leavesMemo = ui.NewMemoFunc(func() []*ui.Signal[bool] {
			return appendEligibleLeaves(nil, readItems(), true)
		}, nil)
	} else {
		staticLeaves = appendEligibleLeaves(nil, list.Static, false)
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
			for _, sig := range leaves {
				if sig.Get() {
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

	group.Children(func() {
		mountSelectAllBox(aggregateReader, leavesMemo, staticLeaves, itemsDynamic, peekItems, o)
		mountGroupChoices(list, o)
	})

	return group
}

func mountSelectAllBox(
	aggregateReader ui.Reader[ui.CheckState],
	leavesMemo *ui.Memo[[]*ui.Signal[bool]],
	staticLeaves []*ui.Signal[bool],
	itemsDynamic bool,
	peekItems func() []Item,
	o CheckboxGroupOptions,
) {
	allBox, allUnavailable := buildCheckboxState(aggregateReader, false, Options{
		Label:       o.Label,
		Description: o.Description,
		Color:       o.Color,
	})
	if itemsDynamic {
		allBox.Disabled(func() bool { return len(leavesMemo.Get()) == 0 })
	} else if len(staticLeaves) == 0 {
		allBox.Disabled(true)
	}
	allBox.OnClick(func() {
		if allUnavailable() || aggregateReader == nil {
			return
		}
		leaves := appendEligibleLeaves(nil, peekItems(), false)
		if len(leaves) == 0 {
			return
		}
		nextChecked := aggregateReader.Peek() != ui.CheckOn
		for _, sig := range leaves {
			sig.Set(nextChecked)
		}
		if o.OnChange != nil {
			o.OnChange()
		}
	})
}

func mountGroupChoices(list readers.List[Item], o CheckboxGroupOptions) {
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
			mountLiveItems(list.Live, o)
			return
		}
		for _, item := range list.Static {
			renderStaticItem(item, o)
		}
	})
}

func renderStaticItem(item Item, o CheckboxGroupOptions) {
	if len(item.Children) > 0 {
		el := mountCheckboxGroup(readers.List[Item]{Static: item.Children}, CheckboxGroupOptions{
			Label:       item.Label,
			Description: item.Description,
			Color:       o.Color,
			OnChange:    o.OnChange,
		})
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

func mountLiveItems(readItems func() []Item, o CheckboxGroupOptions) {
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
		itemDis := func() bool { return prop.ReadBool(readItem().Disabled) }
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
				})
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
