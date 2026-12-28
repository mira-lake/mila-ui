package readers

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/egoist/mygo/ui"
)

func TestWatchSnapshotAsyncAndCleanup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ui.TakeTurn(t)
		type item struct {
			ID    int
			Label string
		}
		type change struct{ next, previous item }
		var changes []change
		var retired []int
		key := ui.NewSignal(1)
		side := ui.NewSignal(0)
		release := make(chan struct{})
		tt := ui.NewTester(func() {
			loaded := ui.NewAsync(key.Get, func(_ context.Context, id int) (item, error) {
				<-release
				return item{id, "ready"}, nil
			})
			WatchSnapshot(loaded.Get, func(next, previous item) {
				side.Get()
				changes = append(changes, change{next, previous})
				ui.OnCleanup(func() { retired = append(retired, next.ID) })
			})
		}, 80, 80)
		defer tt.Close()
		synctest.Wait()
		tt.Frame()
		if len(changes) != 0 {
			t.Fatal("pending input published a zero value")
		}
		close(release)
		synctest.Wait()
		tt.Frame()
		side.Set(1)
		tt.Frame()
		key.Set(2)
		tt.Frame()
		synctest.Wait()
		tt.Frame()
		first, second := item{1, "ready"}, item{2, "ready"}
		if !slices.Equal(changes, []change{{first, item{}}, {second, first}}) || !slices.Equal(retired, []int{1}) {
			t.Fatalf("changes %v, retired %v", changes, retired)
		}
	})
}

func TestWatchSnapshotDeduplicatesBeforeApply(t *testing.T) {
	ui.TakeTurn(t)
	type selection struct{ ID int }
	source := ui.NewSignal(0)
	other := ui.NewSignal(0)
	var reads int
	var seen [][2]int
	tt := ui.NewTester(func() {
		WatchSnapshot(func() selection {
			reads++
			return selection{source.Get() / 2}
		}, func(next, previous selection) {
			other.Get()
			seen = append(seen, [2]int{next.ID, previous.ID})
		})
	}, 80, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
	other.Set(1)
	tt.Frame()
	for i := 1; i <= 4; i++ {
		source.Set(i)
		tt.Frame()
	}
	if reads != 5 || !slices.Equal(seen, [][2]int{{0, 0}, {1, 0}, {2, 1}}) {
		t.Fatalf("reads %d, applied %v", reads, seen)
	}
}

func TestWatchAndVersionMemoRefreshAllocFree(t *testing.T) {
	ui.TakeTurn(t)
	type snap struct{ a, b int }
	src := ui.NewSignal(0)
	var cur snap
	var has bool
	var applied int
	var readVal func() snap
	tt := ui.NewTester(func() {
		ver := VersionMemo(func() bool {
			next := snap{src.Get() / 2, src.Get() % 2}
			if !has || next != cur {
				cur = next
				has = true
				return true
			}
			return false
		})
		readVal = func() snap {
			ver.Get()
			return cur
		}
		var next, prev snap
		Watch(func() bool {
			next = readVal()
			return next == prev
		}, func() {
			applied++
			prev = next
		})
	}, 80, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
	if applied != 1 {
		t.Fatalf("initial applied = %d, want 1", applied)
	}
	step := 1
	allocs := testing.AllocsPerRun(32, func() {
		step++
		src.Set(step)
		tt.Frame()
	})
	if allocs != 0 {
		t.Fatalf("Watch + VersionMemo refresh allocated %.2f allocs/run, want 0", allocs)
	}
	if applied != step {
		t.Fatalf("expected every step applied, got applied=%d want %d", applied, step)
	}
}

func TestWatchFirstRunAndRetryBypassEqual(t *testing.T) {
	ui.TakeTurn(t)
	src := ui.NewSignal(0)
	samples := 0
	applied := 0
	retrySrc := ui.NewSignal(0)
	retryAttempts := 0
	retrySucceeded := 0
	tt := ui.NewTester(func() {
		Watch(func() bool {
			_ = src.Get()
			samples++
			return true
		}, func() {
			applied++
		})

		ui.Errored(func(err error, reset func()) {
			_ = err
			_ = reset
		}, func() {
			Watch(func() bool {
				_ = retrySrc.Get()
				return true
			}, func() {
				retryAttempts++
				if retryAttempts == 1 {
					panic("transient apply failure")
				}
				retrySucceeded++
			})
		})
	}, 80, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
	if applied != 1 {
		t.Fatalf("first successful sample must run apply even when equal=true: applied=%d", applied)
	}
	src.Set(1)
	tt.Frame()
	if samples < 2 || applied != 1 {
		t.Fatalf("subsequent equal=true sample must skip apply: samples=%d applied=%d", samples, applied)
	}
	if retryAttempts != 1 || retrySucceeded != 0 {
		t.Fatalf("initial failed apply state: attempts=%d succeeded=%d", retryAttempts, retrySucceeded)
	}
	retrySrc.Set(1)
	tt.Frame()
	if retryAttempts != 2 || retrySucceeded != 1 {
		t.Fatalf("retry after failed apply must bypass equal=true: attempts=%d succeeded=%d", retryAttempts, retrySucceeded)
	}
	retrySrc.Set(2)
	tt.Frame()
	if retryAttempts != 2 || retrySucceeded != 1 {
		t.Fatalf("after apply succeeded, equal=true must skip apply: attempts=%d succeeded=%d", retryAttempts, retrySucceeded)
	}
}

func TestByteMemoAndLayoutWatchRefreshAllocFree(t *testing.T) {
	ui.TakeTurn(t)
	type layout struct {
		fit           bool
		width, height float32
	}
	src := ui.NewSignal(0)
	var got, prev layout
	tt := ui.NewTester(func() {
		mode := Memo(func() uint8 { return uint8(src.Get() & 1) })
		WatchFunc(func() layout {
			return layout{mode.Get() != 0, float32(src.Get()), 32}
		}, func(next, previous layout) {
			got, prev = next, previous
		}, func(a, b layout) bool { return a == b })
	}, 80, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
	step := 0
	if n := testing.AllocsPerRun(32, func() {
		step++
		src.Set(step)
		tt.Frame()
	}); n != 0 {
		t.Fatalf("memo and layout refresh allocated %v times per frame", n)
	}
	if got != (layout{step%2 != 0, float32(step), 32}) || prev != (layout{step%2 == 0, float32(step - 1), 32}) {
		t.Fatalf("layout changed from %+v to %+v at step %d", prev, got, step)
	}
}

func TestWatchFuncComparesOnlyCommittedValues(t *testing.T) {
	ui.TakeTurn(t)
	src := ui.NewSignal(1)
	var attempts, comparisons int
	tt := ui.NewTester(func() {
		ui.Errored(func(error, func()) {}, func() {
			WatchFunc(func() *int {
				v := src.Get() / 2
				return &v
			}, func(next, prev *int) {
				attempts++
				if prev != nil {
					t.Errorf("initial apply got previous %v", *prev)
				}
				if attempts == 1 {
					panic("retry")
				}
			}, func(a, b *int) bool {
				comparisons++
				if a == nil {
					t.Error("compared before first successful apply")
					return false
				}
				return *a == *b
			})
		})
	}, 80, 80)
	defer tt.Close()
	src.Set(2)
	tt.Frame()
	if attempts != 2 || comparisons != 0 {
		t.Fatalf("after retry: attempts=%d comparisons=%d", attempts, comparisons)
	}
	src.Set(3)
	tt.Frame()
	if attempts != 2 || comparisons != 1 {
		t.Fatalf("after equal publication: attempts=%d comparisons=%d", attempts, comparisons)
	}
}

func TestWatchSeeded(t *testing.T) {
	for _, async := range []bool{false, true} {
		for _, first := range []int{7, 8} {
			t.Run(fmt.Sprintf("async=%t/first=%d", async, first), func(t *testing.T) {
				ui.TakeTurn(t)
				var publish func(int)
				var changes [][2]int
				tt := ui.NewTester(func() {
					var read func() int
					if async {
						input, source := ui.NewAsyncSource[int]()
						read, publish = input.Get, source.Resolve
					} else {
						input := ui.NewSignal(first)
						read, publish = input.Get, input.Set
					}
					WatchSeeded(7, read, func(next, prev int) { changes = append(changes, [2]int{next, prev}) })
				}, 80, 80)
				defer tt.Close()
				if async && len(changes) != 0 {
					t.Fatal("pending source applied")
				}
				for _, v := range []int{first, first, 9, 7} {
					publish(v)
					tt.Frame()
				}
				want := [][2]int{{9, first}, {7, 9}}
				if first != 7 {
					want = append([][2]int{{first, 7}}, want...)
				}
				if !slices.Equal(changes, want) {
					t.Fatalf("changes %v, want %v", changes, want)
				}
			})
		}
	}
}
