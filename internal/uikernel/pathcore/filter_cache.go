package pathcore

import (
	"strings"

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
			pathKey:   desc.Path,
		}
		if idx.style == StyleAuto && DetectStyle(desc.Path) == StyleWindows {
			idx.style = StyleWindows
		}
	}
	idx.style = ResolveStyle(idx.style)
	for i := range idx.meta {
		idx.meta[i].pathKey = CanonicalPathKey(idx.meta[i].pathKey, idx.style)
	}
	return idx
}

// CanonicalPathKey normalizes path under style and folds Unicode/ASCII case on
// Windows so map keys agree with EqualPath semantics without collapsing
// distinct non-equivalent characters.
func CanonicalPathKey(path string, style Style) string {
	style = ResolveStyle(style, path)
	norm := Normalize(path, style)
	if style == StyleWindows {
		return foldWindows(norm)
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
	Favorite     bool // Membership at directory entry, used only for ranking.
	// DirectKey reports whether the source key indexes this exact row.
	DirectKey bool
}

type filterCacheKey struct {
	loadedDir                string
	style                    Style
	query                    string
	showHidden               bool
	revealPath               string
	fileMode                 bool
	showFilesInDirectoryMode bool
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
	favoriteOrder    []bool
	orderKeys        []string // Only needed when the filter and index use different path styles.
	previousOrder    map[string]bool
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

// UseIndex installs an immutable listing snapshot and invalidates derived caches.
// Rebuild the index whenever any descriptor field or the entry order changes.
func (c *FilterCache) UseIndex(idx EntryIndex) {
	if c == nil {
		return
	}
	// Carry ranks across same-directory host replacements, even when the
	// host changed the source order. Only new paths get a fresh rank.
	if len(idx.meta) == 0 {
		c.ResetFavoriteOrder()
	} else if c.favoriteOrder != nil {
		c.previousOrder = make(map[string]bool, len(c.favoriteOrder))
		old := c.cachedFilterKey
		for i, fav := range c.favoriteOrder {
			key := c.index.meta[i].pathKey
			if c.orderKeys != nil {
				key = c.orderKeys[i]
			}
			name := c.index.names[i]
			if key == "" {
				_, key = resolveEntryPath(EntryDescriptor{Name: name}, "", old.loadedDir, old.style, true)
			}
			// Keep the first occurrence, using the raw name to distinguish
			// aliases or rows without a resolvable path.
			if _, exists := c.previousOrder[key]; exists || key == "" {
				key += "\x00" + name
			}
			c.previousOrder[key] = fav
		}
		c.favoriteOrder = nil
		c.orderKeys = nil
	}
	c.index = idx
	c.hasFilterCache = false
	c.filterVersion++
	c.cachedItems = nil
	c.cachedHiddenCount = 0
	c.cachedIndexByPath = nil
	c.cachedExtensions = nil
	if c.previousOrder == nil {
		c.cachedFilterKey = filterCacheKey{}
	}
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
	if style == StyleAuto {
		style = c.index.style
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
// and caches the last lookup. Windows ignores case and trailing ASCII spaces.
// It returns -1 when no sibling matches.
func (c *FilterCache) FindSiblingIndex(name string, style Style) int {
	if c == nil || len(c.index.meta) == 0 {
		return -1
	}
	if style == StyleAuto {
		style = c.index.style
	}
	target := name
	if style == StyleWindows {
		target = windowsSegment(name)
	}
	if target == "" {
		return -1
	}
	if c.sibling.name != target || c.sibling.style != style {
		index := -1
		if style == StyleWindows {
			for i, candidate := range c.index.names {
				if equalName(candidate, target, style) {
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

func listingStyle(style, indexStyle Style, hint string) Style {
	if style != StyleAuto {
		return style
	}
	if indexStyle == StyleWindows {
		return StyleWindows
	}
	return DetectStyle(hint)
}

// ResetFavoriteOrder starts a new visit on refresh or reopen.
func (c *FilterCache) ResetFavoriteOrder() {
	if c == nil {
		return
	}
	c.favoriteOrder = nil
	c.orderKeys = nil
	c.previousOrder = nil
	c.hasFilterCache = false
}

// IsFavorite returns live membership for a normalized path key.
func (c *FilterCache) IsFavorite(key string, entryFavorite bool) bool {
	if c == nil {
		return entryFavorite
	}
	return c.favorites.Contains(key, entryFavorite)
}

// For synthesized paths compare the child names instead of joining the
// entire directory, including rows that the query never displays.
func (f *FavoriteSet) childNames(dir string, style Style) map[string]bool {
	names := make(map[string]bool)
	if dir == "" {
		return names
	}
	prefix := appendSeparator(CanonicalPathKey(dir, style), style)
	if prefix == "."+Separator(style) {
		prefix = ""
	}
	for path := range f.set {
		if name, ok := strings.CutPrefix(path, prefix); ok {
			names[name] = true
		}
	}
	return names
}

func (c *FilterCache) snapshotFavoriteOrder(dir string, style Style, read func(int) EntryDescriptor) {
	c.favoriteOrder = make([]bool, len(c.index.meta))
	if style != c.index.style {
		c.orderKeys = make([]string, len(c.index.meta))
	}
	var children map[string]bool
	for i, m := range c.index.meta {
		entry := read(i)
		path := m.pathKey
		if c.orderKeys != nil {
			path = CanonicalPathKey(entry.Path, style)
			c.orderKeys[i] = path
		}
		if len(c.previousOrder) > 0 {
			if entry.Path == "" {
				_, path = resolveEntryPath(entry, "", dir, style, true)
			}
			key := path
			if _, ok := c.previousOrder[key]; !ok {
				key += "\x00" + entry.Name
			}
			if fav, ok := c.previousOrder[key]; ok {
				c.favoriteOrder[i] = fav
				delete(c.previousOrder, key)
				continue
			}
		}
		if path != "" || entry.Favorite || len(c.favorites.set) == 0 {
			c.favoriteOrder[i] = c.IsFavorite(path, entry.Favorite)
			continue
		}
		if children == nil {
			children = c.favorites.childNames(dir, style)
		}
		name := entry.Name
		if style == StyleWindows {
			name = foldWindows(windowsSegment(name))
		}
		c.favoriteOrder[i] = children[name]
	}
	c.previousOrder = nil
}

// Filter returns the cached ranked rows and hidden count for opts, recomputing
// only when the index, filter key, extensions or visit changes.
// read must refer to the indexed snapshot. Rows and their Spans are borrowed
// read-only slices. Copy them before editing.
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
	style = listingStyle(style, c.index.style, loadedDir)
	c.favorites.Sync(favCount, favPathAt, style)
	key := filterCacheKey{
		loadedDir:                loadedDir,
		style:                    style,
		query:                    opts.Query,
		showHidden:               opts.ShowHidden,
		revealPath:               opts.RevealPath,
		fileMode:                 opts.FileMode,
		showFilesInDirectoryMode: opts.ShowFilesInDirectoryMode,
	}
	sameExtensions := kernelbase.StringsEqual(c.cachedExtensions, opts.AllowedExtensions)
	if c.hasFilterCache && c.cachedFilterKey == key && sameExtensions {
		return c.cachedItems, c.cachedHiddenCount
	}

	old := c.cachedFilterKey
	if old.style != style || (old.loadedDir != loadedDir && !EqualPath(old.loadedDir, loadedDir, style)) {
		c.ResetFavoriteOrder()
	}
	if c.favoriteOrder == nil {
		c.snapshotFavoriteOrder(loadedDir, style, read)
	}
	items, hiddenCount, indexByPath := filterIndex(c.index, loadedDir, opts, style, c.favoriteOrder, read)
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

// RowIndex is a read-only view of one filter result. It stays valid when
// subsequent queries replace the cache.
type RowIndex struct {
	positions map[string]int
	meta      []entryIndexMeta
}

// Rows returns the canonical path index for the current filtered listing.
func (c *FilterCache) Rows() RowIndex {
	return RowIndex{positions: c.cachedIndexByPath, meta: c.index.meta}
}

// EntryKey returns the canonical key of a source entry.
func (r RowIndex) EntryKey(i int) string { return r.meta[i].pathKey }

// Lookup finds the first filtered position of a canonical key.
func (r RowIndex) Lookup(key string) (int, bool) {
	i, ok := r.positions[key]
	return i, ok
}

// FindIndexedRow looks up target in the cached canonical path index and returns
// (rowIndex, true) when the index is populated. When the cache has no compatible
// path index, it returns (-1, false) so callers can fall back to linear scan.
func (c *FilterCache) FindIndexedRow(target string, style Style, rowCount int) (int, bool) {
	if target == "" || rowCount <= 0 {
		return -1, true
	}
	if c == nil || len(c.cachedIndexByPath) == 0 {
		return -1, false
	}
	style = listingStyle(style, c.cachedFilterKey.style, target)
	if style != c.cachedFilterKey.style {
		return -1, false
	}
	if idx, ok := c.cachedIndexByPath[CanonicalPathKey(target, style)]; ok && idx < rowCount {
		return idx, true
	}
	return -1, true
}
