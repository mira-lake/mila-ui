package mount

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBindWithoutRetire(t *testing.T) {
	for _, owner := range []int{0, 2} {
		name := "detach"
		if owner != 0 {
			name = "replace"
		}
		t.Run(name, func(t *testing.T) {
			mounted, current := true, 1
			var active map[int]*binding[int]
			tt := ui.NewTester(func(c *ui.Context) {
				if mounted {
					Bind(c, ui.Box(c), "owner", current, nil)
				}
				active = *ui.Local(c.Root(), ownersKey[int]{}, func() map[int]*binding[int] {
					return make(map[int]*binding[int])
				})
			}, 80, 80)
			if active[1] == nil {
				t.Fatal("initial owner was not attached")
			}
			current = owner
			tt.Frame()
			if active[1] != nil || (owner != 0 && active[owner] == nil) || (owner == 0 && len(active) != 0) {
				t.Fatalf("owner map after switching to %d = %v", owner, active)
			}
			mounted = false
			tt.Frame()
			if len(active) != 0 {
				t.Fatalf("owner map after unmount = %v", active)
			}
		})
	}
}

func TestBindRetirementCanRebind(t *testing.T) {
	mounted, replace := true, true
	var retired []int
	record := func(owner int) { retired = append(retired, owner) }
	tt := ui.NewTester(func(c *ui.Context) {
		if !mounted {
			return
		}
		element := ui.Box(c)
		if replace {
			replace = false
			Bind(c, element, "owner", 1, func(owner int) {
				record(owner)
				Bind(c, element, "owner", 3, record)
			})
			Bind(c, element, "owner", 2, record)
		}
	}, 80, 80)
	if !slices.Equal(retired, []int{1}) {
		t.Fatalf("retired during replacement = %v, want [1]", retired)
	}
	mounted = false
	tt.Frame()
	if !slices.Equal(retired, []int{1, 3}) {
		t.Fatalf("retired after unmount = %v, want [1 3]", retired)
	}
}

func TestCloseSupersededBinding(t *testing.T) {
	active := make(map[int]*binding[int])
	calls := 0
	retire := func(int) { calls++ }
	old := &binding[int]{owner: 1, retire: retire, active: active}
	current := &binding[int]{owner: 1, retire: retire, active: active}
	active[1] = current
	old.Close()
	if active[1] != current || calls != 0 {
		t.Fatalf("closing the superseded binding changed the current owner: active=%v, calls=%d", active, calls)
	}
	current.Close()
	current.Close()
	if len(active) != 0 || calls != 1 {
		t.Fatalf("closing the current binding left active=%v, calls=%d", active, calls)
	}
}
