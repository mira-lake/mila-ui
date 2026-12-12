package quotapool

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// host keeps native ancestor availability separate from option-level disabling.
// The inert child has a singular transform only while disabled, including a
// chained Disabled change between a press and its release.
type host struct {
	probe    ui.Element
	disabled *ui.Signal[bool]
	tokens   ui.Reader[*theme.Tokens]
	alive    bool
}

func observeHost(root ui.Element) *host {
	c := ui.Current()
	h := &host{disabled: ui.NewSignal(false).OwnedWrite(), alive: true}
	base := theme.TokensOf()
	override := ui.NewSignal[*ui.Theme](nil).OwnedWrite()
	h.tokens = ui.NewMemo(func() *theme.Tokens {
		if t := override.Get(); t != nil {
			return theme.TokensPtrFor(t)
		}
		return base.Get()
	})
	ui.OnCleanup(func() { h.alive = false })
	root.Children(func() {
		h.probe = ui.Box().Style(s.Position(s.Absolute), s.Width(1), s.Height(1), s.Disabled(s.Pose(s.Transform{SkewX: 45, SkewY: 45}))).IgnoreInput(true).PassThrough(true).AccessHidden(true)
		var pending, disabled bool
		var latest *ui.Theme
		sample := ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).IgnoreInput(true).PassThrough(true).AccessHidden(true)
		sample.Draw(func(p *ui.Painter, _ ui.Rect) {
			if !sample.Valid() {
				return
			}
			disabled = p.Disabled()
			sample.Children(func() { latest = ui.Untrack(c.Theme) })
			if matchesTheme(latest, base.Peek()) {
				latest = nil
			}
			if pending || disabled == h.disabled.Peek() && sameTheme(latest, override.Peek()) {
				return
			}
			pending = true
			c.Post(func() {
				pending = false
				if !h.alive {
					return
				}
				h.disabled.Set(disabled)
				if !sameTheme(latest, override.Peek()) {
					override.Set(latest)
				}
			})
		})
	})
	return h
}

func sameTheme(a, b *ui.Theme) bool {
	return a == b || a != nil && b != nil && *a == *b
}

func matchesTheme(t *ui.Theme, tok *theme.Tokens) bool {
	if t == nil || tok.Native == nil {
		return true
	}
	v := *t
	v.DisableAutoDimming = tok.Native.DisableAutoDimming
	if !v.BorderStrong.IsSet() {
		v.BorderStrong = tok.Native.BorderStrong
	}
	return v == *tok.Native
}

func (h *host) syncDisabled() bool {
	if !h.alive || !h.probe.Valid() {
		return true
	}
	_, _, ok := h.probe.WindowToLocal(0, 0)
	return !ok
}

func (h *host) paintTokens(p *ui.Painter) *theme.Tokens {
	t := h.tokens.Peek()
	if !matchesTheme(p.Theme(), t) {
		return theme.TokensPtrFor(p.Theme())
	}
	return t
}

func (h *host) still(root ui.Element, disabled, reduced func() bool) ui.Reader[bool] {
	c := ui.Current()
	active, hidden, view := c.WindowActive(), c.WindowHidden(), root.InView(ui.InViewOptions{})
	red := motion.Reduced(reduced)
	return ui.NewMemo(func() bool {
		return h.disabled.Get() || disabled() || red.Get() || !active.Get() || hidden.Get() || !view.Get()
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

// A secondary press can take capture away from a primary press. MyGo can
// then deliver that primary release and a click to the secondary target.
func bindAction[T comparable](el ui.Element, owner func() T, available func() bool, run func(pointer bool)) {
	c := ui.Current()
	var down, released, blocked bool
	var pressed T
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			down = ev.Button == 0 && available()
			if down {
				pressed = owner()
			}
			released, blocked = false, false
		case ui.PointerCancel:
			down, released, blocked = false, false, false
		case ui.PointerRelease:
			released = ev.Button == 0
			blocked = !down || !released || pressed != owner()
			down = false
			c.Post(func() { released, blocked = false, false })
		}
	})
	el.OnKey(func(ui.KeyEvent) bool { released, blocked = false, false; return false })
	el.OnClick(func() {
		pointer := released
		if blocked || !el.Valid() || !available() || pointer && pressed != owner() {
			return
		}
		released = false
		run(pointer)
	})
}
