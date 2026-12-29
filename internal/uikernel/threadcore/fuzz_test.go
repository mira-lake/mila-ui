package threadcore_test

import (
	"math"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
)

func FuzzChangesQueryAndReviewTracker(f *testing.F) {
	f.Add("pkg/foo_test.go", "go.sum", "中文.min.js", "  FOO ", true, uint8(3), int16(-5), int16(12))
	f.Add("", "a/b.go", "a/b.go", "", false, uint8(0), int16(10), int16(2))
	f.Add("src/main.go", "src/main.go", "vendor/x.pb.go", "main", true, uint8(40), int16(0), int16(0))

	f.Fuzz(func(t *testing.T, p0, p1, p2, query string, allowStaging bool, maxCap uint8, startLine, endLine int16) {
		if len(p0) > 256 || len(p1) > 256 || len(p2) > 256 || len(query) > 256 {
			return
		}
		entries := []threadcore.ChangeFileMeta{
			{Path: p0, BaseName: threadcore.PathBaseOrTitle(p0, ""), Revision: "r1", Staged: false, IsTest: true, Added: 3, Deleted: 1},
			{Path: p1, BaseName: threadcore.PathBaseOrTitle(p1, ""), Revision: "r1", Staged: true, Added: 10, Deleted: 0},
			{Path: p2, BaseName: threadcore.PathBaseOrTitle(p2, ""), Revision: "r2", Staged: false, IsGenerated: maxCap&1 != 0, Added: 0, Deleted: 5},
		}
		keyAt := func(i int) (string, bool) { return entries[i].Path, entries[i].Staged }
		deduped, clean := threadcore.DedupeChangeFileIndices(len(entries), allowStaging, keyAt)
		if !clean {
			seen := make(map[threadcore.ChangeEntryKey]bool, len(deduped))
			for _, idx := range deduped {
				if idx < 0 || idx >= len(entries) || entries[idx].Path == "" {
					t.Fatalf("invalid deduped index %d", idx)
				}
				k := threadcore.ChangeEntryKey{Path: entries[idx].Path, Staged: allowStaging && entries[idx].Staged}
				if seen[k] {
					t.Fatalf("duplicate key survived DedupeChangeFileIndices: %+v", k)
				}
				seen[k] = true
			}
		}

		dups := threadcore.DuplicateStagedPaths(len(entries), allowStaging, keyAt)
		filtered, _ := threadcore.FilterChangeFileIndices(len(entries), maxCap&2 != 0, query, func(i int) (string, bool) {
			return entries[i].Path, entries[i].IsTest
		})
		for _, idx := range filtered {
			if idx < 0 || idx >= len(entries) {
				t.Fatalf("FilterChangeFileIndices out of range: %d", idx)
			}
		}
		normal, noise, _ := threadcore.SplitNoiseChangeFileIndices(len(entries), true, func(i int) (string, string, bool) {
			return entries[i].Path, entries[i].BaseName, entries[i].IsGenerated
		})
		if len(normal)+len(noise) > len(entries) {
			t.Fatalf("SplitNoiseChangeFileIndices overflow: %d+%d > %d", len(normal), len(noise), len(entries))
		}
		staged, unstaged := threadcore.PartitionChangeFileIndices(len(entries), keyAt)
		if len(staged)+len(unstaged) > len(entries) {
			t.Fatalf("PartitionChangeFileIndices overflow: %d+%d > %d", len(staged), len(unstaged), len(entries))
		}
		if found := threadcore.FindChangeFileIndex(len(entries), p1, true, allowStaging, keyAt); found < -1 || found >= len(entries) {
			t.Fatalf("FindChangeFileIndex out of range: %d", found)
		}

		lo, hi := threadcore.NormalizeLineRange(int(startLine), int(endLine))
		if lo < 0 || hi < lo {
			t.Fatalf("NormalizeLineRange(%d, %d) = (%d, %d)", startLine, endLine, lo, hi)
		}

		var tr threadcore.ChangesReviewTracker
		viewed := map[string]string{}
		expanded := map[string]bool{}
		for _, e := range entries {
			tr.SetFileViewed(&viewed, e.Path, e.Revision, e.Staged, true)
		}
		if rc := tr.ReviewedCount(viewed, len(entries), func(i int) (string, string, bool) {
			return entries[i].Path, entries[i].Revision, entries[i].Staged
		}); rc < 0 || rc > len(entries) {
			t.Fatalf("ReviewedCount = %d out of [0, %d]", rc, len(entries))
		}
		tr.SyncRevisions(viewed, &expanded, len(entries), allowStaging, dups, func(i int) threadcore.ChangeFileMeta { return entries[i] }, nil)
		_ = threadcore.ComputeDiffStatsExtremes(len(entries), func(i int) (string, threadcore.ChangeFileKind, uint64, uint64) {
			return entries[i].Path, entries[i].Kind, entries[i].Added, entries[i].Deleted
		})

		pool := make([]threadcore.DiffPoolEntryMeta, len(entries))
		for i, e := range entries {
			pool[i] = threadcore.DiffPoolEntryMeta{Key: threadcore.ChangeEntryKey{Path: e.Path, Staged: e.Staged}, LastUsed: uint64(i + 1)}
		}
		evictCount := 0
		threadcore.EvictCollapsedPool(pool, int(maxCap), func(threadcore.ChangeEntryKey) { evictCount++ })
		wantEvict := max(0, len(entries)-int(maxCap))
		if evictCount != wantEvict {
			t.Fatalf("EvictCollapsedPool evicted %d, want %d", evictCount, wantEvict)
		}
	})
}

func FuzzCollabPlannerHoldAndOverview(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7}, "cur", "work", true)
	f.Add([]byte{4, 3, 2, 1, 0, 255, 128, 64}, "", "", false)
	f.Add([]byte{1, 1, 1, 1}, "n0", "n", true)

	rels := []threadcore.CollabRelation{
		threadcore.CollabRelationParent,
		threadcore.CollabRelationCurrent,
		threadcore.CollabRelationSibling,
		threadcore.CollabRelationChildSession,
		threadcore.CollabRelationSubagent,
		"",
	}
	subs := []threadcore.CollabSubscription{
		"",
		threadcore.CollabSubscriptionSubscribed,
		threadcore.CollabSubscriptionUnwatched,
	}
	tones := []threadcore.SessionTone{
		"",
		threadcore.SessionToneIdle,
		threadcore.SessionToneRunning,
		threadcore.SessionToneWaiting,
		threadcore.SessionToneError,
		threadcore.SessionToneInterrupting,
		threadcore.SessionToneAgents,
		threadcore.SessionToneHibernated,
		threadcore.SessionToneOffline,
	}

	f.Fuzz(func(t *testing.T, spec []byte, currentID, query string, hovered bool) {
		if len(query) > 128 || len(currentID) > 64 {
			return
		}
		count := min(len(spec)/2, 16)
		ids := []string{"", "cur", "n0", "n1", "n2", "n3", "n4", "n5"}
		members := make([]threadcore.CollabMemberMeta, count)
		ovMeta := make([]threadcore.OverviewCollabMeta, count)
		t0 := time.Unix(2000, 0)
		for i := range count {
			a, b := spec[2*i], spec[2*i+1]
			id := ids[int(a)%len(ids)]
			parent := ids[int(b)%len(ids)]
			members[i] = threadcore.CollabMemberMeta{
				ID:           id,
				ParentID:     parent,
				Title:        "title-" + id,
				Relation:     rels[int(a>>3)%len(rels)],
				Subscription: subs[int(b>>3)%len(subs)],
				Tone:         tones[int(a>>5)%len(tones)],
				QueuePaused:  b&0x40 != 0,
				Completed:    b&0x80 != 0,
				StartedAt:    t0,
			}
			ovMeta[i] = threadcore.OverviewCollabMeta{ID: id, ParentID: parent, Title: "title-" + id}
		}

		var planner threadcore.CollabPlanner
		plan := planner.Build(len(members), currentID, func(i int) threadcore.CollabMemberMeta { return members[i] })
		activeCount := 0
		for _, node := range plan.Dispatched {
			activeCount++
			for _, ch := range node.Children {
				activeCount++
				if len(ch.Children) != 0 {
					t.Fatalf("Layer-3 node must never expand children (3-layer cap violated): %+v", ch)
				}
			}
		}
		if activeCount != plan.ActiveCount {
			t.Fatalf("ActiveCount=%d != counted tree nodes %d", plan.ActiveCount, activeCount)
		}

		filt, _ := planner.Filter(plan, query)
		cs, sa := planner.SplitDispatched(filt.Dispatched)
		if len(cs)+len(sa) != len(filt.Dispatched) {
			t.Fatalf("SplitDispatched lost nodes: %d+%d != %d", len(cs), len(sa), len(filt.Dispatched))
		}
		_ = threadcore.ComputeCollabColumns(filt, cs, sa, true, true, t0.Add(time.Hour), 30, 50)

		var hold threadcore.CollabOrderHold
		_ = hold.Apply(!hovered, plan.CurrentID, plan.Dispatched)
		held := hold.Apply(hovered, plan.CurrentID, plan.Dispatched)
		if len(held) != len(plan.Dispatched) {
			t.Fatalf("CollabOrderHold changed root count: %d != %d", len(held), len(plan.Dispatched))
		}

		ovIdx := threadcore.BuildOverviewCollabIndex(len(ovMeta), func(i int) threadcore.OverviewCollabMeta { return ovMeta[i] })
		_ = threadcore.CountVisibleOverviewCollabs(ovIdx, func(string) bool { return true })
		_, _ = threadcore.ProjectOverviewCollab(ovIdx, query, func(id string) string { return "title-" + id })
		_ = threadcore.OverviewCollabAncestors(len(ovMeta), func(i int) threadcore.OverviewCollabMeta { return ovMeta[i] }, "n0")
	})
}

func FuzzArtifactsPathsAndFiles(f *testing.F) {
	f.Add("dir/sub/file.md", "中文🚀预览文本", "  file ", int16(10), float32(200), int8(1))
	f.Add("", "", "", int16(0), float32(math.NaN()), int8(-1))
	f.Add(`a\b/c.MARKDOWN`, "1234567890abcdef", "abc", int16(5), float32(50), int8(3))

	f.Fuzz(func(t *testing.T, rawPath, content, query string, maxBytes int16, availW float32, activeIdx int8) {
		if len(rawPath) > 512 || len(content) > 2048 || len(query) > 256 {
			return
		}
		_, _ = threadcore.GitPathParts(rawPath)
		_ = threadcore.PathBaseOrTitle(rawPath, "fallback")
		_ = threadcore.EncodeCompositeKey(rawPath, content)
		_ = threadcore.ResolveFileKind(rawPath, threadcore.FileKindAuto)

		if utf8.ValidString(content) {
			trunc := threadcore.TruncatePreviewContent(content, int(maxBytes))
			if !utf8.ValidString(trunc) {
				t.Fatalf("TruncatePreviewContent broke UTF-8: %q", trunc)
			}
			short := threadcore.ShortCommitSHA(content, "")
			if !utf8.ValidString(short) {
				t.Fatalf("ShortCommitSHA broke UTF-8: %q", short)
			}
		}

		t0 := time.Unix(3000, 0)
		ids := []string{"", rawPath, rawPath, "other"}
		times := []time.Time{time.Time{}, t0, t0.Add(time.Minute), t0.Add(-time.Minute)}
		ordered, byID := threadcore.PrepareArtifacts(len(ids), func(i int) string { return ids[i] }, func(i int) time.Time { return times[i] })
		for _, idx := range ordered {
			if idx < 0 || idx >= len(ids) {
				t.Fatalf("PrepareArtifacts out-of-range index %d", idx)
			}
		}
		for id, idx := range byID {
			if id == "" || idx < 0 || idx >= len(ids) || ids[idx] != id {
				t.Fatalf("PrepareArtifacts byID inconsistent: %q -> %d", id, idx)
			}
		}
		_, _ = threadcore.FilterArtifactIndices(len(ids), "", query, nil, func(i int, needle string) bool {
			return threadcore.ArtifactMatchesQuery(ids[i], "", content, "cur", needle, 1, func(int) (string, string, string) {
				return rawPath, content, "go"
			})
		})

		widths := []float32{40, 65, 50, 80, 45}
		tabs, _ := threadcore.ComputeVisibleFileTabs(widths, int(activeIdx), availW, 4, 24, nil)
		if len(tabs) == 0 || len(tabs) > len(widths) {
			t.Fatalf("ComputeVisibleFileTabs invalid len %d", len(tabs))
		}
		for i, idx := range tabs {
			if idx < 0 || idx >= len(widths) {
				t.Fatalf("ComputeVisibleFileTabs index out of range: %d", idx)
			}
			if i > 0 && tabs[i-1]+1 != idx {
				t.Fatalf("ComputeVisibleFileTabs not contiguous: %v", tabs)
			}
		}
	})
}

func FuzzCompanionPrefsAndViewportFit(f *testing.F) {
	f.Add(float32(260), float32(240), float32(180), float32(400), float32(800), float32(300), uint8(10), uint8(1), uint8(3))
	f.Add(float32(math.NaN()), float32(math.Inf(1)), float32(-5), float32(10), float32(math.NaN()), float32(50), uint8(0), uint8(0), uint8(0))
	f.Add(float32(100), float32(200), float32(180), float32(420), float32(math.Inf(1)), float32(200), uint8(40), uint8(3), uint8(0))

	f.Fuzz(func(t *testing.T, pref, defW, minB, maxB, panelW, minSib float32, totalRaw, fromRaw, toRaw uint8) {
		shown, minW, maxW := threadcore.ClampPaneWidth(pref, defW, minB, maxB, panelW, minSib)
		if math.IsNaN(float64(shown)) || math.IsNaN(float64(minW)) || math.IsNaN(float64(maxW)) ||
			math.IsInf(float64(shown), 0) || math.IsInf(float64(minW), 0) || math.IsInf(float64(maxW), 0) ||
			shown < minW || shown > maxW || minW > maxW {
			t.Fatalf("ClampPaneWidth invariant broken: shown=%v min=%v max=%v", shown, minW, maxW)
		}

		total := int(totalRaw % 50)
		gitLim := threadcore.ComputeGitAutoCommitLimit(threadcore.GitViewportFitInput{
			TotalCommits: total, ViewportH: panelW, FallbackH: defW, BottomPadH: minB,
		})
		if gitLim < 0 || (total > 0 && gitLim > total) {
			t.Fatalf("ComputeGitAutoCommitLimit out of range: %d (total=%d)", gitLim, total)
		}
		collabLim := threadcore.ComputeCollabAutoLimits(threadcore.CollabViewportFitInput{
			AvailH: panelW, HeaderH: 36, RowStepH: 28, SectionHeaderH: 24, SectionGapH: 8,
			ContextCount: total, ChildRowCount: total, SubagentCount: total,
		})
		if collabLim.Context < 0 || collabLim.Child < 0 || collabLim.Subagent < 0 {
			t.Fatalf("ComputeCollabAutoLimits negative: %+v", collabLim)
		}
		var cOpen, fOpen, aOpen bool
		ovLim := threadcore.ComputeOverviewViewportFit(threadcore.OverviewViewportFitInput{
			AvailH: panelW, MetaRows: 4, CommitsCount: total, CommitsOpen: &cOpen,
			FilesCount: total, FilesOpen: &fOpen, IncludeArtifacts: true, ArtifactsCount: total, ArtifactsOpen: &aOpen,
		})
		if ovLim.Commits < 0 || ovLim.Files < 0 || ovLim.Artifacts < 0 {
			t.Fatalf("ComputeOverviewViewportFit negative: %+v", ovLim)
		}

		items := []string{"c0", "c1", "c2", "c3", "c4"}
		cp := threadcore.CompanionPrefs{Order: []string{"", "c3", "c1", "c3", "stale"}}
		idAt := func(i int) string { return items[i] }
		threadcore.NormalizeCompanionPrefs(&cp, len(items), idAt, func(i int) bool { return i == 4 })
		indices, inOrder := threadcore.OrderCompanionItemIndices(&cp, len(items), idAt)
		if !inOrder {
			if len(indices) != len(items) {
				t.Fatalf("OrderCompanionItemIndices len = %d, want %d", len(indices), len(items))
			}
		}
		threadcore.ApplyCompanionSubsetMove(&cp, len(items), idAt, int(fromRaw)%len(items), int(toRaw)%len(items))
	})
}
