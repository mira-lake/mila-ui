package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var darkChartSeries = [8]s.Color{
	rgb6BA6EB, // Sky
	rgb64B487, // Mint
	rgbD97757, // Clay
	rgbDFAE54, // Amber
	rgbAD93F7, // Lavender
	rgbEB7891, // Coral
	rgb4CC7BE, // Teal
	rgbA8CC62, // Lime
}

func buildProgressTokens(mode AppearanceMode, highContrast bool) ProgressTokens {
	switch mode {
	case AppearanceBlack:
		if highContrast {
			return ProgressTokens{Track: rgb515151, Active: rgbFAFAFA, ActiveDim: rgbD4D4D4, Complete: rgbA6A6A6}
		}
		return ProgressTokens{Track: rgb2B2B2B, Active: rgbE0E0E0, ActiveDim: rgbA3A3A3, Complete: rgb6B6B6B}
	case AppearanceDark:
		if highContrast {
			return ProgressTokens{Track: rgb605E56, Active: rgbFAF8F3, ActiveDim: rgbDAD7CE, Complete: rgbB8B5AB}
		}
		return ProgressTokens{Track: rgb3C3C37, Active: rgbE6E3DB, ActiveDim: rgbAEA9A0, Complete: rgb7D7B74}
	default:
		if highContrast {
			return ProgressTokens{Track: rgbAAA499, Active: rgb141311, ActiveDim: rgb34322E, Complete: rgb524F49}
		}
		return ProgressTokens{Track: rgbDCD8CE, Active: rgb262522, ActiveDim: rgb5E5B53, Complete: rgb87847B}
	}
}

func buildDisabledTokens(t *ui.Theme, surface SurfaceTokens, mode AppearanceMode, highContrast bool) DisabledTokens {
	switch mode {
	case AppearanceBlack:
		if highContrast {
			return DisabledTokens{
				Text:    rgb888888,
				Icon:    rgb787878,
				Surface: t.Background,
				Border:  rgb474747,
			}
		}
		return DisabledTokens{
			Text:    rgb666666,
			Icon:    rgb585858,
			Surface: t.Background,
			Border:  rgb303030,
		}
	case AppearanceDark:
		if highContrast {
			return DisabledTokens{
				Text:    rgb85837B,
				Icon:    rgb78766F,
				Surface: surface.Subtle,
				Border:  t.Border.Alpha(.62),
			}
		}
		return DisabledTokens{
			Text:    rgb6B6962,
			Icon:    rgb5F5D57,
			Surface: surface.Subtle,
			Border:  t.Border.Alpha(.45),
		}
	default:
		if highContrast {
			return DisabledTokens{
				Text:    rgb737067,
				Icon:    rgb7D7A70,
				Surface: surface.Subtle,
				Border:  t.Border.Alpha(.72),
			}
		}
		return DisabledTokens{
			Text:    rgb8F8B81,
			Icon:    rgb9C988E,
			Surface: surface.Subtle,
			Border:  t.Border.Alpha(.55),
		}
	}
}

func buildShadowTokens(mode AppearanceMode, black s.Color) ShadowTokens {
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
	subtle := ShadowSpec{X: 0, Y: 1, Blur: 3, Spread: 0, Color: black.Alpha(.06)}
	return ShadowTokens{
		Subtle:      subtle,
		Card:        ShadowSpec{X: 0, Y: 2, Blur: 8, Spread: 0, Color: black.Alpha(.08)},
		Floating:    ShadowSpec{X: 0, Y: 8, Blur: 24, Spread: 0, Color: black.Alpha(.13)},
		Modal:       ShadowSpec{X: 0, Y: 16, Blur: 40, Spread: 0, Color: black.Alpha(.18)},
		LightSubtle: subtle,
	}
}

func buildChartTokens(mode AppearanceMode, highContrast bool, status StatusTokens, text TextTokens) ChartTokens {
	// Axis doubles as tick label ink so it uses Text.Tertiary (>= 4.5:1 on
	// both Canvas and Base across all 12 appearance combinations).
	switch mode {
	case AppearanceBlack:
		grid := rgb2E2E2E
		if highContrast {
			grid = rgb4D4D4D
		}
		return ChartTokens{
			Axis:      text.Tertiary,
			Grid:      grid,
			Cursor:    rgb8A8A8A,
			Baseline:  rgb6B6B6B,
			Live:      status.Success.Mark,
			Threshold: status.Warning.Mark,
			Series:    darkChartSeries,
		}
	case AppearanceDark:
		grid := rgb41413B.Alpha(.55)
		if highContrast {
			grid = rgb888888.Alpha(.55)
		}
		return ChartTokens{
			Axis:      text.Tertiary,
			Grid:      grid,
			Cursor:    rgb8F8C84,
			Baseline:  rgb727068,
			Live:      status.Success.Mark,
			Threshold: status.Warning.Mark,
			Series:    darkChartSeries,
		}
	default:
		grid := rgbD2CEC3.Alpha(.65)
		if highContrast {
			grid = rgb666666.Alpha(.55)
		}
		return ChartTokens{
			Axis:      text.Tertiary,
			Grid:      grid,
			Cursor:    rgb706D65,
			Baseline:  rgb8C877C,
			Live:      status.Success.Mark,
			Threshold: status.Warning.Mark,
			Series: [8]s.Color{
				rgb2867A8, // Sky
				rgb2A754F, // Mint
				rgbA64E35, // Clay
				rgb9C6200, // Amber
				rgb6D4AB0, // Lavender
				rgbB83358, // Coral
				rgb1B7873, // Teal
				rgb58751D, // Lime
			},
		}
	}
}

func buildSurfaceTokens(t *ui.Theme, spec *paletteSpec, p palette, mode AppearanceMode, overlay s.Color) SurfaceTokens {
	white := rgbFFFFFF
	// MyGo resolves unset Inverse/InverseText to Text/Background at paint time.
	inverseBg := t.Inverse
	if !inverseBg.IsSet() {
		inverseBg = t.Text
	}

	surface := SurfaceTokens{
		Canvas:      t.Background,
		Base:        t.Surface,
		Inset:       p.Inset,
		Hover:       t.SurfaceHover,
		Pressed:     t.SurfacePressed,
		Overlay:     overlay,
		Scrim:       spec.scrim,
		Inverse:     inverseBg,
		ScrimSubtle: spec.scrimSubtle,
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
		surface.Overlay = t.Background
		surface.Card = t.Background
		surface.OverlayOpaque = t.Background
	case AppearanceDark:
		// Monotonic upward elevation: Inset (#191918) < Canvas (#1e1e1c) <
		// Subtle (#232320) < Base (#272725) < Raised (#2a2a27) <= Overlay (#2a2a27).
		if t.Background == spec.canvas && t.Surface == spec.base {
			surface.Subtle, surface.Raised = spec.subtle, spec.raised
		} else {
			surface.Subtle = t.Background.Mix(t.Surface, .50)
			surface.Raised = t.Surface.Mix(spec.overlay, .60)
		}
		surface.Card = surface.Base
		surface.OverlayOpaque = opaqueOverlayColor(t, overlay)
	default:
		// Monotonic brightness toward viewer: Inset (#eeece6) <= Base (#eeede8) <
		// Subtle (#f3f2ed) < Canvas (#f7f6f2) < Raised (#fcfbf9) < Overlay (#ffffff).
		if t.Background == spec.canvas && t.Surface == spec.base {
			surface.Subtle, surface.Raised = spec.subtle, spec.raised
		} else {
			surface.Subtle = t.Background.Mix(t.Surface, .45)
			surface.Raised = t.Background.Mix(white, .62)
		}
		surface.Card = surface.Raised
		surface.OverlayOpaque = opaqueOverlayColor(t, overlay)
	}
	return surface
}

func opaqueOverlayColor(t *ui.Theme, overlay s.Color) s.Color {
	if !overlay.IsSet() || overlay == s.Transparent {
		overlay = overlaySurfaceColor(t)
	}
	return WithAlpha8(overlay, 255)
}

func buildBorderTokens(t *ui.Theme, spec *paletteSpec, mode AppearanceMode, highContrast bool) BorderTokens {
	white := rgbFFFFFF
	border := BorderTokens{
		Base:     t.Border,
		Floating: t.Border,
	}
	switch mode {
	case AppearanceBlack:
		border.Hairline = rgb3D3D3D
		border.Subtle = rgb4A4A4A
		border.Control = spec.control
		border.Strong = rgb949494
		border.Floating = oledEdgeFocus
		if highContrast {
			border.Hairline = rgb6B6B6B
			border.Subtle = rgb888888
			border.Control = rgb888888
			border.Strong = rgbC6C6C6
		}
	case AppearanceDark:
		border.Hairline = t.Border.Alpha(.45)
		border.Subtle = t.Border.Alpha(.65)
		border.Control = spec.control
		border.Strong = rgb85837A
		border.Floating = t.Border.Mix(white, .08)
		if highContrast {
			border.Hairline = t.Border.Alpha(.72)
			border.Subtle = t.Border
			border.Control = rgb9C9A92
			border.Strong = rgbB8B6AD
		}
	default:
		border.Hairline = t.Border.Alpha(.50)
		border.Subtle = t.Border.Alpha(.72)
		border.Control = spec.control
		border.Strong = rgb736F65
		border.Floating = t.Border.Alpha(.82)
		if highContrast {
			border.Hairline = t.Border.Alpha(.75)
			border.Subtle = t.Border
			border.Control = rgb59564E
			border.Strong = rgb44423C
		}
	}
	if highContrast {
		border.Floating = border.Control
		if mode == AppearanceBlack {
			border.Floating = border.Strong
		}
	}
	return border
}

func buildTextTokens(t *ui.Theme, p palette, mode AppearanceMode, highContrast bool) TextTokens {
	inverseFg := t.InverseText
	if !inverseFg.IsSet() {
		inverseFg = t.Background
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
		text.Secondary = rgbC6C6C6
		text.Tertiary = rgbA8A8A8
		text.Muted = rgb949494
		text.Faint = rgb6B6B6B
		if highContrast {
			text.Secondary = rgbE0E0E0
			text.Tertiary = rgbCACACA
			text.Muted = rgbB5B5B5
			text.Faint = rgb949494
		}
	case AppearanceDark:
		text.Secondary = rgbC2BFB6
		text.Tertiary = rgbA8A59C
		text.Muted = rgb9D9A91
		text.Faint = rgb77756E
		if highContrast {
			text.Secondary = rgbE0E0E0
			text.Tertiary = rgbCACACA
			text.Muted = rgbB5B5B5
			text.Faint = rgb9D9A91
		}
	default:
		text.Secondary = rgb525049
		text.Tertiary = rgb5E5B54
		text.Muted = rgb69665E
		text.Faint = rgb87847B
		if highContrast {
			text.Secondary = rgb22211C
			text.Tertiary = rgb3B3933
			text.Muted = rgb4D4B44
			text.Faint = rgb69665E
		}
	}
	return text
}

func buildActionTokens(t *ui.Theme, spec *paletteSpec, mode AppearanceMode, highContrast, seededAccent bool, surface SurfaceTokens, border BorderTokens, text TextTokens, status StatusTokens) ActionTokens {
	white := rgbFFFFFF
	states := nativeSolidStates(t)
	native := spec.primaryStates(highContrast)
	customFill := states.Fill != native.Fill
	customHover := states.Hover != native.Hover
	customPressed := states.Pressed != native.Pressed
	if customFill && !seededAccent {
		if !customHover {
			states.Hover = states.Fill
		}
		if !customPressed {
			states.Pressed = states.Fill
		}
	}

	if seededAccent || states != native || spec.actionShades[0].A == 0 {
		states = fitSolidStates(states, t.Dark, surface.contrastReference(t.Dark), controlBoundaryFloor(highContrast))
	}

	secBorder := border.Control
	secBorderHover := border.Strong
	secBorderPress := text.Primary
	ghostBorderHover := border.Subtle
	ghostBorderPress := border.Control
	if mode == AppearanceBlack {
		secBorderHover = border.Strong
		secBorderPress = border.Base
		ghostBorderHover = rgb6B6B6B
		ghostBorderPress = rgbA8A8A8
		if highContrast {
			secBorder = border.Base
			secBorderHover = rgbD4D4D4
			secBorderPress = rgbA8A8A8
			ghostBorderHover = rgb9C9C9C
			ghostBorderPress = rgbD4D4D4
		}
	}

	secHover := surface.Hover
	secPress := surface.Pressed
	ghostHover := surface.Hover
	ghostPress := surface.Pressed
	if mode == AppearanceDark && t.Surface == spec.base {
		if t.SurfaceHover == spec.native.SurfaceHover {
			if spec.ID == PresetMoon {
				secHover = rgb3C3C38
				ghostHover = rgb363632
			} else {
				secHover = surface.Base.Mix(white, .12)
				ghostHover = surface.Base.Mix(white, .09)
			}
		}
		if t.SurfacePressed == spec.native.SurfacePressed {
			if spec.ID == PresetMoon {
				secPress = rgb4C4C47
				ghostPress = rgb464641
			} else {
				secPress = surface.Base.Mix(white, .20)
				ghostPress = surface.Base.Mix(white, .16)
			}
		}
	}

	// resolveAccentInks sets the final inline colors for a custom accent or focus.
	action := ActionTokens{
		Primary:                states.Fill,
		PrimaryHover:           states.Hover,
		PrimaryPressed:         states.Pressed,
		OnPrimary:              states.Ink,
		InlineText:             spec.inlineText,
		InlineHover:            spec.inlineHover,
		Secondary:              surface.Base,
		SecondaryHover:         secHover,
		SecondaryPressed:       secPress,
		SecondaryBorder:        secBorder,
		SecondaryBorderHover:   secBorderHover,
		SecondaryBorderPressed: secBorderPress,
		OnSecondary:            text.Primary,
		GhostHover:             ghostHover,
		GhostPressed:           ghostPress,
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
	baseBg, overlayBg, minRatio := primaryActionBorderBackdrops(mode, highContrast, surface)
	action.PrimaryBorder = nativeFitter.ActionBorder(action.Primary, baseBg, overlayBg, minRatio, border.Strong)
	action.PrimaryBorderHover = nativeFitter.ActionBorder(action.PrimaryHover, baseBg, overlayBg, minRatio, border.Strong)
	action.PrimaryBorderPressed = nativeFitter.ActionBorder(action.PrimaryPressed, baseBg, overlayBg, minRatio, border.Strong)
	return action
}

func buildFocusTokens(t *ui.Theme, spec *paletteSpec, traits AppearanceTraits, highContrast bool) FocusTokens {
	focusRing := t.Focus
	invalidRing := spec.invalidRing
	if traits.StrokeElevation && highContrast {
		// Keep >= 3.0:1 separation above the raised #888888 High Contrast border.
		focusRing = rgbFFFFFF
	}
	compactWidth := BorderWidthBase
	if t.FocusRingWidth > BorderWidthStrong {
		compactWidth = t.FocusRingWidth
	}
	focus := FocusTokens{
		Ring:         focusRing,
		InvalidRing:  invalidRing,
		Width:        t.FocusRingWidth,
		Offset:       t.FocusRingOffset,
		CompactWidth: compactWidth,
	}
	if traits.FocusHalo {
		focus.Halo = focusRing.Alpha(.22)
		focus.InvalidHalo = invalidRing.Alpha(.22)
	}
	return focus
}

func buildSelectionTokens(t *ui.Theme, mode AppearanceMode, highContrast bool, surface SurfaceTokens, text TextTokens, primaryFill s.Color) SelectionTokens {
	// Separate inline text selection (TextSurface) from persistent row/item
	// selection (Surface/SurfaceHover/SurfacePressed). In OLED Pure Black,
	// resting surfaces remain #000000 while Selection.Surface holds charcoal
	// (#303030) above hover (#242424) and well separated from depressed press
	// (#161616), lifting on hover (#3D3D3D) and compressing on press (#202020)
	// alongside Border + Mark.
	var selRow, selHover, selPress, selBorder, selMark, selText, selTrack s.Color
	switch mode {
	case AppearanceBlack:
		selRow = rgb303030
		selHover = rgb3D3D3D
		selPress = rgb202020
		selBorder = rgbA8A8A8
		if highContrast {
			selBorder = rgbD4D4D4
		}
		selMark = t.Text
		selText = t.Text
		selTrack = primaryFill
	case AppearanceDark:
		selRow = t.Focus.Alpha(.18)
		selHover = t.Focus.Alpha(.26)
		selPress = t.Focus.Alpha(.34)
		selBorder = rgb7FB3ED
		selMark = rgb88B9F0
		selText = text.Primary
		selTrack = primaryFill
	default:
		selRow = primaryFill.Alpha(.21)
		selHover = primaryFill.Alpha(.27)
		selPress = primaryFill.Alpha(.33)
		selBorder = adjustContrast(primaryFill, surface.Base, ContrastNonText+0.2, false)
		if highContrast {
			// The border also meets the selected face. Apply the same floor when
			// an explicit accent reproduces the preset's native action colors.
			selBorder = adjustContrast(selBorder, Composite(selRow, surface.Base), ContrastNormalText, false)
		}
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
	return selection
}

// populateDerivedRoles fills semantic border, surface, and selection convenience
// roles after primary neutral text and translucent overlay contrast adjustments
// have settled.
func populateDerivedRoles(tok *Tokens) {
	traits := tok.Traits
	border := &tok.Border
	if traits.StrongBorders {
		border.Separator = border.Base
		border.Quiet = border.Base
		border.ControlInset = border.Control
	} else {
		border.Separator = border.Hairline
		border.Quiet = border.Subtle
		border.ControlInset = border.Subtle
	}
	if traits.StrokeElevation {
		if tok.HighContrast {
			border.Frame = border.Base
			border.FrameHover = border.Strong
			border.FrameFocus = tok.Focus.Ring
		} else {
			border.Frame = oledEdgeRest
			border.FrameHover = oledEdgeHover
			border.FrameFocus = oledEdgeFocus
		}
	} else if tok.HighContrast {
		border.Frame = border.Base
		border.FrameHover = border.Control
		border.FrameFocus = border.Strong
	} else {
		border.Frame = border.Subtle
		border.FrameHover = border.Base
		border.FrameFocus = border.Strong
	}
	if tok.Mode == AppearanceDark {
		border.TopHighlight = rgbFFFFFF.Alpha(.05)
	} else {
		border.TopHighlight = s.Transparent
	}

	surf := &tok.Surface
	switch tok.Mode {
	case AppearanceBlack:
		if tok.HighContrast {
			surf.Well = surf.Canvas.Mix(tok.Text.Primary, .36)
			surf.WellHighlight = surf.Canvas.Mix(tok.Text.Primary, .46)
		} else {
			surf.Well = surf.Canvas.Mix(tok.Text.Primary, .13)
			surf.WellHighlight = surf.Canvas.Mix(tok.Text.Primary, .195)
		}
		surf.ActivePill = tok.Selection.Surface
	case AppearanceDark:
		if tok.HighContrast {
			surf.Well = surf.Raised.Mix(tok.Text.Primary, .16)
			surf.WellHighlight = surf.Raised.Mix(tok.Text.Primary, .26)
		} else {
			surf.Well = surf.Raised.Mix(tok.Text.Primary, .08)
			surf.WellHighlight = surf.Raised.Mix(tok.Text.Primary, .15)
		}
		surf.ActivePill = Composite(tok.Selection.Surface, surf.Raised)
	default:
		if tok.HighContrast {
			surf.Well = surf.Base.Mix(tok.Text.Primary, .16)
			surf.WellHighlight = surf.Base.Mix(tok.Text.Primary, .08)
		} else {
			surf.Well = surf.Base.Mix(tok.Text.Primary, .08)
			surf.WellHighlight = surf.Base.Mix(tok.Text.Primary, .03)
		}
		surf.ActivePill = surf.Raised
	}

	sel := &tok.Selection
	if traits.StrongBorders {
		sel.Outline = sel.Border
	} else {
		sel.Outline = s.Transparent
	}
	if traits.FlatRestingSurfaces {
		sel.MatchSurface = surf.Canvas.Mix(tok.Text.Primary, .30)
		sel.ControlFill = tok.Text.Primary
		sel.ControlInk = surf.Canvas
	} else {
		sel.MatchSurface = sel.TextSurface
		sel.ControlFill = tok.Action.Primary
		sel.ControlInk = tok.Action.OnPrimary
	}
}
