package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// expansion shares one publication between the disclosure and its actions.
// A repeated owner still invalidates a press that began before the update.
type expansion struct {
	owner ui.Reader[mount.Owner[*ui.Signal[bool]]]
}

func trackExpansion(value *ui.Signal[bool], read func() *ui.Signal[bool]) expansion {
	if read != nil {
		return expansion{mount.TrackOwner(read)}
	}
	return expansion{mount.StaticOwner(value)}
}

// Get tracks the current expansion signal, including owner changes.
func (e expansion) Get() *ui.Signal[bool] { return e.owner.Get().Value }

// Peek samples the expansion signal without subscribing the caller.
func (e expansion) Peek() *ui.Signal[bool] { return e.owner.Peek().Value }

// syncDisableWatcher lazily starts a FrameLoop ONLY while a transition is
// active, keeping mount and idle frames completely free of frame-loop wakes.
// When active, it runs before layout and paint; if syncDisabled() becomes true,
// it synchronously invokes onDisabled so active transitions settle on that
// exact frame with zero trailing frame requests or timers, then stops itself.
type syncDisableWatcher struct {
	alive        *bool
	isActive     func() bool
	syncDisabled func() bool
	onDisabled   func()
	loop         *ui.FrameLoop
}

func newSyncDisableWatcher(alive *bool, isActive func() bool, syncDisabled func() bool, onDisabled func()) *syncDisableWatcher {
	w := &syncDisableWatcher{
		alive:        alive,
		isActive:     isActive,
		syncDisabled: syncDisabled,
		onDisabled:   onDisabled,
	}
	ui.OnCleanup(w.dispose)
	return w
}

func (w *syncDisableWatcher) dispose() {
	if w.loop != nil {
		w.loop.Stop()
		w.loop = nil
	}
}

// Start starts checking for changes in inherited availability.
func (w *syncDisableWatcher) Start() {
	if w == nil || !*w.alive {
		return
	}
	if w.loop != nil {
		w.loop.Start()
		if w.loop.Running() {
			return
		}
	}
	w.loop = ui.OnFrame(func(_ ui.Frame) bool {
		if !*w.alive || !w.isActive() {
			return false
		}
		if w.syncDisabled() {
			w.onDisabled()
			return false
		}
		return true
	})
}

func applyTopHairline(owner ui.Element, tokens ui.Reader[*theme.Tokens], enabled func() bool) {
	if !owner.Valid() {
		return
	}
	owner.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if enabled != nil && !ui.Untrack(enabled) {
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		col := paintutil.PainterColor(p, tok, tok.Border.Subtle)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, col, 0)
	})
}

// Keep the caller's Disabled binding on the root independent of the
// component's own state. Static cards need no reactive input binding.
func cardHost(root ui.Element, disabled func() bool, dynamic bool) *paintutil.HostProbe {
	if dynamic {
		root.AccessDisabled(disabled)
	} else if disabled() {
		root.AccessDisabled(true)
	}
	probe := paintutil.NewHostProbe(false, nil, nil)
	probe.AttachLeaf(root)
	return probe
}

func disableLayer(layer ui.Element, disabled func() bool, dynamic bool) {
	if dynamic {
		layer.Disabled(disabled)
	} else if disabled() {
		layer.Disabled(true)
	}
}
