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

	// 6. Optional capture validates entry kind on release with a single posted cleanup,
	//    and clears cleanly on cancel, unclicked release, or key activation.
	isDir := true
	posts := 0
	g2 := activationGuard{
		alive:   true,
		pressed: pressed,
		post: func(fn func()) {
			posts++
			queued = append(queued, fn)
		},
		capture: func() func() bool {
			want := isDir
			return func() bool { return isDir == want }
		},
	}

	// Same kind (e.g. metadata-only update): release click succeeds.
	g2.onPointer(h, ui.PointerEvent{Kind: ui.PointerPress, Button: 0, Clicks: 1}, false)
	g2.onPointer(h, ui.PointerEvent{Kind: ui.PointerRelease, Button: 0}, false)
	if posts != 1 {
		t.Fatalf("expected single post per primary release, got %d", posts)
	}
	if clicks, ok := g2.takeClick(); !ok || clicks != 1 {
		t.Fatalf("unchanged kind release: clicks=%d ok=%v, want 1, true", clicks, ok)
	}
	flushPost()

	// Directory mutated to file while held: release click rejected.
	isDir = true
	g2.onPointer(h, ui.PointerEvent{Kind: ui.PointerPress, Button: 0, Clicks: 1}, false)
	isDir = false
	g2.onPointer(h, ui.PointerEvent{Kind: ui.PointerRelease, Button: 0}, false)
	if _, ok := g2.takeClick(); ok {
		t.Fatal("capture failed to reject kind change during press")
	}
	flushPost()

	// Unclicked release outside button clears captured validator so AccessPress still activates.
	isDir = true
	g2.onPointer(h, ui.PointerEvent{Kind: ui.PointerPress, Button: 0, Clicks: 1}, false)
	isDir = false
	g2.onPointer(h, ui.PointerEvent{Kind: ui.PointerRelease, Button: 0}, false)
	flushPost()
	if clicks, ok := g2.takeClick(); !ok || clicks != 0 {
		t.Fatalf("AccessPress after unclicked mutated release: clicks=%d ok=%v, want 0, true", clicks, ok)
	}

	// 7a. Interleaved AccessPress while primary press is held must be rejected without
	//     consuming the captured validator needed on release.
	isDir = true
	g2.onPointer(h, ui.PointerEvent{Kind: ui.PointerPress, Button: 0, Clicks: 1}, false)
	if _, ok := g2.takeClick(); ok {
		t.Fatal("interleaved AccessPress during held press unexpectedly succeeded")
	}
	isDir = false
	g2.onPointer(h, ui.PointerEvent{Kind: ui.PointerRelease, Button: 0}, false)
	if _, ok := g2.takeClick(); ok {
		t.Fatal("interleaved AccessPress consumed capture validator and let mutated release succeed")
	}
	flushPost()

	// 7b. Interleaved AccessPress while held must not discard valid capture or click count
	//     for a normal same-kind release.
	isDir = true
	g2.onPointer(h, ui.PointerEvent{Kind: ui.PointerPress, Button: 0, Clicks: 2}, false)
	if _, ok := g2.takeClick(); ok {
		t.Fatal("interleaved AccessPress during held double press unexpectedly succeeded")
	}
	g2.onPointer(h, ui.PointerEvent{Kind: ui.PointerRelease, Button: 0}, false)
	if clicks, ok := g2.takeClick(); !ok || clicks != 2 {
		t.Fatalf("same-kind release after interleaved AccessPress: clicks=%d ok=%v, want 2, true", clicks, ok)
	}
	flushPost()

	// 7c. Interleaved AccessPress followed by PointerCancel still allows subsequent AccessPress.
	isDir = true
	g2.onPointer(h, ui.PointerEvent{Kind: ui.PointerPress, Button: 0, Clicks: 1}, false)
	if _, ok := g2.takeClick(); ok {
		t.Fatal("interleaved AccessPress during held press unexpectedly succeeded")
	}
	g2.onPointer(h, ui.PointerEvent{Kind: ui.PointerCancel}, false)
	if clicks, ok := g2.takeClick(); !ok || clicks != 0 {
		t.Fatalf("AccessPress after interleaved click and cancel: clicks=%d ok=%v, want 0, true", clicks, ok)
	}

	// 7d. Keyboard activation while a physical press is held invalidates the unfinished
	//     physical press so a later mutated release cannot slip through unchecked.
	isDir = true
	g2.onPointer(h, ui.PointerEvent{Kind: ui.PointerPress, Button: 0, Clicks: 1}, false)
	g2.onKey(h)
	if clicks, ok := g2.takeClick(); !ok || clicks != 0 {
		t.Fatalf("keyboard click during held press: clicks=%d ok=%v, want 0, true", clicks, ok)
	}
	isDir = false
	g2.onPointer(h, ui.PointerEvent{Kind: ui.PointerRelease, Button: 0}, false)
	if _, ok := g2.takeClick(); ok {
		t.Fatal("leftover physical release succeeded unchecked after keyboard activation")
	}
	flushPost()
}

func TestNewFolderRequiresCurrentListing(t *testing.T) {
	ui.TakeTurn(t)
	st := NewState("/work")
	defer st.Close()
	st.ApplyDirectoryResult(DirectoryResult{Path: "/work", Status: LoadReady})
	tt := ui.NewTester(func() {
		Browser(st, Options{OnCreateDirectory: func(CreateRequest) { t.Fatal("unexpected creation") }})
	}, 840, 620)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	button, ok := tt.AccessByRole(ui.RoleButton, "New Folder")
	if !ok || button.Disabled {
		t.Fatal("missing New Folder")
	}
	p := button.Bounds.Center()
	tt.PressButton(p, 0, 1)
	// The listing can change before the view observes a host update.
	st.dir.LoadedDir = "/other"
	tt.ReleaseButton(p, 0)
	if _, ok := tt.AccessByRole(ui.RoleTextField, "New Folder"); ok {
		t.Fatal("opened a draft against a different listing")
	}
}
