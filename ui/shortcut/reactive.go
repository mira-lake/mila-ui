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
		if changed && (p.disSig != nil || (onChange != nil && (shouldPost == nil || shouldPost(d)))) {
			c.Post(func() {
				if !p.alive {
					return
				}
				if p.disSig != nil {
					p.disSig.Set(d)
				}
				if onChange != nil {
					onChange(d, true)
				}
			})
		}
	})
	return p
}

func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

func (p *disabledProbe) Get() bool {
	if p == nil {
		return false
	}
	if p.disSig != nil {
		return p.disSig.Get()
	}
	return p.disabled
}

func (p *disabledProbe) Peek() bool {
	if p == nil {
		return false
	}
	return p.disabled
}

// attachSelfReleaseGuard tracks whether an ancestor disabled el between
// PointerPress and PointerRelease for internal action controls without writing
// el.Disabled(false).
func attachSelfReleaseGuard(el ui.Element, probe *disabledProbe) func() bool {
	if !el.Valid() {
		return constFalse
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	var pointerPressed, hadFocus, blocked bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pointerPressed = true
				hadFocus = ui.Untrack(el.Focused)
				blocked = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			if pointerPressed && ((hadFocus && !ui.Untrack(el.Focused)) || (probe != nil && probe.disabled)) {
				blocked = true
				c.Post(func() {
					if alive {
						blocked = false
					}
				})
			}
			pointerPressed = false
			hadFocus = false
		case ui.PointerCancel:
			pointerPressed = false
			hadFocus = false
			blocked = false
		}
	})
	return func() bool { return blocked }
}
