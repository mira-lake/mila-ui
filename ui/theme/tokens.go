package theme

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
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
// surfaces. Use Disabled.Text for unavailable controls.
type TextTokens struct {
	Primary       ui.Color
	Secondary     ui.Color
	Tertiary      ui.Color
	Muted         ui.Color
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

// BrandTokens define the restrained Mila clay product-identity family. Brand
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

// StatusTone is a backward-compatible alias for Tone.
type StatusTone = Tone

// StatusTokens hold the five coordinated semantic status families used by
// badges, callouts, notifications, validation feedback and outcome banners.
type StatusTokens struct {
	Neutral Tone
	Info    Tone
	Success Tone
	Warning Tone
	Danger  Tone
}

// AccentTokens hold eight non-status categorical/role families (Brand clay,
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
// selection highlights (TextSurface). In OLED Pure Black, resting row Surface
// stays #000000 while TextSurface retains the translucent text selection wash.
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

// Tokens is the complete, live semantic token set resolved for an adopted
// window appearance (Moon Light, Moon Dark, or OLED Pure Black, with optional
// High Contrast and High Contrast Diff). Resolve once per frame or on
// appearance adoption via TokensForAppearance for zero-allocation hot paths.
type Tokens struct {
	Mode         AppearanceMode
	HighContrast bool
	Surface      SurfaceTokens
	Border       BorderTokens
	Text         TextTokens
	Disabled     DisabledTokens
	Brand        BrandTokens
	Action       ActionTokens
	Status       StatusTokens
	Accent       AccentTokens
	Focus        FocusTokens
	Selection    SelectionTokens
	Shadow       ShadowTokens
	Chart        ChartTokens
	Diff         DiffTokens
	Progress     ProgressTokens
}

// TokensFor resolves the semantic token set from a window *ui.Theme without heap
// allocation. Prefer TokensForAppearance when an adopted *Appearance is
// available because a bare *ui.Theme cannot carry explicit HighContrast,
// HighContrastDiff, or OverlayOpacity settings.
func TokensFor(t *ui.Theme) Tokens {
	if t == nil {
		t = Theme(false)
	}
	mode := ModeOf(t)
	// Avoid misclassifying a host-widened focus ring alone as High Contrast;
	// NewAppearance(HighContrast: true) pairs FocusRingWidth >= 3 with matching
	// high-contrast Scrollbar == TextMuted.
	highContrast := t.FocusRingWidth >= 3 && t.Scrollbar == t.TextMuted
	p := PaletteFor(t)
	return buildTokens(t, p, mode, highContrast, OverlaySurfaceColor(t), nil)
}

// TokensForAppearance resolves the complete semantic token set from an adopted
// Appearance with zero heap allocations, honoring its explicit Options
// (HighContrast, HighContrastDiff, OverlayOpacity) and Editor theme.
func TokensForAppearance(a *Appearance) Tokens {
	if a == nil || a.Theme == nil {
		return TokensFor(nil)
	}
	t := a.Theme
	mode := ModeOf(t)
	highContrast := a.Options.HighContrast
	p := PaletteFor(t)
	return buildTokens(t, p, mode, highContrast, a.Overlay, a.Editor)
}

// TokensForOptions constructs an Appearance from o and returns its resolved Tokens.
// Reuse an adopted Appearance or a window theme to resolve tokens without allocation.
func TokensForOptions(o AppearanceOptions) Tokens {
	return TokensForAppearance(NewAppearance(o))
}

// ToneFromSeed derives a WCAG-verified 10-role Tone from an arbitrary seed color
// for the given appearance mode and High Contrast setting. Use this helper when
// a host supplies custom tag, badge or status colors instead of hardcoding
// ad-hoc .Alpha(...) values.
func ToneFromSeed(seed ui.Color, mode AppearanceMode, highContrast bool) Tone {
	white := ui.Hex("#ffffff")
	black := ui.Hex("#000000")
	baseRef := ui.Hex("#eeede8")
	if mode == AppearanceDark {
		baseRef = ui.Hex("#272725")
	} else if mode == AppearanceBlack {
		baseRef = black
	}
	opaque := ui.Color{R: seed.R, G: seed.G, B: seed.B, A: 255}
	mark := adjustContrast(opaque, baseRef, ContrastNonText, mode != AppearanceLight)

	var surf, surfHover, surfPress, border ui.Color
	switch mode {
	case AppearanceBlack:
		surf = black
		surfHover = black.Mix(mark, .14)
		surfPress = black.Mix(mark, .22)
		border = adjustContrast(mark.Mix(white, .10), black, ContrastNonText, true)
		if highContrast {
			border = adjustContrast(mark.Mix(white, .26), black, 4.5, true)
		}
	case AppearanceDark:
		bAlpha := float32(.42)
		if highContrast {
			bAlpha = .76
		}
		surf = mark.Alpha(.12)
		surfHover = mark.Alpha(.18)
		surfPress = mark.Alpha(.24)
		border = mark.Alpha(bAlpha)
	default:
		bAlpha := float32(.38)
		if highContrast {
			bAlpha = .74
		}
		surf = mark.Alpha(.08)
		surfHover = mark.Alpha(.13)
		surfPress = mark.Alpha(.18)
		border = mark.Alpha(bAlpha)
	}

	worstBg := Composite(surfPress, baseRef)
	if mode == AppearanceBlack {
		worstBg = surfPress
	}
	textCol := adjustContrast(mark, worstBg, ContrastNormalText+0.25, mode != AppearanceLight)
	if mode == AppearanceLight {
		// Also guarantee >= 4.5 on Inset (#eeece6) and Canvas (#f7f6f2).
		insetBg := Composite(surfPress, ui.Hex("#eeece6"))
		textCol = adjustContrast(textCol, insetBg, ContrastNormalText+0.25, false)
	}

	// Derive accessible solid Fill + Hover + Pressed with crisp OnFill ink.
	fill := opaque
	if ContrastRatio(white, fill) < ContrastNormalText+0.3 && ContrastRatio(black, fill) < ContrastNormalText+0.3 {
		fill = adjustContrast(opaque, white, ContrastNormalText+0.35, false)
	}
	onFill := ContrastInk(fill, white, black)
	fillHover := fill.Mix(black, .12)
	fillPress := fill.Mix(black, .22)
	if onFill == black {
		fillHover = fill.Mix(white, .12)
		fillPress = fill.Mix(white, .22)
	}
	// Guarantee Hover/Pressed solid fills also maintain >= 4.5:1 against OnFill.
	if ContrastRatio(onFill, fillHover) < ContrastNormalText {
		fillHover = adjustContrast(fillHover, onFill, ContrastNormalText+0.2, onFill == black)
	}
	if ContrastRatio(onFill, fillPress) < ContrastNormalText {
		fillPress = adjustContrast(fillPress, onFill, ContrastNormalText+0.2, onFill == black)
	}

	return Tone{
		Text:           textCol,
		Mark:           mark,
		Surface:        surf,
		SurfaceHover:   surfHover,
		SurfacePressed: surfPress,
		Border:         border,
		Fill:           fill,
		FillHover:      fillHover,
		FillPressed:    fillPress,
		OnFill:         onFill,
	}
}

func adjustContrast(col, backdrop ui.Color, minRatio float64, lighten bool) ui.Color {
	if ContrastRatio(col, backdrop) >= minRatio {
		return col
	}
	target := ui.Hex("#000000")
	if lighten {
		target = ui.Hex("#ffffff")
	}
	lo, hi := float32(0), float32(1)
	best := target
	for i := 0; i < 16; i++ {
		mid := (lo + hi) * 0.5
		cand := col.Mix(target, mid)
		if ContrastRatio(cand, backdrop) >= minRatio {
			best = cand
			hi = mid
		} else {
			lo = mid
		}
	}
	return best
}

// DiffTokensFor resolves semantic diff colors for an explicit editor backdrop,
// appearance mode, and optional *editor.Theme. Zero fields in ed inherit the
// appearance's verified defaults (matching MyGo editor.Theme resolution) so
// partial custom editor themes never produce zero-alpha diff text.
func DiffTokensFor(backdrop ui.Color, mode AppearanceMode, ed *editor.Theme) DiffTokens {
	// Default verified diff markers (matching MyGo editor defaults, tuned for >= 4.5:1
	// across both Canvas and Base surfaces).
	var added, deleted, modified ui.Color
	switch mode {
	case AppearanceBlack:
		added = ui.Hex("#7be08f")
		deleted = ui.Hex("#ff9691")
		modified = ui.Hex("#88b9f0")
	case AppearanceDark:
		added = ui.Hex("#74d687")
		deleted = ui.Hex("#ff918c")
		modified = ui.Hex("#88b9f0")
	default:
		added = ui.Hex("#196b38")
		deleted = ui.Hex("#a82431")
		modified = ui.Hex("#1d5fa3")
	}
	if ed != nil {
		if ed.Added != (ui.Color{}) {
			added = ed.Added
		}
		if ed.Deleted != (ui.Color{}) {
			deleted = ed.Deleted
		}
		if ed.Modified != (ui.Color{}) {
			modified = ed.Modified
		}
		if ed.Background != (ui.Color{}) {
			backdrop = ed.Background
		}
	}
	if backdrop == (ui.Color{}) {
		if mode == AppearanceBlack {
			backdrop = ui.Hex("#000000")
		} else if mode == AppearanceDark {
			backdrop = ui.Hex("#1e1e1c")
		} else {
			backdrop = ui.Hex("#f7f6f2")
		}
	}

	washAlpha := float32(.11)
	if mode == AppearanceDark {
		washAlpha = .14
	}
	addSurf := added.Alpha(washAlpha)
	delSurf := deleted.Alpha(washAlpha)
	modSurf := modified.Alpha(washAlpha)
	if mode == AppearanceBlack {
		addSurf = ui.Hex("#0d2115")
		delSurf = ui.Hex("#261113")
		modSurf = ui.Hex("#101d2e")
	}

	lighten := mode != AppearanceLight
	// Guarantee >= 4.5:1 on both the composited diff wash and standard Base surface.
	baseCheck := backdrop
	if mode == AppearanceDark && backdrop == ui.Hex("#1e1e1c") {
		baseCheck = ui.Hex("#272725")
	} else if mode == AppearanceLight && backdrop == ui.Hex("#f7f6f2") {
		baseCheck = ui.Hex("#eeede8")
	}
	ensure := func(c, surf ui.Color) ui.Color {
		c = adjustContrast(c, Composite(surf, backdrop), ContrastNormalText+0.1, lighten)
		c = adjustContrast(c, Composite(surf, baseCheck), ContrastNormalText+0.1, lighten)
		return c
	}
	return DiffTokens{
		AddedText:       ensure(added, addSurf),
		AddedSurface:    addSurf,
		DeletedText:     ensure(deleted, delSurf),
		DeletedSurface:  delSurf,
		ModifiedText:    ensure(modified, modSurf),
		ModifiedSurface: modSurf,
	}
}

func buildTokens(t *ui.Theme, p Palette, mode AppearanceMode, highContrast bool, overlay ui.Color, ed *editor.Theme) Tokens {
	white := ui.Hex("#ffffff")
	black := ui.Hex("#000000")
	scrim := black.Alpha(.48)
	scrimSubtle := black.Alpha(.18)
	if mode == AppearanceBlack {
		scrim = black.Alpha(.72)
		scrimSubtle = black.Alpha(.16)
	} else if mode == AppearanceDark {
		scrim = black.Alpha(.58)
		scrimSubtle = black.Alpha(.22)
	}

	// MyGo resolves exact ui.Transparent (zero value) Inverse/InverseText to
	// Text/Background at paint time.
	inverseBg := t.Inverse
	inverseFg := t.InverseText
	if inverseBg == (ui.Color{}) {
		inverseBg = t.Text
	}
	if inverseFg == (ui.Color{}) {
		inverseFg = t.Background
	}

	surface := SurfaceTokens{
		Canvas:      t.Background,
		Base:        t.Surface,
		Inset:       p.Inset,
		Hover:       t.SurfaceHover,
		Pressed:     t.SurfacePressed,
		Overlay:     overlay,
		Scrim:       scrim,
		Inverse:     inverseBg,
		ScrimSubtle: scrimSubtle,
	}
	switch mode {
	case AppearanceBlack:
		// OLED Pure Black: zero dark-gray resting elevation fills; even if a
		// caller set Dark t.Background=#000000 without zeroing t.Surface, keep
		// every resting surface strictly #000000.
		surface.Base = t.Background
		surface.Subtle = t.Background
		surface.Inset = t.Background
		surface.Raised = t.Background
		if overlay.R != 0 || overlay.G != 0 || overlay.B != 0 {
			surface.Overlay = t.Background.Alpha(float32(overlay.A) / 255)
		}
	case AppearanceDark:
		// Monotonic upward elevation: Inset (#191918) < Canvas (#1e1e1c) <
		// Subtle (#232320) < Base (#272725) < Raised (#2a2a27) <= Overlay (#2a2a27).
		if t.Background == ui.Hex("#1e1e1c") && t.Surface == ui.Hex("#272725") {
			surface.Subtle = ui.Hex("#232320")
			surface.Raised = ui.Hex("#2a2a27")
		} else {
			surface.Subtle = t.Background.Mix(t.Surface, .50)
			surface.Raised = t.Surface.Mix(OverlaySurfaceColor(t), .60)
		}
	default:
		// Monotonic brightness toward viewer: Inset (#eeece6) <= Base (#eeede8) <
		// Subtle (#f3f2ed) < Canvas (#f7f6f2) < Raised (#fcfbf9) < Overlay (#ffffff).
		if t.Background == ui.Hex("#f7f6f2") && t.Surface == ui.Hex("#eeede8") {
			surface.Subtle = ui.Hex("#f3f2ed")
			surface.Raised = ui.Hex("#fcfbf9")
		} else {
			surface.Subtle = t.Background.Mix(t.Surface, .45)
			surface.Raised = t.Background.Mix(white, .62)
		}
	}

	border := BorderTokens{
		Base:     t.Border,
		Floating: FloatingBorderColor(t),
	}
	switch mode {
	case AppearanceBlack:
		border.Hairline = ui.Hex("#3d3d3d")
		border.Subtle = ui.Hex("#545454")
		border.Control = ui.Hex("#6b6b6b")
		border.Strong = ui.Hex("#949494")
		if highContrast {
			border.Hairline = ui.Hex("#6b6b6b")
			border.Subtle = ui.Hex("#888888")
			border.Control = ui.Hex("#888888")
			border.Strong = ui.Hex("#c6c6c6")
		}
	case AppearanceDark:
		border.Hairline = t.Border.Alpha(.45)
		border.Subtle = t.Border.Alpha(.65)
		border.Control = ui.Hex("#727068")
		border.Strong = ui.Hex("#85837a")
		border.Floating = t.Border.Mix(white, .08)
		if highContrast {
			border.Hairline = t.Border.Alpha(.72)
			border.Subtle = t.Border
			border.Control = ui.Hex("#9c9a92")
			border.Strong = ui.Hex("#b8b6ad")
		}
	default:
		border.Hairline = t.Border.Alpha(.50)
		border.Subtle = t.Border.Alpha(.72)
		border.Control = ui.Hex("#8c877c")
		border.Strong = ui.Hex("#736f65")
		border.Floating = t.Border.Alpha(.82)
		if highContrast {
			border.Hairline = t.Border.Alpha(.75)
			border.Subtle = t.Border
			border.Control = ui.Hex("#59564e")
			border.Strong = ui.Hex("#44423c")
		}
	}
	if highContrast {
		border.Floating = border.Control
	}

	// Select the preset hierarchy. Its ink is checked against the resolved
	// surfaces below, including the host's choice of primary text.
	text := TextTokens{
		Primary:       t.Text,
		OnAccent:      t.AccentText,
		OnInverse:     inverseFg,
		OnDestructive: p.OnDestructive,
	}
	switch mode {
	case AppearanceBlack:
		text.Secondary = ui.Hex("#c6c6c6")
		text.Tertiary = ui.Hex("#a8a8a8")
		text.Muted = ui.Hex("#949494")
		if highContrast {
			text.Secondary = ui.Hex("#e0e0e0")
			text.Tertiary = ui.Hex("#cacaca")
			text.Muted = ui.Hex("#b5b5b5")
		}
	case AppearanceDark:
		text.Secondary = ui.Hex("#c2bfb6")
		text.Tertiary = ui.Hex("#a8a59c")
		text.Muted = ui.Hex("#9d9a91")
		if highContrast {
			text.Secondary = ui.Hex("#e0e0e0")
			text.Tertiary = ui.Hex("#cacaca")
			text.Muted = ui.Hex("#b5b5b5")
		}
	default:
		text.Secondary = ui.Hex("#525049")
		text.Tertiary = ui.Hex("#5e5b54")
		text.Muted = ui.Hex("#69665e")
		if highContrast {
			text.Secondary = ui.Hex("#22211c")
			text.Tertiary = ui.Hex("#3b3933")
			text.Muted = ui.Hex("#4d4b44")
		}
	}

	disabled := buildDisabledTokens(t, surface, mode, highContrast)
	shadow := buildShadowTokens(mode, black)
	accent := buildAccentTokens(t, p, mode, highContrast, white)
	status := buildStatusTokens(t, p, accent, mode, highContrast, white)

	brand := BrandTokens{
		Primary: p.Brand,
		Surface: accent.Brand.Surface,
		Border:  accent.Brand.Border,
		Text:    accent.Brand.Text,
	}

	// Primary action tokens honor live host overrides of t.Accent while
	// protecting OnPrimary contrast and deriving coherent hover/pressed stops.
	defaultAccent := ui.Hex("#2867a8")
	if t.Dark {
		defaultAccent = ui.Hex("#3875b8")
	}
	primaryFill := t.Accent
	primaryHover := t.AccentHover
	primaryPressed := t.AccentPressed
	onPrimary := t.AccentText
	if primaryFill != defaultAccent {
		if ContrastRatio(onPrimary, primaryFill) < ContrastNormalText {
			onPrimary = ContrastInk(primaryFill, white, black)
		}
		// If caller changed t.Accent without updating hover/pressed presets, derive them.
		defaultHover := ui.Hex("#20598f")
		defaultPressed := ui.Hex("#194b7b")
		if t.Dark {
			defaultHover = ui.Hex("#326caa")
			defaultPressed = ui.Hex("#2c639d")
		}
		if primaryHover == defaultHover {
			mixTarget := black
			if onPrimary == black {
				mixTarget = white
			}
			primaryHover = primaryFill.Mix(mixTarget, .12)
			if ContrastRatio(onPrimary, primaryHover) < ContrastNormalText {
				primaryHover = adjustContrast(primaryHover, onPrimary, ContrastNormalText+0.2, onPrimary == black)
			}
		}
		if primaryPressed == defaultPressed {
			mixTarget := black
			if onPrimary == black {
				mixTarget = white
			}
			primaryPressed = primaryFill.Mix(mixTarget, .22)
			if ContrastRatio(onPrimary, primaryPressed) < ContrastNormalText {
				primaryPressed = adjustContrast(primaryPressed, onPrimary, ContrastNormalText+0.2, onPrimary == black)
			}
		}
	}
	text.OnAccent = onPrimary

	inlineText := ui.Hex("#1f5a99")
	inlineHover := ui.Hex("#174678")
	if mode == AppearanceDark {
		inlineText = ui.Hex("#82b6f0")
		inlineHover = ui.Hex("#a3caf5")
	} else if mode == AppearanceBlack {
		inlineText = ui.Hex("#88b9f0")
		inlineHover = ui.Hex("#abd0f8")
	}
	if primaryFill != defaultAccent {
		inlineText = adjustContrast(primaryFill, surface.Base, ContrastNormalText+0.2, mode != AppearanceLight)
		if mode == AppearanceLight {
			inlineHover = inlineText.Mix(black, .20)
		} else {
			inlineHover = inlineText.Mix(white, .20)
		}
	}

	secBorder := border.Control
	secBorderHover := border.Strong
	secBorderPress := text.Primary
	ghostBorderHover := border.Subtle
	ghostBorderPress := border.Control
	if mode == AppearanceBlack {
		secBorder = border.Base
		secBorderHover = ui.Hex("#a8a8a8")
		secBorderPress = ui.Hex("#dedede")
		ghostBorderHover = ui.Hex("#6b6b6b")
		ghostBorderPress = ui.Hex("#a8a8a8")
		if highContrast {
			secBorder = border.Base
			secBorderHover = ui.Hex("#d4d4d4")
			secBorderPress = white
			ghostBorderHover = ui.Hex("#9c9c9c")
			ghostBorderPress = white
		}
	}

	action := ActionTokens{
		Primary:                primaryFill,
		PrimaryHover:           primaryHover,
		PrimaryPressed:         primaryPressed,
		OnPrimary:              onPrimary,
		InlineText:             inlineText,
		InlineHover:            inlineHover,
		Secondary:              surface.Base,
		SecondaryHover:         surface.Hover,
		SecondaryPressed:       surface.Pressed,
		SecondaryBorder:        secBorder,
		SecondaryBorderHover:   secBorderHover,
		SecondaryBorderPressed: secBorderPress,
		OnSecondary:            text.Primary,
		GhostHover:             surface.Hover,
		GhostPressed:           surface.Pressed,
		GhostBorderHover:       ghostBorderHover,
		GhostBorderPressed:     ghostBorderPress,
		OnGhost:                text.Primary,
		DangerSurface:          status.Danger.Surface,
		DangerSurfaceHover:     status.Danger.SurfaceHover,
		DangerSurfacePressed:   status.Danger.SurfacePressed,
		DangerBorder:           status.Danger.Border,
		DangerText:             status.Danger.Text,
		DangerFill:             status.Danger.Fill,
		OnDangerFill:           status.Danger.OnFill,
	}

	focusRing := t.Focus
	invalidRing := ui.Hex("#b83542")
	switch mode {
	case AppearanceBlack:
		if highContrast {
			// Keep >= 3.0:1 separation above the raised #888888 High Contrast border.
			focusRing = white
		}
		invalidRing = ui.Hex("#f28a92")
	case AppearanceDark:
		invalidRing = ui.Hex("#eb7a82")
	}
	focus := FocusTokens{
		Ring:        focusRing,
		InvalidRing: invalidRing,
		Width:       t.FocusRingWidth,
		Offset:      t.FocusRingOffset,
	}
	if highContrast {
		focus.Halo = focusRing.Alpha(.22)
		focus.InvalidHalo = invalidRing.Alpha(.22)
	}

	// Separate inline text selection (TextSurface) from persistent row/item
	// selection (Surface/SurfaceHover/SurfacePressed). In OLED Pure Black,
	// resting row Surface stays #000000 and relies on Border + Mark.
	var selRow, selHover, selPress, selBorder, selMark, selText, selTrack ui.Color
	switch mode {
	case AppearanceBlack:
		selRow = t.Background
		selHover = ui.Hex("#1c1c1c")
		selPress = ui.Hex("#2b2b2b")
		selBorder = ui.Hex("#a8a8a8")
		if highContrast {
			selBorder = ui.Hex("#d4d4d4")
		}
		selMark = t.Text
		selText = t.Text
		selTrack = primaryFill
	case AppearanceDark:
		selRow = t.Focus.Alpha(.18)
		selHover = t.Focus.Alpha(.26)
		selPress = t.Focus.Alpha(.34)
		selBorder = ui.Hex("#7fb3ed")
		selMark = ui.Hex("#88b9f0")
		selText = text.Primary
		selTrack = primaryFill
	default:
		selRow = primaryFill.Alpha(.12)
		selHover = primaryFill.Alpha(.19)
		selPress = primaryFill.Alpha(.26)
		selBorder = adjustContrast(primaryFill, surface.Base, ContrastNonText+0.2, false)
		selMark = selBorder
		selText = text.Primary
		selTrack = primaryFill
	}
	selection := SelectionTokens{
		TextSurface:    t.Selection,
		Surface:        selRow,
		SurfaceHover:   selHover,
		SurfacePressed: selPress,
		Border:         selBorder,
		Mark:           selMark,
		Text:           selText,
		Track:          selTrack,
	}

	diff := DiffTokensFor(surface.Canvas, mode, ed)

	tokens := Tokens{
		Mode:         mode,
		HighContrast: highContrast,
		Surface:      surface,
		Border:       border,
		Text:         text,
		Disabled:     disabled,
		Brand:        brand,
		Action:       action,
		Status:       status,
		Accent:       accent,
		Focus:        focus,
		Selection:    selection,
		Shadow:       shadow,
		Diff:         diff,
		Progress:     buildProgressTokens(mode, highContrast),
	}
	tokens.adjustNeutralText()
	tokens.Chart = buildChartTokens(mode, highContrast, status, tokens.Text)
	return tokens
}

func buildProgressTokens(mode AppearanceMode, highContrast bool) ProgressTokens {
	switch mode {
	case AppearanceBlack:
		if highContrast {
			return ProgressTokens{Track: ui.Hex("#515151"), Active: ui.Hex("#fafafa"), ActiveDim: ui.Hex("#d4d4d4"), Complete: ui.Hex("#a6a6a6")}
		}
		return ProgressTokens{Track: ui.Hex("#2b2b2b"), Active: ui.Hex("#e0e0e0"), ActiveDim: ui.Hex("#a3a3a3"), Complete: ui.Hex("#6b6b6b")}
	case AppearanceDark:
		if highContrast {
			return ProgressTokens{Track: ui.Hex("#605e56"), Active: ui.Hex("#faf8f3"), ActiveDim: ui.Hex("#dad7ce"), Complete: ui.Hex("#b8b5ab")}
		}
		return ProgressTokens{Track: ui.Hex("#3c3c37"), Active: ui.Hex("#e6e3db"), ActiveDim: ui.Hex("#aea9a0"), Complete: ui.Hex("#7d7b74")}
	default:
		if highContrast {
			return ProgressTokens{Track: ui.Hex("#aaa499"), Active: ui.Hex("#141311"), ActiveDim: ui.Hex("#34322e"), Complete: ui.Hex("#524f49")}
		}
		return ProgressTokens{Track: ui.Hex("#dcd8ce"), Active: ui.Hex("#262522"), ActiveDim: ui.Hex("#5e5b53"), Complete: ui.Hex("#87847b")}
	}
}

func buildDisabledTokens(t *ui.Theme, surface SurfaceTokens, mode AppearanceMode, highContrast bool) DisabledTokens {
	switch mode {
	case AppearanceBlack:
		if highContrast {
			return DisabledTokens{
				Text:    ui.Hex("#888888"),
				Icon:    ui.Hex("#787878"),
				Surface: t.Background,
				Border:  ui.Hex("#474747"),
			}
		}
		return DisabledTokens{
			Text:    ui.Hex("#666666"),
			Icon:    ui.Hex("#585858"),
			Surface: t.Background,
			Border:  ui.Hex("#303030"),
		}
	case AppearanceDark:
		if highContrast {
			return DisabledTokens{
				Text:    ui.Hex("#85837b"),
				Icon:    ui.Hex("#78766f"),
				Surface: surface.Subtle,
				Border:  t.Border.Alpha(.62),
			}
		}
		return DisabledTokens{
			Text:    ui.Hex("#6b6962"),
			Icon:    ui.Hex("#5f5d57"),
			Surface: surface.Subtle,
			Border:  t.Border.Alpha(.45),
		}
	default:
		if highContrast {
			return DisabledTokens{
				Text:    ui.Hex("#737067"),
				Icon:    ui.Hex("#7d7a70"),
				Surface: surface.Subtle,
				Border:  t.Border.Alpha(.72),
			}
		}
		return DisabledTokens{
			Text:    ui.Hex("#8f8b81"),
			Icon:    ui.Hex("#9c988e"),
			Surface: surface.Subtle,
			Border:  t.Border.Alpha(.55),
		}
	}
}

func buildShadowTokens(mode AppearanceMode, black ui.Color) ShadowTokens {
	if mode == AppearanceBlack {
		// OLED Pure Black uses crisp neutral borders instead of shadows.
		return ShadowTokens{}
	}
	if mode == AppearanceDark {
		return ShadowTokens{
			Subtle:   ShadowSpec{X: 0, Y: 1, Blur: 3, Spread: 0, Color: black.Alpha(.24)},
			Card:     ShadowSpec{X: 0, Y: 2, Blur: 8, Spread: 0, Color: black.Alpha(.30)},
			Floating: ShadowSpec{X: 0, Y: 8, Blur: 24, Spread: 0, Color: black.Alpha(.38)},
			Modal:    ShadowSpec{X: 0, Y: 16, Blur: 40, Spread: 0, Color: black.Alpha(.52)},
		}
	}
	return ShadowTokens{
		Subtle:   ShadowSpec{X: 0, Y: 1, Blur: 3, Spread: 0, Color: black.Alpha(.06)},
		Card:     ShadowSpec{X: 0, Y: 2, Blur: 8, Spread: 0, Color: black.Alpha(.08)},
		Floating: ShadowSpec{X: 0, Y: 8, Blur: 24, Spread: 0, Color: black.Alpha(.13)},
		Modal:    ShadowSpec{X: 0, Y: 16, Blur: 40, Spread: 0, Color: black.Alpha(.18)},
	}
}

func buildAccentTokens(t *ui.Theme, p Palette, mode AppearanceMode, highContrast bool, white ui.Color) AccentTokens {
	switch mode {
	case AppearanceBlack:
		return AccentTokens{
			Brand: Tone{
				Text:           ui.Hex("#ef9c80"),
				Mark:           ui.Hex("#d97757"),
				Surface:        t.Background,
				SurfaceHover:   ui.Hex("#241510"),
				SurfacePressed: ui.Hex("#331d16"),
				Border:         ui.Hex("#c4694b"),
				Fill:           ui.Hex("#a64b2e"),
				FillHover:      ui.Hex("#913f25"),
				FillPressed:    ui.Hex("#7d341d"),
				OnFill:         white,
			},
			Blue: Tone{
				Text:           ui.Hex("#8fc0f5"),
				Mark:           ui.Hex("#6ba6eb"),
				Surface:        t.Background,
				SurfaceHover:   ui.Hex("#121c29"),
				SurfacePressed: ui.Hex("#1a293d"),
				Border:         ui.Hex("#5892d6"),
				Fill:           ui.Hex("#2f68a8"),
				FillHover:      ui.Hex("#275a94"),
				FillPressed:    ui.Hex("#204c80"),
				OnFill:         white,
			},
			Indigo: Tone{
				Text:           ui.Hex("#a6b0ff"),
				Mark:           ui.Hex("#8895f7"),
				Surface:        t.Background,
				SurfaceHover:   ui.Hex("#17192e"),
				SurfacePressed: ui.Hex("#212442"),
				Border:         ui.Hex("#717ee0"),
				Fill:           ui.Hex("#4b54b5"),
				FillHover:      ui.Hex("#3f48a1"),
				FillPressed:    ui.Hex("#353d8c"),
				OnFill:         white,
			},
			Purple: Tone{
				Text:           ui.Hex("#cbb8ff"),
				Mark:           ui.Hex("#ad93f7"),
				Surface:        t.Background,
				SurfaceHover:   ui.Hex("#1d162c"),
				SurfacePressed: ui.Hex("#291f40"),
				Border:         ui.Hex("#9378de"),
				Fill:           ui.Hex("#694ab8"),
				FillHover:      ui.Hex("#5b3ea3"),
				FillPressed:    ui.Hex("#4e348f"),
				OnFill:         white,
			},
			Teal: Tone{
				Text:           ui.Hex("#74e0d8"),
				Mark:           ui.Hex("#4cc7be"),
				Surface:        t.Background,
				SurfaceHover:   ui.Hex("#0d2221"),
				SurfacePressed: ui.Hex("#143331"),
				Border:         ui.Hex("#3da9a1"),
				Fill:           ui.Hex("#19736e"),
				FillHover:      ui.Hex("#14635e"),
				FillPressed:    ui.Hex("#0f524e"),
				OnFill:         white,
			},
			Green: Tone{
				Text:           ui.Hex("#98c4aa"),
				Mark:           ui.Hex("#6ea385"),
				Surface:        t.Background,
				SurfaceHover:   ui.Hex("#0f1a14"),
				SurfacePressed: ui.Hex("#16261d"),
				Border:         ui.Hex("#5c8c72"),
				Fill:           ui.Hex("#326349"),
				FillHover:      ui.Hex("#29543d"),
				FillPressed:    ui.Hex("#214532"),
				OnFill:         white,
			},
			Amber: Tone{
				Text:           ui.Hex("#f0cc86"),
				Mark:           ui.Hex("#dfae54"),
				Surface:        t.Background,
				SurfaceHover:   ui.Hex("#241c0d"),
				SurfacePressed: ui.Hex("#332712"),
				Border:         ui.Hex("#c49642"),
				Fill:           ui.Hex("#8c5800"),
				FillHover:      ui.Hex("#7a4c00"),
				FillPressed:    ui.Hex("#694100"),
				OnFill:         white,
			},
			Rose: Tone{
				Text:           ui.Hex("#faa4b7"),
				Mark:           ui.Hex("#eb7891"),
				Surface:        t.Background,
				SurfaceHover:   ui.Hex("#281219"),
				SurfacePressed: ui.Hex("#381923"),
				Border:         ui.Hex("#cf617a"),
				Fill:           ui.Hex("#a83150"),
				FillHover:      ui.Hex("#942845"),
				FillPressed:    ui.Hex("#80203a"),
				OnFill:         white,
			},
		}
	case AppearanceDark:
		bAlpha := float32(.38)
		if highContrast {
			bAlpha = .74
		}
		mkTone := func(txt, mark, fill, fillHover, fillPress ui.Color) Tone {
			return Tone{
				Text:           txt,
				Mark:           mark,
				Surface:        mark.Alpha(.12),
				SurfaceHover:   mark.Alpha(.18),
				SurfacePressed: mark.Alpha(.24),
				Border:         mark.Alpha(bAlpha),
				Fill:           fill,
				FillHover:      fillHover,
				FillPressed:    fillPress,
				OnFill:         white,
			}
		}
		return AccentTokens{
			Brand:  mkTone(ui.Hex("#ef9c80"), p.Brand, ui.Hex("#a64b2e"), ui.Hex("#913f25"), ui.Hex("#7d341d")),
			Blue:   mkTone(ui.Hex("#8fc0f5"), ui.Hex("#6ba6eb"), ui.Hex("#2f68a8"), ui.Hex("#275a94"), ui.Hex("#204c80")),
			Indigo: mkTone(ui.Hex("#a6b0ff"), ui.Hex("#8895f7"), ui.Hex("#4b54b5"), ui.Hex("#3f48a1"), ui.Hex("#353d8c")),
			Purple: mkTone(ui.Hex("#cbb8ff"), ui.Hex("#ad93f7"), ui.Hex("#694ab8"), ui.Hex("#5b3ea3"), ui.Hex("#4e348f")),
			Teal:   mkTone(ui.Hex("#74e0d8"), ui.Hex("#4cc7be"), ui.Hex("#19736e"), ui.Hex("#14635e"), ui.Hex("#0f524e")),
			Green: Tone{
				Text:           ui.Hex("#98c4aa"),
				Mark:           ui.Hex("#6ea385"),
				Surface:        ui.Hex("#6ea385").Alpha(.10),
				SurfaceHover:   ui.Hex("#6ea385").Alpha(.15),
				SurfacePressed: ui.Hex("#6ea385").Alpha(.21),
				Border:         ui.Hex("#6ea385").Alpha(bAlpha),
				Fill:           ui.Hex("#326349"),
				FillHover:      ui.Hex("#29543d"),
				FillPressed:    ui.Hex("#214532"),
				OnFill:         white,
			},
			Amber: mkTone(ui.Hex("#f0cc86"), ui.Hex("#dfae54"), ui.Hex("#8c5800"), ui.Hex("#7a4c00"), ui.Hex("#694100")),
			Rose:  mkTone(ui.Hex("#faa4b7"), ui.Hex("#eb7891"), ui.Hex("#a83150"), ui.Hex("#942845"), ui.Hex("#80203a")),
		}
	default:
		bAlpha := float32(.36)
		if highContrast {
			bAlpha = .74
		}
		mkTone := func(txt, mark, fill, fillHover, fillPress ui.Color) Tone {
			return Tone{
				Text:           txt,
				Mark:           mark,
				Surface:        mark.Alpha(.08),
				SurfaceHover:   mark.Alpha(.13),
				SurfacePressed: mark.Alpha(.18),
				Border:         mark.Alpha(bAlpha),
				Fill:           fill,
				FillHover:      fillHover,
				FillPressed:    fillPress,
				OnFill:         white,
			}
		}
		return AccentTokens{
			Brand:  mkTone(ui.Hex("#873922"), p.Brand, ui.Hex("#9c462c"), ui.Hex("#873b24"), ui.Hex("#73301c")),
			Blue:   mkTone(ui.Hex("#1b5594"), ui.Hex("#2867a8"), ui.Hex("#2867a8"), ui.Hex("#20598f"), ui.Hex("#194b7b")),
			Indigo: mkTone(ui.Hex("#3d429e"), ui.Hex("#4e54b8"), ui.Hex("#474db0"), ui.Hex("#3c419c"), ui.Hex("#323788")),
			Purple: mkTone(ui.Hex("#633ea6"), ui.Hex("#734db8"), ui.Hex("#6a45ad"), ui.Hex("#5b3999"), ui.Hex("#4d2f85")),
			Teal:   mkTone(ui.Hex("#14615c"), ui.Hex("#1b7873"), ui.Hex("#176b66"), ui.Hex("#125c57"), ui.Hex("#0d4d49")),
			Green:  mkTone(ui.Hex("#2b5c42"), ui.Hex("#3c7356"), ui.Hex("#316148"), ui.Hex("#28523c"), ui.Hex("#204431")),
			Amber:  mkTone(ui.Hex("#734600"), ui.Hex("#9e6300"), ui.Hex("#855200"), ui.Hex("#734600"), ui.Hex("#613b00")),
			Rose:   mkTone(ui.Hex("#942343"), ui.Hex("#b83358"), ui.Hex("#a3294c"), ui.Hex("#8f2140"), ui.Hex("#7a1a35")),
		}
	}
}

func buildStatusTokens(t *ui.Theme, p Palette, accent AccentTokens, mode AppearanceMode, highContrast bool, white ui.Color) StatusTokens {
	// Status.Info shares Blue's verified palette and Status.Success shares
	// Green's verified palette while remaining distinct semantic roles.
	var status StatusTokens
	switch mode {
	case AppearanceBlack:
		status = StatusTokens{
			Neutral: Tone{
				Text:           ui.Hex("#c6c6c6"),
				Mark:           ui.Hex("#9e9e9e"),
				Surface:        t.Background,
				SurfaceHover:   ui.Hex("#1c1c1c"),
				SurfacePressed: ui.Hex("#2b2b2b"),
				Border:         ui.Hex("#6b6b6b"),
				Fill:           ui.Hex("#4a4a4a"),
				FillHover:      ui.Hex("#3d3d3d"),
				FillPressed:    ui.Hex("#303030"),
				OnFill:         white,
			},
			Info:    accent.Blue,
			Success: accent.Green,
			Warning: Tone{
				Text:           ui.Hex("#edc782"),
				Mark:           ui.Hex("#d9a954"),
				Surface:        t.Background,
				SurfaceHover:   ui.Hex("#241c0d"),
				SurfacePressed: ui.Hex("#332712"),
				Border:         ui.Hex("#bf9243"),
				Fill:           ui.Hex("#8c5800"),
				FillHover:      ui.Hex("#7a4c00"),
				FillPressed:    ui.Hex("#694100"),
				OnFill:         white,
			},
			Danger: Tone{
				Text:           ui.Hex("#e8a5ab"),
				Mark:           ui.Hex("#d47a82"),
				Surface:        t.Background,
				SurfaceHover:   ui.Hex("#1f1113"),
				SurfacePressed: ui.Hex("#2c171a"),
				Border:         ui.Hex("#ba6c73"),
				Fill:           p.DestructiveFill,
				FillHover:      ui.Hex("#8b373f"),
				FillPressed:    ui.Hex("#782e35"),
				OnFill:         p.OnDestructive,
			},
		}
	case AppearanceDark:
		bAlpha := float32(.36)
		if highContrast {
			bAlpha = .72
		}
		warnMark := ui.Hex("#d9a954")
		dangerMark := ui.Hex("#d47a82")
		status = StatusTokens{
			Neutral: Tone{
				Text:           ui.Hex("#c2bfb6"),
				Mark:           ui.Hex("#9c9990"),
				Surface:        t.Surface,
				SurfaceHover:   t.SurfaceHover,
				SurfacePressed: t.SurfacePressed,
				Border:         t.Border,
				Fill:           ui.Hex("#52514b"),
				FillHover:      ui.Hex("#45443f"),
				FillPressed:    ui.Hex("#383733"),
				OnFill:         white,
			},
			Info:    accent.Blue,
			Success: accent.Green,
			Warning: Tone{
				Text:           ui.Hex("#edc782"),
				Mark:           warnMark,
				Surface:        warnMark.Alpha(.12),
				SurfaceHover:   warnMark.Alpha(.18),
				SurfacePressed: warnMark.Alpha(.24),
				Border:         warnMark.Alpha(bAlpha),
				Fill:           ui.Hex("#8c5800"),
				FillHover:      ui.Hex("#7a4c00"),
				FillPressed:    ui.Hex("#694100"),
				OnFill:         white,
			},
			Danger: Tone{
				Text:           ui.Hex("#e8a5ab"),
				Mark:           dangerMark,
				Surface:        dangerMark.Alpha(.10),
				SurfaceHover:   dangerMark.Alpha(.15),
				SurfacePressed: dangerMark.Alpha(.22),
				Border:         dangerMark.Alpha(bAlpha),
				Fill:           p.DestructiveFill,
				FillHover:      ui.Hex("#8b373f"),
				FillPressed:    ui.Hex("#782e35"),
				OnFill:         p.OnDestructive,
			},
		}
	default:
		bAlpha := float32(.36)
		if highContrast {
			bAlpha = .74
		}
		warnMark := ui.Hex("#9c6200")
		dangerMark := ui.Hex("#ad444e")
		status = StatusTokens{
			Neutral: Tone{
				Text:           ui.Hex("#525049"),
				Mark:           ui.Hex("#6d6a62"),
				Surface:        t.Surface,
				SurfaceHover:   t.SurfaceHover,
				SurfacePressed: t.SurfacePressed,
				Border:         t.Border,
				Fill:           ui.Hex("#5b5953"),
				FillHover:      ui.Hex("#4d4b46"),
				FillPressed:    ui.Hex("#3f3d39"),
				OnFill:         white,
			},
			Info:    accent.Blue,
			Success: accent.Green,
			Warning: Tone{
				Text:           ui.Hex("#754800"),
				Mark:           warnMark,
				Surface:        warnMark.Alpha(.08),
				SurfaceHover:   warnMark.Alpha(.13),
				SurfacePressed: warnMark.Alpha(.18),
				Border:         warnMark.Alpha(bAlpha),
				Fill:           ui.Hex("#875300"),
				FillHover:      ui.Hex("#754700"),
				FillPressed:    ui.Hex("#633c00"),
				OnFill:         white,
			},
			Danger: Tone{
				Text:           ui.Hex("#94323c"),
				Mark:           dangerMark,
				Surface:        dangerMark.Alpha(.08),
				SurfaceHover:   dangerMark.Alpha(.13),
				SurfacePressed: dangerMark.Alpha(.19),
				Border:         dangerMark.Alpha(bAlpha),
				Fill:           p.DestructiveFill,
				FillHover:      ui.Hex("#8b373f"),
				FillPressed:    ui.Hex("#782e35"),
				OnFill:         p.OnDestructive,
			},
		}
	}

	// Honor live host overrides of t.Danger, t.Success, and t.Warning when they
	// diverge from the active preset defaults.
	defDanger, defSuccess, defWarning := ui.Hex("#a6303c"), ui.Hex("#367653"), ui.Hex("#946000")
	if t.Dark {
		defDanger, defSuccess, defWarning = ui.Hex("#ee9da2"), ui.Hex("#86b99c"), ui.Hex("#e0b773")
	}
	if t.Danger != (ui.Color{}) && t.Danger != defDanger {
		status.Danger = ToneFromSeed(t.Danger, mode, highContrast)
	}
	if t.Success != (ui.Color{}) && t.Success != defSuccess {
		status.Success = ToneFromSeed(t.Success, mode, highContrast)
	}
	if t.Warning != (ui.Color{}) && t.Warning != defWarning {
		status.Warning = ToneFromSeed(t.Warning, mode, highContrast)
	}
	return status
}

func buildChartTokens(mode AppearanceMode, highContrast bool, status StatusTokens, text TextTokens) ChartTokens {
	// Axis doubles as tick label ink so it uses Text.Tertiary (>= 4.5:1 on
	// both Canvas and Base across all 12 appearance combinations).
	switch mode {
	case AppearanceBlack:
		grid := ui.Hex("#2e2e2e")
		if highContrast {
			grid = ui.Hex("#4d4d4d")
		}
		return ChartTokens{
			Axis:      text.Tertiary,
			Grid:      grid,
			Cursor:    ui.Hex("#8a8a8a"),
			Baseline:  ui.Hex("#6b6b6b"),
			Live:      status.Success.Mark,
			Threshold: status.Warning.Mark,
			Series: [8]ui.Color{
				ui.Hex("#6ba6eb"), // Sky
				ui.Hex("#64b487"), // Mint
				ui.Hex("#d97757"), // Clay
				ui.Hex("#dfae54"), // Amber
				ui.Hex("#ad93f7"), // Lavender
				ui.Hex("#eb7891"), // Coral
				ui.Hex("#4cc7be"), // Teal
				ui.Hex("#a8cc62"), // Lime
			},
		}
	case AppearanceDark:
		grid := ui.Hex("#41413b").Alpha(.55)
		if highContrast {
			grid = ui.Hex("#888888").Alpha(.55)
		}
		return ChartTokens{
			Axis:      text.Tertiary,
			Grid:      grid,
			Cursor:    ui.Hex("#8f8c84"),
			Baseline:  ui.Hex("#727068"),
			Live:      status.Success.Mark,
			Threshold: status.Warning.Mark,
			Series: [8]ui.Color{
				ui.Hex("#6ba6eb"), // Sky
				ui.Hex("#64b487"), // Mint
				ui.Hex("#d97757"), // Clay
				ui.Hex("#dfae54"), // Amber
				ui.Hex("#ad93f7"), // Lavender
				ui.Hex("#eb7891"), // Coral
				ui.Hex("#4cc7be"), // Teal
				ui.Hex("#a8cc62"), // Lime
			},
		}
	default:
		grid := ui.Hex("#d2cec3").Alpha(.65)
		if highContrast {
			grid = ui.Hex("#666666").Alpha(.55)
		}
		return ChartTokens{
			Axis:      text.Tertiary,
			Grid:      grid,
			Cursor:    ui.Hex("#706d65"),
			Baseline:  ui.Hex("#8c877c"),
			Live:      status.Success.Mark,
			Threshold: status.Warning.Mark,
			Series: [8]ui.Color{
				ui.Hex("#2867a8"), // Sky
				ui.Hex("#2a754f"), // Mint
				ui.Hex("#a64e35"), // Clay
				ui.Hex("#9c6200"), // Amber
				ui.Hex("#6d4ab0"), // Lavender
				ui.Hex("#b83358"), // Coral
				ui.Hex("#1b7873"), // Teal
				ui.Hex("#58751d"), // Lime
			},
		}
	}
}
