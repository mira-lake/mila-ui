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
	groupIndex     int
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
	items, headers, fullSnap := groupRows(groups)
	opts := o.List
	opts.HideNumbers = !o.ShowNumbers
	opts.CanMove = nil

	config := listConfig{
		grouped:          true,
		headers:          headers,
		sourceGroups:     groups,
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
		if rawSlot < from {
			if hdr := headers[rawSlot]; hdr != nil && (hdr.collapsed || hdr.count == 0) {
				if rawSlot+1 < len(items) {
					return rawSlot + 1
				}
			}
		}
		return rawSlot
	}

	slots := groupMoveSlots{rows: items, headers: headers, groups: groups, canMove: o.CanMove}
	config.groupTitle = func(i int) string { return headers[slots.head(i)].title }
	total := len(items) - len(groups)
	// Awaiting host adoption is not a second preview of the adopted sequence.
	previewing, from, to := previewVisualOrder(&state.drag, len(items))
	snapshot := state.drag.startSnapshot
	if p := state.drag.commit; p != nil {
		snapshot = p.snapshot
	}
	previewing = previewing && slices.Equal(snapshot, fullSnap)
	config.position = func(i int) (int, int) {
		if i < 0 || i >= len(items) || headers[i] != nil {
			return 0, total
		}
		slot, head := slots.location(i, previewing, from, to)
		// Exclude all preceding headers from the one-based item position.
		return slot - headers[head].groupIndex, total
	}
	if o.ShowNumbers {
		config.ordinal = func(i int) int {
			if i < 0 || i >= len(items) {
				return i + 1
			}
			if headers[i] != nil {
				return 0
			}
			slot, head := slots.location(i, previewing, from, to)
			visualHead := previewOrdinal(head, previewing, from, to) - 1
			return slot - visualHead
		}
	}

	config.groupIDAt = func(slot int, previewActive bool, from, to int) string {
		if slot < 0 || slot >= len(items) {
			return ""
		}
		if previewActive {
			if slot == to {
				slot = groupLandingEdge(from, to)
				if slot < 0 {
					return ""
				}
			} else {
				slot = movedRowIndex(slot, from, to)
			}
		}
		return headers[slots.head(slot)].id
	}

	accepting := 0
	for _, g := range groups {
		if !g.RejectIncoming {
			accepting++
		}
	}
	opts.OnReorder = nil
	if onMove := o.OnMove; onMove != nil && state.validGroupIDs(groups, len(fullSnap)) {
		config.movable = make([]bool, len(items))
		row := 0
		for _, group := range groups {
			row++ // Header
			if group.Collapsed {
				continue
			}
			otherReceivers := accepting
			if !group.RejectIncoming {
				otherReceivers--
			}
			for range group.Items {
				config.movable[row] = len(group.Items) > 1 || otherReceivers > 0
				row++
			}
		}
		if o.CanMove != nil {
			config.canStart = func(i int) bool { return hasAnyAllowedSlot(i, len(items), slots.allowed) }
		}
		config.allowMove = slots.allowed
		opts.OnReorder = func(m Move) {
			state.deliverGroupMove(&slots, m, onMove)
		}
	}
	return renderList(c, state, items, opts, config)
}

// Reuse validation storage across builds. No policy result is retained.
func (s *State) validGroupIDs(groups []Group, count int) bool {
	if s.groupSeen == nil {
		s.groupSeen = make(map[string]bool, count)
	}
	valid := validGroupIDs(groups, s.groupSeen)
	clear(s.groupSeen)
	return valid
}

func validGroupIDs(groups []Group, seen map[string]bool) bool {
	for _, g := range groups {
		if g.ID == "" || seen[g.ID] {
			return false
		}
		seen[g.ID] = true
	}
	clear(seen)
	for _, g := range groups {
		for i := range g.Items {
			id := g.Items[i].ID
			if id == "" || strings.ContainsRune(id, 0) || seen[id] {
				return false
			}
			seen[id] = true
		}
	}
	return true
}

func groupRows(groups []Group) ([]Item, []*groupHeaderMeta, []string) {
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
	fullSnap := make([]string, 0, capSnap)
	meta := make([]groupHeaderMeta, len(groups))
	for groupIndex, g := range groups {
		fullSnap = append(fullSnap, groupSnapshotTag(g.Collapsed)+g.ID)

		headingLabel := fmt.Sprintf("%s · %d", g.Title, len(g.Items))
		rows = append(rows, Item{ID: "\x00group:" + g.ID, Title: headingLabel, Disabled: true})
		meta[groupIndex] = groupHeaderMeta{
			groupIndex:     groupIndex,
			id:             g.ID,
			title:          g.Title,
			description:    g.Description,
			icon:           g.Icon,
			count:          len(g.Items),
			rejectIncoming: g.RejectIncoming,
			emptyMessage:   g.EmptyMessage,
			collapsed:      g.Collapsed,
			headerActions:  g.HeaderActions,
		}
		headers = append(headers, &meta[groupIndex])

		for _, it := range g.Items {
			fullSnap = append(fullSnap, it.ID)
			if !g.Collapsed {
				rows = append(rows, it)
				headers = append(headers, nil)
			}
		}
	}
	return rows, headers, fullSnap
}

func groupSnapshotTag(collapsed bool) string {
	if collapsed {
		return "\x00closed:"
	}
	return "\x00open:"
}

func groupsMatchSnapshot(groups []Group, snapshot []string) bool {
	for _, g := range groups {
		end := 1 + len(g.Items)
		if end > len(snapshot) {
			return false
		}
		id, ok := strings.CutPrefix(snapshot[0], groupSnapshotTag(g.Collapsed))
		if !ok || id != g.ID || !equalIDs(snapshot[1:end], g.Items) {
			return false
		}
		snapshot = snapshot[end:]
	}
	return len(snapshot) == 0
}

type groupMoveSlots struct {
	rows    []Item
	headers []*groupHeaderMeta
	groups  []Group
	headAt  []int
	canMove func(GroupMove) bool
}

// The first row or move query indexes the visible slots. The same table
// supplies row ordinals and both endpoints of every candidate move.
func (s *groupMoveSlots) head(slot int) int {
	if s.headAt == nil {
		s.headAt = make([]int, len(s.rows))
		head := 0
		for i, h := range s.headers {
			if h != nil {
				head = i
			}
			s.headAt[i] = head
		}
	}
	return s.headAt[slot]
}

func (s *groupMoveSlots) allowed(from, to int) bool {
	_, ok := s.intent(from, to)
	return ok
}

// location returns the row's visual slot and the original header above it.
func (s *groupMoveSlots) location(row int, preview bool, from, to int) (slot, head int) {
	slot = previewOrdinal(row, preview, from, to) - 1
	if preview && row == from {
		row = groupLandingEdge(from, to)
	}
	return slot, s.head(row)
}

func groupLandingEdge(from, to int) int {
	// Moving down inserts after the original destination; moving up inserts
	// before it. The preceding slot owns the gap, including an empty header.
	if from > to {
		return to - 1
	}
	return to
}

func (s *groupMoveSlots) intent(from, to int) (GroupMove, bool) {
	if from <= 0 || from >= len(s.rows) || to <= 0 || to >= len(s.rows) || from == to || s.headers[from] != nil {
		return GroupMove{}, false
	}
	edge := groupLandingEdge(from, to)
	sourceHead, targetHead := s.head(from), s.head(edge)
	src := &s.groups[s.headers[sourceHead].groupIndex]
	dst := &s.groups[s.headers[targetHead].groupIndex]
	index := from - sourceHead - 1
	if index >= len(src.Items) || src != dst && dst.RejectIncoming {
		return GroupMove{}, false
	}
	item := &src.Items[index]
	if item.Disabled || item.ID != s.rows[from].ID {
		return GroupMove{}, false
	}
	dest := edge - targetHead
	if src == dst && from <= edge {
		dest--
	}
	if src == dst && index == dest {
		return GroupMove{}, false
	}
	m := GroupMove{ID: item.ID, FromGroup: src.ID, From: index, ToGroup: dst.ID, To: dest}
	if s.canMove != nil && !s.canMove(m) {
		return GroupMove{}, false
	}
	return m, true
}

// ApplyGroupMove returns a copied group/item slice with a valid move applied.
// Invalid or stale intents return unchanged copied slices. Item values and
// callback closures are shallow-copied; host-owned objects remain authoritative.
func ApplyGroupMove(groups []Group, m GroupMove) []Group {
	out := cloneGroups(groups)
	count := 0
	for i := range groups {
		count += len(groups[i].Items)
	}
	if !validGroupIDs(groups, make(map[string]bool, max(len(groups), count))) {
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
		return cloneGroups(groups)
	}
	to := toIndex
	if fromGroup == targetGroupID {
		if to < 0 || to >= targetLen {
			to = max(0, targetLen-1)
		}
		if to == fromIdx {
			return cloneGroups(groups)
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

func cloneGroups(groups []Group) []Group {
	out := slices.Clone(groups)
	for i := range out {
		out[i].Items = slices.Clone(out[i].Items)
	}
	return out
}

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
