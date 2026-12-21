package mount

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestOwnerGenerationDistinguishesReturnToSameTarget(t *testing.T) {
	a, b := ui.NewSignal("same"), ui.NewSignal("same")
	active := ui.NewSignal(a)
	var generation func() uint64
	tt := newTester(t, func() {
		generation = OwnerGeneration(active.Get)
	})
	first := generation()
	a.Set("edited")
	active.Notify()
	tt.Frame()
	if generation() != first {
		t.Fatal("an unchanged target should keep its press")
	}
	active.Set(b)
	tt.Frame()
	active.Set(a)
	tt.Frame()
	if generation() != first+2 {
		t.Fatal("returning to a prior target should not restore a stale press")
	}
}
