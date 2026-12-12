package machineview

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestHostProbeCoalescesReversalsAndCancelsOnUnmount(t *testing.T) {
	p := &hostProbe{
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		disSig:        ui.NewSignal(false).OwnedWrite(),
		alive:         true,
	}

	var queue []func()
	enqueue := func(fn func()) {
		queue = append(queue, fn)
	}

	themeB := *ui.DarkTheme()
	themeB.Accent = s.RGB(20, 120, 220)

	// A -> B -> A while single post is in flight must commit zero stale B state.
	p.recordSample(true, true, themeB, enqueue)
	p.recordSample(false, false, ui.Theme{}, enqueue)
	if len(queue) != 1 {
		t.Fatalf("queued posts = %d, want 1", len(queue))
	}
	queue[0]()
	if p.disSig.Peek() {
		t.Fatal("stale disabled=true committed after A->B->A reversal")
	}
	if p.overrideTheme.Peek() != nil {
		t.Fatal("stale theme override committed after A->B->A reversal")
	}

	// Unmount before queued post runs must cancel cleanly.
	queue = nil
	p.recordSample(true, true, themeB, enqueue)
	if len(queue) != 1 {
		t.Fatalf("queued posts = %d, want 1", len(queue))
	}
	p.alive = false
	queue[0]()
	if p.disSig.Peek() || p.overrideTheme.Peek() != nil {
		t.Fatal("post committed state after unmount")
	}
}
