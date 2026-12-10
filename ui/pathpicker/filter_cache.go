package pathpicker

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

type rankedItem = pathcore.CachedRow[Entry]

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

func entryPath(e Entry) string { return e.Path }

func setEntryPath(e *Entry, p string) { e.Path = p }

func (s *State) setEntries(entries []Entry, style pathcore.Style) {
	s.cache.SetEntries(entries, style, describeEntry)
}

func (s *State) useEntries(snap pathcore.EntrySnapshot[Entry]) {
	s.cache.UseSnapshot(snap)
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
	return s.cache.FindSibling(name, style)
}

func (s *State) filterEntries(query string, o Options, style pathcore.Style) ([]rankedItem, int) {
	favs := o.Favorites
	return s.cache.Filter(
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
		describeEntry,
		setEntryPath,
	)
}

func (s *State) findCachedItemByPath(items []rankedItem, target string, style pathcore.Style) int {
	return s.cache.FindRowByPath(items, target, style, entryPath)
}

func firstSelectableIndex(items []rankedItem) int {
	return pathcore.FirstSelectableIndex(items)
}
