package messagenav

import (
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

// Matches checks history visibility, then the exact round or the default
// text fields (Label, Detail and Meta). Hosts can index additional text.
func (q IndexQuery) Matches(e Entry) bool {
	if q.Round > 0 {
		return e.Round == q.Round && (q.IncludeReverted || !e.Reverted)
	}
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
// The reader supplies matching keys reactively. Text matches can include
// content such as attachment names. Use the search field to find entries.
// List navigation resolves only displayed, selected or requested entries.
// Keep callbacks synchronous. Fetch external data outside the view and
// publish an immutable result for the current query only. A nil state or
// reader returns an empty element.
func IndexedNavigator(s *NavigatorState, read func(IndexQuery) EntryIndex, o NavigatorOptions) ui.Element {
	if s == nil || read == nil {
		return ui.Element{}
	}
	return mountNavigator(s, func(includeReverted bool) *entryProjection {
		return indexedProjection(read, includeReverted)
	}, true, o)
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

// DisplayEntry resolves the anchor and its position together.
func (r *entrySnapshot) DisplayEntry(id string) (int, messagenavcore.Entry) {
	i, e := r.lookup(id)
	return i, toCoreEntry(e)
}
