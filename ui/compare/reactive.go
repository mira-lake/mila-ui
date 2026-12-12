package compare

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// disabledProbe observes inherited or caller-chained native Disabled state and
// dynamic native ui.Themed(signal) overrides on a host element via one passive
// child canvas without occupying host Draw or DrawOver slots.
type disabledProbe struct {
	disabled      bool
	disSig        *ui.Signal[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	probeBox      ui.Element
	alive         bool
}

func attachDisabledProbe(host ui.Element, onPaint func(disabled bool, changed bool)) *disabledProbe {
	c := ui.Current()
	p := &disabledProbe{
		disSig:        ui.NewSignal(false).OwnedWrite(),
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() { p.alive = false })
	var probeBox ui.Element
	host.Children(func() {
		probeBox = ui.Box().
			Style(paintutil.ProbeStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	if !probeBox.Valid() {
		return p
	}
	p.probeBox = probeBox
	probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		if !p.alive {
			return
		}
		// Read the active subtree theme via probeBox's Children scope so
		// window-inactive accent dimming is never mistaken for a subtree
		// ui.Themed(signal) switch.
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
		if onPaint != nil {
			onPaint(d, changed)
		}
		if changed {
			c.Post(func() {
				if p.alive {
					p.disSig.Set(d)
				}
			})
		}
	})
	return p
}

// Repaint requests a repaint of the mounted host.
func (p *disabledProbe) Repaint() {
	if p != nil && p.probeBox.Valid() {
		p.probeBox.Repaint()
	}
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
	return p.disSig.Get()
}

// Peek reads the disabled state without subscribing.
func (p *disabledProbe) Peek() bool {
	if p == nil {
		return false
	}
	return p.disabled
}

type dragVelocityTracker struct {
	samples motion.DragSamples
}

func (v *dragVelocityTracker) reset(at time.Time, x float32) {
	v.clear()
	v.sample(at, x)
}

func (v *dragVelocityTracker) clear() {
	v.samples = motion.DragSamples{}
}

func (v *dragVelocityTracker) sample(at time.Time, x float32) {
	v.samples.Move(at, x)
}

func (v *dragVelocityTracker) velocity(now time.Time) float32 {
	return v.samples.FlingVelocity(now)
}
