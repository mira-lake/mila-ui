package testkit

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

const defaultIdleCheckFrames = 100

// AssertZeroIdleRepaints advances frames idle ticks on an already-settled
// harness and asserts that zero repaints, reactive bindings, animations, or
// frame requests occur while idle. A non-positive frames defaults to 100.
func AssertZeroIdleRepaints(t testing.TB, h *Harness, frames int) {
	t.Helper()
	assertZeroIdleRepaints(t, h, frames)
}

// AssertZeroIdleRepaints advances frames idle ticks and asserts zero
// unexpected repaints, bindings, animations, or frame requests while idle.
func (h *Harness) AssertZeroIdleRepaints(frames int) {
	h.t.Helper()
	assertZeroIdleRepaints(h.t, h, frames)
}

func assertZeroIdleRepaints(t testing.TB, h *Harness, frames int) {
	t.Helper()
	if frames <= 0 {
		frames = defaultIdleCheckFrames
	}
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("testkit: AssertZeroIdleRepaints called while harness is not settled (animating=%t frameRequested=%t timers=%d)",
			h.Animating(), h.FrameRequested(), h.Timers())
	}
	before := h.Stats()
	for i := range frames {
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("testkit: unexpected idle animation/frame request on tick %d/%d (animating=%t frameRequested=%t timers=%d)",
				i+1, frames, h.Animating(), h.FrameRequested(), h.Timers())
		}
	}
	after := h.Stats()
	if painted := after.Painted - before.Painted; painted != 0 {
		t.Errorf("testkit: idle harness repainted %d node(s) across %d idle frame(s), want 0", painted, frames)
	}
	if bindings := after.Bindings - before.Bindings; bindings != 0 {
		t.Errorf("testkit: idle harness ran %d binding(s) across %d idle frame(s), want 0", bindings, frames)
	}
	if made := after.Made - before.Made; made != 0 {
		t.Errorf("testkit: idle harness created %d node(s) across %d idle frame(s), want 0", made, frames)
	}
	if layers := after.Layers - before.Layers; layers != 0 {
		t.Errorf("testkit: idle harness repainted %d layer(s) across %d idle frame(s), want 0", layers, frames)
	}
}

// AssertCleanUnmount sets mountSig to false to unmount the subtree, steps
// frames to drain teardown work, verifies h.AssertClean(), and asserts zero
// residual pending frames, animations, timers, or idle repaints.
func AssertCleanUnmount(t testing.TB, h *Harness, mountSig *ui.Signal[bool]) {
	t.Helper()
	assertCleanUnmount(t, h, mountSig)
}

// AssertCleanUnmount sets mountSig to false to unmount the subtree, drains
// teardown frames, verifies AssertClean(), and asserts zero residual pending
// frames, animations, timers, or idle repaints.
func (h *Harness) AssertCleanUnmount(mountSig *ui.Signal[bool]) {
	h.t.Helper()
	assertCleanUnmount(h.t, h, mountSig)
}

func assertCleanUnmount(t testing.TB, h *Harness, mountSig *ui.Signal[bool]) {
	t.Helper()
	if mountSig == nil {
		t.Fatal("testkit: AssertCleanUnmount requires a non-nil mount signal")
	}
	mountSig.Set(false)
	h.SettleFrames(4)
	h.AssertClean()
	AssertIdle(t, h)
	assertZeroIdleRepaints(t, h, 20)
}
