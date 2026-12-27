package diffviewercore

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

func BenchmarkScopePlain(b *testing.B) {
	const n = 65000
	source := strings.Repeat("    step()\n", n)
	for _, gaps := range []int{1, 64, 200} {
		b.Run(strconv.Itoa(gaps), func(b *testing.B) {
			hunks := make([]Hunk, gaps+1)
			at := n - 1
			for i := gaps; i >= 0; i-- {
				hunks[i] = Hunk{at, at + 1, at, at + 1}
				at -= i + 4
			}
			var cache ScopeHintCache
			for b.Loop() {
				cache.RebuildPrefix(1, 1, 0, hunks, n, func(int) string { return source })
			}
			if len(cache.matchScratch) != gaps || len(cache.hints) != 0 {
				b.Fatal("unexpected plain gaps")
			}
		})
	}
}

func BenchmarkGrowingRows(b *testing.B) {
	rows := make([]IdentityInput, 1000)
	for i := range rows {
		rows[i].ID = strconv.Itoa(i)
	}
	for b.Loop() {
		var c IdentityCache
		for i := range rows {
			c.Sync(i+1, func(j int) IdentityInput { return rows[j] })
		}
	}
}

func TestReservedIdentity(t *testing.T) {
	var c IdentityCache
	inputs := []IdentityInput{{}, {ID: "\x00anon#0"}}
	keys := c.Sync(2, func(i int) IdentityInput { return inputs[i] })
	if keys[1] != inputs[1].ID || keys[0] == keys[1] {
		t.Fatal(keys)
	}
}

func TestMeasurementRecovery(t *testing.T) {
	good := func(string) float32 { return 42 }
	for _, bad := range []func(string) float32{nil, func(string) float32 { return -1 }, func(string) float32 { return float32(math.Inf(1)) }, func(string) float32 { return float32(math.NaN()) }} {
		var c CountWidthCache
		var r RowMeasureCache
		for i, m := range []func(string) float32{bad, good} {
			w := c.Resolve(FontKey{}, CountBounds{pairs: [][2]uint64{{0, 0}}}, m)
			a, d, _, _ := r.Resolve(FontKey{}, "name", "a/b", 500, 0, 0, 0, true, false, m, m)
			if i == 1 && (w != 42 || a != 42 || d != 42) {
				t.Errorf("retry widths %v %v %v", w, a, d)
			}
		}
	}
	var r RowMeasureCache
	for i, w := range []float32{576, 575.75} {
		_, _, _, cut := r.Resolve(FontKey{}, "name", "a/b", w, 0, 0, 0, true, false, func(string) float32 { return 0 }, func(string) float32 { return 500 })
		if cut != (i == 1) {
			t.Errorf("budget crossing, cut=%v", cut)
		}
	}
}

func TestStatsBoundaries(t *testing.T) {
	for _, s := range []StatsStatus{StatsBinary, StatsUnknown, StatsUncountable, 255} {
		if cells := ClassifyBarCells(10, 5, s); cells != [5]BarCellKind{} {
			t.Errorf("%v: %v", s, cells)
		}
	}
	for _, v := range []uint64{1 << 53, math.MaxUint64 - 1} {
		if g, r := StatsCells(v, v+1); g != 2 || r != 3 {
			t.Errorf("majority %v %v", g, r)
		}
	}
	if name := ResolveRowDisplayName("", "", math.MaxInt); strings.Contains(name, "-") {
		t.Error(name)
	}
}

func TestProjectionExtremes(t *testing.T) {
	const m = math.MaxFloat32
	if WrappedRowCount(m, .5) != math.MaxInt32 {
		t.Error("rows")
	}
	if _, b, ok := VisibleLocalRange(1<<24, 20, 1<<24, 1); !ok || b != 1 {
		t.Error("local span")
	}
	if math.IsInf(float64(SideWrapWidth(1, 1, m, 1, true)), 0) {
		t.Error("wrap")
	}
	if math.IsInf(float64(ComputePaneLayout(m, m, 0, 0, 0, 0, 0, 1, false, false).NewX), 0) {
		t.Error("pane")
	}
	if _, ok := ComputeActiveHunkHighlight(1, 2, 0, Rect{X: m, W: m, H: 20}, true); ok {
		t.Error("rail")
	}
	top := func(_ Side, i int) float64 { return float64(i) * m / 3 }
	hunks := []Hunk{{0, 0, 1, 2}}
	p := GutterProjectParams{StageRect: Rect{Y: m}, LocalBottom: m, LineHeight: m / 3, GutterW: 5, Pane: PaneLayout{NewW: 50}, WantNew: true}
	if len(ProjectGutterBands(nil, p, hunks, nil, top, nil)) != 0 {
		t.Error("gutter")
	}
	f := PlanEmptyOldSideFiller(p.StageRect, 0, m, hunks, 5, 50, 20, 0, func(s Side, i int) float64 {
		if s == SideOld {
			return float64(i) * m
		}
		return top(s, i)
	})
	if f.HasClear || f.HasFill {
		t.Error("filler")
	}
}

func TestIndependentPaneBands(t *testing.T) {
	hunks := []Hunk{{0, 0, 0, 100}, {1, 1, 101, 102}, {2, 3, 103, 103}}
	p := GutterProjectParams{LocalBottom: 100, LineHeight: 20, GutterW: 5, Pane: PaneLayout{NewW: 200, OldW: 200}, WantNew: true, WantOld: true}
	bands := ProjectGutterBands(nil, p, hunks, nil, func(_ Side, i int) float64 { return float64(i) * 20 }, nil)
	if len(bands) != 6 {
		t.Errorf("bands %v", bands)
	}
}

func distantPairs(cache *SplitWordCache, dst []SplitWordHighlight, width float32) (int, int, []SplitWordHighlight) {
	calls, reads := 0, 0
	p := SplitWordProjectParams{LocalBottom: 100, ScrollY: 2000000, LineHeight: 20, Pane: PaneLayout{NewW: width, OldW: width}, WantOld: true, WantNew: true}
	out := ProjectSplitWordHighlights(dst, cache, p, []Hunk{{0, 100000, 0, 0}, {100001, 200001, 1, 100001}}, func(_ Side, i int) float64 { calls++; return float64(i) * 20 }, func(s Side, i int) string {
		reads++
		if s == SideOld {
			return "a"
		}
		return "b"
	}, fixedShape, false)
	return calls, reads, out
}
func TestDistantPairs(t *testing.T) {
	if calls, _, out := distantPairs(&SplitWordCache{}, nil, 200); calls > 120 || len(out) != 5 {
		t.Errorf("calls %d output %d", calls, len(out))
	}
	if _, reads, _ := distantPairs(&SplitWordCache{}, nil, 1); reads != 0 {
		t.Errorf("reads %d", reads)
	}
}
func BenchmarkDistantPairs(b *testing.B) {
	var c SplitWordCache
	var dst []SplitWordHighlight
	for b.Loop() {
		_, _, dst = distantPairs(&c, dst, 200)
	}
}

func TestExcessiveTab(t *testing.T) {
	if s, _ := ExpandTabs("\tx", 1<<20); len(s) > 256<<10 {
		t.Errorf("expanded %d bytes", len(s))
	}
	if got := DisplayOffset([]int{}, 4); got != 4 {
		t.Error(got)
	}
}

func TestDeepDirectory(t *testing.T) {
	dir := "long" + strings.Repeat("/x", 1024)
	calls := 0
	got, _ := CompactDirectoryPath(dir, float32(len(dir)), 1000, func(s string) float32 { calls++; return float32(len(s)) })
	if len(got) != 999 || calls > 32 {
		t.Fatalf("len %d calls %d", len(got), calls)
	}
}
func BenchmarkDeepDirectory(b *testing.B) {
	dir := "long" + strings.Repeat("/x", 1024)
	for b.Loop() {
		CompactDirectoryPath(dir, float32(len(dir)), 1000, func(s string) float32 { return float32(len(s)) })
	}
}

func TestRowGrowth(t *testing.T) {
	var c IdentityCache
	rows := make([]IdentityInput, 512)
	growth := 0
	for i := range rows {
		old := cap(c.keys)
		rows[i].ID = strconv.Itoa(i)
		c.Sync(i+1, func(j int) IdentityInput { return rows[j] })
		if cap(c.keys) != old {
			growth++
		}
	}
	if growth > 24 {
		t.Errorf("%d reallocations", growth)
	}
}

func TestProportionalCounts(t *testing.T) {
	var b CountBounds
	b.Observe(888, 0, StatsComplete)
	b.Observe(911, 0, StatsComplete)
	var c CountWidthCache
	w := c.Resolve(FontKey{}, b, func(s string) float32 {
		if s == "+888" {
			return 32
		}
		return 30
	})
	if w != 32 {
		t.Errorf("column width %v", w)
	}
}

func TestShapedSpanWidth(t *testing.T) {
	e := computePair("AV", "AZ", SplitWordCacheKey{Inline: InlineChar}, false, 100, 100, func(s string) (float32, func([]SplitWordSpan, int, int) []SplitWordSpan) {
		_, project := fixedShape(s)
		if s == "AV" {
			return 19, project
		}
		return 20, project
	})
	if e.OldFullW != 19 {
		t.Errorf("shaped width %v", e.OldFullW)
	}
}

func fixedShape(s string) (float32, func([]SplitWordSpan, int, int) []SplitWordSpan) {
	return float32(len([]rune(s))) * 8, func(dst []SplitWordSpan, start, end int) []SplitWordSpan {
		return append(dst, SplitWordSpan{float32(start) * 8, float32(end) * 8})
	}
}

func TestIdentityTransitions(t *testing.T) {
	for _, id := range []string{"", "a.go"} {
		var cache IdentityCache
		open := map[string]bool{"a.go": true}
		a, b := IdentityInput{ID: id, Path: "a.go"}, IdentityInput{ID: "a.go", Path: "b.go"}
		syncRows := func(rows ...IdentityInput) []string {
			return cache.Sync(len(rows), func(i int) IdentityInput { return rows[i] }, open)
		}
		syncRows(a)
		for _, rows := range [][]IdentityInput{{a, b}, {b, a}, {a}, {b, a}} {
			keys := syncRows(rows...)
			for i, f := range rows {
				if open[keys[i]] != (f == a) {
					t.Fatalf("keys %q, open %v", keys, open)
				}
			}
		}
		syncRows(b)
		if len(open) > 0 {
			t.Fatalf("removed row survived: %v", open)
		}
		syncRows(a, a)
		open[cache.keys[0]] = true
		syncRows(a)
		if len(open) > 0 {
			t.Fatal("ambiguous previous identity survived")
		}
		open["a.go"] = true
		syncRows(a, a)
		if len(open) > 0 {
			t.Fatal("ambiguous new identity inherited open state")
		}
	}
}

func TestGeneratedKeyReservedByCaller(t *testing.T) {
	var cache IdentityCache
	rows := []IdentityInput{{ID: "dup", Path: "a"}, {ID: "dup", Path: "b"}}
	open := map[string]bool{}
	syncRows := func() []string { return cache.Sync(len(rows), func(i int) IdentityInput { return rows[i] }, open) }
	key := syncRows()[1]
	open[key] = true
	rows = append(rows, IdentityInput{ID: key, Path: "c"})
	keys := syncRows()
	if keys[2] != key || open[key] || !open[keys[1]] {
		t.Fatalf("keys %q, open %v", keys, open)
	}
}

func TestIgnoreSpaceWordChanges(t *testing.T) {
	e := computePair("return  a + b", "return a + c", SplitWordCacheKey{Inline: InlineWord}, true, 400, 400, fixedShape)
	if len(e.OldSpans) != 1 || len(e.NewSpans) != 1 {
		t.Fatal(e)
	}
}

func TestFirstIDKeepsRawKey(t *testing.T) {
	var c IdentityCache
	a, b := IdentityInput{ID: "dup", Path: "a"}, IdentityInput{ID: "dup", Path: "b"}
	open := map[string]bool{"dup": true}
	for _, rows := range [][]IdentityInput{{a, b}, {b, a}, {a, b}, {b}} {
		keys := c.Sync(len(rows), func(i int) IdentityInput { return rows[i] }, open)
		if keys[0] != "dup" {
			t.Fatalf("first ID got key %q", keys[0])
		}
		for i, row := range rows {
			if open[keys[i]] != (row == a) {
				t.Fatalf("misplaced disclosure %v for %v", open, rows)
			}
		}
	}
}

func TestUniquePathMetadata(t *testing.T) {
	var c IdentityCache
	row := IdentityInput{Path: "a"}
	open := map[string]bool{"a": true}
	at := func(int) IdentityInput { return row }
	c.Sync(1, at, open)
	row.Kind = FileRenamed
	row.PreviousPath = "old"
	c.Sync(1, at, open)
	if !open["a"] {
		t.Fatal("metadata change closed a unique path")
	}
}

func BenchmarkCountWidthsContinuousUpdate(b *testing.B) {
	var cache CountWidthCache
	var bounds CountBounds
	for i := range 128 {
		bounds.Observe(uint64(i), uint64(300+i), StatsComplete)
	}
	calls := 0
	measure := func(s string) float32 { calls++; return float32(len(s)) }
	cache.Resolve(FontKey{}, bounds, measure)
	calls = 0
	bounds.pairs[0][0] = 700
	b.ReportAllocs()
	for b.Loop() {
		bounds.pairs[0][0]++
		cache.Resolve(FontKey{}, bounds, measure)
	}
	b.ReportMetric(float64(calls)/float64(b.N), "measures/op")
}

func TestCountWidthsRetainOnlyBoundedHistory(t *testing.T) {
	var c CountWidthCache
	var b CountBounds
	for i := range 300 {
		b.Observe(uint64(i), uint64(i+300), StatsComplete)
	}
	calls := 0
	measure := func(string) float32 { calls++; return 10 }
	c.Resolve(FontKey{}, b, measure)
	for i := range 1200 {
		calls = 0
		b.pairs[0][0] = uint64(i + 700)
		c.Resolve(FontKey{}, b, measure)
		if calls != 1 {
			t.Fatalf("update %d measured %d counts", i+1, calls)
		}
		if len(c.widths[0]) > 2*len(b.pairs) {
			t.Fatalf("retained %d counts", len(c.widths[0]))
		}
	}
	b.Reset(1)
	if len(b.pairs) != 0 || cap(b.pairs) > 256 {
		t.Fatalf("folded counts retained len=%d cap=%d", len(b.pairs), cap(b.pairs))
	}
	b.Observe(1, 301, StatsComplete)
	c.Resolve(FontKey{}, b, measure)
	for side, m := range c.widths {
		if len(m) > 256 {
			t.Errorf("column %d retained %d widths after shrinking", side, len(m))
		}
	}
}
