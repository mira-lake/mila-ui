package theme

// PairedPreset returns the normalized built-in preset identifier associated
// with mode in this appearance snapshot. When mode matches t.Mode it returns
// the normalized t.Preset; otherwise it returns the opposite-polarity preset
// captured when the appearance was resolved (normalized to PresetMoon when
// unavailable or mismatched for mode).
func (t Tokens) PairedPreset(mode AppearanceMode) PresetID {
	norm := mode.normalized()
	if norm == AppearanceBlack {
		return PresetMoon
	}
	if norm == t.Mode.normalized() {
		return resolveSpec(norm, t.Preset).ID
	}
	if norm == AppearanceDark {
		return resolveSpec(AppearanceDark, t.darkPreset).ID
	}
	return resolveSpec(AppearanceLight, t.lightPreset).ID
}
