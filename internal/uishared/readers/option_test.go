package readers

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestScalarInputs(t *testing.T) {
	type flag bool
	type label string
	b, dynamic, initial := Bool(flag(true))
	if dynamic || !initial || !b() {
		t.Fatal("named bool lost its value")
	}
	s, dynamic, value := String(label("named"))
	if dynamic || value != "named" || s() != value {
		t.Fatal("named string lost its value")
	}
	check := func(read func() string, dynamic bool, initial string) {
		t.Helper()
		if dynamic || initial != "" || read() != "" {
			t.Error("typed nil should be an empty static input")
		}
	}
	check(String((*ui.Signal[string])(nil)))
	check(MemoString((*ui.Memo[string])(nil)))
	check(String((*ui.Async[string])(nil)))
	check(MemoString((func() string)(nil)))
}

func TestOptionsShareSamplesAndSnapshotSlices(t *testing.T) {
	ui.TakeTurn(t)
	version := ui.NewSignal(0)
	items := []string{"first"}
	var read func() []string
	var text func() string
	var samples, liveCalls int
	var seen []string
	tt := ui.NewTester(func() {
		fixed, dynamic := Slice(items, nil)
		items[0] = "second"
		if dynamic || fixed()[0] != "first" {
			t.Error("static slice still aliases its caller")
		}
		read, _ = Slice(nil, func() []string { version.Get(); return items })
		live, _, _ := String(func() string { liveCalls++; return "live" })
		live()
		source := func() string { samples++; return read()[0] }
		var initial string
		text, dynamic, initial = InitialString("fallback", source)
		if !dynamic || initial != "second" {
			t.Errorf("unexpected initial text %q", initial)
		}
		ui.Watch(text, func(v, _ string) { seen = append(seen, v) })
	}, 100, 100)
	t.Cleanup(tt.Close)
	tt.Frame()
	items[0] = "third"
	if ui.Untrack(read)[0] != "second" || ui.Untrack(text) != "second" || samples != 1 || liveCalls != 2 {
		t.Fatalf("lost snapshot or wrong sampling, cached %d, live %d", samples, liveCalls)
	}
	version.Set(1)
	tt.Frame()
	if !slices.Equal(seen, []string{"second", "third"}) || samples != 2 {
		t.Fatalf("got %q over %d samples", seen, samples)
	}
}

func TestCloneSourceTimingAndOwnership(t *testing.T) {
	ui.TakeTurn(t)
	clone := slices.Clone[[]int]
	items := []int{1}
	fixed, dynamic := CloneSource(items, clone)
	items[0] = 2
	if dynamic || fixed()[0] != 1 {
		t.Fatal("static input was not isolated at bind time")
	}

	for _, v := range []any{(func() []int)(nil), (*ui.Signal[[]int])(nil), (*ui.Memo[[]int])(nil), (*ui.Async[[]int])(nil)} {
		if read, live := CloneSource(v, clone); live || read() != nil {
			t.Fatalf("typed nil %T was not an empty fixed list", v)
		}
	}

	calls := 0
	source := ui.NewSignalFunc(items, nil)
	var read func() []int
	tt := ui.NewTester(func() {
		sample, live := CloneSource(func() []int {
			calls++
			return source.Get()
		}, clone)
		if !live || calls != 0 {
			t.Fatal("binding should defer the first live sample")
		}
		read = ui.NewMemoFunc(sample, nil).Get
	}, 80, 80)
	defer tt.Close()

	first := ui.Untrack(read)
	items[0] = 3
	if first[0] != 2 || ui.Untrack(read)[0] != 2 || calls != 1 {
		t.Fatal("unpublished edits changed the snapshot")
	}
	source.Notify()
	if ui.Untrack(read)[0] != 3 || first[0] != 2 || calls != 2 {
		t.Fatal("reusing a source buffer should publish an independent snapshot")
	}
}
