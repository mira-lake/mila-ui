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
	return tokenColorDigestFiltered(nil, sets...)
}

func tokenColorDigestFiltered(skip map[string]bool, sets ...theme.Tokens) string {
	h := sha256.New()
	var visit func(reflect.Value, string)
	visit = func(v reflect.Value, prefix string) {
		switch {
		case v.Type() == reflect.TypeFor[s.Color]():
			c := v.Interface().(s.Color)
			h.Write([]byte{c.R, c.G, c.B, c.A})
		case v.Kind() == reflect.Array:
			for i := range v.Len() {
				visit(v.Index(i), prefix)
			}
		case v.Kind() == reflect.Struct:
			for i := range v.NumField() {
				f := v.Type().Field(i)
				if !f.IsExported() {
					continue
				}
				next := f.Name
				if prefix != "" {
					next = prefix + "." + f.Name
				}
				if skip[next] {
					continue
				}
				visit(v.Field(i), next)
			}
		}
	}
	for _, tok := range sets {
		visit(reflect.ValueOf(tok.AccentSeed()), "")
		visit(reflect.ValueOf(tok), "")
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func TestTokenColorBaseline(t *testing.T) {
	type palette struct {
		mode theme.AppearanceMode
		id   theme.PresetID
	}
	// Standard and high-contrast digests for each authored palette (all 243
	// cataloged color roles plus elevation shadow specs and accent seed).
	want := map[palette][2]string{
		{theme.AppearanceLight, theme.PresetMoon}: {
			"e310ef2c7b11c1852c619807fe525c51a98f1b048b968295d23ca58f28dd9884",
			"355c74582bb9c743e73655a6e37c6cf6ae77dce8ab8dda9415752d31af9d7d6e",
		},
		{theme.AppearanceLight, theme.PresetPaperSlate}: {
			"fde872038114ac760dc81e5c8834672a5a8456893fdcf95accb64203da5fe0c9",
			"fcf537a4045570da2ac91fd1ce246efedb219431fc743565d2a2fece9c19a2c7",
		},
		{theme.AppearanceLight, theme.PresetMistSlate}: {
			"01a038dfa190cbbb2f4ae099c6694f0746dfc207f5fe8987c9b5c7959e4b1e10",
			"f0c76052c46e5d2380b73ac2d5375298ef2d69130618881cadc0ebadb25f5683",
		},
		{theme.AppearanceLight, theme.PresetPaperInk}: {
			"d93d439048981c6c5440968eba0f273ce8f14185af1749db32bdc9dab06f404a",
			"238245374df6e57fbd72f8262ce75e939da1ada07eb1a4519574a0f00556857b",
		},
		{theme.AppearanceDark, theme.PresetMoon}: {
			"cc1521bf58678a2e8572e9cb6088bf344a102e08dbb973b6e9fd1287968941fa",
			"477678f898a23cb6d6a4a633d6b7f8e2a0465afa4c72fa83b82840a649c95ecf",
		},
		{theme.AppearanceDark, theme.PresetQuietNoir}: {
			"5c17f452e6713568ab5f6005b9e63a11c08505176e973e3d3cc11b9f1970543f",
			"7ecce593eeb22dcdad6e5390af8c01dd91246f1eeddbb129eb1434ea67365761",
		},
		{theme.AppearanceDark, theme.PresetGraphiteEmber}: {
			"900010d60593141a2ab54b699df6eae927c562c3848a8e248424bff67a1a88ca",
			"085bcc951c013a11ecbfb6deac5252862f4e6ea9298fcaa65e3250b719207696",
		},
		{theme.AppearanceDark, theme.PresetMidnightSlate}: {
			"552df41f1f308200ce48e3de9ee94ae817710867ba7e7d7d89fe7e59f7f5c55e",
			"9050543e0c586c6a9d93db81135b181a940d45d34d5f30a3b029a95efbc9b5f2",
		},
		{theme.AppearanceBlack, theme.PresetMoon}: {
			"5aad56c9b292ec010dc4bb58f732d0468709e9789c23a436732698714fe3d9a9",
			"4b7e25adc4d7366b35bebbc122a907fa8be4ae0edbbd18b00a7b4d15dc858734",
		},
	}
	// Pre-extension digests covering only the original 227 color roles + 5 shadow
	// specs, guaranteeing zero value drift across every pre-existing role.
	wantCore := map[palette][2]string{
		{theme.AppearanceLight, theme.PresetMoon}: {
			"e76cdfe5679ff363e7be43653cd4cdc3c6a1d78d812bd3a41d9215c40f614120",
			"1689dbfcda1cc894697ca7d8a682227384826667d480989c69c0ea63156084bf",
		},
		{theme.AppearanceLight, theme.PresetPaperSlate}: {
			"b6c550abd304600bfcb41fb1bed2fc02c811dbb767a1ec6f3de7a20421b45c7e",
			"8d7c81d99afdf08ac1cde193ef28845920d277fdc3e225d952d6444cc990dc72",
		},
		{theme.AppearanceLight, theme.PresetMistSlate}: {
			"48d5ee322d46d7ddc11e2a28adf2ed8f8360a63c224bc2284e42af0107ebc376",
			"6b50ab73e7c691f31fb61785e05b87c0a3e85404a563be9ee64ef786c8921632",
		},
		{theme.AppearanceLight, theme.PresetPaperInk}: {
			"8fc192e09cfb4fcdcb399c418ef933929d4f0efe9868f4631e7b2147028bcb39",
			"014ef25121c56ce542419436d8bf7b2de19532e56b715572fed8afe9868ebb7c",
		},
		{theme.AppearanceDark, theme.PresetMoon}: {
			"ea8d637f89b08622043e38cd221bc175163c1c4b354ee906658a3250d513e0b4",
			"ff2c4fd8236ce8c8f3a820ed37f0843dbcc28c1ce49747e381d49cb8d2a614ca",
		},
		{theme.AppearanceDark, theme.PresetQuietNoir}: {
			"2d8c743f53abbf2e3732e6cd28b9e3912bad580b5c0163b2bb422ffafd32fa1a",
			"4bd25f993415a60f0e51c19fee8eb5e5253a190f65e1df0bba3f442ae0dac244",
		},
		{theme.AppearanceDark, theme.PresetGraphiteEmber}: {
			"e4515f8ff8e8df7c64e90d76265140340d7144a54aa7a2a2f8ec38ba93d0f797",
			"8b188b9ef1a44fbaca039cc4925c80ddb1aaa2f0f4fcc2fcfff0d29249ed7cfb",
		},
		{theme.AppearanceDark, theme.PresetMidnightSlate}: {
			"0eaa768c0b1596d2493e64845d96dbde91e95cd4dccc7eb0ed2e67039d57cc90",
			"0288332293370973c8a885369cf176f3b771f822b2779b1e1d9a74c64738a745",
		},
		{theme.AppearanceBlack, theme.PresetMoon}: {
			"964d73d042f9dc49a6b634474e4e6c82eb4de211c7785bc19fb561713d166adc",
			"394a8d4069da4d47fd6248a2b720cc949afed319ac7cacee01f48091fa15251e",
		},
	}
	extendedFields := map[string]bool{
		"Surface.Well":           true,
		"Surface.WellHighlight":  true,
		"Surface.Card":           true,
		"Surface.ActivePill":     true,
		"Surface.OverlayOpaque":  true,
		"Border.Frame":           true,
		"Border.FrameHover":      true,
		"Border.FrameFocus":      true,
		"Border.Separator":       true,
		"Border.Quiet":           true,
		"Border.ControlInset":    true,
		"Border.TopHighlight":    true,
		"Selection.Outline":      true,
		"Selection.MatchSurface": true,
		"Selection.ControlFill":  true,
		"Selection.ControlInk":   true,
		"Shadow.LightSubtle":     true,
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
				sets := []theme.Tokens{theme.TokensFor(app.Theme), app.Tokens(), theme.TokensFor(glass.Theme), glass.Tokens()}
				if got := tokenColorDigest(sets...); got != want[p][i] {
					t.Errorf("palette %v in %s, high contrast %t: got %s, want %s", preset, mode, hc, got, want[p][i])
				}
				if gotCore := tokenColorDigestFiltered(extendedFields, sets...); gotCore != wantCore[p][i] {
					t.Errorf("core palette %v in %s, high contrast %t drifted: got %s, want %s", preset, mode, hc, gotCore, wantCore[p][i])
				}
			}
		}
	}
}
