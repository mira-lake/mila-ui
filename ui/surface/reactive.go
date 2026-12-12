package surface

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	passiveOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(10),
	)
	disabledProbeStyle = s.Of(
		s.Position(s.Absolute), s.Size(0, 0), s.Disabled(s.Skew(45, 45)),
	)
)

// hostProbe samples disabled state and subtree themes without occupying
// the host's Draw or DrawOver slots. Overlay owners also need a synchronous
// disabled check because input can arrive before the next paint.
type hostProbe struct {
	sentinel      ui.Element
	disabled      bool
	disSig        *ui.Signal[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool
}

func attachHostProbe(host ui.Element, trackDisabled bool) *hostProbe {
	c := ui.Current()
	p := &hostProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if trackDisabled {
		p.sentinel, _ = paintutil.PassiveCanvas(host, disabledProbeStyle)
		p.disSig = ui.NewSignal(p.SyncDisabled()).OwnedWrite()
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() { p.alive = false })
	probeBox, ok := paintutil.PassiveCanvas(host, paintutil.ProbeStyle)
	if !ok {
		return p
	}
	var pending bool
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
		p.disabled = painter.Disabled()
		if pending || (nextTheme == current && (!trackDisabled || p.disabled == p.disSig.Peek())) {
			return
		}
		pending = true
		c.Post(func() {
			pending = false
			if !p.alive {
				return
			}
			p.overrideTheme.Set(nextTheme)
			if trackDisabled {
				p.disSig.Set(p.disabled)
			}
		})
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

// A disabled ancestor makes the passive child's transform singular even
// before painting. Reading it leaves the current keyboard focus untouched.
func disabledNow(sentinel ui.Element, fallback func() bool) bool {
	if sentinel.Valid() {
		_, _, ok := sentinel.WindowToLocal(0, 0)
		return !ok
	}
	return fallback != nil && fallback()
}

// SyncDisabled checks the current disabled state of the host and its ancestors.
func (p *hostProbe) SyncDisabled() bool {
	return disabledNow(p.sentinel, p.DisabledPeek)
}

type releaseGuard struct {
	blocked bool
}

// Capture can move to another button without canceling the original press.
// Only veto the corresponding pointer click, leaving keyboard activation and
// legitimate programmatic focus changes independent.
func attachReleaseGuard(el ui.Element, knownDisabled func() bool) *releaseGuard {
	g := &releaseGuard{}
	if !el.Valid() {
		return g
	}
	c := ui.Current()
	sentinel, _ := paintutil.PassiveCanvas(el, disabledProbeStyle)
	var primaryDown bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			primaryDown = ev.Button == 0
			g.blocked = false
		case ui.PointerRelease:
			g.blocked = ev.Button == 0 && (!primaryDown || disabledNow(sentinel, knownDisabled))
			primaryDown = false
			if g.blocked {
				c.Post(func() { g.blocked = false })
			}
		case ui.PointerCancel:
			primaryDown, g.blocked = false, false
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		g.blocked = false
		return false
	})
	return g
}

func (g *releaseGuard) consumeBlocked() bool {
	blocked := g.blocked
	g.blocked = false
	return blocked
}

type combinedDisabledReader struct {
	readSync func() bool
	probe    *hostProbe
}

// Get reads the combined disabled state and tracks dependencies.
func (r combinedDisabledReader) Get() bool {
	syncDis := r.readSync != nil && r.readSync()
	probeDis := r.probe != nil && r.probe.Disabled()
	return syncDis || probeDis
}

// Peek reads the combined disabled state without subscribing.
func (r combinedDisabledReader) Peek() bool {
	syncDis := r.readSync != nil && ui.Untrack(r.readSync)
	probeDis := r.probe != nil && r.probe.SyncDisabled()
	return syncDis || probeDis
}
