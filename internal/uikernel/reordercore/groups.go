package reordercore

import (
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// FlatRow describes one visible slot in a flattened grouped list, either a
// non-draggable group header or a visible item inside an expanded group.
type FlatRow struct {
	IsHeader bool
	GroupIdx int
	ItemIdx  int
	ID       string
	Disabled bool
}

// GroupLayout holds the flattened visible rows, per-group metadata, header
// lookup table, and full visibility-including-collapsed identity snapshot for
// one build of a grouped reorderable list.
type GroupLayout struct {
	Groups       []GroupMeta
	Rows         []FlatRow
	HeadAt       []int
	FullSnapshot []string
	TotalVisible int
}

// IsHeader reports whether flat row i is a group header.
func (l *GroupLayout) IsHeader(i int) bool {
	return l != nil && i >= 0 && i < len(l.Rows) && l.Rows[i].IsHeader
}

// GroupTitle returns the title of the owning group for flat row i, or "" when
// out of range.
func (l *GroupLayout) GroupTitle(i int) string {
	if l == nil || i < 0 || i >= len(l.HeadAt) {
		return ""
	}
	head := l.HeadAt[i]
	if head < 0 || head >= len(l.Rows) {
		return ""
	}
	gi := l.Rows[head].GroupIdx
	if gi < 0 || gi >= len(l.Groups) {
		return ""
	}
	return l.Groups[gi].Title
}

func matchPrefixed(existing, prefix, id string) string {
	if rest, ok := strings.CutPrefix(existing, prefix); ok && rest == id {
		return existing
	}
	return prefix + id
}

func shouldShrinkCap(capacity, needed int) bool {
	return needed == 0 || (capacity > maxRetainedEntries && capacity > needed*4)
}

// BuildGroupLayout flattens groups into visible header/item rows and captures
// the full snapshot (including collapsed groups and hidden item IDs) so mid-drag
// mutations of hidden groups invalidate active gestures. When dst is non-nil,
// its Groups, Rows, HeadAt, and FullSnapshot backing slices are reused across
// frames (shrinking oversized capacity once demand drops well below the
// high-water threshold) and any shrunk tail elements are cleared; callers that
// persist a gesture snapshot must clone FullSnapshot.
func BuildGroupLayout(dst *GroupLayout, groups GroupList) *GroupLayout {
	if dst == nil {
		dst = &GroupLayout{}
	}
	gCount := 0
	if groups != nil {
		gCount = max(0, groups.GroupCount())
	}
	capRows := gCount
	capSnap := gCount
	for gi := range gCount {
		gm := groups.GroupMeta(gi)
		itemCount := max(0, gm.ItemCount)
		capSnap += itemCount
		if !gm.Collapsed {
			capRows += itemCount
		}
	}

	oldGroups := dst.Groups
	reusedGroups := cap(oldGroups) >= gCount && !shouldShrinkCap(cap(oldGroups), gCount)
	if !reusedGroups {
		if gCount == 0 {
			dst.Groups = nil
		} else {
			dst.Groups = make([]GroupMeta, gCount)
		}
	} else {
		dst.Groups = oldGroups[:gCount]
	}

	oldRows := dst.Rows
	reusedRows := cap(oldRows) >= capRows && !shouldShrinkCap(cap(oldRows), capRows)
	if !reusedRows {
		if capRows == 0 {
			dst.Rows = nil
		} else {
			dst.Rows = make([]FlatRow, 0, capRows)
		}
	} else {
		dst.Rows = oldRows[:0]
	}

	if cap(dst.HeadAt) < capRows || shouldShrinkCap(cap(dst.HeadAt), capRows) {
		if capRows == 0 {
			dst.HeadAt = nil
		} else {
			dst.HeadAt = make([]int, 0, capRows)
		}
	} else {
		dst.HeadAt = dst.HeadAt[:0]
	}

	oldSnap := dst.FullSnapshot
	reusedSnap := cap(oldSnap) >= capSnap && !shouldShrinkCap(cap(oldSnap), capSnap)
	if !reusedSnap {
		if capSnap == 0 {
			dst.FullSnapshot = nil
		} else {
			dst.FullSnapshot = make([]string, 0, capSnap)
		}
	} else {
		dst.FullSnapshot = oldSnap[:0]
	}

	for gi := range gCount {
		gm := groups.GroupMeta(gi)
		gm.ItemCount = max(0, gm.ItemCount)
		dst.Groups[gi] = gm

		snapTag := GroupSnapshotTag(gm.Collapsed)
		snapIdx := len(dst.FullSnapshot)
		existingSnap := ""
		if snapIdx < len(oldSnap) {
			existingSnap = oldSnap[snapIdx]
		}
		dst.FullSnapshot = append(dst.FullSnapshot, matchPrefixed(existingSnap, snapTag, gm.ID))

		headIdx := len(dst.Rows)
		existingRowID := ""
		if headIdx < len(oldRows) {
			existingRowID = oldRows[headIdx].ID
		}
		dst.Rows = append(dst.Rows, FlatRow{
			IsHeader: true,
			GroupIdx: gi,
			ItemIdx:  -1,
			ID:       matchPrefixed(existingRowID, "\x00group:", gm.ID),
			Disabled: true,
		})
		dst.HeadAt = append(dst.HeadAt, headIdx)

		for ii := range gm.ItemCount {
			im := groups.GroupItemMeta(gi, ii)
			dst.FullSnapshot = append(dst.FullSnapshot, im.ID)
			if !gm.Collapsed {
				dst.Rows = append(dst.Rows, FlatRow{
					IsHeader: false,
					GroupIdx: gi,
					ItemIdx:  ii,
					ID:       im.ID,
					Disabled: im.Disabled,
				})
				dst.HeadAt = append(dst.HeadAt, headIdx)
			}
		}
	}

	if reusedGroups && len(dst.Groups) < len(oldGroups) {
		clear(oldGroups[len(dst.Groups):])
	}
	if reusedRows && len(dst.Rows) < len(oldRows) {
		clear(oldRows[len(dst.Rows):])
	}
	if reusedSnap && len(dst.FullSnapshot) < len(oldSnap) {
		clear(oldSnap[len(dst.FullSnapshot):])
	}
	dst.TotalVisible = len(dst.Rows) - gCount
	return dst
}

// ValidGroupIDs reports whether every group ID is non-empty and unique and
// every item ID across all groups (including collapsed groups) is non-empty,
// unique, and free of NUL bytes. Group IDs and item IDs use separate
// namespaces. The caller may pass a reusable map for seen; ValidGroupIDs clears
// it before returning.
func ValidGroupIDs(groups GroupList, seen map[string]bool) bool {
	if seen != nil {
		clear(seen)
	}
	if groups == nil {
		return true
	}
	gCount := groups.GroupCount()
	if gCount < 0 {
		return false
	}
	if seen == nil {
		count := gCount
		for gi := range gCount {
			n := groups.GroupMeta(gi).ItemCount
			if n < 0 {
				return false
			}
			count = max(count, n)
		}
		seen = make(map[string]bool, count)
	}
	defer clear(seen)

	for gi := range gCount {
		gm := groups.GroupMeta(gi)
		if gm.ItemCount < 0 || gm.ID == "" || seen[gm.ID] {
			return false
		}
		seen[gm.ID] = true
	}
	clear(seen)
	for gi := range gCount {
		n := groups.GroupMeta(gi).ItemCount
		for ii := range n {
			id := groups.GroupItemMeta(gi, ii).ID
			if id == "" || strings.ContainsRune(id, 0) || seen[id] {
				return false
			}
			seen[id] = true
		}
	}
	return true
}

// GroupSnapshotTag returns the sentinel prefix encoding collapsed state inside
// a grouped gesture snapshot.
func GroupSnapshotTag(collapsed bool) string {
	if collapsed {
		return "\x00closed:"
	}
	return "\x00open:"
}

// GroupsMatchSnapshot checks in place (zero allocations) whether groups matches
// snapshot element-for-element, including collapsed state and hidden items.
func GroupsMatchSnapshot(groups GroupList, snapshot []string) bool {
	if groups == nil {
		return len(snapshot) == 0
	}
	gCount := groups.GroupCount()
	if gCount < 0 {
		return false
	}
	for gi := range gCount {
		gm := groups.GroupMeta(gi)
		if gm.ItemCount < 0 {
			return false
		}
		end := 1 + gm.ItemCount
		if end > len(snapshot) {
			return false
		}
		id, ok := strings.CutPrefix(snapshot[0], GroupSnapshotTag(gm.Collapsed))
		if !ok || id != gm.ID {
			return false
		}
		for ii := range gm.ItemCount {
			if snapshot[1+ii] != groups.GroupItemMeta(gi, ii).ID {
				return false
			}
		}
		snapshot = snapshot[end:]
	}
	return len(snapshot) == 0
}

// NormalizeTarget maps dragging upward onto the top header (slot 0) or onto
// any collapsed/empty group header to entering that group (header+1), while
// preserving an insertion band above a non-leading empty or collapsed header
// so callers can still append to the preceding group when dragTop sits clearly
// above that header. Passing nil slots unconditionally enters the header group.
func (l *GroupLayout) NormalizeTarget(slots []RowSlot, from, rawSlot int, dragTop float32) int {
	if l == nil || rawSlot < 0 || rawSlot >= len(l.Rows) || rawSlot == from {
		return rawSlot
	}
	if rawSlot == 0 && from > 0 && len(l.Rows) > 1 {
		return 1
	}
	if rawSlot < from && l.Rows[rawSlot].IsHeader {
		g := l.Groups[l.Rows[rawSlot].GroupIdx]
		if g.Collapsed || g.ItemCount == 0 {
			if rawSlot+1 < len(l.Rows) {
				if len(slots) == len(l.Rows) && rawSlot > 0 && kernelbase.IsFinite32(dragTop) {
					prevY := slots[rawSlot-1].Y
					hdrY := slots[rawSlot].Y
					if kernelbase.IsFinite32(prevY) && kernelbase.IsFinite32(hdrY) && hdrY > prevY {
						midPrev := (prevY + hdrY) * 0.5
						splitY := (midPrev + hdrY) * 0.5
						if dragTop < splitY {
							return rawSlot
						}
					}
				}
				return rawSlot + 1
			}
		}
	}
	return rawSlot
}

// GroupLandingEdge returns the flat slot index that owns the insertion gap for
// moving an item from flat slot from to flat slot to. Moving down inserts
// after the destination; moving up inserts before it so the preceding slot
// (including an empty or collapsed header) owns the gap.
func GroupLandingEdge(from, to int) int {
	if from > to {
		return to - 1
	}
	return to
}

// Location returns the visual slot index and the owning original header slot
// index for flat row row under an optional active preview (from -> to).
func (l *GroupLayout) Location(row int, preview bool, from, to int) (slot, head int) {
	if l == nil || row < 0 || row >= len(l.Rows) {
		return 0, 0
	}
	slot = PreviewOrdinal(row, preview, from, to) - 1
	ref := row
	if preview && row == from {
		ref = GroupLandingEdge(from, to)
	}
	if ref < 0 || ref >= len(l.HeadAt) {
		return slot, 0
	}
	return slot, l.HeadAt[ref]
}

// Position returns the 1-based item position across visible non-header items
// and the total count of visible items for flat row i.
func (l *GroupLayout) Position(i int, preview bool, from, to int) (position, total int) {
	if l == nil {
		return 0, 0
	}
	if i < 0 || i >= len(l.Rows) || l.Rows[i].IsHeader {
		return 0, l.TotalVisible
	}
	slot, head := l.Location(i, preview, from, to)
	// Exclude all preceding headers from the 1-based item position.
	return slot - l.Rows[head].GroupIdx, l.TotalVisible
}

// Ordinal returns the 1-based per-group ordinal for flat row i under an
// optional active preview, or 0 for header rows.
func (l *GroupLayout) Ordinal(i int, preview bool, from, to int) int {
	if l == nil || i < 0 || i >= len(l.Rows) {
		return i + 1
	}
	if l.Rows[i].IsHeader {
		return 0
	}
	slot, head := l.Location(i, preview, from, to)
	visualHead := PreviewOrdinal(head, preview, from, to) - 1
	return slot - visualHead
}

// GroupIDAt returns the owning group ID for visual slot slot under an optional
// active preview (from -> to), or "" when out of range.
func (l *GroupLayout) GroupIDAt(slot int, previewActive bool, from, to int) string {
	if l == nil || slot < 0 || slot >= len(l.Rows) {
		return ""
	}
	if previewActive {
		if slot == to {
			slot = GroupLandingEdge(from, to)
			if slot < 0 || slot >= len(l.Rows) {
				return ""
			}
		} else {
			slot = kernelbase.MovedSourceIndex(slot, from, to)
			if slot < 0 || slot >= len(l.Rows) {
				return ""
			}
		}
	}
	head := l.HeadAt[slot]
	return l.Groups[l.Rows[head].GroupIdx].ID
}

// ActiveGroupHighlights resolves the source, accepting target, and disallowed
// group IDs highlighted in headers during an active grouped drag preview.
func (l *GroupLayout) ActiveGroupHighlights(visActive bool, visFrom, visTo int, disallowedTarget bool, disallowedSlot int) (sourceGroupID, targetGroupID, disallowedGroupID string) {
	if l == nil || !visActive {
		return "", "", ""
	}
	sourceGroupID = l.GroupIDAt(visFrom, false, visFrom, visTo)
	if disallowedTarget && disallowedSlot >= 0 {
		disallowedGroupID = l.GroupIDAt(disallowedSlot, true, visFrom, disallowedSlot)
	} else {
		targetGroupID = l.GroupIDAt(visTo, true, visFrom, visTo)
	}
	return sourceGroupID, targetGroupID, disallowedGroupID
}

// GroupIntentLive translates a flat-row move (from -> to) into a validated
// GroupMove, re-checking live group/item permissions from live without copying
// host slices.
func GroupIntentLive(l *GroupLayout, live GroupList, from, to int, canMove func(GroupMove) bool) (GroupMove, bool) {
	if l == nil || live == nil || from <= 0 || from >= len(l.Rows) || to <= 0 || to >= len(l.Rows) || from == to || l.Rows[from].IsHeader {
		return GroupMove{}, false
	}
	edge := GroupLandingEdge(from, to)
	if edge < 0 || edge >= len(l.HeadAt) {
		return GroupMove{}, false
	}
	sourceHead, targetHead := l.HeadAt[from], l.HeadAt[edge]
	srcIdx := l.Rows[sourceHead].GroupIdx
	dstIdx := l.Rows[targetHead].GroupIdx
	gCount := live.GroupCount()
	if srcIdx < 0 || srcIdx >= gCount || dstIdx < 0 || dstIdx >= gCount {
		return GroupMove{}, false
	}
	src := live.GroupMeta(srcIdx)
	dst := live.GroupMeta(dstIdx)
	if src.ID != l.Groups[srcIdx].ID || dst.ID != l.Groups[dstIdx].ID || src.Collapsed || dst.Collapsed != l.Groups[dstIdx].Collapsed {
		return GroupMove{}, false
	}
	index := from - sourceHead - 1
	if index < 0 || index >= src.ItemCount || (srcIdx != dstIdx && dst.RejectIncoming) {
		return GroupMove{}, false
	}
	item := live.GroupItemMeta(srcIdx, index)
	if item.Disabled || item.ID != l.Rows[from].ID {
		return GroupMove{}, false
	}
	dest := edge - targetHead
	if srcIdx == dstIdx && from <= edge {
		dest--
	}
	if srcIdx == dstIdx && index == dest {
		return GroupMove{}, false
	}
	limit := dst.ItemCount
	if srcIdx == dstIdx {
		limit--
	}
	if dest < 0 || dest > limit {
		return GroupMove{}, false
	}
	m := GroupMove{ID: item.ID, FromGroup: src.ID, From: index, ToGroup: dst.ID, To: dest}
	if canMove != nil && !canMove(m) {
		return GroupMove{}, false
	}
	return m, true
}

// BuildStructuralMovable computes per-flat-row structural movability (ignoring
// custom CanMove) into dst: headers are non-movable, and an item in an expanded
// group is structurally movable iff its group has >1 item or another group
// accepts incoming transfers.
func (l *GroupLayout) BuildStructuralMovable(dst []bool) []bool {
	if l == nil {
		return nil
	}
	n := len(l.Rows)
	if cap(dst) < n {
		dst = make([]bool, n)
	} else {
		dst = dst[:n]
		clear(dst)
	}
	accepting := 0
	for _, g := range l.Groups {
		if !g.RejectIncoming {
			accepting++
		}
	}
	row := 0
	for _, g := range l.Groups {
		row++ // Header
		if g.Collapsed {
			continue
		}
		otherReceivers := accepting
		if !g.RejectIncoming {
			otherReceivers--
		}
		movable := g.ItemCount > 1 || otherReceivers > 0
		for range g.ItemCount {
			if row < n {
				dst[row] = movable
			}
			row++
		}
	}
	return dst
}

// GroupMovePlan identifies the validated source and destination group/item
// indices for applying a GroupMove to host-owned slices.
type GroupMovePlan struct {
	FromGroupIdx int
	ToGroupIdx   int
	FromIdx      int
	ToIdx        int
}

// ResolveGroupMove validates group/item identity rules and move constraints
// for m against groups, returning the concrete slice indices when legal.
func ResolveGroupMove(groups GroupList, m GroupMove, seen map[string]bool) (GroupMovePlan, bool) {
	if groups == nil || !ValidGroupIDs(groups, seen) {
		return GroupMovePlan{}, false
	}
	gCount := groups.GroupCount()
	a, b := -1, -1
	for gi := range gCount {
		id := groups.GroupMeta(gi).ID
		if id == m.FromGroup {
			a = gi
		}
		if id == m.ToGroup {
			b = gi
		}
	}
	if a < 0 || b < 0 || m.From < 0 || m.To < 0 || (a == b && m.From == m.To) {
		return GroupMovePlan{}, false
	}
	srcMeta := groups.GroupMeta(a)
	dstMeta := groups.GroupMeta(b)
	if m.From >= srcMeta.ItemCount {
		return GroupMovePlan{}, false
	}
	item := groups.GroupItemMeta(a, m.From)
	limit := dstMeta.ItemCount
	if a == b {
		limit--
	}
	if item.ID != m.ID || item.Disabled || m.To > limit || (a != b && dstMeta.RejectIncoming) {
		return GroupMovePlan{}, false
	}
	return GroupMovePlan{
		FromGroupIdx: a,
		ToGroupIdx:   b,
		FromIdx:      m.From,
		ToIdx:        m.To,
	}, true
}

// ResolveMoveToGroup resolves a target-group convenience move (clamping
// negative or past-end toIndex to append) into a validated GroupMovePlan.
func ResolveMoveToGroup(groups GroupList, id, targetGroupID string, toIndex int, seen map[string]bool) (GroupMovePlan, bool) {
	if groups == nil {
		return GroupMovePlan{}, false
	}
	gCount := groups.GroupCount()
	fromGroup, fromIdx := "", -1
	targetLen := -1
	for gi := range gCount {
		gm := groups.GroupMeta(gi)
		if gm.ID == targetGroupID {
			targetLen = gm.ItemCount
		}
		for ii := range gm.ItemCount {
			if groups.GroupItemMeta(gi, ii).ID == id {
				fromGroup = gm.ID
				fromIdx = ii
			}
		}
	}
	if fromGroup == "" || fromIdx < 0 || targetLen < 0 {
		return GroupMovePlan{}, false
	}
	to := toIndex
	if fromGroup == targetGroupID {
		if to < 0 || to >= targetLen {
			to = max(0, targetLen-1)
		}
		if to == fromIdx {
			return GroupMovePlan{}, false
		}
	} else if to < 0 || to > targetLen {
		to = targetLen
	}
	return ResolveGroupMove(groups, GroupMove{
		ID:        id,
		FromGroup: fromGroup,
		ToGroup:   targetGroupID,
		From:      fromIdx,
		To:        to,
	}, seen)
}
