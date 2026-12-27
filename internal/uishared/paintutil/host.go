package paintutil

import (
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type themeObserver struct {
	wp           weak.Pointer[ui.Context]
	box          ui.Element
	base         ui.Reader[*theme.Tokens]
	override     *ui.Signal[*ui.Theme]
	pendingTheme *ui.Theme
	themeQueued  bool
	alive        bool
}

// ObserveTheme follows native subtree theme overrides on host without replacing
// host's Draw handler or mounting a disabled-state probe.
func ObserveTheme(host ui.Element) ui.Reader[*theme.Tokens] {
	base := theme.TokensOf()
	initial := InitialThemeOverride(base.Peek())
	box, ok := PassiveCanvas(host, ProbeStyle)
	if !ok {
		if initial == nil {
			return base
		}
		return ScopedTokens{Base: base, Override: ui.NewSignal(initial).OwnedWrite(), window: weak.Make(ui.Current())}
	}
	obs := attachThemeObserver(base, initial, box, true, nil)
	return ScopedTokens{Base: base, Override: obs.override, window: obs.wp}
}

// ObserveThemeOn installs a theme-sampling Draw handler directly on an already
// owned dedicated internal canvas without mounting an extra child box. It
// snapshots native subtree overrides before window dimming, coalesces pending
// updates outside Draw, and passes current-paint tokens to paint.
func ObserveThemeOn(canvas ui.Element, paint func(*ui.Painter, ui.Rect, *theme.Tokens)) ui.Reader[*theme.Tokens] {
	base := theme.TokensOf()
	if !canvas.Valid() {
		return base
	}
	obs := attachThemeObserver(base, InitialThemeOverride(base.Peek()), canvas, false, paint)
	return ScopedTokens{Base: base, Override: obs.override, window: obs.wp}
}

func attachThemeObserver(
	base ui.Reader[*theme.Tokens],
	initial *ui.Theme,
	box ui.Element,
	removeOnCleanup bool,
	paint func(*ui.Painter, ui.Rect, *theme.Tokens),
) *themeObserver {
	o := &themeObserver{
		wp:       weak.Make(ui.Current()),
		box:      box,
		base:     base,
		override: ui.NewSignal(initial).OwnedWrite(),
		alive:    true,
	}
	ui.OnCleanup(func() {
		o.alive = false
		if removeOnCleanup && o.box.Valid() {
			o.box.Remove()
		}
	})
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if !o.alive {
			return
		}
		// Resolve the subtree theme before the painter applies window dimming.
		native := o.nativeTheme()
		if native == nil {
			native = p.Theme()
		}
		if c := o.wp.Value(); c != nil {
			o.sample(native, c.Post)
		}
		if paint != nil {
			tok := o.base.Peek()
			if !MatchesNativeTheme(native, tok) {
				tok = NativeTokens(native, p.Preferences())
			}
			paint(p, r, tok)
		}
	})
	return o
}

func (o *themeObserver) nativeTheme() *ui.Theme {
	if !o.box.Valid() {
		return nil
	}
	var native *ui.Theme
	o.box.Children(func() { native = subtreeTheme() })
	return native
}

func (o *themeObserver) sample(native *ui.Theme, post func(func())) {
	if o.capture(native) && !o.themeQueued {
		o.themeQueued = true
		post(func() { o.publish() })
	}
}

func (o *themeObserver) capture(native *ui.Theme) bool {
	if base := o.base.Peek(); MatchesNativeTheme(native, base) {
		native = nil
	}
	prev := o.pendingTheme
	if !o.themeQueued {
		prev = o.override.Peek()
	}
	if SameTheme(native, prev) {
		return false
	}
	// The painter owns its theme. Keep a snapshot across the post.
	if native != nil {
		snapshot := *native
		native = &snapshot
	}
	o.pendingTheme = native
	return true
}

func (o *themeObserver) publish() {
	if !o.alive || !o.box.Valid() {
		o.themeQueued, o.pendingTheme = false, nil
		return
	}
	// A scope may have switched back since the last draw.
	o.capture(o.nativeTheme())
	next := o.pendingTheme
	o.themeQueued, o.pendingTheme = false, nil
	if !SameTheme(next, o.override.Peek()) {
		o.override.Set(next)
	}
}
