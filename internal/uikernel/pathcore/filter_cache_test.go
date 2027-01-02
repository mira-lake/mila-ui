package pathcore

import (
	"fmt"
	"slices"
	"testing"
)

type testEntry struct {
	name     string
	path     string
	isDir    bool
	hidden   bool
	favorite bool
	disabled bool
}

func describeTestEntry(e testEntry) EntryDescriptor {
	return EntryDescriptor{
		Name:     e.name,
		Path:     e.path,
		IsDir:    e.isDir,
		Hidden:   e.hidden,
		Favorite: e.favorite,
		Disabled: e.disabled,
	}
}

func TestCanonicalPathKeyUnicodeAndWindowsFolding(t *testing.T) {
	if got := CanonicalPathKey("/Work/Demo/", StylePOSIX); got != "/Work/Demo" {
		t.Fatalf("POSIX key = %q, want /Work/Demo", got)
	}
	if CanonicalPathKey("/Work/Demo", StylePOSIX) == CanonicalPathKey("/Work/demo", StylePOSIX) {
		t.Fatal("POSIX key folded ASCII case")
	}

	// Equivalent Unicode case-fold classes collapse to the same Windows key.
	for _, group := range [][]string{{"Σ", "ς", "σ"}, {"K", "k", "K"}, {"S", "s", "ſ"}} {
		first := CanonicalPathKey(`C:\work\`+group[0], StyleWindows)
		for _, alias := range group[1:] {
			if got := CanonicalPathKey(`c:/WORK/`+alias, StyleWindows); got != first {
				t.Fatalf("Windows key for %q = %q, want %q", alias, got, first)
			}
		}
	}
	// Turkish dotted capital I (İ) and ASCII i remain distinct.
	if CanonicalPathKey(`C:\work\İ.txt`, StyleWindows) == CanonicalPathKey(`C:\work\i.txt`, StyleWindows) {
		t.Fatal("distinct Windows names İ.txt and i.txt collided")
	}
}

func TestFavoriteSetSyncAndZeroAllocSteadyState(t *testing.T) {
	var nilFav *FavoriteSet
	nilFav.Sync(1, func(int) string { return "/a" }, StylePOSIX)
	nilFav.Reset()
	if nilFav.Contains("/a", false) || !nilFav.Contains("", true) {
		t.Fatal("nil FavoriteSet contract mismatch")
	}

	var favs FavoriteSet
	paths := []string{"/work/alpha", "/work/beta"}
	favs.Sync(len(paths), func(i int) string { return paths[i] }, StylePOSIX)
	if !favs.Contains("/work/alpha", false) || favs.Contains("/work/ALPHA", false) || favs.Contains("", false) {
		t.Fatal("unexpected POSIX favorite lookup")
	}

	allocs := testing.AllocsPerRun(50, func() {
		favs.Sync(len(paths), func(i int) string { return paths[i] }, StylePOSIX)
	})
	if allocs != 0 {
		t.Fatalf("steady-state FavoriteSet.Sync allocs = %v, want 0", allocs)
	}

	// Switching style updates keys.
	favs.Sync(len(paths), func(i int) string { return paths[i] }, StyleWindows)
	if !favs.Contains(`\work\alpha`, false) {
		t.Fatal("Windows style switch did not rebuild favorite set")
	}

	favs.Sync(0, nil, StyleWindows)
	if favs.Contains(`\work\alpha`, false) {
		t.Fatal("clearing FavoriteSet retained stale path")
	}
	favs.Reset()
}

func TestFavoriteSetSyncNegativeCountClearsWithoutPanic(t *testing.T) {
	paths := []string{"/work/alpha", "/work/beta"}
	pathAt := func(i int) string { return paths[i] }

	var favs FavoriteSet
	favs.Sync(len(paths), pathAt, StylePOSIX)
	if !favs.Contains("/work/alpha", false) {
		t.Fatal("expected synced favorite before negative count")
	}

	favs.Sync(-1, pathAt, StylePOSIX)
	if favs.Contains("/work/alpha", false) || favs.Contains("/work/beta", false) {
		t.Fatal("negative count did not clear favorites")
	}

	// Steady-state empty FavoriteSet with negative count stays zero-allocation.
	allocs := testing.AllocsPerRun(50, func() {
		favs.Sync(-5, pathAt, StylePOSIX)
	})
	if allocs != 0 {
		t.Fatalf("empty FavoriteSet.Sync(-5) allocs = %v, want 0", allocs)
	}

	favs.Sync(len(paths), pathAt, StylePOSIX)
	favs.Sync(-100, pathAt, StyleWindows)
	if favs.Contains(`\work\alpha`, false) || favs.Contains("/work/alpha", false) {
		t.Fatal("negative count with style change retained stale favorites")
	}

	// FilterCache.Filter forwards favCount directly to FavoriteSet.Sync.
	entries := []testEntry{{name: "alpha", path: "/work/alpha", isDir: true}}
	readAt := func(i int) EntryDescriptor { return describeTestEntry(entries[i]) }
	var cache FilterCache
	cache.SetEntries(len(entries), StylePOSIX, readAt)
	rows, _ := cache.Filter("/work", FilterOptions{}, StylePOSIX, -3, pathAt, readAt)
	if len(rows) != 1 || rows[0].Favorite {
		t.Fatalf("Filter with negative favCount = %+v, want 1 non-favorite row", rows)
	}
}

func TestFilterCacheIndexSiblingValidationAndZeroAllocHit(t *testing.T) {
	var nilCache *FilterCache
	nilCache.SetEntries(0, StylePOSIX, nil)
	nilCache.UseIndex(EntryIndex{})
	nilCache.Reset()
	nilCache.ResetFavoriteOrder()
	if nilCache.IsFavorite("/work", false) || !nilCache.IsFavorite("/work", true) {
		t.Fatal("nil cache lost entry favorite")
	}
	nilCache.InvalidateCreateValidation()
	if nilCache.EntryStyle() != StyleAuto ||
		nilCache.ValidateCreateName("ok", StylePOSIX) != NameOK {
		t.Fatal("nil FilterCache accessors failed")
	}
	if idx := nilCache.FindSiblingIndex("ok", StylePOSIX); idx >= 0 {
		t.Fatal("nil FindSiblingIndex matched")
	}
	if rows, hidden := nilCache.Filter("/p", FilterOptions{}, StylePOSIX, 0, nil, nil); rows != nil || hidden != 0 {
		t.Fatal("nil Filter returned results")
	}
	if idx, indexed := nilCache.FindIndexedRow("/p/a", StylePOSIX, 1); idx != -1 || indexed {
		t.Fatalf("nil FindIndexedRow = (%d, %v), want (-1, false)", idx, indexed)
	}

	entries := []testEntry{
		{name: "alpha", path: "/p/alpha", isDir: true},
		{name: "beta", isDir: true}, // empty path synthesized on filter
		{name: "zeta", path: "/p/zeta", isDir: true},
		{name: ".env", path: "/p/.env", hidden: true},
		{name: "readme.md", path: "/p/readme.md"},
		{name: "main.go", path: "/p/main.go"},
		{name: "locked", path: "/p/locked", isDir: true, disabled: true},
	}
	readAt := func(i int) EntryDescriptor { return describeTestEntry(entries[i]) }

	var cache FilterCache
	cache.SetEntries(len(entries), StylePOSIX, readAt)
	if len(cache.Index().meta) != len(entries) || cache.EntryStyle() != StylePOSIX || len(cache.Index().names) != len(entries) {
		t.Fatalf("index metadata mismatch: len=%d style=%v", len(cache.Index().meta), cache.EntryStyle())
	}

	// Cached create-name validation.
	if cache.ValidateCreateName("alpha", StylePOSIX) != NameDuplicate ||
		cache.ValidateCreateName("alpha", StylePOSIX) != NameDuplicate ||
		cache.ValidateCreateName("gamma", StylePOSIX) != NameOK {
		t.Fatal("ValidateCreateName returned unexpected problem")
	}

	// Sibling lookup: POSIX exact vs Windows case-insensitive + empty guard.
	if idx := cache.FindSiblingIndex("", StylePOSIX); idx >= 0 {
		t.Fatal("FindSiblingIndex(\"\") matched")
	}
	if idx := cache.FindSiblingIndex("ALPHA", StylePOSIX); idx >= 0 {
		t.Fatal("POSIX FindSiblingIndex folded case")
	}
	if idx := cache.FindSiblingIndex("  ALPHA ", StyleWindows); idx != -1 {
		t.Errorf("lost leading spaces: %d", idx)
	}
	if idx := cache.FindSiblingIndex("ALPHA ", StyleWindows); idx < 0 || entries[idx].name != "alpha" {
		t.Fatalf("Windows FindSiblingIndex = %d", idx)
	}

	favs := []string{"/p/zeta", "/p/beta"}
	opts := FilterOptions{
		FileMode:          true,
		AllowedExtensions: []string{".md"},
	}
	rows, hidden := cache.Filter("/p", opts, StylePOSIX, len(favs), func(i int) string { return favs[i] }, readAt)
	if hidden != 1 || len(rows) != 5 {
		t.Fatalf("rows=%d hidden=%d, want 5, 1", len(rows), hidden)
	}
	// Favorite directories "beta" (synthesized empty-path) and "zeta" (explicit)
	// both precede non-favorite "alpha" on empty query in alphabetical order.
	if entries[rows[0].Index].name != "beta" || rows[0].ResolvedPath != "/p/beta" || !rows[0].Favorite {
		t.Fatalf("first row = %+v, want favorite beta", rows[0])
	}
	if entries[rows[1].Index].name != "zeta" || entries[rows[1].Index].path != "/p/zeta" || !rows[1].Favorite {
		t.Fatalf("second row = %+v, want favorite zeta", rows[1])
	}
	// Empty-path entry "beta" is indexed by its synthesized path.
	betaIdx, ok := cache.FindIndexedRow("/p/beta", StylePOSIX, len(rows))
	if !ok || betaIdx != 0 || rows[betaIdx].ResolvedPath != "/p/beta" || !rows[betaIdx].Favorite {
		t.Fatalf("synthesized beta row idx=%d ok=%v rows=%+v", betaIdx, ok, rows)
	}

	// Changing loadedDir must invalidate cached synthesized paths and path index.
	rowsOther, _ := cache.Filter("/other", opts, StylePOSIX, len(favs), func(i int) string { return favs[i] }, readAt)
	otherBetaIdx, ok := cache.FindIndexedRow("/other/beta", StylePOSIX, len(rowsOther))
	if !ok || otherBetaIdx < 0 || rowsOther[otherBetaIdx].ResolvedPath != "/other/beta" {
		t.Fatalf("loadedDir switch did not update synthesized path: idx=%d ok=%v rows=%+v", otherBetaIdx, ok, rowsOther)
	}
	if staleIdx, _ := cache.FindIndexedRow("/p/beta", StylePOSIX, len(rowsOther)); staleIdx != -1 {
		t.Fatalf("stale loadedDir path remained indexed at %d", staleIdx)
	}
	// Restore /p cache before steady-state allocation check below.
	rows, hidden = cache.Filter("/p", opts, StylePOSIX, len(favs), func(i int) string { return favs[i] }, readAt)

	// SetEntries with nil read must keep index invariant safe for subsequent Filter.
	var nilReadCache FilterCache
	nilReadCache.SetEntries(len(entries), StylePOSIX, nil)
	if gotRows, _ := nilReadCache.Filter("/p", opts, StylePOSIX, 0, nil, readAt); len(gotRows) != 0 {
		t.Fatalf("nil-read index returned %d rows, want 0", len(gotRows))
	}
	if idx, _ := cache.FindIndexedRow("", StylePOSIX, len(rows)); idx != -1 {
		t.Fatalf("FindIndexedRow(\"\") = %d, want -1", idx)
	}
	if idx, _ := cache.FindIndexedRow("/p/missing", StylePOSIX, len(rows)); idx != -1 {
		t.Fatalf("FindIndexedRow(missing) = %d, want -1", idx)
	}

	// Steady-state cache hit must allocate 0 bytes.
	allocs := testing.AllocsPerRun(50, func() {
		r2, h2 := cache.Filter("/p", opts, StylePOSIX, len(favs), func(i int) string { return favs[i] }, readAt)
		if len(r2) != len(rows) || h2 != hidden {
			t.Fatal("cached filter output drifted")
		}
	})
	if allocs != 0 {
		t.Fatalf("steady-state FilterCache.Filter allocs = %v, want 0", allocs)
	}

	// In-place extension edit invalidates cache.
	opts.AllowedExtensions[0] = ".go"
	rows2, _ := cache.Filter("/p", opts, StylePOSIX, len(favs), func(i int) string { return favs[i] }, readAt)
	names := make([]string, len(rows2))
	for i, r := range rows2 {
		names[i] = entries[r.Index].name
	}
	if !slices.Contains(names, "main.go") || slices.Contains(names, "readme.md") {
		t.Fatalf("extension mutation did not refresh cache: %v", names)
	}

	// Unindexed cache reports indexed=false.
	var unindexed FilterCache
	if _, indexed := unindexed.FindIndexedRow("/p/main.go", StylePOSIX, len(rows2)); indexed {
		t.Fatal("unindexed FindIndexedRow unexpectedly reported indexed")
	}

	// Index sharing into a second cache (dialog draft reuse).
	var draft FilterCache
	draft.UseIndex(cache.Index())
	if len(draft.Index().meta) != len(entries) {
		t.Fatal("draft failed to adopt shared index")
	}
	draft.Reset()
	if len(draft.Index().meta) != 0 {
		t.Fatal("Reset left index entries")
	}
}

func TestFilterCacheImmutabilityAndSpanIsolation(t *testing.T) {
	entries := []testEntry{
		{name: "alpha-beta", path: "/p/alpha-beta", isDir: true},
		{name: "alpha-gamma", isDir: true},
		{name: "app-build", path: "/p/app-build"},
	}
	readAt := func(i int) EntryDescriptor { return describeTestEntry(entries[i]) }
	var cache FilterCache
	cache.SetEntries(len(entries), StylePOSIX, readAt)

	q1, _ := cache.Filter("/p", FilterOptions{FileMode: true, Query: "ab"}, StylePOSIX, 0, nil, readAt)
	if len(q1) != 2 {
		t.Fatalf("q1 rows = %d, want 2", len(q1))
	}
	saved := make([]CachedRow, len(q1))
	for i, r := range q1 {
		saved[i] = r
		saved[i].Spans = slices.Clone(r.Spans)
	}
	// Shared span storage must cap each row so append cannot corrupt neighbors.
	_ = append(q1[0].Spans, MatchSpan{Start: 99, End: 100})
	if !slices.Equal(q1[1].Spans, saved[1].Spans) {
		t.Fatalf("row[1].Spans mutated to %v, want %v", q1[1].Spans, saved[1].Spans)
	}

	// Subsequent empty query, zero-match query, and Reset must not alter q1 or retain stale index.
	cache.Filter("/p", FilterOptions{FileMode: true}, StylePOSIX, 0, nil, readAt)
	if rows, _ := cache.Filter("/p", FilterOptions{FileMode: true, Query: "nomatch"}, StylePOSIX, 0, nil, readAt); len(rows) != 0 {
		t.Fatalf("nomatch rows = %d, want 0", len(rows))
	}
	if idx, indexed := cache.FindIndexedRow("/p/alpha-beta", StylePOSIX, 1); idx != -1 || indexed {
		t.Fatalf("stale index after zero-match: (%d, %t)", idx, indexed)
	}
	cache.Reset()
	for i, want := range saved {
		if q1[i].Index != want.Index || q1[i].ResolvedPath != want.ResolvedPath || !slices.Equal(q1[i].Spans, want.Spans) {
			t.Fatalf("published row[%d] drifted: got %+v, want %+v", i, q1[i], want)
		}
	}
}

func TestFilterCacheRankingDuplicatesStyleAndSharedIndex(t *testing.T) {
	// Duplicate canonical paths (explicit + folded), missing path, style switch,
	// Unicode folding, and distinct İ.txt vs i.txt.
	entries := []testEntry{
		{name: "Demo", path: `C:/work/Demo`, isDir: true},
		{name: "demo", path: `C:\WORK\demo`, isDir: true, disabled: true},
		{name: "sigma", isDir: true},
		{name: "Σ", path: `C:\work\Σ`, isDir: true},
		{name: "İ.txt", path: `C:\work\İ.txt`},
		{name: "i.txt", path: `C:\work\i.txt`},
		{name: ".env", path: `C:\work\.env`},
	}
	readAt := func(i int) EntryDescriptor { return describeTestEntry(entries[i]) }
	favs := []string{`c:/work/σ`, `C:\WORK\sigma`}
	favAt := func(i int) string { return favs[i] }

	// Build under POSIX then filter under Windows to verify cross-style canonicalization.
	var cache FilterCache
	cache.SetEntries(len(entries), StylePOSIX, readAt)

	for _, tc := range []struct {
		query      string
		wantHidden int
		wantFirst  string
	}{
		{"", 1, "sigma"},    // favorites precede non-favorites on empty query
		{"   ", 1, "sigma"}, // whitespace-only behaves as empty query
		{"d", 1, "Demo"},    // score + original-case tie-break on query
		{".e", 0, ".env"},   // leading-dot query reveals dotfiles
	} {
		rows, hidden := cache.Filter(`C:/work/`, FilterOptions{FileMode: true, Query: tc.query}, StyleWindows, len(favs), favAt, readAt)
		if hidden != tc.wantHidden || len(rows) == 0 || entries[rows[0].Index].name != tc.wantFirst {
			t.Fatalf("query=%q: hidden=%d rows=%+v, want hidden=%d first=%q", tc.query, hidden, rows, tc.wantHidden, tc.wantFirst)
		}
		if tc.query == "" {
			// Duplicate Windows paths resolve to first surviving row ("Demo", selectable).
			if idx, ok := cache.FindIndexedRow(`c:\WORK\DEMO`, StyleWindows, len(rows)); !ok || idx < 0 || entries[rows[idx].Index].name != "Demo" || !rows[idx].Selectable {
				t.Fatalf("duplicate Windows path index = (%d, %t)", idx, ok)
			}
			// Synthesized missing path + Unicode favorite + distinct İ/i.
			if idx, ok := cache.FindIndexedRow(`C:/work/ς`, StyleWindows, len(rows)); !ok || idx < 0 || !rows[idx].Favorite {
				t.Fatalf("Unicode alias favorite mismatch: (%d, %t)", idx, ok)
			}
			if idx, ok := cache.FindIndexedRow(`C:\work\SIGMA`, StyleWindows, len(rows)); !ok || idx < 0 || rows[idx].ResolvedPath != `C:\work\sigma` || !rows[idx].Favorite {
				t.Fatalf("synthesized Windows row mismatch: (%d, %t)", idx, ok)
			}
			iDot, ok1 := cache.FindIndexedRow(`C:\work\İ.txt`, StyleWindows, len(rows))
			iAsc, ok2 := cache.FindIndexedRow(`C:\work\i.txt`, StyleWindows, len(rows))
			if !ok1 || !ok2 || iDot < 0 || iAsc < 0 || iDot == iAsc {
				t.Fatalf("İ.txt/i.txt index collision: (%d,%t) vs (%d,%t)", iDot, ok1, iAsc, ok2)
			}
		}
	}

	// Directory mode ignores AllowedExtensions and marks context files non-selectable.
	ctxRows, _ := cache.Filter(`C:\work`, FilterOptions{ShowFilesInDirectoryMode: true, AllowedExtensions: []string{".none"}}, StyleWindows, 0, nil, readAt)
	if last := ctxRows[len(ctxRows)-1]; !last.ContextRow || last.Selectable {
		t.Fatalf("context file row = %+v, want ContextRow=true Selectable=false", last)
	}

	// Shared EntryIndex stays isolated across draft Filter and Reset.
	var draft FilterCache
	draft.UseIndex(cache.Index())
	parentRows, _ := cache.Filter(`C:\work`, FilterOptions{FileMode: true, Query: "i"}, StyleWindows, 0, nil, readAt)
	draftRows, _ := draft.Filter(`D:\other`, FilterOptions{FileMode: true, Query: "sigma"}, StyleWindows, 0, nil, readAt)
	if len(draftRows) != 1 || draftRows[0].ResolvedPath != `D:\other\sigma` {
		t.Fatalf("draft rows = %+v, want D:\\other\\sigma", draftRows)
	}
	draft.Reset()
	if idx, ok := cache.FindIndexedRow(`C:\work\i.txt`, StyleWindows, len(parentRows)); !ok || idx < 0 {
		t.Fatalf("draft.Reset disturbed parent index: (%d, %t)", idx, ok)
	}

	// Missing Path with empty loadedDir leaves path index unpopulated.
	solo := []testEntry{{name: "solo", isDir: true}}
	readSolo := func(i int) EntryDescriptor { return describeTestEntry(solo[i]) }
	var noPath FilterCache
	noPath.SetEntries(1, StylePOSIX, readSolo)
	if rows, _ := noPath.Filter("", FilterOptions{}, StylePOSIX, 0, nil, readSolo); len(rows) != 1 || rows[0].ResolvedPath != "" {
		t.Fatalf("empty loadedDir rows = %+v", rows)
	}
	if idx, ok := noPath.FindIndexedRow("/solo", StylePOSIX, 1); idx != -1 || ok {
		t.Fatalf("expected unindexed fallback, got (%d, %t)", idx, ok)
	}
}

func BenchmarkFilterCache10k(b *testing.B) {
	const (
		dirA, dirB = "~/big", "~/big-alt"
		fav1, fav2 = "dir-0001", "dir-9001"
	)
	newFixture := func(explicitPath bool) (FilterCache, func(int) EntryDescriptor) {
		entries := make([]testEntry, 10000)
		for i := range entries {
			var name string
			isDir, hidden := true, false
			switch {
			case i%100 == 0:
				name, hidden = fmt.Sprintf(".hidden-%04d", i), true
			case i%10 == 8:
				name, isDir = fmt.Sprintf("code-%04d.go", i), false
			case i%10 == 7:
				name, isDir = fmt.Sprintf("note-%04d.md", i), false
			default:
				name = fmt.Sprintf("dir-%04d", i)
			}
			var p string
			if explicitPath {
				p = dirA + "/" + name
			}
			entries[i] = testEntry{name: name, path: p, isDir: isDir, hidden: hidden, disabled: i == 3}
		}
		readAt := func(i int) EntryDescriptor { return describeTestEntry(entries[i]) }
		var cache FilterCache
		cache.SetEntries(len(entries), StylePOSIX, readAt)
		return cache, readAt
	}
	check := func(b *testing.B, cache *FilterCache, dir string, explicit bool, query string, rows []CachedRow, hidden int) {
		b.Helper()
		if hidden != 100 || (query == "" && len(rows) != 9900) || (query != "" && (len(rows) == 0 || len(rows) >= 9900)) {
			b.Fatalf("query=%q rows=%d hidden=%d", query, len(rows), hidden)
		}
		target := dir + "/" + fav2
		if explicit {
			target = dirA + "/" + fav2
		}
		if idx, ok := cache.FindIndexedRow(target, StylePOSIX, len(rows)); !ok || idx < 0 || !rows[idx].Favorite || (rows[idx].ResolvedPath == "") != explicit {
			b.Fatalf("FindIndexedRow(%q) = (%d, %t)", target, idx, ok)
		}
	}

	favsA := []string{dirA + "/" + fav1, dirA + "/" + fav2}
	favsB := []string{dirB + "/" + fav1, dirB + "/" + fav2}
	favAtA := func(i int) string { return favsA[i] }
	favAtB := func(i int) string { return favsB[i] }

	for _, tc := range []struct {
		name     string
		explicit bool
	}{{"ExplicitPath", true}, {"SynthesizedPath", false}} {
		b.Run(tc.name+"/AlternatingQuery", func(b *testing.B) {
			cache, readAt := newFixture(tc.explicit)
			opts := FilterOptions{FileMode: true}
			var rows []CachedRow
			var hidden int
			for _, q := range []string{"9", ""} {
				opts.Query = q
				rows, hidden = cache.Filter(dirA, opts, StylePOSIX, len(favsA), favAtA, readAt)
				check(b, &cache, dirA, tc.explicit, q, rows, hidden)
			}
			ver, filtered := cache.FilterVersion(), false
			b.ReportAllocs()
			for b.Loop() {
				if filtered {
					opts.Query = ""
				} else {
					opts.Query = "9"
				}
				rows, hidden = cache.Filter(dirA, opts, StylePOSIX, len(favsA), favAtA, readAt)
				filtered = !filtered
			}
			if cache.FilterVersion() == ver {
				b.Fatal("alternating query did not invalidate cache")
			}
			check(b, &cache, dirA, tc.explicit, opts.Query, rows, hidden)
		})
		b.Run(tc.name+"/WarmHit", func(b *testing.B) {
			cache, readAt := newFixture(tc.explicit)
			opts := FilterOptions{FileMode: true, Query: "9"}
			rows, hidden := cache.Filter(dirA, opts, StylePOSIX, len(favsA), favAtA, readAt)
			check(b, &cache, dirA, tc.explicit, opts.Query, rows, hidden)
			ver := cache.FilterVersion()
			b.ReportAllocs()
			for b.Loop() {
				rows, hidden = cache.Filter(dirA, opts, StylePOSIX, len(favsA), favAtA, readAt)
			}
			if cache.FilterVersion() != ver {
				b.Fatalf("warm hit bumped version %d -> %d", ver, cache.FilterVersion())
			}
			check(b, &cache, dirA, tc.explicit, opts.Query, rows, hidden)
		})
	}
	b.Run("SynthesizedPath/DirInvalidate", func(b *testing.B) {
		cache, readAt := newFixture(false)
		opts := FilterOptions{FileMode: true, Query: "9"}
		rows, hidden := cache.Filter(dirA, opts, StylePOSIX, len(favsA), favAtA, readAt)
		check(b, &cache, dirA, false, opts.Query, rows, hidden)
		rows, hidden = cache.Filter(dirB, opts, StylePOSIX, len(favsB), favAtB, readAt)
		check(b, &cache, dirB, false, opts.Query, rows, hidden)
		ver, useB, curDir := cache.FilterVersion(), false, dirA
		b.ReportAllocs()
		for b.Loop() {
			if useB {
				curDir = dirB
				rows, hidden = cache.Filter(dirB, opts, StylePOSIX, len(favsB), favAtB, readAt)
			} else {
				curDir = dirA
				rows, hidden = cache.Filter(dirA, opts, StylePOSIX, len(favsA), favAtA, readAt)
			}
			useB = !useB
		}
		if cache.FilterVersion() == ver {
			b.Fatal("loadedDir switch did not invalidate cache")
		}
		check(b, &cache, curDir, false, opts.Query, rows, hidden)
	})
}

func TestAutoIndexStyle(t *testing.T) {
	const path = "C:/AA"
	if CanonicalPathKey(path, StyleAuto) != CanonicalPathKey("c:/aa", StyleAuto) {
		t.Error("inconsistent drive keys")
	}
	var c FilterCache
	read := func(i int) EntryDescriptor {
		return []EntryDescriptor{{Name: "BB", Path: "BB", IsDir: true}, {Name: "AA", Path: path, IsDir: true}}[i]
	}
	c.SetEntries(2, StyleAuto, read)
	rows, _ := c.Filter("C:/", FilterOptions{}, StyleAuto, 1, func(int) string { return "c:/aa" }, read)
	for _, target := range []string{"c:/aa", "bb"} {
		if i, ok := c.FindIndexedRow(target, StyleAuto, len(rows)); !ok || i < 0 || target == "c:/aa" && !rows[i].Favorite {
			t.Errorf("%q: row %d, indexed %t, rows %+v", target, i, ok, rows)
		}
	}
	if _, ok := c.FindIndexedRow(path, StylePOSIX, len(rows)); ok {
		t.Error("incompatible lookup did not fall back")
	}
}

func TestExtensionWhitespace(t *testing.T) {
	var c FilterCache
	names := []string{"x.go ", " .go", ".go", "x.Go"}
	read := func(i int) EntryDescriptor { return EntryDescriptor{Name: names[i]} }
	c.SetEntries(len(names), StylePOSIX, read)
	rows, _ := c.Filter("/work", FilterOptions{FileMode: true, ShowHidden: true, AllowedExtensions: []string{" go "}}, StylePOSIX, 0, nil, read)
	if len(rows) != 2 || rows[0].Index != 1 || rows[1].Index != 3 {
		t.Errorf("filtered %+v", rows)
	}
	for _, ext := range []string{"", "  "} {
		if !prepareExtensions([]string{"go", ext}).match("a.exe") {
			t.Errorf("blank extension %q did not allow all files", ext)
		}
	}
}

func TestWindowsSearchAndSiblingCase(t *testing.T) {
	var c FilterCache
	read := func(int) EntryDescriptor { return EntryDescriptor{Name: "Σ", IsDir: true} }
	c.SetEntries(1, StyleWindows, read)
	rows, _ := c.Filter("C:/", FilterOptions{Query: "ς"}, StyleWindows, 0, nil, read)
	if len(rows) != 0 || c.FindSiblingIndex("ς", StyleWindows) != 0 {
		t.Error("expected lowercase search and case-folded sibling lookup")
	}
}

func TestAutoLookupWithWindowsTarget(t *testing.T) {
	var c FilterCache
	read := func(int) EntryDescriptor { return EntryDescriptor{Name: "AA", Path: "C:/AA", IsDir: true} }
	c.SetEntries(1, StylePOSIX, read)
	rows, _ := c.Filter("/", FilterOptions{}, StylePOSIX, 0, nil, read)
	if idx, ok := c.FindIndexedRow("c:/aa", StyleAuto, len(rows)); ok || idx != -1 {
		t.Errorf("incompatible index returned %d, %t", idx, ok)
	}
}

func TestFavoriteChangeReusesRankedRows(t *testing.T) {
	var c FilterCache
	reads := 0
	read := func(i int) EntryDescriptor {
		reads++
		name := fmt.Sprintf("dir-%04d", i)
		return EntryDescriptor{Name: name, Path: "/work/" + name, IsDir: true}
	}
	c.SetEntries(10000, StylePOSIX, read)
	rows, _ := c.Filter("/work", FilterOptions{}, StylePOSIX, 0, nil, read)
	version := c.FilterVersion()
	reads = 0
	next, _ := c.Filter("/work", FilterOptions{}, StylePOSIX, 1, func(int) string { return "/work/dir-9999" }, read)
	if reads != 0 || c.FilterVersion() != version || &rows[0] != &next[0] {
		t.Fatalf("favorite update refiltered listing: reads=%d", reads)
	}
}

func TestFavoriteOrderAcrossReplacement(t *testing.T) {
	for _, tc := range []struct {
		name, dir         string
		indexStyle, style Style
		entries           []EntryDescriptor
	}{
		{"style", "C:/work", StylePOSIX, StyleWindows, []EntryDescriptor{{Name: "Omega", Path: "C:/work/Omega", IsDir: true}}},
		{"reverse style", "/work", StyleWindows, StylePOSIX, []EntryDescriptor{{Name: "Omega", Path: "/work/Omega", IsDir: true}}},
		{"empty", "", StylePOSIX, StylePOSIX, []EntryDescriptor{{Name: "omega", IsDir: true}}},
		{"aliases", "C:/work", StyleWindows, StyleWindows, []EntryDescriptor{{Name: "Demo", IsDir: true, Favorite: true}, {Name: "demo", IsDir: true}}},
		{"duplicates", "/work", StylePOSIX, StylePOSIX, []EntryDescriptor{{Name: "demo", IsDir: true, Favorite: true}, {Name: "demo", IsDir: true}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entries := append(tc.entries, EntryDescriptor{Name: "alpha", IsDir: true})
			var c FilterCache
			read := func(i int) EntryDescriptor { return entries[i] }
			load := func() []CachedRow {
				c.SetEntries(len(entries), tc.indexStyle, read)
				rows, _ := c.Filter(tc.dir, FilterOptions{}, tc.style, 0, nil, read)
				return rows
			}
			old := load()
			entries[0].Favorite = !entries[0].Favorite
			if len(tc.entries) > 1 {
				entries[1].Favorite = true
			}
			entries = append([]EntryDescriptor{{Name: "zeta", IsDir: true}}, entries...)
			next := load()
			for i, row := range old {
				if next[i].Index != row.Index+1 || next[i].Favorite != row.Favorite {
					t.Fatalf("ranks changed: %v -> %v", old, next)
				}
			}
		})
	}
}

func TestFavoriteOrderSkipsUnmatchedPaths(t *testing.T) {
	var c FilterCache
	read := func(i int) EntryDescriptor { return EntryDescriptor{Name: "docs", IsDir: true} }
	c.SetEntries(1000, StylePOSIX, read)
	for _, count := range []int{0, 1} {
		allocs := testing.AllocsPerRun(5, func() {
			c.ResetFavoriteOrder()
			c.Filter("/work", FilterOptions{Query: "zzz"}, StylePOSIX, count, func(int) string { return "/work/docs" }, read)
		})
		if allocs > 50 {
			t.Errorf("favorites=%d: %.0f allocations for no matches", count, allocs)
		}
	}
}

func TestRelativeFavoriteOrder(t *testing.T) {
	var c FilterCache
	read := func(i int) EntryDescriptor { return EntryDescriptor{Name: "docs", IsDir: true} }
	c.SetEntries(1, StylePOSIX, read)
	rows, _ := c.Filter(".", FilterOptions{}, StylePOSIX, 1, func(int) string { return "docs" }, read)
	if !rows[0].Favorite {
		t.Fatal("relative favorite missing")
	}
}
