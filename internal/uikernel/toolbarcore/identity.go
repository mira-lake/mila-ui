package toolbarcore

import (
	"slices"
	"strconv"
	"strings"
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
type IdentityKey struct {
	ID         string
	Occurrence int
}

// valid reports whether k represents a concrete 1-based occurrence.
func (k IdentityKey) valid() bool {
	return k.Occurrence > 0
}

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

// OccurrenceTracker assigns 1-based IdentityKeys in O(1) amortized time.
// Small collections stay allocation-free in an inline array; larger ones
// promote to a map cleared on Reset (releasing all host strings) and dropped
// if peak cardinality exceeds maxRetainedTrackEntries.
type OccurrenceTracker struct {
	small     [smallTrackLimit]slotEntry
	smallLen  int
	overflow  map[string]int
	peakCount int
}

// Next records one occurrence of id and returns its 1-based IdentityKey.
func (t *OccurrenceTracker) Next(id string) IdentityKey {
	if t.overflow == nil {
		for i := range t.smallLen {
			if t.small[i].id == id {
				t.small[i].val++
				return IdentityKey{ID: id, Occurrence: t.small[i].val}
			}
		}
		if t.smallLen < smallTrackLimit {
			t.small[t.smallLen] = slotEntry{id: id, val: 1}
			t.smallLen++
			return IdentityKey{ID: id, Occurrence: 1}
		}
		t.overflow = make(map[string]int, smallTrackLimit*2)
		for i := range t.smallLen {
			t.overflow[t.small[i].id] = t.small[i].val
		}
		clear(t.small[:t.smallLen])
		t.smallLen = 0
	}
	occ := t.overflow[id] + 1
	t.overflow[id] = occ
	if len(t.overflow) > t.peakCount {
		t.peakCount = len(t.overflow)
	}
	return IdentityKey{ID: id, Occurrence: occ}
}

// Reset clears all tracked IDs so no host strings stay pinned and drops
// oversized maps to bound retained memory.
func (t *OccurrenceTracker) Reset() {
	if t.smallLen > 0 {
		clear(t.small[:t.smallLen])
		t.smallLen = 0
	}
	if t.overflow != nil {
		clear(t.overflow)
		if t.peakCount > maxRetainedTrackEntries {
			t.overflow = nil
		}
	}
	t.peakCount = 0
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
	if !parent.root.Group.valid() && !parent.root.Entry.valid() {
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

// AncestorChain records active original source group slice heads along the
// current submenu traversal branch. Immutable parent links let DFS unwind
// restore ancestor state automatically so acyclic shared DAGs preserve all
// legal entries while true cycle back-edges terminate immediately even when
// projected slices are cloned.
type AncestorChain[G any] struct {
	head *G
	prev *AncestorChain[G]
}

// PushAncestor returns a child AncestorChain recording the original head of
// groups, or chain unchanged when groups is empty.
func PushAncestor[G any](chain *AncestorChain[G], groups []G) *AncestorChain[G] {
	if len(groups) == 0 {
		return chain
	}
	return &AncestorChain[G]{head: &groups[0], prev: chain}
}

// HasAncestor reports whether the original head of groups is already active on
// chain, indicating a cyclic back-edge.
func HasAncestor[G any](chain *AncestorChain[G], groups []G) bool {
	if len(groups) == 0 {
		return false
	}
	target := &groups[0]
	for cur := chain; cur != nil; cur = cur.prev {
		if cur.head == target {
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

// SubmenuAdapter bridges caller group and entry types to menu-path resolution
// and submenu projection without importing UI packages.
type SubmenuAdapter[G, E any] struct {
	GroupID          func(*G) string
	GroupItems       func(*G) []E
	SetGroupItems    func(*G, []E)
	GroupActionLabel func(*G) string
	GroupOnAction    func(*G) func()
	SetGroupOnAction func(*G, func())
	EntryID          func(*E) string
	SetEntryID       func(*E, string)
	EntryDisabled    func(*E) bool
	SetDisabled      func(*E, bool)
	EntryChecked     func(*E) *bool
	SetChecked       func(*E, *bool)
	EntryChildren    func(*E) []G
}

func resolveGroupInLevel[G, E any](level []G, target IdentityKey, a *SubmenuAdapter[G, E]) *G {
	if !target.valid() {
		return nil
	}
	gOcc := 0
	for gi := range level {
		g := &level[gi]
		if a.GroupID(g) != target.ID {
			continue
		}
		gOcc++
		if gOcc == target.Occurrence {
			return g
		}
	}
	return nil
}

func resolveStepInLevel[G, E any](level []G, step MenuPathStep, a *SubmenuAdapter[G, E]) *E {
	if !step.Entry.valid() {
		return nil
	}
	g := resolveGroupInLevel(level, step.Group, a)
	if g == nil {
		return nil
	}
	items := a.GroupItems(g)
	eOcc := 0
	for ei := range items {
		e := &items[ei]
		if a.EntryID(e) != step.Entry.ID {
			continue
		}
		eOcc++
		if eOcc == step.Entry.Occurrence {
			return e
		}
	}
	return nil
}

// ResolveMenuPath walks a live submenu tree along path, matching each hop by
// immutable (Group, Entry) occurrence and accumulating whether any intermediate
// ancestor is disabled. Returns (nil, false) if any ancestor or leaf is missing
// or an intermediate ancestor no longer has children.
func ResolveMenuPath[G, E any](groups []G, path MenuPath, a *SubmenuAdapter[G, E]) (leaf *E, ancestorDisabled bool) {
	if a == nil || !path.root.Group.valid() || !path.root.Entry.valid() {
		return nil, false
	}
	cur := resolveStepInLevel(groups, path.root, a)
	if cur == nil {
		return nil, false
	}
	if path.tail == nil {
		return cur, false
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
		if a.EntryDisabled(cur) {
			ancestorDisabled = true
		}
		children := a.EntryChildren(cur)
		if len(children) == 0 {
			return nil, false
		}
		cur = resolveStepInLevel(children, step, a)
		if cur == nil {
			return nil, false
		}
	}
	return cur, ancestorDisabled
}

func resolveGroupPath[G, E any](rootGroups []G, ancestors MenuPath, targetGroup IdentityKey, a *SubmenuAdapter[G, E]) (group *G, ancestorDisabled bool) {
	if a == nil || !targetGroup.valid() {
		return nil, false
	}
	if !ancestors.root.Group.valid() && !ancestors.root.Entry.valid() {
		return resolveGroupInLevel(rootGroups, targetGroup, a), false
	}
	parent, ancDisabled := ResolveMenuPath(rootGroups, ancestors, a)
	if parent == nil {
		return nil, false
	}
	if a.EntryDisabled(parent) {
		ancDisabled = true
	}
	children := a.EntryChildren(parent)
	if len(children) == 0 {
		return nil, false
	}
	return resolveGroupInLevel(children, targetGroup, a), ancDisabled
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
func ProjectSubmenuLevel[G, E any](
	proj *SubmenuActionProjection,
	rootGroups, groups []G,
	prefix MenuPath,
	ancestorCloned, hasDispatch bool,
	available func() bool,
	a *SubmenuAdapter[G, E],
) (projected []G, branches BranchStepTable, levelCloned bool) {
	if proj == nil || a == nil {
		return groups, branches, false
	}

	// Pass 1: read-only inspection via element pointers to avoid copying entry
	// structs when a level can stay uncloned.
	levelNeedsClone := ancestorCloned
	hasAnyBranch := false
	for gi := range groups {
		g := &groups[gi]
		if !levelNeedsClone && a.GroupActionLabel != nil && a.GroupOnAction != nil && a.SetGroupOnAction != nil &&
			a.GroupActionLabel(g) != "" && a.GroupOnAction(g) != nil {
			levelNeedsClone = true
		}
		srcItems := a.GroupItems(g)
		for i := range srcItems {
			e := &srcItems[i]
			if len(a.EntryChildren(e)) != 0 {
				hasAnyBranch = true
				continue
			}
			if !levelNeedsClone && (a.EntryChecked(e) != nil || strings.HasPrefix(a.EntryID(e), "\x00") || (!a.EntryDisabled(e) && !hasDispatch)) {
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
		for gi := range groups {
			g := &groups[gi]
			gKey := grpTracker.Next(a.GroupID(g))
			srcItems := a.GroupItems(g)
			itemTracker.Reset()
			for i := range srcItems {
				e := &srcItems[i]
				eKey := itemTracker.Next(a.EntryID(e))
				if len(a.EntryChildren(e)) != 0 {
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
	projected = slices.Clone(groups)
	var grpTracker, itemTracker OccurrenceTracker
	defer grpTracker.Reset()
	defer itemTracker.Reset()

	for gi := range groups {
		g := &groups[gi]
		gKey := grpTracker.Next(a.GroupID(g))
		if a.GroupActionLabel != nil && a.GroupOnAction != nil && a.SetGroupOnAction != nil &&
			a.GroupActionLabel(g) != "" && a.GroupOnAction(g) != nil {
			targetGroup := gKey
			groupAncestors := prefix
			a.SetGroupOnAction(&projected[gi], func() {
				if available != nil && !available() {
					return
				}
				liveGroup, ancDisabled := resolveGroupPath(rootGroups, groupAncestors, targetGroup, a)
				if liveGroup == nil {
					return
				}
				liveFn := a.GroupOnAction(liveGroup)
				if canDispatchGroupAction(ancDisabled, a.GroupActionLabel(liveGroup) != "", liveFn != nil) {
					liveFn()
				}
			})
		}

		srcItems := a.GroupItems(g)
		var items []E
		itemTracker.Reset()
		for i := range srcItems {
			srcEntry := &srcItems[i]
			eKey := itemTracker.Next(a.EntryID(srcEntry))
			if len(a.EntryChildren(srcEntry)) != 0 {
				branches.entries = append(branches.entries, branchStepEntry{
					groupIdx: gi,
					rowIdx:   i,
					step:     MenuPathStep{Group: gKey, Entry: eKey},
				})
				continue
			}
			if items == nil {
				items = slices.Clone(srcItems)
			}
			e := &items[i]
			path := AppendMenuPath(prefix, MenuPathStep{Group: gKey, Entry: eKey})
			if checked := a.EntryChecked(e); checked != nil {
				a.SetEntryID(e, proj.encodeCheck(a.EntryID(e), path))
				displayCopy := *checked
				a.SetChecked(e, &displayCopy)
			} else {
				a.SetDisabled(e, MenuEntryDisabled(a.EntryDisabled(e), false, false, hasDispatch))
				a.SetEntryID(e, proj.encodePlain(a.EntryID(e), path))
			}
		}
		if items != nil {
			a.SetGroupItems(&projected[gi], items)
		}
	}
	return projected, branches, true
}

// ResolveProjectedAction decodes dispatchedID, re-validates live ancestors and
// leaf eligibility on rootChildren when projected, and returns the live check
// binding and dispatch ID to invoke.
func ResolveProjectedAction[G, E any](
	proj *SubmenuActionProjection,
	rootChildren []G,
	dispatchedID string,
	hasDispatch bool,
	a *SubmenuAdapter[G, E],
) (liveID string, toggleChecked bool, checkedPtr *bool, invokeAction bool) {
	action, hasBinding, literalID := proj.decode(dispatchedID)
	if !hasBinding {
		return literalID, false, nil, hasDispatch
	}
	live, ancestorDisabled := ResolveMenuPath(rootChildren, action.path, a)
	if live == nil {
		return "", false, nil, false
	}
	checked := a.EntryChecked(live)
	if action.isCheck && checked == nil {
		return "", false, nil, false
	}
	toggle, invoke := CanDispatchMenuEntry(ancestorDisabled, a.EntryDisabled(live), len(a.EntryChildren(live)) > 0, checked != nil, hasDispatch)
	return a.EntryID(live), toggle, checked, invoke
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

// encodeCheck assigns a unique private ID for a checkable leaf and records its
// immutable MenuPath.
func (p *SubmenuActionProjection) encodeCheck(id string, path MenuPath) string {
	if p.bindings == nil {
		p.bindings = make(map[string]projectedAction)
	}
	if p.checkOcc == nil {
		p.checkOcc = make(map[string]int)
	}
	occ := p.checkOcc[id]
	p.checkOcc[id] = occ + 1
	if len(p.checkOcc) > p.peakChecks {
		p.peakChecks = len(p.checkOcc)
	}
	encoded := "\x00c" + strconv.Itoa(occ) + ":" + id
	p.bindings[encoded] = projectedAction{path: path, isCheck: true}
	if len(p.bindings) > p.peakBind {
		p.peakBind = len(p.bindings)
	}
	return encoded
}

// encodePlain assigns a unique private ID for a non-checkable leaf inside a
// cloned level and records its immutable MenuPath.
func (p *SubmenuActionProjection) encodePlain(id string, path MenuPath) string {
	if p.bindings == nil {
		p.bindings = make(map[string]projectedAction)
	}
	if p.plainOcc == nil {
		p.plainOcc = make(map[string]int)
	}
	occ := p.plainOcc[id]
	p.plainOcc[id] = occ + 1
	if len(p.plainOcc) > p.peakPlains {
		p.peakPlains = len(p.plainOcc)
	}
	encoded := "\x00p" + strconv.Itoa(occ) + ":" + id
	p.bindings[encoded] = projectedAction{path: path, isCheck: false}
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
