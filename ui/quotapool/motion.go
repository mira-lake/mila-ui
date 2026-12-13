package quotapool

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type host struct {
	*paintutil.HostProbe
	tokens ui.Reader[*theme.Tokens]
}

func observeHost(root ui.Element) *host {
	probe := paintutil.ObserveHost(root)
	return &host{HostProbe: probe, tokens: probe.Tokens()}
}

func (h *host) paintTokens(p *ui.Painter) *theme.Tokens {
	return paintutil.PaintTokens(h.tokens.Peek(), p.Theme())
}

func (h *host) still(root ui.Element, disabled, reduced func() bool) ui.Reader[bool] {
	c := ui.Current()
	active, hidden, view := c.WindowActive(), c.WindowHidden(), root.InView(ui.InViewOptions{})
	red := motion.Reduced(reduced)
	return ui.NewMemo(func() bool {
		return h.Get() || disabled() || red.Get() || !active.Get() || hidden.Get() || !view.Get()
	})
}

type paintClock struct {
	c      *ui.Context
	el     ui.Element
	pace   ui.Reader[motion.FramePace]
	cancel func()
}

func newPaintClock(el ui.Element, cadence motion.Cadence) *paintClock {
	clock := &paintClock{c: ui.Current(), el: el, pace: motion.PaceOf(cadence)}
	ui.OnCleanup(clock.stop)
	return clock
}

func (clock *paintClock) stop() {
	if clock.cancel != nil {
		clock.cancel()
		clock.cancel = nil
	}
}

func (clock *paintClock) request(p *ui.Painter) {
	if clock.cancel != nil {
		return
	}
	fps := clock.pace.Peek().EffectiveFPS(p.Accelerated())
	if fps <= 0 {
		p.AnimationFrame()
		return
	}
	clock.cancel = clock.c.After(time.Duration(float64(time.Second)/float64(fps)), func() {
		clock.cancel = nil
		clock.el.Repaint()
	})
}

func bindAction(el ui.Element, probe *paintutil.HostProbe, owner func() cardAction, available func() bool, run func(pointer bool)) {
	blocked := mount.GuardTargetRelease(el, probe, func() func() bool {
		start := owner()
		enabled := available()
		return func() bool { return enabled && start == owner() }
	})
	c := ui.Current()
	pointer := false
	el.OnPointer(func(ev ui.PointerEvent) {
		pointer = ev.Kind == ui.PointerRelease && ev.Button == 0
		if pointer {
			c.Post(func() { pointer = false })
		}
	})
	el.OnClick(func() {
		if !blocked() && el.Valid() && available() {
			run(pointer)
		}
		pointer = false
	})
}
