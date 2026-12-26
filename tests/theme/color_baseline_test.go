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
			"f77ec562d7b69a8e0cbc373bf6f3bf90fefeacc1051bd0b0699c766b37bc4bde",
			"051deff58c3fba01e8ed8436e07c103fbd361c870b6fb6fd8aa2145702959a88",
		},
		{theme.AppearanceLight, theme.PresetMistSlate}: {
			"70341b899b0147dc522047c311f3005ace150cfb154092e1952284f73e6af1fc",
			"a1fda22d09c28a0d52f257fecb3e9ddb15799454662b5edab6bbf376d2d8be35",
		},
		{theme.AppearanceLight, theme.PresetPaperInk}: {
			"8ac49be4be718e1c15ac1d7013c9ad57050fec439d0f9dcc365476d94ad92507",
			"19e4eebb5e75eb644764e351d95b7b479c1e091e242f481e21633a5f45fb1c4b",
		},
		{theme.AppearanceDark, theme.PresetMoon}: {
			"db8c4d072c113e634bde3c5323d8ff9aa92d47f0ad09a575348480029c771b5a",
			"2fbea50cd7f66d9698572058f9ac13ade19b87017326eb5de0f29e9b0025e6ff",
		},
		{theme.AppearanceDark, theme.PresetQuietNoir}: {
			"75cdfea2fd62edd6119dc1ff4ff6ec2b20e7a814762547f0ae3c9d8f0c381bcf",
			"d6a468c3100c09aa6d8433cb134c59bfdbdfb1f0d6b14fe91e756778e8c5eec7",
		},
		{theme.AppearanceDark, theme.PresetGraphiteEmber}: {
			"09fa5f44bafb0028054f6e19339d75f104fa99682c8abaa8e39c8cac22b7a6f2",
			"fc6774121d9835ad7712062164cbaf1dd67d9b6b3eb3ea9569bd114641cd3c2a",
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
			"637f15d4d9a15f4b7ce70d98ac5f675a9952aad8a806c4441f952179cec87dc3",
			"eb8f04d419d6645f6f80750010e8b135235ba3a32f025a9c9e9268ce4c3e9040",
		},
		{theme.AppearanceLight, theme.PresetMistSlate}: {
			"359c8d21ec3bef8b5badcb4325f46f28b600c072c90dd4fdada4b267e825b5bd",
			"25d41bedbd3555f92b91aa19b2f78a853a2d6002e07ab77124ca364f847fa855",
		},
		{theme.AppearanceLight, theme.PresetPaperInk}: {
			"380b5fd68b285a8ea3f279ef93088a6bb12774cb7efdb5004244bc5bc5477946",
			"715ed25e279aa42dde9eb069056f1a47bfb96df90059bb150c2cc96c8d57bd35",
		},
		{theme.AppearanceDark, theme.PresetMoon}: {
			"92353fdc1b4d7f282c2c738f5bc31070397b1fa7a34d8da188420c361a6ca6f8",
			"e088ad25a37ac3dbf3214bc7b1eeebccd2e7f7dca71f61f165eb3c832644f6b6",
		},
		{theme.AppearanceDark, theme.PresetQuietNoir}: {
			"b4f89fcd4487fe664449b0028d4a35429fe1a5cbf47af56ba4dcf6a12a594dc4",
			"fe09cb74186524c0b9fc4fae3cc4c26a28a112610909a0a779360151afe8734a",
		},
		{theme.AppearanceDark, theme.PresetGraphiteEmber}: {
			"8036912b4945f98aa3cb08da57efd5100c279ae9db6f0b6da915003a3f0a22b5",
			"fe2f8ef326eaf54edc52d502e895ff2f2f812a628015b0b41fbc6c2655f744f2",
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
