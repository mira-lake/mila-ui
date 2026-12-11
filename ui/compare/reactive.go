package compare

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var probeOverlayStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.MinWidth(1),
	s.MinHeight(1),
)

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if fn != nil {
		return motion.Reduced(fn)
	}
	return motion.Reduced(local)
}

func resolveColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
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

type scopedTokensReader struct {
	base     ui.Reader[*theme.Tokens]
	override *ui.Signal[*ui.Theme]
}

func (r scopedTokensReader) Get() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Get()
}

func (r scopedTokensReader) Peek() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Peek(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Peek()
}

// disabledProbe observes inherited or caller-chained native Disabled state and
// dynamic native ui.Themed(signal) overrides on a host element via one passive
// child canvas without occupying host Draw or DrawOver slots.
type disabledProbe struct {
	disabled      bool
	disSig        *ui.Signal[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	probeBox      ui.Element
	alive         bool
}

func attachDisabledProbe(host ui.Element, onPaint func(disabled bool, changed bool)) *disabledProbe {
	c := ui.Current()
	p := &disabledProbe{
		disSig:        ui.NewSignal(false).OwnedWrite(),
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() { p.alive = false })
	var probeBox ui.Element
	host.Children(func() {
		probeBox = ui.Box().
			Style(probeOverlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	if !probeBox.Valid() {
		return p
	}
	p.probeBox = probeBox
	probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		if !p.alive {
			return
		}
		// Read the active subtree theme via probeBox's Children scope so
		// window-inactive accent dimming is never mistaken for a subtree
		// ui.Themed(signal) switch.
		nt := painter.Theme()
		baseTok := p.baseTokens.Peek()
		if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
			if prev := p.overrideTheme.Peek(); prev == nil || *prev != *nt {
				cp := *nt
				c.Post(func() {
					if p.alive {
						p.overrideTheme.Set(&cp)
					}
				})
			}
		} else if p.overrideTheme.Peek() != nil {
			c.Post(func() {
				if p.alive {
					p.overrideTheme.Set(nil)
				}
			})
		}

		d := painter.Disabled()
		changed := d != p.disabled
		p.disabled = d
		if onPaint != nil {
			onPaint(d, changed)
		}
		if changed {
			c.Post(func() {
				if p.alive {
					p.disSig.Set(d)
				}
			})
		}
	})
	return p
}

func (p *disabledProbe) Repaint() {
	if p != nil && p.probeBox.Valid() {
		p.probeBox.Repaint()
	}
}

func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

func (p *disabledProbe) Get() bool {
	if p == nil {
		return false
	}
	return p.disSig.Get()
}

func (p *disabledProbe) Peek() bool {
	if p == nil {
		return false
	}
	return p.disabled
}

func readElementDirection(c *ui.Context, el ui.Element) ui.Direction {
	dir := c.Direction()
	if el.Valid() {
		el.Children(func() {
			dir = ui.Untrack(c.Direction)
		})
	}
	return dir
}

func watchElementRTL(c *ui.Context, el ui.Element) ui.Reader[bool] {
	initRTL := ui.Untrack(func() ui.Direction { return readElementDirection(c, el) }) == ui.RightToLeft
	rtlSig := ui.NewSignal(initRTL).OwnedWrite()
	ui.Watch(func() ui.Direction {
		return readElementDirection(c, el)
	}, func(next, _ ui.Direction) {
		rtlSig.Set(next == ui.RightToLeft)
	})
	return rtlSig
}

func paneSource[V PaneSource](v V) (read func() Pane, initial Pane) {
	switch x := any(v).(type) {
	case Pane:
		return func() Pane { return x }, x
	case func() Pane:
		if x == nil {
			return func() Pane { return Before }, Before
		}
		return x, ui.Untrack(x)
	case *ui.Signal[Pane]:
		if x == nil {
			return func() Pane { return Before }, Before
		}
		return x.Get, x.Peek()
	case *ui.Memo[Pane]:
		if x == nil {
			return func() Pane { return Before }, Before
		}
		return x.Get, x.Peek()
	case *ui.Async[Pane]:
		if x == nil {
			return func() Pane { return Before }, Before
		}
		return x.Get, x.Peek()
	default:
		return func() Pane { return Before }, Before
	}
}

type dragSampleX struct {
	at time.Time
	x  float32
}

// dragVelocityTracker mirrors MyGo's native horizontal pointer fling velocity
// estimator (100ms lookback window, 50ms rest cutoff, zero heap allocations).
type dragVelocityTracker struct {
	samples [8]dragSampleX
	n       int
}

func (v *dragVelocityTracker) reset(at time.Time, x float32) {
	v.n = 0
	v.sample(at, x)
}

func (v *dragVelocityTracker) clear() {
	v.n = 0
}

func (v *dragVelocityTracker) sample(at time.Time, x float32) {
	if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
		return
	}
	if v.n > 0 && v.samples[v.n-1].x == x {
		return
	}
	if v.n == len(v.samples) {
		copy(v.samples[:], v.samples[1:])
		v.n--
	}
	v.samples[v.n] = dragSampleX{at: at, x: x}
	v.n++
}

func (v *dragVelocityTracker) velocity(now time.Time) float32 {
	if v.n < 2 {
		return 0
	}
	last := v.samples[v.n-1]
	if now.Sub(last.at) > 50*time.Millisecond {
		return 0
	}
	first := last
	for i := v.n - 2; i >= 0; i-- {
		if last.at.Sub(v.samples[i].at) > 100*time.Millisecond {
			break
		}
		first = v.samples[i]
	}
	dt := last.at.Sub(first.at).Seconds()
	if dt <= 0 {
		return 0
	}
	vx := float64(last.x-first.x) / dt
	if math.IsNaN(vx) || math.IsInf(vx, 0) {
		return 0
	}
	return float32(vx)
}
