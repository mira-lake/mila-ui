package messagenav

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func cloneEntries(src []Entry) []Entry {
	if src == nil {
		return nil
	}
	return slices.Clone(src)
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

// Tokens returns the token reader for this subtree.
func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.overrideTheme == nil {
		return theme.TokensOf()
	}
	return paintutil.ScopedTokens{Base: p.baseTokens, Override: p.overrideTheme}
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
	sentinel := paintutil.DisabledProbe(el)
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
			if !hadPress || (probe != nil && probe.DisabledNow()) || paintutil.DisabledNow(el, sentinel) {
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
		return (probe != nil && probe.DisabledNow()) || paintutil.DisabledNow(el, sentinel)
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
