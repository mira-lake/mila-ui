package statuscore

import "testing"

func TestSavesRejectsStaleOrUnownedReceipts(t *testing.T) {
	var saves Saves[string, string]
	old, ok := saves.Begin("owner", "field", "apply", 1, "old", Unsaved)
	if !ok {
		t.Fatal("first edit rejected")
	}
	current, ok := saves.Begin("owner", "field", "reset", 2, "current", Saving)
	if !ok || current.Request <= old.Request || saves.Pending() != current {
		t.Fatal("superseding attempt lost identity")
	}
	for _, tc := range []struct {
		r            Request[string]
		owner, field string
		outcome      SaveState
	}{
		{old, "owner", "field", Confirmed}, {Request[string]{}, "owner", "field", SaveFailed},
		{current, "other", "field", Confirmed}, {current, "owner", "other", SaveUnknown},
		{current, "owner", "field", Saving},
	} {
		if _, ok := saves.Receive(tc.r, tc.owner, tc.field, 2, tc.outcome); ok || saves.Pending() != current {
			t.Fatal("invalid receipt changed pending write", tc)
		}
	}
	for _, change := range []func(*Request[string]){
		func(r *Request[string]) { r.Operation = "wrong" }, func(r *Request[string]) { r.Version++ },
		func(r *Request[string]) { r.Field = "wrong" }, func(r *Request[string]) { r.Ref = "wrong" },
	} {
		q := current
		change(&q)
		if _, ok := saves.Receive(q, q.Ref, q.Field, q.Version, Confirmed); ok {
			t.Fatal("accepted modified original token", q)
		}
	}
	got, ok := saves.Receive(current, "owner", "field", 2, Confirmed)
	if !ok || got != (Receipt[string]{Current: true, State: Confirmed, Value: "current"}) || saves.Pending() != (Request[string]{}) || saves.value != "" {
		t.Fatalf("current receipt = %+v, pending = %+v", got, saves.Pending())
	}
	if _, ok := saves.Receive(current, "owner", "field", 2, Confirmed); ok {
		t.Fatal("replayed completion")
	}
}

func TestUnknownSaveReconcilesAfterFurtherEdits(t *testing.T) {
	var saves Saves[int, string]
	r, _ := saves.Begin(1, "mode", "save", 4, "first", Unchanged)
	if state, ok := saves.Edit(Saving); !ok || state != Unsaved {
		t.Fatal("edit during saving", state, ok)
	}
	got, ok := saves.Receive(r, 1, "mode", 5, SaveUnknown)
	if !ok || got.Current || got.State != SaveUnknown || saves.Pending() != r {
		t.Fatal("lost uncertain earlier receipt", got)
	}
	if state, ok := saves.Edit(SaveUnknown); !ok || state != SaveUnknown {
		t.Fatal("edit cleared uncertain receipt")
	}
	if next, ok := saves.Begin(1, "mode", "retry", 6, "revised", SaveUnknown); ok || next != (Request[int]{}) || saves.Pending() != r {
		t.Fatal("unreconciled write replaced")
	}
	got, ok = saves.Receive(r, 1, "mode", 6, Confirmed)
	if !ok || got != (Receipt[string]{State: Unsaved, Value: "first"}) || saves.value != "" {
		t.Fatalf("earlier saved evidence = %+v", got)
	}
	for _, current := range []bool{false, true} {
		r, _ = saves.Begin(1, "mode", "save", 7, "draft", Unsaved)
		version, want := uint64(8), Unsaved
		if current {
			version, want = 7, SaveFailed
		}
		got, ok = saves.Receive(r, 1, "mode", version, SaveFailed)
		if !ok || got.Current != current || got.State != want || saves.Pending() != (Request[int]{}) {
			t.Errorf("failed receipt = %+v", got)
		}
	}
}

func TestCloseDropsInFlightValue(t *testing.T) {
	var saves Saves[int, *int]
	v := 1
	r, _ := saves.Begin(1, "field", "save", 1, &v, Unsaved)
	saves.Close()
	saves.Close()
	if !saves.Closed() || saves.Pending() != (Request[int]{}) || saves.value != nil {
		t.Fatal("closed field retained write")
	}
	if _, ok := saves.Edit(Unchanged); ok {
		t.Error("closed edit accepted")
	}
	if _, ok := saves.Begin(1, "field", "save", 2, &v, Unsaved); ok {
		t.Error("closed write accepted")
	}
	if _, ok := saves.Receive(r, 1, "field", 1, Confirmed); ok {
		t.Error("closed receipt accepted")
	}
}
