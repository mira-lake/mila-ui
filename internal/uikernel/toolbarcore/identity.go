package toolbarcore

import (
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// smallTrackLimit uses an inline stack-resident array before promoting to a
	// map so small toolbars avoid heap allocations while large toolbars stay O(N).
	smallTrackLimit = 16
	// maxRetainedTrackEntries caps map capacity retained across resets so a
	// single oversized toolbar or submenu never pins a large backing table.
	maxRetainedTrackEntries = 256
)

// ItemKey identifies an inline item. Use a stable, unique ID for edits.
// Anonymous items and later occurrences of an ID also depend on slot and label.
type ItemKey struct {
	HostGen uint64
	ID      string
	// Slot (1-based) and Label disambiguate unnamed or repeated commands.
	Slot  int
	Label string
}

// ElementKey returns an injective element key string for an inline item.
// Explicit unique IDs ("item:" / "itemg:") and slot-disambiguated keys
// ("items:") occupy mutually disjoint prefixes so an ID like "#2:x" can never
// collide with an unnamed item labeled "x" in slot 2.
func (k ItemKey) ElementKey() string {
	switch {
	case k.HostGen == 0 && k.Slot == 0:
		return "item:" + k.ID
	case k.Slot == 0:
		return "itemg:" + strconv.FormatUint(k.HostGen, 10) + ":" + k.ID
	default:
		return "items:" + strconv.FormatUint(k.HostGen, 10) + ":" + strconv.Itoa(k.Slot) + ":" + strconv.Itoa(len(k.ID)) + ":" + k.ID + ":" + k.Label
	}
}

// InlineItemKey constructs the stable inline ItemKey for the item at 0-based
// flatIdx given its first-occurrence 1-based slot from SlotIndex.
func InlineItemKey(hostGen uint64, id, label string, flatIdx, firstSlot int) ItemKey {
	key := ItemKey{HostGen: hostGen, ID: id}
	if id == "" || firstSlot != flatIdx+1 {
		key.Slot, key.Label = flatIdx+1, label
	}
	return key
}

// MoreElementKey returns the deterministic element key for the More trigger
// scoped to hostGen so host replacement cancels any in-flight press or popup.
func MoreElementKey(hostGen uint64) string {
	if hostGen == 0 {
		return "more"
	}
	return "more:" + strconv.FormatUint(hostGen, 10)
}

// ScopedKey formats a prefixed key for inline group dividers.
func ScopedKey(prefix, id string, seq int) string {
	return prefix + ":" + id + "#" + strconv.Itoa(seq)
}

// IdentityKey pairs an ID with its occurrence. Equal IDs must retain
// their relative order for live resolution across reorders.
type IdentityKey = kernelbase.IdentityKey

// OccurrenceTracker assigns 1-based IdentityKeys in O(1) amortized time.
// Small collections stay allocation-free in an inline array; larger ones
// promote to a map cleared on Reset (releasing all host strings) and dropped
// if peak cardinality exceeds 256 entries.
type OccurrenceTracker = kernelbase.OccurrenceTracker

func hasScopedPrefix(id, prefix string) bool {
	return strings.HasPrefix(id, prefix) && len(id) > len(prefix) && id[len(prefix)] == ':'
}

// EncodeScopedKey maps IdentityKeys injectively within a fixed prefix to a widget
// key. Non-empty unique IDs that do not collide with prefix+":" or any inline
// ItemKey element-key prefix return k.ID directly with zero allocations;
// duplicate, empty, or prefix-colliding IDs receive prefix+":"+occ+":"+ID.
func EncodeScopedKey(prefix string, k IdentityKey) string {
	if k.Occurrence == 1 && k.ID != "" &&
		!hasScopedPrefix(k.ID, prefix) &&
		!hasScopedPrefix(k.ID, "item") &&
		!hasScopedPrefix(k.ID, "itemg") &&
		!hasScopedPrefix(k.ID, "items") {
		return k.ID
	}
	return prefix + ":" + strconv.Itoa(k.Occurrence) + ":" + k.ID
}

type slotEntry struct {
	id  string
	val int
}

// SlotIndex records each visible or focused ID's first 1-based source slot,
// including any predecessor folded into More. Other folded IDs need no storage.
type SlotIndex struct {
	small    [smallTrackLimit]slotEntry
	smallLen int
	overflow map[string]int
}

// IndexInlineSlots walks layout backwards and populates the first 1-based
// source slot for every visible or focused ID (plus any earlier folded duplicate
// so a kept trailing duplicate retains its disambiguated key across folding).
func (s *SlotIndex) IndexInlineSlots(layout *Layout, focusID string, idAt func(groupIdx, itemIdx int) string) {
	s.Reset()
	if layout == nil || idAt == nil || len(layout.items) == 0 {
		return
	}
	for gi := layout.GroupCount() - 1; gi >= 0; gi-- {
		g := layout.Group(gi)
		for ii := g.Count - 1; ii >= 0; ii-- {
			flatIdx := g.Start + ii
			id := idAt(gi, ii)
			if id == "" {
				continue
			}
			if layout.Item(flatIdx).Kept || id == focusID || s.FirstSlot(id) != 0 {
				s.set(id, flatIdx+1)
			}
		}
	}
}

// FirstSlot returns the recorded 1-based first slot for id, or 0 if absent.
func (s *SlotIndex) FirstSlot(id string) int {
	if s.overflow != nil {
		return s.overflow[id]
	}
	for i := range s.smallLen {
		if s.small[i].id == id {
			return s.small[i].val
		}
	}
	return 0
}

func (s *SlotIndex) set(id string, slot int) {
	if s.overflow == nil {
		for i := range s.smallLen {
			if s.small[i].id == id {
				s.small[i].val = slot
				return
			}
		}
		if s.smallLen < smallTrackLimit {
			s.small[s.smallLen] = slotEntry{id: id, val: slot}
			s.smallLen++
			return
		}
		s.overflow = make(map[string]int, smallTrackLimit*2)
		for i := range s.smallLen {
			s.overflow[s.small[i].id] = s.small[i].val
		}
		clear(s.small[:s.smallLen])
		s.smallLen = 0
	}
	s.overflow[id] = slot
}

// Reset releases all host ID strings and drops oversized maps.
func (s *SlotIndex) Reset() {
	if s.smallLen > 0 {
		clear(s.small[:s.smallLen])
		s.smallLen = 0
	}
	if len(s.overflow) > maxRetainedTrackEntries {
		s.overflow = nil
	} else {
		clear(s.overflow)
	}
}

// MenuPathStep addresses one entry inside one group at a single submenu level
// using immutable IdentityKeys rather than mutable slice indices.
type MenuPathStep struct {
	Group IdentityKey
	Entry IdentityKey
	// BranchLabel distinguishes anonymous parents, including those with an empty label.
	BranchLabel *string
}

type menuPathNode struct {
	parent *menuPathNode
	step   MenuPathStep
	depth  int
}

// MenuPath addresses a submenu leaf or ancestor chain from its root group
// slice. Depth-1 paths live inline in root with zero heap allocations; deeper
// paths link immutable parent nodes in O(1) time per hop without sibling aliasing.
type MenuPath struct {
	root MenuPathStep
	tail *menuPathNode
}

// AppendMenuPath returns a new immutable MenuPath extending parent with step
// in O(1) time without aliasing sibling branches.
func AppendMenuPath(parent MenuPath, step MenuPathStep) MenuPath {
	if !parent.root.Group.Valid() && !parent.root.Entry.Valid() {
		return MenuPath{root: step}
	}
	depth := 1
	if parent.tail != nil {
		depth = parent.tail.depth + 1
	}
	return MenuPath{
		root: parent.root,
		tail: &menuPathNode{parent: parent.tail, step: step, depth: depth},
	}
}

// AncestorChain records active original source group slice identities along the
// current submenu traversal branch. Immutable parent links and power-of-2
// ancestor chunks let DFS unwind restore ancestor state automatically with
// zero descendant pinning so acyclic shared DAGs preserve all legal entries
// while true cycle back-edges terminate immediately even when projected slices
// are cloned.
type AncestorChain struct {
	head  any
	prev  *AncestorChain
	depth int
	chunk map[any]struct{}
	base  *AncestorChain
}

// PushAncestor returns a child AncestorChain recording key, or chain unchanged
// when key is nil.
func PushAncestor(chain *AncestorChain, key any) *AncestorChain {
	if key == nil {
		return chain
	}
	depth := 1
	if chain != nil {
		depth = chain.depth + 1
	}
	node := &AncestorChain{head: key, prev: chain, depth: depth}
	if depth&(smallTrackLimit-1) == 0 {
		span := depth & -depth
		chunk := make(map[any]struct{}, span)
		cur := node
		for range span {
			chunk[cur.head] = struct{}{}
			cur = cur.prev
		}
		node.chunk = chunk
		node.base = cur
	}
	return node
}

// HasAncestor reports whether key is already active on chain, indicating a
// cyclic back-edge.
func HasAncestor(chain *AncestorChain, key any) bool {
	if key == nil {
		return false
	}
	for cur := chain; cur != nil; {
		if cur.chunk != nil {
			if _, ok := cur.chunk[key]; ok {
				return true
			}
			cur = cur.base
			continue
		}
		if cur.head == key {
			return true
		}
		cur = cur.prev
	}
	return false
}

type branchStepEntry struct {
	groupIdx int
	rowIdx   int
	step     MenuPathStep
}

// BranchStepTable maps submenu (group, row) coordinates at one projected level
// to their precomputed immutable MenuPathStep so wide submenu searches avoid
// quadratic prefix rescans.
type BranchStepTable struct {
	entries []branchStepEntry
	cursor  int
}

// Len reports the number of submenu branches recorded at this level.
func (t *BranchStepTable) Len() int {
	return len(t.entries)
}

// Lookup returns the precomputed MenuPathStep and its 0-based branch index for
// submenu coordinate (groupIdx, rowIdx) in O(1) sequential time or O(log B)
// random access.
func (t *BranchStepTable) Lookup(groupIdx, rowIdx int) (MenuPathStep, int, bool) {
	n := len(t.entries)
	if n == 0 {
		return MenuPathStep{}, -1, false
	}
	if t.cursor < n {
		idx := t.cursor
		e := t.entries[idx]
		if e.groupIdx == groupIdx && e.rowIdx == rowIdx {
			t.cursor = idx + 1
			return e.step, idx, true
		}
	}
	lo, hi := 0, n
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		e := t.entries[mid]
		if e.groupIdx < groupIdx || (e.groupIdx == groupIdx && e.rowIdx < rowIdx) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < n && t.entries[lo].groupIdx == groupIdx && t.entries[lo].rowIdx == rowIdx {
		t.cursor = lo + 1
		return t.entries[lo].step, lo, true
	}
	return MenuPathStep{}, -1, false
}

// SubmenuLevel bridges one level of caller menu groups and entries to
// menu-path resolution and submenu projection without binding toolbarcore to UI
// types.
type SubmenuLevel interface {
	GroupCount() int
	GroupID(gi int) string
	GroupActionLabel(gi int) string
	GroupOnAction(gi int) func()
	SetGroupOnAction(gi int, fn func())
	EntryCount(gi int) int
	EntryID(gi, ei int) string
	SetEntryID(gi, ei int, id string)
	EntryDisabled(gi, ei int) bool
	SetEntryDisabled(gi, ei int, disabled bool)
	// EntryTarget returns the comparable writable binding (nil if absent)
	// and the fallback label for a leaf without a stable ID.
	EntryTarget(gi, ei int) (binding any, label string)
	// IsolateChecked removes write access from a projected copy.
	IsolateChecked(gi, ei int)
	EntryHasChildren(gi, ei int) bool
	EntryChildren(gi, ei int) SubmenuLevel
	// CloneGroups snapshots this level's groups and entries. Nested
	// children remain lazy and are copied only on expansion or search.
	CloneGroups() SubmenuLevel
}

func resolveGroupInLevel(level SubmenuLevel, target IdentityKey) int {
	if level == nil || !target.Valid() {
		return -1
	}
	gCount := level.GroupCount()
	gOcc := 0
	for gi := range gCount {
		if level.GroupID(gi) != target.ID {
			continue
		}
		gOcc++
		if gOcc == target.Occurrence {
			return gi
		}
	}
	return -1
}

func resolveStepInLevel(level SubmenuLevel, step MenuPathStep) (gi, ei int) {
	if level == nil || !step.Entry.Valid() {
		return -1, -1
	}
	gi = resolveGroupInLevel(level, step.Group)
	if gi < 0 {
		return -1, -1
	}
	eCount := level.EntryCount(gi)
	eOcc := 0
	for i := range eCount {
		if level.EntryID(gi, i) != step.Entry.ID {
			continue
		}
		eOcc++
		if eOcc == step.Entry.Occurrence {
			if step.BranchLabel == nil {
				return gi, i
			}
			if _, label := level.EntryTarget(gi, i); label == *step.BranchLabel && level.EntryHasChildren(gi, i) {
				return gi, i
			}
			break
		}
	}
	// A moved anonymous parent can be recovered only by an unambiguous
	// label. Never reuse its old occurrence for a different branch.
	if step.BranchLabel != nil {
		match := -1
		for i := range eCount {
			if level.EntryID(gi, i) != "" || !level.EntryHasChildren(gi, i) {
				continue
			}
			if _, label := level.EntryTarget(gi, i); label == *step.BranchLabel {
				if match >= 0 {
					return -1, -1
				}
				match = i
			}
		}
		if match >= 0 {
			return gi, match
		}
	}
	return -1, -1
}

// ResolveMenuPath walks a live submenu tree along path, matching each hop by
// immutable (Group, Entry) occurrence and accumulating whether any intermediate
// ancestor is disabled. Returns (nil, -1, -1, false) if any ancestor or leaf is
// missing or an intermediate ancestor no longer has children.
func ResolveMenuPath(groups SubmenuLevel, path MenuPath) (level SubmenuLevel, groupIdx, entryIdx int, ancestorDisabled bool) {
	if groups == nil || !path.root.Group.Valid() || !path.root.Entry.Valid() {
		return nil, -1, -1, false
	}
	cur := groups
	gi, ei := resolveStepInLevel(cur, path.root)
	if gi < 0 {
		return nil, -1, -1, false
	}
	if path.tail == nil {
		return cur, gi, ei, false
	}

	var stackBuf [16]MenuPathStep
	var deep []MenuPathStep
	if path.tail.depth <= len(stackBuf) {
		deep = stackBuf[:path.tail.depth]
	} else {
		deep = make([]MenuPathStep, path.tail.depth)
	}
	for n := path.tail; n != nil; n = n.parent {
		deep[n.depth-1] = n.step
	}
	for _, step := range deep {
		if cur.EntryDisabled(gi, ei) {
			ancestorDisabled = true
		}
		children := cur.EntryChildren(gi, ei)
		if children == nil || children.GroupCount() == 0 {
			return nil, -1, -1, false
		}
		cur = children
		gi, ei = resolveStepInLevel(cur, step)
		if gi < 0 {
			return nil, -1, -1, false
		}
	}
	return cur, gi, ei, ancestorDisabled
}

func resolveGroupPath(rootGroups SubmenuLevel, ancestors MenuPath, targetGroup IdentityKey) (level SubmenuLevel, groupIdx int, ancestorDisabled bool) {
	if rootGroups == nil || !targetGroup.Valid() {
		return nil, -1, false
	}
	if !ancestors.root.Group.Valid() && !ancestors.root.Entry.Valid() {
		gi := resolveGroupInLevel(rootGroups, targetGroup)
		if gi < 0 {
			return nil, -1, false
		}
		return rootGroups, gi, false
	}
	parentLvl, pgi, pei, ancDisabled := ResolveMenuPath(rootGroups, ancestors)
	if parentLvl == nil {
		return nil, -1, false
	}
	if parentLvl.EntryDisabled(pgi, pei) {
		ancDisabled = true
	}
	children := parentLvl.EntryChildren(pgi, pei)
	if children == nil || children.GroupCount() == 0 {
		return nil, -1, false
	}
	gi := resolveGroupInLevel(children, targetGroup)
	if gi < 0 {
		return nil, -1, false
	}
	return children, gi, ancDisabled
}

func canDispatchGroupAction(ancestorDisabled, hasActionLabel, hasOnAction bool) bool {
	return !ancestorDisabled && hasActionLabel && hasOnAction
}

// ProjectSubmenuLevel projects one submenu level identified by levelID so
// checkable rows flip display copies until host validation succeeds,
// group-header actions enforce live epoch and source validation, and all
// leaves inside any cloned level carry immutable MenuPaths so clearing or
// mutating sibling groups is rejected on dispatch. Unmodified levels share
// the original slices with zero clones and zero entry value copies.
func ProjectSubmenuLevel(
	proj *SubmenuActionProjection,
	levelID uint64,
	rootGroups, groups SubmenuLevel,
	prefix MenuPath,
	ancestorCloned, hasDispatch bool,
	available func() bool,
) (projected SubmenuLevel, branches BranchStepTable, levelCloned bool) {
	if proj == nil || groups == nil {
		return groups, branches, false
	}

	gCount := groups.GroupCount()
	// Pass 1: read-only inspection to avoid cloning when a level can stay uncloned.
	hasBranches := false
	hasLeaves := false
	hasGroupAction := false
	leafNeedsProjection := false
	for gi := range gCount {
		if groups.GroupActionLabel(gi) != "" && groups.GroupOnAction(gi) != nil {
			hasGroupAction = true
		}
		for i := range groups.EntryCount(gi) {
			if groups.EntryHasChildren(gi, i) {
				hasBranches = true
				continue
			}
			hasLeaves = true
			if !leafNeedsProjection {
				binding, _ := groups.EntryTarget(gi, i)
				id := groups.EntryID(gi, i)
				if binding != nil || id == "" || strings.HasPrefix(id, "\x00") || (!groups.EntryDisabled(gi, i) && !hasDispatch) {
					leafNeedsProjection = true
				}
			}
		}
	}
	levelNeedsClone := hasGroupAction || (!ancestorCloned && hasBranches) || (hasLeaves && (ancestorCloned || hasBranches || leafNeedsProjection))
	if !levelNeedsClone && !hasBranches {
		if len(proj.levels) > 0 {
			proj.pruneLevelContents(levelID)
		}
		return groups, branches, false
	}

	var grpTracker, itemTracker OccurrenceTracker
	var (
		lvlState *projectedLevelState
		gen      uint64
	)
	if levelNeedsClone {
		// Cloned level: clone the groups slice once and project all group header
		// actions and all dispatchable leaves across every sibling group so mutating
		// or clearing any group's Items or OnAction before dispatch is caught live.
		projected = groups.CloneGroups()
		proj.reconcileGen++
		gen = proj.reconcileGen
		lvlState = proj.ensureLevel(levelID)
	} else {
		projected = groups
		lvlState = proj.levelAt(levelID)
		if lvlState != nil {
			proj.reconcileGen++
			gen = proj.reconcileGen
		}
	}

	for gi := range gCount {
		gKey := grpTracker.Next(groups.GroupID(gi))
		if levelNeedsClone && groups.GroupActionLabel(gi) != "" && groups.GroupOnAction(gi) != nil {
			targetGroup := gKey
			actionLabel := groups.GroupActionLabel(gi)
			groupAncestors := prefix
			projected.SetGroupOnAction(gi, func() {
				if available != nil && !available() {
					return
				}
				liveLvl, liveGI, ancDisabled := resolveGroupPath(rootGroups, groupAncestors, targetGroup)
				if liveLvl == nil || liveLvl.GroupActionLabel(liveGI) != actionLabel || liveLvl.EntryCount(liveGI) == 0 {
					return
				}
				liveFn := liveLvl.GroupOnAction(liveGI)
				if canDispatchGroupAction(ancDisabled, liveLvl.GroupActionLabel(liveGI) != "", liveFn != nil) {
					liveFn()
				}
			})
		}

		eCount := groups.EntryCount(gi)
		itemTracker.Reset()
		for i := range eCount {
			eKey := itemTracker.Next(groups.EntryID(gi, i))
			if groups.EntryHasChildren(gi, i) {
				step := MenuPathStep{Group: gKey, Entry: eKey}
				if eKey.ID == "" {
					_, label := projected.EntryTarget(gi, i)
					step.BranchLabel = &label
				}
				if lvlState != nil && len(lvlState.slots) > 0 {
					if idx := lvlState.findSlot(childSlotKey(step)); idx >= 0 {
						lvlState.slots[idx].gen = gen
					}
				}
				branches.entries = append(branches.entries, branchStepEntry{
					groupIdx: gi,
					rowIdx:   i,
					step:     step,
				})
				continue
			}
			if !levelNeedsClone {
				continue
			}
			path := AppendMenuPath(prefix, MenuPathStep{Group: gKey, Entry: eKey})
			binding, label := groups.EntryTarget(gi, i)
			action := projectedAction{path: path, binding: binding, label: label}
			lk := levelSlotKey{group: gKey, entry: eKey}
			projected.SetEntryID(gi, i, proj.encodeLeaf(lvlState, lk, eKey.ID, action, gen))
			if binding != nil {
				projected.IsolateChecked(gi, i)
			} else {
				projected.SetEntryDisabled(gi, i, MenuEntryDisabled(projected.EntryDisabled(gi, i), false, false, hasDispatch))
			}
		}
	}
	if lvlState != nil {
		proj.reconcileLevel(lvlState, gen)
	}
	grpTracker.Reset()
	itemTracker.Reset()
	return projected, branches, levelNeedsClone
}

// ResolveProjectedAction decodes dispatchedID, re-validates live ancestors and
// leaf eligibility on rootChildren when projected, and returns the live check
// binding and dispatch ID to invoke.
func ResolveProjectedAction(
	proj *SubmenuActionProjection,
	rootChildren SubmenuLevel,
	dispatchedID string,
	hasDispatch bool,
) (liveID string, toggleChecked bool, binding any, invokeAction bool) {
	action, hasBinding, literalID := proj.decode(dispatchedID)
	if !hasBinding {
		if strings.HasPrefix(literalID, "\x00") {
			return "", false, nil, false
		}
		return literalID, false, nil, hasDispatch
	}
	liveLvl, gi, ei, ancestorDisabled := ResolveMenuPath(rootChildren, action.path)
	if liveLvl == nil {
		return "", false, nil, false
	}
	checked, label := liveLvl.EntryTarget(gi, ei)
	if action.binding != checked || action.label != label {
		return "", false, nil, false
	}
	toggle, invoke := CanDispatchMenuEntry(ancestorDisabled, liveLvl.EntryDisabled(gi, ei), liveLvl.EntryHasChildren(gi, ei), checked != nil, hasDispatch)
	return liveLvl.EntryID(gi, ei), toggle, checked, invoke
}

// projectedAction keeps the target seen when the row was built.
type projectedAction struct {
	path    MenuPath
	binding any
	label   string
}

type levelSlotKey struct {
	group          IdentityKey
	entry          IdentityKey
	isChild        bool
	hasBranchLabel bool
	branchLabel    string
}

func childSlotKey(step MenuPathStep) levelSlotKey {
	k := levelSlotKey{group: step.Group, entry: step.Entry, isChild: true}
	if step.BranchLabel != nil {
		k.hasBranchLabel = true
		k.branchLabel = *step.BranchLabel
	}
	return k
}

type levelSlot struct {
	key     levelSlotKey
	encoded string
	childID uint64
	gen     uint64
}

type projectedLevelState struct {
	slots          []levelSlot
	index          map[levelSlotKey]int
	indexOversized bool
}

//go:noinline
func (lvl *projectedLevelState) findSlot(k levelSlotKey) int {
	if lvl.index != nil {
		if idx, ok := lvl.index[k]; ok {
			return idx
		}
		return -1
	}
	for i := range lvl.slots {
		if lvl.slots[i].key == k {
			return i
		}
	}
	return -1
}

//go:noinline
func (lvl *projectedLevelState) rebuildIndex() {
	if lvl.index == nil || (lvl.indexOversized && len(lvl.slots) <= maxRetainedTrackEntries) {
		capHint := len(lvl.slots)
		if capHint < smallTrackLimit*2 {
			capHint = smallTrackLimit * 2
		}
		lvl.index = make(map[levelSlotKey]int, capHint)
		lvl.indexOversized = false
	} else {
		clear(lvl.index)
	}
	for i := range lvl.slots {
		lvl.index[lvl.slots[i].key] = i
	}
	if len(lvl.index) > maxRetainedTrackEntries {
		lvl.indexOversized = true
	}
}

//go:noinline
func (lvl *projectedLevelState) appendSlot(slot levelSlot) {
	idx := len(lvl.slots)
	lvl.slots = append(lvl.slots, slot)
	if lvl.index == nil {
		if len(lvl.slots) > smallTrackLimit {
			lvl.rebuildIndex()
		}
		return
	}
	lvl.index[slot.key] = idx
	if len(lvl.index) > maxRetainedTrackEntries {
		lvl.indexOversized = true
	}
}

// SubmenuActionProjection owns private IDs for one toolbar popup. Projected
// actions validate the host path and binding before the toolbar writes to it.
type SubmenuActionProjection struct {
	bindings          map[string]projectedAction
	levels            []*projectedLevelState
	freeLevels        []uint64
	nextSeq           uint64
	reconcileGen      uint64
	bindingsOversized bool
}

func (p *SubmenuActionProjection) levelAt(levelID uint64) *projectedLevelState {
	if levelID >= uint64(len(p.levels)) {
		return nil
	}
	return p.levels[levelID]
}

//go:noinline
func (p *SubmenuActionProjection) ensureLevel(levelID uint64) *projectedLevelState {
	idx := int(levelID)
	if idx >= len(p.levels) {
		grown := make([]*projectedLevelState, idx+1)
		copy(grown, p.levels)
		p.levels = grown
	}
	if p.levels[idx] == nil {
		p.levels[idx] = &projectedLevelState{}
	}
	return p.levels[idx]
}

// ChildLevel returns the stable level identifier for step under parentID.
//
//go:noinline
func (p *SubmenuActionProjection) ChildLevel(parentID uint64, step MenuPathStep) uint64 {
	if p == nil {
		return 0
	}
	parent := p.ensureLevel(parentID)
	sk := childSlotKey(step)
	if idx := parent.findSlot(sk); idx >= 0 {
		return parent.slots[idx].childID
	}
	var id uint64
	if n := len(p.freeLevels); n > 0 {
		id = p.freeLevels[n-1]
		p.freeLevels = p.freeLevels[:n-1]
		p.levels[id] = &projectedLevelState{}
	} else {
		id = uint64(len(p.levels))
		p.levels = append(p.levels, &projectedLevelState{})
	}
	parent.appendSlot(levelSlot{key: sk, childID: id})
	return id
}

//go:noinline
func (p *SubmenuActionProjection) encodeLeaf(lvl *projectedLevelState, lk levelSlotKey, id string, action projectedAction, gen uint64) string {
	if p.bindings == nil {
		p.bindings = make(map[string]projectedAction)
	}
	idx := lvl.findSlot(lk)
	if idx >= 0 {
		slot := &lvl.slots[idx]
		if prevAct, exists := p.bindings[slot.encoded]; exists && prevAct.binding == action.binding && prevAct.label == action.label {
			slot.gen = gen
			p.bindings[slot.encoded] = action
			return slot.encoded
		}
		delete(p.bindings, slot.encoded)
	}
	encoded := p.allocKey(id, action)
	if idx >= 0 {
		lvl.slots[idx].encoded = encoded
		lvl.slots[idx].gen = gen
	} else {
		lvl.appendSlot(levelSlot{key: lk, encoded: encoded, gen: gen})
	}
	p.bindings[encoded] = action
	if len(p.bindings) > maxRetainedTrackEntries {
		p.bindingsOversized = true
	}
	return encoded
}

//go:noinline
func (p *SubmenuActionProjection) allocKey(id string, action projectedAction) string {
	prefix := "\x00p"
	if action.binding != nil {
		prefix = "\x00c"
	}
	if id == "" {
		prefix += "a"
		id = action.label
	}
	seq := p.nextSeq
	p.nextSeq++
	return prefix + strconv.FormatUint(seq, 10) + ":" + id
}

//go:noinline
func (p *SubmenuActionProjection) reconcileLevel(lvl *projectedLevelState, gen uint64) {
	if len(lvl.slots) == 0 {
		return
	}
	kept := lvl.slots[:0]
	dropped := false
	for _, slot := range lvl.slots {
		if slot.gen != gen {
			dropped = true
			if slot.key.isChild {
				p.pruneLevel(slot.childID)
			} else {
				delete(p.bindings, slot.encoded)
			}
			continue
		}
		kept = append(kept, slot)
	}
	if !dropped {
		return
	}
	clear(lvl.slots[len(kept):])
	if cap(lvl.slots) > maxRetainedTrackEntries && len(kept) <= maxRetainedTrackEntries {
		if len(kept) == 0 {
			lvl.slots = nil
		} else {
			shrunk := make([]levelSlot, len(kept))
			copy(shrunk, kept)
			lvl.slots = shrunk
		}
	} else {
		lvl.slots = kept
	}
	if len(lvl.slots) <= smallTrackLimit {
		lvl.index = nil
		lvl.indexOversized = false
		return
	}
	if lvl.index != nil {
		lvl.rebuildIndex()
	}
}

//go:noinline
func (p *SubmenuActionProjection) pruneLevelContents(levelID uint64) {
	st := p.levelAt(levelID)
	if st == nil {
		return
	}
	for _, slot := range st.slots {
		if slot.key.isChild {
			p.pruneLevel(slot.childID)
		} else {
			delete(p.bindings, slot.encoded)
		}
	}
	clear(st.slots)
	if cap(st.slots) > maxRetainedTrackEntries {
		st.slots = nil
	} else {
		st.slots = st.slots[:0]
	}
	st.index = nil
	st.indexOversized = false
}

func (p *SubmenuActionProjection) pruneLevel(levelID uint64) {
	p.pruneLevelContents(levelID)
	if levelID > 0 && levelID < uint64(len(p.levels)) && p.levels[levelID] != nil {
		p.levels[levelID] = nil
		p.freeLevels = append(p.freeLevels, levelID)
	}
}

// decode maps a dispatched submenu action ID back to its projectedAction when
// projected, or returns the raw literalID for unprojected fast-path leaves.
func (p *SubmenuActionProjection) decode(dispatchedID string) (action projectedAction, hasBinding bool, literalID string) {
	if p != nil && p.bindings != nil {
		if a, ok := p.bindings[dispatchedID]; ok {
			return a, true, ""
		}
	}
	return projectedAction{}, false, dispatchedID
}

// Reset clears all projected bindings and level tables so no host strings
// or paths linger after an inline menu closes, dropping oversized maps.
func (p *SubmenuActionProjection) Reset() {
	if p.bindingsOversized || len(p.bindings) > maxRetainedTrackEntries {
		p.bindings = nil
	} else {
		clear(p.bindings)
	}
	p.bindingsOversized = false
	clear(p.levels)
	if cap(p.levels) > maxRetainedTrackEntries {
		p.levels = nil
	} else {
		p.levels = p.levels[:0]
	}
	if cap(p.freeLevels) > maxRetainedTrackEntries {
		p.freeLevels = nil
	} else {
		p.freeLevels = p.freeLevels[:0]
	}
}
