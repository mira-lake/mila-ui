package split

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var probeOverlayStyle = s.Of(
	s.Position(s.Absolute),
	s.Top(0),
	s.Left(0),
	s.Width(1),
	s.Height(1),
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

func readFloat32(v float32, fn func() float32) float32 {
	if fn != nil {
		return fn()
	}
	return v
}

func readBool(v bool, fn func() bool) bool {
	if fn != nil {
		return fn()
	}
	return v
}

func readString(v string, fn func() string) string {
	if fn != nil {
		return fn()
	}
	return v
}

func readSignalFloat32(sig *ui.Signal[float32], fn func() *ui.Signal[float32]) *ui.Signal[float32] {
	if fn != nil {
		return fn()
	}
	return sig
}

func readSignalPrefs(sig *ui.Signal[ShellLayoutPrefs], fn func() *ui.Signal[ShellLayoutPrefs]) *ui.Signal[ShellLayoutPrefs] {
	if fn != nil {
		return fn()
	}
	return sig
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

// disabledProbe tracks inherited or caller-chained native Disabled state and
// dynamic native ui.Themed(signal) overrides on a host element through one
// passive child canvas without occupying host Draw or DrawOver slots.
type disabledProbe struct {
	disabled      bool
	disSig        *ui.Signal[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool
}

func attachDisabledProbe(host ui.Element, withSignal bool, onChange func(disabled bool, changed bool)) *disabledProbe {
	c := ui.Current()
	p := &disabledProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if withSignal {
		p.disSig = ui.NewSignal(false).OwnedWrite()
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
	probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		if !p.alive {
			return
		}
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
		if onChange != nil {
			onChange(d, changed)
		}
		if p.disSig != nil && changed {
			c.Post(func() {
				if p.alive {
					p.disSig.Set(d)
				}
			})
		}
	})
	return p
}

// Get reads the disabled state and tracks dependencies.
func (p *disabledProbe) Get() bool {
	if p == nil || p.disSig == nil {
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

func (p *disabledProbe) tokens() scopedTokensReader {
	if p == nil {
		return scopedTokensReader{base: theme.TokensOf()}
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

// attachSelfReleaseGuard prevents a press that began while enabled from firing
// its activation callback if an enclosing ancestor disables the element before
// pointer release, while scoping the suppression to that pointer event so a
// later keyboard Enter or Space activation after re-enable is never swallowed.
type selfReleaseGuard struct {
	probe          *disabledProbe
	blockedRelease bool
}

func attachSelfReleaseGuard(el ui.Element, probe *disabledProbe) *selfReleaseGuard {
	g := &selfReleaseGuard{probe: probe}
	if !el.Valid() {
		return g
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			g.blockedRelease = g.probe != nil && g.probe.Peek()
		case ui.PointerRelease:
			if g.probe != nil && g.probe.Peek() {
				g.blockedRelease = true
				c.Post(func() {
					if alive {
						g.blockedRelease = false
					}
				})
			}
		case ui.PointerCancel:
			g.blockedRelease = false
		}
	})
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace {
			g.blockedRelease = false
		}
		return false
	})
	return g
}

func (g *selfReleaseGuard) allowClick() bool {
	if g == nil {
		return true
	}
	if g.blockedRelease || (g.probe != nil && g.probe.Peek()) {
		g.blockedRelease = false
		return false
	}
	return true
}

func sameF32(a, b float32) bool {
	return (math.IsNaN(float64(a)) && math.IsNaN(float64(b))) || a == b
}

func watchElementRTL(c *ui.Context, el ui.Element) *ui.Signal[bool] {
	dir := ui.Untrack(c.Direction)
	if el.Valid() {
		el.Children(func() {
			dir = ui.Untrack(c.Direction)
		})
	}
	rtlSig := ui.NewSignal(dir == ui.RightToLeft).OwnedWrite()
	ui.Watch(func() ui.Direction {
		d := c.Direction()
		if el.Valid() {
			el.Children(func() {
				d = ui.Untrack(c.Direction)
			})
		}
		return d
	}, func(next, _ ui.Direction) {
		rtlSig.Set(next == ui.RightToLeft)
	})
	return rtlSig
}

func localXOf(host ui.Element, winX, winY float32) float32 {
	if host.Valid() {
		if lx, _, ok := host.WindowToLocal(winX, winY); ok {
			return lx
		}
	}
	return winX
}
