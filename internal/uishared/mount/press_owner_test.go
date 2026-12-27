package mount

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// An owner change written by an earlier release listener must reject the old
// press before OnClick runs.
func TestReleaseRespectsPendingOwnerChange(t *testing.T) {
	ui.TakeTurn(t)
	id := ui.NewSignal(1)
	var button ui.Element
	var owner, hits int
	tt := ui.NewTester(func() {
		ui.Watch(id.Get, func(v, _ int) { owner = v })
		button = ui.Button("Act")
		blocked := GuardTargetRelease(button, func() func() bool {
			pressed := owner
			return func() bool { return owner == pressed }
		})
		button.OnClick(func() {
			if !blocked() {
				hits++
			}
		})
		button.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerRelease {
				id.Set(2)
			}
		})
	}, 240, 120)
	defer tt.Close()
	at := button.Bounds().Center()
	tt.Press(at, 0)
	tt.Release(at)
	if hits != 0 || owner != 2 {
		t.Fatalf("after owner swap hits=%d owner=%d", hits, owner)
	}
	tt.Press(at, 0)
	tt.Release(at)
	if hits != 1 {
		t.Fatalf("same owner hits=%d", hits)
	}
}
