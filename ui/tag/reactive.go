package tag

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var passiveProbeStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.MinWidth(1),
	s.MinHeight(1),
)

func constFalse() bool         { return false }
func constTrue() bool          { return true }
func constEmptyString() string { return "" }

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

func stringVal[S ui.StringValue](v S) (read func() string, dyn bool, initial string) {
	switch x := any(v).(type) {
	case string:
		return func() string { return x }, false, x
	case func() string:
		if x == nil {
			return constEmptyString, false, ""
		}
		m := ui.NewMemo(x)
		return m.Get, true, m.Peek()
	case *ui.Signal[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	case *ui.Async[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	case ui.Reader[string]:
		if isNilReader(x) {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	default:
		return constEmptyString, false, ""
	}
}

func listVal[T comparable, V ui.ListValue[T]](v V) (read func() []T, dyn bool) {
	switch x := any(v).(type) {
	case []T:
		cp := x
		return func() []T { return cp }, false
	case func() []T:
		if x == nil {
			return func() []T { return nil }, false
		}
		m := ui.NewMemoFunc(x, func(a, b []T) bool {
			if len(a) != len(b) {
				return false
			}
			for i := range a {
				if a[i] != b[i] {
					return false
				}
			}
			return true
		})
		return m.Get, true
	case *ui.Signal[[]T]:
		if x == nil {
			return func() []T { return nil }, false
		}
		return x.Get, true
	case *ui.Memo[[]T]:
		if x == nil {
			return func() []T { return nil }, false
		}
		return x.Get, true
	case *ui.Async[[]T]:
		if x == nil {
			return func() []T { return nil }, false
		}
		return x.Get, true
	case ui.Reader[[]T]:
		if isNilReader(x) {
			return func() []T { return nil }, false
		}
		return x.Get, true
	default:
		return func() []T { return nil }, false
	}
}

func boolOpt(static bool, fn func() bool) (read func() bool, dyn bool, initial bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	if static {
		return constTrue, false, true
	}
	return constFalse, false, false
}

func stringOpt(static string, fn func() string) (read func() string, dyn bool, initial string) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() string { return static }, false, static
}

func svgOpt(static *ui.SVG, fn func() *ui.SVG) (read func() *ui.SVG, dyn bool, initial *ui.SVG) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() *ui.SVG { return static }, false, static
}

func colorOpt(static s.Color, fn func() s.Color) (read func() s.Color, dyn bool, initial s.Color) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() s.Color { return static }, false, static
}

func toneOpt(static Tone, fn func() Tone) (read func() Tone, dyn bool, initial Tone) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() Tone { return static }, false, static
}

func variantOpt(static Variant, fn func() Variant) (read func() Variant, dyn bool, initial Variant) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() Variant { return static }, false, static
}

func sizeOpt(static Size, fn func() Size) (read func() Size, dyn bool, initial Size) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() Size { return static }, false, static
}

func combineReduce(static bool, fn func() bool) ui.Reader[bool] {
	if fn != nil {
		m := ui.NewMemo(fn)
		return motion.Reduced(m)
	}
	return motion.Reduced(static)
}

func resolvePaintTokens(tok *theme.Tokens, painted *ui.Theme) *theme.Tokens {
	if painted != nil && (tok == nil || tok.Native == nil || *painted != *tok.Native) {
		return theme.TokensPtrFor(painted)
	}
	if tok != nil {
		return tok
	}
	return theme.Resolve(theme.AppearanceLight, false)
}

func resolveColorSeed(tok theme.Tokens, c s.Color) s.Color {
	if c.Themed() && tok.Native != nil {
		return tok.Native.Resolve(c)
	}
	return c
}

type scopedTokensReader struct {
	base     ui.Reader[*theme.Tokens]
	override *ui.Signal[*ui.Theme]
}

// Get reads the nearest theme tokens and tracks dependencies.
func (r scopedTokensReader) Get() *theme.Tokens {
	base := r.base.Get()
	if r.override != nil {
		if ov := r.override.Get(); ov != nil {
			return theme.TokensPtrFor(ov)
		}
	}
	return base
}

// Peek reads the nearest theme tokens without subscribing.
func (r scopedTokensReader) Peek() *theme.Tokens {
	if r.override != nil {
		if ov := r.override.Peek(); ov != nil {
			return theme.TokensPtrFor(ov)
		}
	}
	return r.base.Peek()
}

type hostProbe struct {
	disabled       bool
	paintedVisible bool
	disSig         *ui.Signal[bool]
	baseTokens     ui.Reader[*theme.Tokens]
	overrideTheme  *ui.Signal[*ui.Theme]
	alive          bool
}

func tryMountPassiveCanvas(host ui.Element, attr s.Attr) (canvas ui.Element, ok bool) {
	defer func() {
		if recover() != nil {
			canvas = ui.Element{}
			ok = false
		}
	}()
	host.Children(func() {
		canvas = ui.Box().
			Style(attr).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	return canvas, canvas.Valid()
}

func attachHostProbe(host ui.Element, trackDisabled bool) *hostProbe {
	c := ui.Current()
	p := &hostProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if trackDisabled {
		p.disSig = ui.NewSignal(false).OwnedWrite()
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() { p.alive = false })
	probeBox, ok := tryMountPassiveCanvas(host, passiveProbeStyle)
	if !ok {
		return p
	}
	probeBox.Draw(func(painter *ui.Painter, r ui.Rect) {
		if !p.alive {
			return
		}
		p.paintedVisible = paintutil.VisibleOverlap(r, painter.Visible())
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

// Tokens returns the token reader for this subtree.
func (p *hostProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

// Disabled returns the disabled state observed by the host.
func (p *hostProbe) Disabled() bool {
	if p == nil || p.disSig == nil {
		return false
	}
	return p.disSig.Get()
}

// DisabledPeek reads the disabled flag without subscribing.
func (p *hostProbe) DisabledPeek() bool {
	if p == nil {
		return false
	}
	return p.disabled || (p.disSig != nil && p.disSig.Peek())
}

// PaintedVisible reports whether the last paint intersected the visible area.
func (p *hostProbe) PaintedVisible() bool {
	if p == nil {
		return false
	}
	return p.paintedVisible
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

func (g *releaseGuard) reset() {
	g.releaseFromPtr = false
	g.enabledRelease = false
	g.fallbackBlock = false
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
							g.reset()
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
				g.reset()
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
				g.reset()
				return
			}
			if g.obsMounted {
				g.releaseFromPtr = true
			} else if knownDisabled != nil && knownDisabled() {
				g.fallbackBlock = true
			}
			c.Post(func() {
				if alive {
					g.reset()
				}
			})
		case ui.PointerCancel:
			pointerPressed = false
			g.reset()
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		g.reset()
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
		g.reset()
		return !ok
	}
	if g.fallbackBlock {
		g.fallbackBlock = false
		return true
	}
	return false
}

type funcBoolReader func() bool

// Get reads the boolean value and tracks dependencies.
func (f funcBoolReader) Get() bool { return f() }

// Peek reads the boolean value without subscribing.
func (f funcBoolReader) Peek() bool { return ui.Untrack(f) }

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
