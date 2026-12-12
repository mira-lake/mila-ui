package filter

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

func uint64Override(staticVal uint64, fn func() uint64) (read func() uint64, dynamic bool, initial uint64) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() uint64 { return staticVal }, false, staticVal
}

func menuStyleOverride(staticVal MenuStyle, fn func() MenuStyle) (read func() MenuStyle, dynamic bool, initial MenuStyle) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() MenuStyle { return staticVal }, false, staticVal
}

func labelsOverride(staticVal Labels, fn func() Labels) (read func() Labels, dynamic bool, initial Labels) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() Labels { return staticVal }, false, staticVal
}

func onChangeOverride(staticVal func([]Condition), fn func() func([]Condition)) (read func() func([]Condition), dynamic bool) {
	if fn != nil {
		return fn, true
	}
	return func() func([]Condition) { return staticVal }, false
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

func cloneConditions(src []Condition) []Condition {
	if src == nil {
		return nil
	}
	out := make([]Condition, len(src))
	for i, v := range src {
		v.Values = slices.Clone(v.Values)
		out[i] = v
	}
	return out
}

func cloneFields(src []Field) []Field {
	if src == nil {
		return nil
	}
	out := make([]Field, len(src))
	for i, f := range src {
		f.Operators = slices.Clone(f.Operators)
		f.Options = slices.Clone(f.Options)
		out[i] = f
	}
	return out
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
		if (p.disSig != nil || onChange != nil) && !p.disPostPending {
			p.disPostPending = true
			c.Post(func() {
				p.disPostPending = false
				if !p.alive {
					return
				}
				cur := p.disabled
				if p.disSig != nil {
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

// Tokens returns the token reader for this subtree.
func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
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

// attachSelfReleaseGuard tracks matching primary-button press ownership,
// secondary-button capture hijacks, off-element/cancelled releases, focus loss,
// and synchronous ancestor disablement without modifying el.Disabled or
// suppressing keyboard/assistive activation.
func attachSelfReleaseGuard(el ui.Element, probe *disabledProbe) func() bool {
	if !el.Valid() {
		return constFalse
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	disSentinel := mountDisabledSentinel(el)
	var armed, hadFocus, blocked bool
	var blockSeq uint64
	el.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown || ev.Kind == ui.InputKeyUp {
			armed = false
			hadFocus = false
			blocked = false
			blockSeq++
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		armed = false
		hadFocus = false
		blocked = false
		blockSeq++
		return false
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			blocked = false
			blockSeq++
			if ev.Button == 0 {
				disabledNow := sentinelDisabledNow(el, disSentinel) || (probe != nil && probe.DisabledNow())
				armed = !disabledNow
				hadFocus = ui.Untrack(el.Focused)
			} else {
				armed = false
				hadFocus = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				armed = false
				hadFocus = false
				return
			}
			wasArmed := armed
			lostFocus := hadFocus && !ui.Untrack(el.Focused)
			armed = false
			hadFocus = false
			disabledNow := sentinelDisabledNow(el, disSentinel) || (probe != nil && probe.DisabledNow())
			if !wasArmed || lostFocus || disabledNow {
				blocked = true
				blockSeq++
				seq := blockSeq
				c.Post(func() {
					if alive && blockSeq == seq {
						blocked = false
					}
				})
			} else {
				blocked = false
			}
		case ui.PointerCancel:
			armed = false
			hadFocus = false
			blocked = false
			blockSeq++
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
