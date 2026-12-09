package theme

import (
	"bytes"
	"encoding/json"
	"fmt"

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
	ID   PresetID
	Mode AppearanceMode
	Name string
}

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
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return err
	}
	switch s {
	case "", "solid":
		*m = PanelSolid
	case "translucent":
		*m = PanelTranslucent
	default:
		return fmt.Errorf("theme: unknown panel material %q", s)
	}
	return nil
}

type paletteSpec struct {
	PresetInfo
	canvas, subtle, base, inset, raised, overlay                    ui.Color
	text, secondary, muted, control, action, onAction, brand, focus ui.Color
	actionShades                                                    [2]ui.Color
	accents                                                         *accentFamilies
	native                                                          ui.Theme
	highContrastAction                                              solidStates
	hcText, hcMuted, hcBorder                                       ui.Color
	invalidRing, scrim, scrimSubtle, inlineText, inlineHover        ui.Color
	translucentAlpha                                                float32
	shadow                                                          ShadowTokens
	roles                                                           [2]paletteRoles
}

var cobaltActionShades = [2]ui.Color{ui.Hex("#326CAA"), ui.Hex("#2C639D")}

var builtinSpecs = func() [8]paletteSpec {
	specs := [...]paletteSpec{
		{PresetInfo: PresetInfo{ID: PresetMoon, Mode: AppearanceLight, Name: "Warm Stone"},
			canvas: ui.Hex("#F7F6F2"), subtle: ui.Hex("#F3F2ED"),
			base: ui.Hex("#EEEDE8"), inset: ui.Hex("#EEECE6"),
			raised: ui.Hex("#FCFBF9"), overlay: ui.Hex("#FFFFFF"),
			text: ui.Hex("#292822"), secondary: ui.Hex("#525049"),
			muted: ui.Hex("#69665E"), control: ui.Hex("#8C877C"),
			action: ui.Hex("#2867A8"), onAction: ui.Hex("#FFFFFF"),
			brand: ui.Hex("#A64E35"), focus: ui.Hex("#2867A8"),
			accents: &moonAccents},
		{PresetInfo: PresetInfo{ID: PresetPaperSlate, Mode: AppearanceLight, Name: "Paper Slate"},
			canvas: ui.Hex("#F3F1EC"), subtle: ui.Hex("#EEECE6"),
			base: ui.Hex("#EAE8E2"), inset: ui.Hex("#EBE8E2"),
			raised: ui.Hex("#FAF9F6"), overlay: ui.Hex("#FFFFFF"),
			text: ui.Hex("#292B30"), secondary: ui.Hex("#44484F"),
			muted: ui.Hex("#686865"), control: ui.Hex("#817E78"),
			action: ui.Hex("#3A4FD1"), onAction: ui.Hex("#FFFFFF"),
			brand: ui.Hex("#BC5215"), focus: ui.Hex("#3A4FD1"),
			accents: &inkAccents},
		{PresetInfo: PresetInfo{ID: PresetMistSlate, Mode: AppearanceLight, Name: "Mist Slate"},
			canvas: ui.Hex("#EAEFF5"), subtle: ui.Hex("#E6ECF2"),
			base: ui.Hex("#E3E9EF"), inset: ui.Hex("#E1E7EE"),
			raised: ui.Hex("#FAFCFE"), overlay: ui.Hex("#FFFFFF"),
			text: ui.Hex("#242F3D"), secondary: ui.Hex("#424F60"),
			muted: ui.Hex("#5F6974"), control: ui.Hex("#778392"),
			action: ui.Hex("#242F3D"), onAction: ui.Hex("#FFFFFF"),
			brand: ui.Hex("#BC5215"), focus: ui.Hex("#2867A8"),
			accents: &inkAccents},
		{PresetInfo: PresetInfo{ID: PresetPaperInk, Mode: AppearanceLight, Name: "Paper Ink"},
			canvas: ui.Hex("#FFFCF0"), subtle: ui.Hex("#F7F5EB"),
			base: ui.Hex("#F2F0E5"), inset: ui.Hex("#E6E4D9"),
			raised: ui.Hex("#FFFDF6"), overlay: ui.Hex("#FFFFFF"),
			text: ui.Hex("#100F0F"), secondary: ui.Hex("#575653"),
			muted: ui.Hex("#686762"), control: ui.Hex("#837F75"),
			action: ui.Hex("#205EA6"), onAction: ui.Hex("#FFFFFF"),
			brand: ui.Hex("#BC5215"), focus: ui.Hex("#205EA6"),
			accents: &inkAccents},
		{PresetInfo: PresetInfo{ID: PresetMoon, Mode: AppearanceDark, Name: "Warm Charcoal"},
			canvas: ui.Hex("#1E1E1C"), subtle: ui.Hex("#232320"),
			base: ui.Hex("#272725"), inset: ui.Hex("#191918"),
			raised: ui.Hex("#2A2A27"), overlay: ui.Hex("#2A2A27"),
			text: ui.Hex("#E8E6E0"), secondary: ui.Hex("#C2BFB6"),
			muted: ui.Hex("#9D9A91"), control: ui.Hex("#78766E"),
			action: ui.Hex("#3875B8"), onAction: ui.Hex("#FFFFFF"),
			actionShades: cobaltActionShades,
			brand:        ui.Hex("#D97757"), focus: ui.Hex("#88B9F0"),
			accents: &moonAccents},
		{PresetInfo: PresetInfo{ID: PresetQuietNoir, Mode: AppearanceDark, Name: "Quiet Noir"},
			canvas: ui.Hex("#0E0E10"), subtle: ui.Hex("#141417"),
			base: ui.Hex("#1A1A1E"), inset: ui.Hex("#111114"),
			raised: ui.Hex("#212126"), overlay: ui.Hex("#242429"),
			text: ui.Hex("#EDEDEF"), secondary: ui.Hex("#B0B0B8"),
			muted: ui.Hex("#8E8E98"), control: ui.Hex("#767680"),
			action: ui.Hex("#EDEDEF"), onAction: ui.Hex("#0E0E10"),
			brand: ui.Hex("#C4C4CC"), focus: ui.Hex("#D4D4DC"),
			accents: &inkAccents},
		{PresetInfo: PresetInfo{ID: PresetGraphiteEmber, Mode: AppearanceDark, Name: "Graphite Ember"},
			canvas: ui.Hex("#1A1917"), subtle: ui.Hex("#201F1D"),
			base: ui.Hex("#242320"), inset: ui.Hex("#171614"),
			raised: ui.Hex("#2A2926"), overlay: ui.Hex("#2C2B29"),
			text: ui.Hex("#E8E6E2"), secondary: ui.Hex("#C1BFB9"),
			muted: ui.Hex("#9F9C96"), control: ui.Hex("#7C7A77"),
			action: ui.Hex("#3D76BC"), onAction: ui.Hex("#FFFFFF"),
			actionShades: [2]ui.Color{ui.Hex("#376AA9"), ui.Hex("#32619A")},
			brand:        ui.Hex("#DA702C"), focus: ui.Hex("#88B9F0"),
			accents: &inkAccents},
		{PresetInfo: PresetInfo{ID: PresetMidnightSlate, Mode: AppearanceDark, Name: "Midnight Slate"},
			canvas: ui.Hex("#11161D"), subtle: ui.Hex("#151B22"),
			base: ui.Hex("#1A2028"), inset: ui.Hex("#10141A"),
			raised: ui.Hex("#1F262E"), overlay: ui.Hex("#222831"),
			text: ui.Hex("#E6EBF0"), secondary: ui.Hex("#B6C2CF"),
			muted: ui.Hex("#98A5B2"), control: ui.Hex("#788590"),
			action: ui.Hex("#71C1F7"), onAction: ui.Hex("#071727"),
			brand: ui.Hex("#DA702C"), focus: ui.Hex("#9BD5F7"),
			accents: &inkAccents},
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
func DefaultAccent(mode AppearanceMode, preset PresetID, highContrast bool) ui.Color {
	return resolveSpec(mode.normalized(), preset).primaryStates(highContrast).fill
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
