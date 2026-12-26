package theme

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
)

// AppearancePrefs is a pure-value, JSON-serializable persistence snapshot for
// AppearanceOptions. Its zero value selects the default light appearance and
// marshals to "{}".
type AppearancePrefs struct {
	// Mode selects the resolved appearance polarity (light, dark, or black).
	Mode AppearanceMode `json:"mode,omitempty"`
	// LightPreset selects the built-in palette used when Mode is AppearanceLight.
	LightPreset PresetID `json:"light_preset,omitempty"`
	// DarkPreset selects the built-in palette used when Mode is AppearanceDark.
	DarkPreset PresetID `json:"dark_preset,omitempty"`
	// AccentHex overrides the primary action accent as a #rgb or #rrggbb hex string.
	AccentHex string `json:"accent_hex,omitempty"`
	// Radius selects the corner-radius personality across controls, cards, and panels.
	Radius RadiusStyle `json:"radius,omitzero"`
	// Tint sets the default semantic wash intensity.
	Tint Tint `json:"tint,omitzero"`
	// PanelMaterial selects solid or translucent floating panel finishes.
	PanelMaterial PanelMaterial `json:"panel_material,omitzero"`
	// Typography configures UI, monospace, and reading font families and base sizes.
	Typography TypographyOptions `json:"typography,omitzero"`
	// HighContrast strengthens text, border, and focus contrast floors.
	HighContrast bool `json:"high_contrast,omitempty"`
	// HighContrastDiff uses higher-contrast diff inks for code and prose comparisons.
	HighContrastDiff bool `json:"high_contrast_diff,omitempty"`
	// ReduceMotion requests reduced motion for scopes adopting these preferences.
	ReduceMotion bool `json:"reduce_motion,omitempty"`
}

// ValidPalette reports whether the snapshot has a supported explicit mode
// and can restore its presets and accent without falling back. The empty mode
// is valid for default construction via ToOptions, but not an explicit choice.
func (p AppearancePrefs) ValidPalette() bool {
	return p.Mode == p.Mode.normalized() &&
		(p.LightPreset == "" || resolveSpec(AppearanceLight, p.LightPreset).ID == p.LightPreset) &&
		(p.DarkPreset == "" || resolveSpec(AppearanceDark, p.DarkPreset).ID == p.DarkPreset) &&
		(p.AccentHex == "" || parseAccentHex(p.AccentHex).A != 0)
}

// ToOptions converts persistent AppearancePrefs into runtime AppearanceOptions.
// An empty or unknown Mode normalizes to AppearanceLight; an empty or invalid
// AccentHex yields a zero style.Color.
func (p AppearancePrefs) ToOptions() AppearanceOptions {
	return AppearanceOptions{
		Mode:             p.Mode.normalized(),
		LightPreset:      p.LightPreset,
		DarkPreset:       p.DarkPreset,
		Accent:           parseAccentHex(p.AccentHex),
		Radius:           p.Radius,
		Tint:             p.Tint,
		PanelMaterial:    p.PanelMaterial,
		Typography:       p.Typography,
		HighContrast:     p.HighContrast,
		HighContrastDiff: p.HighContrastDiff,
		ReduceMotion:     p.ReduceMotion,
	}
}

// AppearancePrefsFrom captures a JSON-serializable AppearancePrefs snapshot
// from runtime AppearanceOptions. An Accent with nonzero alpha formats as a
// lowercase #rrggbb hex string; Mode is preserved verbatim.
func AppearancePrefsFrom(o AppearanceOptions) AppearancePrefs {
	accentHex := ""
	if o.Accent.A > 0 {
		accentHex = fmt.Sprintf("#%02x%02x%02x", o.Accent.R, o.Accent.G, o.Accent.B)
	}
	return AppearancePrefs{
		Mode:             o.Mode,
		LightPreset:      o.LightPreset,
		DarkPreset:       o.DarkPreset,
		AccentHex:        accentHex,
		Radius:           o.Radius,
		Tint:             o.Tint,
		PanelMaterial:    o.PanelMaterial,
		Typography:       o.Typography.normalizedSizes(),
		HighContrast:     o.HighContrast,
		HighContrastDiff: o.HighContrastDiff,
		ReduceMotion:     o.ReduceMotion,
	}
}

func parseAccentHex(raw string) s.Color {
	h := strings.TrimPrefix(strings.TrimSpace(raw), "#")
	if len(h) != 3 && len(h) != 6 {
		return s.Color{}
	}
	var digits [6]uint8
	for i := range len(h) {
		d, ok := accentHexDigit(h[i])
		if !ok {
			return s.Color{}
		}
		digits[i] = d
	}
	if len(h) == 3 {
		return s.RGB(digits[0]*17, digits[1]*17, digits[2]*17)
	}
	return s.RGB(digits[0]<<4|digits[1], digits[2]<<4|digits[3], digits[4]<<4|digits[5])
}

func accentHexDigit(c byte) (uint8, bool) {
	switch {
	case '0' <= c && c <= '9':
		return c - '0', true
	case 'a' <= c && c <= 'f':
		return c - 'a' + 10, true
	case 'A' <= c && c <= 'F':
		return c - 'A' + 10, true
	default:
		return 0, false
	}
}
