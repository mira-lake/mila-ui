package pickercore

import (
	"math"
	"strconv"
	"testing"
)

type countedOptions struct {
	OptionSlice
	reads int
}

func (c *countedOptions) OptionAt(i int) Option {
	c.reads++
	return c.OptionSlice[i]
}

func navigationOptions(n int) (OptionSlice, []int) {
	opts, rows := make(OptionSlice, n), make([]int, n)
	for i := range opts {
		opts[i] = Option{ID: strconv.Itoa(i), Label: "Alpha"}
		rows[i] = i
	}
	return opts, rows
}

func TestInitialHighlightStopsAtFirstMatch(t *testing.T) {
	opts, rows := navigationOptions(100)
	opts[0].Disabled = true
	c := &countedOptions{OptionSlice: opts}
	if id := InitialHighlightID(c, rows, "", CompileQuery("alpha")); id != "1" || c.reads != 2 {
		t.Fatalf("highlight = %q after %d reads, want 1 after 2 reads", id, c.reads)
	}
}

func TestPopupNavigationRevalidatesPosition(t *testing.T) {
	opts, rows := navigationOptions(100)
	c := &countedOptions{OptionSlice: opts}
	var s PopupSearchState
	s.Open(c, rows, "", "")
	c.reads = 0
	for i := 1; i < len(rows); i++ {
		pos := s.SyncFilter(c, rows, "")
		if got := s.Step(c, rows, pos, NavNext, 1); got != i {
			t.Fatalf("step = %d, want %d", got, i)
		}
	}
	if c.reads > 4*len(rows) {
		t.Errorf("walking %d rows took %d reads", len(rows), c.reads)
	}
	check := func(query string, want int) {
		t.Helper()
		if got := s.SyncFilter(c, rows, query); got != want {
			t.Fatalf("position = %d, want %d", got, want)
		}
	}
	rows[99], rows[5] = rows[5], rows[99]
	check("", 5)
	opts[99].Disabled = true
	check("", -1)
	s.Hover("3")
	check("", 3)
	s.ConfirmMulti("7")
	check("", 7)
	s.ResetAfterClearQuery(c, rows)
	check("", 0)
	for i := 0; i < 50; i++ {
		opts[i].Disabled = true
	}
	c.reads = 0
	check("a", 50)
	if c.reads > 52 {
		t.Errorf("query change took %d reads, want at most 52", c.reads)
	}
}

func TestClosedPopupIgnoresNavigation(t *testing.T) {
	opts, rows := navigationOptions(2)
	c := &countedOptions{OptionSlice: opts}
	var s PopupSearchState
	s.Open(c, rows, "", "")
	s.Close()
	c.reads = 0
	if pos := s.SyncFilter(c, rows, "a"); pos != -1 || s.ActiveID() != "" {
		t.Errorf("closed sync = %d, %q", pos, s.ActiveID())
	}
	s.Close()
	if pos := s.Step(c, rows, -1, NavNext, 1); pos != -1 || s.ActiveID() != "" {
		t.Errorf("closed step = %d, %q", pos, s.ActiveID())
	}
	if c.reads != 0 {
		t.Errorf("closed navigation read %d options", c.reads)
	}
	s.Open(c, rows, "1", "")
	if got := s.SyncFilter(c, rows, ""); got != 1 {
		t.Errorf("reopened position = %d", got)
	}
}

func TestPageNavigationBounds(t *testing.T) {
	opts, rows := navigationOptions(4)
	if got := NavigateHighlight(opts, rows, 1, NavPageDown, math.MaxInt); got != 3 {
		t.Errorf("large page landed on %d, want 3", got)
	}
	for _, tc := range []struct {
		action NavAction
		want   int
	}{{NavPageDown, 0}, {NavPageUp, 1}} {
		if got := NavigateHighlight(opts, rows[:2], 5, tc.action, 1); got != tc.want {
			t.Errorf("stale start %v = %d, want %d", tc.action, got, tc.want)
		}
	}
	for i := range opts {
		opts[i].Disabled = true
	}
	for _, action := range []NavAction{NavPageUp, NavPageDown} {
		if got := NavigateHighlight(opts, rows, 5, action, 1); got != -1 {
			t.Errorf("disabled page = %d", got)
		}
	}
}

func BenchmarkPopupWalk(b *testing.B) {
	opts, rows := navigationOptions(10000)
	var catalog OptionCatalog = opts
	for b.Loop() {
		var s PopupSearchState
		s.Open(catalog, rows, "", "")
		for range rows[1:] {
			s.Step(catalog, rows, s.SyncFilter(catalog, rows, ""), NavNext, 1)
		}
	}
}

func BenchmarkInitialHighlight(b *testing.B) {
	opts, rows := navigationOptions(10000)
	var catalog OptionCatalog = opts
	q := CompileQuery("alpha")
	for b.Loop() {
		InitialHighlightID(catalog, rows, "", q)
	}
}
