package pathcore

import (
	"strings"
	"unicode"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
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

// EntryIndex is an immutable indexed directory listing keyed by entry position
// that can be shared safely between a picker state and a modal dialog draft
// without copying.
type EntryIndex struct {
	meta  []entryIndexMeta
	names []string
	style Style
}

// BuildEntryIndex constructs an immutable index for count entries under style.
func BuildEntryIndex(count int, style Style, read func(int) EntryDescriptor) EntryIndex {
	if count <= 0 || read == nil {
		return EntryIndex{style: style}
	}
	idx := EntryIndex{
		meta:  make([]entryIndexMeta, count),
		names: make([]string, count),
		style: style,
	}
	for i := range count {
		desc := read(i)
		idx.names[i] = desc.Name
		idx.meta[i] = entryIndexMeta{
			lowerName: strings.ToLower(desc.Name),
			pathKey:   CanonicalPathKey(desc.Path, style),
		}
	}
	return idx
}

// Len returns the number of indexed entries.
func (s EntryIndex) Len() int { return len(s.meta) }

// Names returns the pre-extracted entry base names.
func (s EntryIndex) Names() []string { return s.names }

// Style returns the path style used to build canonical path keys.
func (s EntryIndex) Style() Style { return s.style }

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

// CachedRow holds one filtered, ranked entry index together with any
// synthesized path, highlight spans, and resolved selectability metadata.
type CachedRow struct {
	Index        int
	ResolvedPath string
	Spans        []MatchSpan
	Selectable   bool
	ContextRow   bool
	Favorite     bool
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

// FilterCache owns the active directory entry index, incremental favorites
// lookup, cached ranked filter results, path-to-row index, sibling name lookup,
// and create-name validation cache.
type FilterCache struct {
	index            EntryIndex
	favorites        FavoriteSet
	sibling          siblingLookup
	createValidation nameValidationCache

	hasFilterCache    bool
	filterVersion     uint64
	cachedFilterKey   filterCacheKey
	cachedExtensions  []string
	cachedItems       []CachedRow
	cachedHiddenCount int
	cachedIndexByPath map[string]int
}

// SetEntries builds and installs a new EntryIndex for count entries under style,
// invalidating derived filter, sibling, and name validation caches.
func (c *FilterCache) SetEntries(count int, style Style, read func(int) EntryDescriptor) {
	if c == nil {
		return
	}
	c.UseIndex(BuildEntryIndex(count, style, read))
}

// UseIndex installs an existing immutable EntryIndex and invalidates derived caches.
func (c *FilterCache) UseIndex(idx EntryIndex) {
	if c == nil {
		return
	}
	c.index = idx
	c.hasFilterCache = false
	c.filterVersion++
	c.cachedItems = nil
	c.cachedHiddenCount = 0
	c.cachedIndexByPath = nil
	c.cachedExtensions = nil
	c.cachedFilterKey = filterCacheKey{}
	c.sibling = siblingLookup{}
	c.createValidation = nameValidationCache{}
}

// Index returns the current immutable entry index for sharing with drafts.
func (c *FilterCache) Index() EntryIndex {
	if c == nil {
		return EntryIndex{}
	}
	return c.index
}

// EntryCount returns the number of indexed entries.
func (c *FilterCache) EntryCount() int {
	if c == nil {
		return 0
	}
	return len(c.index.meta)
}

// EntryNames returns the pre-extracted base names of the active index.
func (c *FilterCache) EntryNames() []string {
	if c == nil {
		return nil
	}
	return c.index.names
}

// EntryStyle returns the style under which the current index was built.
func (c *FilterCache) EntryStyle() Style {
	if c == nil {
		return StyleAuto
	}
	return c.index.style
}

// FilterVersion returns a monotonic counter incremented whenever cached filter
// rows change or are invalidated.
func (c *FilterCache) FilterVersion() uint64 {
	if c == nil {
		return 0
	}
	return c.filterVersion
}

// Reset clears the index, derived caches, and favorites set.
func (c *FilterCache) Reset() {
	if c == nil {
		return
	}
	c.UseIndex(EntryIndex{})
	c.favorites.Reset()
}

// InvalidateCreateValidation clears the cached new-folder validation result.
func (c *FilterCache) InvalidateCreateValidation() {
	if c != nil {
		c.createValidation = nameValidationCache{}
	}
}

// ValidateCreateName validates name against the active index's sibling names,
// caching the result for repeated frames with identical inputs.
func (c *FilterCache) ValidateCreateName(name string, style Style) NameProblem {
	if c == nil {
		return ValidateEntryName(name, nil, style)
	}
	cached := &c.createValidation
	if !cached.valid || cached.name != name || cached.style != style {
		*cached = nameValidationCache{
			name: name, style: style, valid: true,
			problem: ValidateEntryName(name, c.index.names, style),
		}
	}
	return cached.problem
}

// FindSiblingIndex searches the unfiltered index for an exact sibling match
// (case-insensitive on Windows, exact on POSIX), caching the last lookup.
// It returns -1 when no sibling matches.
func (c *FilterCache) FindSiblingIndex(name string, style Style) int {
	if c == nil || len(c.index.meta) == 0 {
		return -1
	}
	target := CreationName(name, style)
	if target == "" {
		return -1
	}
	if c.sibling.name != target || c.sibling.style != style {
		index := -1
		if style == StyleWindows {
			for i, candidate := range c.index.names {
				if strings.EqualFold(candidate, target) {
					index = i
					break
				}
			}
		} else {
			index = kernelbase.StringsIndex(c.index.names, target)
		}
		c.sibling = siblingLookup{name: target, style: style, index: index}
	}
	if i := c.sibling.index; i >= 0 && i < len(c.index.meta) {
		return i
	}
	return -1
}

// Filter returns the cached ranked rows and hidden count for opts, recomputing
// only when the index, filter key, extensions, or favorites set changes.
func (c *FilterCache) Filter(
	loadedDir string,
	opts FilterOptions,
	style Style,
	favCount int,
	favPathAt func(int) string,
	read func(int) EntryDescriptor,
) ([]CachedRow, int) {
	if c == nil || len(c.index.meta) == 0 || read == nil {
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
	sameExtensions := kernelbase.StringsEqual(c.cachedExtensions, opts.AllowedExtensions)
	if c.hasFilterCache && c.cachedFilterKey == key && sameExtensions {
		return c.cachedItems, c.cachedHiddenCount
	}

	meta := c.index.meta
	n := len(meta)
	cands := make([]EntryCandidate, n)
	resolvedKeys := make([]string, n)
	resolvedPaths := make([]string, n)
	for i := range n {
		desc := read(i)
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
	items := make([]CachedRow, len(ranked))
	indexByPath := make(map[string]int, len(ranked))
	for i, r := range ranked {
		pKey := resolvedKeys[r.Index]
		items[i] = CachedRow{
			Index:        r.Index,
			ResolvedPath: resolvedPaths[r.Index],
			Spans:        r.Spans,
			Selectable:   r.Selectable,
			ContextRow:   r.ContextRow,
			Favorite:     cands[r.Index].Favorite,
		}
		if pKey != "" {
			if _, exists := indexByPath[pKey]; !exists {
				indexByPath[pKey] = i
			}
		}
	}
	if !sameExtensions {
		c.cachedExtensions = kernelbase.StringsClone(opts.AllowedExtensions)
	}
	c.cachedFilterKey = key
	c.cachedItems = items
	c.cachedHiddenCount = hiddenCount
	c.cachedIndexByPath = indexByPath
	c.hasFilterCache = true
	c.filterVersion++
	return items, hiddenCount
}

// FindIndexedRow looks up target in the cached canonical path index and returns
// (rowIndex, true) when the index is populated. When the cache has no path
// index yet, it returns (-1, false) so callers can fall back to linear scan.
func (c *FilterCache) FindIndexedRow(target string, style Style, rowCount int) (int, bool) {
	if target == "" || rowCount <= 0 {
		return -1, true
	}
	if c == nil || len(c.cachedIndexByPath) == 0 {
		return -1, false
	}
	if idx, ok := c.cachedIndexByPath[CanonicalPathKey(target, style)]; ok && idx < rowCount {
		return idx, true
	}
	return -1, true
}

// FindRowByPath locates target in rows using the cached canonical path index
// when populated, falling back to linear comparison otherwise. Returns -1 when
// target is empty, rows is empty, or no match exists.
func (c *FilterCache) FindRowByPath(rows []CachedRow, target string, style Style, pathAt func(int) string) int {
	if idx, indexed := c.FindIndexedRow(target, style, len(rows)); indexed {
		return idx
	}
	if pathAt == nil {
		return -1
	}
	for i := range rows {
		p := rows[i].ResolvedPath
		if p == "" {
			p = pathAt(rows[i].Index)
		}
		if EqualPath(p, target, style) {
			return i
		}
	}
	return -1
}

// FirstSelectableIndex returns the index of the first selectable row, or -1 if none.
func FirstSelectableIndex(rows []CachedRow) int {
	for i := range rows {
		if rows[i].Selectable {
			return i
		}
	}
	return -1
}
