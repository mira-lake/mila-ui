package readers

import (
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
	if !Same[bool](nil, mapReader(nil)) || !Same[bool](sliceReader(nil), (*ui.Signal[bool])(nil)) {
		t.Fatal("absent readers should be equivalent")
	}
	opaque := valueReader{mapReader{}}
	if Same[bool](opaque, opaque) || !Same[bool](&opaque, &opaque) {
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
