package statuscore

import "testing"

func TestSavesRejectsStaleOrUnownedReceipts(t *testing.T) {
	var saves Saves
	owner := PreferenceRef{Target: "owner"}
	other := PreferenceRef{Target: "other"}
	old, ok := saves.Begin(owner, "field", "apply", 1, "old", Unsaved)
	if !ok {
		t.Fatal("first edit rejected")
	}
	current, ok := saves.Begin(owner, "field", "reset", 2, "current", saving)
	if !ok || current.Request <= old.Request || saves.Pending() != current {
		t.Fatal("superseding attempt lost identity")
	}
	for _, tc := range []struct {
		r       Request
		owner   PreferenceRef
		field   string
		outcome SaveState
	}{
		{old, owner, "field", Confirmed}, {Request{}, owner, "field", SaveFailed},
		{current, other, "field", Confirmed}, {current, owner, "other", SaveUnknown},
		{current, owner, "field", saving},
	} {
		if _, ok := saves.Receive(tc.r, tc.owner, tc.field, 2, tc.outcome); ok || saves.Pending() != current {
			t.Fatal("invalid receipt changed pending write", tc)
		}
	}
	for _, change := range []func(*Request){
		func(r *Request) { r.Operation = "wrong" }, func(r *Request) { r.Version++ },
		func(r *Request) { r.Field = "wrong" }, func(r *Request) { r.Ref = PreferenceRef{Target: "wrong"} },
	} {
		q := current
		change(&q)
		if _, ok := saves.Receive(q, q.Ref, q.Field, q.Version, Confirmed); ok {
			t.Fatal("accepted modified original token", q)
		}
	}
	got, ok := saves.Receive(current, owner, "field", 2, Confirmed)
	if !ok || got != (Receipt{Current: true, State: Confirmed, Value: "current"}) || saves.Pending() != (Request{}) || saves.value != nil {
		t.Fatalf("current receipt = %+v, pending = %+v", got, saves.Pending())
	}
	if _, ok := saves.Receive(current, owner, "field", 2, Confirmed); ok {
		t.Fatal("replayed completion")
	}
}

func TestUnknownSaveReconcilesAfterFurtherEdits(t *testing.T) {
	var saves Saves
	ref := PreferenceRef{Target: "t1", Window: "w1"}
	r, _ := saves.Begin(ref, "mode", "save", 4, "first", unchanged)
	if state, ok := saves.Edit(saving); !ok || state != Unsaved {
		t.Fatal("edit during saving", state, ok)
	}
	got, ok := saves.Receive(r, ref, "mode", 5, SaveUnknown)
	if !ok || got.Current || got.State != SaveUnknown || saves.Pending() != r {
		t.Fatal("lost uncertain earlier receipt", got)
	}
	if state, ok := saves.Edit(SaveUnknown); !ok || state != SaveUnknown {
		t.Fatal("edit cleared uncertain receipt")
	}
	if next, ok := saves.Begin(ref, "mode", "retry", 6, "revised", SaveUnknown); ok || next != (Request{}) || saves.Pending() != r {
		t.Fatal("unreconciled write replaced")
	}
	got, ok = saves.Receive(r, ref, "mode", 6, Confirmed)
	if !ok || got != (Receipt{State: Unsaved, Value: "first"}) || saves.value != nil {
		t.Fatalf("earlier saved evidence = %+v", got)
	}
	for _, current := range []bool{false, true} {
		r, _ = saves.Begin(ref, "mode", "save", 7, "draft", Unsaved)
		version, want := uint64(8), Unsaved
		if current {
			version, want = 7, SaveFailed
		}
		got, ok = saves.Receive(r, ref, "mode", version, SaveFailed)
		if !ok || got.Current != current || got.State != want || saves.Pending() != (Request{}) {
			t.Errorf("failed receipt = %+v", got)
		}
	}
}

func TestCloseDropsInFlightValue(t *testing.T) {
	var saves Saves
	ref := PreferenceRef{Target: "t1"}
	v := 1
	r, _ := saves.Begin(ref, "field", "save", 1, &v, Unsaved)
	saves.Close()
	saves.Close()
	if !saves.Closed() || saves.Pending() != (Request{}) || saves.value != nil {
		t.Fatal("closed field retained write")
	}
	if _, ok := saves.Edit(unchanged); ok {
		t.Error("closed edit accepted")
	}
	if _, ok := saves.Begin(ref, "field", "save", 2, &v, Unsaved); ok {
		t.Error("closed write accepted")
	}
	if _, ok := saves.Receive(r, ref, "field", 1, Confirmed); ok {
		t.Error("closed receipt accepted")
	}
}

func TestSavesUnknownSurvivesCallerState(t *testing.T) {
	var s Saves
	ref := PreferenceRef{Target: "owner"}
	r, _ := s.Begin(ref, "field", "save", 1, "draft", Unsaved)
	s.Receive(r, ref, "field", 1, SaveUnknown)
	if _, ok := s.Begin(ref, "field", "save", 1, "draft", unchanged); ok || s.Pending() != r {
		t.Fatal("caller state replaced uncertain request")
	}
	if state, _ := s.Edit(unchanged); state != SaveUnknown {
		t.Fatal("edit cleared unknown lock")
	}
	if _, ok := s.Receive(r, ref, "field", 1, SaveFailed); !ok {
		t.Fatal("reconciliation rejected")
	}
	if _, ok := s.Begin(ref, "field", "save", 1, "draft", Unsaved); !ok {
		t.Fatal("reconciliation did not release lock")
	}
}
