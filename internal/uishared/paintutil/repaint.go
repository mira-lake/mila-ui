package paintutil

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// RepaintOn observes compute on the shared non-generic watcher and repaints
// live targets whenever the comparable snapshot changes after the initial
// sample. The initial paint already covers the first snapshot, so the initial
// sample skips scheduling an extra repaint. Non-comparable dynamic values
// can panic during comparison. Pointers compare by address, not contents.
func RepaintOn(compute func() any, targets ...ui.Element) {
	if compute == nil || len(targets) == 0 {
		return
	}
	targets = append([]ui.Element(nil), targets...)
	ready := false
	readers.WatchChange(compute, func() {
		if !ready {
			ready = true
			return
		}
		for _, target := range targets {
			if target.Valid() {
				target.Repaint()
			}
		}
	})
}

// RepaintTimer owns at most one pending paint for a mounted drawing.
type RepaintTimer struct {
	c      *ui.Context
	el     ui.Element
	cancel func()
	delay  time.Duration
}

// NewRepaintTimer repaints el on window changes and cancels pending work
// when the window or drawing goes away, even if Draw no longer runs.
func NewRepaintTimer(el ui.Element) *RepaintTimer {
	c := ui.Current()
	t := &RepaintTimer{c: c, el: el}
	ui.OnCleanup(func() {
		t.Cancel()
		// An exit transition can still paint after the owner is gone.
		t.c = nil
	})
	inView := el.InView(ui.InViewOptions{})
	active, hidden := c.WindowActive(), c.WindowHidden()
	type visibility struct{ visible, active, hidden bool }
	initialized := false
	readers.WatchAny(func() any {
		return visibility{inView.Get(), active.Get(), hidden.Get()}
	}, func(nextRaw, prevRaw any) {
		next := nextRaw.(visibility)
		prev, _ := prevRaw.(visibility)
		if !next.visible || !next.active || next.hidden {
			t.Cancel()
		}
		if initialized && (next.active != prev.active || next.hidden != prev.hidden) {
			el.Repaint()
		}
		initialized = true
	})
	return t
}

// Cancel drops a pending timer when the drawing comes to rest.
func (t *RepaintTimer) Cancel() {
	if t.cancel != nil {
		t.cancel()
		t.cancel = nil
	}
}

// Request schedules the next paint after delay, or at display
// refresh for a non-positive delay. Unrelated paints keep the same deadline.
func (t *RepaintTimer) Request(p *ui.Painter, delay time.Duration) {
	if t.c == nil || t.cancel != nil && t.delay == delay {
		return
	}
	t.Cancel()
	if delay <= 0 {
		p.AnimationFrame()
		return
	}
	t.delay = delay
	t.cancel = t.c.After(delay, func() { t.repaint() })
}

func (t *RepaintTimer) repaint() {
	t.cancel = nil
	if t.el.Valid() {
		t.el.Repaint()
	}
}
