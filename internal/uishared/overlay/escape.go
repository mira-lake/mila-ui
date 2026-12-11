package overlay

import "github.com/egoist/mygo/ui"

// HoldEscapeUntilRelease reports whether the caller should consume Escape in
// its own shortcut scope. Set held to true when mounting a replacement or
// handling the press that closed an inner control. The first key-up sample
// clears held, as does a nil keyDown. An inactive or nil guard skips sampling.
func HoldEscapeUntilRelease(held *bool, keyDown func() bool) bool {
	if held == nil || !*held {
		return false
	}
	*held = keyDown != nil && keyDown()
	return *held
}

// EscapeGuard suppresses Escape shortcuts on a retained overlay until the
// Escape key that dismissed an inner control is released. Call Hold when
// arming suppression and Suppressed inside the Escape shortcut handler.
type EscapeGuard struct {
	c    *ui.Context
	held *ui.Signal[bool]
}

// NewEscapeGuard mounts a reactive Escape-release guard scoped to the active
// reactive owner. It tracks window key-up transitions automatically while armed
// so a subsequent fresh Escape press is never swallowed.
func NewEscapeGuard() *EscapeGuard {
	c := ui.Current()
	// Prime the window's held-key watcher so KeyDown already reflects an Escape
	// key held before Hold is first invoked.
	ui.Untrack(func() []ui.Key { return c.KeysDown() })
	held := ui.NewSignal(false)
	ui.Watch(func() bool {
		if !held.Get() {
			return false
		}
		return c.KeyDown(ui.KeyEscape)
	}, func(down, _ bool) {
		if held.Peek() && !down {
			held.Set(false)
		}
	})
	return &EscapeGuard{c: c, held: held}
}

// Hold arms Escape suppression if Escape is currently held down in the window.
// When Escape is already released, Hold leaves the guard disarmed.
func (g *EscapeGuard) Hold() {
	if g == nil || g.c == nil || g.held == nil {
		return
	}
	down := ui.Untrack(func() bool { return g.c.KeyDown(ui.KeyEscape) })
	g.held.Set(down)
}

// Reset immediately disarms any active Escape suppression.
func (g *EscapeGuard) Reset() {
	if g == nil || g.held == nil {
		return
	}
	g.held.Set(false)
}

// Suppressed reports whether Escape is still held from the armed dismissal and
// should be swallowed by the caller's shortcut scope.
func (g *EscapeGuard) Suppressed() bool {
	if g == nil || g.c == nil || g.held == nil || !g.held.Peek() {
		return false
	}
	if !ui.Untrack(func() bool { return g.c.KeyDown(ui.KeyEscape) }) {
		g.held.Set(false)
		return false
	}
	return true
}
