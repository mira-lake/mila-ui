package messagenav_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type numberedLookup map[uint64]bool

func (seen numberedLookup) Entry(key uint64) messagenav.Entry {
	seen[key] = true
	round := int(key / 3)
	return messagenav.Entry{ID: strconv.Itoa(round), Round: round, Label: fmt.Sprintf("Prompt %d", round)}
}

func (numberedLookup) Key(id string) uint64 {
	num, _ := strconv.ParseUint(id, 10, 64)
	return num * 3
}

func TestIndexedNavigatorOnlyResolvesRequestedRows(t *testing.T) {
	const n = 100000
	keys := make([]uint64, n)
	for i := range keys {
		keys[i] = uint64(i+1) * 3
	}
	var state messagenav.NavigatorState
	seen := numberedLookup{}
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
			Keys: matches, Lookup: seen, IndexedTurns: n, MaxRound: n,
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
	if !seen[135000] || len(seen) > 200 {
		t.Fatalf("resolved %d distinct entries for one jump", len(seen))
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
