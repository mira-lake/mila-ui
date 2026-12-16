package mount

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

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
					bindReader(current, nil)
				})
			})
			active := activeOwners[int](winCtx, false)
			if active == nil || active[1] == nil {
				t.Fatal("initial owner was not attached")
			}
			current.Set(owner)
			tt.Frame()
			active = activeOwners[int](winCtx, false)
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
			if got := activeOwners[int](winCtx, false); len(got) != 0 || windowRegistryCount() != 0 {
				t.Fatalf("owner map after unmount = %v (windows=%d)", got, windowRegistryCount())
			}
		})
	}
}

func TestBindReaderRetiresReplacedOwner(t *testing.T) {
	mounted := ui.NewSignal(true)
	current := ui.NewSignal(1)
	var retired []int
	var winCtx *ui.Context

	tt := newTester(t, func() {
		winCtx = ui.Current()
		ui.Show(mounted, func() {
			bindReader(current, func(owner int) {
				retired = append(retired, owner)
			})
		})
	})

	current.Set(2)
	tt.Frame()
	if !slices.Equal(retired, []int{1}) {
		t.Fatalf("retired after replacement = %v, want [1]", retired)
	}
	active := activeOwners[int](winCtx, false)
	if active[1] != nil || active[2] == nil {
		t.Fatalf("active owners after replacement = %v, want only 2", active)
	}

	current.Set(0)
	tt.Frame()
	if !slices.Equal(retired, []int{1, 2}) {
		t.Fatalf("retired after detach = %v, want [1 2]", retired)
	}
	if got := activeOwners[int](winCtx, false); len(got) != 0 || windowRegistryCount() != 0 {
		t.Fatalf("owner map after detach = %v (windows=%d)", got, windowRegistryCount())
	}

	current.Set(3)
	tt.Frame()
	mounted.Set(false)
	tt.Frame()
	if !slices.Equal(retired, []int{1, 2, 3}) {
		t.Fatalf("retired after unmount = %v, want [1 2 3]", retired)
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

func TestBindFuncSwitchesOwnersAndAllowsSignalWritesInRetire(t *testing.T) {
	mounted := ui.NewSignal(true)
	ownerSig := ui.NewSignal("first")
	lastRetired := ui.NewSignal("")
	var log []string

	tt := newTester(t, func() {
		ui.Show(mounted, func() {
			bindFunc(ownerSig.Get, func(owner string) {
				log = append(log, owner)
				lastRetired.Set(owner)
			})
		})
	})

	ownerSig.Set("second")
	tt.Frame()
	if !slices.Equal(log, []string{"first"}) || lastRetired.Peek() != "first" {
		t.Fatalf("after switch: log=%v lastRetired=%q", log, lastRetired.Peek())
	}
	ownerSig.Set("")
	tt.Frame()
	if !slices.Equal(log, []string{"first", "second"}) || lastRetired.Peek() != "second" {
		t.Fatalf("after detach: log=%v lastRetired=%q", log, lastRetired.Peek())
	}
	mounted.Set(false)
	tt.Frame()
	if len(log) != 2 {
		t.Fatalf("unmounting detached binding retired again: %v", log)
	}
}

func TestBindNilReaderAndCloseIdempotent(t *testing.T) {
	var nilSig *ui.Signal[int]
	var b1, b2 *Binding[int]
	_ = newTester(t, func() {
		b1 = bindReader[int](nil, nil)
		b2 = bindReader[int](nilSig, nil)
		_ = bindFunc[int](nil, nil)
	})
	b1.Close()
	b1.Close()
	b2.Close()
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
