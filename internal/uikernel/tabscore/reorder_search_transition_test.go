package tabscore

import "testing"

func TestReplacingDragPress(t *testing.T) {
	items := testTabList{{ID: "a"}, {ID: "b"}}
	for _, next := range []int{0, 1} {
		var d DragState
		bounds := Rect{W: 200, H: 36}
		BeginDragPress(&d, items, 0, 10, 0, 0, 80, 0)
		BeginDragTrack(&d, items, 0, bounds, 12, true)
		d.MarkLifted()
		if next == 1 {
			d.CancelPress()
		}
		BeginDragPress(&d, items, next, 10, 0, 0, 80, 0)
		if d.IsLifted() || d.canceled || d.suppressID != "" {
			t.Errorf("press %d inherited lifted=%t canceled=%t suppression=%q", next, d.lifted, d.canceled, d.suppressID)
		}
		if BeginDragTrack(&d, items, next, bounds, 4, true) || !BeginDragTrack(&d, items, next, bounds, 1, true) {
			t.Errorf("press %d failed fresh drag threshold", next)
		}
	}
}

func TestSettleRequiresPreservedNeighborOrder(t *testing.T) {
	for _, tc := range []struct {
		order  string
		action SettleAction
	}{{"cab", SettleNone}, {"bac", SettleSeed}, {"abc", SettleSeed}, {"bca", SettleSeed}, {"acb", SettleNone}, {"ab", SettleNone}} {
		d := DragState{awaitCommitID: "a", awaitCommitTo: 1, awaitVisualX: 52, awaitSlots: []Slot{{ID: "a", W: 80}, {ID: "b", X: 84, W: 40}, {ID: "c", X: 128, W: 204}}}
		var items testTabList
		for _, r := range tc.order {
			items = append(items, TabMeta{ID: string(r)})
		}
		ResolvePostCommitDrag(&d, items, false, false)
		if got, _ := d.StepSettleItem("a"); got != tc.action {
			t.Errorf("order %s: action %v want %v", tc.order, got, tc.action)
		}
	}
}

func TestEmptySearchSourcesReleaseQuery(t *testing.T) {
	for _, empty := range []func(*SearchState){
		func(s *SearchState) { FilterOpenTabs(s, nil) }, func(s *SearchState) { FilterRecentEntries(s, nil) },
		func(s *SearchState) { FilterOpenTabs(s, testTabList{}) }, func(s *SearchState) { FilterRecentEntries(s, testRecentList{}) },
	} {
		s := NewSearchState()
		s.Query = "abcdef"
		FilterOpenTabs(&s, testTabList{{Label: "abcdef"}})
		s.Query = ""
		empty(&s)
		if s.queryValid || s.queryCacheRaw != "" {
			t.Error("empty source retained stale query")
		}
	}
}

func growSearchBuffer() []int {
	var buf []int
	for i := 1; i <= 4096; i++ {
		buf = prepareIntScratch(buf, i)
	}
	return buf
}

func TestSearchScratchGrowth(t *testing.T) {
	if got := testing.AllocsPerRun(2, func() { growSearchBuffer() }); got > 64 {
		t.Fatalf("incremental growth allocated %v times", got)
	}
}

func BenchmarkSearchScratchGrowth(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		growSearchBuffer()
	}
}

func TestRecentRowKeyWithoutPreparedTable(t *testing.T) {
	entries := make(testRecentList, searchLinearDupThreshold+1)
	s := NewSearchState()
	indices, _ := FilterRecentEntries(&s, entries)
	if RecentRowKey(&s, entries, indices, 0) == RecentRowKey(&s, entries, indices, len(indices)-1) {
		t.Fatal("duplicate entries shared an element key")
	}
}
