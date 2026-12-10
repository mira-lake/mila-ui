package theme

import (
	"github.com/egoist/mygo/ui"
)

// SurfaceTokens define the neutral elevation and backing hierarchy across Moon
// Light, Moon Dark, and OLED Pure Black appearances. In Moon Light surfaces step
// monotonically brighter toward the viewer (Inset <= Base < Subtle < Canvas <
// Raised < Overlay); in Moon Dark they step monotonically brighter from deep
// wells upward (Inset < Canvas < Subtle < Base < Raised <= Overlay); in OLED
// Pure Black every resting surface collapses to #000000 so hierarchy relies on
// spacing and neutral lines.
type SurfaceTokens struct {
	Canvas  ui.Color
	Subtle  ui.Color
	Base    ui.Color
	Inset   ui.Color
	Raised  ui.Color
	Hover   ui.Color
	Pressed ui.Color
	Overlay ui.Color
	Scrim   ui.Color
	Inverse ui.Color
	// ScrimSubtle dims the backdrop of an anchored overlay while keeping the trigger legible.
	ScrimSubtle ui.Color
}

// BorderTokens define the neutral hairline, decorative, interactive control
// boundary (WCAG 1.4.11 >= 3:1), strong emphasis, and floating perimeter ladder.
type BorderTokens struct {
	Hairline ui.Color
	Subtle   ui.Color
	Base     ui.Color
	Control  ui.Color
	Strong   ui.Color
	Floating ui.Color
}

// TextTokens define the neutral foreground ink hierarchy and the inks for
// accent, inverse and destructive fills. The neutral text levels
// (Primary through Muted) target WCAG AA (>= 4.5:1) across the resolved resting
// surfaces; Faint provides one quieter non-text step (WCAG 1.4.11 >= 3:1) for
// resting decorative glyphs, disclosure arrows, and low-weight chrome that
// brighten on hover or focus. Use Disabled.Text for unavailable controls.
type TextTokens struct {
	Primary       ui.Color
	Secondary     ui.Color
	Tertiary      ui.Color
	Muted         ui.Color
	Faint         ui.Color
	OnAccent      ui.Color
	OnInverse     ui.Color
	OnDestructive ui.Color
}

// DisabledTokens define dedicated unavailable-state text, icon, surface and
// border colors so components stop inventing ad-hoc Text.Alpha(0.38) washes and
// never conflate disabled controls with ordinary muted metadata.
type DisabledTokens struct {
	Text    ui.Color
	Icon    ui.Color
	Surface ui.Color
	Border  ui.Color
}

// BrandTokens define the restrained editorial identity family. Brand
// identifies product craft and never competes with primary action emphasis.
type BrandTokens struct {
	Primary ui.Color
	Surface ui.Color
	Border  ui.Color
	Text    ui.Color
}

// ActionTokens define emphasis fills, hover/press states, OLED-safe neutral
// strokes, readable inline links, and destructive actions.
type ActionTokens struct {
	Primary                ui.Color
	PrimaryHover           ui.Color
	PrimaryPressed         ui.Color
	PrimaryBorder          ui.Color
	PrimaryBorderHover     ui.Color
	PrimaryBorderPressed   ui.Color
	OnPrimary              ui.Color
	InlineText             ui.Color
	InlineHover            ui.Color
	Secondary              ui.Color
	SecondaryHover         ui.Color
	SecondaryPressed       ui.Color
	SecondaryBorder        ui.Color
	SecondaryBorderHover   ui.Color
	SecondaryBorderPressed ui.Color
	OnSecondary            ui.Color
	GhostHover             ui.Color
	GhostPressed           ui.Color
	GhostBorderHover       ui.Color
	GhostBorderPressed     ui.Color
	OnGhost                ui.Color
	DangerSurface          ui.Color
	DangerSurfaceHover     ui.Color
	DangerSurfacePressed   ui.Color
	DangerBorder           ui.Color
	DangerText             ui.Color
	DangerFill             ui.Color
	OnDangerFill           ui.Color
}

// Tone groups the ten coordinated semantic roles for a single color family
// (status or categorical accent), covering both quiet (Surface/SurfaceHover/
// SurfacePressed + Border + Text + Mark) and solid (Fill/FillHover/FillPressed
// + OnFill) interaction states. Every Text-on-quiet and OnFill-on-solid pairing
// clears WCAG AA (4.5:1) on the standard Canvas, Base, and Inset backdrops
// across all appearances.
type Tone struct {
	Text           ui.Color
	Mark           ui.Color
	Surface        ui.Color
	SurfaceHover   ui.Color
	SurfacePressed ui.Color
	Border         ui.Color
	Fill           ui.Color
	FillHover      ui.Color
	FillPressed    ui.Color
	OnFill         ui.Color
}

// StatusTokens hold the five coordinated semantic status families used by
// badges, callouts, notifications, validation feedback and outcome banners.
type StatusTokens struct {
	Neutral Tone
	Info    Tone
	Success Tone
	Warning Tone
	Danger  Tone
}

// AccentTokens hold eight non-status categorical/role families (editorial accent,
// Blue, Indigo, Purple for AI/reasoning, Teal for streaming/tools, Green for
// planning/execution, Amber for highlights/pending markers, and Rose for special
// callouts) so tags, badges, tool cards, session indicators and composers share
// one verified vocabulary without borrowing status or chart roles.
type AccentTokens struct {
	Brand  Tone
	Blue   Tone
	Indigo Tone
	Purple Tone
	Teal   Tone
	Green  Tone
	Amber  Tone
	Rose   Tone
}

// FocusTokens define keyboard focus ring and invalid-state ring geometry and color.
// Painted rings use a single stroke by default. High Contrast adds an outer
// halo in Light and Dark. Hosts can supply their own Halo and InvalidHalo.
type FocusTokens struct {
	Ring        ui.Color
	Halo        ui.Color
	InvalidRing ui.Color
	InvalidHalo ui.Color
	Width       float32
	Offset      float32
}

// SelectionTokens define persistent item/row selection (Surface, SurfaceHover,
// SurfacePressed, Border, Mark, Text, Track) separately from inline text
// selection highlights (TextSurface). In OLED Pure Black, resting surfaces stay
// #000000 while Surface uses a restrained charcoal fill (#202020) that steps
// through SurfaceHover and SurfacePressed, and TextSurface retains the
// translucent text selection wash.
type SelectionTokens struct {
	TextSurface    ui.Color
	Surface        ui.Color
	SurfaceHover   ui.Color
	SurfacePressed ui.Color
	Border         ui.Color
	Mark           ui.Color
	Text           ui.Color
	Track          ui.Color
}

// ProgressTokens define unfilled, active, breathing-trough, and completed
// progress arcs. Active, ActiveDim, and Complete maintain strict prominence
// (Active > ActiveDim > Complete >= 3:1) on Canvas, Base, Inset, and Raised;
// High Contrast strengthens Track while keeping all three tones >= 3:1 against Track.
type ProgressTokens struct {
	Track     ui.Color
	Active    ui.Color
	ActiveDim ui.Color
	Complete  ui.Color
}

// ChartTokens define structural data-visualization ink and an eight-color
// categorical series tuned for WCAG >= 3.0:1 visibility (and >= 4.5:1 for Axis
// tick labels) against Canvas and Base surfaces.
type ChartTokens struct {
	Axis      ui.Color
	Grid      ui.Color
	Cursor    ui.Color
	Baseline  ui.Color
	Live      ui.Color
	Threshold ui.Color
	Series    [8]ui.Color
}

// DiffTokens define semantic added, deleted and modified text and line washes
// for code and prose diff surfaces.
type DiffTokens struct {
	AddedText       ui.Color
	AddedSurface    ui.Color
	DeletedText     ui.Color
	DeletedSurface  ui.Color
	ModifiedText    ui.Color
	ModifiedSurface ui.Color
}

// ChartOf returns the resolved chart palette for data graphics. It uses the
// snapshot's Chart roles, including its current axis ink and status marks.
func ChartOf(tok *Tokens) ChartTokens {
	if tok == nil {
		tok = &fallbackTokens
	}
	return tok.Chart
}

// DiffOf returns the resolved editor diff palette, including background washes
// and contrast-fitted marker inks. A nil snapshot uses the default appearance.
func DiffOf(tok *Tokens) DiffTokens {
	if tok == nil {
		tok = &fallbackTokens
	}
	return tok.Diff
}

// AccentOf returns the categorical tones for tags, annotations and other
// domain content. A nil snapshot uses the default appearance.
func AccentOf(tok *Tokens) AccentTokens {
	if tok == nil {
		tok = &fallbackTokens
	}
	return tok.Accent
}

// Tokens contains the semantic colors, sizes and material settings for an appearance.
// Use TokensOf to share a resolved set throughout a window build pass.
type Tokens struct {
	Mode AppearanceMode
	// Traits holds the visual treatments resolved from Mode and HighContrast.
	Traits             AppearanceTraits
	Preset             PresetID
	Radius             RadiusTokens
	Typography         TypographyTokens
	DefaultTint        Tint
	PanelMaterial      PanelMaterial
	HighContrast       bool
	traitsMode         AppearanceMode
	traitsHighContrast bool
	hasAccentSeed      bool
	accentSeed         ui.Color
	Surface            SurfaceTokens
	Border             BorderTokens
	Text               TextTokens
	Disabled           DisabledTokens
	Brand              BrandTokens
	Action             ActionTokens
	Status             StatusTokens
	Accent             AccentTokens
	Focus              FocusTokens
	Selection          SelectionTokens
	Shadow             ShadowTokens
	Chart              ChartTokens
	Diff               DiffTokens
	Progress           ProgressTokens
}

// AccentSeed returns the raw theme accent color that these Tokens were resolved
// from, prior to solid-action contrast fitting. Callers deriving a semantic tone
// via ToneFromSeed use this seed so live Theme.Accent overrides remain faithful
// without reading c.Theme() directly. For manually constructed Tokens that did
// not resolve a native theme, it falls back to Action.Primary.
func (t Tokens) AccentSeed() ui.Color {
	if t.hasAccentSeed || t.accentSeed.A != 0 {
		return t.accentSeed
	}
	return t.Action.Primary
}

var fallbackLightTheme = Theme(false)
var fallbackTokens = nativeTokens(fallbackLightTheme)

// TokensFor resolves roles derivable from a native theme, including its UI font,
// base size, corner radius and recognizable preset colors. It infers high contrast
// from native styling. Use Adopt or WithAppearance with TokensOf, or call
// app.Tokens(), to retain PanelMaterial, Tint, custom MonoFont and ReadingFont,
// and explicit HighContrast and HighContrastDiff settings.
func TokensFor(t *ui.Theme) Tokens {
	if t == nil {
		return fallbackTokens
	}
	return nativeSnapshots.value(t, nativeTokens)
}

func nativeTokens(t *ui.Theme) Tokens {
	mode := ModeOf(t)
	// Avoid misclassifying a host-widened focus ring alone as High Contrast;
	// NewAppearance(HighContrast: true) pairs FocusRingWidth >= 3 with matching
	// high-contrast Scrollbar == TextMuted.
	highContrast := t.FocusRingWidth >= 3 && t.Scrollbar == t.TextMuted
	spec := specForTheme(t)
	return buildTokens(t, spec, mode, highContrast, spec.overlay, diffPalette{}, AppearanceOptions{})
}

// Tokens resolves live appearance roles without heap allocation.
func (a *Appearance) Tokens() Tokens {
	if a == nil || a.Theme == nil {
		return fallbackTokens
	}
	key := a.snapshotKey(false)
	return appearanceSnapshots.value(&key, (*appearanceKey).resolve)
}

// TokensPtr returns a shared, read-only snapshot of the current appearance.
// The snapshot stays valid across later appearance changes. Call Tokens when
// a caller needs its own editable copy.
func (a *Appearance) TokensPtr() *Tokens {
	if a == nil || a.Theme == nil {
		return &fallbackTokens
	}
	key := a.snapshotKey(false)
	return &appearanceSnapshots.snapshot(&key, (*appearanceKey).resolve).value
}
