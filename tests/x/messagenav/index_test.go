package messagenav_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

type numberedLookup struct {
	seen  map[uint64]bool
	calls int
}

func (l *numberedLookup) Entry(key uint64) messagenav.Entry {
	l.seen[key] = true
	l.calls++
	round := int(key / 3)
	return messagenav.Entry{ID: strconv.Itoa(round), Round: round, Meta: "Turn", Label: fmt.Sprintf("Prompt %d", round)}
}

func (*numberedLookup) Key(id string) uint64 {
	num, _ := strconv.ParseUint(id, 10, 64)
	return num * 3
}

func numberedIndex(n int) ([]uint64, *numberedLookup) {
	keys := make([]uint64, n)
	for i := range keys {
		keys[i] = uint64(i+1) * 3
	}
	return keys, &numberedLookup{seen: make(map[uint64]bool)}
}

func TestIndexedNavigatorOnlyResolvesRequestedRows(t *testing.T) {
	const n = 100000
	keys, lookup := numberedIndex(n)
	var state messagenav.NavigatorState
	var jumps []string
	read := func(q messagenav.IndexQuery) messagenav.EntryIndex {
		matches := keys
		if q.Text != "" {
			matches = nil
			if q.Round > 0 && q.Round <= n {
				matches = keys[q.Round-1 : q.Round]
			}
		}
		return messagenav.EntryIndex{
			Keys: matches, Lookup: lookup, IndexedTurns: n, MaxRound: n,
		}
	}
	h := testkit.New(t, func() {
		messagenav.IndexedNavigator(&state, read, messagenav.NavigatorOptions{
			Options:    messagenav.Options{ActiveID: prop.Str("100000"), OnNavigate: func(id string) { jumps = append(jumps, id) }},
			TotalTurns: func() int { return n }, SavedTurns: func() int { return n },
		})
	}, testkit.WithSize(900, 700), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if err := h.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if !h.HasText("100,000 / 100,000 turns · 100,000 saved") {
		t.Fatal("missing complete index summary")
	}
	h.Type("#45000")
	if !h.HasText("Prompt 45000") || len(jumps) != 0 {
		t.Fatal("numeric projection did not isolate the requested row")
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(jumps, []string{"45000"}) || state.Open() {
		t.Fatalf("selection=%q, open=%v", jumps, state.Open())
	}
	if !lookup.seen[135000] || len(lookup.seen) > 200 {
		t.Fatalf("resolved %d distinct entries for one jump", len(lookup.seen))
	}
}

func TestIndexedNavigatorBoundsFocusedKeysAndHover(t *testing.T) {
	const n = 100000
	keys, lookup := numberedIndex(n)
	var state messagenav.NavigatorState
	var jumps []string
	h := testkit.New(t, func() {
		messagenav.IndexedNavigator(&state, func(messagenav.IndexQuery) messagenav.EntryIndex {
			return messagenav.EntryIndex{Keys: keys, Lookup: lookup, IndexedTurns: n, MaxRound: n}
		}, messagenav.NavigatorOptions{
			Options: messagenav.Options{ActiveID: prop.Str("1"), OnNavigate: func(id string) { jumps = append(jumps, id) }},
		})
	}, testkit.WithSize(900, 700))
	h.SetLocale("en")
	row, ok := h.AccessByRole(ui.RoleButton, "Prompt 2")
	if !ok {
		t.Fatal("missing rail button")
	}
	if _, ok := h.AccessByRole(ui.RoleListItem, "Turn · Prompt 2"); !ok {
		t.Error("missing accessible row name")
	}
	pt := row.Bounds.Center()
	h.MoveTo(pt)
	h.Advance(300 * time.Millisecond)
	if !h.HasText("Prompt 2") {
		t.Error("rail preview did not open")
	}
	next, ok := h.AccessByRole(ui.RoleButton, "Prompt 3")
	if !ok {
		t.Fatal("missing adjacent rail button")
	}
	positions := []ui.Point{next.Bounds.Center(), pt}
	before := lookup.calls
	for i := range 8 {
		h.MoveTo(positions[i%2])
		h.Advance(16 * time.Millisecond)
	}
	t.Logf("resolutions during movement = %d", lookup.calls-before)
	if calls := lookup.calls - before; calls > 48 {
		t.Errorf("eight moves between rail buttons resolved %d entries", calls)
	}
	h.ClickAt(pt)
	before = lookup.calls
	h.Key(0, ui.KeyZ)
	t.Logf("resolutions for one unmatched letter = %d", lookup.calls-before)
	if calls := lookup.calls - before; calls > 8 {
		t.Errorf("one unmatched letter resolved %d entries", calls)
	}
	h.Key(0, ui.KeyDown)
	if !slices.Equal(jumps, []string{"2", "3"}) {
		t.Errorf("rail click and arrow selections = %q", jumps)
	}
}

func TestIndexQueryMatchesExactRound(t *testing.T) {
	q := messagenav.IndexQuery{Round: 5}
	if q.Matches(messagenav.Entry{Round: 1}) || !q.Matches(messagenav.Entry{Round: 5, Kind: messagenav.Chapter}) ||
		q.Matches(messagenav.Entry{Round: 5, Reverted: true}) {
		t.Fatal("exact round and history filters did not apply together")
	}
	q.IncludeReverted = true
	if !q.Matches(messagenav.Entry{Round: 5, Reverted: true}) {
		t.Fatal("reverted turn missing after opting in")
	}
}

func TestIndexedNavigatorPinnedDirectoryKeys(t *testing.T) {
	const n = 100000
	keys, lookup := numberedIndex(n)
	var state messagenav.NavigatorState
	state.SetOpen(true)
	prefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
	var jumps []string
	h := testkit.New(t, func() {
		messagenav.IndexedNavigator(&state, func(messagenav.IndexQuery) messagenav.EntryIndex {
			return messagenav.EntryIndex{Keys: keys, Lookup: lookup, IndexedTurns: n, MaxRound: n}
		}, messagenav.NavigatorOptions{
			Options: messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }},
			Prefs:   prefs,
		})
	}, testkit.WithSize(900, 700), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if err := h.Click("Search conversation"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyEnter)
	before := lookup.calls
	h.Key(0, ui.KeyZ)
	if calls := lookup.calls - before; calls > 8 {
		t.Errorf("focused directory resolved %d entries for one letter", calls)
	}
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if !state.Open() || !slices.Equal(jumps, []string{"1", "2", "2"}) {
		t.Fatalf("pinned selection and activation = %q, open=%v", jumps, state.Open())
	}
}

func TestDirectorySliceRetainsPrefixSearch(t *testing.T) {
	var state messagenav.State
	entries := []messagenav.Entry{{ID: "a", Meta: "A", Label: "First"}, {ID: "z", Meta: "Z", Label: "Last"}}
	var jumps []string
	h := testkit.New(t, func() {
		messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
			Options: messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }},
		})
	}, testkit.WithSize(500, 400))
	if err := h.Click("First"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyZ)
	if !slices.Equal(jumps, []string{"a", "z"}) {
		t.Fatalf("slice prefix selection = %q", jumps)
	}
}

func TestIndexedNavigatorAcceptsHostTextMatches(t *testing.T) {
	var state messagenav.NavigatorState
	state.SetOpen(true)
	prefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
	var jumps []string
	h := testkit.New(t, func() {
		messagenav.IndexedNavigator(&state, func(q messagenav.IndexQuery) messagenav.EntryIndex {
			var keys []uint64
			if q.Text == "" || q.Text == "attachment" {
				keys = []uint64{10}
			}
			return messagenav.EntryIndex{
				Keys: keys, Lookup: sampleLookup{{ID: "first", Label: "Prompt", Round: 1}},
				IndexedTurns: 1, MaxRound: 1,
			}
		}, messagenav.NavigatorOptions{
			Options: messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }},
			Prefs:   prefs,
		})
	}, testkit.WithSize(900, 700), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if err := h.Click("Search conversation"); err != nil {
		t.Fatal(err)
	}
	h.Type("attachment")
	h.Key(0, ui.KeyEnter)
	if err := h.Click("Prompt"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(jumps, []string{"first", "first"}) {
		t.Fatalf("enter and click on host search results = %q", jumps)
	}
}

type sampleLookup []messagenav.Entry

func (s sampleLookup) Entry(key uint64) messagenav.Entry { return s[key/10-1] }

func (s sampleLookup) Key(id string) uint64 {
	for i, e := range s {
		if e.ID == id {
			return uint64(i+1) * 10
		}
	}
	return 0
}

func TestIndexedNavigatorRevalidatesVisibleResults(t *testing.T) {
	var state messagenav.NavigatorState
	state.SetOpen(true)
	prefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
	source := ui.NewSignalFunc([]messagenav.Entry{
		{ID: "a", Label: "Review", Round: 1},
		{ID: "b", Label: "Review chapter", Round: 1, Kind: messagenav.Chapter},
		{ID: "c", Label: "Previous review", Round: 2, Reverted: true},
	}, nil)
	var jumps []string
	h := testkit.New(t, func() {
		messagenav.IndexedNavigator(&state, func(q messagenav.IndexQuery) messagenav.EntryIndex {
			entries := source.Get()
			var keys []uint64
			for i, e := range entries {
				if q.Matches(e) {
					keys = append(keys, uint64((i+1)*10))
				}
			}
			return messagenav.EntryIndex{
				Keys: keys, Lookup: sampleLookup(entries), IndexedTurns: 1, MaxRound: 2,
			}
		}, messagenav.NavigatorOptions{
			Options: messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }},
			Prefs:   prefs,
		})
	}, testkit.WithSize(900, 700), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if err := h.Click("Search conversation"); err != nil {
		t.Fatal(err)
	}
	h.Type("ReVieW")
	if h.HasText("Previous review") {
		t.Fatal("reverted entry was visible")
	}
	row, ok := h.AccessByRole(ui.RoleButton, "Review chapter")
	if !ok {
		t.Fatal("missing matching chapter")
	}
	pt := row.Bounds.Center()
	h.Press(pt, 0)
	next := slices.Clone(source.Peek())
	next[1].Label = "Updated chapter"
	source.Set(next)
	h.Frame()
	h.Release(pt)
	if len(jumps) != 0 {
		t.Fatalf("pressed chapter no longer matches: %q", jumps)
	}
	if err := h.Click("Include reverted history"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("Previous review"); err != nil {
		t.Fatal(err)
	}
	if !state.Open() || !slices.Equal(jumps, []string{"c"}) {
		t.Fatalf("lost selection in filtered index: %q", jumps)
	}
}

func TestIndexedNavigatorWaitsForCompleteIndex(t *testing.T) {
	var state messagenav.NavigatorState
	state.SetOpen(true)
	ready := ui.NewSignal(false)
	h := testkit.New(t, func() {
		messagenav.IndexedNavigator(&state, func(q messagenav.IndexQuery) messagenav.EntryIndex {
			result := messagenav.EntryIndex{Keys: []uint64{10}, IndexedTurns: 1, MaxRound: 1}
			if ready.Get() {
				result.Lookup = sampleLookup{{ID: "first", Label: "First prompt", Round: 1}}
			}
			return result
		}, messagenav.NavigatorOptions{})
	}, testkit.WithSize(900, 700), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if h.HasText("First prompt") {
		t.Fatal("incomplete index exposed a row")
	}
	ready.Set(true)
	h.Frame()
	if !h.HasText("First prompt") {
		t.Fatal("index was not refreshed")
	}
}

func TestDirectoryPrefixSearchWithoutMetadata(t *testing.T) {
	var state messagenav.State
	entries := []messagenav.Entry{{ID: "a", Label: "First"}, {ID: "z", Label: "Zebra"}}
	var jumps []string
	h := testkit.New(t, func() {
		messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
			Options: messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }},
		})
	}, testkit.WithSize(500, 400))
	if err := h.Click("First"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyZ)
	if !slices.Equal(jumps, []string{"a", "z"}) {
		t.Fatalf("slice prefix selection = %q", jumps)
	}
}
