package imageviewer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/ui/motion"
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

var (
	probeOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
	disabledSentinelStyle = s.Of(
		s.Position(s.Absolute),
		s.Left(0),
		s.Top(0),
		s.Width(0),
		s.Height(0),
		s.Disabled(s.Pose(s.Transform{SkewX: 45, SkewY: 45})),
	)
	ownerAnchorStyle = s.Of(
		s.Position(s.Absolute),
		s.Left(0),
		s.Top(0),
		s.Width(1),
		s.Height(1),
	)
	absoluteFillStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
	)
)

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

func viewerOptionsSource[V OptionsValue](v V) (read func() Options, dynamic bool, initial Options) {
	switch x := any(v).(type) {
	case Options:
		return func() Options { return x }, false, x
	case func() Options:
		if x == nil {
			return func() Options { return Options{} }, false, Options{}
		}
		m := ui.NewMemoFunc(x, nil)
		return m.Get, true, m.Peek()
	case *ui.Signal[Options]:
		if x == nil {
			return func() Options { return Options{} }, false, Options{}
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[Options]:
		if x == nil {
			return func() Options { return Options{} }, false, Options{}
		}
		return x.Get, true, x.Peek()
	case *ui.Async[Options]:
		if x == nil {
			return func() Options { return Options{} }, false, Options{}
		}
		return x.Get, true, x.Peek()
	default:
		return func() Options { return Options{} }, false, Options{}
	}
}

func itemSource[I ItemValue](v I) (read func() Item, dynamic bool, initial Item) {
	switch x := any(v).(type) {
	case Item:
		return func() Item { return x }, false, x
	case func() Item:
		if x == nil {
			return func() Item { return Item{} }, false, Item{}
		}
		m := ui.NewMemo(x)
		return m.Get, true, m.Peek()
	case *ui.Signal[Item]:
		if x == nil {
			return func() Item { return Item{} }, false, Item{}
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[Item]:
		if x == nil {
			return func() Item { return Item{} }, false, Item{}
		}
		return x.Get, true, x.Peek()
	case *ui.Async[Item]:
		if x == nil {
			return func() Item { return Item{} }, false, Item{}
		}
		return x.Get, true, x.Peek()
	default:
		return func() Item { return Item{} }, false, Item{}
	}
}

func thumbOptionsSource[V ThumbnailOptionsValue](v V) (read func() ThumbnailOptions, dynamic bool, initial ThumbnailOptions) {
	switch x := any(v).(type) {
	case ThumbnailOptions:
		return func() ThumbnailOptions { return x }, false, x
	case func() ThumbnailOptions:
		if x == nil {
			return func() ThumbnailOptions { return ThumbnailOptions{} }, false, ThumbnailOptions{}
		}
		m := ui.NewMemoFunc(x, nil)
		return m.Get, true, m.Peek()
	case *ui.Signal[ThumbnailOptions]:
		if x == nil {
			return func() ThumbnailOptions { return ThumbnailOptions{} }, false, ThumbnailOptions{}
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[ThumbnailOptions]:
		if x == nil {
			return func() ThumbnailOptions { return ThumbnailOptions{} }, false, ThumbnailOptions{}
		}
		return x.Get, true, x.Peek()
	case *ui.Async[ThumbnailOptions]:
		if x == nil {
			return func() ThumbnailOptions { return ThumbnailOptions{} }, false, ThumbnailOptions{}
		}
		return x.Get, true, x.Peek()
	default:
		return func() ThumbnailOptions { return ThumbnailOptions{} }, false, ThumbnailOptions{}
	}
}

func combineReduce(optsDyn bool, initReduced bool, readReduced func() bool) ui.Reader[bool] {
	if !optsDyn {
		return motion.Reduced(initReduced)
	}
	sysReduced := motion.Reduced(false)
	return ui.NewMemo(func() bool {
		// Subscribe to system reduced-motion unconditionally before reading
		// caller options so constant-returning closures never trigger StaticEffects.
		sys := sysReduced.Get()
		return sys || readReduced()
	})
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

func mountDisabledSentinel(host ui.Element) ui.Element {
	if !host.Valid() {
		return ui.Element{}
	}
	var sentinel ui.Element
	func() {
		defer func() { _ = recover() }()
		host.Children(func() {
			sentinel = ui.Box().
				Style(disabledSentinelStyle).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				DimDisabled(false)
		})
	}()
	return sentinel
}

// sentinelDisabledNow reports whether host or any ancestor currently has native
// Disabled applied synchronously (before the next paint), without moving focus.
func sentinelDisabledNow(host, sentinel ui.Element) bool {
	if !host.Valid() || !sentinel.Valid() {
		return false
	}
	_, _, ok := sentinel.WindowToLocal(0, 0)
	return !ok
}

func tryMountPassiveCanvas(target ui.Element, canvasStyle s.Attr) (canvas ui.Element, ok bool) {
	if !target.Valid() {
		return ui.Element{}, false
	}
	defer func() {
		if recover() != nil {
			canvas = ui.Element{}
			ok = false
		}
	}()
	target.Children(func() {
		canvas = ui.Box().
			Style(canvasStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	return canvas, canvas.Valid()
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
	p.disSentinel = mountDisabledSentinel(host)
	probeBox, ok := tryMountPassiveCanvas(host, probeOverlayStyle)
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
	if !sentinelDisabledNow(p.host, p.disSentinel) {
		return false
	}
	return p.ownDisabled == nil || !ui.Untrack(p.ownDisabled)
}

type scopedTokensReader struct {
	base     ui.Reader[*theme.Tokens]
	override *ui.Signal[*ui.Theme]
}

// Get reads the nearest theme tokens and tracks dependencies.
func (r scopedTokensReader) Get() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Get()
}

// Peek reads the nearest theme tokens without subscribing.
func (r scopedTokensReader) Peek() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Peek(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Peek()
}

// Tokens returns the token reader for this subtree.
func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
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
