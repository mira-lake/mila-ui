package threadcore

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type testFileTreeNode struct {
	id       string
	path     string
	ref      FileTreeRef
	dir      bool
	modified bool
	children []*testFileTreeNode
}

type testFileTreeView struct {
	roots []*testFileTreeNode
}

func (v *testFileTreeView) RootCount() int { return len(v.roots) }

func (v *testFileTreeView) RootAt(i int) any {
	n := v.roots[i]
	if n == nil {
		return nil
	}
	return n
}

func (v *testFileTreeView) Sig(node any, parentIdx int) FileTreeSig {
	n := node.(*testFileTreeNode)
	return FileTreeSig{
		ParentIdx:  parentIdx,
		ID:         n.id,
		Path:       n.path,
		Ref:        n.ref,
		Directory:  n.dir,
		Modified:   n.modified,
		ChildCount: len(n.children),
	}
}

func (v *testFileTreeView) ChildCount(node any) int {
	return len(node.(*testFileTreeNode).children)
}

func (v *testFileTreeView) ChildAt(node any, i int) any {
	c := node.(*testFileTreeNode).children[i]
	if c == nil {
		return nil
	}
	return c
}

func TestChangesReviewTrackerRevisionsViewedAndPoolEviction(t *testing.T) {
	if got := RevisionToken(""); got != ChangesEmptyRevisionSentinel {
		t.Fatalf("RevisionToken(\"\") = %q", got)
	}
	if got := RevisionToken("r1"); got != "r1" {
		t.Fatalf("RevisionToken(r1) = %q", got)
	}

	// Diff key omits body strings when revision is non-empty, includes when empty.
	dkRev := MakeChangesDiffKey("a.go", "r1", "go", false, "old", "new")
	if dkRev.OldText != "" || dkRev.NewText != "" || dkRev.OldLen != 3 || dkRev.NewLen != 3 {
		t.Fatalf("unexpected rev diffKey: %+v", dkRev)
	}
	dkNoRev := MakeChangesDiffKey("a.go", "", "go", false, "old", "new")
	if dkNoRev.OldText != "old" || dkNoRev.NewText != "new" {
		t.Fatalf("unexpected no-rev diffKey: %+v", dkNoRev)
	}
	if !dkRev.ContentChanged(MakeChangesDiffKey("a.go", "r2", "go", false, "old", "new")) {
		t.Fatal("expected ContentChanged on revision update")
	}

	// Element key collision immunity for staged duplicate vs regular path.
	kRegular := ChangeEntryKey{Path: "1:s:pkg/a.go", Staged: false}
	kStaged := ChangeEntryKey{Path: "pkg/a.go", Staged: true}
	if ChangeFileElementKey(kRegular) == ChangeFileElementKey(kStaged) {
		t.Fatal("element keys collided between regular path and staged path")
	}

	// Independent staged/unstaged viewed state + revision regression re-expand.
	var tracker ChangesReviewTracker
	var viewedRevs map[string]string
	var expanded map[string]bool

	// Empty path must be ignored.
	tracker.SetViewed(&viewedRevs, "", "r1", true)
	tracker.SetFileViewed(&viewedRevs, "", "r1", true, true)
	tracker.SetExpanded(&expanded, "", true)
	if IsViewed(viewedRevs, "", "r1") || IsExpanded(expanded, "") {
		t.Fatal("empty path must never store state")
	}

	files := []ChangeFileMeta{
		{Path: "pkg/shared.go", Revision: "rs1", Staged: true, OldText: "a\n", NewText: "b\n"},
		{Path: "pkg/shared.go", Revision: "ru1", Staged: false, OldText: "b\n", NewText: "c\n"},
		{Path: "go.sum", Revision: "rsum1", Staged: false, OldText: "x\n", NewText: "y\n"},
		{Path: "big.go", Revision: "rbig1", Staged: false, LineCountHint: 800},
	}
	dups := DuplicateStagedPaths(len(files), true, func(i int) (string, bool) { return files[i].Path, files[i].Staged })
	if !dups["pkg/shared.go"] || len(dups) != 1 {
		t.Fatalf("DuplicateStagedPaths = %+v", dups)
	}

	// Mark only staged copy viewed and auto-collapse it.
	tracker.SetFileViewed(&viewedRevs, "pkg/shared.go", "rs1", true, true)
	stagedKey := ChangeEntryKeyOf("pkg/shared.go", true, true, dups)
	unstagedKey := ChangeEntryKeyOf("pkg/shared.go", false, true, dups)
	tracker.SetEntryExpanded(&expanded, stagedKey, false, true)
	tracker.SetEntryExpanded(&expanded, unstagedKey, false, false)

	if !tracker.IsFileViewed(viewedRevs, "pkg/shared.go", "rs1", true) {
		t.Fatal("staged entry should be viewed")
	}
	if tracker.IsFileViewed(viewedRevs, "pkg/shared.go", "ru1", false) {
		t.Fatal("unstaged entry should remain unviewed")
	}
	countFn := func(i int) (string, string, bool) { return files[i].Path, files[i].Revision, files[i].Staged }
	if got := tracker.ReviewedCount(viewedRevs, len(files), countFn); got != 1 {
		t.Fatalf("ReviewedCount = %d, want 1", got)
	}

	// Steady-state ReviewedCount allocates zero bytes.
	if allocs := testing.AllocsPerRun(50, func() {
		_ = tracker.ReviewedCount(viewedRevs, len(files), countFn)
	}); allocs != 0 {
		t.Fatalf("ReviewedCount allocs = %v, want 0", allocs)
	}

	// Sync initial revisions, then advance staged revision -> staged copy auto-re-expands while unstaged stays collapsed.
	metaAt := func(i int) ChangeFileMeta { return files[i] }
	tracker.SyncRevisions(viewedRevs, &expanded, len(files), true, dups, metaAt)
	files[0].Revision = "rs2"
	files[2].Revision = "rsum2" // noise file should NOT auto-expand
	files[3].Revision = "rbig2" // large file should NOT auto-expand
	tracker.SetFileViewed(&viewedRevs, "go.sum", "rsum1", false, true)
	tracker.SetFileViewed(&viewedRevs, "big.go", "rbig1", false, true)
	tracker.SyncRevisions(viewedRevs, &expanded, len(files), true, dups, metaAt)

	if !tracker.ResolveEntryExpanded(expanded, stagedKey) {
		t.Fatal("staged entry should auto-re-expand on revision change")
	}
	if tracker.ResolveEntryExpanded(expanded, unstagedKey) {
		t.Fatal("unstaged entry should remain collapsed")
	}
	if tracker.ResolveEntryExpanded(expanded, ChangeEntryKey{Path: "go.sum"}) {
		t.Fatal("noise file must not auto-expand")
	}
	if tracker.ResolveEntryExpanded(expanded, ChangeEntryKey{Path: "big.go"}) {
		t.Fatal("large file must not auto-expand")
	}

	// Unmarking staged entry falls back cleanly when other copy exists or removes path.
	tracker.SetFileViewed(&viewedRevs, "pkg/shared.go", "ru1", false, true)
	tracker.SetFileViewed(&viewedRevs, "pkg/shared.go", "rs2", true, false)
	if !tracker.IsFileViewed(viewedRevs, "pkg/shared.go", "ru1", false) {
		t.Fatal("unstaged viewed mark should persist after unmarking staged")
	}
	tracker.SetViewed(&viewedRevs, "pkg/shared.go", "ru1", false)
	if tracker.IsFileViewed(viewedRevs, "pkg/shared.go", "ru1", false) {
		t.Fatal("SetViewed(false) should clear all entry marks for path")
	}

	// SetExpanded clears staged override and auto-collapse marker.
	tracker.SetExpanded(&expanded, "pkg/shared.go", true)
	if !IsExpanded(expanded, "pkg/shared.go") || !tracker.ResolveEntryExpanded(expanded, stagedKey) {
		t.Fatal("SetExpanded should apply to path and clear staged override")
	}

	// Large-file threshold caching and byte-size/line-count rules.
	longText := strings.Repeat("line\n", 505)
	if !tracker.IsEntryLarge(ChangeEntryKey{Path: "long.go"}, "r1", 0, 0, "", longText) {
		t.Fatal("505 lines must be classified large")
	}
	// Cached hit.
	if !tracker.IsEntryLarge(ChangeEntryKey{Path: "long.go"}, "r1", 0, 0, "", longText) {
		t.Fatal("cached large result mismatch")
	}
	if tracker.IsEntryLarge(ChangeEntryKey{Path: "small.go"}, "r1", 10, 50, "", "") {
		t.Fatal("small file hint must not be classified large")
	}
	if !tracker.IsEntryLarge(ChangeEntryKey{Path: "huge.bin"}, "r1", 10, ChangesLargeFileBytes+1, "", "") {
		t.Fatal("byte size > 128KiB must be classified large")
	}
	if CountTextLines("") != 0 || CountTextLines("a\nb") != 2 {
		t.Fatal("CountTextLines edge cases failed")
	}
	// Empty-revision same-length updates crossing the large-file line threshold
	// must bypass the line-count cache in both directions.
	sameLenSmall := strings.Repeat("a", 600)
	sameLenLarge := strings.Repeat("\n", 600)
	noRevKey := ChangeEntryKey{Path: "norev.txt"}
	if tracker.IsEntryLarge(noRevKey, "", 0, 0, "", sameLenSmall) {
		t.Fatal("600-byte single-line empty-revision text must be small")
	}
	if !tracker.IsEntryLarge(noRevKey, "", 0, 0, "", sameLenLarge) {
		t.Fatal("600-newline empty-revision text with identical byte length must be large")
	}
	if tracker.IsEntryLarge(noRevKey, "", 0, 0, "", sameLenSmall) {
		t.Fatal("reverting empty-revision text back to 600 ASCII bytes must be small again")
	}

	// WasEntryViewedForToken across staged, unstaged, and path-only fallback.
	tracker.SetFileViewed(&viewedRevs, "token.go", "revA", true, true)
	if !tracker.WasEntryViewedForToken(viewedRevs, "token.go", true, "revA") {
		t.Fatal("staged WasEntryViewedForToken should match revA")
	}
	if tracker.WasEntryViewedForToken(viewedRevs, "token.go", false, "revA") {
		t.Fatal("unstaged WasEntryViewedForToken should not match staged mark")
	}
	if tracker.WasEntryViewedForToken(viewedRevs, "", false, "revA") {
		t.Fatal("empty path WasEntryViewedForToken must be false")
	}
	// ReviewedCount on empty slice / nil tracker.
	if got := tracker.ReviewedCount(viewedRevs, 0, countFn); got != 0 {
		t.Fatalf("empty ReviewedCount = %d", got)
	}
	if got := (*ChangesReviewTracker)(nil).ReviewedCount(nil, 2, countFn); got != 0 {
		t.Fatalf("nil tracker/map ReviewedCount = %d", got)
	}

	// PruneStale removes stale private overrides (viewedEntries & expandedStaged)
	// while keeping standalone staged viewedEntries and caller ViewedRevisions intact.
	standaloneStaged := ChangeEntryKey{Path: "only_staged.go", Staged: true}
	standaloneDisplay := ChangeEntryKey{Path: "only_staged.go", Staged: false}
	tracker.SetFileViewed(&viewedRevs, "only_staged.go", "revS", true, true)
	tracker.SetFileViewed(&viewedRevs, "stale_entry.go", "revX", false, true)
	tracker.SetEntryExpanded(&expanded, ChangeEntryKey{Path: "stale_staged.go", Staged: true}, true, false)
	tracker.SetEntryExpanded(&expanded, ChangeEntryKey{Path: "stale.go"}, false, true)
	tracker.PruneStale(
		map[ChangeEntryKey]bool{stagedKey: true, standaloneDisplay: true},
		map[ChangeEntryKey]bool{stagedKey: true, standaloneStaged: true},
	)
	if !tracker.IsFileViewed(viewedRevs, "only_staged.go", "revS", true) {
		t.Fatal("PruneStale dropped standalone staged file from viewedEntries")
	}
	if tracker.IsFileViewed(nil, "stale_entry.go", "revX", false) {
		t.Fatal("PruneStale retained stale_entry.go in private viewedEntries")
	}
	if !IsViewed(viewedRevs, "stale_entry.go", "revX") {
		t.Fatal("PruneStale should preserve caller-owned persistent ViewedRevisions")
	}
	if tracker.ResolveEntryExpanded(nil, ChangeEntryKey{Path: "stale_staged.go", Staged: true}) {
		t.Fatal("PruneStale retained stale_staged.go in private expandedStaged")
	}
	tracker.PruneStale(nil, nil)
	if tracker.IsFileViewed(nil, "only_staged.go", "revS", true) {
		t.Fatal("PruneStale(nil, nil) did not clear private viewedEntries")
	}

	// EvictCollapsedPool evicts oldest entries first until cap (small & large batches).
	pool := []DiffPoolEntryMeta{
		{Key: ChangeEntryKey{Path: "a"}, LastUsed: 5},
		{Key: ChangeEntryKey{Path: "b"}, LastUsed: 1},
		{Key: ChangeEntryKey{Path: "c"}, LastUsed: 3},
		{Key: ChangeEntryKey{Path: "d"}, LastUsed: 2},
	}
	var evicted []string
	EvictCollapsedPool(pool, 2, func(k ChangeEntryKey) { evicted = append(evicted, k.Path) })
	slices.Sort(evicted)
	if !slices.Equal(evicted, []string{"b", "d"}) {
		t.Fatalf("evicted = %v, want [b d]", evicted)
	}
	// Large batch (2000 -> 8) keeps exact 8 newest entries in linear time.
	bigPool := make([]DiffPoolEntryMeta, 2000)
	for i := range bigPool {
		bigPool[i] = DiffPoolEntryMeta{
			Key:      ChangeEntryKey{Path: strconv.Itoa(i)},
			LastUsed: uint64((i*7919)%2000) + 1,
		}
	}
	evictedMap := make(map[string]bool, 1992)
	EvictCollapsedPool(bigPool, 8, func(k ChangeEntryKey) { evictedMap[k.Path] = true })
	if len(evictedMap) != 1992 {
		t.Fatalf("big pool evicted %d entries, want 1992", len(evictedMap))
	}
	for i := range 2000 {
		lu := uint64((i*7919)%2000) + 1
		key := strconv.Itoa(i)
		if lu > 1992 && evictedMap[key] {
			t.Fatalf("top-8 entry key=%d lastUsed=%d was wrongly evicted", i, lu)
		}
		if lu <= 1992 && !evictedMap[key] {
			t.Fatalf("old entry key=%d lastUsed=%d was not evicted", i, lu)
		}
	}
	// Large cap (>32) path.
	medPool := make([]DiffPoolEntryMeta, 80)
	for i := range medPool {
		medPool[i] = DiffPoolEntryMeta{
			Key:      ChangeEntryKey{Path: strconv.Itoa(i)},
			LastUsed: uint64(80 - i),
		}
	}
	var medEvicted int
	EvictCollapsedPool(medPool, 40, func(ChangeEntryKey) { medEvicted++ })
	if medEvicted != 40 {
		t.Fatalf("med pool evicted %d, want 40", medEvicted)
	}
	// Negative maxCap clamps to 0.
	evicted = nil
	EvictCollapsedPool([]DiffPoolEntryMeta{{Key: ChangeEntryKey{Path: "x"}, LastUsed: 1}}, -1, func(k ChangeEntryKey) { evicted = append(evicted, k.Path) })
	if !slices.Equal(evicted, []string{"x"}) {
		t.Fatalf("negative cap eviction = %v", evicted)
	}
}

func TestChangesScopesFilteringNoiseAndNotes(t *testing.T) {
	if got := ActiveChangeScope(ChangeScope(""), nil); got != ChangeScopeUncommitted {
		t.Fatalf("default active scope = %q", got)
	}
	if got := ActiveChangeScope(ChangeScope(""), []ChangeScope{ChangeScopeTurn}); got != ChangeScopeTurn {
		t.Fatalf("options fallback scope = %q", got)
	}
	if got := ActiveChangeScope(ChangeScopeBranch, nil); got != ChangeScopeBranch {
		t.Fatalf("explicit scope = %q", got)
	}
	if allScopes, defActive := ResolveChangeScopes(ChangeScope(""), nil); len(allScopes) != 4 || defActive != ChangeScopeUncommitted {
		t.Fatalf("default ResolveChangeScopes = (%v, %q)", allScopes, defActive)
	}
	// All noise filenames and suffixes (including Unicode case folding like Kelvin sign U+212A).
	for _, nf := range []string{"go.sum", "bun.lock", "yarn.lock", "yarn.loc\u212a", "bun.lockb", "Cargo.lock", "poetry.lock", "Gemfile.lock", "composer.lock", "pnpm-lock.yaml", "package-lock.json", "foo_gen.go", "bar.gen.go", "app.min.js", "café.MIN.JS", "bundle\u212a.min.css"} {
		if !IsNoiseChangeName(nf, false) {
			t.Errorf("expected %q to be noise", nf)
		}
	}
	if IsNoiseChangeName("", false) || IsNoiseChangeName("main.go", false) {
		t.Error("non-noise misclassified")
	}
	scopes, active := ResolveChangeScopes(ChangeScopeCommit, []ChangeScope{ChangeScopeUncommitted, "", ChangeScopeUncommitted})
	if active != ChangeScopeCommit || !slices.Equal(scopes, []ChangeScope{ChangeScopeUncommitted, ChangeScopeCommit}) {
		t.Fatalf("ResolveChangeScopes = (%v, %q)", scopes, active)
	}

	raw := []ChangeFileMeta{
		{Path: "", Staged: false},
		{Path: "pkg/a.go", Staged: false, Added: 10, Deleted: 2},
		{Path: "pkg/a.go", Staged: false, Added: 99}, // duplicate dropped
		{Path: "pkg/a.go", Staged: true, Added: 1},
		{Path: "pkg/a_test.go", IsTest: true, Staged: false},
		{Path: "api/types.pb.go", Staged: false},
		{Path: "assets/app.min.css", Staged: false},
		{Path: "bin/icon.png", Kind: ChangeFileBinary},
	}
	rawKeyAt := func(i int) (string, bool) { return raw[i].Path, raw[i].Staged }
	dedupIdx, clean := DedupeChangeFileIndices(len(raw), true, rawKeyAt)
	if clean || len(dedupIdx) != 6 {
		t.Fatalf("deduped len = %d (clean=%v), want 6", len(dedupIdx), clean)
	}
	deduped := make([]ChangeFileMeta, len(dedupIdx))
	for i, idx := range dedupIdx {
		deduped[i] = raw[idx]
	}
	dedupKeyAt := func(i int) (string, bool) { return deduped[i].Path, deduped[i].Staged }
	// Already-clean slice signals clean=true without allocating an index list.
	cleanIdx, isClean := DedupeChangeFileIndices(len(deduped), true, dedupKeyAt)
	if !isClean || cleanIdx != nil {
		t.Fatalf("clean slice should return (nil, true), got (%v, %v)", cleanIdx, isClean)
	}

	filteredIdx, allMatched := FilterChangeFileIndices(len(deduped), true, "pkg/", func(i int) (string, bool) {
		return deduped[i].Path, deduped[i].IsTest
	})
	if allMatched || len(filteredIdx) != 2 {
		t.Fatalf("FilterChangeFileIndices len = %d (all=%v), want 2", len(filteredIdx), allMatched)
	}
	baseOf := func(p string) string {
		if idx := strings.LastIndexByte(p, '/'); idx >= 0 {
			return p[idx+1:]
		}
		return p
	}
	normal, noise, unsplit := SplitNoiseChangeFileIndices(len(deduped), true, func(i int) (string, string, bool) {
		return deduped[i].Path, baseOf(deduped[i].Path), deduped[i].IsGenerated
	})
	if unsplit || len(noise) != 2 || len(normal) != 4 {
		t.Fatalf("SplitNoiseChangeFileIndices normal=%d noise=%d unsplit=%v", len(normal), len(noise), unsplit)
	}
	staged, unstaged := PartitionChangeFileIndices(len(deduped), dedupKeyAt)
	if len(staged) != 1 || len(unstaged) != 5 {
		t.Fatalf("PartitionChangeFileIndices staged=%d unstaged=%d", len(staged), len(unstaged))
	}
	if idx := FindChangeFileIndex(len(deduped), "pkg/a.go", true, true, dedupKeyAt); idx != 1 {
		t.Fatalf("FindChangeFileIndex staged = %d, want 1", idx)
	}
	if idx := FindChangeFileIndex(len(deduped), "missing.go", false, false, dedupKeyAt); idx != -1 {
		t.Fatalf("FindChangeFileIndex missing = %d, want -1", idx)
	}
	if idx := FindChangeFileIndex(len(deduped), "pkg/a_test.go", true, true, dedupKeyAt); idx != 2 {
		t.Fatalf("FindChangeFileIndex fallback unstaged = %d, want 2", idx)
	}
	if noSep, noNoise, isUnsplit := SplitNoiseChangeFileIndices(len(deduped), false, func(i int) (string, string, bool) {
		return deduped[i].Path, baseOf(deduped[i].Path), deduped[i].IsGenerated
	}); !isUnsplit || noSep != nil || noNoise != nil {
		t.Fatal("SplitNoiseChangeFileIndices(false) should signal unsplit without allocating")
	}
	if got := StepNoteIndex(0, 0, 1); got != 0 {
		t.Fatalf("StepNoteIndex empty = %d", got)
	}
	if got := FormatReviewNotes(0, func(int) (string, int, int, string) { return "", 0, 0, "" }); got != "" {
		t.Fatalf("empty FormatReviewNotes = %q", got)
	}

	// ChangesFilesMatchSnapshot + ComputeDiffStatsExtremes.
	sigAt := func(i int) ChangesTreeSig {
		f := deduped[i]
		return ChangesTreeSig{Path: f.Path, Kind: f.Kind, Added: f.Added, Deleted: f.Deleted}
	}
	snap := make([]ChangesTreeSig, len(deduped))
	for i := range deduped {
		snap[i] = sigAt(i)
	}
	if !ChangesFilesMatchSnapshot(snap, len(deduped), sigAt) {
		t.Fatal("expected snapshot match")
	}
	ext := ComputeDiffStatsExtremes(len(deduped), func(i int) (string, ChangeFileKind, uint64, uint64) {
		f := deduped[i]
		return f.Path, f.Kind, f.Added, f.Deleted
	})
	if !ext.HasBinary || !ext.HasBoth || ext.BestBothA != 10 || ext.BestBothD != 2 || !ext.HasOnlyA || ext.MaxOnlyA != 1 {
		t.Fatalf("ComputeDiffStatsExtremes = %+v", ext)
	}

	// Notes helpers.
	if got := ClampNoteIndex(-3, 5); got != 0 {
		t.Fatalf("ClampNoteIndex(-3, 5) = %d", got)
	}
	if got := ClampNoteIndex(9, 5); got != 4 {
		t.Fatalf("ClampNoteIndex(9, 5) = %d", got)
	}
	if got := StepNoteIndex(0, 3, -1); got != 2 {
		t.Fatalf("StepNoteIndex wrap backward = %d, want 2", got)
	}
	if lo, hi := NormalizeLineRange(10, -2); lo != 0 || hi != 10 {
		t.Fatalf("NormalizeLineRange = (%d, %d)", lo, hi)
	}

	type testNote struct {
		path    string
		line    int
		endLine int
		staged  *bool
		body    string
	}
	stagedTrue := true
	notes := []testNote{
		{path: "pkg/a.go", line: 10, endLine: 14, staged: &stagedTrue, body: "Check bounds"},
		{path: "pkg/a.go", line: 3, body: "Rename var"},
		{path: "", body: "General comment"},
	}
	formatted := FormatReviewNotes(len(notes), func(i int) (string, int, int, string) {
		n := notes[i]
		return n.path, n.line, n.endLine, n.body
	})
	wantFormatted := "pkg/a.go:10-14: Check bounds\npkg/a.go:3: Rename var\nGeneral comment"
	if formatted != wantFormatted {
		t.Fatalf("FormatReviewNotes = %q, want %q", formatted, wantFormatted)
	}
	dups := DuplicateStagedPaths(len(deduped), true, dedupKeyAt)
	indexed := IndexReviewNoteIndicesByKey(len(deduped), len(notes), true, dups, dedupKeyAt, func(i int) (string, *bool) {
		return notes[i].path, notes[i].staged
	})
	if len(indexed[ChangeEntryKey{Path: "pkg/a.go", Staged: true}]) != 2 ||
		len(indexed[ChangeEntryKey{Path: "pkg/a.go", Staged: false}]) != 1 {
		t.Fatalf("IndexReviewNoteIndicesByKey mismatch: %+v", indexed)
	}
}

func TestArtifactsResolutionDedupSortingFilteringAndTruncation(t *testing.T) {
	if idx, ok := LatestRevisionIndex(0); ok || idx != -1 {
		t.Fatalf("LatestRevisionIndex(0) = (%d, %v)", idx, ok)
	}
	if idx, ok := LatestRevisionIndex(3); !ok || idx != 2 {
		t.Fatalf("LatestRevisionIndex(3) = (%d, %v)", idx, ok)
	}
	if got := NormalizeArtifactKind("invalid"); got != ArtifactKindOther {
		t.Fatalf("NormalizeArtifactKind invalid = %q", got)
	}
	if got := VersionTag("V2", 0); got != "v2" {
		t.Fatalf("VersionTag(V2) = %q", got)
	}
	if got := VersionTag("   ", 2); got != "v3" {
		t.Fatalf("VersionTag blank = %q", got)
	}
	if got := RevisionSelectID("", 4); got != "5" {
		t.Fatalf("RevisionSelectID blank = %q", got)
	}

	// ActiveRevisionIndex: selected match, fallback on stale, empty artifactID does not read SelectedVersions[""].
	revs := []string{"1", "2"}
	idAt := func(i int) string { return revs[i] }
	if idx, latest, ok := ActiveRevisionIndex("doc-1", len(revs), idAt, map[string]string{"doc-1": "1"}); !ok || idx != 0 || latest {
		t.Fatalf("ActiveRevisionIndex(1) = (%d, %v, %v)", idx, latest, ok)
	}
	if idx, latest, ok := ActiveRevisionIndex("doc-1", len(revs), idAt, map[string]string{"doc-1": "stale"}); !ok || idx != 1 || !latest {
		t.Fatalf("ActiveRevisionIndex(stale) = (%d, %v, %v)", idx, latest, ok)
	}
	if idx, latest, ok := ActiveRevisionIndex("", len(revs), idAt, map[string]string{"": "1"}); !ok || idx != 1 || !latest {
		t.Fatalf("empty artifactID must not share SelectedVersions[\"\"], got (%d, %v, %v)", idx, latest, ok)
	}
	if _, _, ok := ActiveRevisionIndex("doc-1", 0, idAt, nil); ok {
		t.Fatal("empty revisions should return ok=false")
	}
	if ver := ResolveSelectedVersionID("doc-1", len(revs), idAt, map[string]string{"doc-1": "1"}); ver != "1" {
		t.Fatalf("ResolveSelectedVersionID = %q", ver)
	}
	if ver := ResolveSelectedVersionID("doc-1", len(revs), idAt, map[string]string{"doc-1": "gone"}); ver != "2" {
		t.Fatalf("ResolveSelectedVersionID stale = %q, want 2", ver)
	}

	type testArt struct {
		id      string
		title   string
		kind    ArtifactKind
		agent   string
		updated time.Time
		sibs    []string
	}
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	items := []testArt{
		{id: "a", title: "Old A", kind: ArtifactKindDoc, updated: now.Add(-10 * time.Minute), sibs: []string{"b", "a", "b", "missing"}},
		{id: "a", title: "New A", kind: ArtifactKindDoc, updated: now.Add(-2 * time.Minute), sibs: []string{"b", "a", "b"}},
		{id: "b", title: "Data B", kind: ArtifactKindData, agent: "Runner", updated: now.Add(-1 * time.Minute)},
		{id: "", title: "Anon", kind: ArtifactKindOther},
	}
	artIDAt := func(i int) string { return items[i].id }
	updAt := func(i int) time.Time { return items[i].updated }
	sibsAt := func(i int) []string { return items[i].sibs }

	orderedIdx, byID := PrepareArtifacts(len(items), artIDAt, updAt)
	if len(orderedIdx) != 3 || items[orderedIdx[0]].id != "b" || items[orderedIdx[1]].title != "New A" || items[orderedIdx[2]].id != "" {
		t.Fatalf("PrepareArtifacts order = %+v", orderedIdx)
	}
	if _, hasEmpty := byID[""]; hasEmpty {
		t.Fatal("empty ID must not enter byID")
	}

	selIdx, sibMap, ok := ResolveArtifactWithSiblings(len(items), "a", artIDAt, sibsAt, updAt)
	if !ok || items[selIdx].title != "New A" || len(sibMap) != 2 {
		t.Fatalf("ResolveArtifactWithSiblings = (%d, %+v, %v)", selIdx, sibMap, ok)
	}
	sibIDs := ResolveSiblingIDs(items[selIdx].id, items[selIdx].sibs, func(id string) bool {
		_, exists := sibMap[id]
		return exists
	})
	if len(sibIDs) != 1 || sibIDs[0] != "b" {
		t.Fatalf("ResolveSiblingIDs = %+v", sibIDs)
	}

	filteredIdx, allArtMatched := FilterArtifactIndices(
		len(orderedIdx),
		ArtifactKindData,
		"runner",
		func(i int) ArtifactKind { return items[orderedIdx[i]].kind },
		func(i int, needle string) bool {
			a := items[orderedIdx[i]]
			return ArtifactMatchesQuery(a.title, a.agent, "", "Current", needle, 0, nil)
		},
	)
	if allArtMatched || len(filteredIdx) != 1 || items[orderedIdx[filteredIdx[0]]].id != "b" {
		t.Fatalf("FilterArtifactIndices = (%+v, %v)", filteredIdx, allArtMatched)
	}
	// No-op FilterArtifactIndices signals allMatched=true without allocating.
	if same, all := FilterArtifactIndices(len(orderedIdx), "", "  ", func(i int) ArtifactKind { return items[orderedIdx[i]].kind }, nil); !all || same != nil {
		t.Fatalf("empty FilterArtifactIndices = (%v, %v), want (nil, true)", same, all)
	}
	// ArtifactMatchesQuery across CurrentSession fallback, TurnExcerpt, and revision Path/Summary/Language.
	if !ArtifactMatchesQuery("Title", "", "", "Current Session", "current", 0, nil) {
		t.Fatal("ArtifactMatchesQuery currentSession fallback failed")
	}
	if !ArtifactMatchesQuery("Title", "Bot", "Turn excerpt text", "Current", "excerpt", 0, nil) {
		t.Fatal("ArtifactMatchesQuery turnExcerpt failed")
	}
	if !ArtifactMatchesQuery("Title", "Bot", "", "Current", "golang", 1, func(int) (string, string, string) { return "a.go", "summary", "golang" }) {
		t.Fatal("ArtifactMatchesQuery revision language failed")
	}
	if ArtifactMatchesQuery("Title", "Bot", "", "Current", "absent", 1, func(int) (string, string, string) { return "a.go", "summary", "go" }) {
		t.Fatal("ArtifactMatchesQuery false positive")
	}

	// UTF-8 safe preview truncation + short/default cap.
	if got := TruncatePreviewContent("short", 0); got != "short" {
		t.Fatalf("short TruncatePreviewContent = %q", got)
	}
	multiByte := strings.Repeat("界", 10) // 30 bytes, 3 bytes per rune
	trunc := TruncatePreviewContent(multiByte, 10)
	if trunc != "界界界\n…" {
		t.Fatalf("TruncatePreviewContent UTF-8 boundary = %q", trunc)
	}
	if got := JoinMiddleDot("a", " ", "b", "", "c"); got != "a · b · c" {
		t.Fatalf("JoinMiddleDot = %q", got)
	}
}

func TestFilesKindTabsAndTreeSignatureZeroAlloc(t *testing.T) {
	kindCases := []struct {
		path string
		in   FileKind
		want FileKind
	}{
		{"README.MD", FileKindAuto, FileKindMarkdown},
		{"doc.markdown", FileKindAuto, FileKindMarkdown},
		{"guide.mdx", FileKindAuto, FileKindMarkdown},
		{"pic.PNG", FileKindAuto, FileKindImage},
		{"icon.svg", FileKindAuto, FileKindImage},
		{"page.HTML", FileKindAuto, FileKindHTML},
		{"main.go", FileKindAuto, FileKindCode},
		{"main.go", FileKindBinary, FileKindBinary},
	}
	for _, tc := range kindCases {
		if got := ResolveFileKind(tc.path, tc.in); got != tc.want {
			t.Errorf("ResolveFileKind(%q, %v) = %v, want %v", tc.path, tc.in, got, tc.want)
		}
	}
	if got := ResolveDocumentKind(false, "a.md", FileKindAuto, false); got != FileKindAuto {
		t.Fatalf("no doc should return FileKindAuto, got %v", got)
	}
	if got := ResolveDocumentKind(true, "a.md", FileKindAuto, true); got != FileKindBinary {
		t.Fatalf("binary flag must override kind, got %v", got)
	}
	if got := ResolveDocumentKind(true, "a.md", FileKindAuto, false); got != FileKindMarkdown {
		t.Fatalf("non-binary md should return markdown, got %v", got)
	}
	for _, tc := range []struct {
		display                         FileDisplay
		toggle, editor, editorInPreview bool
	}{
		{FileDisplay{Kind: FileKindHTML, Ready: true, HasSource: true}, true, true, false},
		{FileDisplay{Kind: FileKindImage, Ready: true, HasSource: true}, true, true, false},
		{FileDisplay{Kind: FileKindImage, Ready: true}, false, false, false},
		{FileDisplay{Kind: FileKindHTML, HasSource: true}, false, false, false},
		{FileDisplay{Kind: FileKindCode, Ready: true}, false, true, true},
		{FileDisplay{Kind: FileKindCode}, false, false, false},
	} {
		d := tc.display
		if d.SupportsDualPreviewSource() != tc.toggle || d.ShowsCodeEditor(false) != tc.editor || d.ShowsCodeEditor(true) != tc.editorInPreview {
			t.Errorf("unexpected source display for %+v", d)
		}
	}
	if open := ResolveOpenFiles(nil, ""); open != nil {
		t.Fatalf("ResolveOpenFiles empty = %v", open)
	}

	// Visible tabs: empty, non-positive availW, all fit, prefix active, negative/overflow activeIdx.
	if emptyVis, ov := ComputeVisibleFileTabs(nil, 0, 200, 2, 26, nil); len(emptyVis) != 0 || ov {
		t.Fatalf("empty tabs = (%v, %v)", emptyVis, ov)
	}
	if allVis, ov := ComputeVisibleFileTabs([]float32{40, 40}, 0, 0, -1, -1, nil); len(allVis) != 2 || ov {
		t.Fatalf("non-positive availW = (%v, %v)", allVis, ov)
	}
	if fitVis, ov := ComputeVisibleFileTabs([]float32{40, 40}, 0, 200, 2, 26, nil); len(fitVis) != 2 || ov {
		t.Fatalf("all fit = (%v, %v)", fitVis, ov)
	}
	if prefVis, ov := ComputeVisibleFileTabs([]float32{90, 90, 90, 90}, 0, 240, 2, 26, nil); !ov || !slices.Equal(prefVis, []int{0, 1}) {
		t.Fatalf("prefix active = (%v, %v)", prefVis, ov)
	}
	if oobVis, ov := ComputeVisibleFileTabs([]float32{90, 90, 90}, 99, 150, 2, 26, nil); !ov || !slices.Contains(oobVis, 0) {
		t.Fatalf("out-of-bounds active = (%v, %v)", oobVis, ov)
	}

	// PruneStringKeys empty live keys and nil map.
	PruneStringKeys([]string{"a"}, map[string]bool(nil))
	menus2 := map[string]bool{"x": true}
	PruneStringKeys(nil, menus2)
	if len(menus2) != 0 {
		t.Fatal("PruneStringKeys(nil) did not clear map")
	}
	if open := ResolveOpenFiles([]string{"", "a.go", "a.go", "b.go"}, "c.go"); !slices.Equal(open, []string{"a.go", "b.go", "c.go"}) {
		t.Fatalf("ResolveOpenFiles = %v", open)
	}
	if open := ResolveOpenFiles(nil, "only.go"); !slices.Equal(open, []string{"only.go"}) {
		t.Fatalf("ResolveOpenFiles single doc = %v", open)
	}

	// Visible tabs windowing + NaN guard + zero-alloc steady state.
	widths := []float32{90, 90, 90, 90, 90}
	dst := make([]int, 0, len(widths))
	vis, overflow := ComputeVisibleFileTabs(widths, 3, 240, 2, 26, dst)
	if !overflow || !slices.Contains(vis, 3) {
		t.Fatalf("ComputeVisibleFileTabs active=3: vis=%v overflow=%v", vis, overflow)
	}
	if allocs := testing.AllocsPerRun(50, func() {
		vis, _ = ComputeVisibleFileTabs(widths, 3, 240, 2, 26, vis[:0])
	}); allocs != 0 {
		t.Fatalf("ComputeVisibleFileTabs allocs = %v, want 0", allocs)
	}

	// PruneStringKeys.
	menus := map[string]bool{"a": true, "b": true, "stale": true}
	PruneStringKeys([]string{"a", "b"}, menus)
	if len(menus) != 2 || menus["stale"] {
		t.Fatalf("PruneStringKeys did not delete stale key: %+v", menus)
	}

	// FileTreeSig build, warm match (zero alloc), Ref change, and effective-parent restructuring detection.
	leaf := &testFileTreeNode{id: "leaf", path: "dir/a.go", ref: FileTreeRef{Server: "s1", Session: "t1", Path: "dir/a.go"}, modified: true}
	dirA := &testFileTreeNode{id: "dirA", path: "dirA", ref: FileTreeRef{Server: "s1", Session: "t1", Path: "dirA"}, dir: true, children: []*testFileTreeNode{leaf}}
	dirB := &testFileTreeNode{id: "dirB", path: "dirB", ref: FileTreeRef{Server: "s1", Session: "t1", Path: "dirB"}, dir: true}
	view := &testFileTreeView{roots: []*testFileTreeNode{dirA, dirB}}

	visited := make(map[any]struct{}, 8)
	sig, changed := BuildFileTreeSigInto(view, nil, visited)
	if len(sig) != 3 || changed != 1 {
		t.Fatalf("BuildFileTreeSigInto = (len=%d, changed=%d), want (3, 1)", len(sig), changed)
	}
	clear(visited)
	if matched, cnt := MatchFileTreeSig(view, sig, visited); !matched || cnt != 1 {
		t.Fatalf("MatchFileTreeSig warm = (%v, %d), want (true, 1)", matched, cnt)
	}

	// Steady-state warm signature check allocates 0 bytes.
	if allocs := testing.AllocsPerRun(50, func() {
		clear(visited)
		matched, cnt := MatchFileTreeSig(view, sig, visited)
		if !matched || cnt != 1 {
			t.Fatal("warm hit failed")
		}
	}); allocs != 0 {
		t.Fatalf("MatchFileTreeSig warm hit allocs = %v, want 0", allocs)
	}

	// Mutating only Ref.Server or Ref.Session must invalidate the signature.
	leaf.ref.Server = "s2"
	clear(visited)
	if matched, _ := MatchFileTreeSig(view, sig, visited); matched {
		t.Fatal("MatchFileTreeSig missed Ref.Server change")
	}
	leaf.ref.Server = "s1"
	leaf.ref.Session = "t2"
	clear(visited)
	if matched, _ := MatchFileTreeSig(view, sig, visited); matched {
		t.Fatal("MatchFileTreeSig missed Ref.Session change")
	}
	leaf.ref.Session = "t1"

	// Move leaf from dirA to dirB -> same nodes, different effective parentIdx -> must invalidate!
	dirA.children = nil
	dirB.children = []*testFileTreeNode{leaf}
	clear(visited)
	if matched, _ := MatchFileTreeSig(view, sig, visited); matched {
		t.Fatal("MatchFileTreeSig failed to detect parent restructuring")
	}

	// Cycle protection: dirA -> dirB -> dirA must terminate cleanly, and shrinking clears tail.
	dirA.children = []*testFileTreeNode{dirB, nil}
	dirB.children = []*testFileTreeNode{dirA, leaf}
	clear(visited)
	sigCycle, changedCycle := BuildFileTreeSigInto(view, sig, visited)
	if len(sigCycle) != 3 || changedCycle != 1 {
		t.Fatalf("cyclic BuildFileTreeSigInto = (len=%d, changed=%d)", len(sigCycle), changedCycle)
	}
	clear(visited)
	sigShrunk, _ := BuildFileTreeSigInto(&testFileTreeView{roots: []*testFileTreeNode{leaf}}, sigCycle, visited)
	if len(sigShrunk) != 1 {
		t.Fatalf("shrunk sig len = %d", len(sigShrunk))
	}
	clear(visited)
	sigEmpty, _ := BuildFileTreeSigInto(nil, sigShrunk, visited)
	if len(sigEmpty) != 0 {
		t.Fatalf("empty sig len = %d", len(sigEmpty))
	}
	if matched, _ := MatchFileTreeSig(nil, nil, visited); !matched {
		t.Fatal("empty roots and empty prev should match")
	}
}

func TestGitSummarySHAsAndTotals(t *testing.T) {
	if s := ResolveGitSyncSummary(GitSyncClean, "feat", "main", 2, 1); s.Kind != GitSyncSummaryClean {
		t.Fatalf("GitSyncClean = %+v", s)
	}
	if s := ResolveGitSyncSummary(GitSyncAheadBehind, "feat", "", -2, 3); s.Kind != GitSyncSummaryAheadBehind || s.Base != "feat" || s.Ahead != 0 || s.Behind != 3 {
		t.Fatalf("GitSyncAheadBehind fallback branch = %+v", s)
	}
	if s := ResolveGitSyncSummary(GitSyncAheadBehind, "", "", 1, 0); s.Base != "HEAD" {
		t.Fatalf("GitSyncAheadBehind fallback HEAD = %+v", s)
	}
	if s := ResolveGitSyncSummary(GitSyncAheadBehind, "", "", 0, 0); s.Kind != GitSyncSummaryClean {
		t.Fatalf("GitSyncAheadBehind zero counts = %+v", s)
	}
	if s := ResolveGitSyncSummary(GitSyncWarning, "feat", "main", 2, 0); s.Kind != GitSyncSummaryAheadBehind || s.Ahead != 2 {
		t.Fatalf("GitSyncWarning ahead = %+v", s)
	}
	if s := ResolveGitSyncSummary(GitSyncWarning, "feat", "", 0, 0); s.Kind != GitSyncSummaryClean {
		t.Fatalf("GitSyncWarning no base = %+v", s)
	}
	if s := ResolveGitSyncSummary(GitSyncConflict, "feat", "main", 0, 0); s.Kind != GitSyncSummaryEven || s.Base != "main" {
		t.Fatalf("GitSyncConflict even = %+v", s)
	}
	if s := ResolveGitSyncSummary(gitSyncEven, "feat", "main", 0, 0); s.Kind != GitSyncSummaryEven || s.Base != "main" {
		t.Fatalf("gitSyncEven with base = %+v", s)
	}
	if s := ResolveGitSyncSummary(gitSyncEven, "feat", "", 0, 0); s.Kind != GitSyncSummaryClean {
		t.Fatalf("gitSyncEven no base = %+v", s)
	}

	if got := ShortCommitSHA("abcdef1234567890", "short1"); got != "short1" {
		t.Fatalf("ShortCommitSHA explicit = %q", got)
	}
	if got := ShortCommitSHA("abc", ""); got != "abc" {
		t.Fatalf("ShortCommitSHA short = %q", got)
	}
	if got := ShortCommitSHA("abcdef1234567890", ""); got != "abcdef1" {
		t.Fatalf("ShortCommitSHA ASCII = %q", got)
	}
	if got := ShortCommitSHA("αβγδεζηθικ", ""); got != "αβγδεζη" {
		t.Fatalf("ShortCommitSHA UTF-8 = %q", got)
	}
	if got := CommitSubject("Fix bug", "abcdef1", ""); got != "Fix bug" {
		t.Fatalf("CommitSubject explicit = %q", got)
	}
	if got := CommitSubject("", "abcdef1234", ""); got != "abcdef1" {
		t.Fatalf("CommitSubject fallback SHA = %q", got)
	}
	if got := CommitSubject("", "", ""); got != "—" {
		t.Fatalf("CommitSubject empty = %q", got)
	}
	if got := ResolveGitCommitLimit(0, 0, true); got != 0 {
		t.Fatalf("ResolveGitCommitLimit zero = %d", got)
	}
	if got := ResolveGitCommitLimit(4, 0, false); got != 0 {
		t.Fatalf("ResolveGitCommitLimit small non-fit = %d", got)
	}
	if got := ResolveGitCommitLimit(10, 0, true); got != 0 {
		t.Fatalf("ResolveGitCommitLimit fit all = %d", got)
	}
	if got := ResolveGitCommitLimit(10, 0, false); got != GitCommitPreviewLimit {
		t.Fatalf("ResolveGitCommitLimit non-fit = %d", got)
	}
	if got := ResolveGitCommitLimit(10, 4, true); got != 4 {
		t.Fatalf("ResolveGitCommitLimit fit = %d", got)
	}
	commits := []string{"sha1", "sha2"}
	commitAt := func(i int) string { return commits[i] }
	if idx := FindGitCommitIndex(len(commits), "sha2", commitAt); idx != 1 {
		t.Fatalf("FindGitCommitIndex found = %d", idx)
	}
	if idx := FindGitCommitIndex(len(commits), "missing", commitAt); idx != -1 {
		t.Fatalf("FindGitCommitIndex missing = %d", idx)
	}
	if idx := FindGitCommitIndex(len(commits), "", commitAt); idx != -1 {
		t.Fatalf("FindGitCommitIndex empty = %d", idx)
	}

	seen := map[string]bool{}
	id1 := UniqueCommitItemID("abc", "", 0, seen)
	id2 := UniqueCommitItemID("abc", "", 1, seen)
	id3 := UniqueCommitItemID("", "", 2, seen)
	if id1 != "abc" || id2 != "abc#1" || id3 != "commit-2" {
		t.Fatalf("UniqueCommitItemID = (%q, %q, %q)", id1, id2, id3)
	}

	type menuAct struct{ label, id string }
	acts := []menuAct{
		{label: "", id: "blank"},
		{label: "Commit", id: "commit"},
		{label: "Push", id: "push"},
	}
	filtered := FilterGitMenuActionIndices(len(acts), "commit", func(i int) (string, string) {
		return acts[i].label, acts[i].id
	})
	if len(filtered) != 1 || acts[filtered[0]].id != "push" {
		t.Fatalf("FilterGitMenuActionIndices = %+v", filtered)
	}

	pairs := [][2]uint64{{10, 2}, {5, 8}}
	added, deleted := OverviewFileTotals(len(pairs), func(i int) (uint64, uint64) { return pairs[i][0], pairs[i][1] })
	if added != 15 || deleted != 10 {
		t.Fatalf("OverviewFileTotals = (%d, %d)", added, deleted)
	}
}

func TestChangesViewedStagedSiblingStaysUnviewedAfterPruneStale(t *testing.T) {
	// Case 1: unstaged side marked viewed, then disappears leaving only staged sibling.
	var tracker ChangesReviewTracker
	var viewedRevs map[string]string
	tracker.SetFileViewed(&viewedRevs, "a.go", "", false, true)
	if tracker.IsFileViewed(viewedRevs, "a.go", "", true) {
		t.Fatal("staged sibling should start unviewed")
	}
	liveDisplay := map[ChangeEntryKey]bool{{Path: "a.go", Staged: false}: true}
	liveEntry := map[ChangeEntryKey]bool{{Path: "a.go", Staged: true}: true}
	tracker.PruneStale(liveDisplay, liveEntry)
	if tracker.IsFileViewed(viewedRevs, "a.go", "", true) {
		t.Fatalf("unviewed staged sibling flipped to viewed after unstaged side pruned (viewedRevs=%v)", viewedRevs)
	}
	if tracker.WasEntryViewedForToken(viewedRevs, "a.go", true, ChangesEmptyRevisionSentinel) {
		t.Fatal("WasEntryViewedForToken flipped staged sibling to viewed after prune")
	}
	// Explicit mark on staged sibling still works.
	tracker.SetFileViewed(&viewedRevs, "a.go", "", true, true)
	if !tracker.IsFileViewed(viewedRevs, "a.go", "", true) {
		t.Fatal("explicit SetFileViewed on staged sibling failed after prune")
	}

	// Case 2: transient empty snapshot PruneStale(nil, nil) must not flip unviewed opposite side.
	var t2 ChangesReviewTracker
	var revs2 map[string]string
	t2.SetFileViewed(&revs2, "b.go", "rev1", false, true)
	t2.PruneStale(nil, nil)
	if t2.IsFileViewed(revs2, "b.go", "rev1", true) {
		t.Fatal("unviewed staged sibling flipped to viewed after transient empty snapshot")
	}
	if !t2.IsFileViewed(revs2, "b.go", "rev1", false) {
		t.Fatal("previously viewed unstaged side lost persistent viewed state after empty snapshot")
	}
	if t2.IsFileViewed(nil, "b.go", "rev1", false) {
		t.Fatal("nil host viewedRevisions should not report viewed after empty snapshot")
	}

	// Case 3: empty snapshot -> restore only unstaged -> restore both sides keeps 1/2.
	t.Run("empty_then_unstaged_then_both", func(t *testing.T) {
		var t3 ChangesReviewTracker
		var revs3 map[string]string
		t3.SetFileViewed(&revs3, "seq1.go", "rev1", false, true)
		t3.PruneStale(nil, nil)
		onlyUnstaged := map[ChangeEntryKey]bool{{Path: "seq1.go", Staged: false}: true}
		t3.PruneStale(onlyUnstaged, onlyUnstaged)
		bothLive := map[ChangeEntryKey]bool{
			{Path: "seq1.go", Staged: false}: true,
			{Path: "seq1.go", Staged: true}:  true,
		}
		t3.PruneStale(bothLive, bothLive)
		if !t3.IsFileViewed(revs3, "seq1.go", "rev1", false) || t3.IsFileViewed(revs3, "seq1.go", "rev1", true) {
			t.Fatalf("after empty -> unstaged -> both: unstaged=%v staged=%v, want true/false",
				t3.IsFileViewed(revs3, "seq1.go", "rev1", false), t3.IsFileViewed(revs3, "seq1.go", "rev1", true))
		}
		if got := t3.ReviewedCount(revs3, 2, func(i int) (string, string, bool) {
			return "seq1.go", "rev1", i == 1
		}); got != 1 {
			t.Fatalf("ReviewedCount after empty -> unstaged -> both = %d, want 1", got)
		}
		if t3.IsFileViewed(nil, "seq1.go", "rev1", false) {
			t.Fatal("nil host viewedRevisions should stay false")
		}
		// Once both sides leave a non-empty snapshot, the path-scoped block is pruned.
		otherOnly := map[ChangeEntryKey]bool{{Path: "other.go", Staged: false}: true}
		t3.PruneStale(otherOnly, otherOnly)
		if len(t3.viewedEntries) != 0 {
			t.Fatalf("viewedEntries not pruned after both sides departed: %v", t3.viewedEntries)
		}
	})

	// Case 4: empty snapshot -> restore both sides -> mark staged viewed yields 2/2 (including empty rev).
	t.Run("empty_then_both_then_mark_staged", func(t *testing.T) {
		for _, rev := range []string{"rev1", ""} {
			var t4 ChangesReviewTracker
			var revs4 map[string]string
			t4.SetFileViewed(&revs4, "seq2.go", rev, false, true)
			t4.PruneStale(nil, nil)
			bothSeq2 := map[ChangeEntryKey]bool{
				{Path: "seq2.go", Staged: false}: true,
				{Path: "seq2.go", Staged: true}:  true,
			}
			t4.PruneStale(bothSeq2, bothSeq2)
			// Unmarking the already-unviewed staged side must preserve unstaged viewed state.
			t4.SetFileViewed(&revs4, "seq2.go", rev, true, false)
			if !t4.IsFileViewed(revs4, "seq2.go", rev, false) || t4.IsFileViewed(revs4, "seq2.go", rev, true) {
				t.Fatalf("rev=%q unmarking unviewed staged altered state: unstaged=%v staged=%v",
					rev, t4.IsFileViewed(revs4, "seq2.go", rev, false), t4.IsFileViewed(revs4, "seq2.go", rev, true))
			}
			// Marking staged viewed after restoring both sides yields 2/2.
			var t5 ChangesReviewTracker
			var revs5 map[string]string
			t5.SetFileViewed(&revs5, "seq2.go", rev, false, true)
			t5.PruneStale(nil, nil)
			t5.PruneStale(bothSeq2, bothSeq2)
			t5.SetFileViewed(&revs5, "seq2.go", rev, true, true)
			if !t5.IsFileViewed(revs5, "seq2.go", rev, false) || !t5.IsFileViewed(revs5, "seq2.go", rev, true) {
				t.Fatalf("rev=%q marking staged viewed after empty snapshot dropped unstaged: unstaged=%v staged=%v",
					rev, t5.IsFileViewed(revs5, "seq2.go", rev, false), t5.IsFileViewed(revs5, "seq2.go", rev, true))
			}
			if got := t5.ReviewedCount(revs5, 2, func(i int) (string, string, bool) {
				return "seq2.go", rev, i == 1
			}); got != 2 {
				t.Fatalf("rev=%q ReviewedCount = %d, want 2", rev, got)
			}
		}
	})
}

func TestFileTreeSigHandlesNilAndDirtyVisitedMap(t *testing.T) {
	root := &testFileTreeNode{
		id:   "src",
		path: "src",
		dir:  true,
		children: []*testFileTreeNode{
			{id: "a", path: "src/a.go", modified: true},
		},
	}
	view := &testFileTreeView{roots: []*testFileTreeNode{root}}

	// Nil visited map must not panic.
	sigs, changed := BuildFileTreeSigInto(view, nil, nil)
	if len(sigs) != 2 || changed != 1 {
		t.Fatalf("BuildFileTreeSigInto(nil visited) = (%d, %d), want (2, 1)", len(sigs), changed)
	}
	if matched, ch := MatchFileTreeSig(view, sigs, nil); !matched || ch != 1 {
		t.Fatalf("MatchFileTreeSig(nil visited) = (%v, %d), want (true, 1)", matched, ch)
	}

	// Dirty visited map passed by caller must be cleared rather than skipping nodes.
	dirty := map[any]struct{}{root: {}}
	sigs2, changed2 := BuildFileTreeSigInto(view, nil, dirty)
	if len(sigs2) != 2 || changed2 != 1 {
		t.Fatalf("BuildFileTreeSigInto(dirty visited) = (%d, %d), want (2, 1)", len(sigs2), changed2)
	}
	dirty2 := map[any]struct{}{root: {}}
	if matched, ch := MatchFileTreeSig(view, sigs2, dirty2); !matched || ch != 1 {
		t.Fatalf("MatchFileTreeSig(dirty visited) = (%v, %d), want (true, 1)", matched, ch)
	}
}

func TestRevisionPickerValuesSeparateAnonymousAndExplicitIDs(t *testing.T) {
	anonymous := RevisionSelectID("", 1)
	for _, id := range []string{"2", "id:2", "index:2"} {
		if RevisionSelectID(id, 0) == anonymous {
			t.Fatalf("explicit ID %q masks anonymous revision", id)
		}
	}
}

func TestSelectAnonymousRevisionWithNumericSibling(t *testing.T) {
	ids := []string{"2", "", "id:2"}
	idAt := func(i int) string { return ids[i] }
	versions := map[string]string{"doc": "2"}
	var selection RevisionSelection
	choose := func(index int, want string) {
		t.Helper()
		key := RevisionSelectID(ids[index], index)
		id, changed := selection.Select(&versions, "doc", key, len(ids), idAt)
		if !changed || id != want || versions["doc"] != want {
			t.Fatalf("selection %d reported %q, changed=%t, stored %v", index, id, changed, versions)
		}
		active, latest, ok := selection.Active("doc", len(ids), idAt, versions)
		if !ok || active != index || latest != (index == len(ids)-1) {
			t.Fatalf("selection %d resolved to %d", index, active)
		}
	}
	choose(1, "")
	choose(0, "2")
	choose(2, "id:2")
	choose(1, "")
	delete(versions, "doc")
	if idx, latest, _ := selection.Active("doc", len(ids), idAt, versions); idx != 2 || !latest {
		t.Fatalf("host clear left anonymous selection at %d", idx)
	}
	ids[0] = "named"
	choose(1, "2")
}

func TestAnonymousRevisionFollowsHostSelection(t *testing.T) {
	ids := []string{"2", "", "v3"}
	idAt := func(i int) string { return ids[i] }
	for _, remove := range []bool{false, true} {
		var selection RevisionSelection
		var versions map[string]string
		selection.Select(&versions, "doc", RevisionSelectID("", 1), len(ids), idAt)
		if idx, _, _ := selection.Active("doc", len(ids), idAt, versions); idx != 1 {
			t.Fatalf("anonymous revision not selected: got %d", idx)
		}
		if remove {
			delete(versions, "doc")
		} else {
			versions["doc"] = "v3"
		}
		checkLatest := func(step string) {
			t.Helper()
			if idx, latest, ok := selection.Active("doc", len(ids), idAt, versions); !ok || idx != 2 || !latest {
				t.Errorf("delete=%t after %s: got revision %d, want latest", remove, step, idx)
			}
		}
		checkLatest("host update")
		versions["doc"] = ""
		checkLatest("empty value")
	}
}

func TestRevisionSelectionRejectsInvalidKeys(t *testing.T) {
	var selection RevisionSelection
	var versions map[string]string
	idAt := func(i int) string { return []string{"2", ""}[i] }
	for _, tc := range []struct{ artifact, key string }{{"", "2"}, {"doc", "id:"}} {
		if _, changed := selection.Select(&versions, tc.artifact, tc.key, 2, idAt); changed || len(versions) != 0 || len(selection.anonymous) != 0 {
			t.Errorf("invalid selection %+v changed state", tc)
		}
	}
}
