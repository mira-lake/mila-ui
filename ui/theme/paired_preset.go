package theme

// PairedPreset returns the built-in preset identifier associated with mode in
// this appearance snapshot. When mode matches t.Mode it returns t.Preset;
// otherwise it returns the opposite-polarity preset captured when the
// appearance was resolved (or PresetMoon when unavailable).
func (t Tokens) PairedPreset(mode AppearanceMode) PresetID {
	norm := mode.normalized()
	if norm == AppearanceBlack {
		return PresetMoon
	}
	if norm == t.Mode.normalized() {
		return t.Preset
	}
	if norm == AppearanceDark {
		return t.darkPreset
	}
	return t.lightPreset
}
