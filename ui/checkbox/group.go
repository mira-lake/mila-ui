package checkbox

import (
	"fmt"
	"hash/fnv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func safeCheckboxItemKey(raw string) string {
	clean := len(raw) > 0 && len(raw) <= 48 && !strings.ContainsAny(raw, "\x00\r\n{}")
	if clean {
		for i := 0; i < len(raw); i++ {
			if raw[i] < 0x20 || raw[i] == 0x7f {
				clean = false
				break
			}
		}
	}
	if clean {
		return "item-k-" + raw
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(raw))
	return fmt.Sprintf("item-h-%016x", h.Sum64())
}

// Item is a finite choice or a group. IDs must be nonempty and unique
// among siblings. A branch uses Children and ignores Checked; a leaf edits its
// caller-owned Checked. A nil leaf value is unavailable and shown unchecked.
// Disabled branches make all descendants unavailable without changing values.
type Item struct {
	ID, Label, Description string
	Checked                *bool
	Disabled               bool
	Children               []Item
}

// CheckboxGroupOptions supplies an all-selector and its finite choice hierarchy.
// Only enabled, nonnil leaves participate in aggregate state and batch changes;
// disabled choices remain visible with their real values. OnChange runs once
// after a leaf or a batch changes values. It never runs just from rendering.
type CheckboxGroupOptions struct {
	// Inline wraps immediate choices horizontally; nested groups keep their own layout.
	Inline             bool
	Label, Description string
	Items              []Item
	Color              ui.Color
	Disabled           bool
	ReduceMotion       bool
	OnChange           func()
}

// CheckboxGroup composes the shared native checkbox faces in a named group.
// Parent selection is derived, not stored separately: some eligible leaves mean
// mixed; a mixed parent selects all eligible leaves. Zero eligible leaves disable
// the parent. The returned element is a layout group; observe options.OnChange,
// not its Changed notice. This is finite nested selection, not an expandable
// tree with arrow-key navigation. Key before construction; keep leaf values and
// stable item IDs with the caller across reorder/locale/appearance changes.
func CheckboxGroup(c *ui.Context, o CheckboxGroupOptions) ui.Element {
	return checkboxGroup(c, o)
}

func checkboxLeaves(items []Item, disabled bool) []*bool {
	var leaves []*bool
	for _, item := range items {
		if disabled || item.Disabled {
			continue
		}
		if len(item.Children) > 0 {
			leaves = append(leaves, checkboxLeaves(item.Children, false)...)
		} else if item.Checked != nil {
			leaves = append(leaves, item.Checked)
		}
	}
	return leaves
}

func checkboxGroup(c *ui.Context, o CheckboxGroupOptions) ui.Element {
	// Disabling this group gates input without changing its aggregate display.
	leaves := checkboxLeaves(o.Items, false)
	state := ui.CheckOff
	count := 0
	for _, v := range leaves {
		if *v {
			count++
		}
	}
	if count > 0 {
		state = ui.CheckMixed
		if count == len(leaves) {
			state = ui.CheckOn
		}
	}
	return ui.Column(c).MinWidth(0).Gap(theme.SpaceMicro).Role(ui.RoleGroup).Label(o.Label).Children(func() {
		c.Key("all")
		CheckboxState(c, &state, Options{Label: o.Label, Description: o.Description, Color: o.Color, Disabled: o.Disabled || len(leaves) == 0, ReduceMotion: o.ReduceMotion}).OnClick(func() {
			// The native state binding is applied before this deferred action.
			for _, v := range leaves {
				*v = state == ui.CheckOn
			}
			if o.OnChange != nil {
				o.OnChange()
			}
		})
		c.Key("choices")
		var choices ui.Element
		if o.Inline {
			choices = ui.Row(c).Wrap().GapX(theme.SpaceSection).GapY(theme.SpaceTight)
		} else {
			choices = ui.Column(c).Gap(theme.SpaceMicro)
		}
		choices.MinWidth(0).FillWidth().PaddingStart(30).Children(func() {
			for _, item := range o.Items {
				c.Key(safeCheckboxItemKey(item.ID))
				if len(item.Children) > 0 {
					checkboxGroup(c, CheckboxGroupOptions{Label: item.Label, Description: item.Description, Items: item.Children, Color: o.Color, Disabled: o.Disabled || item.Disabled, ReduceMotion: o.ReduceMotion, OnChange: o.OnChange})
				} else {
					e := Checkbox(c, item.Checked, Options{Label: item.Label, Description: item.Description, Color: o.Color, Disabled: o.Disabled || item.Disabled || item.Checked == nil, ReduceMotion: o.ReduceMotion})
					if o.OnChange != nil {
						e.OnChange(o.OnChange)
					}
				}
			}
		})
	})
}
