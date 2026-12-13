package threadcore_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
)

type testFileTreeNode struct {
	id       string
	path     string
	ref      threadcore.FileTreeRef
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

func (v *testFileTreeView) Sig(node any, parentIdx int) threadcore.FileTreeSig {
	n := node.(*testFileTreeNode)
	return threadcore.FileTreeSig{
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
	if got := threadcore.RevisionToken(""); got != threadcore.ChangesEmptyRevisionSentinel {
		t.Fatalf("RevisionToken(\"\") = %q", got)
	}
	if got := threadcore.RevisionToken("r1"); got != "r1" {
		t.Fatalf("RevisionToken(r1) = %q", got)
	}

	// Diff key omits body strings when revision is non-empty, includes when empty.
	dkRev := threadcore.MakeChangesDiffKey("a.go", "r1", "go", false, "old", "new")
	if dkRev.OldText != "" || dkRev.NewText != "" || dkRev.OldLen != 3 || dkRev.NewLen != 3 {
		t.Fatalf("unexpected rev diffKey: %+v", dkRev)
	}
	dkNoRev := threadcore.MakeChangesDiffKey("a.go", "", "go", false, "old", "new")
	if dkNoRev.OldText != "old" || dkNoRev.NewText != "new" {
		t.Fatalf("unexpected no-rev diffKey: %+v", dkNoRev)
	}
	if !dkRev.ContentChanged(threadcore.MakeChangesDiffKey("a.go", "r2", "go", false, "old", "new")) {
		t.Fatal("expected ContentChanged on revision update")
	}

	// Element key collision immunity for staged duplicate vs regular path.
	kRegular := threadcore.ChangeEntryKey{Path: "1:s:pkg/a.go", Staged: false}
	kStaged := threadcore.ChangeEntryKey{Path: "pkg/a.go", Staged: true}
	if threadcore.ChangeFileElementKey(kRegular) == threadcore.ChangeFileElementKey(kStaged) {
		t.Fatal("element keys collided between regular path and staged path")
	}

	// Independent staged/unstaged viewed state + revision regression re-expand.
	var tracker threadcore.ChangesReviewTracker
	var viewedRevs map[string]string
	var expanded map[string]bool

	// Empty path must be ignored.
	tracker.SetViewed(&viewedRevs, "", "r1", true)
	tracker.SetFileViewed(&viewedRevs, "", "r1", true, true)
	tracker.SetExpanded(&expanded, "", true)
	if threadcore.IsViewed(viewedRevs, "", "r1") || threadcore.IsExpanded(expanded, "") {
		t.Fatal("empty path must never store state")
	}

	files := []threadcore.ChangeFileMeta{
		{Path: "pkg/shared.go", Revision: "rs1", Staged: true, OldText: "a\n", NewText: "b\n"},
		{Path: "pkg/shared.go", Revision: "ru1", Staged: false, OldText: "b\n", NewText: "c\n"},
		{Path: "go.sum", Revision: "rsum1", Staged: false, OldText: "x\n", NewText: "y\n"},
		{Path: "big.go", Revision: "rbig1", Staged: false, LineCountHint: 800},
	}
	dups := threadcore.DuplicateStagedPaths(len(files), true, func(i int) (string, bool) { return files[i].Path, files[i].Staged })
	if !dups["pkg/shared.go"] || len(dups) != 1 {
		t.Fatalf("DuplicateStagedPaths = %+v", dups)
	}

	// Mark only staged copy viewed and auto-collapse it.
	tracker.SetFileViewed(&viewedRevs, "pkg/shared.go", "rs1", true, true)
	stagedKey := threadcore.ChangeEntryKeyOf("pkg/shared.go", true, true, dups)
	unstagedKey := threadcore.ChangeEntryKeyOf("pkg/shared.go", false, true, dups)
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
	metaAt := func(i int) threadcore.ChangeFileMeta { return files[i] }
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
	if tracker.ResolveEntryExpanded(expanded, threadcore.ChangeEntryKey{Path: "go.sum"}) {
		t.Fatal("noise file must not auto-expand")
	}
	if tracker.ResolveEntryExpanded(expanded, threadcore.ChangeEntryKey{Path: "big.go"}) {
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
	if !threadcore.IsExpanded(expanded, "pkg/shared.go") || !tracker.ResolveEntryExpanded(expanded, stagedKey) {
		t.Fatal("SetExpanded should apply to path and clear staged override")
	}

	// Large-file threshold caching and byte-size/line-count rules.
	longText := strings.Repeat("line\n", 505)
	if !tracker.IsEntryLarge(threadcore.ChangeEntryKey{Path: "long.go"}, "r1", 0, 0, "", longText) {
		t.Fatal("505 lines must be classified large")
	}
	// Cached hit.
	if !tracker.IsEntryLarge(threadcore.ChangeEntryKey{Path: "long.go"}, "r1", 0, 0, "", longText) {
		t.Fatal("cached large result mismatch")
	}
	if tracker.IsEntryLarge(threadcore.ChangeEntryKey{Path: "small.go"}, "r1", 10, 50, "", "") {
		t.Fatal("small file hint must not be classified large")
	}
	if !tracker.IsEntryLarge(threadcore.ChangeEntryKey{Path: "huge.bin"}, "r1", 10, threadcore.ChangesLargeFileBytes+1, "", "") {
		t.Fatal("byte size > 128KiB must be classified large")
	}
	if threadcore.CountTextLines("") != 0 || threadcore.CountTextLines("a\nb") != 2 {
		t.Fatal("CountTextLines edge cases failed")
	}
	// Empty-revision same-length updates crossing the large-file line threshold
	// must bypass the line-count cache in both directions.
	sameLenSmall := strings.Repeat("a", 600)
	sameLenLarge := strings.Repeat("\n", 600)
	noRevKey := threadcore.ChangeEntryKey{Path: "norev.txt"}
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
	if got := (*threadcore.ChangesReviewTracker)(nil).ReviewedCount(nil, 2, countFn); got != 0 {
		t.Fatalf("nil tracker/map ReviewedCount = %d", got)
	}

	// PruneStale removes stale private overrides (viewedEntries & expandedStaged)
	// while keeping standalone staged viewedEntries and caller ViewedRevisions intact.
	standaloneStaged := threadcore.ChangeEntryKey{Path: "only_staged.go", Staged: true}
	standaloneDisplay := threadcore.ChangeEntryKey{Path: "only_staged.go", Staged: false}
	tracker.SetFileViewed(&viewedRevs, "only_staged.go", "revS", true, true)
	tracker.SetFileViewed(&viewedRevs, "stale_entry.go", "revX", false, true)
	tracker.SetEntryExpanded(&expanded, threadcore.ChangeEntryKey{Path: "stale_staged.go", Staged: true}, true, false)
	tracker.SetEntryExpanded(&expanded, threadcore.ChangeEntryKey{Path: "stale.go"}, false, true)
	tracker.PruneStale(
		map[threadcore.ChangeEntryKey]bool{stagedKey: true, standaloneDisplay: true},
		map[threadcore.ChangeEntryKey]bool{stagedKey: true, standaloneStaged: true},
	)
	if !tracker.IsFileViewed(viewedRevs, "only_staged.go", "revS", true) {
		t.Fatal("PruneStale dropped standalone staged file from viewedEntries")
	}
	if tracker.IsFileViewed(nil, "stale_entry.go", "revX", false) {
		t.Fatal("PruneStale retained stale_entry.go in private viewedEntries")
	}
	if !threadcore.IsViewed(viewedRevs, "stale_entry.go", "revX") {
		t.Fatal("PruneStale should preserve caller-owned persistent ViewedRevisions")
	}
	if tracker.ResolveEntryExpanded(nil, threadcore.ChangeEntryKey{Path: "stale_staged.go", Staged: true}) {
		t.Fatal("PruneStale retained stale_staged.go in private expandedStaged")
	}
	tracker.PruneStale(nil, nil)
	if tracker.IsFileViewed(nil, "only_staged.go", "revS", true) {
		t.Fatal("PruneStale(nil, nil) did not clear private viewedEntries")
	}

	// EvictCollapsedPool evicts oldest entries first until cap (small & large batches).
	pool := []threadcore.DiffPoolEntryMeta{
		{Key: threadcore.ChangeEntryKey{Path: "a"}, LastUsed: 5},
		{Key: threadcore.ChangeEntryKey{Path: "b"}, LastUsed: 1},
		{Key: threadcore.ChangeEntryKey{Path: "c"}, LastUsed: 3},
		{Key: threadcore.ChangeEntryKey{Path: "d"}, LastUsed: 2},
	}
	var evicted []string
	threadcore.EvictCollapsedPool(pool, 2, func(k threadcore.ChangeEntryKey) { evicted = append(evicted, k.Path) })
	slices.Sort(evicted)
	if !slices.Equal(evicted, []string{"b", "d"}) {
		t.Fatalf("evicted = %v, want [b d]", evicted)
	}
	// Large batch (2000 -> 8) keeps exact 8 newest entries in linear time.
	bigPool := make([]threadcore.DiffPoolEntryMeta, 2000)
	for i := range bigPool {
		bigPool[i] = threadcore.DiffPoolEntryMeta{
			Key:      threadcore.ChangeEntryKey{Path: strconv.Itoa(i)},
			LastUsed: uint64((i*7919)%2000) + 1,
		}
	}
	evictedMap := make(map[string]bool, 1992)
	threadcore.EvictCollapsedPool(bigPool, 8, func(k threadcore.ChangeEntryKey) { evictedMap[k.Path] = true })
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
	medPool := make([]threadcore.DiffPoolEntryMeta, 80)
	for i := range medPool {
		medPool[i] = threadcore.DiffPoolEntryMeta{
			Key:      threadcore.ChangeEntryKey{Path: strconv.Itoa(i)},
			LastUsed: uint64(80 - i),
		}
	}
	var medEvicted int
	threadcore.EvictCollapsedPool(medPool, 40, func(threadcore.ChangeEntryKey) { medEvicted++ })
	if medEvicted != 40 {
		t.Fatalf("med pool evicted %d, want 40", medEvicted)
	}
	// Negative maxCap clamps to 0.
	evicted = nil
	threadcore.EvictCollapsedPool([]threadcore.DiffPoolEntryMeta{{Key: threadcore.ChangeEntryKey{Path: "x"}, LastUsed: 1}}, -1, func(k threadcore.ChangeEntryKey) { evicted = append(evicted, k.Path) })
	if !slices.Equal(evicted, []string{"x"}) {
		t.Fatalf("negative cap eviction = %v", evicted)
	}
}

func TestChangesScopesFilteringNoiseAndNotes(t *testing.T) {
	if got := threadcore.ActiveChangeScope(threadcore.ChangeScope(""), nil); got != threadcore.ChangeScopeUncommitted {
		t.Fatalf("default active scope = %q", got)
	}
	if got := threadcore.ActiveChangeScope(threadcore.ChangeScope(""), []threadcore.ChangeScope{threadcore.ChangeScopeTurn}); got != threadcore.ChangeScopeTurn {
		t.Fatalf("options fallback scope = %q", got)
	}
	if got := threadcore.ActiveChangeScope(threadcore.ChangeScopeBranch, nil); got != threadcore.ChangeScopeBranch {
		t.Fatalf("explicit scope = %q", got)
	}
	if allScopes, defActive := threadcore.ResolveChangeScopes(threadcore.ChangeScope(""), nil); len(allScopes) != 4 || defActive != threadcore.ChangeScopeUncommitted {
		t.Fatalf("default ResolveChangeScopes = (%v, %q)", allScopes, defActive)
	}
	// All noise filenames and suffixes (including Unicode case folding like Kelvin sign U+212A).
	for _, nf := range []string{"go.sum", "bun.lock", "yarn.lock", "yarn.loc\u212a", "bun.lockb", "Cargo.lock", "poetry.lock", "Gemfile.lock", "composer.lock", "pnpm-lock.yaml", "package-lock.json", "foo_gen.go", "bar.gen.go", "app.min.js", "café.MIN.JS", "bundle\u212a.min.css"} {
		if !threadcore.IsNoiseChangeName(nf, false) {
			t.Errorf("expected %q to be noise", nf)
		}
	}
	if threadcore.IsNoiseChangeName("", false) || threadcore.IsNoiseChangeName("main.go", false) {
		t.Error("non-noise misclassified")
	}
	scopes, active := threadcore.ResolveChangeScopes(threadcore.ChangeScopeCommit, []threadcore.ChangeScope{threadcore.ChangeScopeUncommitted, "", threadcore.ChangeScopeUncommitted})
	if active != threadcore.ChangeScopeCommit || !slices.Equal(scopes, []threadcore.ChangeScope{threadcore.ChangeScopeUncommitted, threadcore.ChangeScopeCommit}) {
		t.Fatalf("ResolveChangeScopes = (%v, %q)", scopes, active)
	}

	raw := []threadcore.ChangeFileMeta{
		{Path: "", Staged: false},
		{Path: "pkg/a.go", Staged: false, Added: 10, Deleted: 2},
		{Path: "pkg/a.go", Staged: false, Added: 99}, // duplicate dropped
		{Path: "pkg/a.go", Staged: true, Added: 1},
		{Path: "pkg/a_test.go", IsTest: true, Staged: false},
		{Path: "api/types.pb.go", Staged: false},
		{Path: "assets/app.min.css", Staged: false},
		{Path: "bin/icon.png", Kind: threadcore.ChangeFileBinary},
	}
	rawKeyAt := func(i int) (string, bool) { return raw[i].Path, raw[i].Staged }
	dedupIdx, clean := threadcore.DedupeChangeFileIndices(len(raw), true, rawKeyAt)
	if clean || len(dedupIdx) != 6 {
		t.Fatalf("deduped len = %d (clean=%v), want 6", len(dedupIdx), clean)
	}
	deduped := make([]threadcore.ChangeFileMeta, len(dedupIdx))
	for i, idx := range dedupIdx {
		deduped[i] = raw[idx]
	}
	dedupKeyAt := func(i int) (string, bool) { return deduped[i].Path, deduped[i].Staged }
	// Already-clean slice signals clean=true without allocating an index list.
	cleanIdx, isClean := threadcore.DedupeChangeFileIndices(len(deduped), true, dedupKeyAt)
	if !isClean || cleanIdx != nil {
		t.Fatalf("clean slice should return (nil, true), got (%v, %v)", cleanIdx, isClean)
	}

	filteredIdx, allMatched := threadcore.FilterChangeFileIndices(len(deduped), true, "pkg/", func(i int) (string, bool) {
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
	normal, noise, unsplit := threadcore.SplitNoiseChangeFileIndices(len(deduped), true, func(i int) (string, string, bool) {
		return deduped[i].Path, baseOf(deduped[i].Path), deduped[i].IsGenerated
	})
	if unsplit || len(noise) != 2 || len(normal) != 4 {
		t.Fatalf("SplitNoiseChangeFileIndices normal=%d noise=%d unsplit=%v", len(normal), len(noise), unsplit)
	}
	staged, unstaged := threadcore.PartitionChangeFileIndices(len(deduped), dedupKeyAt)
	if len(staged) != 1 || len(unstaged) != 5 {
		t.Fatalf("PartitionChangeFileIndices staged=%d unstaged=%d", len(staged), len(unstaged))
	}
	if idx := threadcore.FindChangeFileIndex(len(deduped), "pkg/a.go", true, true, dedupKeyAt); idx != 1 {
		t.Fatalf("FindChangeFileIndex staged = %d, want 1", idx)
	}
	if idx := threadcore.FindChangeFileIndex(len(deduped), "missing.go", false, false, dedupKeyAt); idx != -1 {
		t.Fatalf("FindChangeFileIndex missing = %d, want -1", idx)
	}
	if idx := threadcore.FindChangeFileIndex(len(deduped), "pkg/a_test.go", true, true, dedupKeyAt); idx != 2 {
		t.Fatalf("FindChangeFileIndex fallback unstaged = %d, want 2", idx)
	}
	if noSep, noNoise, isUnsplit := threadcore.SplitNoiseChangeFileIndices(len(deduped), false, func(i int) (string, string, bool) {
		return deduped[i].Path, baseOf(deduped[i].Path), deduped[i].IsGenerated
	}); !isUnsplit || noSep != nil || noNoise != nil {
		t.Fatal("SplitNoiseChangeFileIndices(false) should signal unsplit without allocating")
	}
	if got := threadcore.StepNoteIndex(0, 0, 1); got != 0 {
		t.Fatalf("StepNoteIndex empty = %d", got)
	}
	if got := threadcore.FormatReviewNotes(0, func(int) (string, int, int, string) { return "", 0, 0, "" }); got != "" {
		t.Fatalf("empty FormatReviewNotes = %q", got)
	}

	// ChangesFilesMatchSnapshot + ComputeDiffStatsExtremes.
	sigAt := func(i int) threadcore.ChangesTreeSig {
		f := deduped[i]
		return threadcore.ChangesTreeSig{Path: f.Path, Kind: f.Kind, Added: f.Added, Deleted: f.Deleted}
	}
	snap := make([]threadcore.ChangesTreeSig, len(deduped))
	for i := range deduped {
		snap[i] = sigAt(i)
	}
	if !threadcore.ChangesFilesMatchSnapshot(snap, len(deduped), sigAt) {
		t.Fatal("expected snapshot match")
	}
	ext := threadcore.ComputeDiffStatsExtremes(len(deduped), func(i int) (string, threadcore.ChangeFileKind, uint64, uint64) {
		f := deduped[i]
		return f.Path, f.Kind, f.Added, f.Deleted
	})
	if !ext.HasBinary || !ext.HasBoth || ext.BestBothA != 10 || ext.BestBothD != 2 || !ext.HasOnlyA || ext.MaxOnlyA != 1 {
		t.Fatalf("ComputeDiffStatsExtremes = %+v", ext)
	}

	// Notes helpers.
	if got := threadcore.ClampNoteIndex(-3, 5); got != 0 {
		t.Fatalf("ClampNoteIndex(-3, 5) = %d", got)
	}
	if got := threadcore.ClampNoteIndex(9, 5); got != 4 {
		t.Fatalf("ClampNoteIndex(9, 5) = %d", got)
	}
	if got := threadcore.StepNoteIndex(0, 3, -1); got != 2 {
		t.Fatalf("StepNoteIndex wrap backward = %d, want 2", got)
	}
	if lo, hi := threadcore.NormalizeLineRange(10, -2); lo != 0 || hi != 10 {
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
	formatted := threadcore.FormatReviewNotes(len(notes), func(i int) (string, int, int, string) {
		n := notes[i]
		return n.path, n.line, n.endLine, n.body
	})
	wantFormatted := "pkg/a.go:10-14: Check bounds\npkg/a.go:3: Rename var\nGeneral comment"
	if formatted != wantFormatted {
		t.Fatalf("FormatReviewNotes = %q, want %q", formatted, wantFormatted)
	}
	dups := threadcore.DuplicateStagedPaths(len(deduped), true, dedupKeyAt)
	indexed := threadcore.IndexReviewNoteIndicesByKey(len(deduped), len(notes), true, dups, dedupKeyAt, func(i int) (string, *bool) {
		return notes[i].path, notes[i].staged
	})
	if len(indexed[threadcore.ChangeEntryKey{Path: "pkg/a.go", Staged: true}]) != 2 ||
		len(indexed[threadcore.ChangeEntryKey{Path: "pkg/a.go", Staged: false}]) != 1 {
		t.Fatalf("IndexReviewNoteIndicesByKey mismatch: %+v", indexed)
	}
}

func TestArtifactsResolutionDedupSortingFilteringAndTruncation(t *testing.T) {
	if idx, ok := threadcore.LatestRevisionIndex(0); ok || idx != -1 {
		t.Fatalf("LatestRevisionIndex(0) = (%d, %v)", idx, ok)
	}
	if idx, ok := threadcore.LatestRevisionIndex(3); !ok || idx != 2 {
		t.Fatalf("LatestRevisionIndex(3) = (%d, %v)", idx, ok)
	}
	if got := threadcore.NormalizeArtifactKind("invalid"); got != threadcore.ArtifactKindOther {
		t.Fatalf("NormalizeArtifactKind invalid = %q", got)
	}
	if got := threadcore.VersionTag("V2", 0); got != "v2" {
		t.Fatalf("VersionTag(V2) = %q", got)
	}
	if got := threadcore.VersionTag("   ", 2); got != "v3" {
		t.Fatalf("VersionTag blank = %q", got)
	}
	if got := threadcore.RevisionSelectID("", 4); got != "5" {
		t.Fatalf("RevisionSelectID blank = %q", got)
	}

	// ActiveRevisionIndex: selected match, fallback on stale, empty artifactID does not read SelectedVersions[""].
	revs := []string{"1", "2"}
	idAt := func(i int) string { return revs[i] }
	if idx, latest, ok := threadcore.ActiveRevisionIndex("doc-1", len(revs), idAt, map[string]string{"doc-1": "1"}); !ok || idx != 0 || latest {
		t.Fatalf("ActiveRevisionIndex(1) = (%d, %v, %v)", idx, latest, ok)
	}
	if idx, latest, ok := threadcore.ActiveRevisionIndex("doc-1", len(revs), idAt, map[string]string{"doc-1": "stale"}); !ok || idx != 1 || !latest {
		t.Fatalf("ActiveRevisionIndex(stale) = (%d, %v, %v)", idx, latest, ok)
	}
	if idx, latest, ok := threadcore.ActiveRevisionIndex("", len(revs), idAt, map[string]string{"": "1"}); !ok || idx != 1 || !latest {
		t.Fatalf("empty artifactID must not share SelectedVersions[\"\"], got (%d, %v, %v)", idx, latest, ok)
	}
	if _, _, ok := threadcore.ActiveRevisionIndex("doc-1", 0, idAt, nil); ok {
		t.Fatal("empty revisions should return ok=false")
	}
	if ver := threadcore.ResolveSelectedVersionID("doc-1", len(revs), idAt, map[string]string{"doc-1": "1"}); ver != "1" {
		t.Fatalf("ResolveSelectedVersionID = %q", ver)
	}
	if ver := threadcore.ResolveSelectedVersionID("doc-1", len(revs), idAt, map[string]string{"doc-1": "gone"}); ver != "2" {
		t.Fatalf("ResolveSelectedVersionID stale = %q, want 2", ver)
	}

	type testArt struct {
		id      string
		title   string
		kind    threadcore.ArtifactKind
		agent   string
		updated time.Time
		sibs    []string
	}
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	items := []testArt{
		{id: "a", title: "Old A", kind: threadcore.ArtifactKindDoc, updated: now.Add(-10 * time.Minute), sibs: []string{"b", "a", "b", "missing"}},
		{id: "a", title: "New A", kind: threadcore.ArtifactKindDoc, updated: now.Add(-2 * time.Minute), sibs: []string{"b", "a", "b"}},
		{id: "b", title: "Data B", kind: threadcore.ArtifactKindData, agent: "Runner", updated: now.Add(-1 * time.Minute)},
		{id: "", title: "Anon", kind: threadcore.ArtifactKindOther},
	}
	artIDAt := func(i int) string { return items[i].id }
	updAt := func(i int) time.Time { return items[i].updated }
	sibsAt := func(i int) []string { return items[i].sibs }

	orderedIdx, byID := threadcore.PrepareArtifacts(len(items), artIDAt, updAt)
	if len(orderedIdx) != 3 || items[orderedIdx[0]].id != "b" || items[orderedIdx[1]].title != "New A" || items[orderedIdx[2]].id != "" {
		t.Fatalf("PrepareArtifacts order = %+v", orderedIdx)
	}
	if _, hasEmpty := byID[""]; hasEmpty {
		t.Fatal("empty ID must not enter byID")
	}

	selIdx, sibMap, ok := threadcore.ResolveArtifactWithSiblings(len(items), "a", artIDAt, sibsAt, updAt)
	if !ok || items[selIdx].title != "New A" || len(sibMap) != 2 {
		t.Fatalf("ResolveArtifactWithSiblings = (%d, %+v, %v)", selIdx, sibMap, ok)
	}
	sibIDs := threadcore.ResolveSiblingIDs(items[selIdx].id, items[selIdx].sibs, func(id string) bool {
		_, exists := sibMap[id]
		return exists
	})
	if len(sibIDs) != 1 || sibIDs[0] != "b" {
		t.Fatalf("ResolveSiblingIDs = %+v", sibIDs)
	}

	filteredIdx, allArtMatched := threadcore.FilterArtifactIndices(
		len(orderedIdx),
		threadcore.ArtifactKindData,
		"runner",
		func(i int) threadcore.ArtifactKind { return items[orderedIdx[i]].kind },
		func(i int, needle string) bool {
			a := items[orderedIdx[i]]
			return threadcore.ArtifactMatchesQuery(a.title, a.agent, "", "Current", needle, 0, nil)
		},
	)
	if allArtMatched || len(filteredIdx) != 1 || items[orderedIdx[filteredIdx[0]]].id != "b" {
		t.Fatalf("FilterArtifactIndices = (%+v, %v)", filteredIdx, allArtMatched)
	}
	// No-op FilterArtifactIndices signals allMatched=true without allocating.
	if same, all := threadcore.FilterArtifactIndices(len(orderedIdx), "", "  ", func(i int) threadcore.ArtifactKind { return items[orderedIdx[i]].kind }, nil); !all || same != nil {
		t.Fatalf("empty FilterArtifactIndices = (%v, %v), want (nil, true)", same, all)
	}
	// ArtifactMatchesQuery across CurrentSession fallback, TurnExcerpt, and revision Path/Summary/Language.
	if !threadcore.ArtifactMatchesQuery("Title", "", "", "Current Session", "current", 0, nil) {
		t.Fatal("ArtifactMatchesQuery currentSession fallback failed")
	}
	if !threadcore.ArtifactMatchesQuery("Title", "Bot", "Turn excerpt text", "Current", "excerpt", 0, nil) {
		t.Fatal("ArtifactMatchesQuery turnExcerpt failed")
	}
	if !threadcore.ArtifactMatchesQuery("Title", "Bot", "", "Current", "golang", 1, func(int) (string, string, string) { return "a.go", "summary", "golang" }) {
		t.Fatal("ArtifactMatchesQuery revision language failed")
	}
	if threadcore.ArtifactMatchesQuery("Title", "Bot", "", "Current", "absent", 1, func(int) (string, string, string) { return "a.go", "summary", "go" }) {
		t.Fatal("ArtifactMatchesQuery false positive")
	}

	// UTF-8 safe preview truncation + short/default cap.
	if got := threadcore.TruncatePreviewContent("short", 0); got != "short" {
		t.Fatalf("short TruncatePreviewContent = %q", got)
	}
	multiByte := strings.Repeat("界", 10) // 30 bytes, 3 bytes per rune
	trunc := threadcore.TruncatePreviewContent(multiByte, 10)
	if trunc != "界界界\n…" {
		t.Fatalf("TruncatePreviewContent UTF-8 boundary = %q", trunc)
	}
	if got := threadcore.JoinMiddleDot("a", " ", "b", "", "c"); got != "a · b · c" {
		t.Fatalf("JoinMiddleDot = %q", got)
	}
}

func TestFilesKindTabsAndTreeSignatureZeroAlloc(t *testing.T) {
	kindCases := []struct {
		path string
		in   threadcore.FileKind
		want threadcore.FileKind
	}{
		{"README.MD", threadcore.FileKindAuto, threadcore.FileKindMarkdown},
		{"doc.markdown", threadcore.FileKindAuto, threadcore.FileKindMarkdown},
		{"guide.mdx", threadcore.FileKindAuto, threadcore.FileKindMarkdown},
		{"pic.PNG", threadcore.FileKindAuto, threadcore.FileKindImage},
		{"icon.svg", threadcore.FileKindAuto, threadcore.FileKindImage},
		{"page.HTML", threadcore.FileKindAuto, threadcore.FileKindHTML},
		{"main.go", threadcore.FileKindAuto, threadcore.FileKindCode},
		{"main.go", threadcore.FileKindBinary, threadcore.FileKindBinary},
	}
	for _, tc := range kindCases {
		if got := threadcore.ResolveFileKind(tc.path, tc.in); got != tc.want {
			t.Errorf("ResolveFileKind(%q, %v) = %v, want %v", tc.path, tc.in, got, tc.want)
		}
	}
	if got := threadcore.ResolveDocumentKind(false, "a.md", threadcore.FileKindAuto, false); got != threadcore.FileKindAuto {
		t.Fatalf("no doc should return FileKindAuto, got %v", got)
	}
	if got := threadcore.ResolveDocumentKind(true, "a.md", threadcore.FileKindAuto, true); got != threadcore.FileKindBinary {
		t.Fatalf("binary flag must override kind, got %v", got)
	}
	if got := threadcore.ResolveDocumentKind(true, "a.md", threadcore.FileKindAuto, false); got != threadcore.FileKindMarkdown {
		t.Fatalf("non-binary md should return markdown, got %v", got)
	}
	if !threadcore.SupportsDualPreviewSource(true, threadcore.FileKindHTML, "<p>hi</p>", false, false, false, false) {
		t.Fatal("HTML with content should support dual preview")
	}
	if threadcore.SupportsDualPreviewSource(true, threadcore.FileKindCode, "x", false, false, false, false) ||
		threadcore.SupportsDualPreviewSource(false, threadcore.FileKindHTML, "<p>hi</p>", false, false, false, false) ||
		threadcore.SupportsDualPreviewSource(true, threadcore.FileKindHTML, "", false, false, false, false) {
		t.Fatal("non-dual or empty HTML content should not support dual preview")
	}
	if !threadcore.ShowsCodeEditor(true, threadcore.FileKindCode, "", false, false, false, false, true) ||
		threadcore.ShowsCodeEditor(false, threadcore.FileKindCode, "", false, false, false, false, true) ||
		!threadcore.ShowsCodeEditor(true, threadcore.FileKindImage, "<svg/>", false, false, false, false, false) {
		t.Fatal("ShowsCodeEditor mismatch")
	}
	if open := threadcore.ResolveOpenFiles(nil, ""); open != nil {
		t.Fatalf("ResolveOpenFiles empty = %v", open)
	}

	// Visible tabs: empty, non-positive availW, all fit, prefix active, negative/overflow activeIdx.
	if emptyVis, ov := threadcore.ComputeVisibleFileTabs(nil, 0, 200, 2, 26, nil); len(emptyVis) != 0 || ov {
		t.Fatalf("empty tabs = (%v, %v)", emptyVis, ov)
	}
	if allVis, ov := threadcore.ComputeVisibleFileTabs([]float32{40, 40}, 0, 0, -1, -1, nil); len(allVis) != 2 || ov {
		t.Fatalf("non-positive availW = (%v, %v)", allVis, ov)
	}
	if fitVis, ov := threadcore.ComputeVisibleFileTabs([]float32{40, 40}, 0, 200, 2, 26, nil); len(fitVis) != 2 || ov {
		t.Fatalf("all fit = (%v, %v)", fitVis, ov)
	}
	if prefVis, ov := threadcore.ComputeVisibleFileTabs([]float32{90, 90, 90, 90}, 0, 240, 2, 26, nil); !ov || !slices.Equal(prefVis, []int{0, 1}) {
		t.Fatalf("prefix active = (%v, %v)", prefVis, ov)
	}
	if oobVis, ov := threadcore.ComputeVisibleFileTabs([]float32{90, 90, 90}, 99, 150, 2, 26, nil); !ov || !slices.Contains(oobVis, 0) {
		t.Fatalf("out-of-bounds active = (%v, %v)", oobVis, ov)
	}

	// PruneStringKeys empty live keys and nil map.
	pruneMap := func(m map[string]bool, liveKeys []string) {
		if len(m) == 0 {
			return
		}
		threadcore.PruneStringKeys(liveKeys, func(isLive func(string) bool) {
			if isLive == nil {
				clear(m)
				return
			}
			for k := range m {
				if !isLive(k) {
					delete(m, k)
				}
			}
		})
	}
	pruneMap(nil, []string{"a"})
	menus2 := map[string]bool{"x": true}
	pruneMap(menus2, nil)
	if len(menus2) != 0 {
		t.Fatal("PruneStringKeys(nil) did not clear map")
	}
	if open := threadcore.ResolveOpenFiles([]string{"", "a.go", "a.go", "b.go"}, "c.go"); !slices.Equal(open, []string{"a.go", "b.go", "c.go"}) {
		t.Fatalf("ResolveOpenFiles = %v", open)
	}
	if open := threadcore.ResolveOpenFiles(nil, "only.go"); !slices.Equal(open, []string{"only.go"}) {
		t.Fatalf("ResolveOpenFiles single doc = %v", open)
	}

	// Visible tabs windowing + NaN guard + zero-alloc steady state.
	widths := []float32{90, 90, 90, 90, 90}
	dst := make([]int, 0, len(widths))
	vis, overflow := threadcore.ComputeVisibleFileTabs(widths, 3, 240, 2, 26, dst)
	if !overflow || !slices.Contains(vis, 3) {
		t.Fatalf("ComputeVisibleFileTabs active=3: vis=%v overflow=%v", vis, overflow)
	}
	if allocs := testing.AllocsPerRun(50, func() {
		vis, _ = threadcore.ComputeVisibleFileTabs(widths, 3, 240, 2, 26, vis[:0])
	}); allocs != 0 {
		t.Fatalf("ComputeVisibleFileTabs allocs = %v, want 0", allocs)
	}

	// PruneStringKeys.
	menus := map[string]bool{"a": true, "b": true, "stale": true}
	pruneMap(menus, []string{"a", "b"})
	if len(menus) != 2 || menus["stale"] {
		t.Fatalf("PruneStringKeys did not delete stale key: %+v", menus)
	}

	// FileTreeSig build, warm match (zero alloc), Ref change, and effective-parent restructuring detection.
	leaf := &testFileTreeNode{id: "leaf", path: "dir/a.go", ref: threadcore.FileTreeRef{Server: "s1", Session: "t1", Path: "dir/a.go"}, modified: true}
	dirA := &testFileTreeNode{id: "dirA", path: "dirA", ref: threadcore.FileTreeRef{Server: "s1", Session: "t1", Path: "dirA"}, dir: true, children: []*testFileTreeNode{leaf}}
	dirB := &testFileTreeNode{id: "dirB", path: "dirB", ref: threadcore.FileTreeRef{Server: "s1", Session: "t1", Path: "dirB"}, dir: true}
	view := &testFileTreeView{roots: []*testFileTreeNode{dirA, dirB}}

	visited := make(map[any]struct{}, 8)
	sig, changed := threadcore.BuildFileTreeSigInto(view, nil, visited)
	if len(sig) != 3 || changed != 1 {
		t.Fatalf("BuildFileTreeSigInto = (len=%d, changed=%d), want (3, 1)", len(sig), changed)
	}
	clear(visited)
	if matched, cnt := threadcore.MatchFileTreeSig(view, sig, visited); !matched || cnt != 1 {
		t.Fatalf("MatchFileTreeSig warm = (%v, %d), want (true, 1)", matched, cnt)
	}

	// Steady-state warm signature check allocates 0 bytes.
	if allocs := testing.AllocsPerRun(50, func() {
		clear(visited)
		matched, cnt := threadcore.MatchFileTreeSig(view, sig, visited)
		if !matched || cnt != 1 {
			t.Fatal("warm hit failed")
		}
	}); allocs != 0 {
		t.Fatalf("MatchFileTreeSig warm hit allocs = %v, want 0", allocs)
	}

	// Mutating only Ref.Server or Ref.Session must invalidate the signature.
	leaf.ref.Server = "s2"
	clear(visited)
	if matched, _ := threadcore.MatchFileTreeSig(view, sig, visited); matched {
		t.Fatal("MatchFileTreeSig missed Ref.Server change")
	}
	leaf.ref.Server = "s1"
	leaf.ref.Session = "t2"
	clear(visited)
	if matched, _ := threadcore.MatchFileTreeSig(view, sig, visited); matched {
		t.Fatal("MatchFileTreeSig missed Ref.Session change")
	}
	leaf.ref.Session = "t1"

	// Move leaf from dirA to dirB -> same nodes, different effective parentIdx -> must invalidate!
	dirA.children = nil
	dirB.children = []*testFileTreeNode{leaf}
	clear(visited)
	if matched, _ := threadcore.MatchFileTreeSig(view, sig, visited); matched {
		t.Fatal("MatchFileTreeSig failed to detect parent restructuring")
	}

	// Cycle protection: dirA -> dirB -> dirA must terminate cleanly, and shrinking clears tail.
	dirA.children = []*testFileTreeNode{dirB, nil}
	dirB.children = []*testFileTreeNode{dirA, leaf}
	clear(visited)
	sigCycle, changedCycle := threadcore.BuildFileTreeSigInto(view, sig, visited)
	if len(sigCycle) != 3 || changedCycle != 1 {
		t.Fatalf("cyclic BuildFileTreeSigInto = (len=%d, changed=%d)", len(sigCycle), changedCycle)
	}
	clear(visited)
	sigShrunk, _ := threadcore.BuildFileTreeSigInto(&testFileTreeView{roots: []*testFileTreeNode{leaf}}, sigCycle, visited)
	if len(sigShrunk) != 1 {
		t.Fatalf("shrunk sig len = %d", len(sigShrunk))
	}
	clear(visited)
	sigEmpty, _ := threadcore.BuildFileTreeSigInto(nil, sigShrunk, visited)
	if len(sigEmpty) != 0 {
		t.Fatalf("empty sig len = %d", len(sigEmpty))
	}
	if matched, _ := threadcore.MatchFileTreeSig(nil, nil, visited); !matched {
		t.Fatal("empty roots and empty prev should match")
	}
}

func TestGitSummarySHAsAndTotals(t *testing.T) {
	if s := threadcore.ResolveGitSyncSummary(threadcore.GitSyncClean, "feat", "main", 2, 1); s.Kind != threadcore.GitSyncSummaryClean {
		t.Fatalf("GitSyncClean = %+v", s)
	}
	if s := threadcore.ResolveGitSyncSummary(threadcore.GitSyncAheadBehind, "feat", "", -2, 3); s.Kind != threadcore.GitSyncSummaryAheadBehind || s.Base != "feat" || s.Ahead != 0 || s.Behind != 3 {
		t.Fatalf("GitSyncAheadBehind fallback branch = %+v", s)
	}
	if s := threadcore.ResolveGitSyncSummary(threadcore.GitSyncAheadBehind, "", "", 1, 0); s.Base != "HEAD" {
		t.Fatalf("GitSyncAheadBehind fallback HEAD = %+v", s)
	}
	if s := threadcore.ResolveGitSyncSummary(threadcore.GitSyncAheadBehind, "", "", 0, 0); s.Kind != threadcore.GitSyncSummaryClean {
		t.Fatalf("GitSyncAheadBehind zero counts = %+v", s)
	}
	if s := threadcore.ResolveGitSyncSummary(threadcore.GitSyncWarning, "feat", "main", 2, 0); s.Kind != threadcore.GitSyncSummaryAheadBehind || s.Ahead != 2 {
		t.Fatalf("GitSyncWarning ahead = %+v", s)
	}
	if s := threadcore.ResolveGitSyncSummary(threadcore.GitSyncWarning, "feat", "", 0, 0); s.Kind != threadcore.GitSyncSummaryClean {
		t.Fatalf("GitSyncWarning no base = %+v", s)
	}
	if s := threadcore.ResolveGitSyncSummary(threadcore.GitSyncConflict, "feat", "main", 0, 0); s.Kind != threadcore.GitSyncSummaryEven || s.Base != "main" {
		t.Fatalf("GitSyncConflict even = %+v", s)
	}
	if s := threadcore.ResolveGitSyncSummary(threadcore.GitSyncEven, "feat", "main", 0, 0); s.Kind != threadcore.GitSyncSummaryEven || s.Base != "main" {
		t.Fatalf("GitSyncEven with base = %+v", s)
	}
	if s := threadcore.ResolveGitSyncSummary(threadcore.GitSyncEven, "feat", "", 0, 0); s.Kind != threadcore.GitSyncSummaryClean {
		t.Fatalf("GitSyncEven no base = %+v", s)
	}

	if got := threadcore.ShortCommitSHA("abcdef1234567890", "short1"); got != "short1" {
		t.Fatalf("ShortCommitSHA explicit = %q", got)
	}
	if got := threadcore.ShortCommitSHA("abc", ""); got != "abc" {
		t.Fatalf("ShortCommitSHA short = %q", got)
	}
	if got := threadcore.ShortCommitSHA("abcdef1234567890", ""); got != "abcdef1" {
		t.Fatalf("ShortCommitSHA ASCII = %q", got)
	}
	if got := threadcore.ShortCommitSHA("αβγδεζηθικ", ""); got != "αβγδεζη" {
		t.Fatalf("ShortCommitSHA UTF-8 = %q", got)
	}
	if got := threadcore.CommitSubject("Fix bug", "abcdef1", ""); got != "Fix bug" {
		t.Fatalf("CommitSubject explicit = %q", got)
	}
	if got := threadcore.CommitSubject("", "abcdef1234", ""); got != "abcdef1" {
		t.Fatalf("CommitSubject fallback SHA = %q", got)
	}
	if got := threadcore.CommitSubject("", "", ""); got != "—" {
		t.Fatalf("CommitSubject empty = %q", got)
	}
	if got := threadcore.ResolveGitCommitLimit(0, 0, true); got != 0 {
		t.Fatalf("ResolveGitCommitLimit zero = %d", got)
	}
	if got := threadcore.ResolveGitCommitLimit(4, 0, false); got != 0 {
		t.Fatalf("ResolveGitCommitLimit small non-fit = %d", got)
	}
	if got := threadcore.ResolveGitCommitLimit(10, 0, true); got != 0 {
		t.Fatalf("ResolveGitCommitLimit fit all = %d", got)
	}
	if got := threadcore.ResolveGitCommitLimit(10, 0, false); got != threadcore.GitCommitPreviewLimit {
		t.Fatalf("ResolveGitCommitLimit non-fit = %d", got)
	}
	if got := threadcore.ResolveGitCommitLimit(10, 4, true); got != 4 {
		t.Fatalf("ResolveGitCommitLimit fit = %d", got)
	}
	commits := []string{"sha1", "sha2"}
	commitAt := func(i int) string { return commits[i] }
	if idx := threadcore.FindGitCommitIndex(len(commits), "sha2", commitAt); idx != 1 {
		t.Fatalf("FindGitCommitIndex found = %d", idx)
	}
	if idx := threadcore.FindGitCommitIndex(len(commits), "missing", commitAt); idx != -1 {
		t.Fatalf("FindGitCommitIndex missing = %d", idx)
	}
	if idx := threadcore.FindGitCommitIndex(len(commits), "", commitAt); idx != -1 {
		t.Fatalf("FindGitCommitIndex empty = %d", idx)
	}

	seen := map[string]bool{}
	id1 := threadcore.UniqueCommitItemID("abc", "", 0, seen)
	id2 := threadcore.UniqueCommitItemID("abc", "", 1, seen)
	id3 := threadcore.UniqueCommitItemID("", "", 2, seen)
	if id1 != "abc" || id2 != "abc#1" || id3 != "commit-2" {
		t.Fatalf("UniqueCommitItemID = (%q, %q, %q)", id1, id2, id3)
	}

	type menuAct struct{ label, id string }
	acts := []menuAct{
		{label: "", id: "blank"},
		{label: "Commit", id: "commit"},
		{label: "Push", id: "push"},
	}
	filtered := threadcore.FilterGitMenuActionIndices(len(acts), "commit", func(i int) (string, string) {
		return acts[i].label, acts[i].id
	})
	if len(filtered) != 1 || acts[filtered[0]].id != "push" {
		t.Fatalf("FilterGitMenuActionIndices = %+v", filtered)
	}

	pairs := [][2]uint64{{10, 2}, {5, 8}}
	added, deleted := threadcore.OverviewFileTotals(len(pairs), func(i int) (uint64, uint64) { return pairs[i][0], pairs[i][1] })
	if added != 15 || deleted != 10 {
		t.Fatalf("OverviewFileTotals = (%d, %d)", added, deleted)
	}
}
