package checkbox

import (
	"reflect"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Item is a finite choice or a group. IDs must be nonempty and unique
// among siblings. A branch uses Children and ignores Checked; a leaf edits its
// caller-owned Checked signal. A nil or read-only leaf value is unavailable for
// batch edits, and nil leaves are shown unchecked. Disabled branches make all
// descendants unavailable without changing values.
type Item struct {
	ID, Label, Description string
	LabelFunc              func() string
	DescriptionFunc        func() string
	Checked                ui.Reader[bool]
	Disabled               bool
	DisabledFunc           func() bool
	Children               []Item
}

// CheckboxGroupOptions supplies an all-selector and its finite choice hierarchy.
// Only enabled, writable leaves participate in aggregate state and batch changes;
// disabled choices remain visible with their real values. OnChange runs once
// after a leaf or a batch changes values. It never runs just from rendering.
type CheckboxGroupOptions struct {
	// Inline wraps immediate choices horizontally; nested groups keep their own layout.
	Inline           bool
	Label            string
	LabelFunc        func() string
	Description      string
	DescriptionFunc  func() string
	Items            []Item
	ItemsFunc        func() []Item
	Color            s.Color
	ColorFunc        func() s.Color
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	OnChange         func()
}

// CheckboxGroup composes the shared native checkbox faces in a named group.
// Parent selection is derived, not stored separately: some eligible leaves mean
// mixed; a mixed parent selects all eligible leaves. Zero eligible leaves disable
// the parent. The returned element is a layout group; observe options.OnChange,
// not its Changed notice. This is finite nested selection, not an expandable
// tree with arrow-key navigation. Keep leaf signals and stable item IDs with
// the caller across reorder, locale, and appearance changes.
func CheckboxGroup(o CheckboxGroupOptions) ui.Element {
	return checkboxGroup(o)
}

func itemCallerDisabled(item Item, tracked bool) bool {
	if item.DisabledFunc != nil {
		if tracked {
			return item.DisabledFunc()
		}
		return ui.Untrack(item.DisabledFunc)
	}
	return item.Disabled
}

func sameBoolReader(a, b ui.Reader[bool]) bool {
	if readers.IsNil(a) && readers.IsNil(b) {
		return true
	}
	if readers.IsNil(a) || readers.IsNil(b) {
		return false
	}
	ta, tb := reflect.TypeOf(a), reflect.TypeOf(b)
	if ta != tb {
		return false
	}
	if ta.Comparable() {
		return a == b
	}
	return false
}

func eligibleLeafSignals(items []Item, parentDisabled bool, tracked bool) []*ui.Signal[bool] {
	var leaves []*ui.Signal[bool]
	for _, item := range items {
		itemDis := parentDisabled || itemCallerDisabled(item, tracked)
		if itemDis {
			continue
		}
		if len(item.Children) > 0 {
			leaves = append(leaves, eligibleLeafSignals(item.Children, false, tracked)...)
		} else if sig, ok := item.Checked.(*ui.Signal[bool]); ok && sig != nil {
			leaves = append(leaves, sig)
		}
	}
	return leaves
}

func hasDynamicItemDisabled(items []Item) bool {
	for _, item := range items {
		if item.DisabledFunc != nil {
			return true
		}
		if len(item.Children) > 0 && hasDynamicItemDisabled(item.Children) {
			return true
		}
	}
	return false
}

func checkboxGroup(o CheckboxGroupOptions) ui.Element {
	readItems := func() []Item {
		if o.ItemsFunc != nil {
			return o.ItemsFunc()
		}
		return o.Items
	}
	peekItems := func() []Item {
		if o.ItemsFunc != nil {
			return ui.Untrack(o.ItemsFunc)
		}
		return o.Items
	}
	readGroupDisabled := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}
	peekGroupDisabled := func() bool {
		if o.DisabledFunc != nil {
			return ui.Untrack(o.DisabledFunc)
		}
		return o.Disabled
	}

	itemsDynamic := o.ItemsFunc != nil || hasDynamicItemDisabled(o.Items)
	var staticLeaves []*ui.Signal[bool]
	if !itemsDynamic {
		staticLeaves = eligibleLeafSignals(o.Items, false, false)
	}

	// Disabling this group gates input without changing its aggregate display.
	var aggregateReader ui.Reader[ui.CheckState]
	if itemsDynamic || len(staticLeaves) > 0 {
		aggregateReader = ui.NewMemo(func() ui.CheckState {
			leaves := staticLeaves
			if itemsDynamic {
				leaves = eligibleLeafSignals(readItems(), false, true)
			}
			if len(leaves) == 0 {
				return ui.CheckOff
			}
			count := 0
			for _, sig := range leaves {
				if sig.Get() {
					count++
				}
			}
			switch {
			case count == 0:
				return ui.CheckOff
			case count == len(leaves):
				return ui.CheckOn
			default:
				return ui.CheckMixed
			}
		})
	}

	groupStaticDisabled := o.DisabledFunc == nil && o.Disabled
	parentStaticDisabled := groupStaticDisabled || (!itemsDynamic && len(staticLeaves) == 0)
	var parentDisabledFn func() bool
	if !parentStaticDisabled {
		if itemsDynamic {
			parentDisabledMemo := ui.NewMemo(func() bool {
				if readGroupDisabled() {
					return true
				}
				return len(eligibleLeafSignals(readItems(), false, true)) == 0
			})
			parentDisabledFn = parentDisabledMemo.Get
		} else if o.DisabledFunc != nil {
			parentDisabledFn = o.DisabledFunc
		}
	}

	group := ui.Column().Role(ui.RoleGroup).Style(s.MinWidth(0), s.Gap(theme.SpaceMicro))
	if o.LabelFunc != nil {
		group.Label(o.LabelFunc)
	} else {
		group.Label(o.Label)
	}

	group.Children(func() {
		allBox, allUnavailable := buildCheckboxState(aggregateReader, Options{
			Label:            o.Label,
			LabelFunc:        o.LabelFunc,
			Description:      o.Description,
			DescriptionFunc:  o.DescriptionFunc,
			Color:            o.Color,
			ColorFunc:        o.ColorFunc,
			Disabled:         parentStaticDisabled,
			DisabledFunc:     parentDisabledFn,
			ReduceMotion:     o.ReduceMotion,
			ReduceMotionFunc: o.ReduceMotionFunc,
		})
		allBox.OnClick(func() {
			if allUnavailable() || peekGroupDisabled() || aggregateReader == nil {
				return
			}
			leaves := eligibleLeafSignals(peekItems(), false, false)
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

		renderStaticItem := func(item Item) {
			itemStaticDis, itemDisFn := combineDisabled(o.Disabled, o.DisabledFunc, item.Disabled, item.DisabledFunc)
			if len(item.Children) > 0 {
				checkboxGroup(CheckboxGroupOptions{
					Label:            item.Label,
					LabelFunc:        item.LabelFunc,
					Description:      item.Description,
					DescriptionFunc:  item.DescriptionFunc,
					Items:            item.Children,
					Color:            o.Color,
					ColorFunc:        o.ColorFunc,
					Disabled:         itemStaticDis,
					DisabledFunc:     itemDisFn,
					ReduceMotion:     o.ReduceMotion,
					ReduceMotionFunc: o.ReduceMotionFunc,
					OnChange:         o.OnChange,
				})
				return
			}
			e := Checkbox(item.Checked, Options{
				Label:            item.Label,
				LabelFunc:        item.LabelFunc,
				Description:      item.Description,
				DescriptionFunc:  item.DescriptionFunc,
				Color:            o.Color,
				ColorFunc:        o.ColorFunc,
				Disabled:         itemStaticDis,
				DisabledFunc:     itemDisFn,
				ReduceMotion:     o.ReduceMotion,
				ReduceMotionFunc: o.ReduceMotionFunc,
			})
			if o.OnChange != nil {
				e.OnChange(o.OnChange)
			}
		}

		choices.Children(func() {
			if o.ItemsFunc != nil {
				// Index dynamic items by collision-safe sibling key so reorder
				// and text updates preserve checkbox identity and focus, while
				// leaf/branch or signal-identity changes rebuild the inner control.
				itemIndex := ui.NewMemoFunc(func() map[string]Item {
					list := o.ItemsFunc()
					idx := make(map[string]Item, len(list))
					for _, it := range list {
						k := keyutil.SafeKey("item-", it.ID)
						if _, exists := idx[k]; !exists {
							idx[k] = it
						}
					}
					return idx
				}, func(_, _ map[string]Item) bool { return false })

				keysMemo := ui.NewMemoFunc(func() []string {
					list := o.ItemsFunc()
					keys := make([]string, len(list))
					for i, it := range list {
						keys[i] = keyutil.SafeKey("item-", it.ID)
					}
					return keys
				}, slices.Equal)

				type itemShape struct {
					branch  bool
					checked ui.Reader[bool]
				}

				ui.For(keysMemo, func(k string) string { return k }, func(k string) {
					readItem := func() Item { return itemIndex.Get()[k] }
					var lastShape itemShape
					hasLast := false
					shapeMemo := ui.NewMemoFunc(func() itemShape {
						it, ok := itemIndex.Get()[k]
						if !ok {
							if hasLast {
								return lastShape
							}
							return itemShape{}
						}
						next := itemShape{
							branch:  len(it.Children) > 0,
							checked: it.Checked,
						}
						lastShape = next
						hasLast = true
						return next
					}, func(a, b itemShape) bool {
						if a.branch != b.branch {
							return false
						}
						if a.branch {
							return true
						}
						return sameBoolReader(a.checked, b.checked)
					})
					var version uint64
					shapeVersion := ui.NewMemo(func() uint64 {
						_ = shapeMemo.Get()
						version++
						return version
					})

					itemStaticDis, itemDisFn := dynamicItemDisabled(o.Disabled, o.DisabledFunc, readItem)

					ui.DynamicOn(shapeVersion.Get, func(_ uint64) {
						cur, ok := itemIndex.Peek()[k]
						if !ok {
							return
						}
						if len(cur.Children) > 0 {
							checkboxGroup(CheckboxGroupOptions{
								Label:            cur.Label,
								LabelFunc:        dynamicItemLabel(readItem),
								Description:      cur.Description,
								DescriptionFunc:  dynamicItemDesc(readItem),
								ItemsFunc:        func() []Item { return readItem().Children },
								Color:            o.Color,
								ColorFunc:        o.ColorFunc,
								Disabled:         itemStaticDis,
								DisabledFunc:     itemDisFn,
								ReduceMotion:     o.ReduceMotion,
								ReduceMotionFunc: o.ReduceMotionFunc,
								OnChange:         o.OnChange,
							})
							return
						}
						e := Checkbox(cur.Checked, Options{
							LabelFunc:        dynamicItemLabel(readItem),
							DescriptionFunc:  dynamicItemDesc(readItem),
							Color:            o.Color,
							ColorFunc:        o.ColorFunc,
							Disabled:         itemStaticDis,
							DisabledFunc:     itemDisFn,
							ReduceMotion:     o.ReduceMotion,
							ReduceMotionFunc: o.ReduceMotionFunc,
						})
						if o.OnChange != nil {
							e.OnChange(o.OnChange)
						}
					})
				})
			} else {
				for _, item := range o.Items {
					renderStaticItem(item)
				}
			}
		})
	})

	return group
}

func combineDisabled(parentStatic bool, parentFn func() bool, childStatic bool, childFn func() bool) (bool, func() bool) {
	if (parentFn == nil && parentStatic) || (childFn == nil && childStatic) {
		return true, nil
	}
	if parentFn == nil && childFn == nil {
		return false, nil
	}
	return false, func() bool {
		if parentFn != nil && parentFn() {
			return true
		}
		if childFn != nil && childFn() {
			return true
		}
		return false
	}
}

func dynamicItemLabel(read func() Item) func() string {
	return func() string {
		it := read()
		if it.LabelFunc != nil {
			return it.LabelFunc()
		}
		return it.Label
	}
}

func dynamicItemDesc(read func() Item) func() string {
	return func() string {
		it := read()
		if it.DescriptionFunc != nil {
			return it.DescriptionFunc()
		}
		return it.Description
	}
}

func dynamicItemDisabled(parentStatic bool, parentFn func() bool, read func() Item) (bool, func() bool) {
	if parentFn == nil && parentStatic {
		return true, nil
	}
	return false, func() bool {
		if parentFn != nil && parentFn() {
			return true
		}
		return itemCallerDisabled(read(), true)
	}
}
