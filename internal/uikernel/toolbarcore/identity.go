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

// ItemKey uniquely identifies one inline toolbar item across builds, host
// replacements, and folding transitions. Unnamed or duplicate commands
// incorporate their 1-based source slot and label.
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

// IdentityKey uniquely identifies a group or entry by caller ID and 1-based
// duplicate occurrence so live lookups stay stable across reorders and
// distinguish duplicate or empty IDs.
type IdentityKey = kernelbase.IdentityKey

// OccurrenceTracker assigns 1-based IdentityKeys in O(1) amortized time.
// Small collections stay allocation-free in an inline array; larger ones
// promote to a map cleared on Reset (releasing all host strings) and dropped
// if peak cardinality exceeds 256 entries.
type OccurrenceTracker = kernelbase.OccurrenceTracker

// EncodeScopedKey maps any (prefix, IdentityKey) pair injectively to a widget
// key. Non-empty unique IDs that do not start with prefix+":" return k.ID
// directly with zero allocations; duplicate, empty, or prefix-colliding IDs
// receive prefix+":"+occ+":"+ID.
func EncodeScopedKey(prefix string, k IdentityKey) string {
	if k.Occurrence == 1 && k.ID != "" && !(strings.HasPrefix(k.ID, prefix) && len(k.ID) > len(prefix) && k.ID[len(prefix)] == ':') {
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
	small     [smallTrackLimit]slotEntry
	smallLen  int
	overflow  map[string]int
	peakCount int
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
	if len(s.overflow) > s.peakCount {
		s.peakCount = len(s.overflow)
	}
}

// Reset releases all host ID strings and drops oversized maps.
func (s *SlotIndex) Reset() {
	if s.smallLen > 0 {
		clear(s.small[:s.smallLen])
		s.smallLen = 0
	}
	if s.overflow != nil {
		clear(s.overflow)
		if s.peakCount > maxRetainedTrackEntries {
			s.overflow = nil
		}
	}
	s.peakCount = 0
}

// MenuPathStep addresses one entry inside one group at a single submenu level
// using immutable IdentityKeys rather than mutable slice indices.
type MenuPathStep struct {
	Group IdentityKey
	Entry IdentityKey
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
// current submenu traversal branch. Immutable parent links let DFS unwind
// restore ancestor state automatically so acyclic shared DAGs preserve all
// legal entries while true cycle back-edges terminate immediately even when
// projected slices are cloned.
type AncestorChain struct {
	head any
	prev *AncestorChain
}

// PushAncestor returns a child AncestorChain recording key, or chain unchanged
// when key is nil.
func PushAncestor(chain *AncestorChain, key any) *AncestorChain {
	if key == nil {
		return chain
	}
	return &AncestorChain{head: key, prev: chain}
}

// HasAncestor reports whether key is already active on chain, indicating a
// cyclic back-edge.
func HasAncestor(chain *AncestorChain, key any) bool {
	if key == nil {
		return false
	}
	for cur := chain; cur != nil; cur = cur.prev {
		if cur.head == key {
			return true
		}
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

// Empty reports whether the level contains no submenu branches.
func (t *BranchStepTable) Empty() bool {
	return len(t.entries) == 0
}

// Lookup returns the precomputed MenuPathStep for submenu coordinate
// (groupIdx, rowIdx) in O(1) sequential time or O(log B) random access.
func (t *BranchStepTable) Lookup(groupIdx, rowIdx int) (MenuPathStep, bool) {
	n := len(t.entries)
	if n == 0 {
		return MenuPathStep{}, false
	}
	if t.cursor < n {
		e := t.entries[t.cursor]
		if e.groupIdx == groupIdx && e.rowIdx == rowIdx {
			t.cursor++
			return e.step, true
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
		return t.entries[lo].step, true
	}
	return MenuPathStep{}, false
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
	EntryChecked(gi, ei int) *bool
	SetEntryChecked(gi, ei int, checked *bool)
	EntryHasChildren(gi, ei int) bool
	EntryChildren(gi, ei int) SubmenuLevel
	CloneGroups() SubmenuLevel
	CloneGroupItems(gi int)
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
			return gi, i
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

// ProjectSubmenuLevel projects one submenu level so checkable rows flip display
// copies until host validation succeeds, group-header actions enforce live
// epoch and source validation, and all leaves inside any cloned level carry
// immutable MenuPaths so clearing or mutating sibling groups is rejected on
// dispatch. Unmodified levels share the original slices with zero clones and
// zero entry value copies.
func ProjectSubmenuLevel(
	proj *SubmenuActionProjection,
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
	levelNeedsClone := ancestorCloned
	hasAnyBranch := false
	for gi := range gCount {
		if !levelNeedsClone && groups.GroupActionLabel(gi) != "" && groups.GroupOnAction(gi) != nil {
			levelNeedsClone = true
		}
		eCount := groups.EntryCount(gi)
		for i := range eCount {
			if groups.EntryHasChildren(gi, i) {
				hasAnyBranch = true
				continue
			}
			if !levelNeedsClone && (groups.EntryChecked(gi, i) != nil || strings.HasPrefix(groups.EntryID(gi, i), "\x00") || (!groups.EntryDisabled(gi, i) && !hasDispatch)) {
				levelNeedsClone = true
			}
		}
	}

	if !levelNeedsClone {
		if !hasAnyBranch {
			return groups, branches, false
		}
		var grpTracker, itemTracker OccurrenceTracker
		defer grpTracker.Reset()
		defer itemTracker.Reset()
		for gi := range gCount {
			gKey := grpTracker.Next(groups.GroupID(gi))
			eCount := groups.EntryCount(gi)
			itemTracker.Reset()
			for i := range eCount {
				eKey := itemTracker.Next(groups.EntryID(gi, i))
				if groups.EntryHasChildren(gi, i) {
					branches.entries = append(branches.entries, branchStepEntry{
						groupIdx: gi,
						rowIdx:   i,
						step:     MenuPathStep{Group: gKey, Entry: eKey},
					})
				}
			}
		}
		return groups, branches, false
	}

	// Cloned level: clone the groups slice once and project all group header
	// actions and all dispatchable leaves across every sibling group so mutating
	// or clearing any group's Items or OnAction before dispatch is caught live.
	projected = groups.CloneGroups()
	var grpTracker, itemTracker OccurrenceTracker
	defer grpTracker.Reset()
	defer itemTracker.Reset()

	for gi := range gCount {
		gKey := grpTracker.Next(groups.GroupID(gi))
		if groups.GroupActionLabel(gi) != "" && groups.GroupOnAction(gi) != nil {
			targetGroup := gKey
			groupAncestors := prefix
			projected.SetGroupOnAction(gi, func() {
				if available != nil && !available() {
					return
				}
				liveLvl, liveGI, ancDisabled := resolveGroupPath(rootGroups, groupAncestors, targetGroup)
				if liveLvl == nil {
					return
				}
				liveFn := liveLvl.GroupOnAction(liveGI)
				if canDispatchGroupAction(ancDisabled, liveLvl.GroupActionLabel(liveGI) != "", liveFn != nil) {
					liveFn()
				}
			})
		}

		eCount := groups.EntryCount(gi)
		itemsCloned := false
		itemTracker.Reset()
		for i := range eCount {
			eKey := itemTracker.Next(groups.EntryID(gi, i))
			if groups.EntryHasChildren(gi, i) {
				branches.entries = append(branches.entries, branchStepEntry{
					groupIdx: gi,
					rowIdx:   i,
					step:     MenuPathStep{Group: gKey, Entry: eKey},
				})
				continue
			}
			if !itemsCloned {
				projected.CloneGroupItems(gi)
				itemsCloned = true
			}
			path := AppendMenuPath(prefix, MenuPathStep{Group: gKey, Entry: eKey})
			if checked := projected.EntryChecked(gi, i); checked != nil {
				projected.SetEntryID(gi, i, proj.encode(projected.EntryID(gi, i), path, true))
				displayCopy := *checked
				projected.SetEntryChecked(gi, i, &displayCopy)
			} else {
				projected.SetEntryDisabled(gi, i, MenuEntryDisabled(projected.EntryDisabled(gi, i), false, false, hasDispatch))
				projected.SetEntryID(gi, i, proj.encode(projected.EntryID(gi, i), path, false))
			}
		}
	}
	return projected, branches, true
}

// ResolveProjectedAction decodes dispatchedID, re-validates live ancestors and
// leaf eligibility on rootChildren when projected, and returns the live check
// binding and dispatch ID to invoke.
func ResolveProjectedAction(
	proj *SubmenuActionProjection,
	rootChildren SubmenuLevel,
	dispatchedID string,
	hasDispatch bool,
) (liveID string, toggleChecked bool, checkedPtr *bool, invokeAction bool) {
	action, hasBinding, literalID := proj.decode(dispatchedID)
	if !hasBinding {
		return literalID, false, nil, hasDispatch
	}
	liveLvl, gi, ei, ancestorDisabled := ResolveMenuPath(rootChildren, action.path)
	if liveLvl == nil {
		return "", false, nil, false
	}
	checked := liveLvl.EntryChecked(gi, ei)
	if action.isCheck && checked == nil {
		return "", false, nil, false
	}
	toggle, invoke := CanDispatchMenuEntry(ancestorDisabled, liveLvl.EntryDisabled(gi, ei), liveLvl.EntryHasChildren(gi, ei), checked != nil, hasDispatch)
	return liveLvl.EntryID(gi, ei), toggle, checked, invoke
}

// projectedAction links an encoded inline submenu action ID back to its
// immutable MenuPath and whether the leaf was projected as a checkable row.
type projectedAction struct {
	path    MenuPath
	isCheck bool
}

// SubmenuActionProjection encodes private action IDs for projected inline
// submenu leaves so checkable rows mutate display copies until host validation
// succeeds and plain leaves in cloned levels re-validate live ancestors.
// Namespaces "\x00c<occ>:<id>" (checkable) and "\x00p<occ>:<id>" (plain) are
// pairwise disjoint from each other and from all non-NUL literal IDs.
type SubmenuActionProjection struct {
	bindings   map[string]projectedAction
	checkOcc   map[string]int
	plainOcc   map[string]int
	peakBind   int
	peakChecks int
	peakPlains int
}

// encode assigns a unique private ID for a checkable or plain leaf and records
// its immutable MenuPath.
func (p *SubmenuActionProjection) encode(id string, path MenuPath, isCheck bool) string {
	if p.bindings == nil {
		p.bindings = make(map[string]projectedAction)
	}
	var occMap *map[string]int
	var peak *int
	prefix := "\x00p"
	if isCheck {
		occMap = &p.checkOcc
		peak = &p.peakChecks
		prefix = "\x00c"
	} else {
		occMap = &p.plainOcc
		peak = &p.peakPlains
	}
	if *occMap == nil {
		*occMap = make(map[string]int)
	}
	occ := (*occMap)[id]
	(*occMap)[id] = occ + 1
	if len(*occMap) > *peak {
		*peak = len(*occMap)
	}
	encoded := prefix + strconv.Itoa(occ) + ":" + id
	p.bindings[encoded] = projectedAction{path: path, isCheck: isCheck}
	if len(p.bindings) > p.peakBind {
		p.peakBind = len(p.bindings)
	}
	return encoded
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

// Reset clears all projected bindings and occurrence tables so no host strings
// or paths linger after an inline menu closes, dropping oversized maps.
func (p *SubmenuActionProjection) Reset() {
	if p.bindings != nil {
		clear(p.bindings)
		if p.peakBind > maxRetainedTrackEntries {
			p.bindings = nil
		}
	}
	if p.checkOcc != nil {
		clear(p.checkOcc)
		if p.peakChecks > maxRetainedTrackEntries {
			p.checkOcc = nil
		}
	}
	if p.plainOcc != nil {
		clear(p.plainOcc)
		if p.peakPlains > maxRetainedTrackEntries {
			p.plainOcc = nil
		}
	}
	p.peakBind = 0
	p.peakChecks = 0
	p.peakPlains = 0
}
