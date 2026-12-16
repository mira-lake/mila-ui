package theme

import (
	s "github.com/egoist/mygo/style"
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
	Canvas  s.Color
	Subtle  s.Color
	Base    s.Color
	Inset   s.Color
	Raised  s.Color
	Hover   s.Color
	Pressed s.Color
	Overlay s.Color
	Scrim   s.Color
	Inverse s.Color
	// ScrimSubtle dims the backdrop of an anchored overlay while keeping the trigger legible.
	ScrimSubtle s.Color
	// Well is a quiet non-interactive backing fill for tracks, troughs, and
	// skeleton placeholders that remains visible on pure-black OLED canvases.
	Well s.Color
	// WellHighlight is the shimmer peak or elevated highlight paired with Well.
	WellHighlight s.Color
	// Card is the natural face for card and sheet containers (Raised in Light,
	// Base in Dark, and Canvas in OLED Pure Black).
	Card s.Color
	// ActivePill is the active tab or segmented-control indicator surface
	// (Raised in Light, elevated selection composite in Dark, and Selection.Surface in OLED).
	ActivePill s.Color
	// OverlayOpaque is the pre-resolved opaque floating panel surface, always
	// keeping alpha 255 in Light/Dark and #000000 in OLED Pure Black.
	OverlayOpaque s.Color
}

// BorderTokens define the neutral hairline, decorative, interactive control
// boundary (WCAG 1.4.11 >= 3:1), strong emphasis, and floating perimeter ladder.
type BorderTokens struct {
	Hairline s.Color
	Subtle   s.Color
	Base     s.Color
	Control  s.Color
	Strong   s.Color
	Floating s.Color
	// Frame is the resting 1-DIP perimeter border for cards, tables, and framed
	// containers across all appearances (Quiet in Light/Dark; #2e2e2e in OLED,
	// promoting to Border.Base under High Contrast).
	Frame s.Color
	// FrameHover is the hovered container perimeter border (Base in Light/Dark,
	// Control under Light/Dark High Contrast; #454545 in OLED, Strong under OLED High Contrast).
	FrameHover s.Color
	// FrameFocus is the focused container perimeter border (Strong in Light/Dark;
	// #5c5c5c in OLED, Focus.Ring under OLED High Contrast).
	FrameFocus s.Color
	// Separator is the interior divider line color (Hairline in standard Light/Dark;
	// Base under StrongBorders).
	Separator s.Color
	// Quiet is the subtle decorative border for inset wells and chrome (Subtle in
	// standard Light/Dark; Base under StrongBorders).
	Quiet s.Color
	// ControlInset is the recessed border for inset control tracks and badges
	// (Subtle in standard Light/Dark; Control under StrongBorders).
	ControlInset s.Color
	// TopHighlight is the subtle 1-DIP inner top rim highlight for elevated dark
	// panels and dialogs. It is transparent in Light and OLED Pure Black.
	TopHighlight s.Color
}

// TextTokens define the neutral foreground ink hierarchy and the inks for
// accent, inverse and destructive fills. The neutral text levels
// (Primary through Muted) target WCAG AA (>= 4.5:1) across the resolved resting
// surfaces; Faint provides one quieter non-text step (WCAG 1.4.11 >= 3:1) for
// resting decorative glyphs, disclosure arrows, and low-weight chrome that
// brighten on hover or focus. Use Disabled.Text for unavailable controls.
type TextTokens struct {
	Primary       s.Color
	Secondary     s.Color
	Tertiary      s.Color
	Muted         s.Color
	Faint         s.Color
	OnAccent      s.Color
	OnInverse     s.Color
	OnDestructive s.Color
}

// DisabledTokens define dedicated unavailable-state text, icon, surface and
// border colors so components stop inventing ad-hoc Text.Alpha(0.38) washes and
// never conflate disabled controls with ordinary muted metadata.
type DisabledTokens struct {
	Text    s.Color
	Icon    s.Color
	Surface s.Color
	Border  s.Color
}

// BrandTokens define the restrained editorial identity family. Brand
// identifies product craft and never competes with primary action emphasis.
type BrandTokens struct {
	Primary s.Color
	Surface s.Color
	Border  s.Color
	Text    s.Color
}

// ActionTokens define emphasis fills, hover/press states, OLED-safe neutral
// strokes, readable inline links, and destructive actions.
type ActionTokens struct {
	Primary                s.Color
	PrimaryHover           s.Color
	PrimaryPressed         s.Color
	PrimaryBorder          s.Color
	PrimaryBorderHover     s.Color
	PrimaryBorderPressed   s.Color
	OnPrimary              s.Color
	InlineText             s.Color
	InlineHover            s.Color
	Secondary              s.Color
	SecondaryHover         s.Color
	SecondaryPressed       s.Color
	SecondaryBorder        s.Color
	SecondaryBorderHover   s.Color
	SecondaryBorderPressed s.Color
	OnSecondary            s.Color
	GhostHover             s.Color
	GhostPressed           s.Color
	GhostBorderHover       s.Color
	GhostBorderPressed     s.Color
	OnGhost                s.Color
	DangerSurface          s.Color
	DangerSurfaceHover     s.Color
	DangerSurfacePressed   s.Color
	DangerBorder           s.Color
	DangerText             s.Color
	DangerFill             s.Color
	OnDangerFill           s.Color
}

// Tone groups the ten coordinated semantic roles for a single color family
// (status or categorical accent), covering both quiet (Surface/SurfaceHover/
// SurfacePressed + Border + Text + Mark) and solid (Fill/FillHover/FillPressed
// + OnFill) interaction states. Every Text-on-quiet and OnFill-on-solid pairing
// clears WCAG AA (4.5:1) on the standard Canvas, Base, and Inset backdrops
// across all appearances.
type Tone struct {
	Text           s.Color
	Mark           s.Color
	Surface        s.Color
	SurfaceHover   s.Color
	SurfacePressed s.Color
	Border         s.Color
	Fill           s.Color
	FillHover      s.Color
	FillPressed    s.Color
	OnFill         s.Color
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
	Ring        s.Color
	Halo        s.Color
	InvalidRing s.Color
	InvalidHalo s.Color
	Width       float32
	Offset      float32
	// CompactWidth is the inset focus stroke width for compact controls:
	// BorderWidthBase in standard contrast and Focus.Width when Focus.Width exceeds BorderWidthStrong.
	CompactWidth float32
}

// SelectionTokens define persistent item/row selection (Surface, SurfaceHover,
// SurfacePressed, Border, Mark, Text, Track) separately from inline text
// selection highlights (TextSurface). In OLED Pure Black, resting surfaces stay
// #000000 while Surface uses a restrained charcoal fill (#202020) that steps
// through SurfaceHover and SurfacePressed, and TextSurface retains the
// translucent text selection wash.
type SelectionTokens struct {
	TextSurface    s.Color
	Surface        s.Color
	SurfaceHover   s.Color
	SurfacePressed s.Color
	Border         s.Color
	Mark           s.Color
	Text           s.Color
	Track          s.Color
	// Outline is the conditional perimeter border for selected rows and items:
	// transparent in standard Light/Dark and Selection.Border under StrongBorders.
	Outline s.Color
	// MatchSurface is the inline search-match and word-highlight backing surface:
	// Selection.TextSurface in Light/Dark and an opaque AA-verified deep blue wash in OLED.
	MatchSurface s.Color
	// ControlFill is the default active fill for checked indicators and tracks:
	// Action.Primary in Light/Dark and Text.Primary in OLED Pure Black.
	ControlFill s.Color
	// ControlInk is the contrasting foreground mark paired with ControlFill:
	// Action.OnPrimary in Light/Dark and Surface.Canvas in OLED Pure Black.
	ControlInk s.Color
}

// ProgressTokens define unfilled, active, breathing-trough, and completed
// progress arcs. Active, ActiveDim, and Complete maintain strict prominence
// (Active > ActiveDim > Complete >= 3:1) on Canvas, Base, Inset, and Raised;
// High Contrast strengthens Track while keeping all three tones >= 3:1 against Track.
type ProgressTokens struct {
	Track     s.Color
	Active    s.Color
	ActiveDim s.Color
	Complete  s.Color
}

// ChartTokens define structural data-visualization ink and an eight-color
// categorical series tuned for WCAG >= 3.0:1 visibility (and >= 4.5:1 for Axis
// tick labels) against Canvas and Base surfaces.
type ChartTokens struct {
	Axis      s.Color
	Grid      s.Color
	Cursor    s.Color
	Baseline  s.Color
	Live      s.Color
	Threshold s.Color
	Series    [8]s.Color
}

// DiffTokens define semantic added, deleted and modified text and line washes
// for code and prose diff surfaces.
type DiffTokens struct {
	AddedText       s.Color
	AddedSurface    s.Color
	DeletedText     s.Color
	DeletedSurface  s.Color
	ModifiedText    s.Color
	ModifiedSurface s.Color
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

// Tokens contains the immutable semantic colors, sizes, material settings,
// native 20-color theme bridge, and precompiled Recipes for a resolved
// appearance. Distribute snapshots via Adopt/TokensOf rather than mutating
// shared instances in place.
type Tokens struct {
	Mode AppearanceMode
	// Traits holds the visual treatments resolved from Mode and HighContrast.
	Traits             AppearanceTraits
	Preset             PresetID
	SyntaxScheme       SyntaxScheme
	Radius             RadiusTokens
	Typography         TypographyTokens
	DefaultTint        Tint
	PanelMaterial      PanelMaterial
	HighContrast       bool
	ReduceTransparency bool
	ReduceMotion       bool
	traitsMode         AppearanceMode
	traitsHighContrast bool
	hasAccentSeed      bool
	accentSeed         s.Color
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
	// Native is the bridged native MyGo theme covering the 20 base palette colors
	// and metrics for built-in widgets and window chrome.
	Native *ui.Theme
	// Recipes holds precompiled style bundles built once per immutable Tokens
	// snapshot so components share interned style IDs with zero per-hover bindings.
	Recipes Recipes
}

// EqualValues reports whether t and other have identical semantic token and
// bridged native theme values, ignoring pointer identity on Native and
// precompiled Recipes bundles.
func (t Tokens) EqualValues(other Tokens) bool {
	sameNative := (t.Native == nil && other.Native == nil) || (t.Native != nil && other.Native != nil && *t.Native == *other.Native)
	t.Native, other.Native = nil, nil
	t.Recipes, other.Recipes = Recipes{}, Recipes{}
	return sameNative && t == other
}

func cloneNative(tok Tokens) Tokens {
	if tok.Native != nil {
		cp := *tok.Native
		tok.Native = &cp
	}
	return tok
}

// ColorRoleCount returns the total number of concrete RGBA semantic color roles
// exposed by Tokens (all cataloged semantic roles plus elevation shadow colors).
func ColorRoleCount() int {
	return len(catalogFromTokens(fallbackTokens)) + 5
}

// AccentSeed returns the raw theme accent color that these Tokens were resolved
// from, prior to solid-action contrast fitting. Callers deriving a semantic tone
// via ToneFromSeed use this seed so live Theme.Accent overrides remain faithful
// without reading c.Theme() directly. For manually constructed Tokens that did
// not resolve a native theme, it falls back to Action.Primary.
func (t Tokens) AccentSeed() s.Color {
	if t.hasAccentSeed || t.accentSeed.A != 0 {
		return t.accentSeed
	}
	return t.Action.Primary
}

var fallbackLightTheme = Theme(false)
var fallbackTokensPtr = &nativeSnapshots.snapshot(fallbackLightTheme, nativeTokens).value
var fallbackTokens = *fallbackTokensPtr

// TokensFor resolves an isolated editable Tokens copy derivable from a native
// theme, including its UI font, base size, corner radius, recognizable preset
// colors, and a deep-copied Native theme. Use TokensPtrFor for zero-allocation
// read-only snapshot reads, or Adopt/AdoptOptions/AdoptAppearance with TokensOf
// (or app.TokensPtr()) to retain PanelMaterial, Tint, custom MonoFont and
// ReadingFont, and explicit HighContrast and HighContrastDiff settings.
func TokensFor(t *ui.Theme) Tokens {
	if t == nil {
		return cloneNative(fallbackTokens)
	}
	return cloneNative(nativeSnapshots.value(t, nativeTokens))
}

// TokensPtrFor returns a shared, read-only immutable snapshot resolved from
// native theme t without heap allocation while the entry remains resident in
// the 16-slot snapshot cache.
func TokensPtrFor(t *ui.Theme) *Tokens {
	if t == nil {
		return fallbackTokensPtr
	}
	return &nativeSnapshots.snapshot(t, nativeTokens).value
}

func nativeTokensPtr(t *ui.Theme, forceHighContrast, reduceTransparency bool) *Tokens {
	if t == nil {
		return ResolveOptions(AppearanceOptions{
			Mode:         AppearanceLight,
			HighContrast: forceHighContrast,
		}, reduceTransparency)
	}
	if !forceHighContrast && !reduceTransparency {
		return &nativeSnapshots.snapshot(t, nativeTokens).value
	}
	key := nativeKey{
		theme:              *t,
		forceHighContrast:  forceHighContrast,
		reduceTransparency: reduceTransparency,
	}
	return &nativePrefSnapshots.snapshot(&key, nativePrefTokens).value
}

func nativeTokens(t *ui.Theme) Tokens {
	return resolveNativeTokens(t, false, false)
}

func nativePrefTokens(key *nativeKey) Tokens {
	return resolveNativeTokens(&key.theme, key.forceHighContrast, key.reduceTransparency)
}

func resolveNativeTokens(t *ui.Theme, forceHighContrast, reduceTransparency bool) Tokens {
	mode := ModeOf(t)
	// Avoid misclassifying a host-widened focus ring alone as High Contrast;
	// NewAppearance(HighContrast: true) pairs FocusRingWidth >= 3 with matching
	// high-contrast Scrollbar == TextMuted.
	highContrast := forceHighContrast || (t.FocusRingWidth >= 3 && t.Scrollbar == t.TextMuted)
	spec := specForTheme(t)
	overlay := spec.overlay
	if mode == AppearanceBlack {
		overlay = t.Background
	}
	if reduceTransparency {
		overlay = WithAlpha8(overlay, 255)
	}
	return buildTokens(t, spec, mode, highContrast, reduceTransparency, overlay, diffPalette{}, AppearanceOptions{})
}

// Tokens resolves an isolated editable copy of the live appearance roles,
// including a deep-copied Native theme so caller mutations never affect cached
// snapshots. Use TokensPtr for zero-allocation read-only snapshot reads.
func (a *Appearance) Tokens() Tokens {
	if a == nil || a.Theme == nil {
		return cloneNative(fallbackTokens)
	}
	key := a.snapshotKey(false, false)
	return cloneNative(appearanceSnapshots.value(&key, (*appearanceKey).resolve))
}

// TokensPtr returns a shared, read-only snapshot of the current appearance
// without heap allocation while resident in the 16-slot snapshot cache. The
// snapshot stays valid across later appearance changes. Call Tokens when a
// caller needs its own editable copy.
func (a *Appearance) TokensPtr() *Tokens {
	if a == nil || a.Theme == nil {
		return fallbackTokensPtr
	}
	key := a.snapshotKey(false, false)
	return &appearanceSnapshots.snapshot(&key, (*appearanceKey).resolve).value
}
