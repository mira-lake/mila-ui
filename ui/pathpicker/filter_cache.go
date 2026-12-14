package pathpicker

import (
	"strconv"

	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

type rankedItem struct {
	Entry      Entry
	Spans      []pathcore.MatchSpan
	Selectable bool
	ContextRow bool
	Favorite   bool
}

func describeEntry(e Entry) pathcore.EntryDescriptor {
	return pathcore.EntryDescriptor{
		Name:     e.Name,
		Path:     e.Path,
		IsDir:    e.IsDir,
		Hidden:   e.Hidden,
		Favorite: e.Favorite,
		Disabled: e.Disabled,
	}
}

func (s *State) setEntries(entries []Entry, style pathcore.Style) {
	s.entries = entries
	s.ranked = nil
	s.rowKeys = nil
	s.rowIndex = nil
	s.rankedVer = 0
	s.cache.SetEntries(len(entries), style, func(i int) pathcore.EntryDescriptor {
		return describeEntry(entries[i])
	})
}

func (s *State) useEntries(entries []Entry, idx pathcore.EntryIndex) {
	s.entries = entries
	s.ranked = nil
	s.rowKeys = nil
	s.rowIndex = nil
	s.rankedVer = 0
	s.cache.UseIndex(idx)
}

func (s *State) validateCreateName(name string, style pathcore.Style) pathcore.NameProblem {
	return s.cache.ValidateCreateName(name, style)
}

// findExistingSibling checks the complete unfiltered entries of the loaded
// directory for an exact name match (case-insensitive on Windows, exact on POSIX).
func (s *State) findExistingSibling(name string, dir string, style pathcore.Style) (Entry, bool) {
	if s.dir.Status != pathcore.LoadReady || !pathcore.EqualPath(s.dir.LoadedDir, dir, style) {
		return Entry{}, false
	}
	if idx := s.cache.FindSiblingIndex(name, style); idx >= 0 && idx < len(s.entries) {
		return s.entries[idx], true
	}
	return Entry{}, false
}

func (s *State) filterEntries(query string, o Options, favs []Place, style pathcore.Style) ([]rankedItem, []string, map[string]int, int) {
	rows, hidden := s.cache.Filter(
		s.dir.LoadedDir,
		pathcore.FilterOptions{
			Query:                    query,
			ShowHidden:               s.showHidden,
			FileMode:                 o.Mode == ModeFile,
			ShowFilesInDirectoryMode: o.ShowFilesInDirectoryMode,
			AllowedExtensions:        o.AllowedExtensions,
		},
		style,
		len(favs),
		func(i int) string { return favs[i].Path },
		func(i int) pathcore.EntryDescriptor { return describeEntry(s.entries[i]) },
	)
	if len(rows) == 0 {
		s.ranked = nil
		s.rowKeys = nil
		s.rowIndex = nil
		s.rankedVer = s.cache.FilterVersion()
		return nil, nil, nil, hidden
	}
	if ver := s.cache.FilterVersion(); ver != s.rankedVer || len(s.ranked) != len(rows) {
		items := make([]rankedItem, len(rows))
		keys := make([]string, len(rows))
		index := make(map[string]int, len(rows))
		for i, r := range rows {
			entry := s.entries[r.Index]
			if r.ResolvedPath != "" {
				entry.Path = r.ResolvedPath
			}
			items[i] = rankedItem{
				Entry:      entry,
				Spans:      r.Spans,
				Selectable: r.Selectable,
				ContextRow: r.ContextRow,
				Favorite:   r.Favorite,
			}
			k := entry.Path
			if k == "" {
				k = entry.Name
			}
			if _, exists := index[k]; exists {
				k = k + "\x00" + strconv.Itoa(i)
			}
			keys[i] = k
			index[k] = i
		}
		s.ranked = items
		s.rowKeys = keys
		s.rowIndex = index
		s.rankedVer = ver
	}
	return s.ranked, s.rowKeys, s.rowIndex, hidden
}

func (s *State) findCachedItemByPath(items []rankedItem, target string, style pathcore.Style) int {
	if idx, indexed := s.cache.FindIndexedRow(target, style, len(items)); indexed {
		return idx
	}
	for i := range items {
		if pathcore.EqualPath(items[i].Entry.Path, target, style) {
			return i
		}
	}
	return -1
}

func firstSelectableIndex(items []rankedItem) int {
	for i := range items {
		if items[i].Selectable {
			return i
		}
	}
	return -1
}
