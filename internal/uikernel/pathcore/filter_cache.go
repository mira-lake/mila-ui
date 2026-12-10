package pathcore

import (
	"slices"
	"strings"
	"unicode"
)

// EntryDescriptor carries the minimal path and metadata view read from a
// host-owned directory entry for indexing and filtering.
type EntryDescriptor struct {
	Name     string
	Path     string
	IsDir    bool
	Hidden   bool
	Favorite bool
	Disabled bool
}

type entryIndexMeta struct {
	lowerName string
	pathKey   string
}

// EntrySnapshot is an immutable indexed directory listing that can be shared
// safely between a picker state and a modal dialog draft without copying.
type EntrySnapshot[T any] struct {
	entries []T
	meta    []entryIndexMeta
	names   []string
	style   Style
}

// BuildEntrySnapshot constructs an immutable indexed snapshot for entries under style.
func BuildEntrySnapshot[T any](entries []T, style Style, read func(T) EntryDescriptor) EntrySnapshot[T] {
	if len(entries) == 0 || read == nil {
		return EntrySnapshot[T]{style: style}
	}
	snap := EntrySnapshot[T]{entries: entries, style: style}
	snap.meta = make([]entryIndexMeta, len(entries))
	snap.names = make([]string, len(entries))
	for i, e := range entries {
		desc := read(e)
		snap.names[i] = desc.Name
		snap.meta[i] = entryIndexMeta{
			lowerName: strings.ToLower(desc.Name),
			pathKey:   CanonicalPathKey(desc.Path, style),
		}
	}
	return snap
}

// Entries returns the underlying entries slice.
func (s EntrySnapshot[T]) Entries() []T { return s.entries }

// Len returns the number of indexed entries.
func (s EntrySnapshot[T]) Len() int { return len(s.entries) }

// Names returns the pre-extracted entry base names.
func (s EntrySnapshot[T]) Names() []string { return s.names }

// Style returns the path style used to build canonical path keys.
func (s EntrySnapshot[T]) Style() Style { return s.style }

// CanonicalPathKey normalizes path under style and folds Unicode/ASCII case on
// Windows so map keys agree with EqualPath semantics without collapsing
// distinct non-equivalent characters.
func CanonicalPathKey(path string, style Style) string {
	norm := Normalize(path, style)
	if style == StyleWindows {
		return strings.Map(func(r rune) rune {
			if r > unicode.MaxASCII {
				first := r
				for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
					first = min(first, next)
				}
				r = first
			}
			if r >= 'A' && r <= 'Z' {
				return r + ('a' - 'A')
			}
			return r
		}, norm)
	}
	return norm
}

// FavoriteSet tracks a normalized set of favorite paths with change detection
// so steady-state frames incur zero allocations.
type FavoriteSet struct {
	paths   []string
	style   Style
	set     map[string]struct{}
	version uint64
}

// Sync updates the favorite set when style or any path differs from the prior sync.
func (f *FavoriteSet) Sync(count int, pathAt func(int) string, style Style) {
	if f == nil {
		return
	}
	if pathAt == nil {
		count = 0
	}
	changed := f.style != style || count != len(f.paths)
	if !changed {
		for i := range count {
			if f.paths[i] != pathAt(i) {
				changed = true
				break
			}
		}
	}
	if !changed {
		return
	}
	f.style = style
	f.version++
	if count == 0 {
		f.paths = nil
		f.set = nil
		return
	}
	f.paths = make([]string, count)
	f.set = make(map[string]struct{}, count)
	for i := range count {
		p := pathAt(i)
		f.paths[i] = p
		if key := CanonicalPathKey(p, style); key != "" {
			f.set[key] = struct{}{}
		}
	}
}

// Contains reports whether pathKey is marked favorite by entryFav or the synced set.
func (f *FavoriteSet) Contains(pathKey string, entryFav bool) bool {
	if entryFav {
		return true
	}
	if f == nil || len(f.set) == 0 || pathKey == "" {
		return false
	}
	_, ok := f.set[pathKey]
	return ok
}

// Version returns the monotonic version incremented whenever the synced set changes.
func (f *FavoriteSet) Version() uint64 {
	if f == nil {
		return 0
	}
	return f.version
}

// Reset releases retained favorite paths and lookup state.
func (f *FavoriteSet) Reset() {
	if f == nil {
		return
	}
	f.paths = nil
	f.set = nil
	f.style = StyleAuto
	f.version++
}

// CachedRow holds one filtered, ranked entry together with its highlight spans
// and resolved selectability metadata.
type CachedRow[T any] struct {
	Entry      T
	Spans      []MatchSpan
	Selectable bool
	ContextRow bool
	Favorite   bool
}

type filterCacheKey struct {
	loadedDir                string
	style                    Style
	query                    string
	showHidden               bool
	fileMode                 bool
	showFilesInDirectoryMode bool
	favVersion               uint64
}

type siblingLookup struct {
	name  string
	index int
	style Style
}

type nameValidationCache struct {
	name    string
	style   Style
	problem NameProblem
	valid   bool
}

// FilterCache owns the active directory entry snapshot, incremental favorites
// lookup, cached ranked filter results, path-to-row index, sibling name lookup,
// and create-name validation cache.
type FilterCache[T any] struct {
	snapshot         EntrySnapshot[T]
	favorites        FavoriteSet
	sibling          siblingLookup
	createValidation nameValidationCache

	hasFilterCache    bool
	cachedFilterKey   filterCacheKey
	cachedExtensions  []string
	cachedItems       []CachedRow[T]
	cachedHiddenCount int
	cachedIndexByPath map[string]int
}

// SetEntries builds and installs a new indexed snapshot for entries under style,
// invalidating derived filter, sibling, and name validation caches.
func (c *FilterCache[T]) SetEntries(entries []T, style Style, read func(T) EntryDescriptor) {
	if c == nil {
		return
	}
	c.UseSnapshot(BuildEntrySnapshot(entries, style, read))
}

// UseSnapshot installs an existing immutable EntrySnapshot and invalidates
// derived caches.
func (c *FilterCache[T]) UseSnapshot(snap EntrySnapshot[T]) {
	if c == nil {
		return
	}
	c.snapshot = snap
	c.hasFilterCache = false
	c.cachedItems = nil
	c.cachedHiddenCount = 0
	c.cachedIndexByPath = nil
	c.cachedExtensions = nil
	c.cachedFilterKey = filterCacheKey{}
	c.sibling = siblingLookup{}
	c.createValidation = nameValidationCache{}
}

// Snapshot returns the current immutable snapshot for sharing with drafts.
func (c *FilterCache[T]) Snapshot() EntrySnapshot[T] {
	if c == nil {
		return EntrySnapshot[T]{}
	}
	return c.snapshot
}

// Entries returns the active snapshot's raw entries.
func (c *FilterCache[T]) Entries() []T {
	if c == nil {
		return nil
	}
	return c.snapshot.entries
}

// EntryNames returns the pre-extracted base names of the active snapshot.
func (c *FilterCache[T]) EntryNames() []string {
	if c == nil {
		return nil
	}
	return c.snapshot.names
}

// EntryStyle returns the style under which the current snapshot was indexed.
func (c *FilterCache[T]) EntryStyle() Style {
	if c == nil {
		return StyleAuto
	}
	return c.snapshot.style
}

// Reset clears the snapshot, derived caches, and favorites set.
func (c *FilterCache[T]) Reset() {
	if c == nil {
		return
	}
	c.UseSnapshot(EntrySnapshot[T]{})
	c.favorites.Reset()
}

// InvalidateCreateValidation clears the cached new-folder validation result.
func (c *FilterCache[T]) InvalidateCreateValidation() {
	if c != nil {
		c.createValidation = nameValidationCache{}
	}
}

// ValidateCreateName validates name against the active snapshot's sibling names,
// caching the result for repeated frames with identical inputs.
func (c *FilterCache[T]) ValidateCreateName(name string, style Style) NameProblem {
	if c == nil {
		return ValidateEntryName(name, nil, style)
	}
	cached := &c.createValidation
	if !cached.valid || cached.name != name || cached.style != style {
		*cached = nameValidationCache{
			name: name, style: style, valid: true,
			problem: ValidateEntryName(name, c.snapshot.names, style),
		}
	}
	return cached.problem
}

// FindSibling searches the unfiltered snapshot for an exact sibling match
// (case-insensitive on Windows, exact on POSIX), caching the last lookup.
func (c *FilterCache[T]) FindSibling(name string, style Style) (T, bool) {
	var zero T
	if c == nil || len(c.snapshot.entries) == 0 {
		return zero, false
	}
	target := CreationName(name, style)
	if target == "" {
		return zero, false
	}
	if c.sibling.name != target || c.sibling.style != style {
		var index int
		if style == StyleWindows {
			index = slices.IndexFunc(c.snapshot.names, func(candidate string) bool {
				return strings.EqualFold(candidate, target)
			})
		} else {
			index = slices.Index(c.snapshot.names, target)
		}
		c.sibling = siblingLookup{name: target, style: style, index: index}
	}
	if i := c.sibling.index; i >= 0 && i < len(c.snapshot.entries) {
		return c.snapshot.entries[i], true
	}
	return zero, false
}

// Filter returns the cached ranked rows and hidden count for opts, recomputing
// only when the snapshot, filter key, extensions, or favorites set changes.
func (c *FilterCache[T]) Filter(
	loadedDir string,
	opts FilterOptions,
	style Style,
	favCount int,
	favPathAt func(int) string,
	read func(T) EntryDescriptor,
	setPath func(*T, string),
) ([]CachedRow[T], int) {
	if c == nil || len(c.snapshot.entries) == 0 || read == nil {
		return nil, 0
	}
	c.favorites.Sync(favCount, favPathAt, style)
	key := filterCacheKey{
		loadedDir:                loadedDir,
		style:                    style,
		query:                    opts.Query,
		showHidden:               opts.ShowHidden,
		fileMode:                 opts.FileMode,
		showFilesInDirectoryMode: opts.ShowFilesInDirectoryMode,
		favVersion:               c.favorites.Version(),
	}
	sameExtensions := slices.Equal(c.cachedExtensions, opts.AllowedExtensions)
	if c.hasFilterCache && c.cachedFilterKey == key && sameExtensions {
		return c.cachedItems, c.cachedHiddenCount
	}

	entries := c.snapshot.entries
	meta := c.snapshot.meta
	cands := make([]EntryCandidate, len(entries))
	resolvedKeys := make([]string, len(entries))
	resolvedPaths := make([]string, len(entries))
	for i, e := range entries {
		desc := read(e)
		m := meta[i]
		pKey := m.pathKey
		if desc.Path == "" && loadedDir != "" {
			full := Join(loadedDir, desc.Name, style)
			resolvedPaths[i] = full
			pKey = CanonicalPathKey(full, style)
		}
		resolvedKeys[i] = pKey
		cands[i] = EntryCandidate{
			Index:     i,
			Name:      desc.Name,
			LowerName: m.lowerName,
			IsDir:     desc.IsDir,
			Hidden:    desc.Hidden,
			Favorite:  c.favorites.Contains(pKey, desc.Favorite),
			Disabled:  desc.Disabled,
		}
	}
	ranked, hiddenCount := FilterAndSort(cands, opts)
	items := make([]CachedRow[T], len(ranked))
	indexByPath := make(map[string]int, len(ranked))
	for i, r := range ranked {
		entry := entries[r.Index]
		pKey := resolvedKeys[r.Index]
		if full := resolvedPaths[r.Index]; full != "" && setPath != nil {
			setPath(&entry, full)
		}
		items[i] = CachedRow[T]{
			Entry:      entry,
			Spans:      r.Spans,
			Selectable: r.Selectable,
			ContextRow: r.ContextRow,
			Favorite:   cands[r.Index].Favorite,
		}
		if pKey != "" {
			if _, exists := indexByPath[pKey]; !exists {
				indexByPath[pKey] = i
			}
		}
	}
	if !sameExtensions {
		c.cachedExtensions = slices.Clone(opts.AllowedExtensions)
	}
	c.cachedFilterKey = key
	c.cachedItems = items
	c.cachedHiddenCount = hiddenCount
	c.cachedIndexByPath = indexByPath
	c.hasFilterCache = true
	return items, hiddenCount
}

// FindRowByPath locates target in rows using the cached canonical path index
// when populated, falling back to linear comparison otherwise. Returns -1 when
// target is empty, rows is empty, or no match exists.
func (c *FilterCache[T]) FindRowByPath(rows []CachedRow[T], target string, style Style, pathOf func(T) string) int {
	if target == "" || len(rows) == 0 {
		return -1
	}
	if c != nil && len(c.cachedIndexByPath) > 0 {
		if idx, ok := c.cachedIndexByPath[CanonicalPathKey(target, style)]; ok && idx < len(rows) {
			return idx
		}
		return -1
	}
	if pathOf == nil {
		return -1
	}
	for i := range rows {
		if EqualPath(pathOf(rows[i].Entry), target, style) {
			return i
		}
	}
	return -1
}

// FirstSelectableIndex returns the index of the first selectable row, or -1 if none.
func FirstSelectableIndex[T any](rows []CachedRow[T]) int {
	for i := range rows {
		if rows[i].Selectable {
			return i
		}
	}
	return -1
}
