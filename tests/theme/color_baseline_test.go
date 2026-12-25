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
			"05a95fd1ab50cd779e2b92a2bb575b1a0c02c9590c9654db02fbfbf8322ce6d3",
			"7f7acb80ecc4da9db57c08a7c4d190a3e2751bb02126d473be0c28249e4a33d9",
		},
		{theme.AppearanceLight, theme.PresetPaperSlate}: {
			"eff8b708b46eb2d0d5aea8e08e9d716206427be191d24dc145043d31962f42fd",
			"a963fa7f0149d9c2c6d21be32cabeff891e0be373536d912d7632ca7389669f5",
		},
		{theme.AppearanceLight, theme.PresetMistSlate}: {
			"01a038dfa190cbbb2f4ae099c6694f0746dfc207f5fe8987c9b5c7959e4b1e10",
			"f0c76052c46e5d2380b73ac2d5375298ef2d69130618881cadc0ebadb25f5683",
		},
		{theme.AppearanceLight, theme.PresetPaperInk}: {
			"584d356b39effd80fc0f654ad2db2ebe42328831943dd4fdfbe75e3d27fbe99b",
			"d8ce312b3e79e9b683d781dcbbf8837616e401448b94619ca5fad71ffb542a12",
		},
		{theme.AppearanceDark, theme.PresetMoon}: {
			"1e13996769d66bdc3f168cee0ac2827cb345391857b85b6d79e676a181ad0d0b",
			"2fbea50cd7f66d9698572058f9ac13ade19b87017326eb5de0f29e9b0025e6ff",
		},
		{theme.AppearanceDark, theme.PresetQuietNoir}: {
			"c524620e150c793c37b8d83d757fb1afbb150dab8a0319a9a11195049ffc7d7f",
			"d6a468c3100c09aa6d8433cb134c59bfdbdfb1f0d6b14fe91e756778e8c5eec7",
		},
		{theme.AppearanceDark, theme.PresetGraphiteEmber}: {
			"b2e41dc682b0e934d258043ad69c80a99781472631a14cd5b6833aff1a6ac378",
			"fc6774121d9835ad7712062164cbaf1dd67d9b6b3eb3ea9569bd114641cd3c2a",
		},
		{theme.AppearanceDark, theme.PresetMidnightSlate}: {
			"294fdf3c5e9c8155a1b4ed85f28b30bf50adacb3fba4ffd570670a2c6b24d9ec",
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
			"15bb99a1ac7a6f7d4529c40f40796c4e088b8f6c8a3d05ebb39ec07d1ecad02a",
			"e088ad25a37ac3dbf3214bc7b1eeebccd2e7f7dca71f61f165eb3c832644f6b6",
		},
		{theme.AppearanceDark, theme.PresetQuietNoir}: {
			"cfe578120930fa6552300e4bb65a33cdc417b924d43b5fba0f7e635bc0fb8890",
			"fe09cb74186524c0b9fc4fae3cc4c26a28a112610909a0a779360151afe8734a",
		},
		{theme.AppearanceDark, theme.PresetGraphiteEmber}: {
			"88eec541eb1ecd63ad0e8b2bf448fab99ee0c1288ce7ff714ce4c4dc956029be",
			"fe2f8ef326eaf54edc52d502e895ff2f2f812a628015b0b41fbc6c2655f744f2",
		},
		{theme.AppearanceDark, theme.PresetMidnightSlate}: {
			"9e72a3f91bee40e1a40bc20a15de4478c2623476369bc08bbfe81cdae75de3c8",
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
