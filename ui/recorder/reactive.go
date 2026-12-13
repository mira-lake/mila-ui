package recorder

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// OptionsValue is what Recorder accepts: a static Options value, or a function,
// signal, memo, or async value yielding Options.
type OptionsValue interface {
	Options |
		func() Options |
		*ui.Signal[Options] |
		*ui.Memo[Options] |
		*ui.Async[Options]
}

func toCoreRect(r ui.Rect) recordercore.Rect {
	return recordercore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func fromCoreRect(r recordercore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func rectVisible(p *ui.Painter, r ui.Rect) bool {
	return paintutil.VisibleOverlap(r, p.Visible())
}

func recorderLabelFor(locale, value, key string) string {
	if value != "" {
		return value
	}
	return i18n.TextFor(locale, key, nil)
}

func sampleMetrics(read func() recorderMetrics) (value recorderMetrics) {
	readers.Untrack(func() { value = read() })
	return value
}

func sampleOptions(read func() Options) (value Options) {
	readers.Untrack(func() { value = read() })
	return value
}

func recorderRoot(c *ui.Context, read func() Options, dynamic bool, initial Options) (ui.Element, func() bool) {
	root := ui.Row().Role(ui.RoleGroup)
	root.Busy(func() bool {
		return recordercore.NormalizePhase(recordercore.Phase(read().Phase)) == recordercore.PhaseProcessing
	})
	root.Label(func() string { return recorderLabelFor(i18n.ResolveLocaleIn(c), read().Label, "recorderLabel") })
	if dynamic {
		root.AccessDisabled(func() bool { return read().Disabled })
	} else if initial.Disabled {
		root.Disabled(true)
		return root, readers.True
	}
	return root, nil
}

// paintPacer schedules cancelable paced repaints via c.After for software
// rasterizers (fps > 0) and p.AnimationFrame for full-rate targets, so timers
// can be canceled immediately on disable, hide, offscreen, or ReduceMotion.
type paintPacer struct {
	c      *ui.Context
	el     func() ui.Element
	cancel func()
	alive  bool
}

func newPaintPacer(c *ui.Context, el func() ui.Element) *paintPacer {
	pp := &paintPacer{c: c, el: el, alive: true}
	ui.OnCleanup(func() {
		pp.alive = false
		pp.stop()
	})
	return pp
}

func (pp *paintPacer) stop() {
	if pp == nil {
		return
	}
	if pp.cancel != nil {
		pp.cancel()
		pp.cancel = nil
	}
}

func (pp *paintPacer) request(p *ui.Painter, pace motion.FramePace) {
	if pp == nil || !pp.alive || p == nil {
		return
	}
	fps := pace.EffectiveFPS(p.Accelerated())
	if fps <= 0 {
		pp.stop()
		p.AnimationFrame()
		return
	}
	if pp.cancel != nil {
		return
	}
	interval := motion.FrameTimerDelay(fps)
	pp.cancel = pp.c.After(interval, func() {
		pp.cancel = nil
		if !pp.alive || pp.el == nil {
			return
		}
		if target := pp.el(); target.Valid() {
			target.Repaint()
		}
	})
}

func refreshActions(slots *recordercore.ActionSlots, o Options, unavailable bool) {
	slots.Refresh(recordercore.ActionAvailability{
		Phase: recordercore.NormalizePhase(recordercore.Phase(o.Phase)), Unavailable: unavailable,
		HasStart: o.OnStart != nil, HasConfirm: o.OnConfirm != nil, HasCancel: o.OnCancel != nil,
	}, o.OnStart, o.OnConfirm, o.OnCancel)
}
