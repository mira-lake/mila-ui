package machineview

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func cloneMachines(src []Machine) []Machine {
	if len(src) == 0 {
		return nil
	}
	out := make([]Machine, len(src))
	for i, m := range src {
		m.SummarySegments = slices.Clone(m.SummarySegments)
		if len(m.Services) > 0 {
			svcs := make([]Service, len(m.Services))
			for j, svc := range m.Services {
				svc.Segments = slices.Clone(svc.Segments)
				svcs[j] = svc
			}
			m.Services = svcs
		}
		out[i] = m
	}
	return out
}

func optMachines(static []Machine, fn func() []Machine) (read func() []Machine, dynamic bool, initial []Machine) {
	if fn != nil {
		m := ui.NewMemoFunc(func() []Machine { return cloneMachines(fn()) }, nil)
		return m.Get, true, m.Peek()
	}
	cp := cloneMachines(static)
	return func() []Machine { return cp }, false, cp
}

// hostProbe tracks painted ancestor/caller disabled state and dynamic native
// ui.Themed(signal) overrides on a host container without touching host Draw or
// DrawOver slots, and exposes zero-focus synchronous disabled probing.
type hostProbe struct {
	c             *ui.Context
	probeBox      ui.Element
	syncDisProbe  ui.Element
	mounted       bool
	disabled      bool
	postQueued    bool
	latestDis     bool
	latestHasOv   bool
	latestOv      ui.Theme
	disSig        *ui.Signal[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool
}

func attachHostProbe(host ui.Element) *hostProbe {
	c := ui.Current()
	p := &hostProbe{
		c:             c,
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		disSig:        ui.NewSignal(false).OwnedWrite(),
		alive:         true,
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() {
		p.alive = false
		p.probeBox.Remove()
		p.syncDisProbe.Remove()
	})
	host.Children(func() {
		p.probeBox = ui.Box().
			Style(paintutil.ProbeStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		p.syncDisProbe = ui.Box().
			Style(paintutil.DisabledStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	if !p.probeBox.Valid() {
		return p
	}
	p.mounted = true
	p.probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		if !p.alive {
			return
		}
		var nt *ui.Theme
		if p.probeBox.Valid() {
			p.probeBox.Children(func() {
				nt = ui.Untrack(c.Theme)
			})
		}
		baseTok := p.baseTokens.Peek()
		hasOv := false
		var ovVal ui.Theme
		if nt != nil && !paintutil.MatchesNativeTheme(nt, baseTok) {
			hasOv = true
			ovVal = *nt
		}
		p.recordSample(painter.Disabled(), hasOv, ovVal, c.Post)
	})
	return p
}

// recordSample coalesces in-flight samples (including A -> B -> A reversals)
// into a single post and cancels cleanly on unmount.
func (p *hostProbe) recordSample(d bool, hasOv bool, ovVal ui.Theme, enqueue func(func())) {
	if !p.alive {
		return
	}
	p.disabled = d
	p.latestDis = d
	p.latestHasOv = hasOv
	p.latestOv = ovVal

	curOv := p.overrideTheme.Peek()
	ovDiff := (hasOv != (curOv != nil)) || (hasOv && *curOv != ovVal)
	disDiff := p.disSig != nil && p.disSig.Peek() != d

	if (!ovDiff && !disDiff) || p.postQueued {
		return
	}
	p.postQueued = true
	enqueue(func() {
		p.postQueued = false
		if !p.alive {
			return
		}
		committedOv := p.overrideTheme.Peek()
		if p.latestHasOv {
			if committedOv == nil || *committedOv != p.latestOv {
				cp := p.latestOv
				p.overrideTheme.Set(&cp)
			}
		} else if committedOv != nil {
			p.overrideTheme.Set(nil)
		}
		if p.disSig != nil && p.disSig.Peek() != p.latestDis {
			p.disSig.Set(p.latestDis)
		}
	})
}

// SyncDisabled synchronously reports whether the host element or any ancestor is
// disabled with zero frames and zero focus changes.
func (p *hostProbe) SyncDisabled() bool {
	if p == nil {
		return false
	}
	if p.syncDisProbe.Valid() {
		_, _, ok := p.syncDisProbe.WindowToLocal(0, 0)
		return !ok
	}
	return p.disabled
}

// Tokens returns the token reader for this subtree.
func (p *hostProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return paintutil.ScopedTokens{Base: p.baseTokens, Override: p.overrideTheme}
}

// Get reads the host disabled state and tracks dependencies.
func (p *hostProbe) Get() bool {
	if p == nil {
		return false
	}
	if p.disSig != nil {
		return p.disSig.Get()
	}
	return p.disabled
}
