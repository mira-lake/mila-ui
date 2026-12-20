package messagenav

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
)

// IndexQuery describes the directory projection requested by IndexedNavigator.
// The rail always requests the empty query. A nonzero Round means an exact
// number search, including chapters belonging to that turn.
type IndexQuery struct {
	// Text is the trimmed, lowercased query, including any leading #.
	Text string
	// Round is the positive turn number for numeric queries, zero otherwise.
	Round int
	// IncludeReverted reports the current history preference.
	IncludeReverted bool
}

// Matches tests an entry using the same search rules as Navigator.
func (q IndexQuery) Matches(e Entry) bool {
	return messagenavcore.MatchesEntry(toCoreEntry(e), q.Text, true, false, !q.IncludeReverted)
}

// EntryLookup resolves anchors in one immutable history snapshot.
type EntryLookup interface {
	// Entry returns metadata for a key in the result without loading its reply.
	Entry(key uint64) Entry
	// Key returns an anchor's stable key, or zero for an unknown ID.
	Key(id string) uint64
}

// EntryIndex is an immutable view of directory results in conversation order.
// Keep keys stable across queries, appends and page eviction.
type EntryIndex struct {
	// Keys contains the matching nonzero keys in strictly increasing order.
	Keys []uint64
	// Lookup maps between keys and entries. A nil lookup yields no rows.
	Lookup EntryLookup
	// IndexedTurns counts non-reverted turns for the unfiltered summary.
	IndexedTurns int
	// MaxRound is the largest turn number, used to size the number column.
	MaxRound int
}

// IndexedNavigator is Navigator for a host with a searchable history index.
// Read supplies the matching keys reactively. The navigator resolves entries
// only for displayed rows, navigation and accessibility. Keep read and the
// index callbacks fast and synchronous. For external data, fetch outside the
// view and publish a new immutable index when it arrives. A nil state or
// reader returns an empty element.
func IndexedNavigator(s *NavigatorState, read func(IndexQuery) EntryIndex, o NavigatorOptions) ui.Element {
	if s == nil || read == nil {
		return ui.Element{}
	}
	return mountNavigator(s, func(includeReverted bool) *entryProjection {
		return indexedProjection(read, includeReverted)
	}, o)
}

func indexedProjection(read func(IndexQuery) EntryIndex, includeReverted bool) *entryProjection {
	project := func(query string) *entrySnapshot {
		round, _ := messagenavcore.QueryRound(query)
		index := read(IndexQuery{Text: query, Round: round, IncludeReverted: includeReverted})
		if index.Lookup == nil {
			index.Keys = nil
		}
		return &entrySnapshot{keys: index.Keys, index: &index}
	}
	all := project("")
	return &entryProjection{
		view:    entryView{index: all, search: project, excludeReverted: !includeReverted},
		indexed: all.index.IndexedTurns,
	}
}

func (r *entrySnapshot) item(i int) Entry {
	if r.index != nil {
		return r.index.Lookup.Entry(r.keys[i])
	}
	return r.items[i]
}

// EntryCount returns the number of displayed anchors.
func (r *entrySnapshot) EntryCount() int { return len(r.keys) }

// EntryAt resolves the anchor at display position i.
func (r *entrySnapshot) EntryAt(i int) messagenavcore.Entry {
	return toCoreEntry(r.item(i))
}

// DisplayIndex returns an anchor's current result position or -1.
func (r *entrySnapshot) DisplayIndex(id string) int {
	if r.index != nil && len(r.keys) > 0 {
		k := r.index.Lookup.Key(id)
		if k != 0 {
			if i, found := slices.BinarySearch(r.keys, k); found && r.item(i).ID == id {
				return i
			}
		}
	} else if i, ok := r.byID[id]; ok {
		return i
	}
	return -1
}
