package messagenav

import (
	"slices"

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

func constEmptyString() string { return "" }
func constFalse() bool         { return false }
func constTrue() bool          { return true }

func boolOverride(staticVal bool, fn func() bool) (read func() bool, dynamic bool, initial bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	if staticVal {
		return constTrue, false, true
	}
	return constFalse, false, false
}

func stringOverride(staticVal string, fn func() string) (read func() string, dynamic bool, initial string) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	if staticVal == "" {
		return constEmptyString, false, ""
	}
	return func() string { return staticVal }, false, staticVal
}

func float32Override(staticVal float32, fn func() float32) (read func() float32, dynamic bool, initial float32) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() float32 { return staticVal }, false, staticVal
}

func intOverride(staticVal int, fn func() int) (read func() int, dynamic bool, initial int) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() int { return staticVal }, false, staticVal
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if fn != nil {
		m := ui.NewMemo(fn)
		return motion.Reduced(m)
	}
	return motion.Reduced(local)
}

func listSource[T any, V ui.ListValue[T]](v V) (read func() []T, dynamic bool, initial []T) {
	switch x := any(v).(type) {
	case []T:
		return func() []T { return x }, false, x
	case func() []T:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		m := ui.NewMemoFunc(x, nil)
		return m.Get, true, m.Peek()
	case *ui.Signal[[]T]:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[[]T]:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		return x.Get, true, x.Peek()
	case *ui.Async[[]T]:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		return x.Get, true, x.Peek()
	default:
		return func() []T { return nil }, false, nil
	}
}

func cloneEntries(src []Entry) []Entry {
	if src == nil {
		return nil
	}
	return slices.Clone(src)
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

// disabledProbe tracks inherited or caller-chained native Disabled state and
// dynamic native ui.Themed(signal) overrides on a host element through one
// passive child canvas plus a zero-focus synchronous disabled sentinel.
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
		return sentinelDisabledNow(p.host, p.sentinel)
	}
	return p.disabled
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

func attachDisabledProbe(host ui.Element, withSignal bool, ownDisabled func() bool, onChange func(bool)) *disabledProbe {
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
	probeBox, ok := tryMountPassiveCanvas(host, probeOverlayStyle)
	if !ok {
		return p
	}
	p.sentinel = mountDisabledSentinel(host)
	p.host = host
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
		var wantTheme *ui.Theme
		if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
			cp := *nt
			wantTheme = &cp
		}
		p.sampleTheme(wantTheme, c.Post)

		d := painter.Disabled() && (ownDisabled == nil || !ui.Untrack(ownDisabled))
		if d == p.disabled {
			return
		}
		p.disabled = d
		if p.disSig == nil && onChange == nil {
			return
		}
		if !p.disPostPending {
			p.disPostPending = true
			c.Post(func() {
				p.disPostPending = false
				if !p.alive {
					return
				}
				cur := p.disabled
				if p.disSig != nil && p.disSig.Peek() != cur {
					p.disSig.Set(cur)
				}
				if onChange != nil {
					onChange(cur)
				}
			})
		}
	})
	return p
}

func (p *disabledProbe) sampleTheme(wantTheme *ui.Theme, post func(func())) {
	prevTheme := p.overrideTheme.Peek()
	themeChanged := (wantTheme == nil) != (prevTheme == nil) || (wantTheme != nil && prevTheme != nil && *wantTheme != *prevTheme)
	if p.themePostPending {
		p.pendingTheme = wantTheme
	} else if themeChanged {
		p.pendingTheme = wantTheme
		p.themePostPending = true
		post(func() {
			p.themePostPending = false
			if !p.alive {
				return
			}
			next := p.pendingTheme
			cur := p.overrideTheme.Peek()
			if (next == nil) == (cur == nil) && (next == nil || *next == *cur) {
				return
			}
			p.overrideTheme.Set(next)
		})
	}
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
	if p.disSig != nil {
		return p.disSig.Peek()
	}
	return p.disabled
}

type scopedTokensReader struct {
	base     ui.Reader[*theme.Tokens]
	override *ui.Signal[*ui.Theme]
}

// Get reads the nearest theme tokens and tracks dependencies.
func (r scopedTokensReader) Get() *theme.Tokens {
	base := r.base.Get()
	if ov := r.override.Get(); ov != nil {
		return theme.TokensPtrFor(ov)
	}
	return base
}

// Peek reads the nearest theme tokens without subscribing.
func (r scopedTokensReader) Peek() *theme.Tokens {
	base := r.base.Peek()
	if ov := r.override.Peek(); ov != nil {
		return theme.TokensPtrFor(ov)
	}
	return base
}

// Tokens returns the token reader for this subtree.
func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.overrideTheme == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

func readElementRTL(c *ui.Context, el ui.Element) bool {
	dir := ui.Untrack(c.Direction)
	if el.Valid() {
		el.Children(func() {
			dir = ui.Untrack(c.Direction)
		})
	}
	return dir == ui.RightToLeft
}

func watchElementRTL(c *ui.Context, el ui.Element) ui.Reader[bool] {
	initRTL := readElementRTL(c, el)
	sig := ui.NewSignal(initRTL).OwnedWrite()
	alive := true
	ui.OnCleanup(func() { alive = false })
	ui.Watch(func() ui.Direction {
		_ = c.Direction()
		if !el.Valid() {
			return ui.LeftToRight
		}
		dir := ui.Untrack(c.Direction)
		el.Children(func() {
			dir = ui.Untrack(c.Direction)
		})
		return dir
	}, func(next, _ ui.Direction) {
		if alive {
			sig.Set(next == ui.RightToLeft)
		}
	})
	return sig
}

// attachSelfReleaseGuard suppresses stale or cross-element primary-button click
// releases when an ancestor or target becomes disabled between press and release
// without waiting for an intermediate frame, or when a secondary button steals
// pointer capture from a sibling control before primary release.
// Keyboard and assistive-technology activations are never blocked by prior
// pointer cancellations or off-element releases.
func attachSelfReleaseGuard(el ui.Element, probe *disabledProbe) (consumeBlocked func() bool) {
	if !el.Valid() {
		return func() bool { return false }
	}
	c := ui.Current()
	sentinel := mountDisabledSentinel(el)
	var pressedPrimary bool
	var blocked bool
	var clearSeq uint64
	alive := true
	ui.OnCleanup(func() { alive = false })
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			clearSeq++
			if ev.Button == 0 {
				pressedPrimary = true
				blocked = false
			} else {
				pressedPrimary = false
				blocked = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				pressedPrimary = false
				return
			}
			hadPress := pressedPrimary
			pressedPrimary = false
			if !hadPress || (probe != nil && probe.DisabledNow()) || sentinelDisabledNow(el, sentinel) {
				blocked = true
				clearSeq++
				seq := clearSeq
				c.Post(func() {
					if alive && clearSeq == seq {
						blocked = false
					}
				})
			}
		case ui.PointerCancel:
			clearSeq++
			pressedPrimary = false
			blocked = false
		}
	})
	el.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown {
			clearSeq++
			blocked = false
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		clearSeq++
		blocked = false
		return false
	})
	return func() bool {
		if blocked {
			blocked = false
			return true
		}
		return (probe != nil && probe.DisabledNow()) || sentinelDisabledNow(el, sentinel)
	}
}

func styleFloatingCard(panel ui.Element, tokens ui.Reader[*theme.Tokens], compact bool) {
	panel.MaterialFunc(func() ui.Material {
		return tokens.Get().FloatingMaterial()
	})
	panel.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		attrs := []s.Attr{tok.FloatingStyle()}
		if compact && !tok.Traits.SuppressShadows {
			attrs = append(attrs, tok.Shadow.Card.Attr())
		}
		if tok.HighContrast && !tok.Traits.StrokeElevation {
			attrs = append(attrs, s.BorderColor(tok.Border.Control))
		}
		return s.Of(attrs...)
	}))
}
