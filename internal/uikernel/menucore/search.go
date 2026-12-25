package menucore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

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
	groups        []FilteredGroup
	items         []FilteredEntry
	deepSteps     []PathStep
	pathStack     []PathStep
	activePath    []any
	activeSet     map[any]struct{}
	activePeak    int
	groupTrackers []OccurrenceTracker
	itemTrackers  []OccurrenceTracker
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

// Items returns the slice of matched entries belonging to group g.
func (s *SearchScratch) Items(g FilteredGroup) []FilteredEntry {
	if s == nil || g.Start < 0 || g.Count <= 0 || g.Start+g.Count > len(s.items) {
		return nil
	}
	return s.items[g.Start : g.Start+g.Count]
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

func (s *SearchScratch) isActiveKey(key any) bool {
	if key == nil {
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

func (s *SearchScratch) pushActiveKey(key any) {
	if key == nil {
		return
	}
	if s.activeSet == nil && len(s.activePath) >= activeSetPromoteThreshold {
		s.activeSet = make(map[any]struct{}, len(s.activePath)*2)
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

func (s *SearchScratch) popActiveKey(key any) {
	if key == nil {
		return
	}
	last := len(s.activePath) - 1
	s.activePath[last] = nil
	s.activePath = s.activePath[:last]
	if s.activeSet != nil {
		delete(s.activeSet, key)
	}
}

// FilterGroups recursively filters a submenu tree against query (matching case-
// insensitively across Label, Value, and Description), promoting matching
// descendant leaves with their owning category label and ancestor Disabled
// state. Active-path cycle detection via levelKey allows arbitrary finite
// acyclic depths and shared DAG subtrees while stopping cleanly on true cycles.
func FilterGroups(
	scratch *SearchScratch,
	query string,
	groupCount func(levelIdx int) int,
	groupInfo func(levelIdx, gi int) (id string, itemCount int),
	entryMeta func(levelIdx, gi, ii int) SearchEntryMeta,
	levelKey func(levelIdx int) any,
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
	var rootKey any
	if levelKey != nil {
		rootKey = levelKey(0)
		scratch.pushActiveKey(rootKey)
		defer scratch.popActiveKey(rootKey)
	}
	gt, it := scratch.trackersAt(0)
	for gi := range rootGroups {
		gid, itemCount := groupInfo(0, gi)
		gKey := gt.Next(gid)
		it.Reset()
		start := len(scratch.items)
		for ii := range itemCount {
			meta := entryMeta(0, gi, ii)
			eKey := it.Next(meta.ID)
			own := entryMatchesFold(meta, q)
			step := PathStep{Group: gKey, Entry: eKey}
			if meta.HasChildren {
				if own {
					scratch.items = append(scratch.items, FilteredEntry{
						Path:      EntryPath{Root: step},
						OrigGroup: gi,
						OrigItem:  ii,
						LevelIdx:  0,
						GroupIdx:  gi,
						ItemIdx:   ii,
					})
				}
				if childrenOf != nil {
					if childLevel, ok := childrenOf(0, gi, ii, step); ok {
						scratch.pushPathStep(step)
						collectMatchingLeaves(
							scratch, childLevel, q, meta.Label, meta.Disabled,
							gi, ii, 1, groupCount, groupInfo, entryMeta, levelKey, childrenOf,
						)
						scratch.popPathStep()
						// Re-index trackers in case deeper recursion grew the backing slices.
						gt, it = &scratch.groupTrackers[0], &scratch.itemTrackers[0]
					}
				}
				continue
			}
			if own {
				scratch.items = append(scratch.items, FilteredEntry{
					Path:      EntryPath{Root: step},
					OrigGroup: gi,
					OrigItem:  ii,
					LevelIdx:  0,
					GroupIdx:  gi,
					ItemIdx:   ii,
				})
			}
		}
		if count := len(scratch.items) - start; count > 0 {
			scratch.groups = append(scratch.groups, FilteredGroup{
				OrigGroup: gi,
				GroupKey:  gKey,
				Start:     start,
				Count:     count,
			})
		}
	}
	// Resolve Deep slice views after scratch.deepSteps has finished growing so
	// appends inside collectMatchingLeaves cannot invalidate earlier slice headers.
	for i := range scratch.items {
		it := &scratch.items[i]
		if it.deepLen > 0 {
			it.Path.Deep = scratch.deepSteps[it.deepStart : it.deepStart+it.deepLen : it.deepStart+it.deepLen]
		}
	}
	return scratch.groups
}

func collectMatchingLeaves(
	scratch *SearchScratch,
	levelIdx int,
	q, category string,
	ancestorDisabled bool,
	origGroup, origItem, depth int,
	groupCount func(levelIdx int) int,
	groupInfo func(levelIdx, gi int) (id string, itemCount int),
	entryMeta func(levelIdx, gi, ii int) SearchEntryMeta,
	levelKey func(levelIdx int) any,
	childrenOf func(levelIdx, gi, ii int, via PathStep) (childLevelIdx int, ok bool),
) {
	var key any
	if levelKey != nil {
		key = levelKey(levelIdx)
		if scratch.isActiveKey(key) {
			return
		}
		scratch.pushActiveKey(key)
		defer scratch.popActiveKey(key)
	}
	gCount := groupCount(levelIdx)
	if gCount <= 0 {
		return
	}
	gt, it := scratch.trackersAt(depth)
	for gi := range gCount {
		gid, itemCount := groupInfo(levelIdx, gi)
		gKey := gt.Next(gid)
		it.Reset()
		for ii := range itemCount {
			meta := entryMeta(levelIdx, gi, ii)
			eKey := it.Next(meta.ID)
			childDisabled := ancestorDisabled || meta.Disabled
			step := PathStep{Group: gKey, Entry: eKey}
			if meta.HasChildren {
				if childrenOf != nil {
					nextCategory := category
					if meta.Label != "" {
						nextCategory = meta.Label
					}
					if childLevel, ok := childrenOf(levelIdx, gi, ii, step); ok {
						scratch.pushPathStep(step)
						collectMatchingLeaves(
							scratch, childLevel, q, nextCategory, childDisabled,
							origGroup, origItem, depth+1, groupCount, groupInfo, entryMeta, levelKey, childrenOf,
						)
						scratch.popPathStep()
						// Re-index trackers in case deeper recursion grew the backing slices.
						gt, it = &scratch.groupTrackers[depth], &scratch.itemTrackers[depth]
					}
				}
				continue
			}
			if !entryMatchesFold(meta, q) {
				continue
			}
			deepStart := len(scratch.deepSteps)
			scratch.deepSteps = append(scratch.deepSteps, scratch.pathStack[1:]...)
			scratch.deepSteps = append(scratch.deepSteps, step)
			deepLen := len(scratch.deepSteps) - deepStart
			scratch.items = append(scratch.items, FilteredEntry{
				Path:             EntryPath{Root: scratch.pathStack[0]},
				OrigGroup:        origGroup,
				OrigItem:         origItem,
				LevelIdx:         levelIdx,
				GroupIdx:         gi,
				ItemIdx:          ii,
				AncestorDisabled: childDisabled,
				Category:         category,
				Promoted:         true,
				deepStart:        deepStart,
				deepLen:          deepLen,
			})
		}
	}
}

func entryMatchesFold(e SearchEntryMeta, lowerNeedle string) bool {
	return kernelbase.ContainsLower(e.Label, lowerNeedle) ||
		kernelbase.ContainsLower(e.Value, lowerNeedle) ||
		kernelbase.ContainsLower(e.Description, lowerNeedle)
}
