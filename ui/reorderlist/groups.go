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
// to leave or reorder. Empty groups keep a visible receiving header and can
// display a quiet EmptyMessage placeholder. Collapsed hides this group's items
// behind its header while still allowing drops onto an accepting header.
// HeaderActions builds synchronously within the current frame and must not
// retain Context or returned elements.
type Group struct {
	ID             string
	Title          string
	Description    string
	Icon           *ui.SVG
	Items          []Item
	RejectIncoming bool
	EmptyMessage   string
	Collapsed      bool
	HeaderActions  func(*ui.Context)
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

// GroupOptions configures Groups. List options control the shared viewport,
// surface, drag handle, selection, and row presentation; List.OnReorder and
// List.CanMove are ignored in favor of OnMove and CanMove. ShowNumbers enables
// per-group two-digit 1-based ordinals. OnToggleCollapse makes group headers
// interactive fold toggles whose collapsed state remains host-owned. OnMove
// fires once on a valid drop or keyboard move.
type GroupOptions struct {
	List             Options
	ShowNumbers      bool
	CanMove          func(GroupMove) bool
	OnToggleCollapse func(groupID string, collapsed bool)
	OnMove           func(GroupMove)
}

type groupHeaderMeta struct {
	id             string
	title          string
	description    string
	icon           *ui.SVG
	count          int
	rejectIncoming bool
	emptyMessage   string
	collapsed      bool
	headerActions  func(*ui.Context)
}

// Groups renders a finite vertical group sequence through the same keyed row,
// grip, preview and AnimatePose machinery as List. Headers participate in flow
// displacement but cannot be dragged. Up/Down cross group boundaries one legal
// step at a time, skipping RejectIncoming groups; Home/End move to the first or
// last legal receiving position. Retain one State per mounted instance. Local
// row state and focused handles follow item IDs across groups because all rows
// share one keyed parent.
func Groups(c *ui.Context, state *State, groups []Group, o GroupOptions) ui.Element {
	if state == nil {
		panic("reorderlist: a retained State is required")
	}
	items, headers, itemGroupTitles, fullSnap, valid := groupRows(groups)
	opts := o.List
	opts.HideNumbers = !o.ShowNumbers
	opts.CanMove = nil

	config := listConfig{
		grouped:          true,
		headers:          headers,
		itemGroupTitles:  itemGroupTitles,
		fullSnapshot:     fullSnap,
		onToggleCollapse: o.OnToggleCollapse,
	}

	// Map dragging upward onto the top header (slot 0) or onto any collapsed/empty
	// group header to entering THAT group (slot header+1) rather than placing the
	// item before the header into the previous group.
	config.normalizeTarget = func(from, rawSlot int) int {
		if rawSlot < 0 || rawSlot >= len(items) || rawSlot == from {
			return rawSlot
		}
		if rawSlot == 0 && from > 0 && len(items) > 1 {
			return 1
		}
		if rawSlot < from && isGroupHeader(items[rawSlot]) && rawSlot < len(headers) {
			if hdr := headers[rawSlot]; hdr != nil && (hdr.collapsed || hdr.count == 0) {
				if rawSlot+1 < len(items) {
					return rawSlot + 1
				}
			}
		}
		return rawSlot
	}

	positions := make([]int, len(items))
	ordinals := make([]int, len(items))
	total := 0
	// Awaiting host adoption is not a second preview of the adopted sequence.
	previewing := state.Dragging() && slices.Equal(state.drag.startSnapshot, fullSnap)
	groupOrd := 0
	for i := range items {
		source := i
		if previewing {
			source = movedRowIndex(i, state.drag.fromIndex, state.drag.toIndex)
		}
		it := items[source]
		if isGroupHeader(it) {
			groupOrd = 0
			continue
		}
		total++
		groupOrd++
		positions[source] = total
		ordinals[source] = groupOrd
	}
	config.position = func(i int) (int, int) {
		if i < 0 || i >= len(positions) {
			return 0, total
		}
		return positions[i], total
	}
	if o.ShowNumbers {
		config.ordinal = func(i int) int {
			if i < 0 || i >= len(ordinals) {
				return i + 1
			}
			return ordinals[i]
		}
	}

	config.groupIDAt = func(slot int, previewActive bool, from, to int) string {
		if slot < 0 || slot >= len(items) {
			return ""
		}
		groupID := ""
		for i := 0; i <= slot; i++ {
			src := i
			if previewActive {
				src = movedRowIndex(i, from, to)
			}
			if isGroupHeader(items[src]) {
				groupID = strings.TrimPrefix(items[src].ID, "\x00group:")
			}
		}
		return groupID
	}

	allowMove := func(from, to int) bool {
		_, ok := groupIntent(groups, items, from, to, o.CanMove)
		return ok
	}

	accepting := 0
	for _, g := range groups {
		if !g.RejectIncoming {
			accepting++
		}
	}
	movableByRow := make([]bool, len(items))
	anyMovable := false
	rowIdx := 0
	for _, g := range groups {
		rowIdx++ // skip header
		if g.Collapsed {
			continue
		}
		otherReceivers := accepting
		if !g.RejectIncoming {
			otherReceivers--
		}
		for _, it := range g.Items {
			canMove := !it.Disabled && (len(g.Items) > 1 || otherReceivers > 0)
			if canMove && o.CanMove != nil && valid {
				canMove = hasAnyAllowedSlot(rowIdx, len(items), allowMove)
			}
			if rowIdx < len(movableByRow) {
				movableByRow[rowIdx] = canMove
			}
			anyMovable = anyMovable || canMove
			rowIdx++
		}
	}
	config.movableAt = func(i int) bool {
		return i >= 0 && i < len(movableByRow) && movableByRow[i]
	}

	opts.OnReorder = nil
	if valid && anyMovable && o.OnMove != nil {
		config.allowMove = allowMove
		opts.OnReorder = func(m Move) {
			if intent, ok := groupIntent(groups, items, m.From, m.To, o.CanMove); ok {
				o.OnMove(intent)
			}
		}
	}
	return renderList(c, state, items, opts, config)
}

func groupRows(groups []Group) ([]Item, []*groupHeaderMeta, []string, []string, bool) {
	capRows := len(groups)
	capSnap := len(groups)
	for _, g := range groups {
		capSnap += len(g.Items)
		if !g.Collapsed {
			capRows += len(g.Items)
		}
	}
	rows := make([]Item, 0, capRows)
	headers := make([]*groupHeaderMeta, 0, capRows)
	itemGroupTitles := make([]string, 0, capRows)
	fullSnap := make([]string, 0, capSnap)
	valid := true
	seen := make(map[string]struct{}, capSnap)
	groupIDs := make(map[string]struct{}, len(groups))
	for _, g := range groups {
		if g.ID == "" {
			valid = false
		} else if _, dup := groupIDs[g.ID]; dup {
			valid = false
		}
		groupIDs[g.ID] = struct{}{}

		stateTag := "\x00open:"
		if g.Collapsed {
			stateTag = "\x00closed:"
		}
		fullSnap = append(fullSnap, stateTag+g.ID)

		headingLabel := fmt.Sprintf("%s · %d", g.Title, len(g.Items))
		rows = append(rows, Item{ID: "\x00group:" + g.ID, Title: headingLabel, Disabled: true})
		headers = append(headers, &groupHeaderMeta{
			id:             g.ID,
			title:          g.Title,
			description:    g.Description,
			icon:           g.Icon,
			count:          len(g.Items),
			rejectIncoming: g.RejectIncoming,
			emptyMessage:   g.EmptyMessage,
			collapsed:      g.Collapsed,
			headerActions:  g.HeaderActions,
		})
		itemGroupTitles = append(itemGroupTitles, g.Title)

		for _, it := range g.Items {
			if it.ID == "" || strings.ContainsRune(it.ID, 0) {
				valid = false
			} else if _, dup := seen[it.ID]; dup {
				valid = false
			}
			seen[it.ID] = struct{}{}
			fullSnap = append(fullSnap, it.ID)
			if !g.Collapsed {
				rows = append(rows, it)
				headers = append(headers, nil)
				itemGroupTitles = append(itemGroupTitles, g.Title)
			}
		}
	}
	return rows, headers, itemGroupTitles, fullSnap, valid
}

func groupIntent(groups []Group, rows []Item, from, to int, canMove func(GroupMove) bool) (GroupMove, bool) {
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
	if canMove != nil && !canMove(m) {
		return GroupMove{}, false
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
	_, _, _, _, valid := groupRows(groups)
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

// MoveToGroup returns a copied group/item slice with the item matching id moved
// into targetGroupID at index toIndex. Passing a negative toIndex or an index
// past the target group's end appends the item to the target group. Missing
// IDs, disabled items, or RejectIncoming destinations return unchanged copied
// slices.
func MoveToGroup(groups []Group, id, targetGroupID string, toIndex int) []Group {
	fromGroup, fromIdx := "", -1
	targetLen := -1
	for _, g := range groups {
		if g.ID == targetGroupID {
			targetLen = len(g.Items)
		}
		for i, it := range g.Items {
			if it.ID == id {
				fromGroup = g.ID
				fromIdx = i
			}
		}
	}
	if fromGroup == "" || fromIdx < 0 || targetLen < 0 {
		out := slices.Clone(groups)
		for i := range out {
			out[i].Items = slices.Clone(out[i].Items)
		}
		return out
	}
	to := toIndex
	if fromGroup == targetGroupID {
		if to < 0 || to >= targetLen {
			to = max(0, targetLen-1)
		}
		if to == fromIdx {
			out := slices.Clone(groups)
			for i := range out {
				out[i].Items = slices.Clone(out[i].Items)
			}
			return out
		}
	} else if to < 0 || to > targetLen {
		to = targetLen
	}
	return ApplyGroupMove(groups, GroupMove{
		ID:        id,
		FromGroup: fromGroup,
		ToGroup:   targetGroupID,
		From:      fromIdx,
		To:        to,
	})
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
