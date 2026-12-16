package mount

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestOwnerClickRejectsAReplacedTarget(t *testing.T) {
	var btn ui.Element
	var source *ui.Signal[string]
	var activations []string
	alive, disabled, pressed := true, false, false
	stale := 0
	tt := newTester(t, func() {
		source = ui.NewSignal("first")
		btn = ui.ButtonBase().Label("Run").Style(s.Size(60, 32))
		bindOwnerClick(btn, &alive, trackOwner(source.Get),
			func(id string) bool { return id != "" },
			func(id string) { activations = append(activations, id) },
			clickOptions{
				Unavailable: func() bool { return disabled },
				Pressed:     func(on bool) { pressed = on },
				Stale:       func() { stale++ },
			})
	})
	b := btn.LayoutBounds()
	pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	tt.Press(pt, 0)
	if !pressed {
		t.Fatal("press did not reach the target")
	}
	source.Set("second")
	source.Set("first")
	tt.Release(pt)
	if pressed || stale != 1 || len(activations) != 0 {
		t.Fatalf("replaced owner: pressed %v, stale %d, actions %v", pressed, stale, activations)
	}
	tt.Press(pt, 0)
	disabled = true
	tt.Release(pt)
	if pressed || stale != 2 || len(activations) != 0 {
		t.Fatalf("disabled on release: pressed %v, stale %d, actions %v", pressed, stale, activations)
	}
	disabled = false
	tt.Press(pt, 0)
	tt.Release(pt)
	source.Set("second")
	btn.Focus()
	tt.Frame()
	tt.KeyPress(0, ui.KeyEnter)
	if stale != 2 || !slices.Equal(activations, []string{"first", "second"}) {
		t.Fatalf("stale %d, actions %v", stale, activations)
	}
}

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
