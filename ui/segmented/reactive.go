package segmented

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var passiveOverlayStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.ZIndex(10),
)

func segmentOptionsEqual(a, b []SegmentOption) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID ||
			a[i].Label != b[i].Label ||
			a[i].Description != b[i].Description ||
			a[i].Icon != b[i].Icon ||
			a[i].Disabled != b[i].Disabled ||
			a[i].Width != b[i].Width ||
			a[i].MenuOpen != b[i].MenuOpen ||
			a[i].MenuLabel != b[i].MenuLabel ||
			(a[i].RenderMenu == nil) != (b[i].RenderMenu == nil) {
			return false
		}
		// RenderMenu closures are not comparable in Go; treat options carrying
		// a RenderMenu callback as unequal when their upstream memo recomputes
		// so refreshed closures take effect cleanly.
		if a[i].RenderMenu != nil {
			return false
		}
	}
	return true
}

type hostProbe struct {
	disabled      bool
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool
}

// attachOverlayProbe mounts a passive overlay child on host that probes dynamic
// ui.Themed(signal) overrides and painter disabled inheritance without calling
// c.Post on steady frames or clobbering host's Draw/DrawOver slots.
func attachOverlayProbe(
	host ui.Element,
	draw func(p *ui.Painter, r ui.Rect, tok *theme.Tokens),
) (*hostProbe, ui.Element) {
	c := ui.Current()
	p := &hostProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if !host.Valid() {
		return p, ui.Element{}
	}
	ui.OnCleanup(func() { p.alive = false })
	canvas, ok := paintutil.PassiveCanvas(host, passiveOverlayStyle)
	if !ok {
		return p, ui.Element{}
	}
	canvas.Draw(func(painter *ui.Painter, r ui.Rect) {
		if !p.alive {
			return
		}
		var nt *ui.Theme
		if canvas.Valid() {
			canvas.Children(func() {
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
		p.disabled = painter.Disabled()
		tok := paintutil.PaintTokens(baseTok, nt)
		if draw != nil {
			draw(painter, r, tok)
		}
	})
	return p, canvas
}

// Tokens returns the token reader for this subtree.
func (p *hostProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return paintutil.ScopedTokens{Base: p.baseTokens, Override: p.overrideTheme}
}

// DisabledPeek reads the disabled flag without subscribing.
func (p *hostProbe) DisabledPeek() bool {
	if p == nil {
		return false
	}
	return p.disabled
}

func (p *hostProbe) setDisabled(d bool) {
	if p != nil {
		p.disabled = d
	}
}

func snapAnimated(a *ui.Animated, v float32) {
	if a == nil {
		return
	}
	a.Jump(v)
	a.Stop()
}
