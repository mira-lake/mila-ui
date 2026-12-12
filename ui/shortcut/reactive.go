package shortcut

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// disabledProbe tracks inherited or caller-chained native Disabled state and
// dynamic native ui.Themed(signal) overrides on a host element through one
// passive child canvas without occupying host Draw or DrawOver slots.
type disabledProbe struct {
	sentinel      ui.Element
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
		if onChange != nil {
			// The recorder and conflict controls can keep focus on a sibling.
			// A singular disabled pose reports ancestor state before paint.
			p.sentinel = ui.Box().Style(s.Position(s.Absolute), s.Size(0, 0), s.Disabled(s.Skew(45, 45))).
				PassThrough(true).IgnoreInput(true).AccessHidden(true)
		}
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
	var pending, notify bool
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
		if disabled := painter.Disabled(); disabled != p.disabled {
			p.disabled = disabled
			notify = onChange != nil && (shouldPost == nil || shouldPost(disabled))
		}
		if pending || (!notify && nextTheme == current && (p.disSig == nil || p.disabled == p.disSig.Peek())) {
			return
		}
		pending = true
		c.Post(func() {
			pending = false
			if !p.alive {
				return
			}
			p.overrideTheme.Set(nextTheme)
			if p.disSig != nil {
				p.disSig.Set(p.disabled)
			}
			if notify {
				notify = false
				onChange(p.disabled, true)
			}
		})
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
	if p.sentinel.Valid() {
		_, _, ok := p.sentinel.WindowToLocal(0, 0)
		return !ok
	}
	return p.disabled
}

// attachSelfReleaseGuard rejects clicks after capture moved to another
// button or an ancestor disabled the control during the press.
func attachSelfReleaseGuard(el ui.Element, probe *disabledProbe) func() bool {
	if !el.Valid() {
		return readers.False
	}
	c := ui.Current()
	var primaryDown, hadFocus, blocked bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			primaryDown = ev.Button == 0
			hadFocus = primaryDown && ui.Untrack(el.Focused)
			blocked = false
		case ui.PointerRelease:
			blocked = ev.Button == 0 && (!primaryDown || hadFocus && !ui.Untrack(el.Focused) || probe.Peek())
			primaryDown, hadFocus = false, false
			if blocked {
				c.Post(func() { blocked = false })
			}
		case ui.PointerCancel:
			primaryDown, hadFocus, blocked = false, false, false
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		blocked = false
		return false
	})
	return func() bool {
		wasBlocked := blocked
		blocked = false
		return wasBlocked
	}
}
