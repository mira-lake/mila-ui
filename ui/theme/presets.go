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

var cobaltActionShades = [2]s.Color{s.Hex("#326CAA"), s.Hex("#2C639D")}

var builtinSpecs = func() [8]paletteSpec {
	specs := [...]paletteSpec{
		{PresetInfo: PresetInfo{ID: PresetMoon, Mode: AppearanceLight, Name: "Warm Stone"},
			canvas: s.Hex("#F7F6F2"), subtle: s.Hex("#F3F2ED"),
			base: s.Hex("#EEEDE8"), inset: s.Hex("#EEECE6"),
			raised: s.Hex("#FCFBF9"), overlay: s.Hex("#FFFFFF"),
			text: s.Hex("#292822"), secondary: s.Hex("#525049"),
			muted: s.Hex("#69665E"), control: s.Hex("#8C877C"),
			action: s.Hex("#2867A8"), onAction: s.Hex("#FFFFFF"),
			brand: s.Hex("#A64E35"), focus: s.Hex("#2867A8"),
			accents: &moonAccents},
		{PresetInfo: PresetInfo{ID: PresetPaperSlate, Mode: AppearanceLight, Name: "Paper Slate"},
			canvas: s.Hex("#F3F1EC"), subtle: s.Hex("#EEECE6"),
			base: s.Hex("#EAE8E2"), inset: s.Hex("#EBE8E2"),
			raised: s.Hex("#FAF9F6"), overlay: s.Hex("#FFFFFF"),
			text: s.Hex("#292B30"), secondary: s.Hex("#44484F"),
			muted: s.Hex("#686865"), control: s.Hex("#817E78"),
			action: s.Hex("#3A4FD1"), onAction: s.Hex("#FFFFFF"),
			brand: s.Hex("#BC5215"), focus: s.Hex("#3A4FD1"),
			accents: &inkAccents},
		{PresetInfo: PresetInfo{ID: PresetMistSlate, Mode: AppearanceLight, Name: "Mist Slate"},
			canvas: s.Hex("#EAEFF5"), subtle: s.Hex("#E6ECF2"),
			base: s.Hex("#E3E9EF"), inset: s.Hex("#E1E7EE"),
			raised: s.Hex("#FAFCFE"), overlay: s.Hex("#FFFFFF"),
			text: s.Hex("#242F3D"), secondary: s.Hex("#424F60"),
			muted: s.Hex("#5F6974"), control: s.Hex("#778392"),
			action: s.Hex("#242F3D"), onAction: s.Hex("#FFFFFF"),
			brand: s.Hex("#BC5215"), focus: s.Hex("#2867A8"),
			accents: &inkAccents, syntaxScheme: SyntaxCoolLight},
		{PresetInfo: PresetInfo{ID: PresetPaperInk, Mode: AppearanceLight, Name: "Paper Ink"},
			canvas: s.Hex("#FFFCF0"), subtle: s.Hex("#F7F5EB"),
			base: s.Hex("#F2F0E5"), inset: s.Hex("#E6E4D9"),
			raised: s.Hex("#FFFDF6"), overlay: s.Hex("#FFFFFF"),
			text: s.Hex("#100F0F"), secondary: s.Hex("#575653"),
			muted: s.Hex("#686762"), control: s.Hex("#837F75"),
			action: s.Hex("#205EA6"), onAction: s.Hex("#FFFFFF"),
			brand: s.Hex("#BC5215"), focus: s.Hex("#205EA6"),
			accents: &inkAccents},
		{PresetInfo: PresetInfo{ID: PresetMoon, Mode: AppearanceDark, Name: "Warm Charcoal"},
			canvas: s.Hex("#1E1E1C"), subtle: s.Hex("#232320"),
			base: s.Hex("#272725"), inset: s.Hex("#191918"),
			raised: s.Hex("#2A2A27"), overlay: s.Hex("#2A2A27"),
			text: s.Hex("#E8E6E0"), secondary: s.Hex("#C2BFB6"),
			muted: s.Hex("#9D9A91"), control: s.Hex("#78766E"),
			action: s.Hex("#3875B8"), onAction: s.Hex("#FFFFFF"),
			actionShades: cobaltActionShades,
			brand:        s.Hex("#D97757"), focus: s.Hex("#88B9F0"),
			accents: &moonAccents},
		{PresetInfo: PresetInfo{ID: PresetQuietNoir, Mode: AppearanceDark, Name: "Quiet Noir"},
			canvas: s.Hex("#0E0E10"), subtle: s.Hex("#141417"),
			base: s.Hex("#1A1A1E"), inset: s.Hex("#111114"),
			raised: s.Hex("#212126"), overlay: s.Hex("#242429"),
			text: s.Hex("#EDEDEF"), secondary: s.Hex("#B0B0B8"),
			muted: s.Hex("#8E8E98"), control: s.Hex("#767680"),
			action: s.Hex("#EDEDEF"), onAction: s.Hex("#0E0E10"),
			brand: s.Hex("#C4C4CC"), focus: s.Hex("#D4D4DC"),
			accents: &inkAccents},
		{PresetInfo: PresetInfo{ID: PresetGraphiteEmber, Mode: AppearanceDark, Name: "Graphite Ember"},
			canvas: s.Hex("#1A1917"), subtle: s.Hex("#201F1D"),
			base: s.Hex("#242320"), inset: s.Hex("#171614"),
			raised: s.Hex("#2A2926"), overlay: s.Hex("#2C2B29"),
			text: s.Hex("#E8E6E2"), secondary: s.Hex("#C1BFB9"),
			muted: s.Hex("#9F9C96"), control: s.Hex("#7C7A77"),
			action: s.Hex("#3D76BC"), onAction: s.Hex("#FFFFFF"),
			actionShades: [2]s.Color{s.Hex("#376AA9"), s.Hex("#32619A")},
			brand:        s.Hex("#DA702C"), focus: s.Hex("#88B9F0"),
			accents: &inkAccents},
		{PresetInfo: PresetInfo{ID: PresetMidnightSlate, Mode: AppearanceDark, Name: "Midnight Slate"},
			canvas: s.Hex("#11161D"), subtle: s.Hex("#151B22"),
			base: s.Hex("#1A2028"), inset: s.Hex("#10141A"),
			raised: s.Hex("#1F262E"), overlay: s.Hex("#222831"),
			text: s.Hex("#E6EBF0"), secondary: s.Hex("#B6C2CF"),
			muted: s.Hex("#98A5B2"), control: s.Hex("#788590"),
			action: s.Hex("#71C1F7"), onAction: s.Hex("#071727"),
			brand: s.Hex("#DA702C"), focus: s.Hex("#9BD5F7"),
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
