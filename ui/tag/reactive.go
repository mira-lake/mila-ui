package tag

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveColorSeed(tok theme.Tokens, c s.Color) s.Color {
	if c.Themed() && tok.Native != nil {
		return tok.Native.Resolve(c)
	}
	return c
}

type hostProbe struct {
	disabled       bool
	paintedVisible bool
	disSig         *ui.Signal[bool]
	baseTokens     ui.Reader[*theme.Tokens]
	overrideTheme  *ui.Signal[*ui.Theme]
	alive          bool
}

func attachHostProbe(host ui.Element, trackDisabled bool) *hostProbe {
	c := ui.Current()
	p := &hostProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if trackDisabled {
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
	probeBox.Draw(func(painter *ui.Painter, r ui.Rect) {
		if !p.alive {
			return
		}
		p.paintedVisible = paintutil.VisibleOverlap(r, painter.Visible())
		var nt *ui.Theme
		if probeBox.Valid() {
			probeBox.Children(func() {
				nt = ui.Untrack(c.Theme)
			})
		}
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
		if trackDisabled {
			d := painter.Disabled()
			if d != p.disabled {
				p.disabled = d
				c.Post(func() {
					if p.alive {
						p.disSig.Set(d)
					}
				})
			}
		}
	})
	return p
}

// Tokens returns the token reader for this subtree.
func (p *hostProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return paintutil.ScopedTokens{Base: p.baseTokens, Override: p.overrideTheme}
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

// PaintedVisible reports whether the last paint intersected the visible area.
func (p *hostProbe) PaintedVisible() bool {
	if p == nil {
		return false
	}
	return p.paintedVisible
}
