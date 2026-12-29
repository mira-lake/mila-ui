package threadcore

import (
	"math"
	"slices"
	"testing"
)

func syncReviewFiles(tr *ChangesReviewTracker, viewed map[string]string, expanded *map[string]bool, files ...ChangeFileMeta) {
	dup := DuplicateStagedPaths(len(files), true, func(i int) (string, bool) { return files[i].Path, files[i].Staged })
	tr.SyncRevisions(viewed, expanded, len(files), true, dup, func(i int) ChangeFileMeta { return files[i] }, nil)
	live, raw := map[ChangeEntryKey]bool{}, map[ChangeEntryKey]bool{}
	for _, f := range files {
		live[ChangeEntryKeyOf(f.Path, f.Staged, true, dup)] = true
		raw[ChangeEntryKey{Path: f.Path, Staged: f.Staged}] = true
	}
	tr.PruneStale(live, raw)
}

func TestViewedHostRevision(t *testing.T) {
	var tr ChangesReviewTracker
	var v map[string]string
	tr.SetFileViewed(&v, "f", "old", false, true)
	tr.SetViewed(&v, "f", "new", true)
	if !IsViewed(v, "f", "new") || tr.IsFileViewed(v, "f", "old", false) || tr.ReviewedCount(v, 1, func(int) (string, string, bool) { return "f", "new", false }) != 1 {
		t.Error("host revision did not replace row mark")
	}
	var e map[string]bool
	a, b := ChangeFileMeta{Path: "g", Revision: "a"}, ChangeFileMeta{Path: "g", Revision: "b", Staged: true}
	syncReviewFiles(&tr, v, &e, a, b)
	tr.SetFileViewed(&v, "g", "a", false, true)
	tr.SetViewed(&v, "g", "b", true)
	if !tr.IsFileViewed(v, "g", "a", false) || !tr.IsFileViewed(v, "g", "b", true) {
		t.Error("host write lost a distinct side")
	}
	tr.SetFileViewed(&v, "h", "same", true, true)
	tr.SetViewed(&v, "h", "same", true)
	if tr.IsFileViewed(v, "h", "same", false) {
		t.Error("echo checked both sides")
	}
}

func TestReviewSplitAndMerge(t *testing.T) {
	for _, reverse := range []bool{true, false} {
		var tr ChangesReviewTracker
		var v map[string]string
		var e map[string]bool
		a, b := ChangeFileMeta{Path: "f", Revision: "a"}, ChangeFileMeta{Path: "f", Staged: true, Revision: "b"}
		syncReviewFiles(&tr, v, &e, b)
		tr.SetFileViewed(&v, "f", "b", true, true)
		tr.SetEntryExpanded(&e, ChangeEntryKey{Path: "f"}, false, true)
		if reverse {
			syncReviewFiles(&tr, v, &e, b, a)
		} else {
			syncReviewFiles(&tr, v, &e, a, b)
		}
		if e["f"] || tr.ResolveEntryExpanded(e, ChangeEntryKey{Path: "f", Staged: true}) {
			t.Error("split reopened unchanged rows")
		}
		tr.SetExpanded(&e, "f", false)
		tr.SetEntryExpanded(&e, ChangeEntryKey{Path: "f", Staged: true}, false, true)
		b.Revision = "next"
		syncReviewFiles(&tr, v, &e, b)
		if !e["f"] {
			t.Error("merged staged revision did not reopen")
		}
	}
}

func TestReviewExpansionIndependent(t *testing.T) {
	for _, start := range []bool{false, true} {
		for _, first := range []bool{false, true} {
			var tr ChangesReviewTracker
			e := map[string]bool{"f": start}
			syncReviewFiles(&tr, nil, &e, ChangeFileMeta{Path: "f"}, ChangeFileMeta{Path: "f", Staged: true})
			tr.SetEntryExpanded(&e, ChangeEntryKey{Path: "f", Staged: first}, !start, false)
			if tr.ResolveEntryExpanded(e, ChangeEntryKey{Path: "f", Staged: !first}) != start {
				t.Errorf("toggle staged=%t changed sibling from %t", first, start)
			}
			tr.SetExpanded(&e, "f", !start)
			if tr.ResolveEntryExpanded(e, ChangeEntryKey{Path: "f", Staged: true}) == start {
				t.Error("path toggle missed staged")
			}
		}
	}
}

func TestReviewSurvivorAfterEmptySnapshot(t *testing.T) {
	for _, staged := range []bool{true, false} {
		for _, reverse := range []bool{true, false} {
			var tr ChangesReviewTracker
			var v map[string]string
			var e map[string]bool
			a, b := ChangeFileMeta{Path: "f", Staged: staged, Revision: "a"}, ChangeFileMeta{Path: "f", Staged: !staged, Revision: "b"}
			syncReviewFiles(&tr, v, &e, a, b)
			pair := []ChangeFileMeta{a, b}
			if reverse {
				slices.Reverse(pair)
			}
			for _, f := range pair {
				tr.SetFileViewed(&v, "f", f.Revision, f.Staged, true)
			}
			syncReviewFiles(&tr, v, &e, a)
			syncReviewFiles(&tr, v, &e)
			syncReviewFiles(&tr, v, &e, a)
			if v["f"] != pair[1].Revision || !tr.IsFileViewed(v, "f", "a", staged) || tr.IsFileViewed(v, "f", "b", staged) {
				t.Errorf("staged=%t reverse=%t lost surviving revision", staged, reverse)
			}
			clear(v)
			if tr.IsFileViewed(v, "f", "a", staged) {
				t.Error("host clear ignored")
			}
		}
	}
}

func TestChangeQueryBoundaries(t *testing.T) {
	for _, options := range [][]ChangeScope{{"", ChangeScopeBranch}, {""}} {
		list, active := ResolveChangeScopes("", options)
		if active == "" || active != ActiveChangeScope("", options) || !slices.Contains(list, active) {
			t.Errorf("%q => %q %q", options, list, active)
		}
	}
	if StepNoteIndex(1, math.MaxInt, 0) != 1 || StepNoteIndex(0, math.MaxInt, math.MinInt) != math.MaxInt-1 || StepNoteIndex(math.MaxInt-1, math.MaxInt, 1) != 0 {
		t.Error("wrapped note index overflow")
	}
	for _, ids := range [][]string{{"2", "", "v3"}, {"", "1", "v3"}} {
		idx, _, _ := ActiveRevisionIndex("a", len(ids), func(i int) string { return ids[i] }, map[string]string{"a": ids[0] + ids[1]})
		if ids[idx] == "" {
			t.Error("anonymous revision masked exact selection")
		}
	}
}

func TestViewedHostReassertsPrunedRevision(t *testing.T) {
	var tr ChangesReviewTracker
	var v map[string]string
	var e map[string]bool
	a := ChangeFileMeta{Path: "f", Revision: "a"}
	b := ChangeFileMeta{Path: "f", Revision: "b", Staged: true}
	syncReviewFiles(&tr, v, &e, a, b)
	tr.SetFileViewed(&v, "f", "a", false, true)
	tr.SetFileViewed(&v, "f", "b", true, true)
	syncReviewFiles(&tr, v, &e, a)
	syncReviewFiles(&tr, v, &e, a, b)
	tr.SetViewed(&v, "f", "b", true)
	if !tr.IsFileViewed(v, "f", "b", true) || !tr.IsFileViewed(v, "f", "a", false) {
		t.Fatal("explicit host write confused with an echo")
	}
}

func TestViewedEmptyRevisionTransition(t *testing.T) {
	var tr ChangesReviewTracker
	var v map[string]string
	var e map[string]bool
	f := ChangeFileMeta{Path: "f"}
	syncReviewFiles(&tr, v, &e, f)
	tr.SetFileViewed(&v, "f", "", false, true)
	tr.SetEntryExpanded(&e, ChangeEntryKey{Path: "f"}, false, true)
	f.Revision = "*"
	syncReviewFiles(&tr, v, &e, f)
	if !e["f"] || tr.IsFileViewed(v, "f", "*", false) {
		t.Fatal("literal revision did not supersede the empty revision")
	}
}

func TestViewedHostMarksOnlyRemainingSide(t *testing.T) {
	for _, rev := range []string{"r1", ""} {
		for _, staged := range []bool{false, true} {
			var tr ChangesReviewTracker
			var viewed map[string]string
			var expanded map[string]bool
			live := ChangeFileMeta{Path: "f", Revision: rev, Staged: staged}
			gone := ChangeFileMeta{Path: "f", Revision: rev, Staged: !staged}
			syncReviewFiles(&tr, viewed, &expanded, live, gone)
			tr.SetFileViewed(&viewed, "f", rev, gone.Staged, true)
			syncReviewFiles(&tr, viewed, &expanded, live)
			if !IsViewed(viewed, "f", rev) || tr.IsFileViewed(viewed, "f", rev, staged) {
				t.Fatal("pruning changed the host mark or transferred it to the surviving side")
			}
			tr.SetViewed(&viewed, "f", rev, true)
			count := tr.ReviewedCount(viewed, 1, func(int) (string, string, bool) { return "f", rev, staged })
			if count != 1 || !tr.IsFileViewed(viewed, "f", rev, staged) {
				t.Errorf("revision=%q staged=%t host write left %d/1 reviewed", rev, staged, count)
			}
		}
	}
}

func TestReviewMergeInheritsUnchangedStagedExpansion(t *testing.T) {
	for _, open := range []bool{true, false} {
		var tr ChangesReviewTracker
		expanded := map[string]bool{"f": !open}
		staged := ChangeFileMeta{Path: "f", Staged: true, Revision: "stable"}
		syncReviewFiles(&tr, nil, &expanded, ChangeFileMeta{Path: "f", Revision: "other"}, staged)
		tr.SetEntryExpanded(&expanded, ChangeEntryKey{Path: "f", Staged: true}, open, false)
		tr.SyncRevisions(nil, &expanded, 1, true, nil, func(int) ChangeFileMeta { return staged }, nil)
		if got, ok := expanded["f"]; !ok || got != open {
			t.Errorf("merged expansion = %v, want %t", expanded, open)
		}
		if _, ok := tr.expandedStaged["f"]; ok {
			t.Error("staged override survived the merge")
		}
	}
}

func TestSetFileViewedPreservesHostViewedOtherSide(t *testing.T) {
	t.Run("distinct-revisions-set-file-viewed", func(t *testing.T) {
		var tr ChangesReviewTracker
		viewed := map[string]string{"f": "r1"}
		var expanded map[string]bool
		regular := ChangeFileMeta{Path: "f", Revision: "r1", Staged: false}
		staged := ChangeFileMeta{Path: "f", Revision: "r2", Staged: true}
		syncReviewFiles(&tr, viewed, &expanded, regular, staged)

		tr.SetFileViewed(&viewed, "f", "r2", true, true)
		files := []ChangeFileMeta{regular, staged}
		count := tr.ReviewedCount(viewed, len(files), func(i int) (string, string, bool) {
			return files[i].Path, files[i].Revision, files[i].Staged
		})
		if !tr.IsFileViewed(viewed, "f", "r1", false) || !tr.IsFileViewed(viewed, "f", "r2", true) || count != 2 {
			t.Fatalf("SetFileViewed dropped regular viewed mark: regular=%v staged=%v count=%d",
				tr.IsFileViewed(viewed, "f", "r1", false), tr.IsFileViewed(viewed, "f", "r2", true), count)
		}
	})

	t.Run("distinct-revisions-via-set-viewed", func(t *testing.T) {
		var tr ChangesReviewTracker
		viewed := map[string]string{"f": "r1"}
		var expanded map[string]bool
		regular := ChangeFileMeta{Path: "f", Revision: "r1", Staged: false}
		staged := ChangeFileMeta{Path: "f", Revision: "r2", Staged: true}
		syncReviewFiles(&tr, viewed, &expanded, regular, staged)

		tr.SetViewed(&viewed, "f", "r2", true)
		if !tr.IsFileViewed(viewed, "f", "r1", false) || !tr.IsFileViewed(viewed, "f", "r2", true) {
			t.Fatalf("SetViewed dropped regular viewed mark: regular=%v staged=%v",
				tr.IsFileViewed(viewed, "f", "r1", false), tr.IsFileViewed(viewed, "f", "r2", true))
		}
	})

	t.Run("identical-revisions-unmark-one-side", func(t *testing.T) {
		var tr ChangesReviewTracker
		viewed := map[string]string{"f": "r1"}
		var expanded map[string]bool
		regular := ChangeFileMeta{Path: "f", Revision: "r1", Staged: false}
		staged := ChangeFileMeta{Path: "f", Revision: "r1", Staged: true}
		syncReviewFiles(&tr, viewed, &expanded, regular, staged)

		tr.SetFileViewed(&viewed, "f", "r1", true, false)
		files := []ChangeFileMeta{regular, staged}
		count := tr.ReviewedCount(viewed, len(files), func(i int) (string, string, bool) {
			return files[i].Path, files[i].Revision, files[i].Staged
		})
		if !tr.IsFileViewed(viewed, "f", "r1", false) || tr.IsFileViewed(viewed, "f", "r1", true) || count != 1 {
			t.Fatalf("unmarking staged side dropped regular viewed mark: regular=%v staged=%v count=%d",
				tr.IsFileViewed(viewed, "f", "r1", false), tr.IsFileViewed(viewed, "f", "r1", true), count)
		}
	})
}

func TestReviewFollowsUniqueStagingMove(t *testing.T) {
	var tr ChangesReviewTracker
	var viewed map[string]string
	var expanded map[string]bool
	f := ChangeFileMeta{Path: "a", Revision: "r1", NewText: "reviewed"}
	syncReviewFiles(&tr, viewed, &expanded, f)
	tr.SetFileViewed(&viewed, f.Path, f.Revision, false, true)
	for _, stage := range []bool{true, false} {
		f.Staged = stage
		syncReviewFiles(&tr, viewed, &expanded, f)
		if !tr.IsFileViewed(viewed, f.Path, f.Revision, stage) {
			t.Errorf("lost mark after staged=%v", stage)
		}
	}
	f.Staged = true
	f.Revision = "r2"
	f.NewText = "new"
	syncReviewFiles(&tr, viewed, &expanded, f)
	if tr.IsFileViewed(viewed, f.Path, f.Revision, true) {
		t.Error("inherited mark after edit")
	}
}

func TestReviewStagingMoveChecksWorkspaceAndPartialCounts(t *testing.T) {
	t.Run("root-and-size", func(t *testing.T) {
		var tr ChangesReviewTracker
		var viewed map[string]string
		var expanded map[string]bool
		f := ChangeFileMeta{RootPath: "/one", Scope: ChangeScopeUncommitted, Path: "a", Kind: ChangeFileBinary, Revision: "1", ByteSizeHint: 100}
		syncReviewFiles(&tr, viewed, &expanded, f)
		tr.SetFileViewed(&viewed, f.Path, f.Revision, false, true)
		f.RootPath = "/two"
		f.Staged = true
		f.ByteSizeHint = 200
		syncReviewFiles(&tr, viewed, &expanded, f)
		if tr.IsFileViewed(viewed, f.Path, f.Revision, true) {
			t.Fatal("viewed mark crossed workspace root")
		}
	})
	t.Run("partial-diff-counts", func(t *testing.T) {
		var tr ChangesReviewTracker
		var viewed map[string]string
		var expanded map[string]bool
		f := ChangeFileMeta{Path: "a.txt", OldText: "base\n", Added: 1}
		syncReviewFiles(&tr, viewed, &expanded, f)
		tr.SetFileViewed(&viewed, f.Path, f.Revision, false, true)
		f.Staged = true
		f.Added = 3
		syncReviewFiles(&tr, viewed, &expanded, f)
		if tr.IsFileViewed(viewed, f.Path, f.Revision, true) {
			t.Fatal("viewed mark followed modified partial diff")
		}
	})
}

func TestReviewOriginAndContentRules(t *testing.T) {
	t.Run("same-side-root-and-scope-clear-row-mark-keep-host-api", func(t *testing.T) {
		var tr ChangesReviewTracker
		var viewed map[string]string
		var expanded map[string]bool
		f := ChangeFileMeta{RootPath: "/one", Scope: ChangeScopeUncommitted, Path: "a", Kind: ChangeFileBinary, Revision: "1", ByteSizeHint: 100}
		syncReviewFiles(&tr, viewed, &expanded, f)
		tr.SetFileViewed(&viewed, f.Path, f.Revision, false, true)
		f.RootPath = "/two"
		syncReviewFiles(&tr, viewed, &expanded, f)
		if tr.IsFileViewed(viewed, f.Path, f.Revision, false) {
			t.Fatal("same-side viewed mark crossed workspace root")
		}
		// Explicit host SetViewed in the new root still takes effect.
		tr.SetViewed(&viewed, f.Path, f.Revision, true)
		if !tr.IsFileViewed(viewed, f.Path, f.Revision, false) {
			t.Fatal("explicit host SetViewed failed after root switch")
		}
		// Mark via row action, then switch scope.
		tr.SetFileViewed(&viewed, f.Path, f.Revision, false, true)
		f.Scope = ChangeScopeBranch
		syncReviewFiles(&tr, viewed, &expanded, f)
		if tr.IsFileViewed(viewed, f.Path, f.Revision, false) {
			t.Fatal("same-side viewed mark crossed scope")
		}
	})

	t.Run("full-text-ignores-hints-partial-modified-blocks-move", func(t *testing.T) {
		fullA := MakeChangeFileIdentity(ChangeFileMeta{
			Path: "a", Kind: changeFileModified, OldText: "old", NewText: "new",
		}, true)
		fullB := MakeChangeFileIdentity(ChangeFileMeta{
			Path: "a", Kind: changeFileModified, OldText: "old", NewText: "new",
			Staged: true, Added: 1, Deleted: 1, LineCountHint: 1, ByteSizeHint: 3,
		}, true)
		if !fullA.FullText || !fullA.SameContent(fullB, true, true) {
			t.Fatal("full-text identity should ignore display hints and allow staging move")
		}
		partialOld := MakeChangeFileIdentity(ChangeFileMeta{
			Path: "a", Kind: changeFileModified, OldText: "old", Deleted: 1,
		}, true)
		partialOldStaged := MakeChangeFileIdentity(ChangeFileMeta{
			Path: "a", Kind: changeFileModified, OldText: "old", Deleted: 1, Staged: true,
		}, true)
		if partialOld.FullText || partialOld.SameContent(partialOldStaged, true, true) {
			t.Fatal("modified single-side text must not migrate across staging")
		}
		addedA := MakeChangeFileIdentity(ChangeFileMeta{
			Path: "a", Kind: changeFileAdded, NewText: "new", Added: 1,
		}, true)
		addedB := MakeChangeFileIdentity(ChangeFileMeta{
			Path: "a", Kind: changeFileAdded, NewText: "new", Added: 1, Staged: true,
		}, true)
		if !addedA.FullText || !addedA.SameContent(addedB, true, true) {
			t.Fatal("whole-file added diff should migrate across staging")
		}
		noStageA := MakeChangeFileIdentity(ChangeFileMeta{
			Path: "a", Kind: changeFileModified, OldText: "old", NewText: "new", Staged: false,
		}, false)
		noStageB := MakeChangeFileIdentity(ChangeFileMeta{
			Path: "a", Kind: changeFileModified, OldText: "old", NewText: "new", Staged: true,
		}, false)
		if noStageA != noStageB {
			t.Fatal("AllowStaging=false must normalize Staged to false")
		}
	})
}
