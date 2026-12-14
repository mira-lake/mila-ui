package tag

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

type animatedAction struct {
	item     AnimatedItem
	selected bool
}

type animatedEntry struct {
	animatedAction
	index int
}

type animatedPartition struct {
	byID map[string]animatedEntry
	// The empty ID, reserved for the full-width Available heading, separates
	// the two sequences in the same wrapping flow.
	order                []string
	selected             int
	hasRemovableSelected bool
	firstEnabled         string
}

func partitionAnimatedItems(items []AnimatedItem, selected []string) animatedPartition {
	p := animatedPartition{
		byID:  make(map[string]animatedEntry, len(items)),
		order: make([]string, 0, len(items)+1),
	}
	for _, it := range items {
		if it.ID == "" {
			continue
		}
		if _, dup := p.byID[it.ID]; dup {
			continue
		}
		p.byID[it.ID] = animatedEntry{animatedAction: animatedAction{item: it}}
		if p.firstEnabled == "" && !it.Disabled {
			p.firstEnabled = it.ID
		}
	}
	for _, id := range selected {
		if entry, ok := p.byID[id]; ok && !entry.selected {
			entry.selected = true
			entry.index = len(p.order)
			p.byID[id] = entry
			p.order = append(p.order, id)
			p.hasRemovableSelected = p.hasRemovableSelected || !entry.item.Disabled
		}
	}
	p.selected = len(p.order)
	p.order = append(p.order, "")
	for _, it := range items {
		if entry, ok := p.byID[it.ID]; ok && !entry.selected && entry.index == 0 {
			entry.index = len(p.order)
			p.byID[it.ID] = entry
			p.order = append(p.order, it.ID)
		}
	}
	return p
}

func (p *animatedPartition) available() int { return len(p.byID) - p.selected }

// Stay in the source zone while it has another enabled tag. Otherwise
// follow the transferred tag to its destination.
func (p *animatedPartition) neighbor(entry animatedEntry) string {
	for _, step := range [...]int{1, -1} {
		for i := entry.index + step; i >= 0 && i < len(p.order) && i != p.selected; i += step {
			if id := p.order[i]; !p.byID[id].item.Disabled {
				return id
			}
		}
	}
	return entry.item.ID
}

func (rt *animatedTagsRuntime) transfer(id string, pointer bool) {
	p := rt.part.Peek()
	entry, ok := p.byID[id]
	if !ok || entry.item.Disabled || rt.blocked() {
		return
	}
	next := slices.Clone(rt.selected.Peek())
	if entry.selected {
		filtered := next[:0]
		for _, x := range next {
			if x != id {
				filtered = append(filtered, x)
			}
		}
		next = filtered
	} else {
		next = append(next, id)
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
	if rt.opts.OnChange == nil {
		return
	}
	rt.opts.OnChange(slices.Clone(next))
	if focus == "" || !rt.alive || !rt.buttons[focus].Focused() {
		return
	}
	p := rt.part.Peek()
	if target, ok := p.byID[focus]; p.firstEnabled == "" || ok && !target.item.Disabled {
		return
	}

	// The callback replaced or disabled our focused neighbor. Keep focus
	// inside the stable container while For binds the new buttons. A host
	// binding moving it elsewhere during the flush wins.
	rt.body.Focus(ui.FocusOptions{PreventScroll: true})
	ui.Flush()
	if !rt.body.Focused() || rt.blocked() {
		return
	}
	if btn := rt.buttons[rt.part.Peek().firstEnabled]; btn.Valid() {
		btn.Focus()
	}
}
