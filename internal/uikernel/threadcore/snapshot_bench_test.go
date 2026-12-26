package threadcore

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func BenchmarkSnapshots(b *testing.B) {
	ids := make([]string, 10000)
	for i := range ids {
		ids[i] = strconv.Itoa(i)
	}
	idAt := func(i int) string { return ids[i] }
	b.Run("Notes", func(b *testing.B) {
		for b.Loop() {
			IndexReviewNoteIndicesByKey(len(ids), 1, true, nil, func(i int) (string, bool) { return ids[i], false }, func(int) (string, *bool) { return "0", nil })
		}
	})
	b.Run("Artifacts", func(b *testing.B) {
		for b.Loop() {
			PrepareArtifacts(1000, idAt, func(int) time.Time { return time.Time{} })
		}
	})
	b.Run("Grow", func(b *testing.B) {
		for b.Loop() {
			var ints []int
			var marks []uint32
			for n := 1; n <= 1000; n++ {
				ints = ensureIntSlice(ints, n, -1)
				marks = ensureUint32Slice(marks, n)
			}
		}
	})
	b.Run("Filter", func(b *testing.B) {
		var p CollabPlanner
		plan := p.Build(100, "", func(i int) CollabMemberMeta { return CollabMemberMeta{ID: ids[i], Title: "任务 Task 1"} })
		p.Filter(plan, "TASK")
		for b.Loop() {
			p.Filter(plan, "TASK")
		}
	})
	b.Run("Cards", func(b *testing.B) {
		p := CompanionPrefs{Order: ids[:100]}
		for b.Loop() {
			NormalizeCompanionPrefs(&p, 100, idAt, nil)
			OrderCompanionItemIndices(&p, 100, idAt)
		}
	})
	b.Run("CustomOrder", func(b *testing.B) {
		p := CompanionPrefs{Order: ids[1:80]}
		for b.Loop() {
			OrderCompanionItemIndices(&p, 100, idAt)
		}
	})
	b.Run("Prune", func(b *testing.B) {
		keys := []string{"a"}
		m := map[string]bool{"a": true}
		for b.Loop() {
			PruneStringKeys(keys, m)
		}
	})
	b.Run("Hold", func(b *testing.B) {
		nodes := make([]CollabTreeNode, 4000)
		for i := range nodes {
			nodes[i].Entry.Key.ID = ids[i]
			nodes[i].Children = []CollabTreeNode{{Entry: CollabEntry{Key: CollabKey{ID: ids[i+4000]}}}}
		}
		var h CollabOrderHold
		h.Apply(false, "x", nodes)
		h.Apply(true, "x", nodes)
		for b.Loop() {
			h.Apply(true, "x", nodes)
		}
	})
	b.Run("Commits", func(b *testing.B) {
		for b.Loop() {
			seen := make(map[string]bool, 1000)
			for i := range 1000 {
				UniqueCommitItemID("abc", "", i, seen)
			}
		}
	})
	b.Run("Short", func(b *testing.B) {
		s := strings.Repeat("a", 100000)
		for b.Loop() {
			ShortCommitSHA(s, "")
		}
	})
	b.Run("Tree", func(b *testing.B) {
		paths := make([]string, 1000)
		for i := range paths {
			paths[i] = strings.Repeat("a/", 100) + ids[i]
		}
		for b.Loop() {
			if got := OverviewVisibleTreeRows(len(paths), func(i int) string { return paths[i] }); got != 1100 {
				b.Fatal(got)
			}
		}
	})
	b.Run("Limits", func(b *testing.B) {
		const n = 1000000
		for b.Loop() {
			if got := ComputeCollabAutoLimits(CollabViewportFitInput{AvailH: 28 * n, RowStepH: 28, MoreRowHeight: 28, ContextCount: n, SubagentCount: n, ChildRowCount: n}); got.Context != 333332 {
				b.Fatal(got)
			}
		}
	})
}

func TestSnapshotAllocations(t *testing.T) {
	for _, query := range []string{"TASK", "任务", strings.Repeat("a", 257)} {
		var p CollabPlanner
		plan := p.Build(1, "", func(int) CollabMemberMeta { return CollabMemberMeta{Title: "任务 Task " + strings.Repeat("A", 300)} })
		if got := testing.AllocsPerRun(10, func() {
			f, _ := p.Filter(plan, query)
			if len(f.Dispatched) != 1 {
				t.Fatal("missing match")
			}
		}); got != 0 {
			t.Errorf("filter allocations %v", got)
		}
	}
	if got := testing.AllocsPerRun(3, func() {
		var s []int
		var u []uint32
		for n := 1; n <= 100; n++ {
			s = ensureIntSlice(s, n, -1)
			u = ensureUint32Slice(u, n)
		}
	}); got > 30 {
		t.Errorf("slice growth allocations %v", got)
	}
	ids := make([]string, 1000)
	for i := range ids {
		ids[i] = strconv.Itoa(i)
	}
	if got := testing.AllocsPerRun(3, func() {
		IndexReviewNoteIndicesByKey(len(ids), 1, true, nil, func(i int) (string, bool) { return ids[i], false }, func(int) (string, *bool) { return "0", nil })
	}); got > 50 {
		t.Errorf("sparse note allocations %v", got)
	}
	p := CompanionPrefs{Order: ids[:100]}
	if got := testing.AllocsPerRun(3, func() { OrderCompanionItemIndices(&p, 100, func(i int) string { return ids[i] }) }); got != 0 {
		t.Errorf("card allocations %v", got)
	}
	keys := []string{"a"}
	m := map[string]bool{"a": true}
	if got := testing.AllocsPerRun(3, func() {
		PruneStringKeys(keys, m)
	}); got != 0 {
		t.Errorf("prune allocations %v", got)
	}
	calls := 0
	PrepareArtifacts(100, func(i int) string { calls++; return ids[i] }, func(int) time.Time { return time.Time{} })
	if calls != 100 {
		t.Errorf("artifact ID reads %d", calls)
	}
}

func TestRepeatedCommitIDs(t *testing.T) {
	seen := map[string]bool{}
	for i, id := range []string{"a", "a#1", "a", "a#2", "a"} {
		got := UniqueCommitItemID(id, "", i, seen)
		if len(seen) != i+1 || !seen[got] || i == 2 && got != "a#2" {
			t.Fatalf("commit %d got %q, seen %v", i, got, seen)
		}
	}
	const n = 500
	allocs := testing.AllocsPerRun(3, func() {
		seen := make(map[string]bool, n)
		for i := range n {
			got := UniqueCommitItemID("", "abc", i, seen)
			if i > 0 && got != "abc#"+strconv.Itoa(i) {
				t.Fatalf("commit %d got %q", i, got)
			}
		}
	})
	if allocs > n*30 {
		t.Errorf("repeated commit allocations %v", allocs)
	}
}
