package filter

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func onChangeOverride(staticVal func([]Condition), fn func() func([]Condition)) (read func() func([]Condition), dynamic bool) {
	if fn != nil {
		return fn, true
	}
	return func() func([]Condition) { return staticVal }, false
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

// Tokens returns the token reader for this subtree.
func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return paintutil.ScopedTokens{Base: p.baseTokens, Override: p.overrideTheme}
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

// attachSelfReleaseGuard tracks matching primary-button press ownership,
// secondary-button capture hijacks, off-element/cancelled releases, focus loss,
// and synchronous ancestor disablement without modifying el.Disabled or
// suppressing keyboard/assistive activation.
func attachSelfReleaseGuard(el ui.Element, probe *disabledProbe) func() bool {
	if !el.Valid() {
		return readers.False
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	disSentinel := paintutil.DisabledProbe(el)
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
				disabledNow := paintutil.DisabledNow(el, disSentinel) || (probe != nil && probe.DisabledNow())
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
			disabledNow := paintutil.DisabledNow(el, disSentinel) || (probe != nil && probe.DisabledNow())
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
