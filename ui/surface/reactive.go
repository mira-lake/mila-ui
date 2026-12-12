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
	disabledProbeStyle = s.Of(
		s.Position(s.Absolute), s.Size(0, 0), s.Disabled(s.Skew(45, 45)),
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

// hostProbe samples disabled state and subtree themes without occupying
// the host's Draw or DrawOver slots. Overlay owners also need a synchronous
// disabled check because input can arrive before the next paint.
type hostProbe struct {
	sentinel      ui.Element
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
		p.sentinel, _ = tryMountPassiveCanvas(host, disabledProbeStyle)
		p.disSig = ui.NewSignal(p.SyncDisabled()).OwnedWrite()
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() { p.alive = false })
	probeBox, ok := tryMountPassiveCanvas(host, passiveProbeStyle)
	if !ok {
		return p
	}
	var pending bool
	var nextTheme *ui.Theme
	probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		if !p.alive {
			return
		}
		base, native := p.baseTokens.Peek(), painter.Theme()
		current := p.overrideTheme.Peek()
		nextTheme = nil
		if native != nil && (base == nil || base.Native == nil || *native != *base.Native) {
			if current != nil && *current == *native {
				nextTheme = current
			} else {
				cp := *native
				nextTheme = &cp
			}
		}
		p.disabled = painter.Disabled()
		if pending || (nextTheme == current && (!trackDisabled || p.disabled == p.disSig.Peek())) {
			return
		}
		pending = true
		c.Post(func() {
			pending = false
			if !p.alive {
				return
			}
			p.overrideTheme.Set(nextTheme)
			if trackDisabled {
				p.disSig.Set(p.disabled)
			}
		})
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

// A disabled ancestor makes the passive child's transform singular even
// before painting. Reading it leaves the current keyboard focus untouched.
func disabledNow(sentinel ui.Element, fallback func() bool) bool {
	if sentinel.Valid() {
		_, _, ok := sentinel.WindowToLocal(0, 0)
		return !ok
	}
	return fallback != nil && fallback()
}

// SyncDisabled checks the current disabled state of the host and its ancestors.
func (p *hostProbe) SyncDisabled() bool {
	return disabledNow(p.sentinel, p.DisabledPeek)
}

type releaseGuard struct {
	blocked bool
}

// Capture can move to another button without canceling the original press.
// Only veto the corresponding pointer click, leaving keyboard activation and
// legitimate programmatic focus changes independent.
func attachReleaseGuard(el ui.Element, knownDisabled func() bool) *releaseGuard {
	g := &releaseGuard{}
	if !el.Valid() {
		return g
	}
	c := ui.Current()
	sentinel, _ := tryMountPassiveCanvas(el, disabledProbeStyle)
	var primaryDown bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			primaryDown = ev.Button == 0
			g.blocked = false
		case ui.PointerRelease:
			g.blocked = ev.Button == 0 && (!primaryDown || disabledNow(sentinel, knownDisabled))
			primaryDown = false
			if g.blocked {
				c.Post(func() { g.blocked = false })
			}
		case ui.PointerCancel:
			primaryDown, g.blocked = false, false
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		g.blocked = false
		return false
	})
	return g
}

func (g *releaseGuard) consumeBlocked() bool {
	blocked := g.blocked
	g.blocked = false
	return blocked
}

type combinedDisabledReader struct {
	readSync func() bool
	probe    *hostProbe
}

// Get reads the combined disabled state and tracks dependencies.
func (r combinedDisabledReader) Get() bool {
	syncDis := r.readSync != nil && r.readSync()
	probeDis := r.probe != nil && r.probe.Disabled()
	return syncDis || probeDis
}

// Peek reads the combined disabled state without subscribing.
func (r combinedDisabledReader) Peek() bool {
	syncDis := r.readSync != nil && ui.Untrack(r.readSync)
	probeDis := r.probe != nil && r.probe.SyncDisabled()
	return syncDis || probeDis
}
