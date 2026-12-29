package composer

import "time"

// A second click in the same spot must not stop the run just submitted to.
const pointerStopWindow = 300 * time.Millisecond

type pointerStopGuard struct {
	slot   uint64
	until  time.Time
	cancel func()
}

func (g *pointerStopGuard) clear() {
	if g.cancel != nil {
		g.cancel()
	}
	*g = pointerStopGuard{}
}

// Only a transition to an actionable Stop needs a timer. A real submission
// owns its own progress indicator and may outlast the original deadline.
func (b *composerBinding) protectStop(f *composerFrame) bool {
	g := &b.stopGuard
	if g.until.IsZero() {
		return false
	}
	left := g.until.Sub(b.ctx.Now())
	if left <= 0 || b.state.tray.draftBox.editorEpoch != g.slot || f.checkout || f.o.disabled || f.o.status == StatusIdle {
		g.clear()
		return false
	}
	if f.o.status == StatusSubmitting {
		return false
	}
	if !f.empty || f.preparing || f.o.stopDisabled || f.o.OnStop == nil {
		g.clear()
		return false
	}
	if g.cancel == nil {
		g.cancel = b.ctx.After(left, func() {
			*g = pointerStopGuard{}
			if b.current() {
				b.state.Refresh()
			}
		})
	}
	return true
}
