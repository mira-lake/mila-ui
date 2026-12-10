package pathcore_test

import (
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

type testEntry struct {
	name     string
	path     string
	isDir    bool
	hidden   bool
	favorite bool
	disabled bool
}

func describeTestEntry(e testEntry) pathcore.EntryDescriptor {
	return pathcore.EntryDescriptor{
		Name:     e.name,
		Path:     e.path,
		IsDir:    e.isDir,
		Hidden:   e.hidden,
		Favorite: e.favorite,
		Disabled: e.disabled,
	}
}

func testEntryPath(e testEntry) string { return e.path }

func setTestEntryPath(e *testEntry, p string) { e.path = p }

func TestCanonicalPathKeyUnicodeAndWindowsFolding(t *testing.T) {
	if got := pathcore.CanonicalPathKey("/Work/Demo/", pathcore.StylePOSIX); got != "/Work/Demo" {
		t.Fatalf("POSIX key = %q, want /Work/Demo", got)
	}
	if pathcore.CanonicalPathKey("/Work/Demo", pathcore.StylePOSIX) == pathcore.CanonicalPathKey("/Work/demo", pathcore.StylePOSIX) {
		t.Fatal("POSIX key folded ASCII case")
	}

	// Equivalent Unicode case-fold classes collapse to the same Windows key.
	for _, group := range [][]string{{"Σ", "ς", "σ"}, {"K", "k", "K"}, {"S", "s", "ſ"}} {
		first := pathcore.CanonicalPathKey(`C:\work\`+group[0], pathcore.StyleWindows)
		for _, alias := range group[1:] {
			if got := pathcore.CanonicalPathKey(`c:/WORK/`+alias, pathcore.StyleWindows); got != first {
				t.Fatalf("Windows key for %q = %q, want %q", alias, got, first)
			}
		}
	}
	// Turkish dotted capital I (İ) and ASCII i remain distinct.
	if pathcore.CanonicalPathKey(`C:\work\İ.txt`, pathcore.StyleWindows) == pathcore.CanonicalPathKey(`C:\work\i.txt`, pathcore.StyleWindows) {
		t.Fatal("distinct Windows names İ.txt and i.txt collided")
	}
}

func TestFavoriteSetSyncAndZeroAllocSteadyState(t *testing.T) {
	var nilFav *pathcore.FavoriteSet
	nilFav.Sync(1, func(int) string { return "/a" }, pathcore.StylePOSIX)
	nilFav.Reset()
	if nilFav.Version() != 0 || nilFav.Contains("/a", false) || !nilFav.Contains("", true) {
		t.Fatal("nil FavoriteSet contract mismatch")
	}

	var favs pathcore.FavoriteSet
	paths := []string{"/work/alpha", "/work/beta"}
	favs.Sync(len(paths), func(i int) string { return paths[i] }, pathcore.StylePOSIX)
	v1 := favs.Version()
	if !favs.Contains("/work/alpha", false) || favs.Contains("/work/ALPHA", false) || favs.Contains("", false) {
		t.Fatal("unexpected POSIX favorite lookup")
	}

	// Steady-state sync must not bump version or allocate.
	allocs := testing.AllocsPerRun(50, func() {
		favs.Sync(len(paths), func(i int) string { return paths[i] }, pathcore.StylePOSIX)
	})
	if favs.Version() != v1 {
		t.Fatal("unchanged FavoriteSet bumped version")
	}
	if allocs != 0 {
		t.Fatalf("steady-state FavoriteSet.Sync allocs = %v, want 0", allocs)
	}

	// Switching style updates version and keys.
	favs.Sync(len(paths), func(i int) string { return paths[i] }, pathcore.StyleWindows)
	if favs.Version() == v1 || !favs.Contains(`\work\alpha`, false) {
		t.Fatal("Windows style switch did not rebuild favorite set")
	}

	favs.Sync(0, nil, pathcore.StyleWindows)
	if favs.Contains(`\work\alpha`, false) {
		t.Fatal("clearing FavoriteSet retained stale path")
	}
	favs.Reset()
}

func TestFilterCacheSnapshotSiblingValidationAndZeroAllocHit(t *testing.T) {
	var nilCache *pathcore.FilterCache[testEntry]
	nilCache.SetEntries(nil, pathcore.StylePOSIX, describeTestEntry)
	nilCache.UseSnapshot(pathcore.EntrySnapshot[testEntry]{})
	nilCache.Reset()
	nilCache.InvalidateCreateValidation()
	if nilCache.Entries() != nil || nilCache.EntryNames() != nil || nilCache.EntryStyle() != pathcore.StyleAuto ||
		nilCache.ValidateCreateName("ok", pathcore.StylePOSIX) != pathcore.NameOK {
		t.Fatal("nil FilterCache accessors failed")
	}
	if _, ok := nilCache.FindSibling("ok", pathcore.StylePOSIX); ok {
		t.Fatal("nil FindSibling matched")
	}
	if rows, hidden := nilCache.Filter("/p", pathcore.FilterOptions{}, pathcore.StylePOSIX, 0, nil, describeTestEntry, setTestEntryPath); rows != nil || hidden != 0 {
		t.Fatal("nil Filter returned results")
	}
	if nilCache.FindRowByPath(nil, "/p/a", pathcore.StylePOSIX, testEntryPath) != -1 {
		t.Fatal("nil FindRowByPath matched")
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
	var cache pathcore.FilterCache[testEntry]
	cache.SetEntries(entries, pathcore.StylePOSIX, describeTestEntry)
	if cache.Snapshot().Len() != len(entries) || cache.EntryStyle() != pathcore.StylePOSIX || len(cache.EntryNames()) != len(entries) {
		t.Fatalf("snapshot metadata mismatch: len=%d style=%v", cache.Snapshot().Len(), cache.EntryStyle())
	}

	// Cached create-name validation.
	if cache.ValidateCreateName("alpha", pathcore.StylePOSIX) != pathcore.NameDuplicate ||
		cache.ValidateCreateName("alpha", pathcore.StylePOSIX) != pathcore.NameDuplicate ||
		cache.ValidateCreateName("gamma", pathcore.StylePOSIX) != pathcore.NameOK {
		t.Fatal("ValidateCreateName returned unexpected problem")
	}

	// Sibling lookup: POSIX exact vs Windows case-insensitive + empty guard.
	if _, ok := cache.FindSibling("", pathcore.StylePOSIX); ok {
		t.Fatal("FindSibling(\"\") matched")
	}
	if _, ok := cache.FindSibling("ALPHA", pathcore.StylePOSIX); ok {
		t.Fatal("POSIX FindSibling folded case")
	}
	if got, ok := cache.FindSibling("  ALPHA ", pathcore.StyleWindows); !ok || got.name != "alpha" {
		t.Fatalf("Windows FindSibling = %+v, %v", got, ok)
	}

	favs := []string{"/p/zeta", "/p/beta"}
	opts := pathcore.FilterOptions{
		FileMode:          true,
		AllowedExtensions: []string{".md"},
	}
	rows, hidden := cache.Filter("/p", opts, pathcore.StylePOSIX, len(favs), func(i int) string { return favs[i] }, describeTestEntry, setTestEntryPath)
	if hidden != 1 || len(rows) != 5 {
		t.Fatalf("rows=%d hidden=%d, want 5, 1", len(rows), hidden)
	}
	// Favorite directories "beta" (synthesized empty-path) and "zeta" (explicit)
	// both precede non-favorite "alpha" on empty query in alphabetical order.
	if rows[0].Entry.name != "beta" || rows[0].Entry.path != "/p/beta" || !rows[0].Favorite {
		t.Fatalf("first row = %+v, want favorite beta", rows[0])
	}
	if rows[1].Entry.name != "zeta" || rows[1].Entry.path != "/p/zeta" || !rows[1].Favorite {
		t.Fatalf("second row = %+v, want favorite zeta", rows[1])
	}
	// Empty-path entry "beta" is indexed by its synthesized path.
	betaIdx := cache.FindRowByPath(rows, "/p/beta", pathcore.StylePOSIX, testEntryPath)
	if betaIdx != 0 || rows[betaIdx].Entry.path != "/p/beta" || !rows[betaIdx].Favorite {
		t.Fatalf("synthesized beta row idx=%d rows=%+v", betaIdx, rows)
	}

	// Changing loadedDir must invalidate cached synthesized paths and path index.
	rowsOther, _ := cache.Filter("/other", opts, pathcore.StylePOSIX, len(favs), func(i int) string { return favs[i] }, describeTestEntry, setTestEntryPath)
	otherBetaIdx := cache.FindRowByPath(rowsOther, "/other/beta", pathcore.StylePOSIX, testEntryPath)
	if otherBetaIdx < 0 || rowsOther[otherBetaIdx].Entry.path != "/other/beta" {
		t.Fatalf("loadedDir switch did not update synthesized path: idx=%d rows=%+v", otherBetaIdx, rowsOther)
	}
	if staleIdx := cache.FindRowByPath(rowsOther, "/p/beta", pathcore.StylePOSIX, testEntryPath); staleIdx != -1 {
		t.Fatalf("stale loadedDir path remained indexed at %d", staleIdx)
	}
	// Restore /p cache before steady-state allocation check below.
	rows, hidden = cache.Filter("/p", opts, pathcore.StylePOSIX, len(favs), func(i int) string { return favs[i] }, describeTestEntry, setTestEntryPath)

	// SetEntries with nil read must keep entries/meta invariant safe for subsequent Filter.
	var nilReadCache pathcore.FilterCache[testEntry]
	nilReadCache.SetEntries(entries, pathcore.StylePOSIX, nil)
	if gotRows, _ := nilReadCache.Filter("/p", opts, pathcore.StylePOSIX, 0, nil, describeTestEntry, setTestEntryPath); len(gotRows) != 0 {
		t.Fatalf("nil-read snapshot returned %d rows, want 0", len(gotRows))
	}
	if idx := cache.FindRowByPath(rows, "", pathcore.StylePOSIX, testEntryPath); idx != -1 {
		t.Fatalf("FindRowByPath(\"\") = %d, want -1", idx)
	}
	if idx := cache.FindRowByPath(rows, "/p/missing", pathcore.StylePOSIX, testEntryPath); idx != -1 {
		t.Fatalf("FindRowByPath(missing) = %d, want -1", idx)
	}
	if first := pathcore.FirstSelectableIndex(rows); first != 0 {
		t.Fatalf("FirstSelectableIndex = %d, want 0", first)
	}
	if first := pathcore.FirstSelectableIndex([]pathcore.CachedRow[testEntry]{{Selectable: false}}); first != -1 {
		t.Fatalf("FirstSelectableIndex(none) = %d, want -1", first)
	}

	// Steady-state cache hit must allocate 0 bytes.
	allocs := testing.AllocsPerRun(50, func() {
		r2, h2 := cache.Filter("/p", opts, pathcore.StylePOSIX, len(favs), func(i int) string { return favs[i] }, describeTestEntry, setTestEntryPath)
		if len(r2) != len(rows) || h2 != hidden {
			t.Fatal("cached filter output drifted")
		}
	})
	if allocs != 0 {
		t.Fatalf("steady-state FilterCache.Filter allocs = %v, want 0", allocs)
	}

	// In-place extension edit invalidates cache.
	opts.AllowedExtensions[0] = ".go"
	rows2, _ := cache.Filter("/p", opts, pathcore.StylePOSIX, len(favs), func(i int) string { return favs[i] }, describeTestEntry, setTestEntryPath)
	names := make([]string, len(rows2))
	for i, r := range rows2 {
		names[i] = r.Entry.name
	}
	if !slices.Contains(names, "main.go") || slices.Contains(names, "readme.md") {
		t.Fatalf("extension mutation did not refresh cache: %v", names)
	}

	// Fallback linear lookup when cachedIndexByPath is empty.
	var unindexed pathcore.FilterCache[testEntry]
	if idx := unindexed.FindRowByPath(rows2, "/p/main.go", pathcore.StylePOSIX, testEntryPath); idx < 0 {
		t.Fatal("unindexed linear FindRowByPath failed")
	}

	// Snapshot sharing into a second cache (dialog draft reuse).
	var draft pathcore.FilterCache[testEntry]
	draft.UseSnapshot(cache.Snapshot())
	if draft.Snapshot().Len() != len(entries) {
		t.Fatal("draft failed to adopt shared snapshot")
	}
	draft.Reset()
	if draft.Snapshot().Len() != 0 {
		t.Fatal("Reset left snapshot entries")
	}
}
