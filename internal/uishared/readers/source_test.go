package readers

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSourceEqualityAndDeferredText(t *testing.T) {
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
		equal, _, _ := ComparableSource[options](get)
		always, _, _ := Source[options](get)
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

func TestSourceSamplingAndSnapshotOwnership(t *testing.T) {
	ui.TakeTurn(t)
	type options struct{ Label string }
	var cached, live func() options
	var cachedReads, liveReads int
	s := ui.NewSignal("first")
	items := []int{1, 2}
	var snapshot func() []int
	var copied func() *options
	static := options{"static"}
	tt := ui.NewTester(func() {
		var dynamic bool
		var first options
		cached, dynamic, first = Source[options](func() options {
			cachedReads++
			return options{s.Get()}
		})
		if !dynamic || first.Label != "first" {
			t.Errorf("initial cached value %v, dynamic %v", first, dynamic)
		}
		live, dynamic, first = LiveSource[options](func() options {
			liveReads++
			return options{s.Get()}
		})
		if !dynamic || first.Label != "first" {
			t.Errorf("initial live value %v, dynamic %v", first, dynamic)
		}
		snapshot, _, _ = InitialSlice(items, nil)
		copied, _ = Pointer(&static, nil)
	}, 80, 80)
	defer tt.Close()
	items[0] = 7
	static.Label = "changed"
	if snapshot()[0] != 1 || copied().Label != "static" {
		t.Fatal("static snapshot aliases caller storage")
	}
	for _, label := range []string{"first", "first", "second"} {
		s.Set(label)
		if ui.Untrack(cached).Label != label || ui.Untrack(live).Label != label {
			t.Fatalf("stale value after changing to %q", label)
		}
	}
	if cachedReads != 2 || liveReads != 4 {
		t.Fatalf("cached %d, live %d", cachedReads, liveReads)
	}
	for _, input := range []any{(*ui.Signal[options])(nil), (*ui.Async[options])(nil), (*ui.Memo[options])(nil), (func() options)(nil)} {
		if read, dynamic, initial := Source[options](input); dynamic || initial != (options{}) || read() != initial {
			t.Fatalf("typed nil %T became a live option", input)
		}
	}
}

func TestSlotSourceTracksNewCapturesAndClearing(t *testing.T) {
	ui.TakeTurn(t)
	var got int
	var read func() Slot
	n := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		read, _ = SlotSource(nil, func() func() {
			i := n.Get()
			if i == 0 {
				return nil
			}
			return func() { got = i }
		})
	}, 80, 80)
	defer tt.Close()
	for _, i := range []int{1, 2, 0, 3} {
		n.Set(i)
		slot := ui.Untrack(read)
		if i == 0 {
			if slot.Build != nil || slot.Version != 0 {
				t.Fatal("cleared slot retained its builder")
			}
			continue
		}
		slot.Build()
		if slot.Version != uint64(i) || got != i {
			t.Fatalf("version %d, content %d, want %d", slot.Version, got, i)
		}
	}
}
