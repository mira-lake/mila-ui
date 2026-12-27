package theme

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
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

// IsZero reports whether t is unset so encoding/json omitzero omits default tints.
func (t Tint) IsZero() bool { return !t.set }

// MarshalJSON encodes an unset Tint as null and an explicit Tint as a numeric
// percentage in [0, 100] with enough precision to round-trip the underlying
// float32 amount losslessly.
func (t Tint) MarshalJSON() ([]byte, error) {
	if !t.set {
		return []byte("null"), nil
	}
	amount := t.Amount(0)
	if amount <= 0 {
		return []byte("0"), nil
	}
	if amount >= 1 {
		return []byte("100"), nil
	}
	// Prefer the shortest clean float32 percentage representation when it
	// decodes back to the exact float32 amount (e.g. 40, 12.5, 12.345).
	pct32 := float32(float64(amount) * 100)
	if enc := strconv.FormatFloat(float64(pct32), 'g', -1, 32); tintPercentRoundTrips(enc, amount) {
		return []byte(enc), nil
	}
	pct64 := float64(amount) * 100
	for prec := 6; prec <= 17; prec++ {
		if enc := strconv.FormatFloat(pct64, 'g', prec, 64); tintPercentRoundTrips(enc, amount) {
			return []byte(enc), nil
		}
	}
	return []byte(strconv.FormatFloat(pct64, 'g', -1, 64)), nil
}

func tintPercentRoundTrips(encoded string, want float32) bool {
	val, err := strconv.ParseFloat(encoded, 64)
	return err == nil && float32(val/100) == want
}

// UnmarshalJSON decodes null into an unset Tint and a numeric percentage into
// an explicit Tint in [0, 1] (clamping values outside [0, 100]).
func (t *Tint) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*t = Tint{}
		return nil
	}
	var val float64
	if err := json.Unmarshal(trimmed, &val); err != nil {
		return err
	}
	*t = TintAmount(float32(val / 100))
	return nil
}

// Amount returns the clamped concentration in [0, 1], or defaultAmount
// (clamped to [0, 1]) when t is the zero value.
func (t Tint) Amount(defaultAmount float32) float32 {
	if t.set {
		return t.amount
	}
	return TintAmount(defaultAmount).amount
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
	if amount <= 0 || base == neutral {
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
	}
	states := fitSolidStates(solidStates{
		Fill:    neutral.Fill.MixOklab(base.Fill, amount),
		Hover:   neutral.FillHover.MixOklab(base.FillHover, amount),
		Pressed: neutral.FillPressed.MixOklab(base.FillPressed, amount),
		Ink:     neutral.OnFill.MixOklab(base.OnFill, amount),
	}, tok.Mode != AppearanceLight, s.Color{}, 0)
	out.Fill, out.FillHover, out.FillPressed, out.OnFill = states.Fill, states.Hover, states.Pressed, states.Ink

	if tok.Mode == AppearanceBlack {
		out.Surface = tok.Surface.Base
	}
	lightInk := tok.Mode != AppearanceLight
	ref := tok.Surface.inkContrastReference(lightInk)
	for _, surface := range [...]s.Color{out.Surface, out.SurfaceHover, out.SurfacePressed} {
		out.Text = adjustContrast(out.Text, Composite(surface, ref), ContrastNormalText, lightInk)
	}
	return out
}

// TintColor scales a semantic foreground or icon color from neutral (at 0)
// toward base (at 1) using the resolved concentration.
func (tok Tokens) TintColor(base, neutral s.Color, tint Tint) s.Color {
	amount := tint.Amount(tok.DefaultTint.Amount(DefaultTintAmount))
	if amount <= 0 {
		return neutral
	}
	if amount >= 1 {
		return base
	}
	return neutral.MixOklab(base, amount)
}
