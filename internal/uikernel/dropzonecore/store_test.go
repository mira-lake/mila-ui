package dropzonecore

import (
	"slices"
	"testing"
)

func TestEntryNormalization(t *testing.T) {
	raw := []byte{1, 2, 3}
	e := Entry{
		Name:     "main.go",
		Data:     raw,
		Status:   StatusUploaded,
		Progress: 12,
		Fresh:    true,
	}
	e.NormalizeRestored()
	raw[0] = 9
	if e.MIMEType != "text/x-go" || e.Category != CategoryCode || e.Progress != 100 || e.Fresh || e.Data[0] != 1 {
		t.Fatalf("NormalizeRestored produced unexpected entry: %+v", e)
	}
	cloned := e.Clone()
	cloned.Data[0] = 7
	if e.Data[0] != 1 {
		t.Fatal("Clone shared underlying Data slice")
	}
}

func TestStoreNilAndEmptyIDGuards(t *testing.T) {
	var nilStore *Store
	if nilStore.Len() != 0 || nilStore.Gen() != 0 || nilStore.Epoch() != 0 || nilStore.Closed() ||
		nilStore.LiveItems() != nil || nilStore.HasItem("a") ||
		nilStore.Error() != "" || nilStore.ErrorSeq() != 0 ||
		nilStore.Announcement() != "" || nilStore.AnnounceSeq() != 0 ||
		nilStore.HasActiveUploads() || nilStore.DetachUploads() != nil ||
		nilStore.StashedLen(1) != 0 || nilStore.HasStash(1) || nilStore.MarkClosed() {
		t.Fatal("nil Store returned unexpected non-zero values")
	}
	if _, ok := nilStore.ItemData("a"); ok {
		t.Fatal("nil Store.ItemData succeeded")
	}
	if nilStore.SetItemError("a", "err", "def") {
		t.Fatal("nil Store.SetItemError succeeded")
	}
	if _, _, ok := nilStore.Remove("a"); ok {
		t.Fatal("nil Store.Remove succeeded")
	}
	if _, ok := nilStore.CanRetry("a"); ok {
		t.Fatal("nil Store.CanRetry succeeded")
	}
	if _, _, ok := nilStore.StartUpload(0, "a"); ok {
		t.Fatal("nil Store.StartUpload succeeded")
	}
	if _, ok := nilStore.Stash(nil, true); ok {
		t.Fatal("nil Store.Stash succeeded")
	}
	if _, _, ok := nilStore.Restore(1); ok {
		t.Fatal("nil Store.Restore succeeded")
	}
	if _, _, ok := nilStore.Discard(1); ok {
		t.Fatal("nil Store.Discard succeeded")
	}
	if _, _, has := nilStore.TakePendingFocus(); has {
		t.Fatal("nil Store.TakePendingFocus returned intent")
	}
	nilStore.SetError("ignored")
	nilStore.ClearError()
	nilStore.SetAnnouncement("ignored")
	nilStore.SetPendingFocus("x", true)
	nilStore.AppendLive(Entry{ID: "x"})
	nilStore.ClearItems()
	nilStore.DiscardAllStashed(nil)
	nilStore.ForEachStashedAux(nil)
	if nilStore.MarkClosed() {
		t.Fatal("nilStore.MarkClosed() returned true")
	}

	// Empty ID guards on live non-empty store.
	var s Store
	s.AppendLive(Entry{ID: "a", Name: "a.txt", Data: []byte("hi"), Status: StatusFailed, Retryable: true})
	if s.HasItem("") {
		t.Fatal("empty ID lookup should not match")
	}
	if _, ok := s.ItemData(""); ok {
		t.Fatal("ItemData(\"\") succeeded")
	}
	if s.SetItemError("", "x", "def") {
		t.Fatal("SetItemError(\"\") succeeded")
	}
	if _, _, ok := s.Remove(""); ok {
		t.Fatal("Remove(\"\") succeeded")
	}
	if _, ok := s.CanRetry(""); ok {
		t.Fatal("CanRetry(\"\") succeeded")
	}
	if _, _, ok := s.StartUpload(s.Epoch(), ""); ok {
		t.Fatal("StartUpload(\"\") succeeded")
	}
	emptyTok := AttemptToken{Epoch: s.Epoch(), Seq: 1}
	if changed, accepted := s.SetAttemptProgress(emptyTok, 50); changed || accepted || s.AttemptActive(emptyTok) || s.SetAttemptCancel(emptyTok, func() {}) {
		t.Fatal("empty AttemptToken succeeded")
	}
	if _, _, ok := s.CompleteAttempt(emptyTok); ok {
		t.Fatal("CompleteAttempt(empty) succeeded")
	}
	if _, _, _, ok := s.FailAttempt(emptyTok, "x", "def", true); ok {
		t.Fatal("FailAttempt(empty) succeeded")
	}
}

func TestStoreReplaceIDPlanAndWrapAround(t *testing.T) {
	var s Store
	incoming := []string{"\t", " memo ", "memo", " dz-00007 ", "dz-1", "dz-abc", "dz-18446744073709551616"}
	gen := s.ResetLiveForReplace()
	plan := s.ReserveReplaceIDs(len(incoming), gen, func(i int) string { return incoming[i] })
	var got []string
	for _, raw := range incoming {
		id := s.ClaimReplaceID(plan, raw)
		got = append(got, id)
		s.AppendLive(Entry{ID: id, Name: id})
	}
	if want := []string{"dz-8", "memo", "dz-9", "dz-00007", "dz-1", "dz-abc", "dz-18446744073709551616"}; !slices.Equal(got, want) {
		t.Fatalf("claimed IDs = %q, want %q", got, want)
	}

	// Wrap-around past MaxUint64 while respecting retiring upload ID "dz-0".
	s.AppendLive(Entry{ID: "dz-0", Name: "uploading"})
	_, tok, ok := s.StartUpload(s.Epoch(), "dz-0")
	if !ok || !s.SetAttemptCancel(tok, func() {}) {
		t.Fatal("failed to register upload for dz-0")
	}
	oldCancels, finish := s.BeginReplace()
	defer finish()
	if len(oldCancels) != 1 {
		t.Fatal("retiring upload for dz-0 was not detached")
	}
	const maxID = "dz-18446744073709551615"
	gen = s.ResetLiveForReplace()
	plan = s.ReserveReplaceIDs(2, gen, func(i int) string { return []string{"", maxID}[i] })
	id1 := s.ClaimReplaceID(plan, "")
	id2 := s.ClaimReplaceID(plan, maxID)
	if id1 != "dz-1" || id2 != maxID {
		t.Fatalf("wrap-around claimed = %q, %q; want dz-1, %q", id1, id2, maxID)
	}

	// Nil plan fallback still allocates a non-colliding ID.
	if fallback := s.ClaimReplaceID(nil, ""); fallback != "dz-2" {
		t.Fatalf("nil plan fallback = %q, want dz-2", fallback)
	}
}

func TestStoreUploadStashRestoreRemoveAndClose(t *testing.T) {
	var s Store

	// Commit multi-file batch.
	s.SetError("  bad type  ")
	if s.Error() != "bad type" || s.ErrorSeq() != 1 {
		t.Fatalf("error=%q seq=%d", s.Error(), s.ErrorSeq())
	}
	s.SetAnnouncement("added")
	if s.Announcement() != "added" || s.AnnounceSeq() != 1 {
		t.Fatalf("announce=%q seq=%d", s.Announcement(), s.AnnounceSeq())
	}
	_, epoch1 := s.CommitAdded([]Entry{
		{ID: "a", Name: "a.txt", Data: []byte("alpha"), Status: StatusUploading},
		{ID: "b", Name: "b.txt", Data: []byte("beta"), Status: StatusUploading},
	}, false, nil)
	if s.Len() != 2 || s.Epoch() != epoch1 {
		t.Fatalf("len=%d epoch=%d", s.Len(), s.Epoch())
	}

	// Start upload on both items.
	canceled := map[string]int{}
	snapA, tokA, ok := s.StartUpload(epoch1, "a")
	if !ok || snapA.ID != "a" || !s.SetAttemptCancel(tokA, func() { canceled["a"]++ }) {
		t.Fatal("failed to start upload for a")
	}
	_, tokB, ok := s.StartUpload(epoch1, "b")
	if !ok || !s.SetAttemptCancel(tokB, func() { canceled["b"]++ }) {
		t.Fatal("failed to start upload for b")
	}
	if changed, accepted := s.SetAttemptProgress(tokA, 40); !changed || !accepted {
		t.Fatal("live progress did not change")
	}
	if changed, accepted := s.SetAttemptProgress(tokA, 15); changed || !accepted || s.LiveItems()[0].Progress != 40 {
		t.Fatalf("monotonic progress broken: %+v", s.LiveItems()[0])
	}

	// Stash live selection.
	stashID, ok := s.Stash(2, true)
	if !ok || stashID == 0 || s.Len() != 0 || s.StashedLen(stashID) != 2 || !s.HasStash(stashID) {
		t.Fatalf("stash failed: id=%d ok=%v len=%d stashed=%d", stashID, ok, s.Len(), s.StashedLen(stashID))
	}
	// Empty live selection refuses to stash.
	if zeroID, ok := s.Stash(nil, false); ok || zeroID != 0 {
		t.Fatalf("empty stash succeeded: id=%d ok=%v", zeroID, ok)
	}
	// Stashed aux visit works.
	auxTotal := 0
	s.ForEachStashedAux(func(a any) {
		if n, ok := a.(int); ok {
			auxTotal += n
		}
	})
	if auxTotal != 2 {
		t.Fatalf("stashed aux sum = %d, want 2", auxTotal)
	}

	// Stashed upload receipts update silently (live == false).
	if changed, accepted := s.SetAttemptProgress(tokA, 80); changed || !accepted || !s.AttemptActive(tokA) {
		t.Fatal("stashed attempt A inactive")
	}
	if name, live, ok := s.CompleteAttempt(tokA); !ok || live || name != "a.txt" {
		t.Fatalf("stashed complete = %q, live=%v, ok=%v", name, live, ok)
	}
	if s.AttemptActive(tokA) {
		t.Fatal("completed attempt still active")
	}
	if name, reason, live, ok := s.FailAttempt(tokB, "   ", "default-fail", true); !ok || live || name != "b.txt" || reason != "default-fail" {
		t.Fatalf("stashed fail = %q %q live=%v ok=%v", name, reason, live, ok)
	}

	// Replace live with another item before restoring stash.
	s.CommitAdded([]Entry{{ID: "c", Name: "c.txt"}}, false, nil)
	_, tokC, _ := s.StartUpload(s.Epoch(), "c")
	s.SetAttemptCancel(tokC, func() { canceled["c"]++ })

	// Restore stash cancels live c and restores a (uploaded) and b (failed, retryable).
	oldCancels, restoredAux, ok := s.Restore(stashID)
	if !ok || restoredAux != 2 || s.Len() != 2 || s.Epoch() != epoch1 || s.StashedLen(stashID) != 0 {
		t.Fatalf("restore failed: ok=%v aux=%v len=%d epoch=%d", ok, restoredAux, s.Len(), s.Epoch())
	}
	CancelUploads(oldCancels)
	if canceled["c"] != 1 || canceled["a"] != 0 || canceled["b"] != 0 {
		t.Fatalf("unexpected cancels after restore: %v", canceled)
	}

	// SetItemError and CanRetry on failed b; rejected on uploaded a.
	if s.SetItemError("a", "nope", "def") || !s.SetItemError("b", "  timeout  ", "def") {
		t.Fatal("SetItemError status check failed")
	}
	if s.LiveItems()[1].Error != "timeout" {
		t.Fatalf("b error = %q, want timeout", s.LiveItems()[1].Error)
	}
	if _, ok := s.CanRetry("a"); ok {
		t.Fatal("uploaded item should not be retryable")
	}
	if name, ok := s.CanRetry("b"); !ok || name != "b.txt" {
		t.Fatalf("CanRetry(b) = %q, %v", name, ok)
	}
	// Remove a -> focus moves to neighbor b; then remove b -> focus moves to prompt.
	removed, _, ok := s.Remove("a")
	if !ok || removed.ID != "a" {
		t.Fatalf("Remove(a) = %+v, %v", removed, ok)
	}
	if focusID, prompt, has := s.TakePendingFocus(); !has || focusID != "b" || prompt {
		t.Fatalf("focus after Remove(a) = %q, %v, %v", focusID, prompt, has)
	}
	if _, _, ok := s.Remove("b"); !ok {
		t.Fatal("Remove(b) failed")
	}
	if focusID, prompt, has := s.TakePendingFocus(); !has || focusID != "" || !prompt {
		t.Fatalf("focus after Remove(b) = %q, %v, %v", focusID, prompt, has)
	}

	// Single-file commit replaces existing live item, advances epoch strictly
	// above previously issued epoch even after rewind, and detaches upload.
	s.CommitAdded([]Entry{{ID: "x", Name: "x.txt"}}, false, nil)
	_, tokX, _ := s.StartUpload(s.Epoch(), "x")
	s.SetAttemptCancel(tokX, func() { canceled["x"]++ })
	var replaced []string
	oldCancels, nextEpoch := s.CommitAdded([]Entry{{ID: "y", Name: "y.txt"}}, true, func(old Entry) {
		replaced = append(replaced, old.ID)
	})
	CancelUploads(oldCancels)
	if nextEpoch <= epoch1+1 {
		t.Fatalf("epoch after rewind = %d, want > %d", nextEpoch, epoch1+1)
	}
	if !slices.Equal(replaced, []string{"x"}) || canceled["x"] != 1 || s.Len() != 1 || s.LiveItems()[0].ID != "y" {
		t.Fatalf("single-file commit: replaced=%v canceled=%v items=%+v", replaced, canceled, s.LiveItems())
	}

	// Stash one and discard explicitly, stash another and let Close clean it up.
	sid1, _ := s.Stash(3, false)
	if _, discardedAux, ok := s.Discard(sid1); !ok || discardedAux != 3 || s.HasStash(sid1) {
		t.Fatal("Discard failed")
	}
	s.CommitAdded([]Entry{{ID: "z", Name: "z.txt"}}, false, nil)
	_, tokZ, _ := s.StartUpload(s.Epoch(), "z")
	s.SetAttemptCancel(tokZ, func() { canceled["z"]++ })
	_, _ = s.Stash(5, false)
	retiredAux := 0
	if !s.MarkClosed() {
		t.Fatal("MarkClosed() returned false on live store")
	}
	s.ClearItems()
	CancelUploads(s.DetachUploads())
	s.DiscardAllStashed(func(aux any, cancels map[string]func()) {
		if n, ok := aux.(int); ok {
			retiredAux += n
		}
		CancelUploads(cancels)
	})
	if !s.Closed() || canceled["z"] != 1 || s.Len() != 0 || retiredAux != 5 {
		t.Fatalf("Close state: closed=%v canceled=%v len=%d retiredAux=%d", s.Closed(), canceled, s.Len(), retiredAux)
	}
	// Operations after Close fail cleanly.
	if _, ok := s.Stash(nil, true); ok {
		t.Fatal("Stash succeeded after Close")
	}
}

func TestNormalizeRestoredReleasesEmptyHighCapSlice(t *testing.T) {
	backing := make([]byte, 0, 4096)
	entry := Entry{ID: "a", Name: "empty.txt", Data: backing}
	entry.NormalizeRestored()
	if entry.Data == nil || len(entry.Data) != 0 || cap(entry.Data) != 0 {
		t.Fatalf("empty high-cap Data = len:%d cap:%d nil:%v, want non-nil len:0 cap:0", len(entry.Data), cap(entry.Data), entry.Data == nil)
	}
	nilEntry := Entry{ID: "b", Name: "nil.txt"}
	nilEntry.NormalizeRestored()
	if nilEntry.Data != nil {
		t.Fatalf("nil Data became non-nil: %v", nilEntry.Data)
	}
}

func TestBeginReplaceFinishIdempotentAndNestedSafe(t *testing.T) {
	var s Store
	s.CommitAdded([]Entry{{ID: "a", Name: "a.txt"}}, false, nil)
	_, tokA, ok := s.StartUpload(s.Epoch(), "a")
	if !ok {
		t.Fatal("StartUpload(a) failed")
	}
	s.SetAttemptCancel(tokA, func() {})
	_, finish1 := s.BeginReplace()

	s.CommitAdded([]Entry{{ID: "b", Name: "b.txt"}}, false, nil)
	_, tokB, ok := s.StartUpload(s.Epoch(), "b")
	if !ok {
		t.Fatal("StartUpload(b) failed")
	}
	s.SetAttemptCancel(tokB, func() {})
	oldB, finish2 := s.BeginReplace()

	// Out-of-order finish1 must remove only its own retiring map, not oldB,
	// and a repeated call must be a safe no-op.
	finish1()
	finish1()
	if len(s.retiring) != 1 || s.retiring[0].cancels["b"] == nil || len(oldB) != 1 {
		t.Fatalf("out-of-order/repeated finish1 corrupted retiring stack: len=%d", len(s.retiring))
	}
	finish2()
	finish2()
	if len(s.retiring) != 0 {
		t.Fatalf("retiring stack not empty after finish2: len=%d", len(s.retiring))
	}
}
