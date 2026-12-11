package toolbar

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSideClampCoalescesReverseSampleAndCancelsOnUnmount(t *testing.T) {
	st := &sideClampState{
		dxSig: ui.NewSignal[float32](0),
		alive: true,
	}
	var queue []func()
	enqueue := func(fn func()) { queue = append(queue, fn) }

	// Reverse transition 0 -> -40 -> 0 within the same in-flight Post must queue
	// once and commit zero stale offset when drained.
	st.record(-40, enqueue)
	st.record(0, enqueue)
	if len(queue) != 1 {
		t.Fatalf("queued posts across 0 -> -40 -> 0 = %d, want 1", len(queue))
	}
	queue[0]()
	queue = nil
	if got := st.dxSig.Peek(); got != 0 {
		t.Fatalf("side clamp committed stale offset after 0 -> -40 -> 0: %g", got)
	}

	// Sequential 0 -> -40 -> -24 commits only final -24.
	st.record(-40, enqueue)
	st.record(-24, enqueue)
	if len(queue) != 1 {
		t.Fatalf("queued posts across 0 -> -40 -> -24 = %d, want 1", len(queue))
	}
	queue[0]()
	queue = nil
	if got := st.dxSig.Peek(); got != -24 {
		t.Fatalf("side clamp committed %g after 0 -> -40 -> -24, want -24", got)
	}

	// Unmounting cancels pending Post cleanly.
	st.record(0, enqueue)
	if len(queue) != 1 {
		t.Fatalf("expected 1 queued post before unmount, got %d", len(queue))
	}
	st.alive = false
	queue[0]()
	if got := st.dxSig.Peek(); got != -24 {
		t.Fatalf("unmounted side clamp mutated dxSig to %g", got)
	}
}
