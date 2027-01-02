package menucore

import (
	"reflect"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// maxSearchScratchCap bounds backing slice capacity retained on Reset so a
	// single oversized search does not pin large heap buffers indefinitely.
	maxSearchScratchCap = 256
	// maxRetainedTrackerDepth bounds per-depth OccurrenceTracker retention on
	// Reset after a one-off deep search while keeping normal depths zero-alloc.
	maxRetainedTrackerDepth = 32
	// activeSetPromoteThreshold switches active-path cycle tracking from linear
	// scan to a map once path depth exceeds 16.
	activeSetPromoteThreshold = 16
)

// SearchEntryMeta provides the UI-independent searchable fields of one entry.
type SearchEntryMeta struct {
	ID          string
	Label       string
	Value       string
	Description string
	Disabled    bool
	HasChildren bool
}

// FilteredEntry represents one matched entry inside a filtered submenu group.
// Direct matches reference the top-level item (LevelIdx == 0); promoted
// descendant leaves carry their full immutable EntryPath for live click
// re-validation, merged AncestorDisabled state, owning Category label, and
// frame-local (LevelIdx, GroupIdx, ItemIdx) coordinates for O(1) rendering.
type FilteredEntry struct {
	Path             EntryPath
	OrigGroup        int
	OrigItem         int
	LevelIdx         int
	GroupIdx         int
	ItemIdx          int
	AncestorDisabled bool
	Category         string
	Promoted         bool
	deepStart        int
	deepLen          int
}

// FilteredGroup spans the matched entries originating from one top-level group.
type FilteredGroup struct {
	OrigGroup int
	GroupKey  IdentityKey
	Start     int
	Count     int
}

// SearchScratch owns reusable buffers for recursive submenu search filtering.
// Call Reset whenever the submenu closes, unmounts, or clears its query so no
// host strings remain pinned in backing arrays.
type SearchScratch struct {
	groups    []FilteredGroup
	items     []FilteredEntry
	deepSteps []PathStep
	pathStack []PathStep
	activeLevels
	misses        map[listKey]bool
	groupTrackers []OccurrenceTracker
	itemTrackers  []OccurrenceTracker
}

// Bound work across all descendant lists and rows, including lazy sources
// that return fresh slices on every path through a shared submenu.
const expansionBudget = 1800

type activeLevels struct {
	remaining  int
	activePath []listKey
	activeSet  map[listKey]struct{}
	activePeak int
	// A back edge makes every enclosing traversal path-dependent.
	cycles int
}

// Miss keys point into the host tree and belong only to one traversal.
func (s *SearchScratch) clearMisses() {
	if len(s.misses) > maxSearchScratchCap {
		s.misses = nil
	} else {
		clear(s.misses)
	}
}

// Reset clears all backing storage across full slice capacities so host
// labels, IDs, and node pointers can be garbage-collected immediately, and
// drops backing buffers whose capacity grew past maxSearchScratchCap.
func (s *SearchScratch) Reset() {
	if s == nil {
		return
	}
	clear(s.groups[:cap(s.groups)])
	if cap(s.groups) > maxSearchScratchCap {
		s.groups = nil
	} else {
		s.groups = s.groups[:0]
	}
	clear(s.items[:cap(s.items)])
	if cap(s.items) > maxSearchScratchCap {
		s.items = nil
	} else {
		s.items = s.items[:0]
	}
	clear(s.deepSteps[:cap(s.deepSteps)])
	if cap(s.deepSteps) > maxSearchScratchCap {
		s.deepSteps = nil
	} else {
		s.deepSteps = s.deepSteps[:0]
	}
	clear(s.pathStack[:cap(s.pathStack)])
	if cap(s.pathStack) > maxSearchScratchCap {
		s.pathStack = nil
	} else {
		s.pathStack = s.pathStack[:0]
	}
	clear(s.activePath[:cap(s.activePath)])
	if cap(s.activePath) > maxSearchScratchCap {
		s.activePath = nil
	} else {
		s.activePath = s.activePath[:0]
	}
	if s.activeSet != nil {
		clear(s.activeSet)
		if s.activePeak > maxSearchScratchCap {
			s.activeSet = nil
		}
	}
	s.activePeak = 0
	s.cycles = 0
	for i := range s.groupTrackers {
		s.groupTrackers[i].Reset()
	}
	for i := range s.itemTrackers {
		s.itemTrackers[i].Reset()
	}
	if cap(s.groupTrackers) > maxSearchScratchCap {
		clear(s.groupTrackers[:cap(s.groupTrackers)])
		s.groupTrackers = nil
		clear(s.itemTrackers[:cap(s.itemTrackers)])
		s.itemTrackers = nil
	} else if len(s.groupTrackers) > maxRetainedTrackerDepth {
		clear(s.groupTrackers[maxRetainedTrackerDepth:cap(s.groupTrackers)])
		s.groupTrackers = s.groupTrackers[:maxRetainedTrackerDepth]
		clear(s.itemTrackers[maxRetainedTrackerDepth:cap(s.itemTrackers)])
		s.itemTrackers = s.itemTrackers[:maxRetainedTrackerDepth]
	}
}

// Items returns a read-only view of the matches for g, valid until the next
// FilterGroups or Reset on s.
func (s *SearchScratch) Items(g FilteredGroup) []FilteredEntry {
	if s == nil || g.Start < 0 || g.Count <= 0 || g.Count > len(s.items)-g.Start {
		return nil
	}
	end := g.Start + g.Count
	return s.items[g.Start:end:end]
}

// CloneEntryPath detaches Deep into an independent slice when non-empty so a
// deferred callback never aliases reusable SearchScratch storage. Direct
// single-level paths return unchanged with zero allocations.
func CloneEntryPath(p EntryPath) EntryPath {
	if len(p.Deep) == 0 {
		return p
	}
	cp := make([]PathStep, len(p.Deep))
	copy(cp, p.Deep)
	p.Deep = cp
	return p
}

func (s *SearchScratch) trackersAt(depth int) (*OccurrenceTracker, *OccurrenceTracker) {
	for len(s.groupTrackers) <= depth {
		s.groupTrackers = append(s.groupTrackers, OccurrenceTracker{})
		s.itemTrackers = append(s.itemTrackers, OccurrenceTracker{})
	}
	gt := &s.groupTrackers[depth]
	it := &s.itemTrackers[depth]
	gt.Reset()
	it.Reset()
	return gt, it
}

func (s *SearchScratch) pushPathStep(step PathStep) {
	s.pathStack = append(s.pathStack, step)
}

func (s *SearchScratch) popPathStep() {
	last := len(s.pathStack) - 1
	s.pathStack[last] = PathStep{}
	s.pathStack = s.pathStack[:last]
}

func (s *activeLevels) isActiveKey(key listKey) bool {
	if key.head == nil {
		return false
	}
	if s.activeSet != nil {
		_, ok := s.activeSet[key]
		return ok
	}
	for _, k := range s.activePath {
		if k == key {
			return true
		}
	}
	return false
}

func (s *activeLevels) pushActiveKey(key listKey) {
	if key.head == nil {
		return
	}
	if s.activeSet == nil && len(s.activePath) >= activeSetPromoteThreshold {
		s.activeSet = make(map[listKey]struct{}, len(s.activePath)*2)
		for _, k := range s.activePath {
			s.activeSet[k] = struct{}{}
		}
	}
	if s.activeSet != nil {
		s.activeSet[key] = struct{}{}
		if len(s.activeSet) > s.activePeak {
			s.activePeak = len(s.activeSet)
		}
	}
	s.activePath = append(s.activePath, key)
}

func (s *activeLevels) popActiveKey(key listKey) {
	if key.head == nil {
		return
	}
	last := len(s.activePath) - 1
	s.activePath[last] = listKey{}
	s.activePath = s.activePath[:last]
	if s.activeSet != nil {
		delete(s.activeSet, key)
	}
}

// FilterGroups recursively filters a submenu tree against query (matching case-
// insensitively across Label, Value, and Description), promoting matching
// descendant leaves with their owning category label and ancestor Disabled
// state. Descendants share an expansion budget. Active-path cycle detection
// via levelKey allows shared DAG subtrees. Supply a stable comparable levelKey
// for cyclic trees that assign new indices on each visit. Without a usable
// key, only cycles repeating a level index can be detected. Return static
// only if the entire subtree is determined by the level key and count.
// Static subtrees without matches can be skipped on sibling paths. The returned
// read-only view is valid until the next FilterGroups or Reset on scratch.
func FilterGroups(
	scratch *SearchScratch,
	query string,
	groupCount func(levelIdx int) int,
	groupInfo func(levelIdx, gi int) (id string, itemCount int),
	entryMeta func(levelIdx, gi, ii int) SearchEntryMeta,
	levelKey func(levelIdx int) (head any, static bool),
	childrenOf func(levelIdx, gi, ii int, via PathStep) (childLevelIdx int, ok bool),
) []FilteredGroup {
	if scratch == nil {
		scratch = &SearchScratch{}
	}
	scratch.Reset()
	q := kernelbase.NormalizeQuery(query)
	if q == "" || groupCount == nil || groupInfo == nil || entryMeta == nil {
		return nil
	}
	rootGroups := groupCount(0)
	if rootGroups <= 0 {
		return nil
	}
	search := menuSearch{
		SearchScratch: scratch, query: q, groupCount: groupCount, groupInfo: groupInfo,
		entryMeta: entryMeta, levelKey: levelKey, childrenOf: childrenOf,
	}
	// ContainsLower uses a stack buffer for ASCII queries up to 256 bytes.
	if len(q) > 256 || !kernelbase.IsASCII(q) {
		search.compiled = kernelbase.CompileLowerQuery(q)
	}
	defer scratch.clearMisses()
	scratch.remaining = expansionBudget
	search.collect(0, rootGroups, "", false, 0, 0)
	// Resolve Deep slice views after scratch.deepSteps has finished growing so
	// recursive appends cannot invalidate earlier slice headers.
	for i := range scratch.items {
		it := &scratch.items[i]
		if it.deepLen > 0 {
			it.Path.Deep = scratch.deepSteps[it.deepStart : it.deepStart+it.deepLen : it.deepStart+it.deepLen]
		}
	}
	return scratch.groups[:len(scratch.groups):len(scratch.groups)]
}

type menuSearch struct {
	*SearchScratch
	query      string
	compiled   kernelbase.LowerQuery
	groupCount func(int) int
	groupInfo  func(int, int) (string, int)
	entryMeta  func(int, int, int) SearchEntryMeta
	levelKey   func(int) (any, bool)
	childrenOf func(int, int, int, PathStep) (int, bool)
}

// Root matches keep their own rows, including submenus. Only leaves from
// deeper levels are promoted, under the group of their root ancestor.
func (s *menuSearch) collect(level, count int, category string, disabled bool, rootGroup, rootItem int) {
	depth := len(s.pathStack)
	if depth > 0 {
		s.remaining--
		count = s.groupCount(level)
		if count <= 0 || s.remaining <= 0 {
			return
		}
	}
	var head any
	var static bool
	if s.levelKey != nil {
		head, static = s.levelKey(level)
	}
	if head == nil || !reflect.TypeOf(head).Comparable() {
		type levelIndex int
		head = levelIndex(level)
		static = false
	}
	key := listKey{head, count}
	if s.isActiveKey(key) {
		s.cycles++
		return
	}
	if static && s.misses[key] {
		return
	}
	before, cycles := len(s.items), s.cycles
	s.pushActiveKey(key)
	defer s.popActiveKey(key)
	gt, it := s.trackersAt(depth)
	for gi := range count {
		if depth > 0 && s.remaining <= 0 {
			return
		}
		gid, n := s.groupInfo(level, gi)
		group := gt.Next(gid)
		it.Reset()
		start := len(s.items)
		for ii := range n {
			if depth > 0 {
				if s.remaining <= 0 {
					return
				}
				s.remaining--
			}
			meta := s.entryMeta(level, gi, ii)
			step := PathStep{Group: group, Entry: it.Next(meta.ID)}
			if depth == 0 {
				rootGroup, rootItem = gi, ii
			}
			if (depth == 0 || !meta.HasChildren) && (s.matches(meta.Label) || s.matches(meta.Value) || s.matches(meta.Description)) {
				match := FilteredEntry{
					Path:      EntryPath{Root: step},
					OrigGroup: rootGroup, OrigItem: rootItem,
					LevelIdx: level, GroupIdx: gi, ItemIdx: ii,
				}
				if depth > 0 {
					match.Promoted = true
					match.Category = category
					match.AncestorDisabled = disabled || meta.Disabled
					match.Path.Root = s.pathStack[0]
					match.deepStart = len(s.deepSteps)
					match.deepLen = depth
					s.deepSteps = append(s.deepSteps, s.pathStack[1:]...)
					s.deepSteps = append(s.deepSteps, step)
				}
				s.items = append(s.items, match)
			}
			if !meta.HasChildren || s.childrenOf == nil || s.remaining <= 0 {
				continue
			}
			child, ok := s.childrenOf(level, gi, ii, step)
			if !ok {
				continue
			}
			nextCategory := category
			if meta.Label != "" {
				nextCategory = meta.Label
			}
			s.pushPathStep(step)
			s.collect(child, 0, nextCategory, disabled || meta.Disabled, rootGroup, rootItem)
			s.popPathStep()
			// Recursion may have grown both tracker slices.
			gt, it = &s.groupTrackers[depth], &s.itemTrackers[depth]
		}
		if depth == 0 && len(s.items) > start {
			s.groups = append(s.groups, FilteredGroup{
				OrigGroup: gi, GroupKey: group, Start: start, Count: len(s.items) - start,
			})
		}
	}
	if static && depth > 0 && s.cycles == cycles && len(s.items) == before && s.remaining > 0 {
		if s.misses == nil {
			s.misses = make(map[listKey]bool)
		}
		s.misses[key] = true
	}
}

// Compile at most once, and keep short ASCII-only searches allocation-free.
func (s *menuSearch) matches(text string) bool {
	if text == "" {
		return false
	}
	if s.compiled.Empty() {
		if kernelbase.IsASCII(text) {
			return kernelbase.ContainsLower(text, s.query)
		}
		s.compiled = kernelbase.CompileLowerQuery(s.query)
	}
	return s.compiled.Match(text)
}
