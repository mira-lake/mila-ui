package envcore

import (
	"slices"
	"strings"
	"testing"
	"unsafe"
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
	text, ok := cache.Format(rev, nRows, atRows)
	if !ok || text != "EXISTING=\"1\"\n" || len(cache.Issues) != 0 {
		t.Fatalf("ExportCache = %q ok=%v issues=%+v", text, ok, cache.Issues)
	}
	text, ok = cache.Format(rev, 0, nil) // same revision -> cached
	if !ok || text != "EXISTING=\"1\"\n" {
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
	res := s.PrepareImport("3BAD=x", nRows, atRows)
	if res.Status != ImportParseError || res.Problem == nil || res.Problem.Code != "name" {
		t.Fatalf("parse error import = %+v", res)
	}

	res = s.PrepareImport("# comment only\n", nRows, atRows)
	if res.Status != ImportEmpty {
		t.Fatalf("empty import = %+v", res)
	}

	res = s.PrepareImport("NEW=1\nEXISTING=2", nRows, atRows)
	if res.Status != ImportConflict || res.ConflictIndex != 2 || res.ConflictKey != "EXISTING" {
		t.Fatalf("conflict import = %+v", res)
	}

	// Invalid host IDs return ImportInvalidIDs.
	badN, badAt := sliceAt([]Variable{{ID: ""}})
	res = s.PrepareImport("NEW=1", badN, badAt)
	if res.Status != ImportInvalidIDs {
		t.Fatalf("invalid IDs import = %+v", res)
	}

	// Valid import arms PendingImport; rejected adoption keeps panel open, exact adoption closes.
	res = s.PrepareImport("NEW=1", nRows, atRows)
	if res.Status != ImportOK || len(res.Proposed) != 2 || res.Proposed[1].Key != "NEW" {
		t.Fatalf("valid import = %+v", res)
	}
	if outcome := s.ReconcilePendingImport(nRows, atRows); outcome != ImportRejected || !s.Importing {
		t.Fatalf("rejected reconcile = %v, importing=%v", outcome, s.Importing)
	}
	if outcome := s.ReconcilePendingImport(nRows, atRows); outcome != ImportNone {
		t.Fatalf("second reconcile = %v, want ImportNone", outcome)
	}

	res = s.PrepareImport("NEW=1", nRows, atRows)
	nProp, atProp := sliceAt(res.Proposed)
	if outcome := s.ReconcilePendingImport(nProp, atProp); outcome != ImportAdopted || s.Importing {
		t.Fatalf("adopted reconcile = %v, importing=%v", outcome, s.Importing)
	}

	// ToggleImport closing and CloseImport clear pending state.
	s.ToggleImport()
	if s.ToggleImport() || s.PendingImport != nil {
		t.Fatal("closing ToggleImport did not clear state")
	}
	s.ToggleImport()
	s.CloseImport()
	if s.Importing || s.PendingImport != nil {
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
	if res := s.PrepareImport("B=2", nVal, atVal); res.Status != ImportOK || s.PendingImport == nil {
		t.Fatalf("PrepareImport failed: status=%v pending=%v", res.Status, s.PendingImport)
	}
	if s.ToggleImport() { // close
		t.Fatal("ToggleImport should have closed import panel")
	}
	if outcome := s.ReconcilePendingImport(nVal, atVal); outcome != ImportNone {
		t.Fatalf("ReconcilePendingImport after ToggleImport close = %v, want ImportNone", outcome)
	}
}

func TestProposalIgnoresDraftsFromInvalidIDSnapshot(t *testing.T) {
	var s Store
	invalidRows := []Variable{
		{ID: "x", Key: "A", Value: "1"},
		{ID: "x", Key: "B", Value: "2"},
	}
	invN, invAt := sliceAt(invalidRows)
	rev := s.Sync(invN, invAt, nil, nil, nil)
	if rev.ValidIDs {
		t.Fatal("duplicate IDs reported ValidIDs=true")
	}

	// Host repairs snapshot to keep only the first row and calls Proposal before syncing.
	repaired := []Variable{{ID: "x", Key: "A", Value: "1"}}
	repN, repAt := sliceAt(repaired)
	proposed, idx, ok := s.Proposal(repN, repAt, "x")
	if !ok || idx != 0 {
		t.Fatalf("Proposal on repaired rows = (%+v, %d, %v), want ok at 0", proposed, idx, ok)
	}
	if !slices.Equal(proposed, repaired) {
		t.Fatalf("Proposal overwrote unedited repaired row: got %+v, want %+v", proposed, repaired)
	}

	// After syncing a valid snapshot, normal reorder draft overlay still works.
	rev2 := s.Sync(repN, repAt, nil, nil, nil)
	if !rev2.ValidIDs {
		t.Fatal("repaired snapshot reported ValidIDs=false")
	}
	s.rows["x"].Value = "draft"
	reordered := []Variable{
		{ID: "y", Key: "Y", Value: "9"},
		{ID: "x", Key: "A", Value: "1"},
	}
	reordN, reordAt := sliceAt(reordered)
	proposed, idx, ok = s.Proposal(reordN, reordAt, "x")
	if !ok || idx != 1 || proposed[1].Value != "draft" || proposed[0].Value != "9" {
		t.Fatalf("valid reorder overlay mismatch: ok=%v idx=%d proposed=%+v", ok, idx, proposed)
	}
}

func BenchmarkSyncAndExportSmallEditWithLargeSibling(b *testing.B) {
	big := strings.Repeat("a", 1<<20)
	rows := []Variable{
		{ID: "big", Key: "BIG", Value: big},
		{ID: "small", Key: "B", Value: "a"},
	}
	n, at := sliceAt(rows)
	var s Store
	var cache ExportCache
	rev := s.Sync(n, at, nil, nil, nil)
	cache.Format(rev, n, at)

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if i%2 == 0 {
			rows[1].Value = "b"
		} else {
			rows[1].Value = "a"
		}
		rev = s.Sync(n, at, nil, nil, nil)
		cache.Format(rev, n, at)
	}
}

func BenchmarkSyncAndValidateSmallEditWithLargeSibling(b *testing.B) {
	big := strings.Repeat("a", 1<<20)
	rows := []Variable{
		{ID: "big", Key: "BIG", Value: big},
		{ID: "small", Key: "B", Value: "a"},
	}
	n, at := sliceAt(rows)
	var s Store
	var cache ExportCache
	rev := s.Sync(n, at, nil, nil, nil)
	cache.Validate(rev, n, at)

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if i%2 == 0 {
			rows[1].Value = "b"
		} else {
			rows[1].Value = "a"
		}
		rev = s.Sync(n, at, nil, nil, nil)
		cache.Validate(rev, n, at)
	}
}

func TestExportCacheLazyFormatAndPrepareImportText(t *testing.T) {
	var s Store
	rows := []Variable{
		{ID: "a", Key: "BIG", Value: strings.Repeat("z", 4096)},
		{ID: "b", Key: "SMALL", Value: "1"},
	}
	n, at := sliceAt(rows)
	rev1 := s.Sync(n, at, nil, nil, nil)

	var cache ExportCache
	if !cache.Validate(rev1, n, at) {
		t.Fatal("initial Validate should report change")
	}
	if cache.Text != "" || len(cache.Issues) != 0 {
		t.Fatalf("Validate eagerly formatted or reported issues: len(Text)=%d issues=%+v", len(cache.Text), cache.Issues)
	}
	if cache.Validate(rev1, n, at) {
		t.Fatal("repeated Validate for same revision reported change")
	}

	text, ok := cache.Format(rev1, n, at)
	if !ok || !strings.HasSuffix(text, "SMALL=\"1\"\n") {
		t.Fatalf("lazy Format failed: ok=%v len=%d", ok, len(text))
	}
	// Second Format on the same revision returns cached output with zero allocations.
	allocs := testing.AllocsPerRun(50, func() {
		got, ok := cache.Format(rev1, n, at)
		if !ok || len(got) != len(text) {
			t.Fatal("cached Format mismatch")
		}
	})
	if allocs != 0 {
		t.Fatalf("cached Format allocated %v times", allocs)
	}

	// Updating one row invalidates cached text and revalidates only what changed.
	rows[1].Value = "bad\u0085"
	rev2 := s.Sync(n, at, nil, nil, nil)
	if !cache.Validate(rev2, n, at) || len(cache.Issues) != 1 || cache.Issues[0].Code != "text" || cache.Text != "" {
		t.Fatalf("Validate after invalid edit = issues=%+v text=%q", cache.Issues, cache.Text)
	}
	if text, ok := cache.Format(rev2, n, at); ok || text != "" {
		t.Fatalf("Format succeeded on invalid rows: %q, %v", text, ok)
	}

	// Removing row a prunes its entry from validValues.
	rows = rows[1:]
	rows[0].Value = "ok"
	n, at = sliceAt(rows)
	rev3 := s.Sync(n, at, nil, nil, nil)
	cache.Validate(rev3, n, at)
	if len(cache.validValues) != 1 {
		t.Fatalf("validValues retained removed row: %d entries", len(cache.validValues))
	}

	// PrepareImport does not retain draft text or PendingImport on failure.
	res := s.PrepareImport("BROKEN\n"+strings.Repeat("#x\n", 100), n, at)
	if res.Status != ImportParseError || s.PendingImport != nil {
		t.Fatalf("PrepareImport unexpected status or pending state: status=%v pending=%v", res.Status, s.PendingImport)
	}

	// ProposeAdd and PrepareImport preallocate exact target capacity without a second table growth.
	many := make([]Variable, 128)
	for i := range many {
		many[i] = Variable{ID: "r-" + string(rune('a'+i%26)) + string(rune('0'+i/26)), Key: "K_" + string(rune('A'+i%26)) + string(rune('0'+i/26)), Value: "v"}
	}
	mN, mAt := sliceAt(many)
	s.Sync(mN, mAt, nil, nil, nil)

	// Backing array stays in place when extra capacity is preallocated, unlike Proposal + AppendPairs.
	baseExtra, _, ok := s.proposalWithExtra(mN, mAt, "", 1)
	if !ok {
		t.Fatal("proposalWithExtra failed")
	}
	grownExtra := s.AppendPairs(baseExtra, []Pair{{}})
	if unsafe.SliceData(grownExtra) != unsafe.SliceData(baseExtra) {
		t.Fatal("AppendPairs reallocated slice despite preallocated capacity")
	}
	baseImportExtra, _, ok := s.proposalWithExtra(mN, mAt, "", 3)
	if !ok {
		t.Fatal("proposalWithExtra for import failed")
	}
	grownImportExtra := s.AppendPairs(baseImportExtra, []Pair{{Key: "A"}, {Key: "B"}, {Key: "C"}})
	if unsafe.SliceData(grownImportExtra) != unsafe.SliceData(baseImportExtra) {
		t.Fatal("AppendPairs reallocated import slice despite preallocated capacity")
	}
	baseExact, _, ok := s.Proposal(mN, mAt, "")
	if !ok {
		t.Fatal("Proposal failed")
	}
	grownExact := s.AppendPairs(baseExact, []Pair{{}})
	if unsafe.SliceData(grownExact) == unsafe.SliceData(baseExact) {
		t.Fatal("Proposal unexpectedly had spare capacity")
	}

	oneBlank := []Pair{{}}
	oldAddAllocs := testing.AllocsPerRun(20, func() {
		s.next = 1000
		next, _, ok := s.Proposal(mN, mAt, "")
		if !ok {
			t.Fatal("Proposal failed")
		}
		_ = s.AppendPairs(next, oneBlank)
	})
	newAddAllocs := testing.AllocsPerRun(20, func() {
		s.next = 1000
		added, _, ok := s.ProposeAdd(mN, mAt)
		if !ok || len(added) != 129 {
			t.Fatalf("ProposeAdd len=%d ok=%v", len(added), ok)
		}
	})
	if newAddAllocs >= oldAddAllocs {
		t.Fatalf("ProposeAdd allocated %.1f times, want strictly fewer than unreserved Proposal+AppendPairs (%.1f)", newAddAllocs, oldAddAllocs)
	}

	// FormatExport reads from the store's detached synced snapshot, ignoring
	// unnotified in-place mutations on the caller's slice on both first and
	// repeated calls.
	var snapStore Store
	var snapCache ExportCache
	hostRows := []Variable{{ID: "a", Key: "APP", Value: "synced"}}
	hN, hAt := sliceAt(hostRows)
	snapStore.Sync(hN, hAt, nil, nil, nil)
	hostRows[0].Key = "3BAD"
	hostRows[0].Value = "mutated"
	gotFirst, okFirst := snapStore.FormatExport(&snapCache)
	gotSecond, okSecond := snapStore.FormatExport(&snapCache)
	if !okFirst || !okSecond || gotFirst != "APP=\"synced\"\n" || gotSecond != gotFirst {
		t.Fatalf("FormatExport read unnotified host slice: first=(%q,%v) second=(%q,%v)", gotFirst, okFirst, gotSecond, okSecond)
	}
	var nilS *Store
	if txt, ok := nilS.FormatExport(&snapCache); ok || txt != "" {
		t.Fatalf("nil Store.FormatExport = (%q, %v)", txt, ok)
	}

	const importText = "NEW1=1\nNEW2=2\nNEW3=3\n"
	var sinkProposed []Variable
	oldImportAllocs := testing.AllocsPerRun(20, func() {
		s.next = 1000
		parsed, err := Parse(importText)
		if err != nil {
			t.Fatal(err)
		}
		next, _, ok := s.Proposal(mN, mAt, "")
		if !ok {
			t.Fatal("Proposal failed")
		}
		if _, _, conflict := CheckImportConflicts(next, parsed); conflict {
			t.Fatal("unexpected conflict")
		}
		next = s.AppendPairs(next, parsed)
		s.PendingImport = append([]Variable(nil), next...)
		sinkProposed = next
	})
	newImportAllocs := testing.AllocsPerRun(20, func() {
		s.next = 1000
		imp := s.PrepareImport(importText, mN, mAt)
		if imp.Status != ImportOK || len(imp.Proposed) != 131 {
			t.Fatalf("PrepareImport status=%v len=%d", imp.Status, len(imp.Proposed))
		}
		sinkProposed = imp.Proposed
	})
	_ = sinkProposed
	if newImportAllocs >= oldImportAllocs {
		t.Fatalf("PrepareImport allocated %.1f times, want strictly fewer than unreserved Proposal+AppendPairs (%.1f)", newImportAllocs, oldImportAllocs)
	}
}
