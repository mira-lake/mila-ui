package threadcore

import (
	"math"
	"testing"
)

func TestPlannerFirstRelationWins(t *testing.T) {
	members := []CollabMemberMeta{{ID: "s", Relation: CollabRelationSibling}, {ID: "s", Relation: CollabRelationCurrent}, {ID: "k", ParentID: "s", Relation: CollabRelationChildSession}}
	var p CollabPlanner
	got := p.Build(len(members), "", func(i int) CollabMemberMeta { return members[i] })
	if got.CurrentID != "" || len(got.Dispatched) != 0 {
		t.Errorf("discarded duplicate influenced current ID %q", got.CurrentID)
	}
}

func TestEpochWrapAfterShrink(t *testing.T) {
	marks := []uint32{2, 2, 2}
	gen := uint32(math.MaxUint32)
	nextEpoch(&gen, marks[:1])
	if marks[2] == nextEpoch(&gen, marks) {
		t.Error("old tail still appears current")
	}
}

func TestBudgetBoundaries(t *testing.T) {
	for _, y := range []float32{0, 64.3} {
		for _, height := range []float32{227, 228} {
			got := ComputeGitAutoCommitLimit(GitViewportFitInput{ViewportY: y, ListY: y + 100, ViewportH: height, ListH: 336, BottomPadH: 16, TotalCommits: 12})
			if got != int(height)-225 {
				t.Errorf("y=%v height=%v got %d", y, height, got)
			}
		}
	}
	FitViewportSections([]ViewportFitSection{{Cost: func(k int) float32 {
		if k != 0 {
			t.Fatalf("unexpected quota %d", k)
		}
		return 1
	}}}, ViewportFitConfig{MinQuota: math.MinInt, MaxQuota: math.MinInt})
}

func TestCollabLimitsAgainstExhaustiveFit(t *testing.T) {
	for _, more := range []float32{0, 28, 63} {
		for height := float32(1); height < 6300; height += 17 {
			in := CollabViewportFitInput{AvailH: height, RowStepH: 28, MoreRowHeight: more, ContextCount: 35, ChildRowCount: 58, SubagentCount: 110}
			var want CollabAutoLimits
			section := func(n int, limit *int, minKeep int) ViewportFitSection {
				return ViewportFitSection{Total: n, Limit: limit, MinKeep: minKeep, Cost: func(k int) float32 {
					if k > 0 && k < n {
						return float32(k)*28 + more
					}
					return float32(n) * 28
				}}
			}
			FitViewportSections([]ViewportFitSection{section(35, &want.Context, 2), section(58, &want.Child, 1), section(110, &want.Subagent, 1)}, ViewportFitConfig{Remaining: height, MinQuota: 2, MaxQuota: 109})
			if got := ComputeCollabAutoLimits(in); got != want {
				t.Fatalf("height=%v more=%v got %v want %v", height, more, got, want)
			}
		}
	}
}

func TestOverviewSharedAncestors(t *testing.T) {
	paths := []string{"a/b/c", "a/x/y", "a/b/d", "a/b/c", "a/e", "f", ""}
	if got := OverviewVisibleTreeRows(len(paths), func(i int) string { return paths[i] }); got != 8 {
		t.Fatalf("rows=%d, want 5 files and 3 directories", got)
	}
}
