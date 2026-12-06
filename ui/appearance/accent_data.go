package appearance

import "github.com/egoist/mygo/ui"

type accentSeed struct {
	id       string
	labelKey string
	color    ui.Color
}

var curatedAccentSeeds = [...]accentSeed{
	{id: "cobalt", labelKey: "appearanceAccentCobalt", color: ui.Hex("#2867A8")},
	{id: "indigo", labelKey: "appearanceAccentIndigo", color: ui.Hex("#4F46E5")},
	{id: "pine", labelKey: "appearanceAccentPine", color: ui.Hex("#2F7A52")},
	{id: "ember", labelKey: "appearanceAccentEmber", color: ui.Hex("#C25928")},
	{id: "rose", labelKey: "appearanceAccentRose", color: ui.Hex("#B83358")},
	{id: "ink", labelKey: "appearanceAccentInk", color: ui.Hex("#18181B")},
}
