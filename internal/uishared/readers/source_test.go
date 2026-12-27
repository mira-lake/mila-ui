package readers

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestReplacementAndDeferredText(t *testing.T) {
	ui.TakeTurn(t)
	type options struct{ Group int }
	trigger := ui.NewSignal(0)
	reads := 0
	text := StringGetter(func() string {
		reads++
		return "label"
	})
	if reads != 0 || text() != "label" || reads != 1 {
		t.Fatalf("deferred text read %d times", reads)
	}
	var changes, publications int
	tt := ui.NewTester(func() {
		get := func() options { return options{trigger.Get() / 2} }
		equal := Memo(get).Get
		always := Replacement(options{}, get)
		ui.WatchFunc(equal, func(options, options) { changes++ }, nil)
		ui.WatchFunc(always, func(options, options) { publications++ }, nil)
	}, 80, 80)
	defer tt.Close()
	tt.Frame()
	for i := 1; i <= 3; i++ {
		trigger.Set(i)
		tt.Frame()
	}
	if changes != 2 || publications != 4 {
		t.Fatalf("got %d distinct changes over %d publications", changes, publications)
	}
}

func TestLiveSourceSamplingAndSnapshotOwnership(t *testing.T) {
	ui.TakeTurn(t)
	type options struct{ Label string }
	var live func() options
	var liveReads int
	s := ui.NewSignal("first")
	items := []int{1, 2}
	var snapshot func() []int
	tt := ui.NewTester(func() {
		var dynamic bool
		var first options
		live, dynamic, first = LiveSource[options](func() options {
			liveReads++
			return options{s.Get()}
		})
		if !dynamic || first.Label != "first" {
			t.Errorf("initial live value %v, dynamic %v", first, dynamic)
		}
		snapshot, _, _ = InitialSlice(items, nil)
	}, 80, 80)
	defer tt.Close()
	items[0] = 7
	if snapshot()[0] != 1 {
		t.Fatal("static snapshot aliases caller storage")
	}
	if got := Resolve("fallback", nil); got != "fallback" {
		t.Fatalf("Resolve static = %q, want fallback", got)
	}
	if got := Resolve("fallback", func() string { return "override" }); got != "override" {
		t.Fatalf("Resolve override = %q, want override", got)
	}
	for _, label := range []string{"first", "first", "second"} {
		s.Set(label)
		if ui.Untrack(live).Label != label {
			t.Fatalf("stale value after changing to %q", label)
		}
	}
	if liveReads != 4 {
		t.Fatalf("live reads = %d, want 4", liveReads)
	}
	for _, input := range []any{(*ui.Signal[options])(nil), (*ui.Async[options])(nil), (*ui.Memo[options])(nil), (func() options)(nil)} {
		if read, dynamic, initial := LiveSource[options](input); dynamic || initial != (options{}) || read() != initial {
			t.Fatalf("typed nil %T became a live option", input)
		}
	}
	if nilSnap, dyn := slice([]int(nil), nil); dyn || nilSnap() != nil {
		t.Fatal("nil slice snapshot should remain nil")
	}
	if emptySnap, dyn := slice([]int{}, nil); dyn || emptySnap() == nil || len(emptySnap()) != 0 {
		t.Fatal("empty non-nil slice snapshot should preserve non-nil empty semantics")
	}
}

func TestListSnapshotOwnership(t *testing.T) {
	ui.TakeTurn(t)
	items := []int{1}
	borrowed := SplitList[int](items).Snapshot()
	isolated := ListOf[int](items).Snapshot()
	version := ui.NewSignal(0)
	var live func() []int
	tt := ui.NewTester(func() {
		live = SplitList[int](func() []int {
			version.Get()
			return items
		}).Snapshot()
	}, 80, 80)
	defer tt.Close()
	first := ui.Untrack(live)
	items[0] = 2
	if borrowed()[0] != 2 || isolated()[0] != 1 || first[0] != 1 || &ui.Untrack(live)[0] != &first[0] {
		t.Fatal("unexpected aliasing before publication")
	}
	version.Set(1)
	tt.Frame()
	second := ui.Untrack(live)
	if second[0] != 2 || first[0] != 1 || &second[0] == &items[0] {
		t.Fatal("publication did not isolate snapshots")
	}
}
