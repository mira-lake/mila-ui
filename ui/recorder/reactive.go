package recorder

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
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

// disabledProbe tracks inherited or caller-chained native Disabled state,
// dynamic native ui.Themed(signal) overrides, and optionally committed painted
// bounds through one passive child canvas without touching host Draw slots.
type disabledProbe struct {
	disabled         bool
	disSig           *ui.Signal[bool]
	baseTokens       ui.Reader[*theme.Tokens]
	overrideTheme    *ui.Signal[*ui.Theme]
	pendingTheme     *ui.Theme
	themePostPending bool
	disPostPending   bool
	host             ui.Element
	sentinel         ui.Element
	ownDisabled      func() bool
	probeBox         ui.Element
	alive            bool
}

// DisabledNow checks the current disabled state before dispatch.
func (p *disabledProbe) DisabledNow() bool {
	if p == nil {
		return false
	}
	if p.sentinel.Valid() {
		return paintutil.DisabledNow(p.host, p.sentinel) && (p.ownDisabled == nil || !ui.Untrack(p.ownDisabled))
	}
	return p.disabled
}

// Repaint requests a repaint of the mounted host.
func (p *disabledProbe) Repaint() {
	if p != nil && p.probeBox.Valid() {
		p.probeBox.Repaint()
	}
}

func attachDisabledProbe(
	host ui.Element,
	withSignal bool,
	ownDisabled func() bool,
	onSyncDisabled func(bool),
	onPostDisabled func(bool),
	onPaint func(p *ui.Painter, r ui.Rect),
	trackMove func() bool,
) *disabledProbe {
	c := ui.Current()
	p := &disabledProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		host:          host,
		ownDisabled:   ownDisabled,
		alive:         true,
	}
	if withSignal {
		p.disSig = ui.NewSignal(false).OwnedWrite()
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() { p.alive = false })
	probeBox, ok := paintutil.PassiveCanvas(host, paintutil.ProbeStyle)
	if !ok {
		return p
	}
	p.probeBox = probeBox
	p.sentinel = paintutil.DisabledProbe(host)
	probeBox.Draw(func(painter *ui.Painter, r ui.Rect) {
		if !p.alive {
			return
		}
		if trackMove != nil && trackMove() {
			// Emit a zero-pixel transformed clip op so stationary frames reuse
			// the cached scene while ancestor translations still re-run Draw
			// with the updated window bounds.
			painter.Transform(ui.Identity, func() {
				painter.Clip(r, 0, func() {})
			})
		}
		var nt *ui.Theme
		if probeBox.Valid() {
			probeBox.Children(func() {
				nt = ui.Untrack(c.Theme)
			})
		}
		baseTok := p.baseTokens.Peek()
		var wantTheme *ui.Theme
		if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
			cp := *nt
			wantTheme = &cp
		}
		prevTheme := p.overrideTheme.Peek()
		themeChanged := (wantTheme == nil) != (prevTheme == nil) || (wantTheme != nil && prevTheme != nil && *wantTheme != *prevTheme)
		if themeChanged {
			p.pendingTheme = wantTheme
			if !p.themePostPending {
				p.themePostPending = true
				c.Post(func() {
					p.themePostPending = false
					if p.alive {
						p.overrideTheme.Set(p.pendingTheme)
					}
				})
			}
		}

		d := painter.Disabled() && (ownDisabled == nil || !ui.Untrack(ownDisabled))
		if d != p.disabled {
			p.disabled = d
			if onSyncDisabled != nil {
				onSyncDisabled(d)
			}
			if (p.disSig != nil || onPostDisabled != nil) && !p.disPostPending {
				p.disPostPending = true
				c.Post(func() {
					p.disPostPending = false
					if !p.alive {
						return
					}
					cur := p.disabled
					if p.disSig != nil {
						p.disSig.Set(cur)
					}
					if onPostDisabled != nil {
						onPostDisabled(cur)
					}
				})
			}
		}
		if onPaint != nil {
			onPaint(painter, r)
		}
	})
	return p
}

// Tokens returns the token reader for this subtree.
func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return paintutil.ScopedTokens{Base: p.baseTokens, Override: p.overrideTheme}
}

// Get reads the disabled state and tracks dependencies.
func (p *disabledProbe) Get() bool {
	if p == nil {
		return false
	}
	if p.disSig != nil {
		return p.disSig.Get()
	}
	return p.disabled
}

// Peek reads the disabled state without subscribing.
func (p *disabledProbe) Peek() bool {
	if p == nil {
		return false
	}
	return p.disabled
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

func bindLabel(el ui.Element, c *ui.Context, optsDyn bool, staticVal string, key string, read func() string) {
	if !optsDyn && staticVal != "" {
		el.Label(staticVal)
		return
	}
	el.Label(func() string {
		val := staticVal
		if optsDyn && read != nil {
			val = read()
		}
		return recorderLabelFor(i18n.ResolveLocaleIn(c), val, key)
	})
}
