package testkit

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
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

// UnmountFocusedInput removes a focused text field and checks its last caret
// tick before AssertCleanUnmount checks the rest of the idle frames. Show
// retires the input before cleanup, so a queued blink can outlive focus.
func (h *Harness) UnmountFocusedInput(mounted *ui.Signal[bool]) {
	h.t.Helper()
	const blinkInterval = 530 * time.Millisecond
	next, ok := h.NextTimer()
	if !h.ctx.FocusTakesText() || !ok || next > blinkInterval {
		h.t.Fatalf("expected a focused input with a pending blink, next timer=(%v,%t)", next, ok)
	}
	mounted.Set(false)
	if h.ctx.FocusTakesText() {
		h.t.Fatal("removed input still takes text")
	}
	if after, pending := h.NextTimer(); pending && (h.Timers() != 1 || after != next) {
		h.t.Fatalf("expected only the original blink due in %v, got %d timers, next in %v", next, h.Timers(), after)
	}
	h.SettleFrames(4)
	h.AssertZeroIdleRepaints(int(blinkInterval/frameStep) + 1)
	h.AssertIdle()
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

const (
	defaultIdleViewportW float32 = 520
	defaultIdleViewportH float32 = 360
)

// IdleUnmountConfig configures AssertStandardIdleAndUnmount.
type IdleUnmountConfig struct {
	// Build mounts the component subtree inside a ui.Show-controlled container.
	Build func()
	// Outside optionally mounts persistent sibling elements outside ui.Show
	// (such as an external focus target button).
	Outside func()
	// Width and Height configure the harness viewport in DIPs (default 520x360).
	Width  float32
	Height float32
	// Options appends extra Harness options to New (applied after Width/Height).
	Options []Option
	// Locale optionally calls h.SetLocale(Locale) immediately after New.
	Locale string
	// SettleFrames caps frames waited during Settle (default 120).
	SettleFrames int
	// IdleFrames sets the idle-tick count passed to AssertZeroIdleRepaints (default 100).
	IdleFrames int
	// Interact optionally exercises the mounted widget; AssertStandardIdleAndUnmount
	// settles and re-verifies zero idle repaints after Interact returns.
	Interact func(h *Harness)
	// BeforeUnmount optionally prepares an active state (such as an open popup
	// or focused input) immediately before AssertCleanUnmount tears down Build.
	BeforeUnmount func(h *Harness)
}

// AssertStandardIdleAndUnmount runs the standard idle-stability and clean-unmount
// lifecycle contract:
//  1. Mounts cfg.Build inside a ui.Show-gated container, settles, and asserts
//     zero idle repaints.
//  2. If cfg.Interact is non-nil, runs it, settles, and re-asserts zero idle repaints.
//  3. If cfg.BeforeUnmount is non-nil, runs it immediately before teardown.
//  4. Unmounts cfg.Build and asserts clean teardown via AssertCleanUnmount.
func AssertStandardIdleAndUnmount(t testing.TB, cfg IdleUnmountConfig) {
	t.Helper()
	if cfg.Build == nil {
		t.Fatal("testkit: AssertStandardIdleAndUnmount requires a non-nil Build function")
	}
	w, height := cfg.Width, cfg.Height
	if w <= 0 {
		w = defaultIdleViewportW
	}
	if height <= 0 {
		height = defaultIdleViewportH
	}
	settleFrames := cfg.SettleFrames
	if settleFrames <= 0 {
		settleFrames = defaultSettleMaxFrames
	}
	idleFrames := cfg.IdleFrames
	if idleFrames <= 0 {
		idleFrames = defaultIdleCheckFrames
	}

	mounted := ui.NewSignal(true)
	opts := make([]Option, 0, len(cfg.Options)+1)
	opts = append(opts, WithSize(w, height))
	opts = append(opts, cfg.Options...)

	h := New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, cfg.Build)
			if cfg.Outside != nil {
				cfg.Outside()
			}
		})
	}, opts...)
	if cfg.Locale != "" {
		h.SetLocale(cfg.Locale)
	}

	Settle(t, h, settleFrames)
	AssertZeroIdleRepaints(t, h, idleFrames)

	if cfg.Interact != nil {
		cfg.Interact(h)
		Settle(t, h, settleFrames)
		AssertZeroIdleRepaints(t, h, idleFrames)
	}
	if cfg.BeforeUnmount != nil {
		cfg.BeforeUnmount(h)
	}
	AssertCleanUnmount(t, h, mounted)
}
