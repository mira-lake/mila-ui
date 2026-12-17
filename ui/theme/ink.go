package theme

import s "github.com/egoist/mygo/style"

type accentFamilies struct{ light, dark, black [2]AccentTokens }

func (f *accentFamilies) forMode(mode AppearanceMode, hc bool) AccentTokens {
	i := 0
	if hc {
		i = 1
	}
	switch mode {
	case AppearanceBlack:
		return f.black[i]
	case AppearanceDark:
		return f.dark[i]
	default:
		return f.light[i]
	}
}

var moonAccents = func() accentFamilies {
	var f accentFamilies
	for i, hc := range [2]bool{false, true} {
		f.light[i] = buildMoonAccents(colors(false), AppearanceLight, hc, rgbFFFFFF)
		f.dark[i] = buildMoonAccents(colors(true), AppearanceDark, hc, rgbFFFFFF)
	}
	return f
}()

var quietDisabled = DisabledTokens{Text: s.RGB(0x6C, 0x6C, 0x76), Icon: s.RGB(0x66, 0x66, 0x70), Surface: s.RGB(0x1B, 0x1B, 0x20), Border: s.RGB(0x2C, 0x2C, 0x33)}
var quietSelectionText = s.RGB(0xF2, 0xF2, 0xF5)
var mistSelection = s.RGB(0xD2, 0xE5, 0xFA)
var quietBrand = Tone{
	Text: s.RGB(0xD6, 0xD6, 0xDE), Mark: s.RGB(0xC4, 0xC4, 0xCC), Surface: rgbFFFFFF.Alpha(.07), SurfaceHover: rgbFFFFFF.Alpha(.12), SurfacePressed: rgbFFFFFF.Alpha(.18), Border: rgbFFFFFF.Alpha(.36),
	Fill: s.RGB(0xED, 0xED, 0xEF), FillHover: s.RGB(0xDB, 0xDB, 0xDF), FillPressed: s.RGB(0xCC, 0xCC, 0xD1), OnFill: s.RGB(0x0E, 0x0E, 0x10),
}

type inkSeed struct{ mark, text, fill s.Color }

var lightInks = [8]inkSeed{
	{s.RGB(0xBC, 0x52, 0x15), s.RGB(0x8B, 0x3A, 0x0E), s.RGB(0xBC, 0x52, 0x15)},
	{s.RGB(0x20, 0x5E, 0xA6), s.RGB(0x1A, 0x4F, 0x8C), s.RGB(0x20, 0x5E, 0xA6)},
	{s.RGB(0x48, 0x50, 0xA2), s.RGB(0x3C, 0x43, 0x89), s.RGB(0x48, 0x50, 0xA2)},
	{s.RGB(0x5E, 0x40, 0x9D), s.RGB(0x4F, 0x36, 0x85), s.RGB(0x5E, 0x40, 0x9D)},
	{s.RGB(0x24, 0x83, 0x7B), s.RGB(0x19, 0x5F, 0x59), s.RGB(0x24, 0x83, 0x7B)},
	{s.RGB(0x3D, 0x70, 0x45), s.RGB(0x2B, 0x57, 0x33), s.RGB(0x3A, 0x6E, 0x42)},
	{s.RGB(0x9E, 0x76, 0x01), s.RGB(0x66, 0x4D, 0x01), s.RGB(0x8E, 0x6B, 0x01)},
	{s.RGB(0xA0, 0x2F, 0x6F), s.RGB(0x87, 0x28, 0x5E), s.RGB(0xA0, 0x2F, 0x6F)},
}
var darkInks = [8]inkSeed{
	{s.RGB(0xDA, 0x70, 0x2C), s.RGB(0xF4, 0x9D, 0x61), s.RGB(0xA0, 0x44, 0x10)},
	{s.RGB(0x43, 0x85, 0xBE), s.RGB(0x85, 0xB6, 0xD6), s.RGB(0x20, 0x5E, 0xA6)},
	{s.RGB(0x6C, 0x82, 0xC3), s.RGB(0xAC, 0xBC, 0xDD), s.RGB(0x48, 0x50, 0xA2)},
	{s.RGB(0x8B, 0x7E, 0xC8), s.RGB(0xB8, 0xAC, 0xD9), s.RGB(0x5E, 0x40, 0x9D)},
	{s.RGB(0x3A, 0xA9, 0x9F), s.RGB(0x6C, 0xC6, 0xB6), s.RGB(0x1C, 0x6C, 0x66)},
	{s.RGB(0x5C, 0xA8, 0x6E), s.RGB(0x74, 0xC3, 0x85), s.RGB(0x38, 0x72, 0x46)},
	{s.RGB(0xD0, 0xA2, 0x15), s.RGB(0xDF, 0xB4, 0x31), s.RGB(0x8E, 0x6B, 0x01)},
	{rgbA87088, rgbCFA0B4, s.RGB(0xA0, 0x2F, 0x6F)},
}

func inkTones(seeds [8]inkSeed, dark, hc bool) AccentTokens {
	var out AccentTokens
	families := [8]*Tone{&out.Brand, &out.Blue, &out.Indigo, &out.Purple, &out.Teal, &out.Green, &out.Amber, &out.Rose}
	for i, seed := range seeds {
		*families[i] = inkTone(seed, dark, hc)
	}
	if dark {
		out.Green.FillHover = s.RGB(0x30, 0x63, 0x3C)
		out.Green.FillPressed = s.RGB(0x28, 0x54, 0x32)
	} else {
		out.Green.FillHover = s.RGB(0x32, 0x61, 0x39)
		out.Green.FillPressed = s.RGB(0x2A, 0x54, 0x30)
	}
	return out
}

var inkAccents = accentFamilies{black: [2]AccentTokens{blackInks(false), blackInks(true)},
	light: [2]AccentTokens{inkTones(lightInks, false, false), inkTones(lightInks, false, true)},
	dark:  [2]AccentTokens{inkTones(darkInks, true, false), inkTones(darkInks, true, true)}}

func blackInks(hc bool) AccentTokens {
	a := inkTones(darkInks, true, hc)
	a.Green.Mark, a.Green.Text = s.RGB(0x68, 0xB8, 0x7B), s.RGB(0x82, 0xCC, 0x92)
	a.Green.Fill, a.Green.FillHover, a.Green.FillPressed = s.RGB(0x38, 0x74, 0x46), s.RGB(0x30, 0x65, 0x3C), s.RGB(0x28, 0x55, 0x32)
	for _, tone := range [...]*Tone{&a.Brand, &a.Blue, &a.Indigo, &a.Purple, &a.Teal, &a.Green, &a.Amber, &a.Rose} {
		tone.Surface = rgb000000
		tone.SurfaceHover = rgb000000.Mix(tone.Mark, .16)
		tone.SurfacePressed = rgb000000.Mix(tone.Mark, .24)
		tone.Border = tone.Mark.Mix(rgb000000, .1)
		if hc {
			tone.Border = tone.Mark.Mix(rgbFFFFFF, .2)
		}
	}
	return a
}

func inkDanger(mode AppearanceMode, hc bool) Tone {
	mark, text, fill := s.RGB(0xAF, 0x30, 0x29), s.RGB(0x94, 0x28, 0x22), s.RGB(0xAF, 0x30, 0x29)
	if mode == AppearanceDark {
		mark, text, fill = rgbC95B58, rgbED938E, s.RGB(0x94, 0x28, 0x22)
	}
	return inkTone(inkSeed{mark, text, fill}, mode != AppearanceLight, hc)
}

func inkTone(seed inkSeed, dark, hc bool) Tone {
	rest, hover, press, border := float32(.08), float32(.13), float32(.18), float32(.36)
	if dark {
		rest, hover, press, border = .12, .18, .24, .38
	}
	if hc {
		border = .74
	}
	return Tone{Text: seed.text, Mark: seed.mark, Surface: seed.mark.Alpha(rest),
		SurfaceHover: seed.mark.Alpha(hover), SurfacePressed: seed.mark.Alpha(press),
		Border: seed.mark.Alpha(border),
		Fill:   seed.fill, FillHover: seed.fill.Mix(rgb000000, .12), FillPressed: seed.fill.Mix(rgb000000, .22), OnFill: rgbFFFFFF}
}
