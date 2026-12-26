package appearance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPresetLookupTablesAndOptionRoundTrip(t *testing.T) {
	if len(presetLabelKeys) != len(presetDescriptionKeys) {
		t.Fatalf("preset lookup table size mismatch: labels=%d descs=%d",
			len(presetLabelKeys), len(presetDescriptionKeys))
	}
	for id := range presetLabelKeys {
		if _, ok := presetDescriptionKeys[id]; !ok {
			t.Errorf("preset %q missing from presetDescriptionKeys", id)
		}
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		presets := theme.PresetsFor(mode)
		if len(presets) == 0 {
			t.Fatalf("expected presets for mode %q", mode)
		}
		for _, info := range presets {
			optID := presetOptionID(info.ID)
			if optID == "" {
				t.Fatalf("empty option ID for preset %+v", info)
			}
			if got := presetFromOptionID(optID); got != info.ID {
				t.Fatalf("preset round-trip mismatch for %+v: option=%q got=%q", info, optID, got)
			}
			resolved := resolvePresetInfo(mode, info.ID)
			if resolved.ID != info.ID || resolved.Mode != mode {
				t.Fatalf("resolvePresetInfo(%q, %q) = %+v", mode, info.ID, resolved)
			}
			for _, locale := range []messages{"en", "zh-Hans"} {
				if locale.presetLabel(info) == "" || locale.presetDescription(info) == "" {
					t.Fatalf("locale %q missing copy for %+v", locale, info)
				}
			}
		}
	}

	if got := presetOptionID(theme.PresetMoon); got == "" || got == presetOptionID("moon") {
		t.Fatalf("presetOptionID(PresetMoon) = %q collided with literal moon (%q)", got, presetOptionID("moon"))
	}
	if got := presetFromOptionID(""); got != theme.PresetMoon {
		t.Fatalf("presetFromOptionID(\"\") = %q, want PresetMoon", got)
	}
	if got := presetFromOptionID(presetOptionID(theme.PresetMoon)); got != theme.PresetMoon {
		t.Fatalf("presetFromOptionID(presetOptionID(PresetMoon)) = %q, want PresetMoon", got)
	}
	if got := presetFromOptionID(presetOptionID("moon")); got != theme.PresetID("moon") {
		t.Fatalf("presetFromOptionID(presetOptionID(\"moon\")) = %q, want literal moon", got)
	}
}

func TestDedupeAccentsAndZeroReaders(t *testing.T) {
	c1 := s.Hex("#2867a8")
	c2 := s.Hex("#2f7a52")
	got := dedupeAccents([]AccentChoice{
		{ID: "", Label: "Empty", Color: s.Hex("#111111")},
		{ID: "  ", Label: "Spaces", Color: s.Hex("#222222")},
		{ID: "a", Label: "A", Color: c1},
		{ID: "a", Label: "DupID", Color: s.Hex("#333333")},
		{ID: "b", Label: "DupColor", Color: c1},
		{ID: "c", Label: "C", Color: c2},
	})
	if len(got) != 2 || got[0].ID != "a" || got[1].ID != "c" {
		t.Fatalf("unexpected deduped accents: %+v", got)
	}

	var ar zeroAppearanceReader
	if ar.Get() != (theme.AppearanceOptions{}) || ar.Peek() != (theme.AppearanceOptions{}) {
		t.Fatal("zeroAppearanceReader returned non-zero options")
	}
	var sr zeroSettingsReader
	if sr.Get() != (SettingsValue{}) || sr.Peek() != (SettingsValue{}) {
		t.Fatal("zeroSettingsReader returned non-zero settings")
	}
}
