package reorderlist

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Group is a host-owned ordered collection. IDs must be nonempty and unique;
// item IDs must be unique across all groups and must not contain NUL.
// RejectIncoming prevents transfers into this group, while allowing its items
// to leave or reorder. Empty groups keep a visible receiving header.
type Group struct {
	ID             string
	Title          string
	Items          []Item
	RejectIncoming bool
}

// GroupMove requests moving one original item. To is its zero-based position
// in the destination after removal from the source; group IDs identify owners.
type GroupMove struct {
	ID        string
	FromGroup string
	ToGroup   string
	From      int
	To        int
}

// GroupOptions configures Groups. List options control the shared viewport and
// row presentation; OnReorder is ignored. OnMove fires once on a valid drop or
// keyboard move. The host adopts by updating its groups before the next build.
type GroupOptions struct {
	List   Options
	OnMove func(GroupMove)
}

// Groups renders a finite vertical group sequence through the same keyed row,
// grip, preview and AnimatePose machinery as List. Headers participate in flow
// displacement but cannot be dragged. Up/Down cross a group boundary one step;
// Home/End move to the first/last receiving position. Only grips initiate moves.
// Retain one State per mounted instance. Local row state and focused handles
// follow item IDs across groups because all rows share one keyed parent.
func Groups(c *ui.Context, state *State, groups []Group, o GroupOptions) ui.Element {
	if state == nil {
		panic("reorderlist: a retained State is required")
	}
	items, valid := groupRows(groups)
	opts := o.List
	opts.HideNumbers = true
	config := listConfig{grouped: true}
	positions := make(map[string]int, len(items))
	total := 0
	// Awaiting host adoption is not a second preview of the adopted sequence.
	previewing := state.Dragging() && equalIDs(state.drag.startIDs, items)
	for i := range items {
		source := i
		if previewing {
			source = movedRowIndex(i, state.drag.fromIndex, state.drag.toIndex)
		}
		it := items[source]
		if !isGroupHeader(it) {
			total++
			positions[it.ID] = total
		}
	}
	config.position = func(i int) (int, int) { return positions[items[i].ID], total }
	accepting := 0
	for _, g := range groups {
		if !g.RejectIncoming {
			accepting++
		}
	}
	movable := make(map[string]bool, total)
	anyMovable := false
	for _, g := range groups {
		otherReceivers := accepting
		if !g.RejectIncoming {
			otherReceivers--
		}
		for _, it := range g.Items {
			canMove := !it.Disabled && (len(g.Items) > 1 || otherReceivers > 0)
			movable[it.ID] = canMove
			anyMovable = anyMovable || canMove
		}
	}
	config.movable = func(id string) bool { return movable[id] }
	opts.OnReorder = nil
	if valid && anyMovable && o.OnMove != nil {
		config.allowMove = func(from, to int) bool { _, ok := groupIntent(groups, items, from, to); return ok }
		opts.OnReorder = func(m Move) {
			if intent, ok := groupIntent(groups, items, m.From, m.To); ok {
				o.OnMove(intent)
			}
		}
	}
	return renderList(c, state, items, opts, config)
}

func groupRows(groups []Group) ([]Item, bool) {
	var rows []Item
	valid := true
	seen := map[string]bool{}
	groupIDs := map[string]bool{}
	for _, g := range groups {
		if g.ID == "" || groupIDs[g.ID] {
			valid = false
		}
		groupIDs[g.ID] = true
		title := fmt.Sprintf("%s · %d", g.Title, len(g.Items))
		if g.RejectIncoming {
			title += " · ⊘"
		}
		rows = append(rows, Item{ID: "\x00group:" + g.ID, Title: title, Disabled: true})
		for _, it := range g.Items {
			if it.ID == "" || seen[it.ID] || strings.ContainsRune(it.ID, 0) {
				valid = false
			}
			seen[it.ID] = true
			rows = append(rows, it)
		}
	}
	return rows, valid
}

func groupIntent(groups []Group, rows []Item, from, to int) (GroupMove, bool) {
	if from < 0 || from >= len(rows) || to <= 0 || to >= len(rows) || from == to || rows[from].Disabled || isGroupHeader(rows[from]) {
		return GroupMove{}, false
	}
	var m GroupMove
	m.ID = rows[from].ID
	for _, g := range groups {
		for i, it := range g.Items {
			if it.ID == m.ID {
				m.FromGroup = g.ID
				m.From = i
			}
		}
	}
	groupID := ""
	index := 0
	for i := 0; i <= to; i++ {
		it := rows[movedRowIndex(i, from, to)]
		if isGroupHeader(it) {
			groupID = strings.TrimPrefix(it.ID, "\x00group:")
			index = 0
			continue
		}
		if it.ID == m.ID {
			m.ToGroup = groupID
			m.To = index
			break
		}
		index++
	}
	if m.ToGroup == "" || (m.FromGroup == m.ToGroup && m.From == m.To) {
		return GroupMove{}, false
	}
	for _, g := range groups {
		if g.ID == m.ToGroup && g.RejectIncoming && m.FromGroup != m.ToGroup {
			return GroupMove{}, false
		}
	}
	return m, true
}

// ApplyGroupMove returns a copied group/item slice with a valid move applied.
// Invalid or stale intents return unchanged copied slices. Item values and
// callback closures are shallow-copied; host-owned objects remain authoritative.
func ApplyGroupMove(groups []Group, m GroupMove) []Group {
	out := slices.Clone(groups)
	for i := range out {
		out[i].Items = slices.Clone(out[i].Items)
	}
	_, valid := groupRows(groups)
	if !valid {
		return out
	}
	a, b := -1, -1
	for i, g := range groups {
		if g.ID == m.FromGroup {
			a = i
		}
		if g.ID == m.ToGroup {
			b = i
		}
	}
	if a < 0 || b < 0 || m.From < 0 || m.From >= len(out[a].Items) || m.To < 0 {
		return out
	}
	it := out[a].Items[m.From]
	limit := len(out[b].Items)
	if a == b {
		limit--
	}
	if it.ID != m.ID || it.Disabled || m.To > limit || (a != b && out[b].RejectIncoming) {
		return out
	}
	out[a].Items = slices.Delete(out[a].Items, m.From, m.From+1)
	out[b].Items = slices.Insert(out[b].Items, m.To, it)
	return out
}

func isGroupHeader(item Item) bool { return strings.HasPrefix(item.ID, "\x00group:") }

// movedRowIndex maps a visual slot back to its source without copying Item values.
func movedRowIndex(i, from, to int) int {
	if i == to {
		return from
	}
	if from < to && i >= from && i < to {
		return i + 1
	}
	if from > to && i > to && i <= from {
		return i - 1
	}
	return i
}
