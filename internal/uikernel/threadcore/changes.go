package threadcore

import (
	"crypto/sha256"
	"sort"
)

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
	changeFileAdded
	changeFileDeleted
	changeFileRenamed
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
	RootPath      string
	Scope         ChangeScope
	OldPath       string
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

// ChangeFileOrigin identifies one changed file's workspace, comparison scope,
// path, rename source, kind, and effective staging side.
type ChangeFileOrigin struct {
	RootPath     string
	Scope        ChangeScope
	Path         string
	OldPath      string
	Kind         ChangeFileKind
	AllowStaging bool
	Staged       bool
}

// ChangeFileIdentity pairs a file's origin with its content fingerprint without
// retaining source text allocations. When full diff text is present, optional
// display hints (Added, Deleted, LineCountHint, ByteSizeHint) are omitted from
// the fingerprint.
type ChangeFileIdentity struct {
	ChangeFileOrigin
	Revision      string
	FullText      bool
	HasOldText    bool
	HasNewText    bool
	OldSum        [sha256.Size]byte
	NewSum        [sha256.Size]byte
	Added         uint64
	Deleted       uint64
	LineCountHint int
	ByteSizeHint  int
}

// MakeChangeFileIdentity builds the canonical origin and content fingerprint
// for one changed file entry.
func MakeChangeFileIdentity(f ChangeFileMeta, allowStaging bool) ChangeFileIdentity {
	hasOld, hasNew := f.OldText != "", f.NewText != ""
	var fullText bool
	switch f.Kind {
	case changeFileAdded:
		fullText = hasNew && !hasOld
	case changeFileDeleted:
		fullText = hasOld && !hasNew
	case ChangeFileBinary:
		fullText = false
	default:
		fullText = hasOld && hasNew
	}
	id := ChangeFileIdentity{
		ChangeFileOrigin: ChangeFileOrigin{
			RootPath:     f.RootPath,
			Scope:        f.Scope,
			Path:         f.Path,
			OldPath:      f.OldPath,
			Kind:         f.Kind,
			AllowStaging: allowStaging,
			Staged:       allowStaging && f.Staged,
		},
		Revision:   f.Revision,
		FullText:   fullText,
		HasOldText: hasOld,
		HasNewText: hasNew,
	}
	if hasOld {
		id.OldSum = sha256.Sum256([]byte(f.OldText))
	}
	if hasNew {
		id.NewSum = sha256.Sum256([]byte(f.NewText))
	}
	if !fullText {
		id.Added = f.Added
		id.Deleted = f.Deleted
		id.LineCountHint = f.LineCountHint
		id.ByteSizeHint = f.ByteSizeHint
	}
	return id
}

// SameContent reports whether other matches id's unchanged file content.
// When allowStagingMove is true, Staged may differ only when AllowStaging is
// enabled and id carries an explicit revision or full diff text. When
// requireRevision is false, a revision-tag change is permitted when full diff
// text (or an uncounted single-side new-text snapshot on the same side) matches.
func (id ChangeFileIdentity) SameContent(other ChangeFileIdentity, allowStagingMove, requireRevision bool) bool {
	stagedMoved := id.Staged != other.Staged
	if stagedMoved {
		if !allowStagingMove || !id.AllowStaging || !other.AllowStaging || (id.Revision == "" && !id.FullText) {
			return false
		}
		other.Staged = id.Staged
	}
	if id.Revision != other.Revision {
		sameSideNewText := !stagedMoved && id.Kind == changeFileModified &&
			id.HasNewText && !id.HasOldText && id.Added == 0 && id.Deleted == 0
		if requireRevision || (!id.FullText && !sameSideNewText) {
			return false
		}
		other.Revision = id.Revision
	}
	return id == other
}

// ChangesReviewTracker holds pure, UI-independent per-entry viewed state,
// staged-duplicate expansion overrides, revision transition history, and
// large-file threshold caches for ChangesState. Its zero value is ready to use.
type ChangesReviewTracker struct {
	viewedEntries         map[string]viewedPath
	lastSeen              map[ChangeEntryKey]ChangeFileIdentity
	autoCollapsedByViewed map[ChangeEntryKey]bool
	expandedStaged        map[string]bool
	largeCache            map[ChangeEntryKey]changeLargeCacheEntry
	hasAllowStaging       bool
	allowStaging          bool
}

func (t *ChangesReviewTracker) effectiveStaged(staged bool) bool {
	if t != nil && t.hasAllowStaging && !t.allowStaging {
		return false
	}
	return staged
}

// A path has one persistent host token but can have two independent
// marks. Keep their provenance only while the host token still matches.
type viewedPath struct {
	host            string
	regular, staged viewedMark
}

type viewedMark struct {
	revision string
	identity ChangeFileIdentity
	hasID    bool
	set      bool
}

func (v *viewedPath) side(staged bool) *viewedMark {
	if staged {
		return &v.staged
	}
	return &v.regular
}

func storeViewed(viewed *map[string]string, path, token string) {
	if *viewed == nil {
		*viewed = make(map[string]string)
	}
	(*viewed)[path] = token
}

// IsViewed reports whether path is marked viewed for revision inside
// viewedRevisions. Empty path always returns false.
func IsViewed(viewedRevisions map[string]string, filePath, revision string) bool {
	if filePath == "" || viewedRevisions == nil {
		return false
	}
	return viewedRevisions[filePath] == RevisionToken(revision)
}

// SetViewed replaces the path mark. A host echo of a row action keeps
// the original side, even when both rows carry the same revision.
func (t *ChangesReviewTracker) SetViewed(revisions *map[string]string, path, revision string, viewed bool) {
	if path == "" || revisions == nil {
		return
	}
	token := RevisionToken(revision)
	if t != nil {
		if viewed {
			if (*revisions)[path] == token && (t.IsFileViewed(*revisions, path, revision, false) ||
				t.IsFileViewed(*revisions, path, revision, true)) {
				return
			}
			a, regular := t.lastSeen[ChangeEntryKey{Path: path}]
			b, staged := t.lastSeen[ChangeEntryKey{Path: path, Staged: true}]
			if regular && staged && a.Revision != b.Revision && (a.Revision == revision || b.Revision == revision) {
				t.SetFileViewed(revisions, path, revision, b.Revision == revision, true)
				return
			}
		}
		delete(t.viewedEntries, path)
	}
	if viewed {
		storeViewed(revisions, path, token)
	} else {
		delete(*revisions, path)
	}
}

// IsFileViewed reports whether (path, staged) is marked viewed for revision.
func (t *ChangesReviewTracker) IsFileViewed(revisions map[string]string, path, revision string, staged bool) bool {
	staged = t.effectiveStaged(staged)
	if t != nil {
		if v, ok := t.viewedEntries[path]; ok && v.host == revisions[path] {
			mark := v.side(staged)
			return mark.set && mark.revision == revision
		}
	}
	return IsViewed(revisions, path, revision)
}

// WasEntryViewedForToken checks the previous persistent token for one side.
func (t *ChangesReviewTracker) WasEntryViewedForToken(revisions map[string]string, path string, staged bool, token string) bool {
	staged = t.effectiveStaged(staged)
	if t != nil {
		if v, ok := t.viewedEntries[path]; ok && v.host == revisions[path] {
			mark := v.side(staged)
			return mark.set && RevisionToken(mark.revision) == token
		}
	}
	return path != "" && token != "" && revisions[path] == token
}

// SetFileViewed synchronizes a single row's mark with the caller's path map.
func (t *ChangesReviewTracker) SetFileViewed(revisions *map[string]string, path, revision string, staged, viewed bool) {
	if t == nil || revisions == nil || path == "" {
		return
	}
	staged = t.effectiveStaged(staged)
	prevHost := (*revisions)[path]
	v := t.viewedEntries[path]
	if v.host != prevHost {
		v = viewedPath{}
		if prevHost != "" {
			if otherRev, ok := t.lastSeen[ChangeEntryKey{Path: path, Staged: !staged}]; ok && RevisionToken(otherRev.Revision) == prevHost {
				*v.side(!staged) = viewedMark{revision: otherRev.Revision, set: true}
			}
		}
	}
	if viewed {
		id, hasID := t.lastSeen[ChangeEntryKey{Path: path, Staged: staged}]
		*v.side(staged) = viewedMark{revision: revision, identity: id, hasID: hasID, set: true}
		v.host = RevisionToken(revision)
	} else {
		*v.side(staged) = viewedMark{}
		other := v.side(!staged)
		if !other.set {
			delete(t.viewedEntries, path)
			delete(*revisions, path)
			return
		}
		v.host = RevisionToken(other.revision)
	}
	if t.viewedEntries == nil {
		t.viewedEntries = make(map[string]viewedPath)
	}
	t.viewedEntries[path] = v
	storeViewed(revisions, path, v.host)
}

// ReviewedCount returns how many files are currently marked viewed for their
// exact revision and staged group. In steady state it allocates zero memory.
func (t *ChangesReviewTracker) ReviewedCount(
	viewedRevisions map[string]string,
	count int,
	entryAt func(int) (filePath, revision string, staged bool),
) int {
	if count == 0 || len(viewedRevisions) == 0 {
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
	raw := key
	if t != nil && !key.Staged {
		_, regular := t.lastSeen[key]
		_, staged := t.lastSeen[ChangeEntryKey{Path: key.Path, Staged: true}]
		raw.Staged = staged && !regular
		if regular && staged && expanded != nil {
			t.pinStaged(*expanded, key.Path)
		}
	}
	t.writeExpansion(expanded, key, open)
	if t == nil {
		return
	}
	if byViewed {
		if t.autoCollapsedByViewed == nil {
			t.autoCollapsedByViewed = make(map[ChangeEntryKey]bool)
		}
		t.autoCollapsedByViewed[raw] = true
	} else if t.autoCollapsedByViewed != nil {
		delete(t.autoCollapsedByViewed, raw)
	}
}

// Preserve the staged row's inherited value before a regular row write.
func (t *ChangesReviewTracker) pinStaged(expanded map[string]bool, path string) {
	if _, ok := t.expandedStaged[path]; !ok {
		t.writeExpansion(nil, ChangeEntryKey{Path: path, Staged: true}, expanded[path])
	}
}

func (t *ChangesReviewTracker) writeExpansion(expanded *map[string]bool, key ChangeEntryKey, open bool) {
	if key.Staged {
		if t == nil {
			return
		}
		expanded = &t.expandedStaged
	}
	if expanded != nil {
		if *expanded == nil {
			*expanded = make(map[string]bool)
		}
		(*expanded)[key.Path] = open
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

// SyncRevisions detects revision changes on files, synchronizes viewed marks,
// and automatically re-expands previously viewed or viewed-collapsed non-large,
// non-noise entries. When non-nil, identityAt supplies precomputed per-snapshot
// file identities.
func (t *ChangesReviewTracker) SyncRevisions(
	viewedRevisions map[string]string,
	expanded *map[string]bool,
	count int,
	allowStaging bool,
	dupPaths map[string]bool,
	metaAt func(int) ChangeFileMeta,
	identityAt func(int) ChangeFileIdentity,
) {
	if t == nil {
		return
	}
	t.hasAllowStaging = true
	t.allowStaging = allowStaging
	if count == 0 {
		return
	}
	if t.lastSeen == nil {
		t.lastSeen = make(map[ChangeEntryKey]ChangeFileIdentity, count)
	}
	for i := range count {
		f := metaAt(i)
		if f.Path == "" {
			continue
		}
		effStaged := allowStaging && f.Staged
		key := ChangeEntryKey{Path: f.Path, Staged: effStaged}
		display := ChangeEntryKeyOf(f.Path, f.Staged, allowStaging, dupPaths)
		duplicate := allowStaging && dupPaths[f.Path]
		if !duplicate && effStaged {
			if open, ok := t.expandedStaged[f.Path]; ok {
				t.writeExpansion(expanded, display, open)
				delete(t.expandedStaged, f.Path)
			}
		}
		var content ChangeFileIdentity
		if identityAt != nil {
			content = identityAt(i)
		} else {
			content = MakeChangeFileIdentity(f, allowStaging)
		}
		prev, seen := t.lastSeen[key]
		if !seen && allowStaging && !duplicate {
			// A move has one side before and after. Never inherit a sibling's
			// mark when a pair splits or merges, even for equal revisions.
			from := ChangeEntryKey{Path: f.Path, Staged: !effStaged}
			if old, ok := t.lastSeen[from]; ok {
				marks, hasMarks := t.viewedEntries[f.Path]
				marksMatch := hasMarks && marks.host == viewedRevisions[f.Path]
				baseline := old
				if marksMatch {
					if m := marks.side(from.Staged); m.set && m.hasID {
						baseline = m.identity
					}
				}
				if baseline.SameContent(content, true, true) {
					if marksMatch {
						moved := *marks.side(from.Staged)
						if moved.hasID {
							moved.identity.Staged = effStaged
						}
						*marks.side(effStaged) = moved
						*marks.side(from.Staged) = viewedMark{}
						t.viewedEntries[f.Path] = marks
					}
					if t.autoCollapsedByViewed[from] {
						t.autoCollapsedByViewed[key] = true
						delete(t.autoCollapsedByViewed, from)
					}
					delete(t.lastSeen, from)
				}
			}
		}
		if seen && prev.RootPath == content.RootPath && prev.Scope == content.Scope && prev.Revision != f.Revision {
			wasAuto := t.autoCollapsedByViewed[key]
			wasViewed := t.WasEntryViewedForToken(viewedRevisions, f.Path, effStaged, RevisionToken(prev.Revision))
			delete(t.autoCollapsedByViewed, key)
			baseName := f.BaseName
			if baseName == "" {
				baseName = PathBaseOrTitle(f.Path, "")
			}
			if (wasAuto || wasViewed) &&
				!t.IsEntryLarge(display, f.Revision, f.LineCountHint, f.ByteSizeHint, f.OldText, f.NewText) &&
				!IsNoiseChangeName(baseName, f.IsGenerated) {
				if duplicate && !effStaged && expanded != nil {
					t.pinStaged(*expanded, f.Path)
				}
				t.writeExpansion(expanded, display, true)
			}
		}
		if marks, ok := t.viewedEntries[f.Path]; ok && marks.host == viewedRevisions[f.Path] {
			if m := marks.side(effStaged); m.set && m.hasID && !m.identity.SameContent(content, false, true) {
				// Keep the host token while clearing this side so a cross-origin
				// or mutated entry never falls back to an older workspace mark.
				*m = viewedMark{}
				t.viewedEntries[f.Path] = marks
			}
		}
		t.lastSeen[key] = content
	}
}

// PruneStale drops display caches by display key and revision history by
// raw side. A transient empty snapshot retains only host-bound viewed marks.
func (t *ChangesReviewTracker) PruneStale(liveDisplayKeys, liveEntryKeys map[ChangeEntryKey]bool) {
	if t == nil {
		return
	}
	if len(liveDisplayKeys) == 0 && len(liveEntryKeys) == 0 {
		clear(t.lastSeen)
		clear(t.autoCollapsedByViewed)
		clear(t.largeCache)
		clear(t.expandedStaged)
		return
	}
	for path, v := range t.viewedEntries {
		regular := liveEntryKeys[ChangeEntryKey{Path: path}]
		staged := liveEntryKeys[ChangeEntryKey{Path: path, Staged: true}]
		if !regular && !staged {
			delete(t.viewedEntries, path)
		} else if regular != staged && v.side(!staged).set {
			// Keep the host token even if the remaining side is unread.
			// Otherwise it would inherit the departed side's mark.
			*v.side(!staged) = viewedMark{}
			t.viewedEntries[path] = v
		}
	}
	for k := range t.lastSeen {
		if !liveEntryKeys[k] {
			delete(t.lastSeen, k)
		}
	}
	for k := range t.autoCollapsedByViewed {
		if !liveEntryKeys[k] {
			delete(t.autoCollapsedByViewed, k)
		}
	}
	for k := range t.largeCache {
		if !liveDisplayKeys[k] {
			delete(t.largeCache, k)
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
// most maxCap remain. The slice is scratch and may be overwritten.
// Read evictions only through the callback.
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
