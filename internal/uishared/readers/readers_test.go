package readers

import (
	"context"
	"testing"

	"github.com/egoist/mygo/ui"
)

type mapReader map[int]bool
type sliceReader []bool
type chanReader chan bool
type funcReader func() bool
type valueReader struct{ ui.Reader[bool] }

func TestSameReaderValues(t *testing.T) {
	first, second := ui.NewSignal(true), ui.NewSignal(true)
	if !Same(first, first) || Same(first, second) || Same(first, (*ui.Signal[bool])(nil)) {
		t.Fatal("expected reader identity to be independent of the current value")
	}
	if !Same(nil, mapReader(nil)) || !Same(sliceReader(nil), (*ui.Signal[bool])(nil)) {
		t.Fatal("absent readers should be equivalent")
	}
	opaque := valueReader{mapReader{}}
	if Same(opaque, opaque) || !Same(&opaque, &opaque) {
		t.Fatal("only the pointer to the wrapper supports equality")
	}
}

func (mapReader) Get() bool    { panic("unexpected Get") }
func (mapReader) Peek() bool   { panic("unexpected Peek") }
func (sliceReader) Get() bool  { panic("unexpected Get") }
func (sliceReader) Peek() bool { panic("unexpected Peek") }
func (chanReader) Get() bool   { panic("unexpected Get") }
func (chanReader) Peek() bool  { panic("unexpected Peek") }
func (funcReader) Get() bool   { panic("unexpected Get") }
func (funcReader) Peek() bool  { panic("unexpected Peek") }

func TestIsNilDoesNotSubscribe(t *testing.T) {
	ui.TakeTurn(t)
	source := ui.NewSignal(false)
	tick := ui.NewSignal(0)
	runs := 0
	tt := ui.NewTester(func() {
		ui.Watch(func() int {
			runs++
			if IsNil(source) {
				t.Error("non-nil signal reported as absent")
			}
			return tick.Get()
		}, func(int, int) {})
	}, 32, 32)
	t.Cleanup(tt.Close)
	tt.Frame()
	initial := runs
	source.Set(true)
	tt.Frame()
	if initial == 0 || runs != initial {
		t.Fatalf("checking presence tracked the signal: %d runs, then %d", initial, runs)
	}
	tick.Set(1)
	tt.Frame()
	if runs != initial+1 {
		t.Fatalf("control did not invalidate the computation once: %d runs, then %d", initial, runs)
	}
}

func TestIsNilWithoutSampling(t *testing.T) {
	for _, r := range []ui.Reader[bool]{
		nil, (*ui.Signal[bool])(nil), (*ui.Memo[bool])(nil), (*ui.Async[bool])(nil),
		(*valueReader)(nil), mapReader(nil), sliceReader(nil), chanReader(nil), funcReader(nil),
	} {
		if !IsNil(r) {
			t.Errorf("missed nil %T", r)
		}
	}
	for _, r := range []ui.Reader[bool]{
		ui.NewSignal(false), new(ui.Memo[bool]), new(ui.Async[bool]),
		valueReader{}, &valueReader{}, mapReader{}, sliceReader{}, make(chanReader),
		funcReader(func() bool { return false }),
	} {
		if IsNil(r) {
			t.Errorf("treated present %T as nil", r)
		}
	}
}

func TestMemoUntrackAndWatchFunc(t *testing.T) {
	ui.TakeTurn(t)
	type pair struct{ a, b int }
	src := ui.NewSignal(0)
	ready := make(chan int, 1)
	var runs, watchRuns int
	var lastPair pair
	tt := ui.NewTester(func() {
		asyncSrc := ui.NewAsync(func() int { return 1 }, func(ctx context.Context, _ int) (int, error) {
			select {
			case v := <-ready:
				return v, nil
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		})
		m := Memo(func() pair {
			runs++
			v := src.Get()
			return pair{v / 2, v % 2}
		})
		WatchFunc(m.Get, func(cur, _ pair) {
			watchRuns++
			lastPair = cur
		}, func(a, b pair) bool { return a.a == b.a })

		if got := UntrackValue(func() int { return src.Get() }); got != 0 {
			t.Fatalf("UntrackValue = %d, want 0", got)
		}
		var untracked int
		Untrack(func() { untracked = src.Get() })
		if untracked != 0 {
			t.Fatalf("Untrack = %d, want 0", untracked)
		}

		am := Memo(func() int { return asyncSrc.Get() })
		ui.Text(func() string {
			if am.Get() > 0 {
				return "ready"
			}
			return "zero"
		})
	}, 40, 40)
	t.Cleanup(tt.Close)
	tt.Frame()
	if watchRuns != 1 || lastPair != (pair{0, 0}) {
		t.Fatalf("initial watchRuns=%d lastPair=%+v", watchRuns, lastPair)
	}
	src.Set(1) // same a=0, different b=1 -> watch equality skips
	tt.Frame()
	if watchRuns != 1 {
		t.Fatalf("equal WatchFunc triggered: watchRuns=%d", watchRuns)
	}
	src.Set(2) // a=1 -> watch runs
	tt.Frame()
	if watchRuns != 2 || lastPair != (pair{1, 0}) {
		t.Fatalf("after change watchRuns=%d lastPair=%+v", watchRuns, lastPair)
	}
	ready <- 5
	tt.Frame()
	if runs < 3 {
		t.Fatalf("unexpected memo runs=%d", runs)
	}
}

func TestFloat64AndMemoFloat64(t *testing.T) {
	type customFloat float64
	type customInt int32
	type customUint uint16

	for _, tc := range []struct {
		name string
		in   any
		want float64
	}{
		{"float64", 1.5, 1.5},
		{"float32", float32(2.25), 2.25},
		{"int", 7, 7},
		{"zero", 0.0, 0},
		{"customFloat", customFloat(3.5), 3.5},
		{"customInt", customInt(-4), -4},
		{"customUint", customUint(9), 9},
		{"nilFunc", (func() float64)(nil), 0},
		{"nilReader", (*ui.Signal[float64])(nil), 0},
		{"nilAny", nil, 0},
	} {
		read, dyn, init := Float64(tc.in)
		if dyn || init != tc.want || read() != tc.want {
			t.Fatalf("Float64(%s) = (read=%v, dyn=%v, init=%v), want %v", tc.name, read(), dyn, init, tc.want)
		}
		mread, mdyn := MemoFloat64(tc.in)
		if mdyn || mread() != tc.want {
			t.Fatalf("MemoFloat64(%s) = (read=%v, dyn=%v), want %v", tc.name, mread(), mdyn, tc.want)
		}
	}

	sig := ui.NewSignal(10.0)
	var gotRead, gotMemo float64
	tt := ui.NewTester(func() {
		r, dyn, init := Float64(sig)
		if !dyn || init != 10 {
			t.Fatalf("Float64(signal): dyn=%v init=%v", dyn, init)
		}
		mr, mdyn := MemoFloat64(func() float64 { return sig.Get() * 2 })
		if !mdyn {
			t.Fatal("MemoFloat64(func): expected dynamic")
		}
		ui.Watch(func() float64 { return r() }, func(v, _ float64) { gotRead = v })
		ui.Watch(func() float64 { return mr() }, func(v, _ float64) { gotMemo = v })
	}, 40, 40)
	t.Cleanup(tt.Close)
	tt.Frame()
	if gotRead != 10 || gotMemo != 20 {
		t.Fatalf("initial reactive values: gotRead=%v gotMemo=%v", gotRead, gotMemo)
	}
	sig.Set(15)
	tt.Frame()
	if gotRead != 15 || gotMemo != 30 {
		t.Fatalf("updated reactive values: gotRead=%v gotMemo=%v", gotRead, gotMemo)
	}
}
