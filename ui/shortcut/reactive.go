package shortcut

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

func constEmptyString() string { return "" }
func constFalse() bool         { return false }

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

func stringSource[S ui.StringValue](v S) (read func() string, dynamic bool, initial string) {
	switch x := any(v).(type) {
	case string:
		if x == "" {
			return constEmptyString, false, ""
		}
		return func() string { return x }, false, x
	case func() string:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x, true, ui.Untrack(x)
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
	default:
		val := reflect.ValueOf(v).String()
		if val == "" {
			return constEmptyString, false, ""
		}
		return func() string { return val }, false, val
	}
}

func chordSource[V ChordSource](v V) (read func() Chord, dynamic bool, initial Chord) {
	switch x := any(v).(type) {
	case Chord:
		return func() Chord { return x }, false, x
	case func() Chord:
		if x == nil {
			return func() Chord { return Chord{} }, false, Chord{}
		}
		return x, true, ui.Untrack(x)
	case *ui.Signal[Chord]:
		if x == nil {
			return func() Chord { return Chord{} }, false, Chord{}
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[Chord]:
		if x == nil {
			return func() Chord { return Chord{} }, false, Chord{}
		}
		return x.Get, true, x.Peek()
	case *ui.Async[Chord]:
		if x == nil {
			return func() Chord { return Chord{} }, false, Chord{}
		}
		return x.Get, true, x.Peek()
	default:
		return func() Chord { return Chord{} }, false, Chord{}
	}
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
	sentinel      ui.Element
	disabled      bool
	disSig        *ui.Signal[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool
}

func attachDisabledProbe(host ui.Element, withSignal bool, shouldPost func(disabled bool) bool, onChange func(disabled bool, changed bool)) *disabledProbe {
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
		if onChange != nil {
			// The recorder and conflict controls can keep focus on a sibling.
			// A singular disabled pose reports ancestor state before paint.
			p.sentinel = ui.Box().Style(s.Position(s.Absolute), s.Size(0, 0), s.Disabled(s.Skew(45, 45))).
				PassThrough(true).IgnoreInput(true).AccessHidden(true)
		}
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
	var pending, notify bool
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
		if disabled := painter.Disabled(); disabled != p.disabled {
			p.disabled = disabled
			notify = onChange != nil && (shouldPost == nil || shouldPost(disabled))
		}
		if pending || (!notify && nextTheme == current && (p.disSig == nil || p.disabled == p.disSig.Peek())) {
			return
		}
		pending = true
		c.Post(func() {
			pending = false
			if !p.alive {
				return
			}
			p.overrideTheme.Set(nextTheme)
			if p.disSig != nil {
				p.disSig.Set(p.disabled)
			}
			if notify {
				notify = false
				onChange(p.disabled, true)
			}
		})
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
	return p.disabled
}

// Peek reads the disabled state without subscribing.
func (p *disabledProbe) Peek() bool {
	if p == nil {
		return false
	}
	if p.sentinel.Valid() {
		_, _, ok := p.sentinel.WindowToLocal(0, 0)
		return !ok
	}
	return p.disabled
}

// attachSelfReleaseGuard rejects clicks after capture moved to another
// button or an ancestor disabled the control during the press.
func attachSelfReleaseGuard(el ui.Element, probe *disabledProbe) func() bool {
	if !el.Valid() {
		return constFalse
	}
	c := ui.Current()
	var primaryDown, hadFocus, blocked bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			primaryDown = ev.Button == 0
			hadFocus = primaryDown && ui.Untrack(el.Focused)
			blocked = false
		case ui.PointerRelease:
			blocked = ev.Button == 0 && (!primaryDown || hadFocus && !ui.Untrack(el.Focused) || probe.Peek())
			primaryDown, hadFocus = false, false
			if blocked {
				c.Post(func() { blocked = false })
			}
		case ui.PointerCancel:
			primaryDown, hadFocus, blocked = false, false, false
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		blocked = false
		return false
	})
	return func() bool {
		wasBlocked := blocked
		blocked = false
		return wasBlocked
	}
}
