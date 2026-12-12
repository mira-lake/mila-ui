package taskcard

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// hostProbe observes effective ancestor/host disabled state and dynamic
// ui.Themed subtree overrides without mutating signals during paint.
type hostProbe struct {
	c            *ui.Context
	alive        bool
	palette      paintutil.ScopedTokens
	disPulse     *ui.Signal[uint64]
	syncDisProbe ui.Element

	pending     bool
	postGen     uint64
	latestDis   bool
	wasDisabled bool
	latestHasOv bool
	latestOv    ui.Theme
}

func attachHostProbe(c *ui.Context, host ui.Element, readOwnDisabled func() bool) *hostProbe {
	tokensBase := theme.TokensOf()
	initOv := paintutil.InitialThemeOverride(tokensBase.Peek())
	overrideSig := ui.NewSignal[*ui.Theme](initOv).OwnedWrite()
	return attachHostProbeWithOverride(c, host, readOwnDisabled, tokensBase, overrideSig)
}

func attachHostProbeWithOverride(
	c *ui.Context,
	host ui.Element,
	readOwnDisabled func() bool,
	tokensBase ui.Reader[*theme.Tokens],
	overrideSig *ui.Signal[*ui.Theme],
) *hostProbe {
	initDis := false
	if readOwnDisabled != nil {
		initDis = ui.Untrack(readOwnDisabled)
	}
	p := &hostProbe{
		c:           c,
		alive:       true,
		palette:     paintutil.ScopedTokens{Base: tokensBase, Override: overrideSig},
		disPulse:    ui.NewSignal[uint64](0).OwnedWrite(),
		latestDis:   initDis,
		wasDisabled: initDis,
	}
	if curOv := overrideSig.Peek(); curOv != nil {
		p.latestHasOv = true
		p.latestOv = *curOv
	}
	ui.OnCleanup(func() {
		p.alive = false
		p.postGen++
	})

	host.Children(func() {
		probe := ui.Box().Style(
			s.Position(s.Absolute),
			s.Left(0),
			s.Top(0),
			s.Width(1),
			s.Height(1),
			s.Disabled(s.Skew(45, 45)),
		).IgnoreInput(true).AccessHidden(true)
		p.syncDisProbe = probe
		probe.Draw(func(pt *ui.Painter, _ ui.Rect) {
			dis := pt.Disabled()
			var pth *ui.Theme
			if probe.Valid() {
				probe.Children(func() {
					pth = ui.Untrack(c.Theme)
				})
			}
			if pth == nil {
				pth = pt.Theme()
			}
			var hasOv bool
			var ov ui.Theme
			if pth != nil {
				base := tokensBase.Peek()
				if !paintutil.MatchesNativeTheme(pth, base) {
					hasOv = true
					ov = *pth
				}
			}
			p.recordSample(dis, hasOv, ov)
		})
	})

	if readOwnDisabled != nil {
		// readOwnDisabled must be backed by a reactive Memo/Signal when passed.
		ui.Watch(readOwnDisabled, func(own, _ bool) {
			if p.alive && own != p.latestDis {
				p.latestDis = own
				p.disPulse.Set(p.disPulse.Peek() + 1)
			}
		})
	}
	return p
}

func (p *hostProbe) recordSample(dis bool, hasOv bool, ov ui.Theme) {
	if !p.alive {
		return
	}
	p.latestDis = dis
	p.latestHasOv = hasOv
	if hasOv {
		p.latestOv = ov
	} else {
		p.latestOv = ui.Theme{}
	}

	committedOv := p.palette.Override.Peek()
	ovMatches := (!hasOv && committedOv == nil) || (hasOv && committedOv != nil && *committedOv == ov)
	// Never wake a post-paint frame solely on false->true ancestor disable:
	// paint-time p.Disabled() and zero-frame SyncDisabled() already reflect it.
	// Wake on theme override changes or true->false re-enable after a committed disable.
	needsReenableWake := p.wasDisabled && !dis
	if ovMatches && !needsReenableWake {
		if dis {
			p.wasDisabled = true
		}
		if p.pending {
			p.pending = false
			p.postGen++
		}
		return
	}
	if p.pending {
		return
	}
	p.pending = true
	p.postGen++
	gen := p.postGen
	p.c.Post(func() {
		if !p.alive || gen != p.postGen {
			return
		}
		p.pending = false
		if p.latestDis {
			p.wasDisabled = true
		} else if p.wasDisabled {
			p.wasDisabled = false
			p.disPulse.Set(p.disPulse.Peek() + 1)
		}
		curOv := p.palette.Override.Peek()
		if p.latestHasOv {
			if curOv == nil || *curOv != p.latestOv {
				cp := p.latestOv
				p.palette.Override.Set(&cp)
			}
		} else if curOv != nil {
			p.palette.Override.Set(nil)
		}
	})
}

// SyncDisabled checks the current disabled state of the host and its ancestors.
func (p *hostProbe) SyncDisabled() bool {
	if p == nil {
		return false
	}
	if p.syncDisProbe.Valid() {
		_, _, ok := p.syncDisProbe.WindowToLocal(0, 0)
		return !ok
	}
	return p.latestDis
}

// Disabled returns the disabled state observed by the host.
func (p *hostProbe) Disabled() ui.Reader[bool] {
	return readers.Pair[bool]{
		Read: func() bool {
			_ = p.disPulse.Get()
			return p.SyncDisabled()
		},
		Sample: func() bool {
			return p.SyncDisabled()
		},
	}
}

func sanitizePositive(v, fallback float32) float32 {
	if v <= 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return fallback
	}
	return v
}
