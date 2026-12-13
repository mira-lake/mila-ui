package theme

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Value reads can miss without allocating. Only a pointer reader publishes a
// separate immutable copy, which remains valid when its cache entry is reused.
type tokenSnapshot[K comparable] struct {
	key   K
	value Tokens
}

type snapshotEntry[K comparable] struct {
	tokenSnapshot[K]
	frozen *tokenSnapshot[K]
}

type snapshotCache[K comparable] struct {
	mu          sync.Mutex
	entries     [16]snapshotEntry[K]
	count, next int
}

func (c *snapshotCache[K]) entry(key *K, resolve func(*K) Tokens) *snapshotEntry[K] {
	for i := range c.count {
		e := &c.entries[i]
		if e.key == *key {
			return e
		}
	}
	e := &c.entries[c.next]
	c.next = (c.next + 1) % len(c.entries)
	c.count = min(c.count+1, len(c.entries))
	e.key = *key
	e.value = resolve(&e.key)
	e.frozen = nil
	return e
}

func (c *snapshotCache[K]) value(key *K, resolve func(*K) Tokens) Tokens {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.entry(key, resolve).value
}

func (c *snapshotCache[K]) snapshot(key *K, resolve func(*K) Tokens) *tokenSnapshot[K] {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.entry(key, resolve)
	if e.frozen == nil {
		frozen := e.tokenSnapshot
		e.frozen = &frozen
	}
	return e.frozen
}

type nativeKey struct {
	theme              ui.Theme
	forceHighContrast  bool
	reduceTransparency bool
}

type optionsKey struct {
	options            AppearanceOptions
	reduceTransparency bool
}

var (
	nativeSnapshots     snapshotCache[ui.Theme]
	nativePrefSnapshots snapshotCache[nativeKey]
	appearanceSnapshots snapshotCache[appearanceKey]
	optionsSnapshots    snapshotCache[optionsKey]
)

type appearanceKey struct {
	theme              ui.Theme
	options            AppearanceOptions
	overlay            s.Color
	editor             diffPalette
	reduceTransparency bool
}

func (a *Appearance) snapshotKey(reduceTransparency bool) appearanceKey {
	overlay := a.Overlay
	if reduceTransparency {
		if !overlay.IsSet() || overlay == s.Transparent {
			overlay = overlaySurfaceColor(a.Theme)
		}
		overlay = WithAlpha8(overlay, 255)
	}
	o := a.Options
	o.ReduceMotion = a.ReduceMotion
	return appearanceKey{
		theme:              *a.Theme,
		options:            o,
		overlay:            overlay,
		editor:             editorDiffPalette(a.Editor),
		reduceTransparency: reduceTransparency,
	}
}

func (key *appearanceKey) resolve() Tokens {
	t := &key.theme
	mode := ModeOf(t)
	o := key.options
	return buildTokens(t, o.preset(mode), mode, o.HighContrast, key.reduceTransparency, key.overlay, key.editor, o)
}

func normalizeOptions(o AppearanceOptions) AppearanceOptions {
	o.Mode = o.Mode.normalized()
	o.Radius = RadiusTokensFor(o.Radius).Style
	o.Typography = o.Typography.normalized()
	if o.Accent.A != 0 {
		o.Accent = s.RGB(o.Accent.R, o.Accent.G, o.Accent.B)
	} else {
		o.Accent = s.Color{}
	}
	if o.Tint.IsSet() {
		o.Tint = TintAmount(o.Tint.Amount(DefaultTintAmount))
	}
	return o
}

func (key *optionsKey) resolve() Tokens {
	app := NewAppearance(key.options)
	ak := app.snapshotKey(key.reduceTransparency)
	return ak.resolve()
}
