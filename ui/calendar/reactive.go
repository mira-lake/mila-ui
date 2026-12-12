package calendar

import (
	"reflect"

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

func constFalse() bool { return false }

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

func nativeThemeSpace(tok *theme.Tokens, n float32) float32 {
	if tok != nil && tok.Native != nil {
		return tok.Native.Space(n)
	}
	return n * 4
}

func blurElement(el ui.Element) {
	if !el.Valid() || !ui.Untrack(el.FocusWithin) {
		return
	}
	el.IgnoreInput(true)
	el.IgnoreInput(false)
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

type disabledProbe struct {
	sampledDisabled   bool
	publishedDisabled bool
	sampledTheme      *ui.Theme
	hasSampledTheme   bool
	disSig            *ui.Signal[bool]
	baseTokens        ui.Reader[*theme.Tokens]
	overrideTheme     *ui.Signal[*ui.Theme]
	onChange          func(bool)
	alive             bool
	gen               uint64
	flushScheduled    bool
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

// attachDisabledProbe observes inherited or caller-chained native Disabled state
// and dynamic native ui.Themed(signal) subtree overrides via a passive child
// canvas without occupying host Draw or DrawOver slots. The Draw callback only
// samples plain values and schedules a deduplicated, generation-gated c.Post to
// publish reactive signal updates outside layout and paint.
func attachDisabledProbe(host ui.Element, withSignal bool, ownDisabled func() bool, onChange func(bool)) *disabledProbe {
	c := ui.Current()
	p := &disabledProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		onChange:      onChange,
		alive:         true,
		gen:           1,
	}
	if withSignal {
		p.disSig = ui.NewSignal(false).OwnedWrite()
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() {
		p.alive = false
		p.gen++
	})
	probeBox, ok := tryMountPassiveCanvas(host, probeOverlayStyle)
	if !ok {
		return p
	}

	scheduleFlush := func() {
		if p.flushScheduled || !p.alive {
			return
		}
		p.flushScheduled = true
		gen := p.gen
		c.Post(func() {
			p.flushScheduled = false
			if !p.alive || p.gen != gen {
				return
			}
			if p.hasSampledTheme {
				p.hasSampledTheme = false
				baseTok := p.baseTokens.Peek()
				nt := p.sampledTheme
				if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
					if prev := p.overrideTheme.Peek(); prev == nil || *prev != *nt {
						cp := *nt
						p.overrideTheme.Set(&cp)
					}
				} else if p.overrideTheme.Peek() != nil {
					p.overrideTheme.Set(nil)
				}
			}
			d := p.sampledDisabled
			if ownDisabled != nil && ui.Untrack(ownDisabled) {
				d = false
			}
			if d != p.publishedDisabled {
				p.publishedDisabled = d
				if p.disSig != nil {
					p.disSig.Set(d)
				}
				if p.onChange != nil {
					p.onChange(d)
				}
			}
		})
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
		needFlush := false
		baseTok := p.baseTokens.Peek()
		if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
			if prev := p.overrideTheme.Peek(); prev == nil || *prev != *nt {
				cp := *nt
				p.sampledTheme = &cp
				p.hasSampledTheme = true
				needFlush = true
			}
		} else if p.overrideTheme.Peek() != nil {
			p.sampledTheme = nil
			p.hasSampledTheme = true
			needFlush = true
		}

		d := painter.Disabled() && (ownDisabled == nil || !ui.Untrack(ownDisabled))
		p.sampledDisabled = d
		if d != p.publishedDisabled {
			needFlush = true
		}
		if needFlush {
			scheduleFlush()
		}
	})
	return p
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
	return p.sampledDisabled
}

// Peek reads the disabled state without subscribing.
func (p *disabledProbe) Peek() bool {
	if p == nil {
		return false
	}
	return p.sampledDisabled
}

// bindGuardedClick attaches a synchronous zero-frame ancestor-disabled release
// guard to an internal (non-root) clickable element without mutating el.Disabled
// or leaving cross-event click-swallowing latches on off-element releases.
func bindGuardedClick(el ui.Element, allow func() bool, onClick func()) {
	if !el.Valid() || onClick == nil {
		return
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	var (
		pressLive      bool
		pressRevoked   bool
		releaseEnabled bool
		blockClick     bool
	)

	el.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerUp:
			if ev.Button == 0 && !ev.Canceled {
				releaseEnabled = true
			}
		case ui.InputKeyDown, ui.InputKeyUp, ui.InputPointerDown:
			blockClick = false
		}
	})

	el.OnPress(func(down bool) {
		if down {
			pressLive = true
			pressRevoked = false
			blockClick = false
			return
		}
		if pressLive && !releaseEnabled {
			pressRevoked = true
		}
		pressLive = false
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pressLive = true
				pressRevoked = false
				releaseEnabled = false
				blockClick = false
			}
		case ui.PointerCancel:
			pressLive = false
			pressRevoked = false
			releaseEnabled = false
			blockClick = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			blocked := pressRevoked || !releaseEnabled
			pressLive = false
			pressRevoked = false
			releaseEnabled = false
			r := el.LayoutBounds()
			inBox := ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
			if blocked && inBox {
				blockClick = true
				c.Post(func() {
					if alive {
						blockClick = false
					}
				})
			} else {
				blockClick = false
			}
		}
	})

	el.OnClick(func() {
		if blockClick {
			blockClick = false
			return
		}
		if allow != nil && !allow() {
			return
		}
		onClick()
	})
}

// bindAnchorReleaseGuard detects synchronous ancestor disable on a returned
// focusable trigger element between PointerPress and PointerRelease without
// occupying ObserveInput or OnPress slots that the caller may attach.
func bindAnchorReleaseGuard(anchor ui.Element) func() bool {
	if !anchor.Valid() {
		return constFalse
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	var (
		pressed  bool
		hadFocus bool
		blocked  bool
	)
	anchor.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pressed = true
				hadFocus = ui.Untrack(anchor.Focused)
				blocked = false
			}
		case ui.PointerCancel:
			pressed = false
			hadFocus = false
			blocked = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			lostFocus := pressed && hadFocus && !ui.Untrack(anchor.Focused)
			pressed = false
			hadFocus = false
			r := anchor.LayoutBounds()
			inBox := ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
			if lostFocus && inBox {
				blocked = true
				c.Post(func() {
					if alive {
						blocked = false
					}
				})
			} else {
				blocked = false
			}
		}
	})
	return func() bool {
		if blocked {
			blocked = false
			return true
		}
		return false
	}
}

// verifyAnchorLiveForClose verifies synchronously at popup-commit time that
// anchor is mounted, enabled across all ancestors, shown, and not inert.
// Closing commits already return keyboard focus to the trigger, so focusing
// with PreventScroll performs an exact zero-frame SDK disabledIn/shown/inert
// check without side-effects when the commit succeeds.
func verifyAnchorLiveForClose(anchor ui.Element) bool {
	if !anchor.Valid() {
		return false
	}
	anchor.Focus(ui.FocusOptions{PreventScroll: true})
	return ui.Untrack(anchor.Focused)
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

func watchElementRTL(c *ui.Context, el ui.Element, onChange ...func(bool)) ui.Reader[bool] {
	initRTL := ui.Untrack(func() ui.Direction { return readElementDirection(c, el) }) == ui.RightToLeft
	rtlSig := ui.NewSignal(initRTL).OwnedWrite()
	initialized := false
	ui.Watch(func() ui.Direction {
		return readElementDirection(c, el)
	}, func(next, _ ui.Direction) {
		rtl := next == ui.RightToLeft
		rtlSig.Set(rtl)
		if initialized {
			for _, fn := range onChange {
				if fn != nil {
					fn(rtl)
				}
			}
		}
		initialized = true
	})
	return rtlSig
}

// boolReaderFunc bridges an arbitrary getter/peek pair to ui.Reader[bool].
type boolReaderFunc struct {
	get  func() bool
	peek func() bool
}

// Get reads the boolean value and tracks dependencies.
func (r boolReaderFunc) Get() bool { return r.get() }

// Peek reads the boolean value without subscribing.
func (r boolReaderFunc) Peek() bool { return r.peek() }

// wrapMemo wraps a caller closure in a ui.Memo so downstream ui.Watch/ui.Effect
// consumers reading it never trigger StaticEffects even when fn returns a
// constant without reading any signal.
func wrapMemo[T comparable](fn func() T) ui.Reader[T] {
	return ui.NewMemo(fn)
}

func wrapMemoFunc[T any](fn func() T, eq func(a, b T) bool) ui.Reader[T] {
	return ui.NewMemoFunc(fn, eq)
}

func resolveOptionReader[T comparable](staticVal T, fn func() T) (read func() T, dynamic bool) {
	if fn == nil {
		return func() T { return staticVal }, false
	}
	m := wrapMemo(fn)
	return m.Get, true
}

func resolveOptionReaderFunc[T any](staticVal T, fn func() T, eq func(a, b T) bool) (read func() T, dynamic bool) {
	if fn == nil {
		return func() T { return staticVal }, false
	}
	m := wrapMemoFunc(fn, eq)
	return m.Get, true
}
