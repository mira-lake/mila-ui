package segmented

import (
	"reflect"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var passiveOverlayStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.ZIndex(10),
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

func boolVal[B ui.BoolValue](v B) (read func() bool, dyn bool, initial bool) {
	switch x := any(v).(type) {
	case bool:
		if x {
			return constTrue, false, true
		}
		return constFalse, false, false
	case func() bool:
		if x == nil {
			return constFalse, false, false
		}
		m := ui.NewMemo(x)
		return m.Get, true, m.Peek()
	case *ui.Signal[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	case *ui.Async[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	case ui.Reader[bool]:
		if isNilReader(x) {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	default:
		if reflect.ValueOf(v).Bool() {
			return constTrue, false, true
		}
		return constFalse, false, false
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

func sizeOpt(static theme.ControlSize, fn func() theme.ControlSize) (read func() theme.ControlSize, dyn bool, initial theme.ControlSize) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() theme.ControlSize { return static }, false, static
}

func optionListVal[V ui.ListValue[SegmentOption]](v V) (read func() []SegmentOption, dyn bool) {
	switch x := any(v).(type) {
	case []SegmentOption:
		cp := slices.Clone(x)
		return func() []SegmentOption { return cp }, false
	case func() []SegmentOption:
		if x == nil {
			return func() []SegmentOption { return nil }, false
		}
		m := ui.NewMemoFunc(func() []SegmentOption {
			return slices.Clone(x())
		}, segmentOptionsEqual)
		return m.Get, true
	case *ui.Signal[[]SegmentOption]:
		if x == nil {
			return func() []SegmentOption { return nil }, false
		}
		return x.Get, true
	case *ui.Memo[[]SegmentOption]:
		if x == nil {
			return func() []SegmentOption { return nil }, false
		}
		return x.Get, true
	case *ui.Async[[]SegmentOption]:
		if x == nil {
			return func() []SegmentOption { return nil }, false
		}
		return x.Get, true
	case ui.Reader[[]SegmentOption]:
		if isNilReader(x) {
			return func() []SegmentOption { return nil }, false
		}
		return x.Get, true
	default:
		return func() []SegmentOption { return nil }, false
	}
}

func segmentOptionsEqual(a, b []SegmentOption) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID ||
			a[i].Label != b[i].Label ||
			a[i].Description != b[i].Description ||
			a[i].Icon != b[i].Icon ||
			a[i].Disabled != b[i].Disabled ||
			a[i].Width != b[i].Width ||
			a[i].MenuOpen != b[i].MenuOpen ||
			a[i].MenuLabel != b[i].MenuLabel ||
			(a[i].RenderMenu == nil) != (b[i].RenderMenu == nil) {
			return false
		}
		// RenderMenu closures are not comparable in Go; treat options carrying
		// a RenderMenu callback as unequal when their upstream memo recomputes
		// so refreshed closures take effect cleanly.
		if a[i].RenderMenu != nil {
			return false
		}
	}
	return true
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
	disabled      bool
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool
}

func tryMountPassiveCanvas(host ui.Element, attr s.Attr) (canvas ui.Element, ok bool) {
	if !host.Valid() {
		return ui.Element{}, false
	}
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

// attachOverlayProbe mounts a passive overlay child on host that probes dynamic
// ui.Themed(signal) overrides and painter disabled inheritance without calling
// c.Post on steady frames or clobbering host's Draw/DrawOver slots.
func attachOverlayProbe(
	host ui.Element,
	draw func(p *ui.Painter, r ui.Rect, tok *theme.Tokens),
) (*hostProbe, ui.Element) {
	c := ui.Current()
	p := &hostProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if !host.Valid() {
		return p, ui.Element{}
	}
	ui.OnCleanup(func() { p.alive = false })
	canvas, ok := tryMountPassiveCanvas(host, passiveOverlayStyle)
	if !ok {
		return p, ui.Element{}
	}
	canvas.Draw(func(painter *ui.Painter, r ui.Rect) {
		if !p.alive {
			return
		}
		var nt *ui.Theme
		if canvas.Valid() {
			canvas.Children(func() {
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
		p.disabled = painter.Disabled()
		tok := resolvePaintTokens(baseTok, nt)
		if draw != nil {
			draw(painter, r, tok)
		}
	})
	return p, canvas
}

// Tokens returns the token reader for this subtree.
func (p *hostProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

// DisabledPeek reads the disabled flag without subscribing.
func (p *hostProbe) DisabledPeek() bool {
	if p == nil {
		return false
	}
	return p.disabled
}

func (p *hostProbe) setDisabled(d bool) {
	if p != nil {
		p.disabled = d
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

func snapAnimated(a *ui.Animated, v float32) {
	if a == nil {
		return
	}
	a.Jump(v)
	a.Stop()
}
