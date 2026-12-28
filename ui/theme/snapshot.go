package theme

import (
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

// Pointer readers get an immutable copy that survives reuse of its cache entry.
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

// Non-finite values are invalid layout metrics, and NaN cannot match a cache key.
func nativeSnapshotKey(t *ui.Theme) ui.Theme {
	key := *t
	bar := &key.ScrollbarStyle
	for _, v := range [...]*float32{
		&key.Radius, &key.FontSize, &key.Spacing, &key.ScrollbarWidth,
		&key.DisabledOpacity, &key.FocusRingWidth, &key.FocusRingOffset,
		&bar.TrackWidth, &bar.ThumbWidth, &bar.Radius, &bar.MinLength, &bar.MaxLengthRatio,
	} {
		if !uimath.IsFinite(*v) {
			*v = 0
		}
	}
	return key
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

// Promote only palette defaults, preserving independently customized host roles.
func promoteContrast(t *ui.Theme, spec *paletteSpec, promoteAction bool) {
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
	if promoteAction && t.Accent == spec.native.Accent && t.AccentHover == spec.native.AccentHover && t.AccentPressed == spec.native.AccentPressed && t.AccentText == spec.native.AccentText {
		inactive := t.InactiveAccent
		spec.highContrastAction.apply(t)
		if inactive != spec.native.InactiveAccent {
			t.InactiveAccent = inactive
		}
	}
}

func (a *Appearance) snapshotKey(forceHighContrast, reduceTransparency bool) appearanceKey {
	t := nativeSnapshotKey(a.Theme)
	overlay := a.Overlay
	o := a.Options
	o.Typography = o.Typography.normalizedSizes()
	o.ReduceMotion = a.ReduceMotion
	if forceHighContrast && !o.HighContrast {
		mode := ModeOf(&t)
		spec := o.preset(mode)
		promoteContrast(&t, spec, o.Accent.A == 0)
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

// Keep expensive font parsing off resident reads, while equivalent font stacks
// still resolve to the same canonical options key.
var fontStacks struct {
	sync.Mutex
	entries [16]struct{ raw, canonical TypographyOptions }
	next    int
}

func normalizedTypography(o TypographyOptions) TypographyOptions {
	o = o.normalizedSizes()
	o.UIFont = strings.TrimSpace(o.UIFont)
	o.ReadingFont = strings.TrimSpace(o.ReadingFont)
	if o.MonoFont != "" {
		o.MonoFont = strings.TrimSpace(o.MonoFont)
		if o.MonoFont == "" {
			o.MonoFont = DefaultMonoFont
		}
	}
	if o.UIFont == "" && o.MonoFont == "" && o.ReadingFont == "" {
		return o
	}
	fontStacks.Lock()
	defer fontStacks.Unlock()
	for i := range fontStacks.entries {
		entry := &fontStacks.entries[i]
		if entry.raw == o {
			return entry.canonical
		}
	}
	entry := &fontStacks.entries[fontStacks.next]
	fontStacks.next = (fontStacks.next + 1) % len(fontStacks.entries)
	entry.raw, entry.canonical = o, o.normalized()
	return entry.canonical
}

func normalizeOptions(o AppearanceOptions) AppearanceOptions {
	o.Mode = o.Mode.normalized()
	o.Radius = RadiusTokensFor(o.Radius).Style
	o.Typography = normalizedTypography(o.Typography)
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
