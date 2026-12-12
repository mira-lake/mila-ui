package menu

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func TestHostProbeCoalescesSeparatedSamplesAndCancelsOnUnmount(t *testing.T) {
	themeA := ui.Theme{AccentText: s.RGB(10, 20, 30)}
	themeB := ui.Theme{AccentText: s.RGB(220, 40, 60)}
	themeC := ui.Theme{AccentText: s.RGB(20, 180, 90)}

	ovSig := ui.NewSignal[*ui.Theme](&themeA)
	disSig := ui.NewSignal(false)
	var disNotifies []bool
	p := &hostProbe{
		disSig:     disSig,
		palette:    paintutil.ScopedTokens{Override: ovSig},
		alive:      true,
		onDisabled: func(d bool) { disNotifies = append(disNotifies, d) },
	}

	var queue []func()
	enqueue := func(fn func()) { queue = append(queue, fn) }

	// Separate sampling from queued execution across A -> B -> B -> A:
	// only ONE post must be queued, and draining it must commit zero stale B values.
	p.recordSample(true, true, themeB, enqueue)
	p.recordSample(true, true, themeB, enqueue)
	p.recordSample(false, true, themeA, enqueue)

	if len(queue) != 1 {
		t.Fatalf("queued posts across A->B->B->A = %d, want 1", len(queue))
	}
	queue[0]()
	queue = nil

	if got := ovSig.Peek(); got == nil || *got != themeA {
		t.Fatalf("override theme after A->B->B->A drain = %+v, want themeA", got)
	}
	if disSig.Peek() {
		t.Fatal("disabled signal committed stale true after A->B->B->A")
	}
	if len(disNotifies) != 0 {
		t.Fatalf("disabled callback fired for canceled A->B->B->A transition: %v", disNotifies)
	}

	// Next sequence A -> B -> C must queue once and commit only final C + disabled=true.
	p.recordSample(true, true, themeB, enqueue)
	p.recordSample(true, true, themeC, enqueue)
	if len(queue) != 1 {
		t.Fatalf("queued posts across A->B->C = %d, want 1", len(queue))
	}
	queue[0]()
	queue = nil

	if got := ovSig.Peek(); got == nil || *got != themeC {
		t.Fatalf("override theme after A->B->C drain = %+v, want themeC", got)
	}
	if !disSig.Peek() || len(disNotifies) != 1 || !disNotifies[0] {
		t.Fatalf("disabled state after A->B->C = sig:%v notifies:%v, want true/[true]", disSig.Peek(), disNotifies)
	}

	// Unmounting while a post is queued must cancel the pending commit cleanly.
	p.recordSample(false, false, ui.Theme{}, enqueue)
	if len(queue) != 1 {
		t.Fatalf("expected 1 queued post before unmount, got %d", len(queue))
	}
	p.alive = false
	p.postGen++
	queue[0]()
	queue = nil

	if got := ovSig.Peek(); got == nil || *got != themeC {
		t.Fatalf("unmounted post mutated override theme: %+v", got)
	}
	if !disSig.Peek() || len(disNotifies) != 1 {
		t.Fatalf("unmounted post mutated disabled state: sig=%v notifies=%v", disSig.Peek(), disNotifies)
	}
}
