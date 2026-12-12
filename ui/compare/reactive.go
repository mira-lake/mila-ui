package compare

import (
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

// Repaint requests a repaint of the mounted host.
func (p *disabledProbe) Repaint() {
	if p != nil && p.probeBox.Valid() {
		p.probeBox.Repaint()
	}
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
	return p.disSig.Get()
}

// Peek reads the disabled state without subscribing.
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

type dragVelocityTracker struct {
	samples motion.DragSamples
}

func (v *dragVelocityTracker) reset(at time.Time, x float32) {
	v.clear()
	v.sample(at, x)
}

func (v *dragVelocityTracker) clear() {
	v.samples = motion.DragSamples{}
}

func (v *dragVelocityTracker) sample(at time.Time, x float32) {
	v.samples.Move(at, x)
}

func (v *dragVelocityTracker) velocity(now time.Time) float32 {
	return v.samples.FlingVelocity(now)
}
