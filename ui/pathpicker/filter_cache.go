package pathpicker

import (
	"slices"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

type entryIndexMeta struct {
	lowerName string
	pathKey   string
}

type filterCacheKey struct {
	style                    pathcore.Style
	query                    string
	showHidden               bool
	fileMode                 bool
	showFilesInDirectoryMode bool
	favVersion               uint64
}

// A loaded snapshot is immutable and can be shared with a dialog draft.
type entrySnapshot struct {
	entries    []Entry
	entryMeta  []entryIndexMeta
	entryNames []string
	entryStyle pathcore.Style
}

type siblingLookup struct {
	name  string
	index int
	style pathcore.Style
}

type nameValidation struct {
	name    string
	style   pathcore.Style
	problem pathcore.NameProblem
	valid   bool
}

func (s *State) setEntries(entries []Entry, style pathcore.Style) {
	snap := entrySnapshot{entries: entries, entryStyle: style}
	if len(entries) > 0 {
		snap.entryMeta = make([]entryIndexMeta, len(entries))
		snap.entryNames = make([]string, len(entries))
		for i, e := range entries {
			snap.entryNames[i] = e.Name
			snap.entryMeta[i] = entryIndexMeta{
				lowerName: strings.ToLower(e.Name),
				pathKey:   canonicalPathKey(e.Path, style),
			}
		}
	}
	s.useEntries(snap)
}

func (s *State) useEntries(snap entrySnapshot) {
	s.entrySnapshot = snap
	s.hasFilterCache = false
	s.cachedItems = nil
	s.cachedHiddenCount = 0
	s.cachedIndexByPath = nil
	s.cachedExtensions = nil
	s.cachedFilterKey = filterCacheKey{}
	s.siblingLookup = siblingLookup{}
	s.createValidation = nameValidation{}
}

func (s *State) validateCreateName(name string, style pathcore.Style) pathcore.NameProblem {
	cached := &s.createValidation
	if !cached.valid || cached.name != name || cached.style != style {
		*cached = nameValidation{
			name: name, style: style, valid: true,
			problem: pathcore.ValidateEntryName(name, s.entryNames, style),
		}
	}
	return cached.problem
}

func canonicalPathKey(path string, style pathcore.Style) string {
	norm := pathcore.Normalize(path, style)
	if style == pathcore.StyleWindows {
		return strings.ToLower(norm)
	}
	return norm
}

// findExistingSibling checks the complete unfiltered entries of the loaded
// directory for an exact name match (case-insensitive on Windows, exact on POSIX).
func (s *State) findExistingSibling(name string, dir string, style pathcore.Style) (Entry, bool) {
	if s.status != LoadReady || len(s.entries) == 0 || !pathcore.EqualPath(s.loadedDir, dir, style) {
		return Entry{}, false
	}
	target := name
	if style == pathcore.StyleWindows {
		target = strings.TrimSpace(name)
	}
	if target == "" {
		return Entry{}, false
	}
	if s.siblingLookup.name != target || s.siblingLookup.style != style {
		var index int
		if style == pathcore.StyleWindows {
			index = slices.IndexFunc(s.entryNames, func(candidate string) bool { return strings.EqualFold(candidate, target) })
		} else {
			index = slices.Index(s.entryNames, target)
		}
		s.siblingLookup = siblingLookup{name: target, style: style, index: index}
	}
	if i := s.siblingLookup.index; i >= 0 {
		return s.entries[i], true
	}
	return Entry{}, false
}

func (s *State) syncFavorites(favs []Place, style pathcore.Style) {
	changed := s.favStyle != style || len(favs) != len(s.favPaths)
	if !changed {
		for i, p := range favs {
			if s.favPaths[i] != p.Path {
				changed = true
				break
			}
		}
	}
	if !changed {
		return
	}
	s.favStyle = style
	s.favVersion++
	if len(favs) == 0 {
		s.favPaths = nil
		s.favSet = nil
		return
	}
	s.favPaths = make([]string, len(favs))
	s.favSet = make(map[string]struct{}, len(favs))
	for i, p := range favs {
		s.favPaths[i] = p.Path
		if key := canonicalPathKey(p.Path, style); key != "" {
			s.favSet[key] = struct{}{}
		}
	}
}

func (s *State) isFavoriteKey(pathKey string, entryFav bool) bool {
	if entryFav {
		return true
	}
	if len(s.favSet) == 0 || pathKey == "" {
		return false
	}
	_, ok := s.favSet[pathKey]
	return ok
}

func (s *State) filterEntries(query string, o Options, style pathcore.Style) ([]rankedItem, int) {
	if len(s.entries) == 0 {
		return nil, 0
	}
	s.syncFavorites(o.Favorites, style)
	key := filterCacheKey{
		style:                    style,
		query:                    query,
		showHidden:               s.showHidden,
		fileMode:                 o.Mode == ModeFile,
		showFilesInDirectoryMode: o.ShowFilesInDirectoryMode,
		favVersion:               s.favVersion,
	}
	sameExtensions := slices.Equal(s.cachedExtensions, o.AllowedExtensions)
	if s.hasFilterCache && s.cachedFilterKey == key && sameExtensions {
		return s.cachedItems, s.cachedHiddenCount
	}

	cands := make([]pathcore.EntryCandidate, len(s.entries))
	for i, e := range s.entries {
		meta := s.entryMeta[i]
		cands[i] = pathcore.EntryCandidate{
			Index:     i,
			Name:      e.Name,
			LowerName: meta.lowerName,
			IsDir:     e.IsDir,
			Hidden:    e.Hidden,
			Favorite:  s.isFavoriteKey(meta.pathKey, e.Favorite),
			Disabled:  e.Disabled,
		}
	}
	ranked, hiddenCount := pathcore.FilterAndSort(cands, pathcore.FilterOptions{
		Query:                    query,
		ShowHidden:               s.showHidden,
		FileMode:                 o.Mode == ModeFile,
		ShowFilesInDirectoryMode: o.ShowFilesInDirectoryMode,
		AllowedExtensions:        o.AllowedExtensions,
	})
	items := make([]rankedItem, len(ranked))
	indexByPath := make(map[string]int, len(ranked))
	for i, r := range ranked {
		entry := s.entries[r.Index]
		pKey := s.entryMeta[r.Index].pathKey
		if entry.Path == "" && s.loadedDir != "" {
			entry.Path = pathcore.Join(s.loadedDir, entry.Name, style)
			pKey = canonicalPathKey(entry.Path, style)
		}
		items[i] = rankedItem{
			entry:      entry,
			spans:      r.Spans,
			selectable: r.Selectable,
			contextRow: r.ContextRow,
			favorite:   s.isFavoriteKey(pKey, entry.Favorite),
		}
		if pKey != "" {
			if _, exists := indexByPath[pKey]; !exists {
				indexByPath[pKey] = i
			}
		}
	}
	if !sameExtensions {
		s.cachedExtensions = slices.Clone(o.AllowedExtensions)
	}
	s.cachedFilterKey = key
	s.cachedItems = items
	s.cachedHiddenCount = hiddenCount
	s.cachedIndexByPath = indexByPath
	s.hasFilterCache = true
	return items, hiddenCount
}

func (s *State) findCachedItemByPath(items []rankedItem, target string, style pathcore.Style) int {
	if target == "" || len(items) == 0 {
		return -1
	}
	if len(s.cachedIndexByPath) > 0 {
		if idx, ok := s.cachedIndexByPath[canonicalPathKey(target, style)]; ok && idx < len(items) {
			return idx
		}
		return -1
	}
	for i := range items {
		if pathcore.EqualPath(items[i].entry.Path, target, style) {
			return i
		}
	}
	return -1
}

type rankedItem struct {
	entry      Entry
	spans      []pathcore.MatchSpan
	selectable bool
	contextRow bool
	favorite   bool
}

func firstSelectableIndex(items []rankedItem) int {
	for i := range items {
		if items[i].selectable {
			return i
		}
	}
	return -1
}

func stepSelectableIndex(items []rankedItem, current int, delta int) int {
	n := len(items)
	if n == 0 || delta == 0 {
		return -1
	}
	step := 1
	if delta < 0 {
		step = -1
	}
	var start int
	if current < 0 || current >= n {
		if step > 0 {
			start = 0
		} else {
			start = n - 1
		}
		for i := 0; i < n; i++ {
			idx := (start + i*step + n) % n
			if items[idx].selectable {
				return idx
			}
		}
		return -1
	}
	for i := 1; i <= n; i++ {
		idx := (current + i*step + n) % n
		if items[idx].selectable {
			return idx
		}
	}
	return -1
}
