package appearance

import s "github.com/egoist/mygo/style"

type accentSeed struct {
	id       string
	labelKey string
	color    s.Color
}

var curatedAccentSeeds = [...]accentSeed{
	{id: "cobalt", labelKey: "appearanceAccentCobalt", color: s.Hex("#2867a8")},
	{id: "indigo", labelKey: "appearanceAccentIndigo", color: s.Hex("#4f46e5")},
	{id: "pine", labelKey: "appearanceAccentPine", color: s.Hex("#2f7a52")},
	{id: "ember", labelKey: "appearanceAccentEmber", color: s.Hex("#c25928")},
	{id: "rose", labelKey: "appearanceAccentRose", color: s.Hex("#b83358")},
	{id: "ink", labelKey: "appearanceAccentInk", color: s.Hex("#18181b")},
}
