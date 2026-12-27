package mount

import (
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:noinline
func armCleanupDrain() <-chan struct{} {
	drained := make(chan struct{})
	sentinel := new(int)
	runtime.AddCleanup(sentinel, func(ch chan struct{}) { close(ch) }, drained)
	return drained
}

func waitForGC(cond func() bool) bool {
	if cond() {
		return true
	}
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		drained := armCleanupDrain()
		runtime.GC()
		runtime.Gosched()
		if cond() {
			return true
		}
		select {
		case <-drained:
			if cond() {
				return true
			}
			runtime.Gosched()
		case <-tick.C:
			if cond() {
				return true
			}
		case <-deadline.C:
			return cond()
		}
	}
}

func newTester(t *testing.T, view func()) *ui.Tester {
	t.Helper()
	ui.TakeTurn(t)
	tt := ui.NewTester(view, 80, 80)
	t.Cleanup(func() {
		if got := tt.Untracked(); len(got) > 0 {
			t.Errorf("untracked signal reads: %v", got)
		}
		if got := tt.OwnedWrites(); len(got) > 0 {
			t.Errorf("owned signal writes: %v", got)
		}
		if got := tt.StaticEffects(); len(got) > 0 {
			t.Errorf("static effects: %v", got)
		}
		if got := tt.StoreWrites(); len(got) > 0 {
			t.Errorf("store writes: %v", got)
		}
		tt.Close()
	})
	return tt
}

func TestBindWithoutRetire(t *testing.T) {
	for _, owner := range []int{0, 2} {
		name := "detach"
		if owner != 0 {
			name = "replace"
		}
		t.Run(name, func(t *testing.T) {
			mounted := ui.NewSignal(true)
			current := ui.NewSignal(1)
			var winCtx *ui.Context
			tt := newTester(t, func() {
				winCtx = ui.Current()
				ui.Show(mounted, func() {
					b := Bind(current.Peek(), nil)
					ui.Watch(current.Get, func(next, _ int) { b.Set(next, nil) })
				})
			})
			_, active := activeOwnersRaw(winCtx, reflect.TypeFor[int](), false)
			if active == nil || active[1] == nil {
				t.Fatal("initial owner was not attached")
			}
			current.Set(owner)
			tt.Frame()
			_, active = activeOwnersRaw(winCtx, reflect.TypeFor[int](), false)
			if owner == 0 {
				if len(active) != 0 || windowRegistryCount() != 0 {
					t.Fatalf("owner map after detaching = %v (windows=%d)", active, windowRegistryCount())
				}
			} else {
				if active[1] != nil || active[owner] == nil {
					t.Fatalf("owner map after switching to %d = %v", owner, active)
				}
			}
			mounted.Set(false)
			tt.Frame()
			if _, got := activeOwnersRaw(winCtx, reflect.TypeFor[int](), false); len(got) != 0 || windowRegistryCount() != 0 {
				t.Fatalf("owner map after unmount = %v (windows=%d)", got, windowRegistryCount())
			}
		})
	}
}

func TestBindRetirementCanRebind(t *testing.T) {
	mounted := ui.NewSignal(true)
	var retired []int
	record := func(owner int) { retired = append(retired, owner) }
	var binding *Binding[int]

	tt := newTester(t, func() {
		ui.Show(mounted, func() {
			binding = Bind(1, func(owner int) {
				record(owner)
				binding.Set(3, record)
			})
		})
	})

	binding.Set(2, record)
	if !slices.Equal(retired, []int{1}) {
		t.Fatalf("retired during replacement = %v, want [1]", retired)
	}
	if got := binding.Owner(); got != 3 {
		t.Fatalf("active owner after re-entrant rebind = %d, want 3", got)
	}
	mounted.Set(false)
	tt.Frame()
	if !slices.Equal(retired, []int{1, 3}) {
		t.Fatalf("retired after unmount = %v, want [1 3]", retired)
	}
	if windowRegistryCount() != 0 {
		t.Fatalf("window registry leaked %d entries", windowRegistryCount())
	}
}

func TestBindSupersededMountRetiresOnlyActiveOwner(t *testing.T) {
	showA := ui.NewSignal(true)
	showB := ui.NewSignal(false)
	retiredSig := ui.NewSignal(0)
	calls := 0
	retire := func(owner int) {
		calls++
		retiredSig.Set(owner)
	}

	tt := newTester(t, func() {
		ui.Show(showA, func() {
			Bind(7, retire)
		})
		ui.Show(showB, func() {
			Bind(7, retire)
		})
	})

	// Remount owner 7 in branch B before branch A unmounts.
	showB.Set(true)
	tt.Frame()
	showA.Set(false)
	tt.Frame()
	if calls != 0 || retiredSig.Peek() != 0 {
		t.Fatalf("closing superseded binding retired remounted owner: calls=%d retired=%d", calls, retiredSig.Peek())
	}

	// Unmounting the active branch retires owner 7 once and cleans up maps.
	showB.Set(false)
	tt.Frame()
	if calls != 1 || retiredSig.Peek() != 7 {
		t.Fatalf("closing active binding = (calls=%d, retired=%d), want (1, 7)", calls, retiredSig.Peek())
	}
	if windowRegistryCount() != 0 {
		t.Fatalf("window registry leaked %d entries", windowRegistryCount())
	}
}

func TestBindCloseIdempotent(t *testing.T) {
	var b1 *Binding[int]
	newTester(t, func() { b1 = Bind(0, nil) })
	b1.Close()
	b1.Close()
	var nilBinding *Binding[int]
	nilBinding.Set(1, nil)
	nilBinding.Close()
	if nilBinding.Owner() != 0 {
		t.Fatal("nil binding returned non-zero owner")
	}
}

func TestBindIdempotentSetOnSupersededBindingDoesNotReclaimOwnership(t *testing.T) {
	showA := ui.NewSignal(true)
	showB := ui.NewSignal(false)
	var bindA, bindB *Binding[int]
	var retiredFrom []string

	tt := newTester(t, func() {
		ui.Show(showA, func() {
			bindA = Bind(42, func(owner int) {
				retiredFrom = append(retiredFrom, "A-initial")
			})
		})
		ui.Show(showB, func() {
			bindB = Bind(42, func(owner int) {
				retiredFrom = append(retiredFrom, "B")
			})
		})
	})

	// B takes over owner 42.
	showB.Set(true)
	tt.Frame()

	// Superseded A performs an idempotent Set(42, ...); must NOT reclaim active ownership.
	bindA.Set(42, func(owner int) {
		retiredFrom = append(retiredFrom, "A-updated")
	})

	// Closing A must NOT retire owner 42.
	bindA.Close()
	if len(retiredFrom) != 0 {
		t.Fatalf("Close(A) retired superseded owner: %v", retiredFrom)
	}

	// Closing B retires owner 42 exactly once.
	bindB.Close()
	if !slices.Equal(retiredFrom, []string{"B"}) {
		t.Fatalf("Close(B) retirements = %v, want [B]", retiredFrom)
	}
	if windowRegistryCount() != 0 {
		t.Fatalf("window registry leaked %d entries", windowRegistryCount())
	}
}

func TestBindIdempotentSetUpdatesActiveRetireCallback(t *testing.T) {
	mounted := ui.NewSignal(true)
	var b *Binding[int]
	called := ""
	tt := newTester(t, func() {
		ui.Show(mounted, func() {
			b = Bind(9, func(int) { called = "old" })
		})
	})
	b.Set(9, func(int) { called = "new" })
	mounted.Set(false)
	tt.Frame()
	if called != "new" {
		t.Fatalf("retire callback = %q, want %q", called, "new")
	}
}

func TestBindLongLivedWindowCyclesAndCloseWithActiveBindings(t *testing.T) {
	t.Run("repeated mount unmount cycles leave clean registry", func(t *testing.T) {
		mounted := ui.NewSignal(false)
		retireCount := 0
		tt := newTester(t, func() {
			ui.Show(mounted, func() {
				Bind(1, func(int) { retireCount++ })
			})
		})
		for i := range 64 {
			mounted.Set(true)
			tt.Frame()
			if got := windowRegistryCount(); got != 1 {
				t.Fatalf("cycle %d mounted: windowRegistryCount = %d, want 1", i, got)
			}
			mounted.Set(false)
			tt.Frame()
			if got := windowRegistryCount(); got != 0 {
				t.Fatalf("cycle %d unmounted: windowRegistryCount = %d, want 0", i, got)
			}
		}
		if retireCount != 64 {
			t.Fatalf("retireCount = %d, want 64", retireCount)
		}
	})

	t.Run("closing window with active bindings retires and clears registry", func(t *testing.T) {
		ui.TakeTurn(t)
		var retired []string
		tt := ui.NewTester(func() {
			Bind("alpha", func(s string) { retired = append(retired, s) })
			Bind("beta", func(s string) { retired = append(retired, s) })
		}, 80, 80)
		if got := windowRegistryCount(); got != 1 {
			tt.Close()
			t.Fatalf("active windowRegistryCount = %d, want 1", got)
		}
		tt.Close()
		if len(retired) != 2 {
			t.Fatalf("retired on window close = %v, want 2 items", retired)
		}
		if got := windowRegistryCount(); got != 0 {
			t.Fatalf("after window close: windowRegistryCount = %d, want 0", got)
		}
	})
}

func TestObserveInputUnclosedWindowReleasedOnGC(t *testing.T) {
	ui.TakeTurn(t)
	if got := windowRegistryCount(); got != 0 {
		t.Fatalf("initial windowRegistryCount = %d, want 0", got)
	}
	func() {
		tt := ui.NewTester(func() {
			box := ui.Box().Style(s.Size(80, 40))
			ObserveInput(box, func(ui.InputEvent) {})
		}, 120, 60)
		tt.Frame()
		if got := windowRegistryCount(); got != 1 {
			tt.Close()
			t.Fatalf("active windowRegistryCount = %d, want 1", got)
		}
		// Intentionally drop tt without Close() to verify GC release.
		_ = tt
	}()

	if !waitForGC(func() bool { return windowRegistryCount() == 0 }) {
		t.Fatalf("windowRegistryCount after dropping unclosed window and GC = %d, want 0 (strong reference cycle)", windowRegistryCount())
	}
}

func TestObserveInputMultiHostOrderCleanupAndReregister(t *testing.T) {
	ui.TakeTurn(t)
	showA1 := ui.NewSignal(true)
	showB := ui.NewSignal(true)
	var hostA, hostB ui.Element
	var logA, logB string

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			hostA = ui.ButtonBase().Style(s.Size(60, 24))
			ui.Show(showA1, func() {
				ObserveInput(hostA, func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerDown {
						logA += "a1"
					}
				})
			})
			ObserveInput(hostA, func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown {
					logA += "a2"
				}
			})

			hostB = ui.ButtonBase().Style(s.Size(60, 24))
			ui.Show(showB, func() {
				ObserveInput(hostB, func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerDown {
						logB += "b1"
					}
				})
				ObserveInput(hostB, func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerDown {
						logB += "b2"
					}
				})
			})
		})
	}, 120, 80)

	clickAndCheck := func(step, wantA, wantB string) {
		t.Helper()
		logA, logB = "", ""
		tt.ClickAt(hostA.Bounds().Center())
		tt.ClickAt(hostB.Bounds().Center())
		if logA != wantA || logB != wantB {
			t.Fatalf("%s: got (A=%q, B=%q), want (%q, %q)", step, logA, logB, wantA, wantB)
		}
		if got := windowRegistryCount(); got != 1 {
			t.Fatalf("%s: windowRegistryCount = %d, want 1", step, got)
		}
	}

	clickAndCheck("initial", "a1a2", "b1b2")

	// Live window owners must survive GC cycles while observers remain mounted.
	runtime.GC()
	runtime.Gosched()
	clickAndCheck("after-gc", "a1a2", "b1b2")

	// Unmounting one observer on hostA preserves the sibling observer and hostB.
	showA1.Set(false)
	tt.Frame()
	clickAndCheck("unmount-a1", "a2", "b1b2")

	// Re-registering on hostA appends after existing listeners in registration order.
	showA1.Set(true)
	tt.Frame()
	clickAndCheck("reregister-a1", "a2a1", "b1b2")

	// Unmounting all observers on hostB retires only hostB without affecting hostA.
	showB.Set(false)
	tt.Frame()
	clickAndCheck("unmount-b", "a2a1", "")

	// Normal Close() path cleans up all remaining registrations immediately.
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("untracked signal reads: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) > 0 {
		t.Errorf("owned signal writes: %v", got)
	}
	if got := tt.StaticEffects(); len(got) > 0 {
		t.Errorf("static effects: %v", got)
	}
	if got := tt.StoreWrites(); len(got) > 0 {
		t.Errorf("store writes: %v", got)
	}
	tt.Close()
	if got := windowRegistryCount(); got != 0 {
		t.Fatalf("after Close(): windowRegistryCount = %d, want 0", got)
	}
}

func windowRegistryCount() int {
	windowsMu.Lock()
	n := len(windows)
	windowsMu.Unlock()
	return n
}
