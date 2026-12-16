package sidebarcore_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
)

func FuzzFilterQueryAndTree(f *testing.F) {
	f.Add("  Build ", "main", "proj", uint8(0), uint8(0), false, false, false)
	f.Add("日本語 🚀", "feat/αβγ", "项目", uint8(3), uint8(1), true, true, true)
	f.Add("", "", "", uint8(2), uint8(2), true, false, true)
	f.Add("\x00\r\n\t{}[]", "branch", "label", uint8(1), uint8(0), false, true, false)

	f.Fuzz(func(t *testing.T, rawQuery, branch, label string, sortRaw, facetMask uint8, attention, hideHib, hideEmpty bool) {
		if len(rawQuery) > 512 || len(branch) > 256 || len(label) > 256 {
			return
		}
		norm := sidebarcore.NormalizeQuery(rawQuery)
		_ = sidebarcore.ContainsFold(label, norm)
		_ = sidebarcore.CompareFold(label, branch)

		sorts := []string{"", sidebarcore.SortRecent, sidebarcore.SortName, sidebarcore.SortStatus, sidebarcore.SortManual}
		prefs := sidebarcore.Prefs{
			Sort:               sorts[int(sortRaw)%len(sorts)],
			AttentionOnly:      attention,
			HideHibernated:     hideHib,
			HideEmptyWorktrees: hideEmpty,
		}
		if facetMask&1 != 0 {
			prefs.SetStatusIncluded(sidebarcore.StatusIdle, false)
		}
		if facetMask&2 != 0 {
			prefs.SetRuntimeIncluded(sidebarcore.RuntimeCLI, false)
		}
		if facetMask&4 != 0 {
			prefs.UnreadFilter = sidebarcore.UnreadOnly
		} else if facetMask&8 != 0 {
			prefs.UnreadFilter = sidebarcore.ReadOnly
		}
		if facetMask&16 != 0 {
			prefs.WorkersFilter = sidebarcore.WorkersWith
		}

		tree := testTree{
			{
				id: "p1", label: label, open: true,
				worktrees: []testWorktree{
					{
						id: "w1", branch: branch, node: "n1", open: true,
						sessions: []testSession{
							{id: "s1", title: label, tone: sidebarcore.ToneRunning, runtime: sidebarcore.RuntimeKindAgent, activeWorkers: 1},
							{id: "s2", title: branch, tone: sidebarcore.ToneIdle, runtime: sidebarcore.RuntimeKindCLI, unread: true},
							{id: "s3", title: rawQuery, tone: sidebarcore.ToneHibernated, runtime: sidebarcore.RuntimeKindAgent},
						},
					},
					{id: "w2", branch: "", open: false},
				},
			},
			{
				id: "p2", label: "direct", open: true,
				sessions: []testSession{
					{id: "d1", title: "Direct " + label, tone: sidebarcore.ToneError, runtime: sidebarcore.RuntimeKindCLI},
				},
			},
		}

		overrides := map[string]*bool{}
		var sig sidebarcore.FilterSignature
		filtered, dec := sidebarcore.FilterTree(tree, rawQuery, prefs, &overrides, &sig)
		if dec.PassThrough && filtered != nil {
			t.Fatal("PassThrough must return nil slice")
		}
		for _, fp := range filtered {
			if fp.Index < 0 || fp.Index >= len(tree) {
				t.Fatalf("FilteredProject.Index out of range: %d", fp.Index)
			}
			for _, fw := range fp.Worktrees {
				if fw.Index < 0 || fw.Index >= len(tree[fp.Index].worktrees) {
					t.Fatalf("FilteredWorktree.Index out of range: %d", fw.Index)
				}
				for _, si := range fw.SessionIndices {
					if si < 0 || si >= len(tree[fp.Index].worktrees[fw.Index].sessions) {
						t.Fatalf("worktree session index out of range: %d", si)
					}
				}
			}
			for _, si := range fp.SessionIndices {
				if si < 0 || si >= len(tree[fp.Index].sessions) {
					t.Fatalf("direct session index out of range: %d", si)
				}
			}
		}

		// Also fuzz BuildArchivedProjection on the same strings.
		recs := []sidebarcore.ArchivedRecord{
			{ID: "a1", Title: label, ProjectID: "p1", ProjectLabel: label, WorktreeID: "w1", Worktree: branch, ArchivedAtOrder: 10},
			{ID: "a1", Title: "dup"},
			{ID: "a2", Title: rawQuery, ProjectID: "", ProjectLabel: "", ArchivedAtOrder: 20},
		}
		arch := sidebarcore.BuildArchivedProjection(len(recs), func(i int) sidebarcore.ArchivedRecord { return recs[i] }, rawQuery)
		counted := 0
		for _, meta := range arch.Rows {
			if meta.Kind == sidebarcore.ArchivedRowSession {
				counted++
			}
		}
		if counted != arch.VisibleLeaves {
			t.Fatalf("ArchivedProjection VisibleLeaves=%d != counted sessions %d", arch.VisibleLeaves, counted)
		}
	})
}

func FuzzVirtualWindowAndGeometry(f *testing.F) {
	f.Add(float32(0), float32(300), float32(34), float32(1), int8(4), float32(50), float32(100), float32(500), true)
	f.Add(float32(-100), float32(10000), float32(34), float32(0), int8(0), float32(0), float32(0), float32(0), false)
	f.Add(float32(math.NaN()), float32(math.Inf(1)), float32(0), float32(-2), int8(-5), float32(math.NaN()), float32(20), float32(100), true)
	f.Add(float32(1200), float32(1600), float32(28), float32(2), int8(8), float32(200), float32(30), float32(900), true)

	f.Fuzz(func(t *testing.T, viewTop, viewBottom, sessH, gap float32, overscan int8, scrollY, rowY, maxY float32, showWorktrees bool) {
		tree := largeVirtualTree(15)
		metrics := testMetrics
		if !math.IsNaN(float64(sessH)) && !math.IsInf(float64(sessH), 0) && sessH >= 0 && sessH <= 500 {
			metrics.SessionHeight = sessH
		}
		if !math.IsNaN(float64(gap)) && !math.IsInf(float64(gap), 0) && gap >= 0 && gap <= 50 {
			metrics.RowGap = gap
		}
		metrics.VirtualOverscan = int(overscan)

		plan := sidebarcore.InspectVirtualTree(tree, false, showWorktrees, metrics, nil, "a-005", sidebarcore.SessionNodeID("p2", "", false, "c-002"), sidebarcore.ProjectNodeID("p1"))
		if plan.TotalRows <= 0 {
			t.Fatalf("non-empty tree yielded TotalRows=%d", plan.TotalRows)
		}
		startRow, endRow := sidebarcore.VirtualWindowRange(tree, showWorktrees, plan.TotalRows, metrics, viewTop, viewBottom)
		if startRow < 0 || endRow < startRow || endRow > plan.TotalRows {
			t.Fatalf("VirtualWindowRange out of bounds: [%d, %d) total=%d", startRow, endRow, plan.TotalRows)
		}

		var rangeBuf [8]sidebarcore.RowRange
		ranges := sidebarcore.AddRowRange(rangeBuf[:0], startRow, endRow, plan.TotalRows)
		ranges = sidebarcore.AddRowRange(ranges, plan.FocusRowIdx, plan.FocusRowIdx+1, plan.TotalRows)
		for i, r := range ranges {
			if r.Start < 0 || r.Start >= r.End || r.End > plan.TotalRows {
				t.Fatalf("AddRowRange invalid interval[%d]: %+v total=%d", i, r, plan.TotalRows)
			}
			if i > 0 && ranges[i-1].End >= r.Start {
				t.Fatalf("AddRowRange overlapping/adjacent intervals: %+v", ranges)
			}
		}
		rows := sidebarcore.CollectVirtualRows(nil, tree, false, showWorktrees, false, false, metrics, &plan, ranges)
		for i, row := range rows {
			if row.RowIdx < 0 || row.RowIdx >= plan.TotalRows {
				t.Fatalf("collected RowIdx out of range: %+v", row)
			}
			if i > 0 && rows[i-1].RowIdx >= row.RowIdx {
				t.Fatalf("collected rows not strictly increasing: %d >= %d", rows[i-1].RowIdx, row.RowIdx)
			}
		}

		lo, hi := sidebarcore.RunVisibleIndices(rowY, 20, metrics.SessionHeight, metrics.SessionPitch(), viewTop, viewBottom)
		if lo < 0 || hi < lo || hi > 20 {
			t.Fatalf("RunVisibleIndices out of bounds: [%d, %d)", lo, hi)
		}

		if !math.IsNaN(float64(scrollY)) && !math.IsNaN(float64(rowY)) && !math.IsNaN(float64(maxY)) &&
			!math.IsInf(float64(scrollY), 0) && !math.IsInf(float64(rowY), 0) && !math.IsInf(float64(maxY), 0) && maxY > 0 {
			next, moved := sidebarcore.RevealTargetY(
				sidebarcore.Rect{Y: 0, H: 200},
				sidebarcore.Rect{Y: rowY, H: 30},
				scrollY, maxY, 12, 24,
			)
			if moved && (next < -1e-3 || next > maxY+1e-3 || math.IsNaN(float64(next))) {
				t.Fatalf("RevealTargetY out of [0, %v]: %v", maxY, next)
			}
		}
	})
}

func FuzzTreeNavigationSequence(f *testing.F) {
	f.Add([]byte{1, 5, 1, 5, 6, 2, 3, 4}, true)
	f.Add([]byte{4, 2, 2, 6, 6, 5, 5, 1}, false)
	f.Add([]byte{0, 7, 99, 1, 6}, true)

	f.Fuzz(func(t *testing.T, ops []byte, showWorktrees bool) {
		if len(ops) > 64 {
			ops = ops[:64]
		}
		tree := sampleTree()
		var cur sidebarcore.NodeID
		for _, op := range ops {
			move := sidebarcore.NavMove(op % 8)
			if op&0x80 != 0 {
				showWorktrees = !showWorktrees
			}
			next, _, _ := sidebarcore.ApplyVirtualNavMove(tree, false, showWorktrees, cur, move)
			cur = next
			if cur.Valid() {
				resolved, ok := sidebarcore.ResolveFocusKey(tree, false, showWorktrees, cur, int(op%12))
				if !ok || !resolved.Valid() {
					t.Fatalf("ResolveFocusKey failed on non-empty navigable tree for %+v", cur)
				}
				cur = resolved
			}
		}
		_, _ = sidebarcore.RevealTarget(tree, showWorktrees, "s-run")
	})
}

func FuzzPrefsJSONAndNormalization(f *testing.F) {
	f.Add([]byte(`{"sort":"name","excluded_statuses":["idle","idle",""],"hidden_projects":{"p1":true,"p2":false}}`), "f-st-run", "p1")
	f.Add([]byte(`{}`), "proj-vis:p9", "p9")
	f.Add([]byte(`{"unread_filter":"bogus","workers_filter":"bogus"}`), "f-unread-yes", "")
	f.Add([]byte(`not-json`), "act-expand-all", "x")

	f.Fuzz(func(t *testing.T, raw []byte, actionID, projID string) {
		var p sidebarcore.Prefs
		_ = json.Unmarshal(raw, &p)

		cloned := p.Clone()
		for id, hidden := range cloned.HiddenProjects {
			if !hidden {
				t.Fatalf("Clone retained false HiddenProjects entry for %q", id)
			}
		}
		switch cloned.EffectiveSort() {
		case sidebarcore.SortRecent, sidebarcore.SortName, sidebarcore.SortStatus, sidebarcore.SortManual:
		default:
			t.Fatalf("invalid EffectiveSort: %q", cloned.EffectiveSort())
		}
		switch sidebarcore.UnreadMode(cloned.UnreadFilter) {
		case sidebarcore.UnreadAll, sidebarcore.UnreadOnly, sidebarcore.ReadOnly:
		default:
			t.Fatalf("invalid UnreadMode: %q", cloned.UnreadFilter)
		}
		switch sidebarcore.WorkersMode(cloned.WorkersFilter) {
		case sidebarcore.WorkersAll, sidebarcore.WorkersWith, sidebarcore.WorkersWithout:
		default:
			t.Fatalf("invalid WorkersMode: %q", cloned.WorkersFilter)
		}

		_, _ = sidebarcore.ApplyViewMenuAction(&cloned, actionID)
		cloned.SetStatusIncluded(sidebarcore.StatusRunning, true)
		cloned.SetRuntimeIncluded(sidebarcore.RuntimeAgent, false)
		cloned.SetProjectVisible(projID, false)
		cloned.PruneHiddenProjects(1, func(int) string { return projID })
		if _, err := json.Marshal(cloned); err != nil {
			t.Fatalf("re-marshal Prefs failed: %v", err)
		}
		cloned.ClearFilters()
		if cloned.ActiveFacetCount() != 0 || cloned.AttentionOnly || cloned.HasAnyHiddenProject() {
			t.Fatalf("ClearFilters left residual filter state: %+v", cloned)
		}
	})
}
