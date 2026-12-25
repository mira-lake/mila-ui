package threadcore

import "sort"

// ChangeScope identifies the comparison range displayed by ChangesPanel.
type ChangeScope string

// Canonical comparison scopes for ChangesPanel.
const (
	ChangeScopeUncommitted ChangeScope = "uncommitted"
	ChangeScopeBranch      ChangeScope = "branch"
	ChangeScopeTurn        ChangeScope = "turn"
	ChangeScopeCommit      ChangeScope = "commit"
)

// ChangeFileKind classifies the type of modification represented by a changed file.
type ChangeFileKind uint8

// Canonical changed file kinds.
const (
	changeFileModified ChangeFileKind = iota
	_
	_
	_
	ChangeFileBinary
)

// Threshold constants governing revision sentinels, large-file diff collapse,
// and warm collapsed diff entry pooling.
const (
	ChangesEmptyRevisionSentinel = "*"
	ChangesLargeFileLines        = 500
	ChangesLargeFileBytes        = 128 * 1024
	ChangesCollapsedDiffPoolCap  = 8
)

var defaultChangeScopes = [...]ChangeScope{
	ChangeScopeUncommitted,
	ChangeScopeBranch,
	ChangeScopeTurn,
	ChangeScopeCommit,
}

// ChangeEntryKey uniquely addresses a changed file entry by literal path and
// staged/unstaged identity without delimiter collisions or string allocation.
type ChangeEntryKey struct {
	Path   string
	Staged bool
}

// ChangeEntryKeyOf constructs the canonical ChangeEntryKey for a file entry.
// When allowStaging is true and the path exists in both staged and unstaged
// groups (dupPaths[path] == true), staged entries receive Staged: true; all
// other entries use Staged: false.
func ChangeEntryKeyOf(filePath string, staged, allowStaging bool, dupPaths map[string]bool) ChangeEntryKey {
	return ChangeEntryKey{
		Path:   filePath,
		Staged: allowStaging && staged && dupPaths[filePath],
	}
}

// ChangeFileElementKey returns a collision-free length-prefixed UI element key
// distinguishing staged duplicate entries from regular file entries.
func ChangeFileElementKey(key ChangeEntryKey) string {
	if key.Staged {
		return EncodeCompositeKey("s", key.Path)
	}
	return EncodeCompositeKey("f", key.Path)
}

// ChangesDiffKey identifies the cached diff buffer snapshot for a changed file.
// OldText and NewText are populated only when Revision is empty.
type ChangesDiffKey struct {
	Path             string
	Revision         string
	Language         string
	IgnoreWhitespace bool
	OldLen           int
	NewLen           int
	OldText          string
	NewText          string
}

// MakeChangesDiffKey builds a ChangesDiffKey for cache invalidation checks.
func MakeChangesDiffKey(filePath, revision, language string, ignoreWhitespace bool, oldText, newText string) ChangesDiffKey {
	k := ChangesDiffKey{
		Path:             filePath,
		Revision:         revision,
		Language:         language,
		IgnoreWhitespace: ignoreWhitespace,
		OldLen:           len(oldText),
		NewLen:           len(newText),
	}
	if revision == "" {
		k.OldText = oldText
		k.NewText = newText
	}
	return k
}

// DiffContentChanged reports whether the underlying file content identity
// changed between prev and next (ignoring presentation flags like whitespace).
func (k ChangesDiffKey) ContentChanged(next ChangesDiffKey) bool {
	return k.Revision != next.Revision ||
		k.OldLen != next.OldLen ||
		k.NewLen != next.NewLen ||
		k.OldText != next.OldText ||
		k.NewText != next.NewText
}

// RevisionToken returns revision when non-empty, or ChangesEmptyRevisionSentinel.
func RevisionToken(revision string) string {
	if revision == "" {
		return ChangesEmptyRevisionSentinel
	}
	return revision
}

type changeLargeCacheKey struct {
	revision      string
	lineCountHint int
	byteSizeHint  int
	oldLen        int
	newLen        int
}

type changeLargeCacheEntry struct {
	key     changeLargeCacheKey
	isLarge bool
}

// ChangeFileMeta carries the UI-free metadata of one changed file entry for
// revision sync, large-file classification, and review progress counting.
type ChangeFileMeta struct {
	Path          string
	BaseName      string
	Kind          ChangeFileKind
	Revision      string
	Staged        bool
	IsTest        bool
	IsGenerated   bool
	Added         uint64
	Deleted       uint64
	LineCountHint int
	ByteSizeHint  int
	OldText       string
	NewText       string
}

// ChangesReviewTracker holds pure, UI-independent per-entry viewed state,
// staged-duplicate expansion overrides, revision transition history, and
// large-file threshold caches for ChangesState. Its zero value is ready to use.
type ChangesReviewTracker struct {
	viewedEntries         map[ChangeEntryKey]string
	blockedViewedFallback map[ChangeEntryKey]string
	lastSeenRev           map[ChangeEntryKey]string
	autoCollapsedByViewed map[ChangeEntryKey]bool
	expandedStaged        map[string]bool
	largeCache            map[ChangeEntryKey]changeLargeCacheEntry
}

func writeViewedRevision(viewedRevisions *map[string]string, filePath, revision string) {
	if *viewedRevisions == nil {
		*viewedRevisions = make(map[string]string)
	}
	(*viewedRevisions)[filePath] = RevisionToken(revision)
}

// IsViewed reports whether path is marked viewed for revision inside
// viewedRevisions. Empty path always returns false.
func IsViewed(viewedRevisions map[string]string, filePath, revision string) bool {
	if filePath == "" || viewedRevisions == nil {
		return false
	}
	return viewedRevisions[filePath] == RevisionToken(revision)
}

// SetViewed updates the revision-bound viewed mark for filePath in
// viewedRevisions and clears any entry-level overrides when viewed is false.
func (t *ChangesReviewTracker) SetViewed(viewedRevisions *map[string]string, filePath, revision string, viewed bool) {
	if filePath == "" || viewedRevisions == nil {
		return
	}
	if t != nil && t.blockedViewedFallback != nil {
		delete(t.blockedViewedFallback, ChangeEntryKey{Path: filePath, Staged: false})
		delete(t.blockedViewedFallback, ChangeEntryKey{Path: filePath, Staged: true})
	}
	if !viewed {
		delete(*viewedRevisions, filePath)
		if t != nil && t.viewedEntries != nil {
			delete(t.viewedEntries, ChangeEntryKey{Path: filePath, Staged: false})
			delete(t.viewedEntries, ChangeEntryKey{Path: filePath, Staged: true})
		}
		return
	}
	writeViewedRevision(viewedRevisions, filePath, revision)
}

// IsFileViewed reports whether (filePath, staged) is marked viewed for exact
// revision. Entry-level state takes precedence over path-only viewedRevisions.
func (t *ChangesReviewTracker) IsFileViewed(viewedRevisions map[string]string, filePath, revision string, staged bool) bool {
	if filePath == "" {
		return false
	}
	key := ChangeEntryKey{Path: filePath, Staged: staged}
	if t != nil && t.viewedEntries != nil {
		if rev, ok := t.viewedEntries[key]; ok {
			return rev == revision
		}
		if _, other := t.viewedEntries[ChangeEntryKey{Path: filePath, Staged: !staged}]; other {
			return false
		}
	}
	if t != nil && t.blockedViewedFallback != nil {
		if blockedRev, blocked := t.blockedViewedFallback[key]; blocked && RevisionToken(blockedRev) == RevisionToken(revision) {
			return false
		}
	}
	return IsViewed(viewedRevisions, filePath, revision)
}

// WasEntryViewedForToken reports whether (filePath, staged) was marked viewed
// under prevToken.
func (t *ChangesReviewTracker) WasEntryViewedForToken(viewedRevisions map[string]string, filePath string, staged bool, prevToken string) bool {
	if filePath == "" {
		return false
	}
	key := ChangeEntryKey{Path: filePath, Staged: staged}
	if t != nil && t.viewedEntries != nil {
		if rev, ok := t.viewedEntries[key]; ok {
			return RevisionToken(rev) == prevToken
		}
		if _, other := t.viewedEntries[ChangeEntryKey{Path: filePath, Staged: !staged}]; other {
			return false
		}
	}
	if t != nil && t.blockedViewedFallback != nil {
		if blockedRev, blocked := t.blockedViewedFallback[key]; blocked && RevisionToken(blockedRev) == prevToken {
			return false
		}
	}
	return viewedRevisions != nil && viewedRevisions[filePath] == prevToken
}

// SetFileViewed updates entry-level viewed state for (filePath, staged) and
// synchronizes the caller-visible viewedRevisions map.
func (t *ChangesReviewTracker) SetFileViewed(viewedRevisions *map[string]string, filePath, revision string, staged, viewed bool) {
	if t == nil || viewedRevisions == nil || filePath == "" {
		return
	}
	key := ChangeEntryKey{Path: filePath, Staged: staged}
	otherKey := ChangeEntryKey{Path: filePath, Staged: !staged}
	if t.blockedViewedFallback != nil {
		if blockedRev, blocked := t.blockedViewedFallback[key]; blocked {
			delete(t.blockedViewedFallback, key)
			if _, hasOther := t.viewedEntries[otherKey]; !hasOther &&
				*viewedRevisions != nil && (*viewedRevisions)[filePath] == RevisionToken(blockedRev) {
				if t.viewedEntries == nil {
					t.viewedEntries = make(map[ChangeEntryKey]string)
				}
				t.viewedEntries[otherKey] = blockedRev
			}
		}
	}
	if !viewed {
		if t.viewedEntries != nil {
			delete(t.viewedEntries, key)
		}
		if otherRev, hasOther := t.viewedEntries[otherKey]; hasOther {
			writeViewedRevision(viewedRevisions, filePath, otherRev)
		} else {
			if *viewedRevisions != nil {
				delete(*viewedRevisions, filePath)
			}
			if t.blockedViewedFallback != nil {
				delete(t.blockedViewedFallback, otherKey)
			}
		}
		return
	}
	if t.viewedEntries == nil {
		t.viewedEntries = make(map[ChangeEntryKey]string)
	}
	t.viewedEntries[key] = revision
	if t.blockedViewedFallback != nil {
		delete(t.blockedViewedFallback, otherKey)
	}
	writeViewedRevision(viewedRevisions, filePath, revision)
}

// ReviewedCount returns how many files are currently marked viewed for their
// exact revision and staged group. In steady state it allocates zero memory.
func (t *ChangesReviewTracker) ReviewedCount(
	viewedRevisions map[string]string,
	count int,
	entryAt func(int) (filePath, revision string, staged bool),
) int {
	if count == 0 {
		return 0
	}
	if len(viewedRevisions) == 0 && (t == nil || len(t.viewedEntries) == 0) {
		return 0
	}
	reviewed := 0
	for i := range count {
		p, rev, staged := entryAt(i)
		if t.IsFileViewed(viewedRevisions, p, rev, staged) {
			reviewed++
		}
	}
	return reviewed
}

// IsExpanded reports the explicit expand/collapse override stored for filePath.
func IsExpanded(expanded map[string]bool, filePath string) bool {
	if filePath == "" || expanded == nil {
		return false
	}
	return expanded[filePath]
}

// SetExpanded sets an explicit expand/collapse override for filePath and clears
// any automatic viewed-collapse markers and staged-duplicate overrides.
func (t *ChangesReviewTracker) SetExpanded(expanded *map[string]bool, filePath string, open bool) {
	if filePath == "" || expanded == nil {
		return
	}
	if *expanded == nil {
		*expanded = make(map[string]bool)
	}
	(*expanded)[filePath] = open
	if t != nil {
		if t.autoCollapsedByViewed != nil {
			delete(t.autoCollapsedByViewed, ChangeEntryKey{Path: filePath, Staged: false})
			delete(t.autoCollapsedByViewed, ChangeEntryKey{Path: filePath, Staged: true})
		}
		if t.expandedStaged != nil {
			delete(t.expandedStaged, filePath)
		}
	}
}

// SetEntryExpanded updates expand/collapse state for a specific entry key,
// storing staged duplicates independently from the caller-visible expanded map.
func (t *ChangesReviewTracker) SetEntryExpanded(expanded *map[string]bool, key ChangeEntryKey, open, byViewed bool) {
	if key.Path == "" {
		return
	}
	if key.Staged {
		if t != nil {
			if t.expandedStaged == nil {
				t.expandedStaged = make(map[string]bool)
			}
			t.expandedStaged[key.Path] = open
		}
	} else if expanded != nil {
		if *expanded == nil {
			*expanded = make(map[string]bool)
		}
		(*expanded)[key.Path] = open
	}
	if t == nil {
		return
	}
	if byViewed {
		if t.autoCollapsedByViewed == nil {
			t.autoCollapsedByViewed = make(map[ChangeEntryKey]bool)
		}
		t.autoCollapsedByViewed[key] = true
	} else if t.autoCollapsedByViewed != nil {
		delete(t.autoCollapsedByViewed, key)
	}
}

// ResolveEntryExpanded reports whether key is currently expanded.
func (t *ChangesReviewTracker) ResolveEntryExpanded(expanded map[string]bool, key ChangeEntryKey) bool {
	if key.Path == "" {
		return false
	}
	if key.Staged && t != nil && t.expandedStaged != nil {
		if v, ok := t.expandedStaged[key.Path]; ok {
			return v
		}
	}
	if expanded != nil {
		if v, ok := expanded[key.Path]; ok {
			return v
		}
	}
	return false
}

// IsEntryLarge reports whether a file exceeds the large-file byte or line-count
// thresholds, memoizing counted line checks when revision is non-empty. Entries
// without an explicit revision bypass the line-count cache so same-length
// content updates across the line threshold never reuse stale layout decisions.
func (t *ChangesReviewTracker) IsEntryLarge(key ChangeEntryKey, revision string, lineCountHint, byteSizeHint int, oldText, newText string) bool {
	byteSize := byteSizeHint
	if byteSize <= 0 {
		byteSize = max(len(oldText), len(newText))
	}
	if byteSize > ChangesLargeFileBytes {
		return true
	}
	if lineCountHint > 0 {
		return lineCountHint > ChangesLargeFileLines
	}
	if revision == "" {
		return max(CountTextLines(oldText), CountTextLines(newText)) > ChangesLargeFileLines
	}
	cacheKey := changeLargeCacheKey{
		revision:      revision,
		lineCountHint: lineCountHint,
		byteSizeHint:  byteSizeHint,
		oldLen:        len(oldText),
		newLen:        len(newText),
	}
	if t != nil && key.Path != "" {
		if cached, ok := t.largeCache[key]; ok && cached.key == cacheKey {
			return cached.isLarge
		}
	}
	large := max(CountTextLines(oldText), CountTextLines(newText)) > ChangesLargeFileLines
	if t != nil && key.Path != "" {
		if t.largeCache == nil {
			t.largeCache = make(map[ChangeEntryKey]changeLargeCacheEntry)
		}
		t.largeCache[key] = changeLargeCacheEntry{key: cacheKey, isLarge: large}
	}
	return large
}

// SyncRevisions detects revision changes on files and automatically re-expands
// previously viewed or viewed-collapsed non-large, non-noise entries.
func (t *ChangesReviewTracker) SyncRevisions(
	viewedRevisions map[string]string,
	expanded *map[string]bool,
	count int,
	allowStaging bool,
	dupPaths map[string]bool,
	metaAt func(int) ChangeFileMeta,
) {
	if t == nil || count == 0 {
		return
	}
	if t.lastSeenRev == nil {
		t.lastSeenRev = make(map[ChangeEntryKey]string, count)
	}
	for i := range count {
		f := metaAt(i)
		if f.Path == "" {
			continue
		}
		key := ChangeEntryKeyOf(f.Path, f.Staged, allowStaging, dupPaths)
		tok := RevisionToken(f.Revision)
		if prev, ok := t.lastSeenRev[key]; ok && prev != tok {
			wasAuto := t.autoCollapsedByViewed[key]
			wasViewed := t.WasEntryViewedForToken(viewedRevisions, f.Path, f.Staged, prev)
			if t.autoCollapsedByViewed != nil {
				delete(t.autoCollapsedByViewed, key)
			}
			baseName := f.BaseName
			if baseName == "" {
				baseName = PathBaseOrTitle(f.Path, "")
			}
			if (wasAuto || wasViewed) &&
				!t.IsEntryLarge(key, f.Revision, f.LineCountHint, f.ByteSizeHint, f.OldText, f.NewText) &&
				!IsNoiseChangeName(baseName, f.IsGenerated) {
				t.SetEntryExpanded(expanded, key, true, false)
			}
		}
		t.lastSeenRev[key] = tok
	}
}

// PruneStale removes cached revision, auto-collapse, large-file, private
// staged-expansion, and entry-level viewed overrides absent from the active
// snapshot while leaving caller-owned persistent ViewedRevisions untouched.
// liveDisplayKeys contains canonical display keys from ChangeEntryKeyOf (used
// for revision/auto-collapse/large-file caches and staged-duplicate expansion
// keys), whereas liveEntryKeys contains raw (path, staged) entry keys so
// standalone staged files are not evicted from entry-level viewed state.
func (t *ChangesReviewTracker) PruneStale(liveDisplayKeys, liveEntryKeys map[ChangeEntryKey]bool) {
	if t == nil {
		return
	}
	if len(liveDisplayKeys) == 0 && len(liveEntryKeys) == 0 {
		// Preserve sibling fallback blocks with raw revisions before clearing
		// private entry marks so a transient empty snapshot never flips an
		// unviewed sibling via persistent path-level ViewedRevisions.
		for k, rev := range t.viewedEntries {
			other := ChangeEntryKey{Path: k.Path, Staged: !k.Staged}
			if _, otherViewed := t.viewedEntries[other]; !otherViewed {
				if t.blockedViewedFallback == nil {
					t.blockedViewedFallback = make(map[ChangeEntryKey]string)
				}
				t.blockedViewedFallback[other] = rev
			}
		}
		clear(t.lastSeenRev)
		clear(t.autoCollapsedByViewed)
		clear(t.largeCache)
		clear(t.viewedEntries)
		clear(t.expandedStaged)
		return
	}
	for k := range t.blockedViewedFallback {
		if !liveEntryKeys[k] && !liveEntryKeys[ChangeEntryKey{Path: k.Path, Staged: !k.Staged}] {
			delete(t.blockedViewedFallback, k)
		}
	}
	for k := range t.lastSeenRev {
		if !liveDisplayKeys[k] {
			delete(t.lastSeenRev, k)
		}
	}
	for k := range t.autoCollapsedByViewed {
		if !liveDisplayKeys[k] {
			delete(t.autoCollapsedByViewed, k)
		}
	}
	for k := range t.largeCache {
		if !liveDisplayKeys[k] {
			delete(t.largeCache, k)
		}
	}
	for k, rev := range t.viewedEntries {
		if !liveEntryKeys[k] {
			other := ChangeEntryKey{Path: k.Path, Staged: !k.Staged}
			if liveEntryKeys[other] {
				if _, otherViewed := t.viewedEntries[other]; !otherViewed {
					if t.blockedViewedFallback == nil {
						t.blockedViewedFallback = make(map[ChangeEntryKey]string)
					}
					t.blockedViewedFallback[other] = rev
				}
			}
			delete(t.viewedEntries, k)
		}
	}
	for p := range t.expandedStaged {
		if !liveDisplayKeys[ChangeEntryKey{Path: p, Staged: true}] {
			delete(t.expandedStaged, p)
		}
	}
}

// DiffPoolEntryMeta represents one collapsed diff pool candidate for LRU
// eviction.
type DiffPoolEntryMeta struct {
	Key      ChangeEntryKey
	LastUsed uint64
}

// EvictCollapsedPool invokes evict for the oldest entries in collapsed until at
// most maxCap remain. The slice may be reordered in place without allocating.
func EvictCollapsedPool(collapsed []DiffPoolEntryMeta, maxCap int, evict func(ChangeEntryKey)) {
	if maxCap < 0 {
		maxCap = 0
	}
	n := len(collapsed)
	if n <= maxCap {
		return
	}
	if maxCap == 0 {
		if evict != nil {
			for i := range n {
				evict(collapsed[i].Key)
			}
		}
		return
	}
	if maxCap <= 32 {
		// Retain the maxCap most recently used entries in collapsed[:maxCap]
		// in O(n * maxCap) time with zero allocations.
		minIdx := 0
		for i := 1; i < maxCap; i++ {
			if collapsed[i].LastUsed < collapsed[minIdx].LastUsed {
				minIdx = i
			}
		}
		for i := maxCap; i < n; i++ {
			if collapsed[i].LastUsed > collapsed[minIdx].LastUsed {
				if evict != nil {
					evict(collapsed[minIdx].Key)
				}
				collapsed[minIdx] = collapsed[i]
				minIdx = 0
				for j := 1; j < maxCap; j++ {
					if collapsed[j].LastUsed < collapsed[minIdx].LastUsed {
						minIdx = j
					}
				}
			} else if evict != nil {
				evict(collapsed[i].Key)
			}
		}
		return
	}
	sort.Slice(collapsed, func(i, j int) bool {
		return collapsed[i].LastUsed < collapsed[j].LastUsed
	})
	if evict != nil {
		for i := range n - maxCap {
			evict(collapsed[i].Key)
		}
	}
}
