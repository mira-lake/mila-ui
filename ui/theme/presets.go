package theme

import (
	"bytes"
	"encoding/json"
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PresetID identifies a built-in palette within its appearance mode.
type PresetID string

const (
	// PresetMoon is the default warm neutral palette.
	PresetMoon PresetID = ""
	// PresetPaperSlate pairs a warm paper canvas and indigo controls.
	PresetPaperSlate PresetID = "paper-slate"
	// PresetMistSlate pairs cool pale surfaces and dark ink controls.
	PresetMistSlate PresetID = "mist-slate"
	// PresetPaperInk pairs warm paper and saturated ink.
	PresetPaperInk PresetID = "paper-ink"
	// PresetQuietNoir pairs graphite surfaces and silver controls.
	PresetQuietNoir PresetID = "quiet-noir"
	// PresetGraphiteEmber pairs charcoal and cobalt.
	PresetGraphiteEmber PresetID = "graphite-ember"
	// PresetMidnightSlate pairs deep slate and pale blue.
	PresetMidnightSlate PresetID = "midnight-slate"
)

// PresetInfo identifies a selectable built-in palette.
type PresetInfo struct {
	// ID uniquely identifies the palette within its appearance mode.
	ID PresetID
	// Mode is the appearance polarity that this preset belongs to.
	Mode AppearanceMode
	// Name is the display title of the preset.
	Name string
}

// SyntaxScheme classifies the semantic syntax highlighting palette paired with
// a resolved appearance.
type SyntaxScheme uint8

const (
	// SyntaxDefault pairs with the default neutral syntax palette.
	SyntaxDefault SyntaxScheme = iota
	// SyntaxCoolLight pairs with a crisp cool-toned light syntax palette.
	SyntaxCoolLight
	// SyntaxCoolDark pairs with a deep cool-toned dark syntax palette.
	SyntaxCoolDark
)

// PanelMaterial selects the floating surface finish.
type PanelMaterial uint8

const (
	// PanelSolid uses an opaque overlay.
	PanelSolid PanelMaterial = iota
	// PanelTranslucent uses the preset's translucent finish when permitted.
	PanelTranslucent
)

// IsZero reports whether m is the default PanelSolid material.
func (m PanelMaterial) IsZero() bool { return m == PanelSolid }

// String returns the canonical string name of the panel material.
func (m PanelMaterial) String() string {
	switch m {
	case PanelTranslucent:
		return "translucent"
	default:
		return "solid"
	}
}

// MarshalJSON encodes PanelMaterial as its canonical string name.
func (m PanelMaterial) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

// UnmarshalJSON decodes a string panel material ("", "solid", "translucent") or null.
func (m *PanelMaterial) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*m = PanelSolid
		return nil
	}
	var raw string
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return err
	}
	switch raw {
	case "", "solid":
		*m = PanelSolid
	case "translucent":
		*m = PanelTranslucent
	default:
		return fmt.Errorf("theme: unknown panel material %q", raw)
	}
	return nil
}

type paletteSpec struct {
	PresetInfo
	canvas, subtle, base, inset, raised, overlay                    s.Color
	text, secondary, muted, control, action, onAction, brand, focus s.Color
	actionShades                                                    [2]s.Color
	accents                                                         *accentFamilies
	native                                                          ui.Theme
	highContrastAction                                              solidStates
	hcText, hcMuted, hcBorder                                       s.Color
	invalidRing, scrim, scrimSubtle, inlineText, inlineHover        s.Color
	translucentAlpha                                                float32
	shadow                                                          ShadowTokens
	syntaxScheme                                                    SyntaxScheme
	roles                                                           [2]paletteRoles
}

var cobaltActionShades = [2]s.Color{s.RGB(0x32, 0x6C, 0xAA), s.RGB(0x2C, 0x63, 0x9D)}

var builtinSpecs = func() [8]paletteSpec {
	specs := [...]paletteSpec{
		{PresetInfo: PresetInfo{ID: PresetMoon, Mode: AppearanceLight, Name: "Warm Stone"},
			canvas: s.RGB(0xF7, 0xF6, 0xF2), subtle: s.RGB(0xF3, 0xF2, 0xED),
			base: s.RGB(0xEE, 0xED, 0xE8), inset: s.RGB(0xEE, 0xEC, 0xE6),
			raised: s.RGB(0xFC, 0xFB, 0xF9), overlay: s.RGB(0xFF, 0xFF, 0xFF),
			text: s.RGB(0x29, 0x28, 0x22), secondary: s.RGB(0x52, 0x50, 0x49),
			muted: s.RGB(0x69, 0x66, 0x5E), control: s.RGB(0x8C, 0x87, 0x7C),
			action: s.RGB(0x28, 0x67, 0xA8), onAction: s.RGB(0xFF, 0xFF, 0xFF),
			brand: s.RGB(0xA6, 0x4E, 0x35), focus: s.RGB(0x28, 0x67, 0xA8),
			accents: &moonAccents},
		{PresetInfo: PresetInfo{ID: PresetPaperSlate, Mode: AppearanceLight, Name: "Paper Slate"},
			canvas: s.RGB(0xF3, 0xF1, 0xEC), subtle: s.RGB(0xEE, 0xEC, 0xE6),
			base: s.RGB(0xEA, 0xE8, 0xE2), inset: s.RGB(0xEB, 0xE8, 0xE2),
			raised: s.RGB(0xFA, 0xF9, 0xF6), overlay: s.RGB(0xFF, 0xFF, 0xFF),
			text: s.RGB(0x29, 0x2B, 0x30), secondary: s.RGB(0x44, 0x48, 0x4F),
			muted: s.RGB(0x68, 0x68, 0x65), control: s.RGB(0x81, 0x7E, 0x78),
			action: s.RGB(0x3A, 0x4F, 0xD1), onAction: s.RGB(0xFF, 0xFF, 0xFF),
			brand: s.RGB(0xBC, 0x52, 0x15), focus: s.RGB(0x3A, 0x4F, 0xD1),
			accents: &inkAccents},
		{PresetInfo: PresetInfo{ID: PresetMistSlate, Mode: AppearanceLight, Name: "Mist Slate"},
			canvas: s.RGB(0xEA, 0xEF, 0xF5), subtle: s.RGB(0xE6, 0xEC, 0xF2),
			base: s.RGB(0xE3, 0xE9, 0xEF), inset: s.RGB(0xE1, 0xE7, 0xEE),
			raised: s.RGB(0xFA, 0xFC, 0xFE), overlay: s.RGB(0xFF, 0xFF, 0xFF),
			text: s.RGB(0x24, 0x2F, 0x3D), secondary: s.RGB(0x42, 0x4F, 0x60),
			muted: s.RGB(0x5F, 0x69, 0x74), control: s.RGB(0x77, 0x83, 0x92),
			action: s.RGB(0x24, 0x2F, 0x3D), onAction: s.RGB(0xFF, 0xFF, 0xFF),
			brand: s.RGB(0xBC, 0x52, 0x15), focus: s.RGB(0x28, 0x67, 0xA8),
			accents: &inkAccents, syntaxScheme: SyntaxCoolLight},
		{PresetInfo: PresetInfo{ID: PresetPaperInk, Mode: AppearanceLight, Name: "Paper Ink"},
			canvas: s.RGB(0xFF, 0xFC, 0xF0), subtle: s.RGB(0xF7, 0xF5, 0xEB),
			base: s.RGB(0xF2, 0xF0, 0xE5), inset: s.RGB(0xE6, 0xE4, 0xD9),
			raised: s.RGB(0xFF, 0xFD, 0xF6), overlay: s.RGB(0xFF, 0xFF, 0xFF),
			text: s.RGB(0x10, 0x0F, 0x0F), secondary: s.RGB(0x57, 0x56, 0x53),
			muted: s.RGB(0x68, 0x67, 0x62), control: s.RGB(0x83, 0x7F, 0x75),
			action: s.RGB(0x20, 0x5E, 0xA6), onAction: s.RGB(0xFF, 0xFF, 0xFF),
			brand: s.RGB(0xBC, 0x52, 0x15), focus: s.RGB(0x20, 0x5E, 0xA6),
			accents: &inkAccents},
		{PresetInfo: PresetInfo{ID: PresetMoon, Mode: AppearanceDark, Name: "Warm Charcoal"},
			canvas: s.RGB(0x1E, 0x1E, 0x1C), subtle: s.RGB(0x23, 0x23, 0x20),
			base: s.RGB(0x27, 0x27, 0x25), inset: s.RGB(0x19, 0x19, 0x18),
			raised: s.RGB(0x2A, 0x2A, 0x27), overlay: s.RGB(0x2A, 0x2A, 0x27),
			text: s.RGB(0xE8, 0xE6, 0xE0), secondary: s.RGB(0xC2, 0xBF, 0xB6),
			muted: s.RGB(0x9D, 0x9A, 0x91), control: s.RGB(0x78, 0x76, 0x6E),
			action: s.RGB(0x38, 0x75, 0xB8), onAction: s.RGB(0xFF, 0xFF, 0xFF),
			actionShades: cobaltActionShades,
			brand:        s.RGB(0xD9, 0x77, 0x57), focus: s.RGB(0x88, 0xB9, 0xF0),
			accents: &moonAccents},
		{PresetInfo: PresetInfo{ID: PresetQuietNoir, Mode: AppearanceDark, Name: "Quiet Noir"},
			canvas: s.RGB(0x0E, 0x0E, 0x10), subtle: s.RGB(0x14, 0x14, 0x17),
			base: s.RGB(0x1A, 0x1A, 0x1E), inset: s.RGB(0x11, 0x11, 0x14),
			raised: s.RGB(0x21, 0x21, 0x26), overlay: s.RGB(0x24, 0x24, 0x29),
			text: s.RGB(0xED, 0xED, 0xEF), secondary: s.RGB(0xB0, 0xB0, 0xB8),
			muted: s.RGB(0x8E, 0x8E, 0x98), control: s.RGB(0x76, 0x76, 0x80),
			action: s.RGB(0xED, 0xED, 0xEF), onAction: s.RGB(0x0E, 0x0E, 0x10),
			brand: s.RGB(0xC4, 0xC4, 0xCC), focus: s.RGB(0xD4, 0xD4, 0xDC),
			accents: &inkAccents},
		{PresetInfo: PresetInfo{ID: PresetGraphiteEmber, Mode: AppearanceDark, Name: "Graphite Ember"},
			canvas: s.RGB(0x1A, 0x19, 0x17), subtle: s.RGB(0x20, 0x1F, 0x1D),
			base: s.RGB(0x24, 0x23, 0x20), inset: s.RGB(0x17, 0x16, 0x14),
			raised: s.RGB(0x2A, 0x29, 0x26), overlay: s.RGB(0x2C, 0x2B, 0x29),
			text: s.RGB(0xE8, 0xE6, 0xE2), secondary: s.RGB(0xC1, 0xBF, 0xB9),
			muted: s.RGB(0x9F, 0x9C, 0x96), control: s.RGB(0x7C, 0x7A, 0x77),
			action: s.RGB(0x3D, 0x76, 0xBC), onAction: s.RGB(0xFF, 0xFF, 0xFF),
			actionShades: [2]s.Color{s.RGB(0x37, 0x6A, 0xA9), s.RGB(0x32, 0x61, 0x9A)},
			brand:        s.RGB(0xDA, 0x70, 0x2C), focus: s.RGB(0x88, 0xB9, 0xF0),
			accents: &inkAccents},
		{PresetInfo: PresetInfo{ID: PresetMidnightSlate, Mode: AppearanceDark, Name: "Midnight Slate"},
			canvas: s.RGB(0x11, 0x16, 0x1D), subtle: s.RGB(0x15, 0x1B, 0x22),
			base: s.RGB(0x1A, 0x20, 0x28), inset: s.RGB(0x10, 0x14, 0x1A),
			raised: s.RGB(0x1F, 0x26, 0x2E), overlay: s.RGB(0x22, 0x28, 0x31),
			text: s.RGB(0xE6, 0xEB, 0xF0), secondary: s.RGB(0xB6, 0xC2, 0xCF),
			muted: s.RGB(0x98, 0xA5, 0xB2), control: s.RGB(0x78, 0x85, 0x90),
			action: s.RGB(0x71, 0xC1, 0xF7), onAction: s.RGB(0x07, 0x17, 0x27),
			brand: s.RGB(0xDA, 0x70, 0x2C), focus: s.RGB(0x9B, 0xD5, 0xF7),
			accents: &inkAccents, syntaxScheme: SyntaxCoolDark},
	}

	for i := range specs {
		specs[i].initialize()
	}
	return specs
}()

var oledSpec = func() paletteSpec {
	p := paletteSpec{PresetInfo: PresetInfo{Mode: AppearanceBlack}, canvas: rgb000000, base: rgb000000, inset: rgb000000, raised: rgb000000, overlay: rgb000000, subtle: rgb000000, control: rgb6B6B6B,
		text: rgbEDEDED, secondary: rgbC6C6C6, muted: rgbA8A8A8, action: rgb3875B8, onAction: rgbFFFFFF,
		actionShades: cobaltActionShades, brand: rgbD97757, focus: rgbDEDEDE, accents: &inkAccents}
	p.initialize()
	return p
}()

// PresetsFor lists selectable palettes in display order. Empty or unknown modes
// use the light palettes. Black has no variants.
func PresetsFor(mode AppearanceMode) []PresetInfo {
	mode = mode.normalized()
	var out []PresetInfo
	for i := range builtinSpecs {
		p := &builtinSpecs[i]
		if p.Mode == mode {
			out = append(out, p.PresetInfo)
		}
	}
	return out
}

// DefaultAccent returns the built-in preset's resolved primary accent.
// Unknown modes and presets use the same fallbacks as NewAppearance.
func DefaultAccent(mode AppearanceMode, preset PresetID, highContrast bool) s.Color {
	return resolveSpec(mode.normalized(), preset).primaryStates(highContrast).Fill
}

// SyntaxSchemeFor returns the semantic syntax highlighting scheme paired with a
// built-in preset ID. Unknown presets return SyntaxDefault.
func SyntaxSchemeFor(preset PresetID) SyntaxScheme {
	for i := range builtinSpecs {
		if builtinSpecs[i].ID == preset {
			return builtinSpecs[i].syntaxScheme
		}
	}
	return SyntaxDefault
}

func resolveSpec(mode AppearanceMode, id PresetID) *paletteSpec {
	mode = mode.normalized()
	if mode == AppearanceBlack {
		return &oledSpec
	}
	fallback := &builtinSpecs[0]
	for i := range builtinSpecs {
		p := &builtinSpecs[i]
		if p.Mode == mode {
			if p.ID == id {
				return p
			}
			if p.ID == PresetMoon {
				fallback = p
			}
		}
	}
	return fallback
}

func (o AppearanceOptions) preset(mode AppearanceMode) *paletteSpec {
	if mode == AppearanceDark {
		return resolveSpec(mode, o.DarkPreset)
	}
	return resolveSpec(mode, o.LightPreset)
}

func specForTheme(t *ui.Theme) *paletteSpec {
	mode := ModeOf(t)
	if t != nil {
		for i := range builtinSpecs {
			p := &builtinSpecs[i]
			if mode == p.Mode && t.Background == p.canvas && t.Surface == p.base {
				return p
			}
		}
	}
	return resolveSpec(mode, PresetMoon)
}

func (p *paletteSpec) palette(t *ui.Theme) palette {
	col := colors(t != nil && t.Dark)
	if ModeOf(t) == AppearanceBlack {
		col.Secondary = rgbC6C6C6
		col.Tertiary = rgbA8A8A8
		col.Muted = rgb808080
		col.Inset = t.Background
	} else if p.ID != PresetMoon {
		col.Brand = p.brand
		col.Secondary = p.secondary
		col.Tertiary = p.muted
		col.Muted = p.muted
		col.Inset = p.inset
	}
	return col
}
