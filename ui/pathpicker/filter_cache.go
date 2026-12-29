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
	s.preloadPath = ""
	s.entries = entries
	s.listing = nil
	s.activeListing = nil
	s.activeRowKey = ""
	s.rankedVer = 0
	s.cache.SetEntries(len(entries), style, func(i int) pathcore.EntryDescriptor {
		return describeEntry(entries[i])
	})
}

func (s *State) useEntries(entries []Entry, idx pathcore.EntryIndex) {
	s.entries = entries
	s.listing = nil
	s.activeListing = nil
	s.activeRowKey = ""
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

func (s *State) filterEntries(query string, o Options, favs []Place, style pathcore.Style) (*listing, int) {
	rows, hidden := s.cache.Filter(
		s.dir.LoadedDir,
		pathcore.FilterOptions{
			Query:                    query,
			RevealPath:               s.createdHiddenPath,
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
	if ver := s.cache.FilterVersion(); s.listing == nil || ver != s.rankedVer {
		s.listing = newListing(s.entries, rows, s.cache.Rows())
		s.rankedVer = ver
	}
	return s.listing, hidden
}

// Share immutable rows with the kernel. Only mounted and selected rows
// materialize a complete entry. Duplicate paths need distinct list keys.
type listing struct {
	entries         []Entry
	items           []pathcore.CachedRow
	rowKeys         []string
	index           pathcore.RowIndex
	extra           map[string]int
	firstSelectable int
}

func newListing(entries []Entry, rows []pathcore.CachedRow, index pathcore.RowIndex) *listing {
	l := &listing{firstSelectable: -1, entries: entries, items: rows, index: index, rowKeys: make([]string, len(rows))}
	for i, r := range rows {
		if l.firstSelectable < 0 && r.Selectable {
			l.firstSelectable = i
		}
		key := index.EntryKey(r.Index)
		if !r.DirectKey {
			if l.extra == nil {
				l.extra = make(map[string]int)
			}
			key = key + "\x00" + strconv.Itoa(r.Index)
			l.extra[key] = i
		}
		l.rowKeys[i] = key
	}
	return l
}

func (l *listing) itemAt(i int) rankedItem {
	r := l.items[i]
	e := l.entries[r.Index]
	if r.ResolvedPath != "" {
		e.Path = r.ResolvedPath
	}
	return rankedItem{Entry: e, Spans: r.Spans, Selectable: r.Selectable, ContextRow: r.ContextRow, Favorite: r.Favorite}
}

func (l *listing) itemByKey(key string) (rankedItem, int, bool) {
	if l != nil {
		i, ok := l.index.Lookup(key)
		if !ok {
			i, ok = l.extra[key]
		}
		if ok {
			return l.itemAt(i), i, true
		}
	}
	return rankedItem{}, -1, false
}

func (s *State) findCachedItemByPath(l *listing, target string, style pathcore.Style) int {
	if l == nil {
		return -1
	}
	items := l.items
	if idx, indexed := s.cache.FindIndexedRow(target, style, len(items)); indexed {
		return idx
	}
	for i := range items {
		if pathcore.EqualPath(l.itemAt(i).Entry.Path, target, style) {
			return i
		}
	}
	return -1
}

func (s *State) findSelectableItemByPath(l *listing, target string, style pathcore.Style) int {
	idx := s.findCachedItemByPath(l, target, style)
	if idx < 0 {
		return -1
	}
	if l.items[idx].Selectable {
		return idx
	}
	if len(l.extra) == 0 {
		return -1
	}
	for i := idx + 1; i < len(l.items); i++ {
		if l.items[i].Selectable && pathcore.EqualPath(l.itemAt(i).Entry.Path, target, style) {
			return i
		}
	}
	return -1
}
