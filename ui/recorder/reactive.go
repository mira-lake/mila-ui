package recorder

import (
	s "github.com/egoist/mygo/style"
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

var (
	probeOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
	absoluteFillStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
	)
)

func constFalse() bool { return false }

func optionsSource[V OptionsValue](v V) (read func() Options, dynamic bool, initial Options) {
	switch x := any(v).(type) {
	case Options:
		return func() Options { return x }, false, x
	case func() Options:
		if x == nil {
			return func() Options { return Options{} }, false, Options{}
		}
		m := ui.NewMemoFunc(x, nil)
		return m.Get, true, m.Peek()
	case *ui.Signal[Options]:
		if x == nil {
			return func() Options { return Options{} }, false, Options{}
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[Options]:
		if x == nil {
			return func() Options { return Options{} }, false, Options{}
		}
		return x.Get, true, x.Peek()
	case *ui.Async[Options]:
		if x == nil {
			return func() Options { return Options{} }, false, Options{}
		}
		return x.Get, true, x.Peek()
	default:
		return func() Options { return Options{} }, false, Options{}
	}
}

func combineReduce(optsDyn bool, initReduced bool, readReduced func() bool) ui.Reader[bool] {
	if !optsDyn {
		return motion.Reduced(initReduced)
	}
	sysReduced := motion.Reduced(false)
	return ui.NewMemo(func() bool {
		// Always subscribe to system reduced-motion first so a constant-true
		// options closure never registers a static effect.
		sys := sysReduced.Get()
		return sys || readReduced()
	})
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

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && (tok == nil || tok.Native == nil || *native != *tok.Native) {
		return theme.TokensPtrFor(native)
	}
	if tok == nil {
		return theme.TokensPtrFor(nil)
	}
	return tok
}

func resolveColor(t *ui.Theme, col s.Color) s.Color {
	if t != nil && col.Themed() {
		return t.Resolve(col)
	}
	return col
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

func mountDisabledSentinel(host ui.Element) ui.Element {
	if !host.Valid() {
		return ui.Element{}
	}
	var sentinel ui.Element
	defer func() {
		if recover() != nil {
			sentinel = ui.Element{}
		}
	}()
	host.Children(func() {
		sentinel = ui.Box().
			Style(
				s.Position(s.Absolute),
				s.Left(0),
				s.Top(0),
				s.Width(0),
				s.Height(0),
				s.Disabled(s.Pose(s.Transform{SkewX: 45, SkewY: 45})),
			).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	return sentinel
}

func sentinelDisabledNow(host, sentinel ui.Element) bool {
	if !host.Valid() || !sentinel.Valid() {
		return false
	}
	_, _, ok := sentinel.WindowToLocal(0, 0)
	return !ok
}

// DisabledNow checks the current disabled state before dispatch.
func (p *disabledProbe) DisabledNow() bool {
	if p == nil {
		return false
	}
	if p.sentinel.Valid() {
		return sentinelDisabledNow(p.host, p.sentinel) && (p.ownDisabled == nil || !ui.Untrack(p.ownDisabled))
	}
	return p.disabled
}

// Repaint requests a repaint of the mounted host.
func (p *disabledProbe) Repaint() {
	if p != nil && p.probeBox.Valid() {
		p.probeBox.Repaint()
	}
}

func tryMountPassiveCanvas(target ui.Element, canvasStyle s.Attr) (canvas ui.Element, ok bool) {
	if !target.Valid() {
		return ui.Element{}, false
	}
	defer func() {
		if recover() != nil {
			canvas = ui.Element{}
			ok = false
		}
	}()
	target.Children(func() {
		canvas = ui.Box().
			Style(canvasStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	return canvas, canvas.Valid()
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
	probeBox, ok := tryMountPassiveCanvas(host, probeOverlayStyle)
	if !ok {
		return p
	}
	p.probeBox = probeBox
	p.sentinel = mountDisabledSentinel(host)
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

type scopedTokensReader struct {
	base     ui.Reader[*theme.Tokens]
	override *ui.Signal[*ui.Theme]
}

// Get reads the nearest theme tokens and tracks dependencies.
func (r scopedTokensReader) Get() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Get()
}

// Peek reads the nearest theme tokens without subscribing.
func (r scopedTokensReader) Peek() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Peek(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Peek()
}

// Tokens returns the token reader for this subtree.
func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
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
