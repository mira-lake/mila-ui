package appearance

import s "github.com/egoist/mygo/style"

type accentSeed struct {
	id       string
	labelKey string
	color    s.Color
}

var curatedAccentSeeds = [...]accentSeed{
	{id: "cobalt", labelKey: "appearanceAccentCobalt", color: s.RGB(0x28, 0x67, 0xA8)},
	{id: "indigo", labelKey: "appearanceAccentIndigo", color: s.RGB(0x4F, 0x46, 0xE5)},
	{id: "pine", labelKey: "appearanceAccentPine", color: s.RGB(0x2F, 0x7A, 0x52)},
	{id: "ember", labelKey: "appearanceAccentEmber", color: s.RGB(0xC2, 0x59, 0x28)},
	{id: "rose", labelKey: "appearanceAccentRose", color: s.RGB(0xB8, 0x33, 0x58)},
	{id: "ink", labelKey: "appearanceAccentInk", color: s.RGB(0x18, 0x18, 0x1B)},
}
