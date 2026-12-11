package surface

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	ownerAnchorStyle = s.Of(
		s.Position(s.Absolute),
		s.Top(0),
		s.Left(0),
		s.Size(1, 1),
	)
	passiveOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(10),
	)
	passiveProbeStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
)

func constFalse() bool         { return false }
func constTrue() bool          { return true }
func constEmptyString() string { return "" }

func memoBool(fn func() bool) func() bool {
	if fn == nil {
		return constFalse
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func memoString(fn func() string) func() string {
	if fn == nil {
		return constEmptyString
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func memoFloat32(fn func() float32) func() float32 {
	if fn == nil {
		return func() float32 { return 0 }
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func memoSVG(fn func() *ui.SVG) func() *ui.SVG {
	if fn == nil {
		return func() *ui.SVG { return nil }
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func boolOpt(static bool, fn func() bool) (read func() bool, dynamic bool, initial bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	if static {
		return constTrue, false, true
	}
	return constFalse, false, false
}

func stringOpt(static string, fn func() string) (read func() string, dynamic bool, initial string) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	if static == "" {
		return constEmptyString, false, ""
	}
	return func() string { return static }, false, static
}

func float32Opt(static float32, fn func() float32) (read func() float32, dynamic bool, initial float32) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() float32 { return static }, false, static
}

func svgOpt(static *ui.SVG, fn func() *ui.SVG) (read func() *ui.SVG, dynamic bool, initial *ui.SVG) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() *ui.SVG { return static }, false, static
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if fn != nil {
		return motion.Reduced(memoBool(fn))
	}
	return motion.Reduced(local)
}

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	switch x := any(r).(type) {
	case *ui.Signal[T]:
		return x == nil
	case *ui.Memo[T]:
		return x == nil
	case *ui.Async[T]:
		return x == nil
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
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

func resolveColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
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

func tryMountPassiveCanvas(target ui.Element, styleAttr s.Attr) (canvas ui.Element, ok bool) {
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
			Style(styleAttr).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	return canvas, canvas.Valid()
}

// hostProbe tracks painted ancestor-disabled state and dynamic native
// ui.Themed(signal) overrides on a host element through one passive child
// canvas without touching host Draw or DrawOver slots.
type hostProbe struct {
	disabled      bool
	disSig        *ui.Signal[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool
}

func attachHostProbe(host ui.Element, trackDisabled bool) *hostProbe {
	c := ui.Current()
	p := &hostProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if trackDisabled {
		p.disSig = ui.NewSignal(false)
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() { p.alive = false })
	probeBox, ok := tryMountPassiveCanvas(host, passiveProbeStyle)
	if !ok {
		return p
	}
	probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		if !p.alive {
			return
		}
		var nt *ui.Theme
		if probeBox.Valid() {
			probeBox.Children(func() {
				nt = ui.Untrack(c.Theme)
			})
		}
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
		if trackDisabled {
			d := painter.Disabled()
			if d != p.disabled {
				p.disabled = d
				c.Post(func() {
					if p.alive {
						p.disSig.Set(d)
					}
				})
			}
		}
	})
	return p
}

func (p *hostProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

func (p *hostProbe) Disabled() bool {
	if p == nil || p.disSig == nil {
		return false
	}
	return p.disSig.Get()
}

func (p *hostProbe) DisabledPeek() bool {
	if p == nil {
		return false
	}
	return p.disabled || (p.disSig != nil && p.disSig.Peek())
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

func watchElementDirection(c *ui.Context, el ui.Element) ui.Reader[ui.Direction] {
	initDir := ui.Untrack(func() ui.Direction { return readElementDirection(c, el) })
	dirSig := ui.NewSignal(initDir).OwnedWrite()
	ui.Watch(func() ui.Direction {
		return readElementDirection(c, el)
	}, func(next, _ ui.Direction) {
		dirSig.Set(next)
	})
	return dirSig
}

func snapAnimated(x *ui.Animated, v float32) {
	if x == nil {
		return
	}
	if x.Peek() != v || !ui.Untrack(x.Settled) || x.Velocity() != 0 {
		x.Jump(v)
		x.Stop()
	}
}

var releaseObserverStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.ZIndex(100),
)

type releaseGuard struct {
	obsMounted     bool
	releaseFromPtr bool
	enabledRelease bool
	fallbackBlock  bool
}

// attachReleaseGuard verifies synchronously at pointer release that neither el
// nor any ancestor is disabled (including under KeepFocus and without false
// positives on legitimate programmatic focus shifts), scoping any veto strictly
// to the single pointer-release cycle without touching el.Disabled or clobbering
// el.ObserveInput.
func attachReleaseGuard(el ui.Element, knownDisabled func() bool) *releaseGuard {
	g := &releaseGuard{}
	if !el.Valid() {
		return g
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	func() {
		defer func() { _ = recover() }()
		el.Children(func() {
			ui.Box().
				Style(releaseObserverStyle).
				AccessHidden(true).
				DimDisabled(false).
				ObserveInput(func(ev ui.InputEvent) {
					if !alive {
						return
					}
					switch ev.Kind {
					case ui.InputPointerDown:
						if ev.Button == 0 {
							g.releaseFromPtr = false
							g.enabledRelease = false
							g.fallbackBlock = false
						}
					case ui.InputPointerUp:
						if ev.Button == 0 && !ev.Canceled {
							g.enabledRelease = true
						}
					}
				})
			g.obsMounted = true
		})
	}()

	var pointerPressed bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pointerPressed = true
				g.releaseFromPtr = false
				g.enabledRelease = false
				g.fallbackBlock = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			wasPressed := pointerPressed
			pointerPressed = false
			r := el.LayoutBounds()
			inBounds := ev.X >= 0 && ev.Y >= 0 && ev.X <= r.W && ev.Y <= r.H
			if !wasPressed || !inBounds {
				g.releaseFromPtr = false
				g.enabledRelease = false
				g.fallbackBlock = false
				return
			}
			if g.obsMounted {
				g.releaseFromPtr = true
			} else if knownDisabled != nil && knownDisabled() {
				g.fallbackBlock = true
			}
			c.Post(func() {
				if alive {
					g.releaseFromPtr = false
					g.enabledRelease = false
					g.fallbackBlock = false
				}
			})
		case ui.PointerCancel:
			pointerPressed = false
			g.releaseFromPtr = false
			g.enabledRelease = false
			g.fallbackBlock = false
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		g.releaseFromPtr = false
		g.enabledRelease = false
		g.fallbackBlock = false
		return false
	})
	return g
}

func (g *releaseGuard) consumeBlocked() bool {
	if g == nil {
		return false
	}
	if g.releaseFromPtr {
		ok := g.enabledRelease
		g.releaseFromPtr = false
		g.enabledRelease = false
		return !ok
	}
	if g.fallbackBlock {
		g.fallbackBlock = false
		return true
	}
	return false
}

type combinedDisabledReader struct {
	readSync func() bool
	probe    *hostProbe
}

func (r combinedDisabledReader) Get() bool {
	syncDis := r.readSync != nil && r.readSync()
	probeDis := r.probe != nil && r.probe.Disabled()
	return syncDis || probeDis
}

func (r combinedDisabledReader) Peek() bool {
	syncDis := r.readSync != nil && ui.Untrack(r.readSync)
	probeDis := r.probe != nil && r.probe.DisabledPeek()
	return syncDis || probeDis
}
