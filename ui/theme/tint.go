package theme

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// DefaultTintPercent is the restrained default semantic color concentration
// percentage (40%) for inline tags, composer references and compact chips.
const DefaultTintPercent float32 = 40

// DefaultTintAmount is DefaultTintPercent expressed as a normalized ratio in [0, 1].
const DefaultTintAmount float32 = DefaultTintPercent / 100

// Tint represents an optional semantic color concentration in [0, 1]
// (corresponding to 0% neutral monochrome through 100% full semantic saturation).
// The zero value leaves concentration unset so a component applies its own
// default. Use TintPercent or TintAmount to supply an explicit value, including
// 0% monochrome.
type Tint struct {
	amount float32
	set    bool
}

// TintPercent constructs an explicit Tint from a percentage in [0, 100].
// Values outside [0, 100] are clamped; NaN resolves to 0 (monochrome).
func TintPercent(percent float32) Tint {
	if math.IsNaN(float64(percent)) {
		return Tint{amount: 0, set: true}
	}
	return TintAmount(percent / 100)
}

// TintAmount constructs an explicit Tint from a normalized ratio in [0, 1].
// Values outside [0, 1] are clamped; NaN resolves to 0 (monochrome).
func TintAmount(amount float32) Tint {
	if math.IsNaN(float64(amount)) || amount <= 0 {
		return Tint{amount: 0, set: true}
	}
	if amount >= 1 {
		return Tint{amount: 1, set: true}
	}
	return Tint{amount: amount, set: true}
}

// IsSet reports whether an explicit tint concentration was supplied.
func (t Tint) IsSet() bool { return t.set }

// Amount returns the clamped concentration in [0, 1], or defaultAmount
// (clamped to [0, 1]) when t is the zero value.
func (t Tint) Amount(defaultAmount float32) float32 {
	if t.set {
		return t.amount
	}
	if math.IsNaN(float64(defaultAmount)) || defaultAmount <= 0 {
		return 0
	}
	if defaultAmount >= 1 {
		return 1
	}
	return defaultAmount
}

// Percent returns the concentration in [0, 100]. Its defaultAmount argument
// is a normalized ratio in [0, 1]: pass 0.40 for a default of 40 percent.
func (t Tint) Percent(defaultAmount float32) float32 {
	return t.Amount(defaultAmount) * 100
}

// TintTone scales a semantic Tone from tok.Status.Neutral (at 0) toward base
// (at 1) using the resolved concentration. When tint is unset, the appearance default
// is used. In AppearanceBlack (OLED), resting Surface stays pure black while
// interactive surfaces, borders, text and marks scale smoothly.
func (tok Tokens) TintTone(base Tone, tint Tint) Tone {
	amount := tint.Amount(tok.DefaultTint.Amount(DefaultTintAmount))
	neutral := tok.Status.Neutral
	if amount <= 0 {
		if tok.Mode == AppearanceBlack {
			neutral.Surface = tok.Surface.Base
		}
		return neutral
	}
	if amount >= 1 {
		if tok.Mode == AppearanceBlack {
			base.Surface = tok.Surface.Base
		}
		return base
	}
	out := Tone{
		Text:           neutral.Text.MixOklab(base.Text, amount),
		Mark:           neutral.Mark.MixOklab(base.Mark, amount),
		Surface:        neutral.Surface.MixOklab(base.Surface, amount),
		SurfaceHover:   neutral.SurfaceHover.MixOklab(base.SurfaceHover, amount),
		SurfacePressed: neutral.SurfacePressed.MixOklab(base.SurfacePressed, amount),
		Border:         neutral.Border.MixOklab(base.Border, amount),
		Fill:           neutral.Fill.MixOklab(base.Fill, amount),
		FillHover:      neutral.FillHover.MixOklab(base.FillHover, amount),
		FillPressed:    neutral.FillPressed.MixOklab(base.FillPressed, amount),
		OnFill:         neutral.OnFill.MixOklab(base.OnFill, amount),
	}
	if neutral.OnFill != base.OnFill {
		out.fitSolidInk()
	}
	if tok.Mode == AppearanceBlack {
		out.Surface = tok.Surface.Base
	}
	return out
}

// Mixing a dark-on-light family with a light-on-dark family can put the
// interpolated ink and its fills at the same luminance. Keep the literal blend
// while readable, then fit one common ink to all three interaction states.
func (tone *Tone) fitSolidInk() {
	worst := func(ink ui.Color) float64 {
		return min(ContrastRatio(ink, tone.Fill), ContrastRatio(ink, tone.FillHover), ContrastRatio(ink, tone.FillPressed))
	}
	if worst(tone.OnFill) >= ContrastNormalText {
		return
	}
	ink := rgbFFFFFF
	if worst(rgb000000) > worst(ink) {
		ink = rgb000000
	}
	tone.OnFill = ink
	tone.Fill = adjustContrast(tone.Fill, ink, ContrastNormalText, ink == rgb000000)
	tone.FillHover = adjustContrast(tone.FillHover, ink, ContrastNormalText, ink == rgb000000)
	tone.FillPressed = adjustContrast(tone.FillPressed, ink, ContrastNormalText, ink == rgb000000)
}

// TintColor scales a semantic foreground or icon color from neutral (at 0)
// toward base (at 1) using the resolved concentration.
func (tok Tokens) TintColor(base, neutral ui.Color, tint Tint) ui.Color {
	amount := tint.Amount(tok.DefaultTint.Amount(DefaultTintAmount))
	if amount <= 0 {
		return neutral
	}
	if amount >= 1 {
		return base
	}
	return neutral.MixOklab(base, amount)
}
