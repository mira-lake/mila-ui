package theme

import (
	"github.com/egoist/mygo/ui"
)

var darkChartSeries = [8]ui.Color{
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
			Series: [8]ui.Color{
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

func buildSurfaceTokens(t *ui.Theme, p Palette, mode AppearanceMode, overlay ui.Color) SurfaceTokens {
	white := rgbFFFFFF
	black := rgb000000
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
	if inverseBg == (ui.Color{}) {
		inverseBg = t.Text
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
		if t.Background == rgb1E1E1C && t.Surface == rgb272725 {
			surface.Subtle = rgb232320
			surface.Raised = rgb2A2A27
		} else {
			surface.Subtle = t.Background.Mix(t.Surface, .50)
			surface.Raised = t.Surface.Mix(OverlaySurfaceColor(t), .60)
		}
	default:
		// Monotonic brightness toward viewer: Inset (#eeece6) <= Base (#eeede8) <
		// Subtle (#f3f2ed) < Canvas (#f7f6f2) < Raised (#fcfbf9) < Overlay (#ffffff).
		if t.Background == rgbF7F6F2 && t.Surface == rgbEEEDE8 {
			surface.Subtle = rgbF3F2ED
			surface.Raised = rgbFCFBF9
		} else {
			surface.Subtle = t.Background.Mix(t.Surface, .45)
			surface.Raised = t.Background.Mix(white, .62)
		}
	}
	return surface
}

func buildBorderTokens(t *ui.Theme, mode AppearanceMode, highContrast bool) BorderTokens {
	white := rgbFFFFFF
	border := BorderTokens{
		Base:     t.Border,
		Floating: FloatingBorderColor(t),
	}
	switch mode {
	case AppearanceBlack:
		border.Hairline = rgb3D3D3D
		border.Subtle = rgb545454
		border.Control = rgb6B6B6B
		border.Strong = rgb949494
		if highContrast {
			border.Hairline = rgb6B6B6B
			border.Subtle = rgb888888
			border.Control = rgb888888
			border.Strong = rgbC6C6C6
		}
	case AppearanceDark:
		border.Hairline = t.Border.Alpha(.45)
		border.Subtle = t.Border.Alpha(.65)
		border.Control = rgb727068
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
		border.Control = rgb8C877C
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
	}
	return border
}

func buildTextTokens(t *ui.Theme, p Palette, mode AppearanceMode, highContrast bool) TextTokens {
	inverseFg := t.InverseText
	if inverseFg == (ui.Color{}) {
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
		if highContrast {
			text.Secondary = rgbE0E0E0
			text.Tertiary = rgbCACACA
			text.Muted = rgbB5B5B5
		}
	case AppearanceDark:
		text.Secondary = rgbC2BFB6
		text.Tertiary = rgbA8A59C
		text.Muted = rgb9D9A91
		if highContrast {
			text.Secondary = rgbE0E0E0
			text.Tertiary = rgbCACACA
			text.Muted = rgbB5B5B5
		}
	default:
		text.Secondary = rgb525049
		text.Tertiary = rgb5E5B54
		text.Muted = rgb69665E
		if highContrast {
			text.Secondary = rgb22211C
			text.Tertiary = rgb3B3933
			text.Muted = rgb4D4B44
		}
	}
	return text
}

func buildActionTokens(t *ui.Theme, mode AppearanceMode, highContrast bool, surface SurfaceTokens, border BorderTokens, text TextTokens, status StatusTokens) ActionTokens {
	white := rgbFFFFFF
	black := rgb000000
	// Primary action tokens honor live host overrides of t.Accent while
	// protecting OnPrimary contrast and deriving coherent hover/pressed stops.
	defaultAccent := rgb2867A8
	if t.Dark {
		defaultAccent = rgb3875B8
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
		defaultHover := rgb20598F
		defaultPressed := rgb194B7B
		if t.Dark {
			defaultHover = rgb326CAA
			defaultPressed = rgb2C639D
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

	inlineText := rgb1F5A99
	inlineHover := rgb174678
	if mode == AppearanceDark {
		inlineText = rgb82B6F0
		inlineHover = rgbA3CAF5
	} else if mode == AppearanceBlack {
		inlineText = rgb88B9F0
		inlineHover = rgbABD0F8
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
		secBorderHover = rgbA8A8A8
		secBorderPress = rgbDEDEDE
		ghostBorderHover = rgb6B6B6B
		ghostBorderPress = rgbA8A8A8
		if highContrast {
			secBorder = border.Base
			secBorderHover = rgbD4D4D4
			secBorderPress = white
			ghostBorderHover = rgb9C9C9C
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
	return action
}

func buildFocusTokens(t *ui.Theme, mode AppearanceMode, highContrast bool) FocusTokens {
	white := rgbFFFFFF
	focusRing := t.Focus
	invalidRing := rgbB83542
	switch mode {
	case AppearanceBlack:
		if highContrast {
			// Keep >= 3.0:1 separation above the raised #888888 High Contrast border.
			focusRing = white
		}
		invalidRing = rgbF28A92
	case AppearanceDark:
		invalidRing = rgbEB7A82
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
	return focus
}

func buildSelectionTokens(t *ui.Theme, mode AppearanceMode, highContrast bool, surface SurfaceTokens, text TextTokens, primaryFill ui.Color) SelectionTokens {
	// Separate inline text selection (TextSurface) from persistent row/item
	// selection (Surface/SurfaceHover/SurfacePressed). In OLED Pure Black,
	// resting surfaces remain #000000 while Selection.Surface uses a restrained
	// charcoal fill (#141414) stepping cleanly to hover (#242424) and pressed
	// (#333333) alongside Border + Mark.
	var selRow, selHover, selPress, selBorder, selMark, selText, selTrack ui.Color
	switch mode {
	case AppearanceBlack:
		selRow = rgb141414
		selHover = rgb242424
		selPress = rgb333333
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
	return selection
}
