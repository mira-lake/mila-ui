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
	// Canvas is the primary window ground fill.
	Canvas s.Color
	// Subtle is a quiet band, sidebar, or header backing fill.
	Subtle s.Color
	// Base is the standard card and control resting face.
	Base s.Color
	// Inset is the recessed fill for decorative wells, tracks, code cavities, and
	// dark-mode inputs; editable outlined inputs in Light use Tokens.FieldSurface.
	Inset s.Color
	// Raised is the elevated container face stepping above Base.
	Raised s.Color
	// Hover is the neutral pointer-hover surface fill.
	Hover s.Color
	// Pressed is the neutral pointer-pressed surface fill.
	Pressed s.Color
	// Overlay is the floating surface fill for popovers, menus, and dialogs.
	Overlay s.Color
	// Scrim is the modal backdrop veil dimming underlying content.
	Scrim s.Color
	// Inverse is the high-contrast inverted backing for tooltips and toasts.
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
	// Hairline is the quietest interior divider stroke.
	Hairline s.Color
	// Subtle is a resting decorative outline for cards and inset regions.
	Subtle s.Color
	// Base is the standard neutral container perimeter outline.
	Base s.Color
	// Control is the WCAG 1.4.11 (>= 3:1) interactive input and control boundary.
	Control s.Color
	// Strong is an emphasized boundary for hovered or active control outlines.
	Strong s.Color
	// Floating is the outer perimeter border for floating panels and popovers.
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
	// Primary is the main foreground ink for headings and body copy.
	Primary s.Color
	// Secondary is the foreground ink for explanatory and helper copy.
	Secondary s.Color
	// Tertiary is the foreground ink for metadata, paths, and timestamps.
	Tertiary s.Color
	// Muted is the lowest-emphasis readable supporting text ink (WCAG AA >= 4.5:1).
	Muted s.Color
	// Faint is the quiet non-text ink (>= 3:1) for resting icons and disclosure glyphs.
	Faint s.Color
	// OnAccent is the contrasting foreground ink painted on Action.Primary fills.
	OnAccent s.Color
	// OnInverse is the contrasting foreground ink painted on Surface.Inverse backings.
	OnInverse s.Color
	// OnDestructive is the contrasting foreground ink painted on solid destructive fills.
	OnDestructive s.Color
}

// DisabledTokens define dedicated unavailable-state text, icon, surface and
// border colors so components stop inventing ad-hoc Text.Alpha(0.38) washes and
// never conflate disabled controls with ordinary muted metadata.
type DisabledTokens struct {
	// Text is the label ink for disabled controls.
	Text s.Color
	// Icon is the glyph ink for disabled controls.
	Icon s.Color
	// Surface is the resting fill for disabled controls.
	Surface s.Color
	// Border is the outline stroke for disabled controls.
	Border s.Color
}

// BrandTokens define the restrained editorial identity family. Brand
// identifies product craft and never competes with primary action emphasis.
type BrandTokens struct {
	// Primary is the editorial accent stroke and indicator color.
	Primary s.Color
	// Surface is the restrained editorial tint fill.
	Surface s.Color
	// Border is the restrained editorial outline color.
	Border s.Color
	// Text is the legible editorial label ink on Brand.Surface and Base.
	Text s.Color
}

// ActionTokens define emphasis fills, hover/press states, OLED-safe neutral
// strokes, readable inline links, and destructive actions.
type ActionTokens struct {
	// Primary is the resting fill for primary task actions.
	Primary s.Color
	// PrimaryHover is the hovered fill for primary actions.
	PrimaryHover s.Color
	// PrimaryPressed is the pressed fill for primary actions.
	PrimaryPressed s.Color
	// PrimaryBorder is the resting border for primary actions.
	PrimaryBorder s.Color
	// PrimaryBorderHover is the hovered border for primary actions.
	PrimaryBorderHover s.Color
	// PrimaryBorderPressed is the pressed border for primary actions.
	PrimaryBorderPressed s.Color
	// OnPrimary is the contrasting foreground ink on Primary action fills.
	OnPrimary s.Color
	// InlineText is the resting ink for inline links and quiet text actions.
	InlineText s.Color
	// InlineHover is the hovered ink for inline links and quiet text actions.
	InlineHover s.Color
	// Secondary is the resting fill for ordinary neutral buttons.
	Secondary s.Color
	// SecondaryHover is the hovered fill for ordinary neutral buttons.
	SecondaryHover s.Color
	// SecondaryPressed is the pressed fill for ordinary neutral buttons.
	SecondaryPressed s.Color
	// SecondaryBorder is the resting border for ordinary neutral buttons.
	SecondaryBorder s.Color
	// SecondaryBorderHover is the hovered border for ordinary neutral buttons.
	SecondaryBorderHover s.Color
	// SecondaryBorderPressed is the pressed border for ordinary neutral buttons.
	SecondaryBorderPressed s.Color
	// OnSecondary is the foreground ink on Secondary action fills.
	OnSecondary s.Color
	// GhostHover is the hovered fill for transparent-rest ghost actions.
	GhostHover s.Color
	// GhostPressed is the pressed fill for transparent-rest ghost actions.
	GhostPressed s.Color
	// GhostBorderHover is the hovered border for ghost actions in strong-border modes.
	GhostBorderHover s.Color
	// GhostBorderPressed is the pressed border for ghost actions in strong-border modes.
	GhostBorderPressed s.Color
	// OnGhost is the foreground ink for ghost actions.
	OnGhost s.Color
	// DangerSurface is the resting quiet fill for destructive actions.
	DangerSurface s.Color
	// DangerSurfaceHover is the hovered quiet fill for destructive actions.
	DangerSurfaceHover s.Color
	// DangerSurfacePressed is the pressed quiet fill for destructive actions.
	DangerSurfacePressed s.Color
	// DangerBorder is the outline border for destructive actions.
	DangerBorder s.Color
	// DangerText is the foreground ink for quiet destructive actions.
	DangerText s.Color
	// DangerFill is the solid emphasis fill for confirmed destructive actions.
	DangerFill s.Color
	// OnDangerFill is the contrasting foreground ink on DangerFill.
	OnDangerFill s.Color
}

// Tone groups the ten coordinated semantic roles for a single color family
// (status or categorical accent), covering both quiet (Surface/SurfaceHover/
// SurfacePressed + Border + Text + Mark) and solid (Fill/FillHover/FillPressed
// + OnFill) interaction states. Every Text-on-quiet and OnFill-on-solid pairing
// clears WCAG AA (4.5:1) on the standard Canvas, Base, and Inset backdrops
// across all appearances.
type Tone struct {
	// Text is the contrast-checked label ink paired with Surface.
	Text s.Color
	// Mark is the icon, dot, or indicator color for this tone.
	Mark s.Color
	// Surface is the quiet resting container fill for this tone.
	Surface s.Color
	// SurfaceHover is the hovered quiet container fill for this tone.
	SurfaceHover s.Color
	// SurfacePressed is the pressed quiet container fill for this tone.
	SurfacePressed s.Color
	// Border is the outline stroke for quiet containers in this tone.
	Border s.Color
	// Fill is the solid emphasis fill for this tone.
	Fill s.Color
	// FillHover is the hovered solid emphasis fill for this tone.
	FillHover s.Color
	// FillPressed is the pressed solid emphasis fill for this tone.
	FillPressed s.Color
	// OnFill is the contrasting foreground ink painted on Fill.
	OnFill s.Color
}

// StatusTokens hold the five coordinated semantic status families used by
// badges, callouts, notifications, validation feedback and outcome banners.
type StatusTokens struct {
	// Neutral is the non-alarming neutral status tone.
	Neutral Tone
	// Info is the informational status tone.
	Info Tone
	// Success is the positive completion and healthy status tone.
	Success Tone
	// Warning is the cautionary status tone.
	Warning Tone
	// Danger is the error and critical-failure status tone.
	Danger Tone
}

// AccentTokens hold eight non-status categorical/role families (editorial accent,
// Blue, Indigo, Purple for AI/reasoning, Teal for streaming/tools, Green for
// planning/execution, Amber for highlights/pending markers, and Rose for special
// callouts) so tags, badges, tool cards, session indicators and composers share
// one verified vocabulary without borrowing status or chart roles.
type AccentTokens struct {
	// Brand is the editorial brand categorical accent tone.
	Brand Tone
	// Blue is the blue categorical accent tone.
	Blue Tone
	// Indigo is the indigo categorical accent tone.
	Indigo Tone
	// Purple is the purple categorical accent tone.
	Purple Tone
	// Teal is the teal categorical accent tone.
	Teal Tone
	// Green is the green categorical accent tone.
	Green Tone
	// Amber is the amber categorical accent tone.
	Amber Tone
	// Rose is the rose categorical accent tone.
	Rose Tone
}

// FocusTokens define keyboard focus ring and invalid-state ring geometry and color.
// Painted rings use a single stroke by default. High Contrast adds an outer
// halo in Light and Dark. Hosts can supply their own Halo and InvalidHalo.
type FocusTokens struct {
	// Ring is the primary keyboard focus outline color.
	Ring s.Color
	// Halo is the optional outer focus glow color around Ring.
	Halo s.Color
	// InvalidRing is the keyboard focus outline color for invalid fields.
	InvalidRing s.Color
	// InvalidHalo is the optional outer glow color around InvalidRing.
	InvalidHalo s.Color
	// Width is the stroke thickness of the keyboard focus ring in DIPs.
	Width float32
	// Offset is the outward gap between a control edge and its focus ring in DIPs.
	Offset float32
	// CompactWidth is the inset focus stroke width for compact controls:
	// BorderWidthBase in standard contrast and Focus.Width when Focus.Width exceeds BorderWidthStrong.
	CompactWidth float32
}

// SelectionTokens define persistent item/row selection (Surface, SurfaceHover,
// SurfacePressed, Border, Mark, Text, Track) separately from inline text
// selection highlights (TextSurface). In OLED Pure Black, resting surfaces stay
// #000000 while Surface uses a neutral gray fill (#383838) above unselected
// hover that steps through SurfaceHover and SurfacePressed, and TextSurface
// retains the translucent text selection wash.
type SelectionTokens struct {
	// TextSurface is the translucent highlight fill for inline text selections.
	TextSurface s.Color
	// Surface is the resting fill for selected rows, options, and items.
	Surface s.Color
	// SurfaceHover is the hovered fill for selected rows and items.
	SurfaceHover s.Color
	// SurfacePressed is the pressed fill for selected rows and items.
	SurfacePressed s.Color
	// Border is the WCAG 1.4.11 (>= 3:1) perimeter border for selected items.
	Border s.Color
	// Mark is the selected check glyph or leading accent bar color.
	Mark s.Color
	// Text is the contrast-checked foreground ink inside selected items.
	Text s.Color
	// Track is the active track color for sliders and switches.
	Track s.Color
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
	// Track is the unfilled progress rail or arc stroke color.
	Track s.Color
	// Active is the peak stroke color for active progress indicators.
	Active s.Color
	// ActiveDim is the softer trough stroke color for breathing progress indicators.
	ActiveDim s.Color
	// Complete is the stroke color for completed progress segments.
	Complete s.Color
}

// ChartTokens define structural data-visualization ink and an eight-color
// categorical series tuned for WCAG >= 3.0:1 visibility (and >= 4.5:1 for Axis
// tick labels) against Canvas and Base surfaces.
type ChartTokens struct {
	// Axis is the axis rule and tick-label ink (WCAG AA >= 4.5:1).
	Axis s.Color
	// Grid is the quiet plot background gridline stroke color.
	Grid s.Color
	// Cursor is the crosshair and pointer-hover guide line color.
	Cursor s.Color
	// Baseline is the zero or reference baseline rule color.
	Baseline s.Color
	// Live is the emphasis color for the primary live data series.
	Live s.Color
	// Threshold is the warning or limit reference line color.
	Threshold s.Color
	// Series holds the eight categorical data-series colors in palette order.
	Series [8]s.Color
}

// DiffTokens define semantic added, deleted and modified text and line washes
// for code and prose diff surfaces.
type DiffTokens struct {
	// AddedText is the foreground ink for added lines and inline additions.
	AddedText s.Color
	// AddedSurface is the line wash backing added diff regions.
	AddedSurface s.Color
	// DeletedText is the foreground ink for deleted lines and inline removals.
	DeletedText s.Color
	// DeletedSurface is the line wash backing deleted diff regions.
	DeletedSurface s.Color
	// ModifiedText is the foreground ink for modified lines and inline edits.
	ModifiedText s.Color
	// ModifiedSurface is the line wash backing modified diff regions.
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
//
// Read-only methods use value receivers so they can be called directly on
// results such as TokensFor(t). Pointer receivers are used for recipes that
// support a nil *Tokens. Value methods require a non-nil receiver when called
// through a pointer.
type Tokens struct {
	// Mode is the resolved appearance polarity (light, dark, or black).
	Mode AppearanceMode
	// Traits holds the visual treatments resolved from Mode and HighContrast.
	Traits AppearanceTraits
	// Preset is the resolved built-in palette identifier for Mode.
	Preset PresetID
	// SyntaxScheme is the semantic syntax highlighting scheme paired with Preset.
	SyntaxScheme SyntaxScheme
	// Radius holds the resolved corner-radius ladder.
	Radius RadiusTokens
	// Typography holds the resolved font stacks and size scale.
	Typography TypographyTokens
	// DefaultTint is the default semantic wash intensity for tinted surfaces.
	DefaultTint Tint
	// PanelMaterial is the requested floating panel finish (solid or translucent).
	PanelMaterial PanelMaterial
	// HighContrast reports whether elevated contrast floors are active.
	HighContrast bool
	// ReduceTransparency reports whether translucent floating panels must render opaque.
	ReduceTransparency bool
	// ReduceMotion reports whether scopes adopting these tokens request reduced motion.
	ReduceMotion       bool
	traitsMode         AppearanceMode
	traitsHighContrast bool
	lightPreset        PresetID
	darkPreset         PresetID
	hasAccentSeed      bool
	customAccent       bool
	accentSeed         s.Color
	// Surface holds the neutral ground, container, hover, press, and overlay fills.
	Surface SurfaceTokens
	// Border holds the neutral hairline, frame, control, and separator border strokes.
	Border BorderTokens
	// Text holds the neutral and on-fill foreground ink hierarchy.
	Text TextTokens
	// Disabled holds the unavailable-state text, icon, surface, and border roles.
	Disabled DisabledTokens
	// Brand holds the restrained editorial brand accent roles.
	Brand BrandTokens
	// Action holds the primary, secondary, ghost, inline, and destructive action roles.
	Action ActionTokens
	// Status holds the five semantic status tone families.
	Status StatusTokens
	// Accent holds the eight non-status categorical accent tone families.
	Accent AccentTokens
	// Focus holds the keyboard focus and invalid focus ring geometry and colors.
	Focus FocusTokens
	// Selection holds persistent row/item selection and inline text highlight roles.
	Selection SelectionTokens
	// Shadow holds the elevation shadow ladder across resting, floating, and modal layers.
	Shadow ShadowTokens
	// Chart holds structural chart chrome and categorical data-series colors.
	Chart ChartTokens
	// Diff holds added, deleted, and modified diff ink and line wash roles.
	Diff DiffTokens
	// Progress holds unfilled, active, breathing-trough, and completed progress arc roles.
	Progress ProgressTokens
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
	samePaired := t.PairedPreset(AppearanceLight) == other.PairedPreset(AppearanceLight) &&
		t.PairedPreset(AppearanceDark) == other.PairedPreset(AppearanceDark)
	t.Native, other.Native = nil, nil
	t.Recipes, other.Recipes = Recipes{}, Recipes{}
	t.lightPreset, t.darkPreset = "", ""
	other.lightPreset, other.darkPreset = "", ""
	return sameNative && samePaired && t == other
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
	const shadowLevels = 5 // LightSubtle is derived from Subtle.
	return catalogColorCount + shadowLevels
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
	key := nativeSnapshotKey(t)
	return cloneNative(nativeSnapshots.value(&key, nativeTokens))
}

// TokensPtrFor returns a shared, read-only immutable snapshot resolved from
// native theme t without heap allocation while the entry remains resident in
// the 16-slot snapshot cache.
func TokensPtrFor(t *ui.Theme) *Tokens {
	if t == nil {
		return fallbackTokensPtr
	}
	key := nativeSnapshotKey(t)
	return &nativeSnapshots.snapshot(&key, nativeTokens).value
}

// TokensPtrForPreferences returns a shared, read-only native snapshot.
// Only HighContrast and ReduceTransparency affect the returned tokens.
// The motion package handles ReduceMotion. The native theme supplies accent
// and text sizing, and MyGo handles scrollbar, pointer and hover preferences.
// A nil theme uses the light appearance.
func TokensPtrForPreferences(t *ui.Theme, prefs ui.Preferences) *Tokens {
	forceHighContrast, reduceTransparency := prefs.HighContrast, prefs.ReduceTransparency
	if t == nil {
		return ResolveOptions(AppearanceOptions{
			Mode:         AppearanceLight,
			HighContrast: forceHighContrast,
		}, reduceTransparency)
	}
	if !forceHighContrast && !reduceTransparency {
		return TokensPtrFor(t)
	}
	key := nativeKey{
		theme:              nativeSnapshotKey(t),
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
	if forceHighContrast {
		promoted := *t
		promoteContrast(&promoted, spec, true)
		t = &promoted
	}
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
