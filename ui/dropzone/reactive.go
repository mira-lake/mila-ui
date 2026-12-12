package dropzone

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	probeOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.Overflow(s.Clip),
	)
	probeDisabledStyle = s.Of(
		s.Position(s.Absolute),
		s.Top(0),
		s.InsetStart(0),
		s.Size(0),
		s.Disabled(s.Width(1), s.Pose(s.Transform{SkewX: 45, SkewY: 45})),
	)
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
	box           ui.Element
	sentinel      ui.Element
	disabled      ui.Reader[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool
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
// and dynamic native ui.Themed(signal) subtree overrides via passive child
// canvases without occupying host Draw or DrawOver slots.
func attachDisabledProbe(
	host ui.Element,
	ownDisabled func() bool,
	onSample func(painter *ui.Painter, r ui.Rect, inheritedDisabled bool),
) *disabledProbe {
	c := ui.Current()
	p := &disabledProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() { p.alive = false })
	probeBox, ok := tryMountPassiveCanvas(host, probeOverlayStyle)
	if !ok {
		return p
	}
	p.box = probeBox

	// Keep the zero-height sentinel inside the clipped host bounds. Its width
	// publishes changes after layout and its pose guards input before layout.
	if sentinel, ok := tryMountPassiveCanvas(probeBox, probeDisabledStyle); ok {
		p.sentinel = sentinel
		size := sentinel.Size()
		p.disabled = ui.NewMemo(func() bool {
			return size.Get().Width > 0 && (ownDisabled == nil || !ownDisabled())
		})
	}

	// The scoped theme can change again before the posted update runs.
	readOverride := func() *ui.Theme {
		var nt *ui.Theme
		probeBox.Children(func() { nt = ui.Untrack(c.Theme) })
		base := p.baseTokens.Peek()
		if nt == nil || (base != nil && base.Native != nil && *nt == *base.Native) {
			return nil
		}
		if prev := p.overrideTheme.Peek(); prev != nil && *prev == *nt {
			return prev
		}
		return nt
	}
	var queued bool
	probeBox.Draw(func(painter *ui.Painter, r ui.Rect) {
		if !p.alive {
			return
		}
		if !queued && readOverride() != p.overrideTheme.Peek() {
			queued = true
			c.Post(func() {
				queued = false
				if !p.alive || !probeBox.Valid() {
					return
				}
				if nt := readOverride(); nt != p.overrideTheme.Peek() {
					if nt != nil {
						cp := *nt
						nt = &cp
					}
					p.overrideTheme.Set(nt)
				}
			})
		}
		d := painter.Disabled() && (ownDisabled == nil || !ui.Untrack(ownDisabled))
		if onSample != nil {
			onSample(painter, r, d)
		}
	})
	return p
}

// Repaint requests a repaint of the mounted host.
func (p *disabledProbe) Repaint() {
	if p != nil && p.alive && p.box.Valid() {
		p.box.Repaint()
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
	if p == nil || p.disabled == nil {
		return false
	}
	return p.disabled.Get()
}

// Peek reads the disabled state without subscribing.
func (p *disabledProbe) Peek() bool {
	if p == nil {
		return false
	}
	if !p.sentinel.Valid() {
		return true
	}
	_, _, ok := p.sentinel.WindowToLocal(0, 0)
	return !ok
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

// resolveOptionReader normalizes static values and optional dynamic closures
// through ui.NewMemo so constant-returning closures never trigger StaticEffects.
func resolveOptionReader[T comparable](staticVal T, fn func() T) (read func() T, dynamic bool) {
	if fn == nil {
		return func() T { return staticVal }, false
	}
	m := ui.NewMemo(fn)
	return m.Get, true
}
