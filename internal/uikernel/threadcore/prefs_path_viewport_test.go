package threadcore_test

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
)

type testCompanionCard struct {
	id            string
	defaultHidden bool
}

func testCardsIDAt(cards []testCompanionCard) func(int) string {
	return func(i int) string { return cards[i].id }
}

func testCardsHiddenAt(cards []testCompanionCard) func(int) bool {
	return func(i int) bool { return cards[i].defaultHidden }
}

func TestPreferencesNormalizationAndHelpers(t *testing.T) {
	if got := threadcore.NormalizeFilesTreePosition(""); got != threadcore.FilesTreeRight {
		t.Fatalf("NormalizeFilesTreePosition(\"\") = %q, want right", got)
	}
	if got := threadcore.NormalizeFilesTreePosition("unknown"); got != threadcore.FilesTreeRight {
		t.Fatalf("NormalizeFilesTreePosition(unknown) = %q, want right", got)
	}
	if got := threadcore.NormalizeFilesTreePosition(threadcore.FilesTreeLeft); got != threadcore.FilesTreeLeft {
		t.Fatalf("NormalizeFilesTreePosition(left) = %q, want left", got)
	}

	if got := threadcore.NormalizeDiffSplitPreference(""); got != threadcore.DiffSplitUnified {
		t.Fatalf("NormalizeDiffSplitPreference(\"\") = %q, want unified", got)
	}
	if got := threadcore.NormalizeDiffSplitPreference(threadcore.DiffSplitSideBySide); got != threadcore.DiffSplitSideBySide {
		t.Fatalf("NormalizeDiffSplitPreference(split) = %q, want split", got)
	}

	if got := threadcore.NormalizeCollabFilter(""); got != threadcore.CollabFilterActive {
		t.Fatalf("NormalizeCollabFilter(\"\") = %q, want active", got)
	}
	if got := threadcore.NormalizeCollabFilter(threadcore.CollabFilterAll); got != threadcore.CollabFilterAll {
		t.Fatalf("NormalizeCollabFilter(all) = %q, want all", got)
	}

	var nilEd *threadcore.FilesEditorPrefs
	nilEd.SetSoftWrap(false)
	nilEd.SetLineNumbers(false)
	nilEd.SetIndentGuides(false)

	var ed threadcore.FilesEditorPrefs
	if !ed.SoftWrap() || !ed.LineNumbers() || !ed.IndentGuides() || threadcore.NormalizeFilesTabSize(ed.TabSize) != 0 {
		t.Fatalf("unexpected zero FilesEditorPrefs defaults: %+v", ed)
	}
	ed.SetSoftWrap(false)
	ed.SetLineNumbers(false)
	ed.SetIndentGuides(false)
	ed.TabSize = 4
	if ed.SoftWrap() || ed.LineNumbers() || ed.IndentGuides() || threadcore.NormalizeFilesTabSize(ed.TabSize) != 4 {
		t.Fatalf("unexpected updated FilesEditorPrefs: %+v", ed)
	}
	ed.TabSize = 3
	if threadcore.NormalizeFilesTabSize(ed.TabSize) != 0 {
		t.Fatalf("unsupported TabSize 3 = %d, want 0", threadcore.NormalizeFilesTabSize(ed.TabSize))
	}

	fp := threadcore.FilesPrefs{}
	if !fp.TreeOpen() || !fp.PreviewMode() || fp.EffectiveTreePosition() != threadcore.FilesTreeRight {
		t.Fatalf("unexpected zero FilesPrefs: %+v", fp)
	}
	fp.TreeClosed = true
	fp.DisablePreview = true
	fp.TreePosition = threadcore.FilesTreeLeft
	if fp.TreeOpen() || fp.PreviewMode() || fp.EffectiveTreePosition() != threadcore.FilesTreeLeft {
		t.Fatalf("unexpected mutated FilesPrefs: %+v", fp)
	}

	cp := threadcore.ChangesPrefs{}
	if !cp.SeparateNoiseFiles() || cp.EffectiveSplitMode() != threadcore.DiffSplitUnified || cp.EffectiveIndexPosition() != threadcore.FilesTreeRight {
		t.Fatalf("unexpected zero ChangesPrefs: %+v", cp)
	}
	cp.DisableNoiseGrouping = true
	cp.SplitMode = threadcore.DiffSplitSideBySide
	cp.IndexPosition = threadcore.FilesTreeLeft
	if cp.SeparateNoiseFiles() || cp.EffectiveSplitMode() != threadcore.DiffSplitSideBySide || cp.EffectiveIndexPosition() != threadcore.FilesTreeLeft {
		t.Fatalf("unexpected mutated ChangesPrefs: %+v", cp)
	}

	colp := threadcore.CollaborationPrefs{}
	if colp.EffectiveFilter() != threadcore.CollabFilterActive {
		t.Fatalf("zero CollaborationPrefs filter = %q", colp.EffectiveFilter())
	}
	colp.Filter = threadcore.CollabFilterAll
	if colp.EffectiveFilter() != threadcore.CollabFilterAll {
		t.Fatalf("all CollaborationPrefs filter = %q", colp.EffectiveFilter())
	}
}

func TestCompanionPrefsLifecycleAndZeroAllocFastPath(t *testing.T) {
	var nilPrefs *threadcore.CompanionPrefs
	if !nilPrefs.IsUserOpen() || !nilPrefs.IsVisible("a") {
		t.Fatal("nil CompanionPrefs should default to open and visible")
	}
	nilPrefs.SetUserOpen(false)
	nilPrefs.SetVisible("a", false)
	if cl := nilPrefs.Clone(); cl.UserClosed || cl.GlobalDisabled || cl.Order != nil || cl.Hidden != nil {
		t.Fatalf("nil Clone = %+v", cl)
	}
	single := []testCompanionCard{{id: "a"}}
	pair := []testCompanionCard{{id: "a"}, {id: "b"}}
	threadcore.NormalizeCompanionPrefs(nilPrefs, len(single), testCardsIDAt(single), testCardsHiddenAt(single))
	threadcore.ApplyCompanionSubsetMove(nilPrefs, len(pair), testCardsIDAt(pair), 0, 1)

	cards := []testCompanionCard{
		{id: "env"},
		{id: "collab", defaultHidden: true},
		{id: "plan"},
	}
	var p threadcore.CompanionPrefs
	p.SetUserOpen(false)
	if p.IsUserOpen() {
		t.Fatal("SetUserOpen(false) did not close")
	}
	p.SetVisible("", false)
	if len(p.Hidden) != 0 {
		t.Fatal("empty ID must not be inserted into Hidden")
	}

	threadcore.NormalizeCompanionPrefs(&p, len(cards), testCardsIDAt(cards), testCardsHiddenAt(cards))
	if !slices.Equal(p.Order, []string{"env", "collab", "plan"}) {
		t.Fatalf("Order = %v", p.Order)
	}
	if p.IsVisible("collab") || !p.IsVisible("env") || !p.IsVisible("plan") {
		t.Fatalf("unexpected visibility after defaultHidden normalize: %+v", p.Hidden)
	}

	// Explicit Hidden[collab]=false must survive subsequent Normalize calls.
	p.SetVisible("collab", true)
	threadcore.NormalizeCompanionPrefs(&p, len(cards), testCardsIDAt(cards), testCardsHiddenAt(cards))
	if !p.IsVisible("collab") {
		t.Fatal("Normalize overwrote explicit visibility")
	}

	// Clone must not alias slices or maps.
	cloned := p.Clone()
	cloned.Order[0] = "mutated"
	cloned.Hidden["env"] = true
	if p.Order[0] != "env" || !p.IsVisible("env") {
		t.Fatal("Clone aliased original CompanionPrefs")
	}

	// Subset reorder must preserve unseen card slots in p.Order.
	p.Order = []string{"env", "hidden-only", "collab", "plan"}
	visibleSubset := []testCompanionCard{{id: "env"}, {id: "collab"}, {id: "plan"}}
	threadcore.ApplyCompanionSubsetMove(&p, len(visibleSubset), testCardsIDAt(visibleSubset), 2, 0)
	if !slices.Equal(p.Order, []string{"plan", "hidden-only", "env", "collab"}) {
		t.Fatalf("after subset move up: Order = %v", p.Order)
	}
	movedSubset := []testCompanionCard{{id: "plan"}, {id: "env"}, {id: "collab"}}
	threadcore.ApplyCompanionSubsetMove(&p, len(movedSubset), testCardsIDAt(movedSubset), 0, 2)
	if !slices.Equal(p.Order, []string{"env", "hidden-only", "collab", "plan"}) {
		t.Fatalf("after subset move down: Order = %v", p.Order)
	}
	// Out-of-bounds or no-op moves must not change Order.
	threadcore.ApplyCompanionSubsetMove(&p, len(visibleSubset), testCardsIDAt(visibleSubset), -1, 1)
	threadcore.ApplyCompanionSubsetMove(&p, len(visibleSubset), testCardsIDAt(visibleSubset), 1, 1)
	threadcore.ApplyCompanionSubsetMove(&p, len(visibleSubset), testCardsIDAt(visibleSubset), 0, 9)
	if !slices.Equal(p.Order, []string{"env", "hidden-only", "collab", "plan"}) {
		t.Fatalf("invalid move mutated Order = %v", p.Order)
	}

	// Duplicate and empty IDs must be compacted/deduplicated.
	dirtyCards := []testCompanionCard{{id: ""}, {id: "b"}, {id: "a"}, {id: "b"}}
	dirtyPrefs := threadcore.CompanionPrefs{Order: []string{"", "a", "a", "stale"}}
	threadcore.NormalizeCompanionPrefs(&dirtyPrefs, len(dirtyCards), testCardsIDAt(dirtyCards), testCardsHiddenAt(dirtyCards))
	if !slices.Equal(dirtyPrefs.Order, []string{"a", "stale", "b"}) {
		t.Fatalf("compacted Order = %v", dirtyPrefs.Order)
	}
	orderedIdx, inOrder := threadcore.OrderCompanionItemIndices(&dirtyPrefs, len(dirtyCards), testCardsIDAt(dirtyCards))
	if inOrder || len(orderedIdx) != 2 || dirtyCards[orderedIdx[0]].id != "a" || dirtyCards[orderedIdx[1]].id != "b" {
		t.Fatalf("OrderCompanionItemIndices = (%+v, %v)", orderedIdx, inOrder)
	}
	// Nil prefs with duplicate IDs still deduplicates without fast-path aliasing.
	dupCards := []testCompanionCard{{id: "x"}, {id: "y"}, {id: "x"}}
	if dedupNil, dupInOrder := threadcore.OrderCompanionItemIndices(nil, len(dupCards), testCardsIDAt(dupCards)); dupInOrder || len(dedupNil) != 2 {
		t.Fatalf("OrderCompanionItemIndices nil prefs duplicate = (%+v, %v)", dedupNil, dupInOrder)
	}
	// Small already-normalized prefs with unseen item in Order triggers fast path.
	smallPrefs := threadcore.CompanionPrefs{Order: []string{"b", "extra", "a"}}
	smallCards := []testCompanionCard{{id: "a"}, {id: ""}, {id: "b"}}
	threadcore.NormalizeCompanionPrefs(&smallPrefs, len(smallCards), testCardsIDAt(smallCards), testCardsHiddenAt(smallCards))
	if !slices.Equal(smallPrefs.Order, []string{"b", "extra", "a"}) {
		t.Fatalf("small normalized prefs unexpectedly changed: %v", smallPrefs.Order)
	}
	// Small order with duplicates must NOT take fast path.
	dupSmall := threadcore.CompanionPrefs{Order: []string{"a", "a"}}
	threadcore.NormalizeCompanionPrefs(&dupSmall, len(single), testCardsIDAt(single), testCardsHiddenAt(single))
	if !slices.Equal(dupSmall.Order, []string{"a"}) {
		t.Fatalf("duplicate small order not compacted: %v", dupSmall.Order)
	}
	// OrderCompanionItemIndices appends items missing from Order.
	partialPrefs := threadcore.CompanionPrefs{Order: []string{"b"}}
	partialCards := []testCompanionCard{{id: "a"}, {id: "b"}, {id: "c"}}
	if ordPartial, ordInOrder := threadcore.OrderCompanionItemIndices(&partialPrefs, len(partialCards), testCardsIDAt(partialCards)); ordInOrder || len(ordPartial) != 3 || partialCards[ordPartial[0]].id != "b" || partialCards[ordPartial[1]].id != "a" || partialCards[ordPartial[2]].id != "c" {
		t.Fatalf("OrderCompanionItemIndices partial = (%+v, %v)", ordPartial, ordInOrder)
	}
	if got, emptyInOrder := threadcore.OrderCompanionItemIndices(&dirtyPrefs, 0, testCardsIDAt(nil)); got != nil || emptyInOrder {
		t.Fatalf("empty OrderCompanionItemIndices = (%v, %v), want (nil, false)", got, emptyInOrder)
	}
	if !threadcore.AnyCompanionVisible(&dirtyPrefs, len(dirtyCards), testCardsIDAt(dirtyCards)) {
		t.Fatal("expected visible card")
	}
	dirtyPrefs.SetVisible("a", false)
	dirtyPrefs.SetVisible("b", false)
	if threadcore.AnyCompanionVisible(&dirtyPrefs, len(dirtyCards), testCardsIDAt(dirtyCards)) {
		t.Fatal("expected no visible cards")
	}

	// Large card set (>16) steady-state zero-alloc verification.
	large := make([]testCompanionCard, 24)
	for i := range large {
		large[i] = testCompanionCard{id: fmt.Sprintf("card-%02d", i), defaultHidden: i%5 == 0}
	}
	largeIDAt := testCardsIDAt(large)
	largeHiddenAt := testCardsHiddenAt(large)
	var lp threadcore.CompanionPrefs
	threadcore.NormalizeCompanionPrefs(&lp, len(large), largeIDAt, largeHiddenAt)

	if allocs := testing.AllocsPerRun(50, func() {
		threadcore.NormalizeCompanionPrefs(&lp, len(large), largeIDAt, largeHiddenAt)
	}); allocs != 0 {
		t.Fatalf("steady-state NormalizeCompanionPrefs allocs = %v, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(50, func() {
		_, _ = threadcore.OrderCompanionItemIndices(&lp, len(large), largeIDAt)
	}); allocs != 0 {
		t.Fatalf("steady-state OrderCompanionItemIndices allocs = %v, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(50, func() {
		_ = threadcore.AnyCompanionVisible(&lp, len(large), largeIDAt)
	}); allocs != 0 {
		t.Fatalf("steady-state AnyCompanionVisible allocs = %v, want 0", allocs)
	}

	// Very large unique card set (>32, above bloom-filter threshold) uses exact O(N) uniqueness check.
	huge := make([]testCompanionCard, 256)
	for i := range huge {
		huge[i] = testCompanionCard{id: fmt.Sprintf("huge-%03d", i)}
	}
	hugeIDAt := testCardsIDAt(huge)
	hugeHiddenAt := testCardsHiddenAt(huge)
	var hp threadcore.CompanionPrefs
	threadcore.NormalizeCompanionPrefs(&hp, len(huge), hugeIDAt, hugeHiddenAt)
	if len(hp.Order) != 256 {
		t.Fatalf("huge Order len = %d, want 256", len(hp.Order))
	}
	threadcore.NormalizeCompanionPrefs(&hp, len(huge), hugeIDAt, hugeHiddenAt)
	if orderedHuge, hugeInOrder := threadcore.OrderCompanionItemIndices(&hp, len(huge), hugeIDAt); !hugeInOrder || orderedHuge != nil {
		t.Fatalf("huge matching Order did not signal inOrder fast path: (%v, %v)", orderedHuge, hugeInOrder)
	}
}

func TestPathHelpersCompositeKeysAndQueryFold(t *testing.T) {
	if dir, base := threadcore.GitPathParts(`src/foo\bar.go`); dir != "src" || base != `foo\bar.go` {
		t.Errorf("GitPathParts literal backslash = (%q, %q)", dir, base)
	}
	if dir, base := threadcore.GitPathParts("./top.go"); dir != "" || base != "top.go" {
		t.Errorf("GitPathParts top = (%q, %q)", dir, base)
	}
	if got := threadcore.PathBaseOrTitle("/a/b/doc.md/", "Fallback"); got != "doc.md" {
		t.Errorf("PathBaseOrTitle = %q", got)
	}
	if got := threadcore.PathBaseOrTitle("///", "Fallback"); got != "Fallback" {
		t.Errorf("PathBaseOrTitle fallback = %q", got)
	}

	// EncodeCompositeKey collision immunity.
	k1 := threadcore.EncodeCompositeKey("a:b", "c")
	k2 := threadcore.EncodeCompositeKey("a", "b:c")
	k3 := threadcore.EncodeCompositeKey("a\x00", "b")
	k4 := threadcore.EncodeCompositeKey("a", "\x00b")
	if k1 == k2 || k3 == k4 {
		t.Fatalf("composite key collision: k1=%q k2=%q k3=%q k4=%q", k1, k2, k3, k4)
	}

	// NormalizeQuery & ContainsFold (ASCII and Unicode).
	if got := threadcore.NormalizeQuery("  HeLLo  "); got != "hello" {
		t.Errorf("NormalizeQuery = %q", got)
	}
	if !threadcore.ContainsFold("ThreadPanel/Files.go", "files.go") || threadcore.ContainsFold("short", "longerneedle") {
		t.Error("ContainsFold ASCII mismatch")
	}
	if !threadcore.ContainsFold("ÜberPanel", threadcore.NormalizeQuery("ÜBER")) {
		t.Error("ContainsFold Unicode mismatch")
	}

	// Zero-allocation hot paths.
	if allocs := testing.AllocsPerRun(50, func() {
		q := threadcore.NormalizeQuery("threadpanel")
		_ = threadcore.ContainsFold("ui/ThreadPanel/prefs.go", q)
	}); allocs != 0 {
		t.Fatalf("NormalizeQuery+ContainsFold ASCII allocs = %v, want 0", allocs)
	}
}

func TestOverviewManualPreviewBudget(t *testing.T) {
	// 214 DIP for the headers and scroll padding, then 90 DIP for the
	// smallest files preview (two rows, the more button and padding).
	const fixed = 214 + 90
	for _, tc := range []struct {
		name                                       string
		commitsLimit, artifactsLimit               int
		commitsExpanded, artifactsExpanded, search bool
		manualHeight                               float32
	}{
		{"previews", 2, 2, false, false, false, 94 + 94},
		{"commits expanded", 2, 2, true, false, false, 206 + 94},
		{"artifacts expanded", 2, 2, false, true, false, 94 + 150},
		{"artifact search", 2, 2, false, false, true, 94 + 150 + 36},
		{"default limits", 0, 0, false, false, false, 178 + 150},
		{"stale limits", 7, 8, false, false, false, 178 + 150},
	} {
		t.Run(tc.name, func(t *testing.T) {
			commits, files, artifacts := true, false, true
			in := threadcore.OverviewViewportFitInput{
				AvailH:       fixed + tc.manualHeight,
				CommitsCount: 7, CommitsOpen: &commits, CommitsManual: true,
				CommitsLimit: tc.commitsLimit, CommitsExpanded: tc.commitsExpanded,
				FilesCount: 5, FilesOpen: &files,
				IncludeArtifacts: true, ArtifactsCount: 5, ArtifactsOpen: &artifacts, ArtifactsManual: true,
				ArtifactsLimit: tc.artifactsLimit, ArtifactsExpanded: tc.artifactsExpanded, ArtifactSearch: tc.search,
			}
			if got := threadcore.ComputeOverviewViewportFit(in); !files || got.Files != 2 {
				t.Fatalf("at %.0f DIP files should fit two rows, open=%v limits=%+v", in.AvailH, files, got)
			}
			in.AvailH--
			if got := threadcore.ComputeOverviewViewportFit(in); files || got.Files != 0 {
				t.Fatalf("at %.0f DIP files should fold, open=%v limits=%+v", in.AvailH, files, got)
			}
		})
	}
}

func TestViewportFitFiniteGuardsAndZeroAlloc(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	if threadcore.IsFinitePositive(0) || threadcore.IsFinitePositive(-1) || threadcore.IsFinitePositive(nan) || threadcore.IsFinitePositive(posInf) || threadcore.IsFinitePositive(negInf) {
		t.Fatal("IsFinitePositive accepted non-positive or non-finite value")
	}
	if !threadcore.IsFinitePositive(12.5) {
		t.Fatal("IsFinitePositive rejected 12.5")
	}
	if got := threadcore.SaturatingAddUint64(math.MaxUint64-2, 10); got != math.MaxUint64 {
		t.Fatalf("SaturatingAddUint64 overflow = %d", got)
	}
	if got := threadcore.UintDigits(0); got != 1 {
		t.Fatalf("UintDigits(0) = %d", got)
	}
	if got := threadcore.UintDigits(9999); got != 4 {
		t.Fatalf("UintDigits(9999) = %d", got)
	}

	if got := threadcore.ResolvePanelHeight(300, 480); got != 300 {
		t.Fatalf("ResolvePanelHeight(300, 480) = %v", got)
	}
	if got := threadcore.ResolvePanelHeight(nan, 480); got != 480 {
		t.Fatalf("ResolvePanelHeight(NaN, 480) = %v", got)
	}
	if got := threadcore.ResolvePanelHeight(0, negInf); got != 0 {
		t.Fatalf("ResolvePanelHeight(0, -Inf) = %v", got)
	}
	if got := threadcore.ResolvePanelWidth(400, 200, 320, 600); got != 400 {
		t.Fatalf("ResolvePanelWidth explicit = %v", got)
	}
	if got := threadcore.ResolvePanelWidth(0, 250, 320, 600); got != 250 {
		t.Fatalf("ResolvePanelWidth bounds = %v", got)
	}
	if got := threadcore.ResolvePanelWidth(nan, -5, 320, 600); got != 320 {
		t.Fatalf("ResolvePanelWidth = %v, want 320", got)
	}
	if got := threadcore.ResolvePanelWidth(0, 0, 0, 600); got != 600 {
		t.Fatalf("ResolvePanelWidth fallback = %v", got)
	}
	if got := threadcore.ResolvePanelWidth(0, 0, 0, posInf); got != 0 {
		t.Fatalf("ResolvePanelWidth all invalid = %v, want 0", got)
	}

	// ClampPaneWidth finite and non-finite cases.
	shown, minW, maxW := threadcore.ClampPaneWidth(260, 220, 180, 360, 700, 220)
	if shown != 260 || minW != 180 || maxW != 360 {
		t.Fatalf("ClampPaneWidth normal = (%v, %v, %v)", shown, minW, maxW)
	}
	shown, minW, maxW = threadcore.ClampPaneWidth(nan, 220, 180, 360, nan, 220)
	if shown != 180 || minW != 180 || maxW != 180 {
		t.Fatalf("ClampPaneWidth NaN = (%v, %v, %v)", shown, minW, maxW)
	}
	shown, minW, maxW = threadcore.ClampPaneWidth(500, 220, 180, 360, posInf, 220)
	if shown != 360 || minW != 180 || maxW != 360 {
		t.Fatalf("ClampPaneWidth +Inf panel = (%v, %v, %v)", shown, minW, maxW)
	}
	shown, minW, maxW = threadcore.ClampPaneWidth(260, nan, -10, -5, 100, -10)
	if shown != 0 || minW != 0 || maxW != 0 {
		t.Fatalf("ClampPaneWidth invalid bounds = (%v, %v, %v)", shown, minW, maxW)
	}
	shown, minW, maxW = threadcore.ClampPaneWidth(260, 220, 180, 360, 300, 220)
	if shown != 180 || minW != 180 || maxW != 180 {
		t.Fatalf("ClampPaneWidth tight panel = (%v, %v, %v)", shown, minW, maxW)
	}

	// FitViewportSections across Tier 0, Tier 1, Tier 2 (fold & minKeep), and NaN.
	openA, openB := false, false
	limA, limB := 99, 99
	secs := []threadcore.ViewportFitSection{
		{Open: &openA, Total: 10, Limit: &limA, MinKeep: 2, Cost: func(q int) float32 {
			if q == 0 {
				return 100
			}
			return float32(q) * 10
		}},
		{Open: &openB, Total: 8, Limit: &limB, MinKeep: 1, Cost: func(q int) float32 {
			if q == 0 {
				return 80
			}
			return float32(q) * 10
		}},
	}

	// NaN remaining must be a safe no-op.
	threadcore.FitViewportSections(secs, threadcore.ViewportFitConfig{Remaining: nan, MinQuota: 2, MaxQuota: 5, FoldOnOverflow: true})
	if limA != 99 || limB != 99 {
		t.Fatalf("NaN remaining mutated limits: %d, %d", limA, limB)
	}

	// Tier 0: full fits.
	threadcore.FitViewportSections(secs, threadcore.ViewportFitConfig{Remaining: 200, MinQuota: 2, MaxQuota: 5, FoldOnOverflow: true})
	if !openA || !openB || limA != 0 || limB != 0 {
		t.Fatalf("Tier 0 failed: open=(%v,%v) lim=(%d,%d)", openA, openB, limA, limB)
	}

	// Tier 1: synchronized quota k=4 (cost 40+40=80 <= 90, k=5 cost 100 > 90).
	threadcore.FitViewportSections(secs, threadcore.ViewportFitConfig{Remaining: 90, MinQuota: 2, MaxQuota: 5, FoldOnOverflow: true})
	if !openA || !openB || limA != 4 || limB != 4 {
		t.Fatalf("Tier 1 failed: open=(%v,%v) lim=(%d,%d)", openA, openB, limA, limB)
	}

	// Tier 2 fold.
	threadcore.FitViewportSections(secs, threadcore.ViewportFitConfig{Remaining: 10, MinQuota: 2, MaxQuota: 5, FoldOnOverflow: true})
	if openA || openB || limA != 0 || limB != 0 {
		t.Fatalf("Tier 2 fold failed: open=(%v,%v) lim=(%d,%d)", openA, openB, limA, limB)
	}

	// Tier 2 minKeep.
	threadcore.FitViewportSections(secs, threadcore.ViewportFitConfig{Remaining: 10, MinQuota: 2, MaxQuota: 5, FoldOnOverflow: false})
	if !openA || !openB || limA != 2 || limB != 1 {
		t.Fatalf("Tier 2 minKeep failed: open=(%v,%v) lim=(%d,%d)", openA, openB, limA, limB)
	}

	// NaN cost callback must not trigger Tier 0/1 expansion; degrades to Tier 2.
	badSecs := []threadcore.ViewportFitSection{
		{Open: &openA, Total: 5, Limit: &limA, MinKeep: 2, Cost: func(int) float32 { return nan }},
	}
	threadcore.FitViewportSections(badSecs, threadcore.ViewportFitConfig{Remaining: 500, MinQuota: 2, MaxQuota: 4, FoldOnOverflow: true})
	if openA || limA != 0 {
		t.Fatalf("NaN cost should fold: open=%v lim=%d", openA, limA)
	}

	// ComputeGitAutoCommitLimit (measured, fallback, NaN).
	gitIn := threadcore.GitViewportFitInput{
		TotalCommits:  12,
		ViewportY:     0,
		ViewportH:     360,
		ListY:         120,
		ListH:         200,
		ScrollY:       40,
		BottomPadH:    16,
		SectionPadTop: 12,
	}
	if lim := threadcore.ComputeGitAutoCommitLimit(gitIn); lim <= 0 || lim >= 12 {
		t.Fatalf("ComputeGitAutoCommitLimit measured = %d, want truncation in (0,12)", lim)
	}
	gitFallback := threadcore.GitViewportFitInput{
		TotalCommits:  15,
		FallbackH:     460,
		BottomPadH:    16,
		SectionPadTop: 12,
		HasWarning:    true,
		ShowChanges:   true,
		ShowActions:   true,
		ShowCommitBox: true,
	}
	if lim := threadcore.ComputeGitAutoCommitLimit(gitFallback); lim != 2 {
		t.Fatalf("ComputeGitAutoCommitLimit tight fallback = %d, want MinKeep 2", lim)
	}
	if lim := threadcore.ComputeGitAutoCommitLimit(threadcore.GitViewportFitInput{TotalCommits: 10, ViewportH: nan, FallbackH: nan}); lim != 0 {
		t.Fatalf("ComputeGitAutoCommitLimit NaN = %d, want 0", lim)
	}

	// ComputeCollabAutoLimits.
	collabIn := threadcore.CollabViewportFitInput{
		AvailH:          360,
		HeaderH:         36,
		RowStepH:        32,
		SectionHeaderH:  24,
		SectionGapH:     6,
		ScrollPadH:      26,
		SearchOpen:      true,
		ShowCompleted:   true,
		ContextCount:    6,
		ChildRowCount:   8,
		SubagentCount:   5,
		CompletedHeight: 34,
		SearchBarHeight: 38,
		MoreRowHeight:   28,
	}
	colLim := threadcore.ComputeCollabAutoLimits(collabIn)
	if colLim.Context == 0 || colLim.Child == 0 || colLim.Subagent == 0 {
		t.Fatalf("expected truncated CollabAutoLimits at 360px, got %+v", colLim)
	}
	if zeroLim := threadcore.ComputeCollabAutoLimits(threadcore.CollabViewportFitInput{AvailH: nan, RowStepH: 32, ContextCount: 5}); zeroLim != (threadcore.CollabAutoLimits{}) {
		t.Fatalf("NaN availH should return zero limits, got %+v", zeroLim)
	}

	// OverviewMetadataRowCount, OverviewVisibleTreeRows, ComputeOverviewViewportFit.
	if rows := threadcore.OverviewMetadataRowCount(threadcore.OverviewMetadataCounts{
		HasParentOptions: true, ParentID: "p1", HasProject: true, HasEnvironment: true,
		HasMachine: true, HasDirectory: true, HasBranch: true, HasBaseOptions: true,
		Ahead: 2, Behind: 1, HasPullRequest: true,
	}); rows != 10 {
		t.Fatalf("OverviewMetadataRowCount = %d, want 10", rows)
	}
	treePaths := []string{"pkg/a/x.go", "pkg/a/y.go", "pkg/a/x.go", "", "README.md"}
	if treeRows := threadcore.OverviewVisibleTreeRows(len(treePaths), func(i int) string { return treePaths[i] }); treeRows != 5 {
		t.Fatalf("OverviewVisibleTreeRows = %d, want 5 (pkg, pkg/a, x.go, y.go, README.md)", treeRows)
	}

	cOpen, fOpen, aOpen := false, false, false
	ovIn := threadcore.OverviewViewportFitInput{
		AvailH:              500,
		MetaRows:            5,
		AutomationsCount:    8,
		AutomationsOpen:     true,
		CollabOpen:          true,
		CollabVisibleRows:   4,
		CollabSearchOpen:    true,
		ForksCount:          8,
		ForksOpen:           true,
		UncommittedCount:    2,
		UncommittedOpen:     true,
		UncommittedTreeRows: 3,
		CommitsCount:        10,
		CommitsOpen:         &cOpen,
		FilesCount:          8,
		FilesOpen:           &fOpen,
		FilesTreeRowsFor:    func(shown int) int { return shown + 2 },
		IncludeArtifacts:    true,
		ArtifactsCount:      6,
		ArtifactsOpen:       &aOpen,
		ArtifactSearch:      true,
	}
	_ = threadcore.ComputeOverviewViewportFit(ovIn)
	if cOpen || fOpen || aOpen {
		t.Fatalf("tight 500px Overview should fold secondary sections: c=%v f=%v a=%v", cOpen, fOpen, aOpen)
	}
	// Tier 1 quota with manual overrides deducted from remaining budget.
	cOpen, fOpen, aOpen = true, false, false
	ovManual := ovIn
	ovManual.AvailH = 1450
	ovManual.CommitsManual = true
	ovManual.FilesManual = true
	ovManual.ArtifactsManual = true
	fOpen = true
	aOpen = true
	_ = threadcore.ComputeOverviewViewportFit(ovManual)

	// Without artifacts and with NaN availH.
	ovNoArt := ovIn
	ovNoArt.IncludeArtifacts = false
	ovNoArt.AvailH = 1400
	_ = threadcore.ComputeOverviewViewportFit(ovNoArt)
	if lim := threadcore.ComputeOverviewViewportFit(threadcore.OverviewViewportFitInput{AvailH: nan}); lim != (threadcore.OverviewAutoLimits{}) {
		t.Fatalf("NaN overview availH = %+v", lim)
	}

	ovIn.AvailH = 2400
	ovLim := threadcore.ComputeOverviewViewportFit(ovIn)
	if !cOpen || !fOpen || !aOpen || ovLim.Commits != 0 || ovLim.Files != 0 || ovLim.Artifacts != 0 {
		t.Fatalf("tall 2400px Overview should expand all: open=(%v,%v,%v) lim=%+v", cOpen, fOpen, aOpen, ovLim)
	}

	// Steady-state zero allocations for viewport-fit hot paths.
	if allocs := testing.AllocsPerRun(50, func() {
		threadcore.FitViewportSections(secs, threadcore.ViewportFitConfig{Remaining: 90, MinQuota: 2, MaxQuota: 5})
	}); allocs != 0 {
		t.Fatalf("FitViewportSections allocs = %v, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(50, func() {
		_ = threadcore.ComputeGitAutoCommitLimit(gitIn)
	}); allocs != 0 {
		t.Fatalf("ComputeGitAutoCommitLimit allocs = %v, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(50, func() {
		_ = threadcore.ComputeCollabAutoLimits(collabIn)
	}); allocs != 0 {
		t.Fatalf("ComputeCollabAutoLimits allocs = %v, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(50, func() {
		_ = threadcore.ComputeOverviewViewportFit(ovIn)
	}); allocs != 0 {
		t.Fatalf("ComputeOverviewViewportFit allocs = %v, want 0", allocs)
	}
}
