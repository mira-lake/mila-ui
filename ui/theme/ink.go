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

var quietDisabled = DisabledTokens{Text: s.Hex("#6C6C76"), Icon: s.Hex("#666670"), Surface: s.Hex("#1B1B20"), Border: s.Hex("#2C2C33")}
var quietSelectionText = s.Hex("#F2F2F5")
var mistSelection = s.Hex("#D2E5FA")
var quietBrand = Tone{
	Text: s.Hex("#D6D6DE"), Mark: s.Hex("#C4C4CC"), Surface: rgbFFFFFF.Alpha(.07), SurfaceHover: rgbFFFFFF.Alpha(.12), SurfacePressed: rgbFFFFFF.Alpha(.18), Border: rgbFFFFFF.Alpha(.36),
	Fill: s.Hex("#EDEDEF"), FillHover: s.Hex("#DBDBDF"), FillPressed: s.Hex("#CCCCD1"), OnFill: s.Hex("#0E0E10"),
}

type inkSeed struct{ mark, text, fill s.Color }

var lightInks = [8]inkSeed{
	{s.Hex("#BC5215"), s.Hex("#8B3A0E"), s.Hex("#BC5215")},
	{s.Hex("#205EA6"), s.Hex("#1A4F8C"), s.Hex("#205EA6")},
	{s.Hex("#4850A2"), s.Hex("#3C4389"), s.Hex("#4850A2")},
	{s.Hex("#5E409D"), s.Hex("#4F3685"), s.Hex("#5E409D")},
	{s.Hex("#24837B"), s.Hex("#195F59"), s.Hex("#24837B")},
	{s.Hex("#3D7045"), s.Hex("#2B5733"), s.Hex("#3A6E42")},
	{s.Hex("#9E7601"), s.Hex("#664D01"), s.Hex("#8E6B01")},
	{s.Hex("#A02F6F"), s.Hex("#87285E"), s.Hex("#A02F6F")},
}
var darkInks = [8]inkSeed{
	{s.Hex("#DA702C"), s.Hex("#F49D61"), s.Hex("#A04410")},
	{s.Hex("#4385BE"), s.Hex("#85B6D6"), s.Hex("#205EA6")},
	{s.Hex("#6C82C3"), s.Hex("#ACBCDD"), s.Hex("#4850A2")},
	{s.Hex("#8B7EC8"), s.Hex("#B8ACD9"), s.Hex("#5E409D")},
	{s.Hex("#3AA99F"), s.Hex("#6CC6B6"), s.Hex("#1C6C66")},
	{s.Hex("#5CA86E"), s.Hex("#74C385"), s.Hex("#387246")},
	{s.Hex("#D0A215"), s.Hex("#DFB431"), s.Hex("#8E6B01")},
	{rgbA87088, rgbCFA0B4, s.Hex("#A02F6F")},
}

func inkTones(seeds [8]inkSeed, dark, hc bool) AccentTokens {
	var out AccentTokens
	families := [8]*Tone{&out.Brand, &out.Blue, &out.Indigo, &out.Purple, &out.Teal, &out.Green, &out.Amber, &out.Rose}
	for i, seed := range seeds {
		*families[i] = inkTone(seed, dark, hc)
	}
	if dark {
		out.Green.FillHover = s.Hex("#30633C")
		out.Green.FillPressed = s.Hex("#285432")
	} else {
		out.Green.FillHover = s.Hex("#326139")
		out.Green.FillPressed = s.Hex("#2A5430")
	}
	return out
}

var inkAccents = accentFamilies{black: [2]AccentTokens{blackInks(false), blackInks(true)},
	light: [2]AccentTokens{inkTones(lightInks, false, false), inkTones(lightInks, false, true)},
	dark:  [2]AccentTokens{inkTones(darkInks, true, false), inkTones(darkInks, true, true)}}

func blackInks(hc bool) AccentTokens {
	a := inkTones(darkInks, true, hc)
	a.Green.Mark, a.Green.Text = s.Hex("#68B87B"), s.Hex("#82CC92")
	a.Green.Fill, a.Green.FillHover, a.Green.FillPressed = s.Hex("#387446"), s.Hex("#30653C"), s.Hex("#285532")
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
	mark, text, fill := s.Hex("#AF3029"), s.Hex("#942822"), s.Hex("#AF3029")
	if mode == AppearanceDark {
		mark, text, fill = rgbC95B58, rgbED938E, s.Hex("#942822")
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
