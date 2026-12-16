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

func (a *Appearance) snapshotKey(forceHighContrast, reduceTransparency bool) appearanceKey {
	t := *a.Theme
	overlay := a.Overlay
	o := a.Options
	o.ReduceMotion = a.ReduceMotion
	if forceHighContrast && !o.HighContrast {
		mode := ModeOf(&t)
		spec := o.preset(mode)
		if t.Text == spec.native.Text {
			t.Text = spec.hcText
		}
		if t.TextMuted == spec.native.TextMuted {
			t.TextMuted = spec.hcMuted
		}
		if t.Border == spec.native.Border {
			t.Border = spec.hcBorder
		}
		if !t.BorderStrong.IsSet() || t.BorderStrong == spec.native.BorderStrong {
			t.BorderStrong = spec.roles[1].border.Control
		}
		if t.Scrollbar == spec.native.Scrollbar {
			t.Scrollbar = t.TextMuted
		}
		if t.FocusRingWidth < 3 {
			t.FocusRingWidth = 3
		}
		if mode == AppearanceDark && o.PanelMaterial == PanelTranslucent && overlay == overlaySurfaceColor(&t).Alpha(spec.translucentAlpha) {
			overlay = overlaySurfaceColor(&t).Alpha(.96)
		}
		if o.Accent.A != 0 {
			orig := spec.native
			origAlpha := float32(1)
			if mode != AppearanceBlack && o.PanelMaterial == PanelTranslucent {
				origAlpha = spec.translucentAlpha
			}
			origOverlay := overlaySurfaceColor(&orig).Alpha(origAlpha)
			origSurface := buildSurfaceTokens(&orig, spec, spec.palette(&orig), mode, origOverlay)
			applyAccent(&orig, o.Accent, origSurface, false)

			hc := t
			spec.highContrastAction.apply(&hc)
			hcSurface := buildSurfaceTokens(&hc, spec, spec.palette(&hc), mode, overlay)
			applyAccent(&hc, o.Accent, hcSurface, true)

			if t.Accent == orig.Accent && t.AccentHover == orig.AccentHover && t.AccentPressed == orig.AccentPressed && t.AccentText == orig.AccentText {
				t.Accent, t.AccentHover, t.AccentPressed, t.AccentText = hc.Accent, hc.AccentHover, hc.AccentPressed, hc.AccentText
				if t.InactiveAccent == orig.InactiveAccent {
					t.InactiveAccent = hc.InactiveAccent
				}
			}
			if t.Focus == orig.Focus {
				t.Focus = hc.Focus
			}
			if t.Selection == orig.Selection {
				t.Selection = hc.Selection
			}
		} else if t.Accent == spec.native.Accent && t.AccentHover == spec.native.AccentHover && t.AccentPressed == spec.native.AccentPressed && t.AccentText == spec.native.AccentText {
			inactive := t.InactiveAccent
			spec.highContrastAction.apply(&t)
			if inactive != spec.native.InactiveAccent {
				t.InactiveAccent = inactive
			}
		}
		o.HighContrast = true
	}
	if reduceTransparency {
		if !overlay.IsSet() || overlay == s.Transparent {
			overlay = overlaySurfaceColor(&t)
		}
		overlay = WithAlpha8(overlay, 255)
	}
	return appearanceKey{
		theme:              t,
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
	ak := app.snapshotKey(false, key.reduceTransparency)
	return ak.resolve()
}
