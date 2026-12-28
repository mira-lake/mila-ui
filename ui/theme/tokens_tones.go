package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/designcore"
)

// ToneFromSeed derives a coordinated tone for the resolved appearance.
func (tok Tokens) ToneFromSeed(seed s.Color) Tone {
	mode := tok.Mode.normalized()
	ref := tok.Surface.inkContrastReference(mode != AppearanceLight)
	tone := toneFromSeed(seed, mode, tok.HighContrast, ref)
	floor := tok.floatingTextFloor()
	// A bright wash on a custom dark surface may leave even white below AA.
	if mode == AppearanceDark && (floor > ContrastNormalText ||
		ContrastRatio(rgbFFFFFF, ref) >= floor && ContrastRatio(rgbFFFFFF, Composite(tone.SurfacePressed, ref)) < floor) {
		opacity := designcore.WashOpacity(channels(tone.SurfacePressed), channels(ref), channels(rgbFFFFFF), floor)
		tone.Surface = tone.Surface.Alpha(opacity)
		tone.SurfaceHover = tone.SurfaceHover.Alpha(opacity)
		tone.SurfacePressed = tone.SurfacePressed.Alpha(opacity)
		tone.Text = adjustContrast(tone.Text, Composite(tone.SurfacePressed, ref), floor, true)
	}
	return tone
}

func toneFromSeed(seed s.Color, mode AppearanceMode, highContrast bool, baseRef s.Color) Tone {
	white, black := rgbFFFFFF, rgb000000
	opaque := WithAlpha8(seed, 255)
	mark := adjustContrast(opaque, baseRef, ContrastNonText, mode != AppearanceLight)

	var surf, surfHover, surfPress, border s.Color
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

	mark = adjustContrast(mark, worstBg, ContrastNonText, mode != AppearanceLight)
	states := fitSolidStates(solidStates{Fill: opaque, Ink: ContrastPole(opaque)}, mode != AppearanceLight, s.Color{}, 0)

	return Tone{
		Text:           textCol,
		Mark:           mark,
		Surface:        surf,
		SurfaceHover:   surfHover,
		SurfacePressed: surfPress,
		Border:         border,
		Fill:           states.Fill,
		FillHover:      states.Hover,
		FillPressed:    states.Pressed,
		OnFill:         states.Ink,
	}
}

// DiffTokensFor resolves semantic diff colors for an explicit editor backdrop,
// appearance mode, and optional *editor.Theme. Zero fields in ed inherit the
// appearance's verified defaults (matching MyGo editor.Theme resolution) so
// partial custom editor themes never produce zero-alpha diff text.
func DiffTokensFor(backdrop s.Color, mode AppearanceMode, ed *editor.Theme) DiffTokens {
	mode = mode.normalized()
	spec := resolveSpec(mode, PresetMoon)
	for i := range builtinSpecs {
		p := &builtinSpecs[i]
		if p.Mode == mode && p.canvas == backdrop {
			spec = p
			break
		}
	}
	return diffTokensFor(backdrop, spec.base, mode, editorDiffPalette(ed))
}

// Only these editor colors contribute to the resolved tokens and snapshot key.
type diffPalette struct {
	added, deleted, modified, background s.Color
}

func editorDiffPalette(ed *editor.Theme) diffPalette {
	if ed == nil {
		return diffPalette{}
	}
	return diffPalette{ed.Added, ed.Deleted, ed.Modified, ed.Background}
}

func diffTokensFor(backdrop, base s.Color, mode AppearanceMode, ed diffPalette) DiffTokens {
	// Default verified diff markers (matching MyGo editor defaults, tuned for >= 4.5:1
	// across both Canvas and Base surfaces).
	var added, deleted, modified s.Color
	switch mode {
	case AppearanceBlack:
		added = rgb7BE08F
		deleted = rgbFF9691
		modified = rgb88B9F0
	case AppearanceDark:
		added = rgb74D687
		deleted = rgbFF918C
		modified = rgb88B9F0
	default:
		added = rgb196B38
		deleted = rgbA82431
		modified = rgb1D5FA3
	}
	if ed.added.A != 0 {
		added = ed.added
	}
	if ed.deleted.A != 0 {
		deleted = ed.deleted
	}
	if ed.modified.A != 0 {
		modified = ed.modified
	}
	if ed.background.A != 0 {
		backdrop = ed.background
	}
	if backdrop.A == 0 {
		backdrop = base
	}

	washAlpha := float32(.11)
	if mode == AppearanceDark {
		washAlpha = .14
	}
	addSurf := added.Alpha(washAlpha)
	delSurf := deleted.Alpha(washAlpha)
	modSurf := modified.Alpha(washAlpha)
	if mode == AppearanceBlack {
		addSurf = rgb0D2115
		delSurf = rgb261113
		modSurf = rgb101D2E
	}

	// Prefer the actual editor when opposite polarities have no shared AA ink.
	ensure := func(c, surf s.Color) s.Color {
		editorFace, baseFace := Composite(surf, backdrop), Composite(surf, base)
		lightInk := mode != AppearanceLight
		const target = ContrastNormalText + .1
		ink := adjustContrast(c, editorFace, target, lightInk)
		ink = adjustContrast(ink, baseFace, target, lightInk)
		if ContrastRatio(ink, editorFace) >= ContrastNormalText && ContrastRatio(ink, baseFace) >= ContrastNormalText {
			return ink
		}
		var faces [2]designcore.Backdrop
		backgrounds := appendTextBackdrops(faces[:0], base, editorFace, baseFace)
		if shared := fitTextInk(c, backgrounds, lightInk); meetsTextContrast(shared, backgrounds) {
			return shared
		}
		// Keep the semantic hue when no common ink exists. The best
		// compromise gray may be the same for every diff marker.
		return fitTextInk(c, backgrounds[:1], lightInk)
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

func buildMoonAccents(p palette, mode AppearanceMode, highContrast bool, white s.Color) AccentTokens {
	switch mode {
	case AppearanceDark:
		bAlpha := float32(.38)
		if highContrast {
			bAlpha = .74
		}
		mkTone := func(txt, mark, fill, fillHover, fillPress s.Color) Tone {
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
			Brand:  mkTone(rgbEF9C80, p.Brand, rgbA64B2E, rgb913F25, rgb7D341D),
			Blue:   mkTone(rgb8FC0F5, rgb6BA6EB, rgb2F68A8, rgb275A94, rgb204C80),
			Indigo: mkTone(rgbA6B0FF, rgb8895F7, rgb4B54B5, rgb3F48A1, rgb353D8C),
			Purple: mkTone(rgbCBB8FF, rgbAD93F7, rgb694AB8, rgb5B3EA3, rgb4E348F),
			Teal:   mkTone(rgb74E0D8, rgb4CC7BE, rgb19736E, rgb14635E, rgb0F524E),
			Green: Tone{
				Text:           rgb98C4AA,
				Mark:           rgb6EA385,
				Surface:        rgb6EA385.Alpha(.10),
				SurfaceHover:   rgb6EA385.Alpha(.15),
				SurfacePressed: rgb6EA385.Alpha(.21),
				Border:         rgb6EA385.Alpha(bAlpha),
				Fill:           rgb326349,
				FillHover:      rgb29543D,
				FillPressed:    rgb214532,
				OnFill:         white,
			},
			Amber: mkTone(rgbF0CC86, rgbDFAE54, rgb8C5800, rgb7A4C00, rgb694100),
			Rose:  mkTone(rgbCFA0B4, rgbA87088, rgbA83150, rgb942845, rgb80203A),
		}
	default:
		bAlpha := float32(.36)
		if highContrast {
			bAlpha = .74
		}
		mkTone := func(txt, mark, fill, fillHover, fillPress s.Color) Tone {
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
			Brand:  mkTone(rgb873922, p.Brand, rgb9C462C, rgb873B24, rgb73301C),
			Blue:   mkTone(rgb1B5594, rgb2867A8, rgb2867A8, rgb20598F, rgb194B7B),
			Indigo: mkTone(rgb3D429E, rgb4E54B8, rgb474DB0, rgb3C419C, rgb323788),
			Purple: mkTone(rgb633EA6, rgb734DB8, rgb6A45AD, rgb5B3999, rgb4D2F85),
			Teal:   mkTone(rgb14615C, rgb1B7873, rgb176B66, rgb125C57, rgb0D4D49),
			Green:  mkTone(rgb2B5C42, rgb3C7356, rgb316148, rgb28523C, rgb204431),
			Amber:  mkTone(rgb734600, rgb9E6300, rgb855200, rgb734600, rgb613B00),
			Rose:   mkTone(rgb942343, rgbB83358, rgbA3294C, rgb8F2140, rgb7A1A35),
		}
	}
}

func buildStatusTokens(t *ui.Theme, p palette, accent AccentTokens, mode AppearanceMode, highContrast bool, white s.Color) StatusTokens {
	// Status.Info shares Blue's verified palette and Status.Success shares
	// Green's verified palette while remaining distinct semantic roles.
	var status StatusTokens
	switch mode {
	case AppearanceBlack:
		status = StatusTokens{
			Neutral: Tone{
				Text:           rgbC6C6C6,
				Mark:           rgb9E9E9E,
				Surface:        t.Background,
				SurfaceHover:   rgb242424,
				SurfacePressed: rgb161616,
				Border:         rgb6B6B6B,
				Fill:           rgb4A4A4A,
				FillHover:      rgb3D3D3D,
				FillPressed:    rgb303030,
				OnFill:         white,
			},
			Info:    accent.Blue,
			Success: accent.Green,
			Warning: Tone{
				Text:           rgbEDC782,
				Mark:           rgbD9A954,
				Surface:        t.Background,
				SurfaceHover:   rgb241C0D,
				SurfacePressed: rgb332712,
				Border:         rgbBF9243,
				Fill:           rgb8C5800,
				FillHover:      rgb7A4C00,
				FillPressed:    rgb694100,
				OnFill:         white,
			},
			Danger: Tone{
				Text:           rgbED938E,
				Mark:           rgbC95B58,
				Surface:        t.Background,
				SurfaceHover:   rgb261315,
				SurfacePressed: rgb160A0B,
				Border:         rgbC95B58,
				Fill:           p.DestructiveFill,
				FillHover:      rgb8B373F,
				FillPressed:    rgb782E35,
				OnFill:         p.OnDestructive,
			},
		}
	case AppearanceDark:
		bAlpha := float32(.36)
		if highContrast {
			bAlpha = .72
		}
		warnMark := rgbD9A954
		dangerMark := rgbC95B58
		status = StatusTokens{
			Neutral: Tone{
				Text:           rgbC2BFB6,
				Mark:           rgb9C9990,
				Surface:        t.Surface,
				SurfaceHover:   t.SurfaceHover,
				SurfacePressed: t.SurfacePressed,
				Border:         t.Border,
				Fill:           rgb52514B,
				FillHover:      rgb45443F,
				FillPressed:    rgb383733,
				OnFill:         white,
			},
			Info:    accent.Blue,
			Success: accent.Green,
			Warning: Tone{
				Text:           rgbEDC782,
				Mark:           warnMark,
				Surface:        warnMark.Alpha(.12),
				SurfaceHover:   warnMark.Alpha(.18),
				SurfacePressed: warnMark.Alpha(.24),
				Border:         warnMark.Alpha(bAlpha),
				Fill:           rgb8C5800,
				FillHover:      rgb7A4C00,
				FillPressed:    rgb694100,
				OnFill:         white,
			},
			Danger: Tone{
				Text:           rgbED938E,
				Mark:           dangerMark,
				Surface:        dangerMark.Alpha(.10),
				SurfaceHover:   dangerMark.Alpha(.15),
				SurfacePressed: dangerMark.Alpha(.22),
				Border:         dangerMark.Alpha(bAlpha),
				Fill:           p.DestructiveFill,
				FillHover:      rgb8B373F,
				FillPressed:    rgb782E35,
				OnFill:         p.OnDestructive,
			},
		}
	default:
		bAlpha := float32(.36)
		if highContrast {
			bAlpha = .74
		}
		warnMark := rgb9C6200
		dangerMark := rgbAD444E
		status = StatusTokens{
			Neutral: Tone{
				Text:           rgb525049,
				Mark:           rgb6D6A62,
				Surface:        t.Surface,
				SurfaceHover:   t.SurfaceHover,
				SurfacePressed: t.SurfacePressed,
				Border:         t.Border,
				Fill:           rgb5B5953,
				FillHover:      rgb4D4B46,
				FillPressed:    rgb3F3D39,
				OnFill:         white,
			},
			Info:    accent.Blue,
			Success: accent.Green,
			Warning: Tone{
				Text:           rgb754800,
				Mark:           warnMark,
				Surface:        warnMark.Alpha(.08),
				SurfaceHover:   warnMark.Alpha(.13),
				SurfacePressed: warnMark.Alpha(.18),
				Border:         warnMark.Alpha(bAlpha),
				Fill:           rgb875300,
				FillHover:      rgb754700,
				FillPressed:    rgb633C00,
				OnFill:         white,
			},
			Danger: Tone{
				Text:           rgb94323C,
				Mark:           dangerMark,
				Surface:        dangerMark.Alpha(.08),
				SurfaceHover:   dangerMark.Alpha(.13),
				SurfacePressed: dangerMark.Alpha(.19),
				Border:         dangerMark.Alpha(bAlpha),
				Fill:           p.DestructiveFill,
				FillHover:      rgb8B373F,
				FillPressed:    rgb782E35,
				OnFill:         p.OnDestructive,
			},
		}
	}

	if mode == AppearanceBlack && highContrast {
		for _, tone := range [...]*Tone{&status.Neutral, &status.Warning, &status.Danger} {
			tone.Border = tone.Mark.Mix(white, .2)
		}
	}
	return status
}
