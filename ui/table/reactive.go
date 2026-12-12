package table

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// disabledProbe tracks inherited or caller-chained native Disabled state and
// dynamic native ui.Themed(signal) overrides on a host element through one
// passive child canvas without touching host Draw or DrawOver slots.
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

// DisabledNow checks the current disabled state before dispatch.
func (p *disabledProbe) DisabledNow() bool {
	if p == nil {
		return false
	}
	if p.sentinel.Valid() {
		return paintutil.DisabledNow(p.host, p.sentinel)
	}
	return p.disabled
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
	probeBox, ok := paintutil.PassiveCanvas(host, paintutil.ProbeStyle)
	if !ok {
		return p
	}
	p.sentinel = paintutil.DisabledProbe(host)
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
		prevTheme := p.overrideTheme.Peek()
		themeChanged := (wantTheme == nil) != (prevTheme == nil) || (wantTheme != nil && prevTheme != nil && *wantTheme != *prevTheme)
		if themeChanged {
			p.pendingTheme = wantTheme
			if !p.themePostPending {
				p.themePostPending = true
				c.Post(func() {
					p.themePostPending = false
					if p.alive {
						p.overrideTheme.Set(p.pendingTheme)
					}
				})
			}
		}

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

// Tokens returns the token reader for this subtree.
func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return paintutil.ScopedTokens{Base: p.baseTokens, Override: p.overrideTheme}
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

// attachSelfReleaseGuard tracks whether an ancestor disabled el or focus moved
// away between primary PointerPress and PointerRelease without writing el.Disabled.
func attachSelfReleaseGuard(el ui.Element, probe *disabledProbe) func() bool {
	if !el.Valid() {
		return readers.False
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	disSentinel := paintutil.DisabledProbe(el)
	var pointerPressed, hadFocus, blocked, clearPosted bool
	el.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown || ev.Kind == ui.InputKeyUp {
			blocked = false
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		blocked = false
		return false
	})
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
			disabledNow := paintutil.DisabledNow(el, disSentinel) || (probe != nil && probe.DisabledNow())
			if pointerPressed && ((hadFocus && !ui.Untrack(el.Focused)) || disabledNow) {
				blocked = true
				if !clearPosted {
					clearPosted = true
					c.Post(func() {
						clearPosted = false
						if alive {
							blocked = false
						}
					})
				}
			}
			pointerPressed = false
			hadFocus = false
		case ui.PointerCancel:
			pointerPressed = false
			hadFocus = false
			blocked = false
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

func nativeThemeSpace(tok *theme.Tokens, n float32) float32 {
	if tok != nil && tok.Native != nil {
		return tok.Native.Space(n)
	}
	return n * 4
}
