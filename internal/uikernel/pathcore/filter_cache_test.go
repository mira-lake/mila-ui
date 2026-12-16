package pathcore

import (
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
	if nilFav.Version() != 0 || nilFav.Contains("/a", false) || !nilFav.Contains("", true) {
		t.Fatal("nil FavoriteSet contract mismatch")
	}

	var favs FavoriteSet
	paths := []string{"/work/alpha", "/work/beta"}
	favs.Sync(len(paths), func(i int) string { return paths[i] }, StylePOSIX)
	v1 := favs.Version()
	if !favs.Contains("/work/alpha", false) || favs.Contains("/work/ALPHA", false) || favs.Contains("", false) {
		t.Fatal("unexpected POSIX favorite lookup")
	}

	// Steady-state sync must not bump version or allocate.
	allocs := testing.AllocsPerRun(50, func() {
		favs.Sync(len(paths), func(i int) string { return paths[i] }, StylePOSIX)
	})
	if favs.Version() != v1 {
		t.Fatal("unchanged FavoriteSet bumped version")
	}
	if allocs != 0 {
		t.Fatalf("steady-state FavoriteSet.Sync allocs = %v, want 0", allocs)
	}

	// Switching style updates version and keys.
	favs.Sync(len(paths), func(i int) string { return paths[i] }, StyleWindows)
	if favs.Version() == v1 || !favs.Contains(`\work\alpha`, false) {
		t.Fatal("Windows style switch did not rebuild favorite set")
	}

	favs.Sync(0, nil, StyleWindows)
	if favs.Contains(`\work\alpha`, false) {
		t.Fatal("clearing FavoriteSet retained stale path")
	}
	favs.Reset()
}

func TestFilterCacheIndexSiblingValidationAndZeroAllocHit(t *testing.T) {
	var nilCache *FilterCache
	nilCache.SetEntries(0, StylePOSIX, nil)
	nilCache.UseIndex(EntryIndex{})
	nilCache.Reset()
	nilCache.InvalidateCreateValidation()
	if nilCache.entryCount() != 0 || nilCache.entryNames() != nil || nilCache.EntryStyle() != StyleAuto ||
		nilCache.ValidateCreateName("ok", StylePOSIX) != NameOK {
		t.Fatal("nil FilterCache accessors failed")
	}
	if idx := nilCache.FindSiblingIndex("ok", StylePOSIX); idx >= 0 {
		t.Fatal("nil FindSiblingIndex matched")
	}
	if rows, hidden := nilCache.Filter("/p", FilterOptions{}, StylePOSIX, 0, nil, nil); rows != nil || hidden != 0 {
		t.Fatal("nil Filter returned results")
	}
	if nilCache.findRowByPath(nil, "/p/a", StylePOSIX, nil) != -1 {
		t.Fatal("nil findRowByPath matched")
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
	pathAt := func(i int) string { return entries[i].path }

	var cache FilterCache
	cache.SetEntries(len(entries), StylePOSIX, readAt)
	if cache.Index().len() != len(entries) || cache.EntryStyle() != StylePOSIX || len(cache.entryNames()) != len(entries) {
		t.Fatalf("index metadata mismatch: len=%d style=%v", cache.Index().len(), cache.EntryStyle())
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
	if idx := cache.FindSiblingIndex("  ALPHA ", StyleWindows); idx < 0 || entries[idx].name != "alpha" {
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
	betaIdx := cache.findRowByPath(rows, "/p/beta", StylePOSIX, pathAt)
	if betaIdx != 0 || rows[betaIdx].ResolvedPath != "/p/beta" || !rows[betaIdx].Favorite {
		t.Fatalf("synthesized beta row idx=%d rows=%+v", betaIdx, rows)
	}

	// Changing loadedDir must invalidate cached synthesized paths and path index.
	rowsOther, _ := cache.Filter("/other", opts, StylePOSIX, len(favs), func(i int) string { return favs[i] }, readAt)
	otherBetaIdx := cache.findRowByPath(rowsOther, "/other/beta", StylePOSIX, pathAt)
	if otherBetaIdx < 0 || rowsOther[otherBetaIdx].ResolvedPath != "/other/beta" {
		t.Fatalf("loadedDir switch did not update synthesized path: idx=%d rows=%+v", otherBetaIdx, rowsOther)
	}
	if staleIdx := cache.findRowByPath(rowsOther, "/p/beta", StylePOSIX, pathAt); staleIdx != -1 {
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
	if idx := cache.findRowByPath(rows, "", StylePOSIX, pathAt); idx != -1 {
		t.Fatalf("findRowByPath(\"\") = %d, want -1", idx)
	}
	if idx := cache.findRowByPath(rows, "/p/missing", StylePOSIX, pathAt); idx != -1 {
		t.Fatalf("findRowByPath(missing) = %d, want -1", idx)
	}
	if first := firstSelectableIndex(rows); first != 0 {
		t.Fatalf("firstSelectableIndex = %d, want 0", first)
	}
	if first := firstSelectableIndex([]CachedRow{{Selectable: false}}); first != -1 {
		t.Fatalf("firstSelectableIndex(none) = %d, want -1", first)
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

	// Fallback linear lookup when cachedIndexByPath is empty.
	var unindexed FilterCache
	if idx := unindexed.findRowByPath(rows2, "/p/main.go", StylePOSIX, pathAt); idx < 0 {
		t.Fatal("unindexed linear findRowByPath failed")
	}

	// Index sharing into a second cache (dialog draft reuse).
	var draft FilterCache
	draft.UseIndex(cache.Index())
	if draft.Index().len() != len(entries) {
		t.Fatal("draft failed to adopt shared index")
	}
	draft.Reset()
	if draft.Index().len() != 0 {
		t.Fatal("Reset left index entries")
	}
}
