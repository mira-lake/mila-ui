package mount

import (
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestKeyedBuildsOncePerChange(t *testing.T) {
	type key struct {
		ID  int
		Tag string
	}
	source := ui.NewSignal(0)
	unrelated := ui.NewSignal("a")
	var builds []key
	tt := newTester(t, func() {
		Keyed(func() key {
			if source.Get()/2 == 1 {
				return key{1, "next"}
			}
			return key{}
		}, func(k key) {
			builds = append(builds, k)
			ui.Text(unrelated)
		})
	})
	tt.Frame()
	unrelated.Set("b")
	tt.Frame()
	for i := 1; i <= 5; i++ {
		source.Set(i)
		tt.Frame()
	}
	if !slices.Equal(builds, []key{{}, {1, "next"}, {}}) {
		t.Fatalf("built branches %v", builds)
	}
}

func TestKeyedRetainsEqualBranchUntilReplacementIsBuilt(t *testing.T) {
	type key struct {
		ID   int
		Size float64
	}
	source := ui.NewSignal(2)
	child := ui.NewSignal(0)
	var steps []int
	tt := newTester(t, func() {
		Keyed(func() key { return key{source.Get() / 2, math.NaN()} }, func(k key) {
			steps = append(steps, k.ID)
			ui.OnCleanup(func() { steps = append(steps, -k.ID) })
			ui.Text(func() string {
				if child.Get() == 0 {
					return "old"
				}
				return "new"
			})
		})
	})
	tt.Frame()
	child.Set(1)
	source.Set(3)
	tt.Frame()
	source.Set(4)
	tt.Frame()
	if !slices.Equal(steps, []int{1, 2, -1}) {
		t.Fatalf("branch lifetimes %v", steps)
	}
}
