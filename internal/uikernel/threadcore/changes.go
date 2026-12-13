package threadcore

import (
	"cmp"

	"sort"
	"strconv"
	"strings"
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
	ChangeFileModified ChangeFileKind = iota
	ChangeFileAdded
	ChangeFileDeleted
	ChangeFileRenamed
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
	lastSeenRev           map[ChangeEntryKey]string
	autoCollapsedByViewed map[ChangeEntryKey]bool
	expandedStaged        map[string]bool
	largeCache            map[ChangeEntryKey]changeLargeCacheEntry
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
	if !viewed {
		delete(*viewedRevisions, filePath)
		if t != nil && t.viewedEntries != nil {
			delete(t.viewedEntries, ChangeEntryKey{Path: filePath, Staged: false})
			delete(t.viewedEntries, ChangeEntryKey{Path: filePath, Staged: true})
		}
		return
	}
	if *viewedRevisions == nil {
		*viewedRevisions = make(map[string]string)
	}
	(*viewedRevisions)[filePath] = RevisionToken(revision)
}

// IsFileViewed reports whether (filePath, staged) is marked viewed for exact
// revision. Entry-level state takes precedence over path-only viewedRevisions.
func (t *ChangesReviewTracker) IsFileViewed(viewedRevisions map[string]string, filePath, revision string, staged bool) bool {
	if filePath == "" {
		return false
	}
	if t != nil && t.viewedEntries != nil {
		if rev, ok := t.viewedEntries[ChangeEntryKey{Path: filePath, Staged: staged}]; ok {
			return rev == revision
		}
		if _, other := t.viewedEntries[ChangeEntryKey{Path: filePath, Staged: !staged}]; other {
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
	if t != nil && t.viewedEntries != nil {
		if rev, ok := t.viewedEntries[ChangeEntryKey{Path: filePath, Staged: staged}]; ok {
			return RevisionToken(rev) == prevToken
		}
		if _, other := t.viewedEntries[ChangeEntryKey{Path: filePath, Staged: !staged}]; other {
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
	if !viewed {
		if t.viewedEntries != nil {
			delete(t.viewedEntries, key)
		}
		if otherRev, hasOther := t.viewedEntries[otherKey]; hasOther {
			t.SetViewed(viewedRevisions, filePath, otherRev, true)
		} else if *viewedRevisions != nil {
			delete(*viewedRevisions, filePath)
		}
		return
	}
	if t.viewedEntries == nil {
		t.viewedEntries = make(map[ChangeEntryKey]string)
	}
	t.viewedEntries[key] = revision
	t.SetViewed(viewedRevisions, filePath, revision, true)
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
		clear(t.lastSeenRev)
		clear(t.autoCollapsedByViewed)
		clear(t.largeCache)
		clear(t.viewedEntries)
		clear(t.expandedStaged)
		return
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
	for k := range t.viewedEntries {
		if !liveEntryKeys[k] {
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
type DiffPoolEntryMeta[K comparable] struct {
	Key      K
	LastUsed uint64
}

// EvictCollapsedPool invokes evict for the oldest entries in collapsed until at
// most maxCap remain. The slice may be reordered in place without allocating.
func EvictCollapsedPool[K comparable](collapsed []DiffPoolEntryMeta[K], maxCap int, evict func(K)) {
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
	sort.Slice(collapsed, func(_i, _j int) bool {
		return func(a, b DiffPoolEntryMeta[K]) int {
			return cmp.Compare(a.LastUsed, b.LastUsed)
		}(collapsed[_i], collapsed[_j]) < 0
	},
	)
	if evict != nil {
		for i := range n - maxCap {
			evict(collapsed[i].Key)
		}
	}
}

// ActiveChangeScope resolves the effective scope when scope or options may be empty.
func ActiveChangeScope[S ~string](scope S, options []S) S {
	if scope != "" {
		return scope
	}
	if len(options) > 0 {
		return options[0]
	}
	return S(defaultChangeScopes[0])
}

// ResolveChangeScopes returns the deduplicated selectable scope list and active
// scope, ensuring active is always included.
func ResolveChangeScopes[S ~string](scope S, options []S) ([]S, S) {
	if len(options) == 0 {
		active := scope
		if active == "" {
			active = S(defaultChangeScopes[0])
		}
		seen := make(map[S]bool, len(defaultChangeScopes)+1)
		out := make([]S, 0, len(defaultChangeScopes)+1)
		for _, raw := range defaultChangeScopes {
			sc := S(raw)
			seen[sc] = true
			out = append(out, sc)
		}
		if !seen[active] {
			out = append(out, active)
		}
		return out, active
	}
	active := scope
	if active == "" {
		active = options[0]
	}
	seen := make(map[S]bool, len(options)+1)
	out := make([]S, 0, len(options)+1)
	add := func(sc S) {
		if sc == "" || seen[sc] {
			return
		}
		seen[sc] = true
		out = append(out, sc)
	}
	for _, sc := range options {
		add(sc)
	}
	add(active)
	return out, active
}

// DedupeChangeFiles drops empty-path entries and later duplicate (Path, Staged)
// entries (or Path-only duplicates when allowStaging is false). Clean slices
// return unmodified without cloning.
func DedupeChangeFiles[T any](files []T, allowStaging bool, keyOf func(T) (filePath string, staged bool)) []T {
	if len(files) == 0 {
		return files
	}
	seen := make(map[ChangeEntryKey]bool, len(files))
	clean := true
	for i := range files {
		p, staged := keyOf(files[i])
		if p == "" {
			clean = false
			break
		}
		k := ChangeEntryKey{Path: p, Staged: allowStaging && staged}
		if seen[k] {
			clean = false
			break
		}
		seen[k] = true
	}
	if clean {
		return files
	}
	clear(seen)
	out := make([]T, 0, len(files))
	for i := range files {
		p, staged := keyOf(files[i])
		if p == "" {
			continue
		}
		k := ChangeEntryKey{Path: p, Staged: allowStaging && staged}
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, files[i])
	}
	return out
}

// DuplicateStagedPaths returns the set of file paths that appear in both staged
// and unstaged groups when allowStaging is true, or nil when none do.
func DuplicateStagedPaths[T any](files []T, allowStaging bool, keyOf func(T) (filePath string, staged bool)) map[string]bool {
	if !allowStaging || len(files) < 2 {
		return nil
	}
	const (
		seenUnstaged uint8 = 1 << iota
		seenStaged
	)
	flags := make(map[string]uint8, len(files))
	var dups map[string]bool
	for i := range files {
		p, staged := keyOf(files[i])
		if p == "" {
			continue
		}
		bit := seenUnstaged
		if staged {
			bit = seenStaged
		}
		flags[p] |= bit
		if flags[p] == (seenUnstaged | seenStaged) {
			if dups == nil {
				dups = make(map[string]bool)
			}
			dups[p] = true
		}
	}
	return dups
}

// FilterChangeFiles filters files by HideTests and case-insensitive substring
// query on Path. When neither filter is active, files is returned directly
// without allocation.
func FilterChangeFiles[T any](files []T, hideTests bool, query string, infoOf func(T) (filePath string, isTest bool)) []T {
	needle := NormalizeQuery(query)
	if !hideTests && needle == "" {
		return files
	}
	out := make([]T, 0, len(files))
	for i := range files {
		p, isTest := infoOf(files[i])
		if hideTests && isTest {
			continue
		}
		if needle != "" && !ContainsFold(p, needle) {
			continue
		}
		out = append(out, files[i])
	}
	return out
}

// SplitNoiseChangeFiles separates generated/lock noise files from normal files
// when separate is true. When separate is false, files is returned directly.
// infoOf supplies the entry path, its display base name (from
// pathcore.SplitDisplayPath), and its generated flag.
func SplitNoiseChangeFiles[T any](files []T, separate bool, infoOf func(T) (filePath, baseName string, isGenerated bool)) (normal, noise []T) {
	if !separate {
		return files, nil
	}
	normal = make([]T, 0, len(files))
	for i := range files {
		p, baseName, isGen := infoOf(files[i])
		if p == "" {
			continue
		}
		if IsNoiseChangeName(baseName, isGen) {
			noise = append(noise, files[i])
		} else {
			normal = append(normal, files[i])
		}
	}
	return normal, noise
}

// PartitionChangeFiles divides non-empty-path files into staged and unstaged
// slices preserving input order.
func PartitionChangeFiles[T any](files []T, keyOf func(T) (filePath string, staged bool)) (staged, unstaged []T) {
	for i := range files {
		p, isStaged := keyOf(files[i])
		if p == "" {
			continue
		}
		if isStaged {
			staged = append(staged, files[i])
		} else {
			unstaged = append(unstaged, files[i])
		}
	}
	return staged, unstaged
}

// FindChangeFileIndex locates targetPath, preferring entries whose Staged flag
// matches preferStaged when hasPrefer is true, falling back to the first path
// match otherwise. Returns -1 when absent.
func FindChangeFileIndex[T any](files []T, targetPath string, preferStaged, hasPrefer bool, keyOf func(T) (filePath string, staged bool)) int {
	if targetPath == "" {
		return -1
	}
	fallback := -1
	for i := range files {
		p, staged := keyOf(files[i])
		if p != targetPath {
			continue
		}
		if !hasPrefer || staged == preferStaged {
			return i
		}
		if fallback < 0 {
			fallback = i
		}
	}
	return fallback
}

// IsNoiseChangeName reports whether baseName (the display basename of a file
// path) represents a generated, lock, or minified noise file. Pure-ASCII names
// match in place without allocating; non-ASCII names normalize via strings.ToLower
// to preserve full Unicode case-folding semantics.
func IsNoiseChangeName(baseName string, isGenerated bool) bool {
	if isGenerated {
		return true
	}
	if baseName == "" {
		return false
	}
	if !isASCIIString(baseName) {
		lower := strings.ToLower(baseName)
		return isLowerNoiseName(lower) || hasLowerNoiseSuffix(lower)
	}
	return equalFoldASCIINoiseName(baseName) || hasFoldASCIINoiseSuffix(baseName)
}

func isLowerNoiseName(lower string) bool {
	switch lower {
	case "go.sum", "bun.lock", "yarn.lock", "bun.lockb", "cargo.lock",
		"poetry.lock", "gemfile.lock", "composer.lock", "pnpm-lock.yaml", "package-lock.json":
		return true
	default:
		return false
	}
}

func hasLowerNoiseSuffix(lower string) bool {
	for _, suffix := range [...]string{".pb.go", "_gen.go", ".gen.go", ".min.js", ".min.css"} {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}

func equalFoldASCIINoiseName(name string) bool {
	switch len(name) {
	case 6:
		return strings.EqualFold(name, "go.sum")
	case 8:
		return strings.EqualFold(name, "bun.lock")
	case 9:
		return strings.EqualFold(name, "yarn.lock") || strings.EqualFold(name, "bun.lockb")
	case 10:
		return strings.EqualFold(name, "cargo.lock")
	case 11:
		return strings.EqualFold(name, "poetry.lock")
	case 12:
		return strings.EqualFold(name, "gemfile.lock")
	case 13:
		return strings.EqualFold(name, "composer.lock")
	case 14:
		return strings.EqualFold(name, "pnpm-lock.yaml")
	case 17:
		return strings.EqualFold(name, "package-lock.json")
	default:
		return false
	}
}

func hasFoldASCIINoiseSuffix(name string) bool {
	for _, suffix := range [...]string{".pb.go", "_gen.go", ".gen.go", ".min.js", ".min.css"} {
		if len(name) >= len(suffix) && strings.EqualFold(name[len(name)-len(suffix):], suffix) {
			return true
		}
	}
	return false
}

// CountTextLines counts newline-delimited lines in text (0 for empty text).
func CountTextLines(text string) int {
	if text == "" {
		return 0
	}
	n := strings.Count(text, "\n")
	if !strings.HasSuffix(text, "\n") {
		n++
	}
	return n
}

// ChangesTreeSig captures the structural signature of one changed file in the
// file-index tree.
type ChangesTreeSig struct {
	Path    string
	Kind    ChangeFileKind
	Added   uint64
	Deleted uint64
}

// ChangesFilesMatchSnapshot reports whether files match snapshot entry-for-entry.
func ChangesFilesMatchSnapshot[T any](snapshot []ChangesTreeSig, files []T, sigOf func(T) ChangesTreeSig) bool {
	if len(snapshot) != len(files) {
		return false
	}
	for i := range files {
		sig := sigOf(files[i])
		if sig.Path == "" || snapshot[i] != sig {
			return false
		}
	}
	return true
}

// ClampNoteIndex clamps index into [0, total-1], returning 0 when total <= 0.
func ClampNoteIndex(index, total int) int {
	if total <= 0 || index < 0 {
		return 0
	}
	if index >= total {
		return total - 1
	}
	return index
}

// StepNoteIndex wraps index by delta modulo total (returning 0 when total <= 0).
func StepNoteIndex(current, total, delta int) int {
	if total <= 0 {
		return 0
	}
	cur := ClampNoteIndex(current, total)
	return (cur + delta%total + total) % total
}

// NormalizeLineRange orders and clamps start/end into non-negative [lo, hi].
func NormalizeLineRange(start, end int) (lo, hi int) {
	lo, hi = min(start, end), max(start, end)
	if lo < 0 {
		lo = 0
	}
	if hi < lo {
		hi = lo
	}
	return lo, hi
}

// FormatNoteLocation formats "path:line" or "path:line-end" for review notes.
func FormatNoteLocation(filePath string, line, endLine int) string {
	var b strings.Builder
	b.WriteString(filePath)
	if line > 0 {
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(line))
		if endLine > line {
			b.WriteByte('-')
			b.WriteString(strconv.Itoa(endLine))
		}
	}
	return b.String()
}

// FormatReviewNotes formats a slice of review notes as newline-delimited
// "location: body" lines for clipboard copy.
func FormatReviewNotes[T any](notes []T, partsOf func(T) (filePath string, line, endLine int, body string)) string {
	if len(notes) == 0 {
		return ""
	}
	var b strings.Builder
	for i := range notes {
		if i > 0 {
			b.WriteByte('\n')
		}
		p, line, endLine, body := partsOf(notes[i])
		loc := FormatNoteLocation(p, line, endLine)
		switch {
		case loc != "" && body != "":
			b.WriteString(loc)
			b.WriteString(": ")
			b.WriteString(body)
		case loc != "":
			b.WriteString(loc)
		default:
			b.WriteString(body)
		}
	}
	return b.String()
}

// IndexedNote pairs a review note with its 0-based index in the snapshot.
type IndexedNote[N any] struct {
	Index int
	Note  N
}

// IndexReviewNotesByKey maps each active file's ChangeEntryKey to the ordered
// notes targeting that file (respecting optional Staged filtering when
// allowStaging is enabled).
func IndexReviewNotesByKey[F any, N any](
	files []F,
	notes []N,
	allowStaging bool,
	dupPaths map[string]bool,
	fileKeyOf func(F) (filePath string, staged bool),
	noteTargetOf func(N) (filePath string, staged *bool),
) map[ChangeEntryKey][]IndexedNote[N] {
	if len(notes) == 0 || len(files) == 0 {
		return nil
	}
	type fileTarget struct {
		key    ChangeEntryKey
		staged bool
	}
	byPath := make(map[string][]fileTarget, len(files))
	for i := range files {
		p, staged := fileKeyOf(files[i])
		if p == "" {
			continue
		}
		byPath[p] = append(byPath[p], fileTarget{
			key:    ChangeEntryKeyOf(p, staged, allowStaging, dupPaths),
			staged: staged,
		})
	}
	var out map[ChangeEntryKey][]IndexedNote[N]
	for i := range notes {
		notePath, noteStaged := noteTargetOf(notes[i])
		targets := byPath[notePath]
		if len(targets) == 0 {
			continue
		}
		for _, tgt := range targets {
			if allowStaging && noteStaged != nil && *noteStaged != tgt.staged {
				continue
			}
			if out == nil {
				out = make(map[ChangeEntryKey][]IndexedNote[N])
			}
			out[tgt.key] = append(out[tgt.key], IndexedNote[N]{Index: i, Note: notes[i]})
		}
	}
	return out
}

// DiffStatsExtremes captures the widest representative added/deleted/binary
// stats rows across a list of changed files so UI callers can measure a uniform
// right-aligned stats column width in O(1) text measurements.
type DiffStatsExtremes struct {
	HasBinary bool
	HasBoth   bool
	BestBothA uint64
	BestBothD uint64
	HasOnlyA  bool
	MaxOnlyA  uint64
	HasOnlyD  bool
	MaxOnlyD  uint64
}

// ComputeDiffStatsExtremes scans files and returns the widest representative
// stat values with zero heap allocations.
func ComputeDiffStatsExtremes[T any](files []T, infoOf func(T) (filePath string, kind ChangeFileKind, added, deleted uint64)) DiffStatsExtremes {
	var ext DiffStatsExtremes
	bestScore := 0
	for i := range files {
		p, kind, added, deleted := infoOf(files[i])
		if p == "" {
			continue
		}
		if kind == ChangeFileBinary {
			ext.HasBinary = true
			continue
		}
		showA := added > 0 || deleted == 0
		showD := deleted > 0 || added == 0
		switch {
		case showA && showD:
			score := UintDigits(added) + UintDigits(deleted)
			if !ext.HasBoth || score > bestScore || (score == bestScore && SaturatingAddUint64(added, deleted) > SaturatingAddUint64(ext.BestBothA, ext.BestBothD)) {
				ext.HasBoth = true
				bestScore = score
				ext.BestBothA = added
				ext.BestBothD = deleted
			}
		case showA:
			if !ext.HasOnlyA || added > ext.MaxOnlyA {
				ext.HasOnlyA = true
				ext.MaxOnlyA = added
			}
		case showD:
			if !ext.HasOnlyD || deleted > ext.MaxOnlyD {
				ext.HasOnlyD = true
				ext.MaxOnlyD = deleted
			}
		}
	}
	return ext
}
