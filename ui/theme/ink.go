package theme

import "github.com/egoist/mygo/ui"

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
		f.light[i] = buildMoonAccents(Colors(false), AppearanceLight, hc, rgbFFFFFF)
		f.dark[i] = buildMoonAccents(Colors(true), AppearanceDark, hc, rgbFFFFFF)
	}
	return f
}()

var quietDisabled = DisabledTokens{Text: ui.Hex("#6C6C76"), Icon: ui.Hex("#666670"), Surface: ui.Hex("#1B1B20"), Border: ui.Hex("#2C2C33")}
var quietSelectionText = ui.Hex("#F2F2F5")
var mistSelection = ui.Hex("#D2E5FA")
var quietBrand = Tone{
	Text: ui.Hex("#D6D6DE"), Mark: ui.Hex("#C4C4CC"), Surface: rgbFFFFFF.Alpha(.07), SurfaceHover: rgbFFFFFF.Alpha(.12), SurfacePressed: rgbFFFFFF.Alpha(.18), Border: rgbFFFFFF.Alpha(.36),
	Fill: ui.Hex("#EDEDEF"), FillHover: ui.Hex("#DBDBDF"), FillPressed: ui.Hex("#CCCCD1"), OnFill: ui.Hex("#0E0E10"),
}

type inkSeed struct{ mark, text, fill ui.Color }

var lightInks = [8]inkSeed{
	{ui.Hex("#BC5215"), ui.Hex("#8B3A0E"), ui.Hex("#BC5215")},
	{ui.Hex("#205EA6"), ui.Hex("#1A4F8C"), ui.Hex("#205EA6")},
	{ui.Hex("#4850A2"), ui.Hex("#3C4389"), ui.Hex("#4850A2")},
	{ui.Hex("#5E409D"), ui.Hex("#4F3685"), ui.Hex("#5E409D")},
	{ui.Hex("#24837B"), ui.Hex("#195F59"), ui.Hex("#24837B")},
	{ui.Hex("#3D7045"), ui.Hex("#2B5733"), ui.Hex("#3A6E42")},
	{ui.Hex("#9E7601"), ui.Hex("#664D01"), ui.Hex("#8E6B01")},
	{ui.Hex("#A02F6F"), ui.Hex("#87285E"), ui.Hex("#A02F6F")},
}
var darkInks = [8]inkSeed{
	{ui.Hex("#DA702C"), ui.Hex("#F49D61"), ui.Hex("#A04410")},
	{ui.Hex("#4385BE"), ui.Hex("#85B6D6"), ui.Hex("#205EA6")},
	{ui.Hex("#6C82C3"), ui.Hex("#ACBCDD"), ui.Hex("#4850A2")},
	{ui.Hex("#8B7EC8"), ui.Hex("#B8ACD9"), ui.Hex("#5E409D")},
	{ui.Hex("#3AA99F"), ui.Hex("#6CC6B6"), ui.Hex("#1C6C66")},
	{ui.Hex("#5CA86E"), ui.Hex("#74C385"), ui.Hex("#387246")},
	{ui.Hex("#D0A215"), ui.Hex("#DFB431"), ui.Hex("#8E6B01")},
	{ui.Hex("#CE5D97"), ui.Hex("#EC91B6"), ui.Hex("#A02F6F")},
}

func inkTones(seeds [8]inkSeed, dark, hc bool) AccentTokens {
	var out AccentTokens
	families := [8]*Tone{&out.Brand, &out.Blue, &out.Indigo, &out.Purple, &out.Teal, &out.Green, &out.Amber, &out.Rose}
	for i, seed := range seeds {
		*families[i] = inkTone(seed, dark, hc)
	}
	if dark {
		out.Green.FillHover = ui.Hex("#30633C")
		out.Green.FillPressed = ui.Hex("#285432")
	} else {
		out.Green.FillHover = ui.Hex("#326139")
		out.Green.FillPressed = ui.Hex("#2A5430")
	}
	return out
}

var inkAccents = accentFamilies{black: [2]AccentTokens{blackInks(false), blackInks(true)},
	light: [2]AccentTokens{inkTones(lightInks, false, false), inkTones(lightInks, false, true)},
	dark:  [2]AccentTokens{inkTones(darkInks, true, false), inkTones(darkInks, true, true)}}

func blackInks(hc bool) AccentTokens {
	a := inkTones(darkInks, true, hc)
	a.Green.Mark, a.Green.Text = ui.Hex("#68B87B"), ui.Hex("#82CC92")
	a.Green.Fill, a.Green.FillHover, a.Green.FillPressed = ui.Hex("#387446"), ui.Hex("#30653C"), ui.Hex("#285532")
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
	mark, text, fill := ui.Hex("#AF3029"), ui.Hex("#942822"), ui.Hex("#AF3029")
	if mode == AppearanceDark {
		mark, text, fill = ui.Hex("#D14D41"), ui.Hex("#F28778"), ui.Hex("#942822")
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
