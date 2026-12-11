package theme_test

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Each digest covers the RGBA channels of every token color, including chart
// series, shadows and the original accent, in declaration order.
func tokenColorDigest(sets ...theme.Tokens) string {
	h := sha256.New()
	var visit func(reflect.Value)
	visit = func(v reflect.Value) {
		switch {
		case v.Type() == reflect.TypeFor[s.Color]():
			c := v.Interface().(s.Color)
			h.Write([]byte{c.R, c.G, c.B, c.A})
		case v.Kind() == reflect.Array:
			for i := range v.Len() {
				visit(v.Index(i))
			}
		case v.Kind() == reflect.Struct:
			for i := range v.NumField() {
				if v.Type().Field(i).IsExported() {
					visit(v.Field(i))
				}
			}
		}
	}
	for _, tok := range sets {
		visit(reflect.ValueOf(tok.AccentSeed()))
		visit(reflect.ValueOf(tok))
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func TestTokenColorBaseline(t *testing.T) {
	type palette struct {
		mode theme.AppearanceMode
		id   theme.PresetID
	}
	// Standard and high-contrast digests for each authored palette.
	want := map[palette][2]string{
		{theme.AppearanceLight, theme.PresetMoon}: {
			"88470d784ab1e15f3b7834fb7e5a851aa4663b546620098619a1ea34ae4da487",
			"4799b3ef8e2fff4c78b0bc333d9b099fb3961f82a81c26576724ee4dba4b3cb8",
		},
		{theme.AppearanceLight, theme.PresetPaperSlate}: {
			"148cb1441ace4c783ca3f7effb13f024c6295484337a7212e15985ebc715f3e7",
			"e8eeb6db5ca554f5439cad1aa0d5ee0a5403278ea532257bc63130aeafa4c688",
		},
		{theme.AppearanceLight, theme.PresetMistSlate}: {
			"48d5ee322d46d7ddc11e2a28adf2ed8f8360a63c224bc2284e42af0107ebc376",
			"6b50ab73e7c691f31fb61785e05b87c0a3e85404a563be9ee64ef786c8921632",
		},
		{theme.AppearanceLight, theme.PresetPaperInk}: {
			"aa5a4ad3c1648f14157d8e7d0f5a01dd18e4fdfd66484985449610507b32cac4",
			"ea13b6462aecd79bc332e6b82b7b72b24ee88bdd9d6d211da116cbe85af26ef0",
		},
		{theme.AppearanceDark, theme.PresetMoon}: {
			"4d41deb90ec310a403808700701b344462ecff7a0308ee0b121151c6ed379d6c",
			"f2c8832b1de1d8db24ee43216c65db92b43f3164aeabdf18fc2ed1de0d54bb67",
		},
		{theme.AppearanceDark, theme.PresetQuietNoir}: {
			"aaf717d29862edc95d9d0bffdb5669f0acb6a144ba39da4af7077e0186a5984d",
			"c7ad6e7dbfa2c4dc655e5903b4027ab0c002f3614df23f42d2b39eca45020253",
		},
		{theme.AppearanceDark, theme.PresetGraphiteEmber}: {
			"a30fef50ad14aa83ff861e220219a4d5caeffb6a5373010e3c4fb67521a159a0",
			"82efba597d61b42621cbf690f1ce9e9905faeac87964addca15a97e15d5bc007",
		},
		{theme.AppearanceDark, theme.PresetMidnightSlate}: {
			"e4313f4449f6ac0aa67efb39197654b8a05a12bfd295cd0e9d1933e886362544",
			"2e12210dc3db274e493ea714937aeb7f10c27b5784ca68f97e127e3d47fbe146",
		},
		{theme.AppearanceBlack, theme.PresetMoon}: {
			"eb741971b74d2870d588183b8aeea523f6bf060e1b410ea51fb06e0d74b3f030",
			"6b0ba2ebe1694ed7ce0d58904a36ab60cb8068763bb822e56040e02dfeddf670",
		},
	}
	for preset := range want {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			for i, hc := range []bool{false, true} {
				// A preset from the other polarity falls back to the
				// mode's default. Black always uses its single palette.
				o := theme.AppearanceOptions{Mode: mode, HighContrast: hc, LightPreset: preset.id, DarkPreset: preset.id}
				p := palette{mode: mode}
				if mode == preset.mode {
					p.id = preset.id
				}
				app := theme.NewAppearance(o)
				o.PanelMaterial, o.HighContrastDiff = theme.PanelTranslucent, true
				glass := theme.NewAppearance(o)
				got := tokenColorDigest(theme.TokensFor(app.Theme), app.Tokens(), theme.TokensFor(glass.Theme), glass.Tokens())
				if got != want[p][i] {
					t.Errorf("palette %v in %s, high contrast %t: got %s, want %s", preset, mode, hc, got, want[p][i])
				}
			}
		}
	}
}
