package imageviewer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// OptionsValue is what Viewer accepts: a static Options value, or a function,
// signal, memo, or async value yielding Options.
type OptionsValue interface {
	Options |
		func() Options |
		*ui.Signal[Options] |
		*ui.Memo[Options] |
		*ui.Async[Options]
}

// ItemValue is what Thumbnail accepts for its item: a static Item value, or a
// function, signal, memo, or async value yielding Item.
type ItemValue interface {
	Item |
		func() Item |
		*ui.Signal[Item] |
		*ui.Memo[Item] |
		*ui.Async[Item]
}

// ThumbnailOptionsValue is what Thumbnail accepts: a static ThumbnailOptions
// value, or a function, signal, memo, or async value yielding ThumbnailOptions.
type ThumbnailOptionsValue interface {
	ThumbnailOptions |
		func() ThumbnailOptions |
		*ui.Signal[ThumbnailOptions] |
		*ui.Memo[ThumbnailOptions] |
		*ui.Async[ThumbnailOptions]
}

// Media backing and the over-image badge use dark roles in light windows.
var (
	darkMediaTokens         = theme.Resolve(theme.AppearanceDark, false)
	darkMediaContrastTokens = theme.Resolve(theme.AppearanceDark, true)
)

func mediaTokens(window *theme.Tokens) *theme.Tokens {
	if window == nil {
		return darkMediaTokens
	}
	if window.Mode != theme.AppearanceLight {
		return window
	}
	if window.HighContrast {
		return darkMediaContrastTokens
	}
	return darkMediaTokens
}

func toCoreRect(r ui.Rect) imagecore.Rect {
	return imagecore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func styleViewerFloating(panel ui.Element, tokReader ui.Reader[*theme.Tokens]) ui.Element {
	panel.Style(s.Dynamic(func() s.Attr {
		t := tokReader.Get()
		if t.HighContrast && !t.Traits.StrokeElevation {
			return s.Of(t.FloatingStyle(), s.BorderColor(t.Border.Control))
		}
		return t.FloatingStyle()
	})).MaterialFunc(func() ui.Material {
		return tokReader.Get().FloatingMaterial()
	})
	return panel
}

// disabledProbe tracks inherited or caller-chained native Disabled state and
// dynamic native ui.Themed(signal) overrides through one passive child canvas
// without touching host Draw slots or focus.
type disabledProbe struct {
	host             ui.Element
	ownDisabled      func() bool
	disabled         bool
	painted          bool
	disSig           *ui.Signal[bool]
	baseTokens       ui.Reader[*theme.Tokens]
	overrideTheme    *ui.Signal[*ui.Theme]
	probeBox         ui.Element
	disSentinel      ui.Element
	alive            bool
	themePostPending bool
	pendingHasTheme  bool
	pendingTheme     ui.Theme
	disPostPending   bool
	pendingDis       bool
}

func attachDisabledProbe(
	host ui.Element,
	withSignal bool,
	ownDisabled func() bool,
	onSyncDisabled func(bool),
	onPostDisabled func(bool),
	onPaint func(p *ui.Painter, r ui.Rect),
) *disabledProbe {
	c := ui.Current()
	p := &disabledProbe{
		host:          host,
		ownDisabled:   ownDisabled,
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
	p.disSentinel = paintutil.DisabledProbe(host)
	probeBox, ok := paintutil.PassiveCanvas(host, paintutil.ProbeStyle)
	if !ok {
		return p
	}
	p.probeBox = probeBox
	scheduleThemePost := func(has bool, th ui.Theme) {
		p.pendingHasTheme = has
		p.pendingTheme = th
		if p.themePostPending {
			return
		}
		p.themePostPending = true
		c.Post(func() {
			p.themePostPending = false
			if !p.alive {
				return
			}
			if p.pendingHasTheme {
				cp := p.pendingTheme
				if prev := p.overrideTheme.Peek(); prev == nil || *prev != cp {
					p.overrideTheme.Set(&cp)
				}
			} else if p.overrideTheme.Peek() != nil {
				p.overrideTheme.Set(nil)
			}
		})
	}
	scheduleDisabledPost := func(d bool) {
		p.pendingDis = d
		if p.disPostPending {
			return
		}
		p.disPostPending = true
		c.Post(func() {
			p.disPostPending = false
			if !p.alive {
				return
			}
			cur := p.pendingDis
			if p.disSig != nil && p.disSig.Peek() != cur {
				p.disSig.Set(cur)
			}
			if onPostDisabled != nil {
				onPostDisabled(cur)
			}
		})
	}
	probeBox.Draw(func(painter *ui.Painter, r ui.Rect) {
		if !p.alive {
			return
		}
		p.painted = true
		var nt *ui.Theme
		if probeBox.Valid() {
			probeBox.Children(func() {
				nt = ui.Untrack(c.Theme)
			})
		}
		baseTok := p.baseTokens.Peek()
		if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
			if prev := p.overrideTheme.Peek(); prev == nil || *prev != *nt {
				scheduleThemePost(true, *nt)
			}
		} else if p.overrideTheme.Peek() != nil || p.pendingHasTheme {
			scheduleThemePost(false, ui.Theme{})
		}

		d := painter.Disabled() && (ownDisabled == nil || !ui.Untrack(ownDisabled))
		if d != p.disabled {
			p.disabled = d
			if onSyncDisabled != nil {
				onSyncDisabled(d)
			}
			if p.disSig != nil || onPostDisabled != nil {
				scheduleDisabledPost(d)
			}
		}
		if onPaint != nil {
			onPaint(painter, r)
		}
	})
	return p
}

// DisabledNow reports inherited or caller-chained native Disabled synchronously
// without modifying focus or waiting for the next paint pass.
func (p *disabledProbe) DisabledNow() bool {
	if p == nil {
		return false
	}
	if p.disabled {
		return true
	}
	if !paintutil.DisabledNow(p.host, p.disSentinel) {
		return false
	}
	return p.ownDisabled == nil || !ui.Untrack(p.ownDisabled)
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
