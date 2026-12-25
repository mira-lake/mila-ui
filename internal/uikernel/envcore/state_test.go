package envcore

import (
	"slices"
	"testing"
)

func sliceAt(rows []Variable) (int, func(int) Variable) {
	return len(rows), func(i int) Variable { return rows[i] }
}

func TestStoreSyncProposalAddRemoveAndFocus(t *testing.T) {
	var s Store
	rows := []Variable{
		{ID: "variable-1", Key: "A", Value: "1"},
		{ID: "b", Key: "B", Value: "2"},
	}
	var removed, added []string
	beforeAdds := 0
	rev1 := s.Sync(len(rows), func(i int) Variable { return rows[i] },
		func(id string) { removed = append(removed, id) },
		func() { beforeAdds++ },
		func(id string, _ *RowDraft) { added = append(added, id) },
	)
	if !rev1.ValidIDs || beforeAdds != 1 || len(removed) != 0 || !slices.Equal(added, []string{"variable-1", "b"}) {
		t.Fatalf("initial sync mismatch: rev=%+v before=%d removed=%v added=%v", rev1, beforeAdds, removed, added)
	}

	// Steady sync returns identical revision pointer without allocations.
	readRows := func(i int) Variable { return rows[i] }
	allocs := testing.AllocsPerRun(100, func() {
		if got := s.Sync(len(rows), readRows, nil, nil, nil); got != rev1 {
			t.Fatal("steady sync created a new revision")
		}
	})
	if allocs != 0 {
		t.Fatalf("steady Sync allocated %v times", allocs)
	}

	// Proposal overlays draft edits onto host-reordered/mutated rows.
	s.rows["b"].Value = "edited"
	hostRows := []Variable{
		{ID: "b", Key: "HOST_B", Value: "2"},
		{ID: "variable-1", Key: "HOST_A", Value: "host-1"},
	}
	nHost, atHost := sliceAt(hostRows)
	proposed, at, ok := s.Proposal(nHost, atHost, "b")
	if !ok || at != 0 || proposed[0].Key != "HOST_B" || proposed[0].Value != "edited" || proposed[1].Value != "host-1" {
		t.Fatalf("Proposal overlay mismatch: ok=%v at=%d proposed=%+v", ok, at, proposed)
	}
	// Missing target or duplicate/empty IDs reject proposal.
	if _, _, ok := s.Proposal(nHost, atHost, "missing"); ok {
		t.Fatal("Proposal accepted missing target")
	}
	dupN, dupAt := sliceAt([]Variable{{ID: "a"}, {ID: "a"}})
	if _, _, ok := s.Proposal(dupN, dupAt, ""); ok {
		t.Fatal("Proposal accepted duplicate IDs")
	}
	emptyN, emptyAt := sliceAt([]Variable{{ID: ""}})
	if _, _, ok := s.Proposal(emptyN, emptyAt, ""); ok {
		t.Fatal("Proposal accepted empty ID")
	}

	// MarkResync restores host values without changing Revision.
	s.MarkResync()
	rev2 := s.Sync(len(rows), readRows, nil, nil, nil)
	if rev2 != rev1 || s.rows["b"].Value != "2" {
		t.Fatalf("MarkResync failed: revSame=%v value=%q", rev2 == rev1, s.rows["b"].Value)
	}

	// ProposeAdd generates unique ID avoiding existing "variable-1", sets deferred flag and focus.
	nextAdd, addedID, ok := s.ProposeAdd(len(rows), readRows)
	if !ok || addedID != "variable-2" || len(nextAdd) != 3 {
		t.Fatalf("ProposeAdd = %+v, %q, %v", nextAdd, addedID, ok)
	}
	nAdd, atAdd := sliceAt(nextAdd)
	s.Sync(nAdd, atAdd, nil, nil, nil)
	if !s.rows[addedID].Deferred {
		t.Fatal("newly added blank row should start deferred")
	}
	focus := s.TakeFocus(true, true)
	if focus.TargetID != addedID || focus.RemovedID != "" {
		t.Fatalf("TakeFocus after add = %+v", focus)
	}
	// RevealDeferred clears deferred flag.
	s.RevealDeferred()
	if s.rows[addedID].Deferred {
		t.Fatal("RevealDeferred did not clear Deferred")
	}

	// Non-empty update clears deferred flag automatically on sync.
	nextAdd2, addedID2, _ := s.ProposeAdd(nAdd, atAdd)
	nAdd2, atAdd2 := sliceAt(nextAdd2)
	s.Sync(nAdd2, atAdd2, nil, nil, nil)
	if !s.rows[addedID2].Deferred {
		t.Fatal("second blank row should start deferred")
	}
	nextAdd2[len(nextAdd2)-1].Key = "FILLED"
	s.Sync(nAdd2, atAdd2, nil, nil, nil)
	if s.rows[addedID2].Deferred {
		t.Fatal("filling blank row did not clear Deferred")
	}

	// ProposeRemove focuses preceding row; unadopted removal suppresses focus.
	nextRem, ok := s.ProposeRemove(len(rows), readRows, "b")
	if !ok || len(nextRem) != 1 || nextRem[0].ID != "variable-1" {
		t.Fatalf("ProposeRemove = %+v, %v", nextRem, ok)
	}
	// Still present in rows -> unadopted -> empty focus.
	if got := s.TakeFocus(true, true); got != (FocusPlan{}) {
		t.Fatalf("unadopted removal returned focus %+v", got)
	}
	// Adopted removal returns focus to preceding row.
	nextRem, _ = s.ProposeRemove(len(rows), readRows, "b")
	removed = nil
	nRem, atRem := sliceAt(nextRem)
	s.Sync(nRem, atRem, func(id string) { removed = append(removed, id) }, nil, nil)
	if !slices.Contains(removed, "b") {
		t.Fatalf("sync did not report removed row b: %v", removed)
	}
	if got := s.TakeFocus(true, true); got.RemovedID != "b" || got.TargetID != "variable-1" {
		t.Fatalf("adopted removal focus = %+v", got)
	}
	// Removing last remaining row leaves TargetID empty (focuses Add button).
	nextEmpty, ok := s.ProposeRemove(nRem, atRem, "variable-1")
	if !ok || len(nextEmpty) != 0 {
		t.Fatalf("removing last row = %+v, %v", nextEmpty, ok)
	}
	nEmpty, atEmpty := sliceAt(nextEmpty)
	s.Sync(nEmpty, atEmpty, nil, nil, nil)
	if got := s.TakeFocus(true, true); got.RemovedID != "variable-1" || got.TargetID != "" {
		t.Fatalf("last removal focus = %+v", got)
	}

	// Retire resets rows/drafts while keeping monotonic ID sequence.
	s.Retire()
	if s.HasRow("variable-1") || len(s.rows) != 0 {
		t.Fatal("Retire did not clear rows")
	}
	afterRetire := s.AppendPairs(nil, []Pair{{Key: "X", Value: "1"}})
	if len(afterRetire) != 1 || afterRetire[0].ID == "variable-1" || afterRetire[0].ID == "variable-2" {
		t.Fatalf("Retire reset monotonic ID sequence: %+v", afterRetire)
	}
}

func TestStoreImportLifecycleExportCacheAndRowIssues(t *testing.T) {
	var s Store
	rows := []Variable{
		{ID: "a", Key: "EXISTING", Value: "1"},
	}
	nRows, atRows := sliceAt(rows)
	rev := s.Sync(nRows, atRows, nil, nil, nil)

	// ExportCache computes once per revision and resets cleanly.
	var cache ExportCache
	cache.Prepare(rev, nRows, atRows)
	if cache.Text != "EXISTING=\"1\"\n" || len(cache.Issues) != 0 {
		t.Fatalf("ExportCache = %q issues=%+v", cache.Text, cache.Issues)
	}
	cache.Prepare(rev, 0, nil) // same revision -> cached
	if cache.Text != "EXISTING=\"1\"\n" {
		t.Fatal("ExportCache recomputed for same revision")
	}
	cache.Reset()
	if cache.Source != nil || cache.Text != "" {
		t.Fatal("ExportCache.Reset failed")
	}

	// ToggleImport opens and closes cleanly.
	if !s.ToggleImport() || !s.Importing {
		t.Fatal("ToggleImport did not open")
	}
	s.PasteText = "3BAD=x"
	res := s.PrepareImport(nRows, atRows)
	if res.Status != ImportParseError || res.Problem == nil || res.Problem.Code != "name" {
		t.Fatalf("parse error import = %+v", res)
	}

	s.PasteText = "# comment only\n"
	res = s.PrepareImport(nRows, atRows)
	if res.Status != ImportEmpty {
		t.Fatalf("empty import = %+v", res)
	}

	s.PasteText = "NEW=1\nEXISTING=2"
	res = s.PrepareImport(nRows, atRows)
	if res.Status != ImportConflict || res.ConflictIndex != 2 || res.ConflictKey != "EXISTING" {
		t.Fatalf("conflict import = %+v", res)
	}

	// Invalid host IDs return ImportInvalidIDs.
	s.PasteText = "NEW=1"
	badN, badAt := sliceAt([]Variable{{ID: ""}})
	res = s.PrepareImport(badN, badAt)
	if res.Status != ImportInvalidIDs {
		t.Fatalf("invalid IDs import = %+v", res)
	}

	// Valid import arms PendingImport; rejected adoption keeps draft, exact adoption closes.
	res = s.PrepareImport(nRows, atRows)
	if res.Status != ImportOK || len(res.Proposed) != 2 || res.Proposed[1].Key != "NEW" {
		t.Fatalf("valid import = %+v", res)
	}
	if outcome := s.ReconcilePendingImport(nRows, atRows); outcome != ImportRejected || !s.Importing || s.PasteText == "" {
		t.Fatalf("rejected reconcile = %v, importing=%v text=%q", outcome, s.Importing, s.PasteText)
	}
	if outcome := s.ReconcilePendingImport(nRows, atRows); outcome != ImportNone {
		t.Fatalf("second reconcile = %v, want ImportNone", outcome)
	}

	res = s.PrepareImport(nRows, atRows)
	nProp, atProp := sliceAt(res.Proposed)
	if outcome := s.ReconcilePendingImport(nProp, atProp); outcome != ImportAdopted || s.Importing || s.PasteText != "" {
		t.Fatalf("adopted reconcile = %v, importing=%v text=%q", outcome, s.Importing, s.PasteText)
	}

	// ToggleImport closing clears PasteText; CloseImport clears everything.
	s.ToggleImport()
	s.PasteText = "TEMP=1"
	s.ImportError = "err"
	if s.ToggleImport() || s.PasteText != "" || s.ImportError != "" {
		t.Fatal("closing ToggleImport did not clear state")
	}
	s.ToggleImport()
	s.PasteText = "TEMP=2"
	s.CloseImport()
	if s.Importing || s.PasteText != "" || s.PendingImport != nil {
		t.Fatal("CloseImport did not clear state")
	}

	// RowIssueCode suppresses blank-key name error while deferred.
	issues := []Problem{{Row: 1, Code: "name"}, {Row: 2, Code: "duplicate"}}
	code, rest := RowIssueCode(0, "", true, issues)
	if code != "" || len(rest) != 1 {
		t.Fatalf("deferred blank row issue = %q, rest=%+v", code, rest)
	}
	code, rest = RowIssueCode(1, "DUP", false, rest)
	if code != "duplicate" || len(rest) != 0 {
		t.Fatalf("second row issue = %q, rest=%+v", code, rest)
	}

	// Nil Store receiver safety.
	var nilStore *Store
	nilStore.MarkResync()
	nilStore.RevealDeferred()
	nilStore.Retire()
	if nilStore.HasRow("a") ||
		nilStore.TakeFocus(true, true) != (FocusPlan{}) ||
		nilStore.ReconcilePendingImport(0, nil) != ImportNone {
		t.Fatal("nil Store returned non-zero")
	}
}

func TestProposeRemoveRejectsEmptyID(t *testing.T) {
	var s Store
	if next, ok := s.ProposeRemove(0, nil, ""); ok || next != nil {
		t.Fatalf("empty list remove empty ID = (%v, %v), want (nil, false)", next, ok)
	}
	values := []Variable{{ID: "a", Key: "A", Value: "1"}}
	nVal, atVal := sliceAt(values)
	s.Sync(nVal, atVal, nil, nil, nil)
	if next, ok := s.ProposeRemove(nVal, atVal, ""); ok || next != nil {
		t.Fatalf("single row remove empty ID = (%v, %v), want (nil, false)", next, ok)
	}
}

func TestToggleImportCloseClearsPendingImport(t *testing.T) {
	var s Store
	values := []Variable{{ID: "a", Key: "A", Value: "1"}}
	nVal, atVal := sliceAt(values)
	s.Sync(nVal, atVal, nil, nil, nil)

	s.ToggleImport() // open
	s.PasteText = "B=2"
	if res := s.PrepareImport(nVal, atVal); res.Status != ImportOK || s.PendingImport == nil {
		t.Fatalf("PrepareImport failed: status=%v pending=%v", res.Status, s.PendingImport)
	}
	if s.ToggleImport() { // close
		t.Fatal("ToggleImport should have closed import panel")
	}
	if outcome := s.ReconcilePendingImport(nVal, atVal); outcome != ImportNone {
		t.Fatalf("ReconcilePendingImport after ToggleImport close = %v, want ImportNone", outcome)
	}
}
