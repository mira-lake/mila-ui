package tag

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

type animatedAction struct {
	item     AnimatedItem
	selected bool
}

type animatedEntry struct {
	animatedAction
	index int
}

type animatedCatalog struct {
	raw          []AnimatedItem
	byID         map[string]int
	rows         []int
	firstEnabled string
}

func indexAnimatedItems(items []AnimatedItem) *animatedCatalog {
	c := &animatedCatalog{raw: slices.Clone(items), byID: make(map[string]int, len(items)), rows: make([]int, 0, len(items))}
	for i, it := range c.raw {
		if it.ID == "" {
			continue
		}
		if _, dup := c.byID[it.ID]; dup {
			continue
		}
		c.byID[it.ID] = i
		c.rows = append(c.rows, i)
		if c.firstEnabled == "" && !it.Disabled {
			c.firstEnabled = it.ID
		}
	}
	return c
}

type animatedPartition struct {
	*animatedCatalog
	// The empty ID separates selected and available items in one wrapping flow.
	order                []string
	positions            []int
	selected             int
	hasRemovableSelected bool
}

func (c *animatedCatalog) partition(selected []string) *animatedPartition {
	p := &animatedPartition{animatedCatalog: c, order: make([]string, 0, len(c.rows)+1), positions: make([]int, len(c.raw))}
	for _, id := range selected {
		if i, ok := c.byID[id]; ok && p.positions[i] == 0 {
			p.order = append(p.order, id)
			// Store one-based positions so zero can mark unplaced rows.
			p.positions[i] = len(p.order)
			p.hasRemovableSelected = p.hasRemovableSelected || !c.raw[i].Disabled
		}
	}
	p.selected = len(p.order)
	p.order = append(p.order, "")
	for _, i := range c.rows {
		if p.positions[i] == 0 {
			p.order = append(p.order, c.raw[i].ID)
			p.positions[i] = len(p.order)
		}
	}
	return p
}

func (p *animatedPartition) entry(id string) (animatedEntry, bool) {
	i, ok := p.byID[id]
	if !ok {
		return animatedEntry{}, false
	}
	pos := p.positions[i] - 1
	return animatedEntry{animatedAction: animatedAction{item: p.raw[i], selected: pos < p.selected}, index: pos}, true
}

func (p *animatedPartition) available() int { return len(p.rows) - p.selected }

// Stay in the source zone while it has another enabled tag. Otherwise
// follow the transferred tag to its destination.
func (p *animatedPartition) neighbor(entry animatedEntry) string {
	for _, step := range [...]int{1, -1} {
		for i := entry.index + step; i >= 0 && i < len(p.order) && i != p.selected; i += step {
			if id := p.order[i]; !p.raw[p.byID[id]].Disabled {
				return id
			}
		}
	}
	return entry.item.ID
}

func (rt *animatedTagsRuntime) transfer(id string, pointer bool) {
	p := rt.part.Peek()
	entry, ok := p.entry(id)
	if !ok || entry.item.Disabled || rt.blocked() {
		return
	}
	cur := rt.selected.Peek()
	next := make([]string, 0, len(cur)+1)
	if entry.selected {
		for _, x := range cur {
			if x != id {
				next = append(next, x)
			}
		}
	} else {
		next = append(append(next, cur...), id)
	}
	// Keep the native pointer focus, including any focus the host kept
	// elsewhere. Keyboard navigation continues in the source zone.
	var focus string
	if !pointer {
		focus = p.neighbor(entry)
	}
	rt.change(next, focus)
}

func (rt *animatedTagsRuntime) change(next []string, focus string) {
	rt.selected.Set(next)
	if focus != "" {
		rt.buttons[focus].Focus()
	}
	if rt.opts.OnChange != nil {
		rt.opts.OnChange(slices.Clone(next))
	}
}

func (rt *animatedTagsRuntime) clearDisabled(p *animatedPartition) bool {
	return p.selected == 0 || rt.opts.OnClear == nil && !p.hasRemovableSelected
}

// Before Show or For retires a focused action, keep focus inside the
// control until the replacement buttons mount. Host focus changes win.
func (rt *animatedTagsRuntime) keepFocus(p *animatedPartition) {
	if rt.body.Focused() {
		// Cancel the handoff even if the catalog reloads before Post runs.
		if p.firstEnabled == "" {
			mount.Blur(rt.body)
		}
		return
	}
	if p.firstEnabled == "" || !rt.body.FocusWithin() {
		return
	}
	retiring := rt.clearDisabled(p)
	for id, btn := range rt.buttons {
		if btn.Focused() {
			item, ok := p.entry(id)
			retiring = !ok || item.item.Disabled
			break
		}
	}
	if !retiring {
		return
	}
	rt.body.Focus(ui.FocusOptions{PreventScroll: true})
	rt.c.Post(func() {
		if !rt.alive || !rt.body.Focused() {
			return
		}
		if !rt.blocked() {
			rt.buttons[rt.part.Peek().firstEnabled].Focus()
		}
		if rt.body.Focused() {
			mount.Blur(rt.body)
		}
	})
}
