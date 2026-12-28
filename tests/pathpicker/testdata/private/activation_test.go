package pathpicker

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestActivationGuardResetsRefuseAndClicksForAccessPress(t *testing.T) {
	ui.TakeTurn(t)
	st := NewState("/work")
	defer st.Close()
	var h *binding
	tt := ui.NewTester(func() {
		root := ui.Column()
		h = bind(mountGate(root), st, nil, nil, nil, InputOptions{})
	}, 400, 200)
	defer tt.Close()
	tt.Frame()

	var queued []func()
	flushPost := func() {
		for len(queued) > 0 {
			fn := queued[0]
			queued = queued[1:]
			fn()
		}
	}
	pressed := ui.NewSignal(false)
	g := activationGuard{
		alive:   true,
		pressed: pressed,
		post:    func(fn func()) { queued = append(queued, fn) },
	}

	// 1. Secondary (right) button click must not leave refuse set for a subsequent AccessPress.
	g.onPointer(h, ui.PointerEvent{Kind: ui.PointerPress, Button: 2, Clicks: 1}, false)
	g.onPointer(h, ui.PointerEvent{Kind: ui.PointerRelease, Button: 2}, false)
	if clicks, ok := g.takeClick(); !ok || clicks != 0 {
		t.Fatalf("AccessPress after right click: clicks=%d ok=%v, want 0, true", clicks, ok)
	}

	// 2. Canceled primary press must not block a subsequent AccessPress.
	g.onPointer(h, ui.PointerEvent{Kind: ui.PointerPress, Button: 0, Clicks: 1}, false)
	g.onPointer(h, ui.PointerEvent{Kind: ui.PointerCancel}, false)
	if clicks, ok := g.takeClick(); !ok || clicks != 0 {
		t.Fatalf("AccessPress after PointerCancel: clicks=%d ok=%v, want 0, true", clicks, ok)
	}

	// 3. Double click consumes clicks=2; subsequent AccessPress must observe clicks=0.
	g.onPointer(h, ui.PointerEvent{Kind: ui.PointerPress, Button: 0, Clicks: 2}, false)
	g.onPointer(h, ui.PointerEvent{Kind: ui.PointerRelease, Button: 0}, false)
	if clicks, ok := g.takeClick(); !ok || clicks != 2 {
		t.Fatalf("double click activation: clicks=%d ok=%v, want 2, true", clicks, ok)
	}
	flushPost()
	if clicks, ok := g.takeClick(); !ok || clicks != 0 {
		t.Fatalf("AccessPress after double click: clicks=%d ok=%v, want 0, true", clicks, ok)
	}

	// 4. Primary release outside button (no OnClick) resets stale clicks via posted cleanup.
	g.onPointer(h, ui.PointerEvent{Kind: ui.PointerPress, Button: 0, Clicks: 2}, false)
	g.onPointer(h, ui.PointerEvent{Kind: ui.PointerRelease, Button: 0}, false)
	flushPost()
	if clicks, ok := g.takeClick(); !ok || clicks != 0 {
		t.Fatalf("AccessPress after unclicked release: clicks=%d ok=%v, want 0, true", clicks, ok)
	}

	// 5. Press interrupted by endPress rejects its own release OnClick, then allows subsequent AccessPress.
	g.onPointer(h, ui.PointerEvent{Kind: ui.PointerPress, Button: 0, Clicks: 1}, false)
	h.endPress()
	g.onPointer(h, ui.PointerEvent{Kind: ui.PointerRelease, Button: 0}, false)
	if _, ok := g.takeClick(); ok {
		t.Fatal("interrupted press unexpectedly accepted its release click")
	}
	flushPost()
	if clicks, ok := g.takeClick(); !ok || clicks != 0 {
		t.Fatalf("AccessPress after rejected release: clicks=%d ok=%v, want 0, true", clicks, ok)
	}
}
