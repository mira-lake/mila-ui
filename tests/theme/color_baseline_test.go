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
			"6cf6f7af447d36712ab5206cb5f6ef513ba275f2d5a88bb46b41e2667da341b7",
			"355c74582bb9c743e73655a6e37c6cf6ae77dce8ab8dda9415752d31af9d7d6e",
		},
		{theme.AppearanceLight, theme.PresetPaperSlate}: {
			"f1d9d85a97a419c32129957c4b2fad10190f40f549b004138765a8d2ec5923b8",
			"b35ffd91562cf5a8d9ac255b59d9899eb339e24f3706f05ef6d576d11888938d",
		},
		{theme.AppearanceLight, theme.PresetMistSlate}: {
			"879974042ce9f1866772db801530c02f93fdc539f706a9369e257a0cb0962615",
			"a8525c7340b40b0d3e7c3f9f711db975f666c7801e79bdae12a6d3401c43857f",
		},
		{theme.AppearanceLight, theme.PresetPaperInk}: {
			"28d6ab23d135dd0fe237f9a4f160a78a18d6b2467f4c91bb5dcb44f6e4c20e09",
			"9c18fdbd064ebbe51cef7af38cf77c831b2863238304f5f847e048cce3e9a535",
		},
		{theme.AppearanceDark, theme.PresetMoon}: {
			"fb2dcc24dcf7d86f5ce341f5be503248bd8b25ab78059f0b5ec43c126bb3bde0",
			"a709e6335bd1abf10c090cbc574a46b9dde5af5c9e8d406ea1c2fbb97f859750",
		},
		{theme.AppearanceDark, theme.PresetQuietNoir}: {
			"75cdfea2fd62edd6119dc1ff4ff6ec2b20e7a814762547f0ae3c9d8f0c381bcf",
			"d6a468c3100c09aa6d8433cb134c59bfdbdfb1f0d6b14fe91e756778e8c5eec7",
		},
		{theme.AppearanceDark, theme.PresetGraphiteEmber}: {
			"9cbc731d614bffd7858b1135f42f922dc23ed90edc51309e7b2859dc5cf665dc",
			"e2da1fcf9805cf96ffff6abe4c5746b38ba9f28ae04e099bb1683a0adc19e76c",
		},
		{theme.AppearanceDark, theme.PresetMidnightSlate}: {
			"7f0c1582b1eb3439248b35507d04b8be921be7df9e5b452d6925bddeec444bd3",
			"e0f8fcd3d5f9dab2b7cd207bfa2ffeac513af3ca42bb7053ebe544dc2260a8a3",
		},
		{theme.AppearanceBlack, theme.PresetMoon}: {
			"134934a1a9008c4619dcfab9203ecb81e1efd82b024cf83a9b1d42158d9ab224",
			"4b7e25adc4d7366b35bebbc122a907fa8be4ae0edbbd18b00a7b4d15dc858734",
		},
	}
	// Pre-extension digests covering only the original 227 color roles + 5 shadow
	// specs, guaranteeing zero value drift across every pre-existing role.
	wantCore := map[palette][2]string{
		{theme.AppearanceLight, theme.PresetMoon}: {
			"37d5a7c4dc188cb83ed87ceaa5d17eff7f1f4ebd76de896c21601b9c942e77fd",
			"1689dbfcda1cc894697ca7d8a682227384826667d480989c69c0ea63156084bf",
		},
		{theme.AppearanceLight, theme.PresetPaperSlate}: {
			"4c751db7aafa0408360fb463757378bf82b84c75483c57f1a7560ab6760c98f2",
			"3a2a2d08378216af2d2b2c4db783383b23771a3c138975dcfcb217416c4dcad1",
		},
		{theme.AppearanceLight, theme.PresetMistSlate}: {
			"416a34c48fe31c30ab62c95d717a5893f70583d17dd54f07c3d929dbffe357a7",
			"e49a156534e8cf7415860b2826eb8cdfc3dbb9e1fb2b6dd5abf3e1c9b32a23b3",
		},
		{theme.AppearanceLight, theme.PresetPaperInk}: {
			"fa06ea5ff37350213f9dbe1cc0d663641d1d61b42ac687b347dd061eb503d149",
			"e6e7c8576dfa9121c8fd8f78d1e74ca20fc7aa16523936e9e4e85c47380d3a1c",
		},
		{theme.AppearanceDark, theme.PresetMoon}: {
			"bc8c12b532899b898d6d87dffeb3ea3e99183a15c72e86ccd69dbaac4b743d25",
			"4df5d8bdc261db1dc80acbb8bb4056c44034ff089a1387d6c730ba8efc1a9992",
		},
		{theme.AppearanceDark, theme.PresetQuietNoir}: {
			"b4f89fcd4487fe664449b0028d4a35429fe1a5cbf47af56ba4dcf6a12a594dc4",
			"fe09cb74186524c0b9fc4fae3cc4c26a28a112610909a0a779360151afe8734a",
		},
		{theme.AppearanceDark, theme.PresetGraphiteEmber}: {
			"cdf265e371d0b00d9ae594f572f5368abe2f46bd28537f7cdd652dca8785571d",
			"90acee961f2278b53a633e4481b6586eb88cc79e2b3dae57546631b2e029378d",
		},
		{theme.AppearanceDark, theme.PresetMidnightSlate}: {
			"e522d0cf29a3792e11bb9cccf47991f8efe9fe28bd2f77527bdb9e6f92536003",
			"4d01ebe7449c7de7ed33eb49c9437e87bfa5d18f72c0561642eea35a51898098",
		},
		{theme.AppearanceBlack, theme.PresetMoon}: {
			"c51d2594c407efcf0701e6b34b00662b119500e3a46c854a66f44f99d24fb5d8",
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
